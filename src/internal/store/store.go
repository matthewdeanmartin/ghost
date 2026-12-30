// Package store is the ghost's memory: a single SQLite file.
//
// The schema (schema.sql) keeps raw sensor readings separate from the model's
// interpretation of them, and makes the observation record append-only with
// triggers. Read that file's header before changing anything here.
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite" // pure Go: no cgo, so no toolchain to maintain
)

//go:embed schema.sql
var schemaSQL string

// RFC3339 in UTC, everywhere. Mixing local and UTC timestamps in one table is a
// bug that only shows up at a daylight-saving boundary, months later.
const timeFmt = time.RFC3339

func nowUTC() string { return time.Now().UTC().Format(timeFmt) }

type Store struct {
	db   *sql.DB
	path string
}

// Open creates the database if absent and applies the schema idempotently.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("store: mkdir: %w", err)
	}
	// busy_timeout matters: the admin site reads while the ghost writes, and
	// without it a concurrent reader turns into "database is locked".
	dsn := "file:" + filepath.ToSlash(path) + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open: %w", err)
	}
	// One writer. More connections would only create lock contention with
	// ourselves, and the ghost has no concurrency to exploit.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: schema: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: migrate: %w", err)
	}
	return &Store{db: db, path: path}, nil
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Path() string { return s.path }

// ---------------------------------------------------------------- runs

// StartRun writes the run row BEFORE any work happens, so a process that is
// killed mid-run is visible afterwards as outcome IS NULL rather than vanishing.
func (s *Store) StartRun(ctx context.Context, runID, trigger string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO run (run_id, started_at, trigger) VALUES (?,?,?)`,
		runID, nowUTC(), trigger)
	return err
}

func (s *Store) EndRun(ctx context.Context, runID, outcome, note string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE run SET ended_at=?, outcome=?, note=? WHERE run_id=?`,
		nowUTC(), outcome, note, runID)
	return err
}

// LastCompletedRun returns when the ghost last DELIVERED. Used for the
// observation-gap line in a catch-up letter (S2) and by `ghost doctor`.
//
// "Delivered" is ok OR partial, deliberately. A run that read 15 of 17 sensors
// and sent the letter did its job; the two Docker sensors fail permanently on
// this machine whenever the daemon is off. Requiring 'ok' here meant the gap
// line was silently absent from every letter and doctor claimed the ghost had
// never run successfully, after a dozen good runs.
//
// Simulated runs are excluded: a replay is not an observation.
func (s *Store) LastCompletedRun(ctx context.Context, before string) (time.Time, bool, error) {
	var ts string
	err := s.db.QueryRowContext(ctx,
		`SELECT started_at FROM run
		  WHERE outcome IN ('ok','partial') AND run_id<>? AND trigger<>'sim'
		  ORDER BY started_at DESC LIMIT 1`, before).Scan(&ts)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	t, perr := time.Parse(timeFmt, ts)
	return t, perr == nil, perr
}

// ---------------------------------------------------------------- readings

type Reading struct {
	ID      int64
	RunID   string
	Sensor  string
	TakenAt time.Time
	OK      bool
	Err     string
	Payload string // JSON
}

func (s *Store) InsertReading(ctx context.Context, r Reading) (int64, error) {
	return insertReading(ctx, s.db, r)
}

// The sample and its receipt survive together, even across a sudden power loss.
func (s *Store) Observe(ctx context.Context, attempt int64, r Reading) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	id, err := insertReading(ctx, tx, r)
	if err != nil {
		return 0, err
	}
	state, reason := "done", "observed"
	if !r.OK {
		state, reason = "failed", "reading unavailable"
	}
	result, err := tx.ExecContext(ctx, `UPDATE job_attempt SET state=?,reason=?,finished_at=? WHERE id=? AND run_id=? AND state='running'`, state, reason, nowUTC(), attempt, r.RunID)
	if err != nil {
		return 0, err
	}
	if n, e := result.RowsAffected(); e != nil || n != 1 {
		return 0, fmt.Errorf("reading has no open job %d", attempt)
	}
	return id, tx.Commit()
}

