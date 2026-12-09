// Read queries for the admin site.
//
// Every query here is READ-ONLY and every parameter is bound. There is no
// string-built SQL in this file, and no caller-supplied text reaches a JSON
// path or a column name -- see SeriesField for the one place that is tempting
// and why it is refused.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// RunRow is a run as the admin site shows it.
//
// Trigger and Outcome are both exposed deliberately. A SIMULATED run (trigger
// 'sim', S4) must be visually separable from an observation, and a PARTIAL run
// must be separable from a clean one. Hiding either would recreate the exact
// failure the bench spent a day fixing: a system that cannot say "this was not
// a real measurement".
type RunRow struct {
	RunID     string
	Trigger   string
	Outcome   string
	Note      string
	StartedAt string
	EndedAt   string
	Readings  int
	Findings  int
	Letters   int
	Voids     int
	Model     string // as the server reported it; empty for runs before 2026-12-09
	Voice     string
}

func (s *Store) Runs(ctx context.Context, limit int, trigger string) ([]RunRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	// The trigger filter is bound, and an empty string means "any" via the OR
	// rather than by concatenating a WHERE clause.
	rows, err := s.db.QueryContext(ctx, `
	  SELECT r.run_id, r.trigger, COALESCE(r.outcome,''), COALESCE(r.note,''),
	         r.started_at, COALESCE(r.ended_at,''),
	         (SELECT COUNT(*) FROM reading d WHERE d.run_id = r.run_id),
	         (SELECT COUNT(*) FROM finding f WHERE f.run_id = r.run_id),
	         (SELECT COUNT(*) FROM letter l WHERE l.run_id = r.run_id),
	         (SELECT COUNT(*) FROM finding f WHERE f.run_id = r.run_id AND f.voided = 1),
	         COALESCE(r.model,''), COALESCE(r.voice,'')
	    FROM run r
	   WHERE (? = '' OR r.trigger = ?)
	   ORDER BY r.started_at DESC
	   LIMIT ?`, trigger, trigger, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunRow
	for rows.Next() {
		var r RunRow
		if err := rows.Scan(&r.RunID, &r.Trigger, &r.Outcome, &r.Note,
			&r.StartedAt, &r.EndedAt, &r.Readings, &r.Findings, &r.Letters, &r.Voids,
			&r.Model, &r.Voice); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// FindingRow carries the identifiers the model chose alongside the prose.
//
// Stance, Response and Because are the auditable part: "which stance fired,
// which response was picked, and what the model said it was thinking" is
// reviewable without reading a letter. Label is the operator's verdict, or
// empty when they have not said.
type FindingRow struct {
	ID        int64
	RunID     string
	Trigger   string
	Sensor    string
	Severity  string
	Body      string
	Because   string
	Stance    string
	Response  string
	Model     string
	Temp      float64
	Attempt   int
	Voice     string
	WakingID  int64
	Voided    bool
	CreatedAt string
	Label     string // "mattered", "noise", or ""
	Rule      string
}

func (s *Store) Findings(ctx context.Context, limit int, sensor, severity string) ([]FindingRow, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT f.id, f.run_id, r.trigger, f.sensor, f.severity, f.body,
	         COALESCE(f.because,''), COALESCE(f.stance,''), COALESCE(f.response,''),
	         f.model, COALESCE(f.temperature,0), COALESCE(f.attempt,0), COALESCE(f.voice,''),
	         COALESCE(f.waking_id,0), f.voided, f.created_at, COALESCE(f.rule,''),
	         COALESCE((SELECT CASE WHEN l.mattered = 1 THEN 'mattered' ELSE 'noise' END
	                     FROM label l WHERE l.finding_id = f.id
	                    ORDER BY l.labelled_at DESC, l.id DESC LIMIT 1), '')
	    FROM finding f
	    JOIN run r ON r.run_id = f.run_id
	   WHERE (? = '' OR f.sensor = ?)
	     AND (? = '' OR f.severity = ?)
	   ORDER BY f.id DESC
	   LIMIT ?`, sensor, sensor, severity, severity, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []FindingRow
	for rows.Next() {
		var f FindingRow
		var voided int
		if err := rows.Scan(&f.ID, &f.RunID, &f.Trigger, &f.Sensor, &f.Severity, &f.Body,
			&f.Because, &f.Stance, &f.Response, &f.Model, &f.Temp, &f.Attempt, &f.Voice,
			&f.WakingID, &voided, &f.CreatedAt, &f.Rule, &f.Label); err != nil {
			return nil, err
		}
		f.Voided = voided == 1
		out = append(out, f)
	}
	return out, rows.Err()
}

// SensorRow summarises a sensor's recent health.
type SensorRow struct {
	Sensor   string
	Readings int
	Failures int
	LastSeen string
	LastOK   bool
}

func (s *Store) Sensors(ctx context.Context) ([]SensorRow, error) {
	rows, err := s.db.QueryContext(ctx, `
	  SELECT sensor, COUNT(*),
	         SUM(CASE WHEN ok = 0 THEN 1 ELSE 0 END),
	         MAX(taken_at)
	    FROM reading
	   GROUP BY sensor
	   ORDER BY SUM(CASE WHEN ok = 0 THEN 1 ELSE 0 END) DESC, sensor`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SensorRow
	for rows.Next() {
		var r SensorRow
		if err := rows.Scan(&r.Sensor, &r.Readings, &r.Failures, &r.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	for i := range out {
		var ok int
		err := s.db.QueryRowContext(ctx,
			`SELECT ok FROM reading WHERE sensor = ? ORDER BY taken_at DESC LIMIT 1`,
			out[i].Sensor).Scan(&ok)
		if err == nil {
			out[i].LastOK = ok == 1
		}
	}
	return out, rows.Err()
}

// SeriesPoint is one numeric sample for a chart.
type SeriesPoint struct {
	At    time.Time
	Value float64
}

// SeriesField is an ALLOWLIST of (sensor, field) pairs that may be charted.
//
// This exists instead of accepting a JSON path from the query string. Passing
// caller input into json_extract would be a path-injection hole, and worse, it
// would let the UI chart a field that happens to exist today and vanish
// tomorrow -- a chart whose meaning depends on an unversioned payload shape.
//
// Adding a series is a code change. That is the point.
var seriesAllow = map[string]map[string]string{
	"disk":            {"free_pct": "$.volumes[0].free_pct", "used_pct": "$.volumes[0].used_pct"},
	"memory":          {"used_pct": "$.used_pct", "available_mb": "$.available_mb"},
	"uptime":          {"hours": "$.uptime_hours"},
	"docker_state":    {"running": "$.running", "total": "$.total"},
	"winget_outdated": {"count": "$.count"},
	"updates_pending": {"count": "$.count"},
	"battery":         {"percent_left": "$.percent_left"},
}

// SeriesFields reports what may be charted, for the UI to offer.
func SeriesFields() map[string][]string {
	out := map[string][]string{}
	for sensor, fields := range seriesAllow {
		for f := range fields {
			out[sensor] = append(out[sensor], f)
		}
	}
	return out
}

func (s *Store) Series(ctx context.Context, sensor, field string, days int) ([]SeriesPoint, error) {
	fields, ok := seriesAllow[sensor]
	if !ok {
		return nil, fmt.Errorf("sensor %q has no chartable fields", sensor)
	}
	path, ok := fields[field]
	if !ok {
		return nil, fmt.Errorf("field %q is not chartable for %q", field, sensor)
	}
	if days <= 0 || days > 3650 {
		days = 30
	}
	// `path` came from the allowlist above, never from the caller. Everything
	// else is bound.
	rows, err := s.db.QueryContext(ctx, `
	  SELECT taken_at, json_extract(payload, `+quoteIdent(path)+`)
	    FROM reading
	   WHERE sensor = ? AND ok = 1
	     AND taken_at >= datetime('now', ?)
	   ORDER BY taken_at`, sensor, fmt.Sprintf("-%d days", days))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SeriesPoint
	for rows.Next() {
		var ts string
		var v sql.NullFloat64
		if err := rows.Scan(&ts, &v); err != nil {
			return nil, err
		}
		if !v.Valid {
			continue // a missing field is not a zero sample
		}
		t, perr := time.Parse(timeFmt, ts)
		if perr != nil {
			continue
		}
		out = append(out, SeriesPoint{At: t, Value: v.Float64})
	}
	return out, rows.Err()
}

// quoteIdent renders an allowlisted JSON path as a SQL string literal.
//
// Only ever called with a value from seriesAllow. It still escapes, because a
// function that is safe only because of its callers stops being safe the moment
// someone adds a caller.
func quoteIdent(s string) string {
	out := make([]byte, 0, len(s)+2)
	out = append(out, '\'')
	for i := 0; i < len(s); i++ {
		if s[i] == '\'' {
			out = append(out, '\'')
		}
		out = append(out, s[i])
	}
	return string(append(out, '\''))
}
