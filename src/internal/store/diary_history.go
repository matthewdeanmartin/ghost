package store

import (
	"context"
	"time"
)

// FirstDiaryDay bounds recovery to the history of this installation.
func (s *Store) FirstDiaryDay(ctx context.Context) (string, error) {
	var first string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MIN(day),'') FROM (
	SELECT date(MIN(started_at),'localtime') AS day FROM run WHERE trigger <> 'sim'
	UNION ALL SELECT MIN(day) FROM diary_presence)`).Scan(&first)
	return first, err
}

type DiaryDay struct {
	Present                  bool
	Runs, Readings, Findings int
	Observations             []string
}

func (s *Store) DiaryDay(ctx context.Context, day time.Time) (DiaryDay, error) {
	start, end := day.UTC().Format(timeFmt), day.AddDate(0, 0, 1).UTC().Format(timeFmt)
	var d DiaryDay
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM diary_presence WHERE day=?),
	 count(*), coalesce(sum((SELECT count(*) FROM reading WHERE run_id=r.run_id)),0),
	 coalesce(sum((SELECT count(*) FROM finding WHERE run_id=r.run_id AND voided=0)),0)
	 FROM run r WHERE trigger <> 'sim' AND started_at>=? AND started_at<?`, day.Format("2006-01-02"), start, end).Scan(&d.Present, &d.Runs, &d.Readings, &d.Findings)
	if err != nil {
		return d, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT f.sensor || ': ' || substr(f.body,1,240) FROM finding f JOIN run r ON r.run_id=f.run_id
	WHERE r.trigger <> 'sim' AND r.started_at>=? AND r.started_at<? AND f.voided=0
	ORDER BY CASE f.severity WHEN 'critical' THEN 0 WHEN 'warning' THEN 1 ELSE 2 END,f.id LIMIT 4`, start, end)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			return d, err
		}
		d.Observations = append(d.Observations, line)
	}
	return d, rows.Err()
}