func insertReading(ctx context.Context, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, r Reading) (int64, error) {
	ok := 0
	if r.OK {
		ok = 1
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO reading (run_id, sensor, taken_at, ok, err, payload)
		 VALUES (?,?,?,?,?,?)`,
		r.RunID, r.Sensor, r.TakenAt.UTC().Format(timeFmt), ok, r.Err, r.Payload)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ---------------------------------------------------------------- findings

type Finding struct {
	ID        int64
	RunID     string
	ReadingID int64
	Severity  string
	Sensor    string
	Body      string
	Model     string
	PromptTok int
	OutTok    int
	GenTokS   float64
	Voided    bool
	Stance    string
	Response  string
	Because   string
	// Provenance: the conversation this finding came from, and the sampling
	// that produced the accepted text. Model is what the server reported.
	WakingID int64
	Temp     float64
	Attempt  int
	Voice    string
	// Rule is the expert rule that concluded this finding, when no model did.
	Rule string
}

func (s *Store) InsertFinding(ctx context.Context, f Finding) (int64, error) {
	voided := 0
	if f.Voided {
		voided = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO finding
		   (run_id, reading_id, severity, sensor, body, model,
		    prompt_tok, out_tok, gen_tok_s, voided, stance, response, because, created_at,
		    waking_id, temperature, attempt, voice, rule)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		f.RunID, nullIfZero(f.ReadingID), f.Severity, f.Sensor, f.Body, f.Model,
		f.PromptTok, f.OutTok, f.GenTokS, voided, f.Stance, f.Response, f.Because, nowUTC(),
		nullIfZero(f.WakingID), f.Temp, f.Attempt, nullIfEmpty(f.Voice), nullIfEmpty(f.Rule))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ---------------------------------------------------------------- letters

type Letter struct {
	ID        int64
	RunID     string
	MessageID string
	Subject   string
	Path      string
	CreatedAt time.Time
}

// InsertLetter records a delivered letter. message_id is UNIQUE in the schema,
// The durable outbox uses ConfirmLetter to also remove the pending bytes.
func (s *Store) InsertLetter(ctx context.Context, l Letter) (int64, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO letter (run_id, message_id, subject, path, created_at)
		 VALUES (?,?,?,?,?)`,
		l.RunID, l.MessageID, l.Subject, l.Path, nowUTC())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) RecentLetters(ctx context.Context, limit int) ([]Letter, error) {
	return s.recentLetters(ctx, limit, "", 0)
}

func (s *Store) RecentBookLetters(ctx context.Context, limit int) ([]Letter, error) {
	return s.recentLetters(ctx, limit, BooksSubject, 0)
}

func (s *Store) BookLetter(ctx context.Context, id int64) ([]Letter, error) {
	return s.recentLetters(ctx, 1, BooksSubject, id)
}

func (s *Store) recentLetters(ctx context.Context, limit int, subject string, id int64) ([]Letter, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_id, message_id, subject, path, created_at
		   FROM letter WHERE (?1='' OR substr(subject,-length(?1))=?1) AND (?3=0 OR id=?3) ORDER BY id DESC LIMIT ?2`, subject, limit, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Letter
	for rows.Next() {
		var l Letter
		var ts string
		if err := rows.Scan(&l.ID, &l.RunID, &l.MessageID, &l.Subject, &l.Path, &ts); err != nil {
			return nil, err
		}
		l.CreatedAt, _ = time.Parse(timeFmt, ts)
		out = append(out, l)
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------- health

// PeakFreeGB returns the largest measured free space in the requested window.
func (s *Store) PeakFreeGB(ctx context.Context, since, until time.Time) (map[string]float64, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT v.value->>'$.mount',MAX(v.value->>'$.free_gb')
	FROM reading d JOIN run r USING(run_id), json_each(d.payload,'$.volumes') v
	WHERE d.sensor='disk' AND d.ok=1 AND r.trigger<>'sim' AND d.taken_at BETWEEN ? AND ?
	AND json_type(v.value,'$.free_gb') IN ('real','integer') GROUP BY v.value->>'$.mount'`, since.UTC().Format(timeFmt), until.UTC().Format(timeFmt))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]float64{}
	for rows.Next() {
		var mount string
		var gb float64
		if err := rows.Scan(&mount, &gb); err != nil {
			return nil, err
		}
		out[mount] = gb
	}
	return out, rows.Err()
}

