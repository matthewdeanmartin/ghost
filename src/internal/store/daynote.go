package store

import (
	"context"
	"errors"
	"strings"
)

// DayNote is the reflection's note to the correspondent. See schema.sql.
type DayNote struct {
	ID        int64
	RunID     string
	Body      string
	Model     string
	Voice     string
	WrittenAt string
}

func (s *Store) AddDayNote(ctx context.Context, n DayNote) error {
	n.Body = strings.TrimSpace(n.Body)
	if n.Body == "" {
		return errors.New("day note: empty")
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO day_note (run_id, body, model, voice, written_at) VALUES (?,?,?,?,?)`,
		n.RunID, n.Body, n.Model, n.Voice, nowUTC())
	return err
}

// DayNotes returns the newest n notes, newest first.
func (s *Store) DayNotes(ctx context.Context, n int) ([]DayNote, error) {
	if n <= 0 || n > 500 {
		n = 10
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_id, body, model, voice, written_at FROM day_note ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DayNote
	for rows.Next() {
		var d DayNote
		if err := rows.Scan(&d.ID, &d.RunID, &d.Body, &d.Model, &d.Voice, &d.WrittenAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
