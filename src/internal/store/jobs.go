package store

import (
	"context"
	"database/sql"
	"time"
)

// StartJob also records planner decisions that never enter the running state.
func (s *Store) StartJob(ctx context.Context, run, job, period, state, reason string) (int64, error) {
	now := nowUTC()
	r, e := s.db.ExecContext(ctx, `INSERT INTO job_attempt(run_id,job,period,state,reason,started_at,finished_at)
 VALUES(?,?,?,?,?,?,CASE WHEN ?='running' THEN NULL ELSE ? END)`, run, job, period, state, reason, now, state, now)
	if e != nil {
		return 0, e
	}
	return r.LastInsertId()
}
func (s *Store) FinishJob(ctx context.Context, id int64, state, reason string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE job_attempt SET state=?,reason=?,finished_at=? WHERE id=?`, state, reason, nowUTC(), id)
	return err
}

// HelpAvailable avoids offering a tool after the daily opportunity was spent.
// ReserveHelp is still authoritative if another attempt races the offer.
func (s *Store) HelpAvailable(ctx context.Context, day string) bool {
	var used bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM job_attempt WHERE period=? AND job='ask_for_help')`, day).Scan(&used)
	return err == nil && !used
}

// ReserveHelp consumes one opportunity even on timeout, process loss or
// provider rejection. A single SQLite statement arbitrates concurrent attempts.
func (s *Store) ReserveHelp(ctx context.Context, run, day, reason string) (int64, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO job_attempt(run_id,job,period,state,reason,started_at)
 SELECT ?2,'ask_for_help',?3,'running',?4,?5
 WHERE NOT EXISTS(SELECT 1 FROM job_attempt WHERE period=?3 AND job='ask_for_help')
 AND `+spentSince+` + ?6 <= `+yearlyCap, yearAgo(time.Now()), run, day, reason, nowUTC(), unknownCallUSD)
	if err != nil {
		return 0, err
	}
	if n, err := result.RowsAffected(); err != nil || n == 0 {
		return 0, err
	}
	return result.LastInsertId()
}

// Called only by the next owner of the exclusive run lock.
func (s *Store) RecoverJobs(ctx context.Context) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `UPDATE job_attempt SET state='interrupted',reason='previous waking interrupted',finished_at=? WHERE state='running'`, nowUTC()); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, `UPDATE run SET ended_at=?,outcome='failed',note='previous waking interrupted' WHERE ended_at IS NULL AND trigger IN ('schedule','catchup')`, nowUTC()); e != nil {
		return e
	}
	return tx.Commit()
}

func (s *Store) CompletedToday(ctx context.Context, day string) (map[string]bool, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT DISTINCT job FROM job_attempt WHERE period=? AND state='done'`, day)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	done := map[string]bool{}
	for rows.Next() {
		var job string
		if e = rows.Scan(&job); e != nil {
			return nil, e
		}
		done[job] = true
	}
	return done, rows.Err()
}

// JobCount is how often a job ended in a state in one period.
func (s *Store) JobCount(ctx context.Context, job, state, period string) (n int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM job_attempt WHERE job=? AND state=? AND period=?`, job, state, period).Scan(&n)
	return n, err
}

func (s *Store) LastJob(ctx context.Context, job, state string) (time.Time, string, error) {
	var stamp, period string
	e := s.db.QueryRowContext(ctx, `SELECT started_at,period FROM job_attempt WHERE job=? AND state=? ORDER BY id DESC LIMIT 1`, job, state).Scan(&stamp, &period)
	if e == sql.ErrNoRows {
		return time.Time{}, "", nil
	}
	if e != nil {
		return time.Time{}, "", e
	}
	t, e := time.Parse(timeFmt, stamp)
	return t, period, e
}

// LastDecision is the newest time a job ended in a state, and the reason given.
func (s *Store) LastDecision(ctx context.Context, job, state string) (time.Time, string, error) {
	var stamp, reason string
	err := s.db.QueryRowContext(ctx, `SELECT started_at,reason FROM job_attempt WHERE job=? AND state=? ORDER BY id DESC LIMIT 1`, job, state).Scan(&stamp, &reason)
	if err == sql.ErrNoRows {
		return time.Time{}, "", nil
	}
	if err != nil {
		return time.Time{}, "", err
	}
	t, err := time.Parse(timeFmt, stamp)
	return t, reason, err
}

type JobDecision struct {
	Job    string `json:"job"`
	State  string `json:"state"`
	Reason string `json:"reason"`
}

func (s *Store) LatestPlan(ctx context.Context) ([]JobDecision, error) {
	rows, e := s.db.QueryContext(ctx, `SELECT job,state,reason FROM job_attempt WHERE run_id=(SELECT run_id FROM job_attempt ORDER BY id DESC LIMIT 1) ORDER BY id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []JobDecision
	for rows.Next() {
		var j JobDecision
		if e = rows.Scan(&j.Job, &j.State, &j.Reason); e != nil {
			return nil, e
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// The site samples every five minutes. A gap or a clock step breaks the
// continuous interval. No claim about activity is made across a suspension.
func (s *Store) Pulse(ctx context.Context, now time.Time, eligible bool) error {
	if _, err := s.db.ExecContext(ctx, "INSERT OR IGNORE INTO diary_presence(day) VALUES(?)", now.Local().Format("2006-01-02")); err != nil {
		return err
	}
	if !eligible {
		_, e := s.db.ExecContext(ctx, "DELETE FROM availability")
		return e
	}
	_, e := s.db.ExecContext(ctx, `INSERT INTO availability VALUES(1,?1,?1)
 ON CONFLICT(singleton) DO UPDATE SET since=CASE WHEN ?1-seen BETWEEN 0 AND 420 THEN since ELSE ?1 END,seen=?1`, now.Unix())
	return e
}
func (s *Store) ScheduleLate(ctx context.Context, now time.Time, hours int) bool {
	if hours <= 0 {
		return false
	}
	var since, seen int64
	if s.db.QueryRowContext(ctx, "SELECT since,seen FROM availability").Scan(&since, &seen) != nil || now.Unix()-seen > 420 || now.Unix() < seen {
		return false
	}
	last, _, e := s.LastScheduled(ctx)
	if e != nil {
		return false
	}
	return seen-max(since, last.Unix()) > int64(hours)*2*3600
}