// Stats backs `ghost doctor` and the admin site's /api/health.
type Stats struct {
	Runs, Readings, Findings, Letters int
	Today                             DailyCounts
	LastRunAt                         time.Time
	HaveLastRun                       bool
}

type DailyCounts struct {
	Runs     int `json:"runs"`
	Readings int `json:"readings"`
	Findings int `json:"findings"`
	Letters  int `json:"letters"`
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	row := s.db.QueryRowContext(ctx, `
	  SELECT (SELECT COUNT(*) FROM run),
	         (SELECT COUNT(*) FROM reading),
	         (SELECT COUNT(*) FROM finding),
	         (SELECT COUNT(*) FROM letter),
	         (SELECT started_at FROM run WHERE outcome IN ('ok','partial')
	           ORDER BY started_at DESC LIMIT 1),
	         (SELECT COUNT(*) FROM run WHERE started_at BETWEEN ?1 AND ?2),
	         (SELECT COUNT(*) FROM reading WHERE taken_at BETWEEN ?1 AND ?2),
	         (SELECT COUNT(*) FROM finding WHERE created_at BETWEEN ?1 AND ?2),
	         (SELECT COUNT(*) FROM letter WHERE created_at BETWEEN ?1 AND ?2)`, midnight.UTC().Format(timeFmt), now.UTC().Format(timeFmt))
	var last sql.NullString
	if err := row.Scan(&st.Runs, &st.Readings, &st.Findings, &st.Letters, &last, &st.Today.Runs, &st.Today.Readings, &st.Today.Findings, &st.Today.Letters); err != nil {
		return st, err
	}
	if last.Valid {
		if t, err := time.Parse(timeFmt, last.String); err == nil {
			st.LastRunAt, st.HaveLastRun = t, true
		}
	}
	return st, nil
}

