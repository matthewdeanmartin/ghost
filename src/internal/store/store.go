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

// LastCompletedRun returns when the ghost last finished successfully. Used for
// the observation-gap line in a catch-up letter (S2) and by `ghost doctor`.
func (s *Store) LastCompletedRun(ctx context.Context, before string) (time.Time, bool, error) {
	var ts string
	err := s.db.QueryRowContext(ctx,
		`SELECT started_at FROM run
		  WHERE outcome='ok' AND run_id<>? AND trigger<>'sim'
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
	ok := 0
	if r.OK {
		ok = 1
	}
	res, err := s.db.ExecContext(ctx,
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
}

func (s *Store) InsertFinding(ctx context.Context, f Finding) (int64, error) {
	voided := 0
	if f.Voided {
		voided = 1
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO finding
		   (run_id, reading_id, severity, sensor, body, model,
		    prompt_tok, out_tok, gen_tok_s, voided, created_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		f.RunID, f.ReadingID, f.Severity, f.Sensor, f.Body, f.Model,
		f.PromptTok, f.OutTok, f.GenTokS, voided, nowUTC())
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
// so a retry after a crash cannot double-send: the second insert fails.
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
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_id, message_id, subject, path, created_at
		   FROM letter ORDER BY id DESC LIMIT ?`, limit)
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

// Stats backs `ghost doctor` and the admin site's /api/health.
type Stats struct {
	Runs, Readings, Findings, Letters int
	LastRunAt                         time.Time
	HaveLastRun                       bool
}

func (s *Store) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	row := s.db.QueryRowContext(ctx, `
	  SELECT (SELECT COUNT(*) FROM run),
	         (SELECT COUNT(*) FROM reading),
	         (SELECT COUNT(*) FROM finding),
	         (SELECT COUNT(*) FROM letter),
	         (SELECT started_at FROM run WHERE outcome='ok'
	           ORDER BY started_at DESC LIMIT 1)`)
	var last sql.NullString
	if err := row.Scan(&st.Runs, &st.Readings, &st.Findings, &st.Letters, &last); err != nil {
		return st, err
	}
	if last.Valid {
		if t, err := time.Parse(timeFmt, last.String); err == nil {
			st.LastRunAt, st.HaveLastRun = t, true
		}
	}
	return st, nil
}
