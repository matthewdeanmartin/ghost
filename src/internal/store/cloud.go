package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func (s *Store) CloudPolicy(ctx context.Context) (mode, provider string, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT mode,provider FROM cloud_policy WHERE id=1").Scan(&mode, &provider)
	if err == sql.ErrNoRows {
		err = nil
	}
	return
}
func (s *Store) SetCloudPolicy(ctx context.Context, mode, provider string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO cloud_policy VALUES(1,?,?) ON CONFLICT(id) DO UPDATE SET mode=excluded.mode,provider=excluded.provider`, mode, provider)
	return err
}

// ErrBudget means a call was refused before anything was sent.
var ErrBudget = errors.New("the yearly budget for hosted models is spent")

// DefaultYearlyUSD applies until someone chooses another amount.
const DefaultYearlyUSD = 5.0

// unknownCallUSD is charged for a call whose cost never arrived. The most
// expensive one-word question costs less than this.
const unknownCallUSD = 0.01

// spentSince counts every hosted call. A cost the provider never reported is
// counted at what the call could have cost, so a lost reply is never free.
const spentSince = `((SELECT total(COALESCE(cost_usd,reserved_usd,0.01)) FROM cloud_call WHERE started_at>=?1)
 + (SELECT total(COALESCE(cost_usd,0.01)) FROM job_attempt WHERE job='ask_for_help' AND started_at>=?1))`

const yearlyCap = `COALESCE((SELECT yearly_usd FROM caretaker_policy WHERE id=1),5.0)`

func yearAgo(now time.Time) string { return now.UTC().AddDate(-1, 0, 0).Format(timeFmt) }

// StartCloud reserves the worst case before a request is sent. One statement
// checks the cap and takes the reservation, so two callers cannot both spend
// the last of it.
func (s *Store) StartCloud(ctx context.Context, name, purpose string, worst float64) (int64, error) {
	row, err := s.db.ExecContext(ctx, `INSERT INTO cloud_call(started_at,model,purpose,status,reserved_usd)
 SELECT ?2,?3,?4,'pending',?5 WHERE `+spentSince+` + ?5 <= `+yearlyCap, yearAgo(time.Now()), nowUTC(), name, purpose, worst)
	if err != nil {
		return 0, err
	}
	if n, err := row.RowsAffected(); err != nil || n == 0 {
		return 0, errors.Join(err, ErrBudget)
	}
	return row.LastInsertId()
}
func (s *Store) EndCloud(ctx context.Context, id int64, status string, in, out int, cost *float64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE cloud_call SET status=?, input_tokens=?, output_tokens=?,cost_usd=? WHERE id=?`, status, in, out, cost, id)
	return err
}

type Expenses struct {
	Calls   int     `json:"calls"`
	Unknown int     `json:"unknown"`
	Input   int     `json:"input"`
	Output  int     `json:"output"`
	Total   float64 `json:"total"`
	Month   float64 `json:"month"`
	Help    int     `json:"help"`
	// Year is the rolling year, unknown costs counted at their worst case.
	Year float64 `json:"year"`
	Cap  float64 `json:"cap"`
}

func (s *Store) Expenses(ctx context.Context, now time.Time) (Expenses, error) {
	var v Expenses
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).UTC().Format(timeFmt)
	err := s.db.QueryRowContext(ctx, `WITH costs AS (
 SELECT started_at,cost_usd,input_tokens,output_tokens,0 AS help FROM cloud_call
 UNION ALL SELECT started_at,cost_usd,0,0,1 FROM job_attempt WHERE job='ask_for_help')
 SELECT count(*),count(*)-count(cost_usd),total(input_tokens),total(output_tokens),total(cost_usd),total(cost_usd) FILTER(WHERE started_at>=?),total(help) FROM costs`, start).Scan(&v.Calls, &v.Unknown, &v.Input, &v.Output, &v.Total, &v.Month, &v.Help)
	if err != nil {
		return v, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT `+spentSince+`,`+yearlyCap, yearAgo(now)).Scan(&v.Year, &v.Cap)
	return v, err
}