// DiskHistory returns used_pct per mount for the last n REAL disk readings,
// newest first. Simulated runs are excluded explicitly: a derived sensor
// silently reading fixture history would be a nasty, quiet bug (S4).
func (s *Store) DiskHistory(ctx context.Context, n int) ([]DiskSample, error) {
	rows, err := s.db.QueryContext(ctx, `
	  SELECT r.taken_at, r.payload
	    FROM reading r JOIN run ON run.run_id = r.run_id
	   WHERE r.sensor = 'disk' AND r.ok = 1 AND run.trigger <> 'sim'
	   ORDER BY r.taken_at DESC LIMIT ?`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DiskSample
	for rows.Next() {
		var ts, payload string
		if err := rows.Scan(&ts, &payload); err != nil {
			return nil, err
		}
		var p struct {
			Volumes []struct {
				Mount   string  `json:"mount"`
				UsedPct float64 `json:"used_pct"`
			} `json:"volumes"`
		}
		if json.Unmarshal([]byte(payload), &p) != nil {
			continue
		}
		at, err := time.Parse(timeFmt, ts)
		if err != nil {
			continue
		}
		smp := DiskSample{At: at, UsedPct: map[string]float64{}}
		for _, v := range p.Volumes {
			smp.UsedPct[v.Mount] = v.UsedPct
		}
		out = append(out, smp)
	}
	return out, rows.Err()
}

// DiskSample mirrors sensor.DiskSample without importing it: the store must not
// depend on the sensor package, or a sensor could not be tested against a
// handwritten store.
type DiskSample struct {
	At      time.Time
	UsedPct map[string]float64
}

// RunsToday counts completed usable scheduled runs started since local midnight. Backs tier
// cadence; sim and manual runs are excluded so poking at the ghost by hand
// does not shift the schedule's idea of what is due.
func (s *Store) RunsToday(ctx context.Context) (int, error) {
	now := time.Now().Local()
	midnight := time.Date(now.Year(), now.Month(), now.Day(),
		0, 0, 0, 0, now.Location()).UTC().Format(timeFmt)
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM run WHERE trigger IN ('schedule','catchup') AND ended_at IS NOT NULL AND outcome IN ('ok','partial') AND started_at >= ?`,
		midnight).Scan(&n)
	return n, err
}

// WakingDays is on how many of the last n days this ghost ran, and how many of
// those days it has existed for. It says whether a silent computer is unusual.
func (s *Store) WakingDays(ctx context.Context, n int) (woke, of int, err error) {
	err = s.db.QueryRowContext(ctx, `
	  SELECT count(DISTINCT CASE WHEN date(started_at,'localtime') > date('now','localtime',?1) THEN date(started_at,'localtime') END),
	    min(?2, coalesce(CAST(julianday(date('now','localtime')) - julianday(date(min(started_at),'localtime')) AS INTEGER) + 1, 0))
	  FROM run WHERE trigger <> 'sim'`, fmt.Sprintf("-%d days", n), n).Scan(&woke, &of)
	return woke, of, err
}

// ---------------------------------------------------------------- labels

// LabelledOutcome is one finding paired with the operator's verdict.
type LabelledOutcome struct {
	FindingID  int64
	RunID      string
	Sensor     string
	Alerted    bool
	Mattered   bool
	ByOperator bool
}

// InsertLabel records the operator's verdict on a finding. Append-only: a
// change of mind is a new row, because how an opinion moved is itself data.
func (s *Store) InsertLabel(ctx context.Context, findingID int64, mattered bool, note string) error {
	m := 0
	if mattered {
		m = 1
	}
	var exists int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM finding WHERE id=?`, findingID).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("no finding with id %d", findingID)
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO label (finding_id, run_id, mattered, note, labelled_at, labelled_by)
		 SELECT ?, run_id, ?, ?, ?, 'operator' FROM finding WHERE id=?`,
		findingID, m, note, nowUTC(), findingID)
	return err
}

// LabelledOutcomes returns findings with their most recent label.
//
// A finding with NO label is excluded entirely rather than assumed benign.
// Guessing a label would manufacture the ground truth the statistics depend on,
// and an underpowered honest sample beats a large invented one.
func (s *Store) LabelledOutcomes(ctx context.Context, days int) ([]LabelledOutcome, int, int, error) {
	rows, err := s.db.QueryContext(ctx, `
	  SELECT f.id, f.run_id, f.sensor, f.severity, l.mattered, l.labelled_by
	    FROM finding f
	    JOIN label l ON l.id = (
	          SELECT id FROM label WHERE finding_id = f.id
	           ORDER BY labelled_at DESC, id DESC LIMIT 1)
	    JOIN run r ON r.run_id = f.run_id
	   WHERE r.trigger <> 'sim'
	     AND f.created_at >= datetime('now', ?)
	   ORDER BY f.id`, fmt.Sprintf("-%d days", days))
	if err != nil {
		return nil, 0, 0, err
	}
	defer rows.Close()
	var out []LabelledOutcome
	var nOp, nInf int
	for rows.Next() {
		var o LabelledOutcome
		var severity, by string
		var mattered int
		if err := rows.Scan(&o.FindingID, &o.RunID, &o.Sensor, &severity, &mattered, &by); err != nil {
			return nil, 0, 0, err
		}
		// "Alerted" means the ghost said something above calm. A finding at
		// info severity was recorded but is not an interruption.
		o.Alerted = severity == "warning" || severity == "critical"
		o.Mattered = mattered == 1
		o.ByOperator = by == "operator"
		if o.ByOperator {
			nOp++
		} else {
			nInf++
		}
		out = append(out, o)
	}
	return out, nOp, nInf, rows.Err()
}

// LastLetterAt reports when a letter was last written, for the heartbeat.
//
// Simulated runs are excluded: a replayed fixture must not reset the clock on
// a real silence, or a day spent testing would hide a week of genuine quiet.
func (s *Store) LastLetterAt(ctx context.Context) (time.Time, bool, error) {
	var ts string
	err := s.db.QueryRowContext(ctx, `
	  SELECT l.created_at FROM letter l
	    JOIN run r ON r.run_id = l.run_id
	   WHERE r.trigger <> 'sim'
	   ORDER BY l.created_at DESC LIMIT 1`).Scan(&ts)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	t, perr := time.Parse(timeFmt, ts)
	return t, perr == nil, perr
}

// LatestPayload returns the newest stored payload for a sensor.
//
// Used by the quiet-time jobs, which consume what the sensors already captured
// rather than reading the machine again: the payloads are minutes old and
// already scrubbed, and re-reading would mean copying a 20 MB SQLite file on
// every calm run.
//
// Simulated runs are EXCLUDED. A replayed fixture must not drive a real
// suggestion -- the whole point of a fixture is that its contents are chosen,
// and a suggestion built from chosen data tells the operator nothing about
// their machine.
func (s *Store) LatestPayload(ctx context.Context, sensor string) ([]byte, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `
	  SELECT d.payload FROM reading d
	    JOIN run r ON r.run_id = d.run_id
	   WHERE d.sensor = ? AND d.ok = 1 AND r.trigger <> 'sim'
	   ORDER BY d.taken_at DESC LIMIT 1`, sensor).Scan(&raw)
	return raw, err
}

// LatestSpaceScans keeps each drive's baseline across quiet wakings and scans of other drives.
func (s *Store) LatestSpaceScans(ctx context.Context) ([]byte, error) {
	var raw []byte
	err := s.db.QueryRowContext(ctx, `
	  WITH scans AS (
	    SELECT v.value AS scan, v.value->>'$.mount' AS mount,
	      row_number() OVER (PARTITION BY lower(v.value->>'$.mount') ORDER BY d.taken_at DESC,d.id DESC) AS recency
	    FROM reading d JOIN run r USING(run_id), json_each(d.payload,'$.scans') v
	    WHERE d.sensor='disk_usage' AND d.ok=1 AND r.trigger<>'sim'
	  ) SELECT json_object('scans',json_group_array(json(scan))) FROM
	    (SELECT scan FROM scans WHERE recency=1 ORDER BY mount)`).Scan(&raw)
	return raw, err
}

// SuggestedAt returns when each catalogue id was last suggested, for cooldown.
func (s *Store) SuggestedAt(ctx context.Context) (map[string]time.Time, error) {
	out := map[string]time.Time{}
	rows, err := s.db.QueryContext(ctx,
		`SELECT candidate_id, MAX(suggested_at) FROM suggestion GROUP BY candidate_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, ts string
		if rows.Scan(&id, &ts) != nil {
			continue
		}
		if t, perr := time.Parse(timeFmt, ts); perr == nil {
			out[id] = t
		}
	}
	return out, rows.Err()
}

