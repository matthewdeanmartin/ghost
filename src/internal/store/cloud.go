package store

import (
	"context"
	"database/sql"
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
func (s *Store) StartCloud(ctx context.Context, name, purpose string) (int64, error) {
	row, err := s.db.ExecContext(ctx, `INSERT INTO cloud_call(started_at,model,purpose,status) VALUES(?,?,?,'pending')`, nowUTC(), name, purpose)
	if err != nil {
		return 0, err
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
}

func (s *Store) Expenses(ctx context.Context, now time.Time) (Expenses, error) {
	var v Expenses
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).UTC().Format(timeFmt)
	err := s.db.QueryRowContext(ctx, `WITH costs AS (
 SELECT started_at,cost_usd,input_tokens,output_tokens,0 AS help FROM cloud_call
 UNION ALL SELECT started_at,cost_usd,0,0,1 FROM job_attempt WHERE job='ask_for_help')
 SELECT count(*),count(*)-count(cost_usd),total(input_tokens),total(output_tokens),total(cost_usd),total(cost_usd) FILTER(WHERE started_at>=?),total(help) FROM costs`, start).Scan(&v.Calls, &v.Unknown, &v.Input, &v.Output, &v.Total, &v.Month, &v.Help)
	return v, err
}
