package store

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
)

// NoteToSelf is a message one waking left for a later one. See schema.sql.
type NoteToSelf struct {
	ID         int64
	RunID      string
	WakingID   int64
	WrittenBy  string
	Job        string
	Body       string
	WrittenAt  string
	ReadCount  int
	LastReadAt string
	DeletedAt  string
	DeletedWhy string
}

// MaxNoteToSelf bounds one note. A note is a line or two for a later self,
// not a diary entry; a model that writes pages here has looped.
const MaxNoteToSelf = 500

func (s *Store) AddNoteToSelf(ctx context.Context, n NoteToSelf) (int64, error) {
	n.Body = strings.TrimSpace(n.Body)
	if n.Body == "" {
		return 0, errors.New("note to self: empty")
	}
	if len(n.Body) > MaxNoteToSelf {
		return 0, errors.New("note to self: longer than a note")
	}
	if n.WrittenBy == "" {
		n.WrittenBy = "go"
	}
	if n.WrittenAt == "" {
		n.WrittenAt = nowUTC()
	}
	// Replaying an accepted tool request in the same waking keeps one record.
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO note_to_self (run_id, waking_id, written_by, body, written_at, job) SELECT ?,?,?,?,?,? WHERE NOT EXISTS (SELECT 1 FROM note_to_self WHERE waking_id=? AND body=?)`,
		nullIfEmpty(n.RunID), nullIfZero(n.WakingID), n.WrittenBy, n.Body, n.WrittenAt, n.Job, nullIfZero(n.WakingID), n.Body)
	if err != nil {
		return 0, err
	}
	if count, err := res.RowsAffected(); err != nil {
		return 0, err
	} else if count == 0 {
		var id int64
		err = s.db.QueryRowContext(ctx, "SELECT id FROM note_to_self WHERE waking_id=? AND body=? ORDER BY id LIMIT 1", n.WakingID, n.Body).Scan(&id)
		return id, err
	}
	return res.LastInsertId()
}

// NotesToSelf returns the notes not yet put away, oldest first. With all,
// the put-away ones too (the admin site's view, not the ghost's).
func (s *Store) NotesToSelf(ctx context.Context, all bool, limit int) ([]NoteToSelf, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT id, COALESCE(run_id,''), COALESCE(waking_id,0), written_by, body, written_at, job,
	         read_count, COALESCE(last_read_at,''), COALESCE(deleted_at,''), COALESCE(deleted_why,'')
	    FROM note_to_self WHERE (? OR (deleted_at IS NULL AND job='')) ORDER BY (deleted_at IS NULL) DESC, id DESC LIMIT ?`, all, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NoteToSelf
	for rows.Next() {
		var n NoteToSelf
		if err := rows.Scan(&n.ID, &n.RunID, &n.WakingID, &n.WrittenBy, &n.Body, &n.WrittenAt, &n.Job,
			&n.ReadCount, &n.LastReadAt, &n.DeletedAt, &n.DeletedWhy); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	slices.SortFunc(out, func(a, b NoteToSelf) int { return cmp.Compare(a.ID, b.ID) })
	return out, rows.Err()
}

// MarkNotesRead records that these notes were put in front of a waking.
func (s *Store) MarkNotesRead(ctx context.Context, ids []int64) error {
	for _, id := range ids {
		if _, err := s.db.ExecContext(ctx,
			`UPDATE note_to_self SET read_count = read_count + 1, last_read_at = ? WHERE id = ?`, nowUTC(), id); err != nil {
			return err
		}
	}
	return nil
}

// PutAwayNote retires a note: it stops being shown, and the record says why.
func (s *Store) PutAwayNote(ctx context.Context, id int64, why string) error {
	if strings.TrimSpace(why) == "" {
		return errors.New("put away: say why")
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE note_to_self SET deleted_at = ?, deleted_why = ? WHERE id = ? AND deleted_at IS NULL`, nowUTC(), why, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("put away: no open note with that id")
	}
	return nil
}
