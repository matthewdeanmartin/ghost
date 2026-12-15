package store

import (
	"context"
	"time"
)

// NULL means no provider cost was reported. Never count a timeout as free.
func (s *Store) FinishHelp(ctx context.Context, id int64, state, reason string, cost *float64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE job_attempt SET state=?,reason=?,cost_usd=?,finished_at=? WHERE job='ask_for_help' AND id=?`, state, reason, cost, nowUTC(), id)
	return err
}

type HelpUsage struct {
	Attempts  int     `json:"attempts"`
	Decisions int     `json:"decisions"`
	Unpriced  int     `json:"unpriced"`
	Cost      float64 `json:"cost"`
	UsedToday bool    `json:"usedToday"`
}

func (s *Store) HelpUsage(ctx context.Context, now time.Time) (HelpUsage, error) {
	var u HelpUsage
	today := now.Format(time.DateOnly)
	err := s.db.QueryRowContext(ctx, `SELECT count(*),count(*) FILTER (WHERE state='done'),count(*)-count(cost_usd),coalesce(sum(cost_usd),0),count(*) FILTER (WHERE period=?)>0
 FROM job_attempt WHERE job='ask_for_help' AND period BETWEEN ? AND ?`, today, now.AddDate(0, 0, -29).Format(time.DateOnly), today).Scan(&u.Attempts, &u.Decisions, &u.Unpriced, &u.Cost, &u.UsedToday)
	return u, err
}
