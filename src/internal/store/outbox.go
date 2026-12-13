package store

import (
	"context"
	"database/sql"
	"time"
)

type PendingLetter struct {
	RunID, MessageID, Subject string
	Body                      []byte
}

func (s *Store) QueueLetter(ctx context.Context, l PendingLetter) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO outbox(message_id,run_id,subject,body) VALUES(?,?,?,?)", l.MessageID, l.RunID, l.Subject, l.Body)
	return err
}
func (s *Store) PendingLetters(ctx context.Context) ([]PendingLetter, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT run_id,message_id,subject,body FROM outbox ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var letters []PendingLetter
	for rows.Next() {
		var l PendingLetter
		if err = rows.Scan(&l.RunID, &l.MessageID, &l.Subject, &l.Body); err != nil {
			return nil, err
		}
		letters = append(letters, l)
	}
	return letters, rows.Err()
}
func (s *Store) ConfirmLetter(ctx context.Context, id, path string) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `INSERT INTO letter(run_id,message_id,subject,path,created_at)
 SELECT run_id,message_id,subject,?,? FROM outbox WHERE message_id=?`, path, nowUTC(), id); e != nil {
		return e
	}
	if _, e = tx.ExecContext(ctx, "DELETE FROM outbox WHERE message_id=?", id); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *Store) LastWeekly(ctx context.Context) (time.Time, error) {
	var stamp string
	e := s.db.QueryRowContext(ctx, `SELECT created_at FROM letter WHERE subject LIKE '%[ghost] the week' ORDER BY id DESC LIMIT 1`).Scan(&stamp)
	if e == sql.ErrNoRows {
		return time.Time{}, nil
	}
	if e != nil {
		return time.Time{}, e
	}
	return time.Parse(timeFmt, stamp)
}
