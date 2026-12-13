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