// RecordSuggestion writes that a candidate was offered.
//
// Append-only by design: the cooldown is a fact about history, and a row that
// can be updated is a cooldown that can be silently reset.
func (s *Store) RecordSuggestion(ctx context.Context, runID, candidateID, job string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO suggestion(run_id, candidate_id, job, suggested_at)
		 VALUES(?,?,?,?)`,
		runID, candidateID, job, time.Now().UTC().Format(timeFmt))
	return err
}

// LatestPayloadAt is LatestPayload with when it was taken (RFC 3339), for
// pages that show a reading's age. sql.ErrNoRows when there is none.
func (s *Store) LatestPayloadAt(ctx context.Context, sensor string) ([]byte, string, error) {
	var raw []byte
	var at string
	err := s.db.QueryRowContext(ctx, `
	  SELECT d.payload, d.taken_at FROM reading d
	    JOIN run r ON r.run_id = d.run_id
	   WHERE d.sensor = ? AND d.ok = 1 AND r.trigger <> 'sim'
	   ORDER BY d.taken_at DESC LIMIT 1`, sensor).Scan(&raw, &at)
	return raw, at, err
}

// TimedPayload is one stored payload and when it was taken.
type TimedPayload struct {
	At      time.Time
	Payload []byte
}

// PayloadsSince returns a sensor's real (not simulated) successful payloads
// over the last days, oldest first. Bounded by the caller's days and by
// limit, so a page cannot ask for the whole history.
func (s *Store) PayloadsSince(ctx context.Context, sensor string, days, limit int) ([]TimedPayload, error) {
	if days <= 0 || days > 90 {
		days = 30
	}
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT d.taken_at, d.payload FROM reading d
	    JOIN run r ON r.run_id = d.run_id
	   WHERE d.sensor = ? AND d.ok = 1 AND r.trigger <> 'sim'
	     AND d.taken_at >= ?
	   ORDER BY d.taken_at DESC LIMIT ?`, sensor, time.Now().UTC().AddDate(0, 0, -days).Format(timeFmt), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TimedPayload
	for rows.Next() {
		var ts string
		var p TimedPayload
		if err := rows.Scan(&ts, &p.Payload); err != nil {
			return nil, err
		}
		p.At, _ = time.Parse(timeFmt, ts)
		out = append(out, p)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, rows.Err()
}

// FileMoveRow is one row of file_move, for the files page.
type FileMoveRow struct {
	ID       int64
	RunID    string
	From, To string
	MovedAt  string
	Undone   bool
}

// MovesOfRun returns a run's moves (not its undos), oldest first, at most limit.
func (s *Store) MovesOfRun(ctx context.Context, run, area string, limit int) ([]FileMoveRow, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT m.id, m.run_id, m.from_path, m.to_path, m.moved_at,
	         EXISTS(SELECT 1 FROM file_move u WHERE u.undo_of = m.id)
	    FROM file_move m WHERE m.run_id = ? AND m.kind = 'move' AND m.area = ? ORDER BY m.id LIMIT ?`, run, area, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FileMoveRow
	for rows.Next() {
		var m FileMoveRow
		if err := rows.Scan(&m.ID, &m.RunID, &m.From, &m.To, &m.MovedAt, &m.Undone); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ReadingRow is one stored reading, for a sensor's page.
type ReadingRow struct {
	ID      int64
	RunID   string
	TakenAt string
	OK      bool
	Err     string
	Payload []byte
}

// SensorReadings returns a sensor's newest n readings, failures included,
// newest first. Simulated runs are left out: they are not the machine.
func (s *Store) SensorReadings(ctx context.Context, sensor string, n int) ([]ReadingRow, error) {
	switch {
	case n <= 0:
		n = 30
	case n > 200:
		n = 200
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT d.id, d.run_id, d.taken_at, d.ok, COALESCE(d.err,''), d.payload FROM reading d
	    JOIN run r ON r.run_id = d.run_id
	   WHERE d.sensor = ? AND r.trigger <> 'sim'
	   ORDER BY d.taken_at DESC, d.id DESC LIMIT ?`, sensor, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ReadingRow
	for rows.Next() {
		var r ReadingRow
		if err := rows.Scan(&r.ID, &r.RunID, &r.TakenAt, &r.OK, &r.Err, &r.Payload); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
