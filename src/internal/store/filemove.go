package store

import (
	"context"
	"database/sql"
)

type FileMove struct {
	ID       int64
	From, To string
}

func (s *Store) RecordMove(ctx context.Context, run, from, to string, undoID int64) error {
	kind := "move"
	if undoID != 0 {
		kind = "undo"
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO file_move(run_id,from_path,to_path,moved_at,kind,undo_of) VALUES(?,?,?,?,?,NULLIF(?,0))`, run, from, to, nowUTC(), kind, undoID)
	return err
}
func (s *Store) MovesToUndo(ctx context.Context, run string) ([]FileMove, error) {
	// A repeat undo is a successful no-op. An unknown run often means the
	// operator is in the other realm; let the CLI show its realm flag.
	var exists bool
	if err := s.db.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM run WHERE run_id=?)", run).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, sql.ErrNoRows
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,from_path,to_path FROM file_move m WHERE run_id=? AND kind='move' AND NOT EXISTS(SELECT 1 FROM file_move u WHERE u.undo_of=m.id) ORDER BY id DESC`, run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var moves []FileMove
	for rows.Next() {
		var m FileMove
		if err := rows.Scan(&m.ID, &m.From, &m.To); err != nil {
			return nil, err
		}
		moves = append(moves, m)
	}
	return moves, rows.Err()
}
