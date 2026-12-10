package store

import (
	"context"
	"database/sql"
	"errors"
)

// ActionCheck is whether a carried-out action worked (S42).
type ActionCheck struct {
	ProposalID int64
	RunID      string
	Verdict    string // worked | failed | unknown
	Evidence   string
	CheckedAt  string
}

func (s *Store) AddActionCheck(ctx context.Context, c ActionCheck) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO action_check (proposal_id, run_id, verdict, evidence, checked_at) VALUES (?,?,?,?,?)`,
		c.ProposalID, c.RunID, c.Verdict, c.Evidence, nowUTC())
	return err
}

// ActionChecks returns every verdict by proposal id.
func (s *Store) ActionChecks(ctx context.Context) (map[int64]ActionCheck, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT proposal_id, run_id, verdict, evidence, checked_at FROM action_check`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]ActionCheck{}
	for rows.Next() {
		var c ActionCheck
		if err := rows.Scan(&c.ProposalID, &c.RunID, &c.Verdict, &c.Evidence, &c.CheckedAt); err != nil {
			return nil, err
		}
		out[c.ProposalID] = c
	}
	return out, rows.Err()
}

// LatestCheckOf is the newest verdict on an action, if any.
func (s *Store) LatestCheckOf(ctx context.Context, action string) (ActionCheck, bool, error) {
	var c ActionCheck
	err := s.db.QueryRowContext(ctx, `
	  SELECT c.proposal_id, c.run_id, c.verdict, c.evidence, c.checked_at
	    FROM action_check c JOIN proposal p ON p.id = c.proposal_id
	   WHERE p.action = ? ORDER BY c.id DESC LIMIT 1`, action).
		Scan(&c.ProposalID, &c.RunID, &c.Verdict, &c.Evidence, &c.CheckedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return c, false, nil
	}
	return c, err == nil, err
}
