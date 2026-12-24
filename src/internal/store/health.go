package store

import (
	"context"
	"database/sql"
	"strings"
	"time"
)

// QuickCheck runs PRAGMA quick_check and returns "ok" or the first problems.
// Read-only, and bounded: quick_check skips the index-content cross-check
// that makes integrity_check slow on a large file.
func (s *Store) QuickCheck(ctx context.Context) (string, error) {
	rows, err := s.db.QueryContext(ctx, `PRAGMA quick_check(5)`)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var msgs []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return "", err
		}
		msgs = append(msgs, m)
	}
	return strings.Join(msgs, "; "), rows.Err()
}

// LastScheduled is the newest scheduled run that FINISHED, and its outcome.
// The harness sensor uses it to notice a schedule that has silently stopped.
//
// Finished only: the run asking is itself in progress and must not count, and
// a run that was killed mid-flight did not observe anything either.
func (s *Store) LastScheduled(ctx context.Context) (time.Time, string, error) {
	var ts string
	var outcome sql.NullString
	err := s.db.QueryRowContext(ctx,
		`SELECT started_at, outcome FROM run
		  WHERE trigger IN ('schedule','catchup') AND ended_at IS NOT NULL
		  ORDER BY started_at DESC, rowid DESC LIMIT 1`).Scan(&ts, &outcome)
	if err == sql.ErrNoRows {
		return time.Time{}, "", nil
	}
	if err != nil {
		return time.Time{}, "", err
	}
	t, err := time.Parse(timeFmt, ts)
	return t, outcome.String, err
}

// WakeOverdue says whether the site should ask Windows for a wake-up. Task
// Scheduler normally does this alone. This covers what it leaves: a charge too low at
// the appointed hour, a lid closed halfway through, a missed slot that never came
// back. Windows gets half an interval first, which is also the longest that two
// coalesced wakings can push the next one out.
func (s *Store) WakeOverdue(ctx context.Context, now time.Time, hours int) (bool, error) {
	if hours <= 0 {
		return false, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT started_at, ended_at IS NULL OR COALESCE(note,'')='previous waking interrupted' FROM run
 WHERE trigger IN ('schedule','catchup') ORDER BY started_at DESC, rowid DESC LIMIT 2`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var last time.Time
	cut := 0
	for n := 0; rows.Next(); n++ {
		var ts string
		var interrupted bool
		if err := rows.Scan(&ts, &interrupted); err != nil {
			return false, err
		}
		if n == 0 {
			if last, err = time.Parse(timeFmt, ts); err != nil {
				return false, err
			}
		}
		if interrupted && cut == n {
			cut++
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	wait := time.Duration(hours) * time.Hour * 3 / 2
	if cut == 1 { // once is a closed lid; twice running may be the waking's own fault
		wait = 45 * time.Minute
	}
	return now.Sub(last) >= wait, nil
}
