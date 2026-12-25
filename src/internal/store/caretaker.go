package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/changes"
)

// CaretakerPolicy says who holds the job, if anyone, and the yearly budget
// shared by every hosted call.
type CaretakerPolicy struct {
	Hired     bool
	Mind      string
	YearlyUSD float64
}

func (s *Store) CaretakerPolicy(ctx context.Context) (CaretakerPolicy, error) {
	p := CaretakerPolicy{Mind: "luna", YearlyUSD: DefaultYearlyUSD}
	err := s.db.QueryRowContext(ctx, `SELECT hired,mind,yearly_usd FROM caretaker_policy WHERE id=1`).Scan(&p.Hired, &p.Mind, &p.YearlyUSD)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return p, err
}

// MaxYearlyUSD stops a typing mistake from becoming a bill.
const MaxYearlyUSD = 100

func (s *Store) SetCaretakerPolicy(ctx context.Context, p CaretakerPolicy) error {
	if math.IsNaN(p.YearlyUSD) || p.YearlyUSD < 0 || p.YearlyUSD > MaxYearlyUSD {
		return errors.New("the yearly budget must be between 0 and 100 dollars")
	}
	if p.Mind == "" {
		return errors.New("the caretaker needs a model")
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO caretaker_policy VALUES(1,?,?,?)
 ON CONFLICT(id) DO UPDATE SET hired=excluded.hired,mind=excluded.mind,yearly_usd=excluded.yearly_usd`,
		boolInt(p.Hired), p.Mind, p.YearlyUSD)
	return err
}

// Claim is one statement in a letter and the recorded facts it rests on.
type Claim struct {
	Says  string   `json:"says"`
	Facts []string `json:"facts"`
}

// Offer is a repair the caretaker asked for. It is a request for approval.
type Offer struct {
	Action string `json:"action"`
	Why    string `json:"why"`
}

// CaretakerVisit is one page of the caretaker's notebook.
type CaretakerVisit struct {
	ID       int64    `json:"id"`
	RunID    string   `json:"runId"`
	At       string   `json:"at"`
	Model    string   `json:"model"`
	Facts    int      `json:"facts"`
	Letter   string   `json:"letter"`
	Claims   []Claim  `json:"claims"`
	Offers   []Offer  `json:"offers"`
	Notebook string   `json:"notebook"`
	Watch    []string `json:"watch"`
	ForGhost string   `json:"forGhost"`
	// Saw is what Go had concluded when the caretaker looked. A later waking
	// compares it with what is true then, to know whether anything is new.
	Saw []string `json:"saw"`
	// Dropped is what Go could not use of the reply. The next visit reads it.
	Dropped []string `json:"dropped"`
}

func (s *Store) AddCaretakerVisit(ctx context.Context, v CaretakerVisit) error {
	list := func(x any) string {
		b, _ := json.Marshal(x)
		if string(b) == "null" {
			return "[]"
		}
		return string(b)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO caretaker_visit(run_id,at,model,facts,letter,claims,offers,notebook,watch,for_ghost,saw,dropped)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, v.RunID, nowUTC(), v.Model, v.Facts, v.Letter, list(v.Claims), list(v.Offers), v.Notebook, list(v.Watch), v.ForGhost, list(v.Saw), list(v.Dropped))
	return err
}

// CaretakerVisits returns the newest n visits, newest first.
func (s *Store) CaretakerVisits(ctx context.Context, n int) ([]CaretakerVisit, error) {
	if n <= 0 || n > 400 {
		n = 30
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,run_id,at,model,facts,letter,claims,offers,notebook,watch,for_ghost,saw,dropped
 FROM caretaker_visit ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CaretakerVisit{}
	for rows.Next() {
		v := CaretakerVisit{}
		var claims, offers, watch, saw, dropped string
		if err := rows.Scan(&v.ID, &v.RunID, &v.At, &v.Model, &v.Facts, &v.Letter, &claims, &offers, &v.Notebook, &watch, &v.ForGhost, &saw, &dropped); err != nil {
			return nil, err
		}
		if err := errors.Join(json.Unmarshal([]byte(claims), &v.Claims), json.Unmarshal([]byte(offers), &v.Offers),
			json.Unmarshal([]byte(watch), &v.Watch), json.Unmarshal([]byte(saw), &v.Saw), json.Unmarshal([]byte(dropped), &v.Dropped)); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// SnapshotAt is each sensor's newest successful reading taken by a moment.
// Sensors first seen later are missing, so nothing is compared with a guess.
// disk_usage usually records that no scan was due; its newest scan is the one
// that means something.
func (s *Store) SnapshotAt(ctx context.Context, at time.Time) (map[string]TimedPayload, error) {
	return s.snapshot(ctx, "max", "0001", at.UTC().Format(timeFmt))
}

// snapshot picks the newest or oldest reading of each sensor between two
// moments. which is a literal from this file.
func (s *Store) snapshot(ctx context.Context, which, from, to string) (map[string]TimedPayload, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT d.sensor,d.taken_at,d.payload FROM reading d WHERE d.id IN (
 SELECT `+which+`(x.id) FROM reading x JOIN run r ON r.run_id=x.run_id
 WHERE x.ok=1 AND r.trigger<>'sim' AND x.taken_at>=? AND x.taken_at<=?
 AND (x.sensor<>'disk_usage' OR x.payload LIKE '%"scans":%') GROUP BY x.sensor)`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]TimedPayload{}
	for rows.Next() {
		var name, ts string
		var p TimedPayload
		if err := rows.Scan(&name, &ts, &p.Payload); err != nil {
			return nil, err
		}
		if p.At, err = time.Parse(timeFmt, ts); err != nil {
			return nil, err
		}
		out[name] = p
	}
	return out, rows.Err()
}

// FirstReadingAt is when this ghost first looked at anything.
func (s *Store) FirstReadingAt(ctx context.Context) (time.Time, error) {
	var ts sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT min(d.taken_at) FROM reading d JOIN run r ON r.run_id=d.run_id WHERE d.ok=1 AND r.trigger<>'sim'`).Scan(&ts)
	if err != nil || !ts.Valid {
		return time.Time{}, err
	}
	return time.Parse(timeFmt, ts.String)
}

// Changed compares a moment with the newest readings taken by another. A sensor
// first read later than that moment is compared with its own first reading, and
// each change carries its own two dates. The returned time is the earliest one
// anything could be compared from.
func (s *Store) Changed(ctx context.Context, since, now time.Time) ([]changes.Change, time.Time, error) {
	first, err := s.FirstReadingAt(ctx)
	if err != nil {
		return nil, since, err
	}
	if first.After(since) {
		since = first
	}
	from, err := s.SnapshotAt(ctx, since)
	if err != nil {
		return nil, since, err
	}
	later, err := s.snapshot(ctx, "min", since.UTC().Format(timeFmt), now.UTC().Format(timeFmt))
	if err != nil {
		return nil, since, err
	}
	for name, reading := range later {
		if _, ok := from[name]; !ok {
			from[name] = reading
		}
	}
	to, err := s.SnapshotAt(ctx, now)
	if err != nil {
		return nil, since, err
	}
	convert := func(m map[string]TimedPayload) changes.Snapshot {
		out := changes.Snapshot{}
		for k, v := range m {
			out[k] = changes.Taken(v)
		}
		return out
	}
	return changes.Compare(convert(from), convert(to)), since, nil
}
