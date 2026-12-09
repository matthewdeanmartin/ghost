package store

import (
	"context"
	"database/sql"
)

// Queries behind the conversation map (admin site, S14). Read-only.

// RunMap is everything one run's map shows.
type RunMap struct {
	Run       RunRow
	Readings  int
	Failed    int
	Wakings   []WakingSummary
	Letters   []string // subjects
	Findings  map[int64]string
	Sensorset []string // sensors read, in order
	Ruled     []RuledSummary
}

// RuledSummary is a finding the expert rules concluded (S18).
type RuledSummary struct {
	Sensor, Rule, Severity string
}

// WakingSummary is one waking with its attempts' outcomes.
type WakingSummary struct {
	ID       int64
	Sensor   string
	Attempts []AttemptSummary
}

type AttemptSummary struct {
	Attempt  int
	Temp     float64
	Accepted bool
	Reason   string
	InTok    int
	OutTok   int
}

// FindingForWaking returns the severity of the finding a waking produced.
func (s *Store) FindingForWaking(ctx context.Context, wakingID int64) (string, bool, error) {
	var sev string
	err := s.db.QueryRowContext(ctx, `SELECT severity FROM finding WHERE waking_id=? LIMIT 1`, wakingID).Scan(&sev)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	return sev, err == nil, err
}

// RunMapFor collects one run. ok is false when the run does not exist.
func (s *Store) RunMapFor(ctx context.Context, runID string) (RunMap, bool, error) {
	m := RunMap{Findings: map[int64]string{}}
	runs, err := s.Runs(ctx, 500, "")
	if err != nil {
		return m, false, err
	}
	found := false
	for _, r := range runs {
		if r.RunID == runID {
			m.Run, found = r, true
			break
		}
	}
	if !found {
		return m, false, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT sensor, ok FROM reading WHERE run_id=? ORDER BY id`, runID)
	if err != nil {
		return m, true, err
	}
	for rows.Next() {
		var name string
		var ok bool
		if err := rows.Scan(&name, &ok); err != nil {
			rows.Close()
			return m, true, err
		}
		m.Readings++
		if !ok {
			m.Failed++
		}
		m.Sensorset = append(m.Sensorset, name)
	}
	rows.Close()

	rows, err = s.db.QueryContext(ctx, `
	  SELECT w.id, w.sensor, u.attempt, COALESCE(u.temperature,0), u.accepted, COALESCE(u.reject_reason,''),
	         COALESCE(u.prompt_tok,0), COALESCE(u.out_tok,0)
	    FROM waking w LEFT JOIN utterance u ON u.waking_id = w.id
	   WHERE w.run_id=? ORDER BY w.id, u.attempt`, runID)
	if err != nil {
		return m, true, err
	}
	idx := map[int64]int{}
	for rows.Next() {
		var id int64
		var sensor string
		var a sql.NullInt64
		var at AttemptSummary
		var acc sql.NullBool
		if err := rows.Scan(&id, &sensor, &a, &at.Temp, &acc, &at.Reason, &at.InTok, &at.OutTok); err != nil {
			rows.Close()
			return m, true, err
		}
		i, seen := idx[id]
		if !seen {
			idx[id] = len(m.Wakings)
			i = len(m.Wakings)
			m.Wakings = append(m.Wakings, WakingSummary{ID: id, Sensor: sensor})
		}
		if a.Valid {
			at.Attempt, at.Accepted = int(a.Int64), acc.Bool
			m.Wakings[i].Attempts = append(m.Wakings[i].Attempts, at)
		}
	}
	rows.Close()

	rows, err = s.db.QueryContext(ctx, `SELECT waking_id, severity FROM finding WHERE run_id=? AND waking_id IS NOT NULL`, runID)
	if err != nil {
		return m, true, err
	}
	for rows.Next() {
		var id int64
		var sev string
		if err := rows.Scan(&id, &sev); err != nil {
			rows.Close()
			return m, true, err
		}
		m.Findings[id] = sev
	}
	rows.Close()

	rows, err = s.db.QueryContext(ctx, `SELECT sensor, rule, severity FROM finding WHERE run_id=? AND rule IS NOT NULL ORDER BY id`, runID)
	if err != nil {
		return m, true, err
	}
	for rows.Next() {
		var r RuledSummary
		if err := rows.Scan(&r.Sensor, &r.Rule, &r.Severity); err != nil {
			rows.Close()
			return m, true, err
		}
		m.Ruled = append(m.Ruled, r)
	}
	rows.Close()

	rows, err = s.db.QueryContext(ctx, `SELECT subject FROM letter WHERE run_id=? ORDER BY id`, runID)
	if err != nil {
		return m, true, err
	}
	defer rows.Close()
	for rows.Next() {
		var subj string
		if err := rows.Scan(&subj); err != nil {
			return m, true, err
		}
		m.Letters = append(m.Letters, subj)
	}
	return m, true, rows.Err()
}
