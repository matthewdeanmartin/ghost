package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
)

type FileMove struct {
	ID       int64
	Area     string
	From, To string
}

func (s *Store) RecordMove(ctx context.Context, run, from, to string, undoID int64) error {
	return s.RecordAreaMove(ctx, "Downloads", run, from, to, undoID)
}

func (s *Store) RecordAreaMove(ctx context.Context, area, run, from, to string, undoID int64) error {
	kind := "move"
	if undoID != 0 {
		kind = "undo"
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO file_move(run_id,from_path,to_path,moved_at,kind,undo_of,area) VALUES(?,?,?,?,?,NULLIF(?,0),?)`, run, from, to, nowUTC(), kind, undoID, area)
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
	rows, err := s.db.QueryContext(ctx, `SELECT id,from_path,to_path,area FROM file_move m WHERE run_id=? AND kind='move' AND NOT EXISTS(SELECT 1 FROM file_move u WHERE u.undo_of=m.id) ORDER BY id DESC`, run)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var moves []FileMove
	for rows.Next() {
		var m FileMove
		if err := rows.Scan(&m.ID, &m.From, &m.To, &m.Area); err != nil {
			return nil, err
		}
		moves = append(moves, m)
	}
	return moves, rows.Err()
}

// RunMoves is what one run moved: the overview's "Done by the ghost" and the
// files page's tidy history.
type RunMoves struct {
	Area   string
	RunID  string
	Moved  int
	Undone int
	Last   string // when the run's last move was made
}

// MovesByRun groups moves since a time by run, newest first.
func (s *Store) MovesByRun(ctx context.Context, since string, limit int) ([]RunMoves, error) {
	return s.AreaMovesByRun(ctx, since, limit, "")
}
func (s *Store) AreaMovesByRun(ctx context.Context, since string, limit int, area string) ([]RunMoves, error) {
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT m.area, m.run_id, COUNT(*), SUM(EXISTS(SELECT 1 FROM file_move u WHERE u.undo_of=m.id)), MAX(m.moved_at)
	    FROM file_move m
	   WHERE m.kind='move' AND m.moved_at >= ?
	     AND (? = '' OR m.area = ?)
	GROUP BY m.run_id, m.area ORDER BY MAX(m.moved_at) DESC LIMIT ?`, since, area, area, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunMoves
	for rows.Next() {
		var r RunMoves
		if err := rows.Scan(&r.Area, &r.RunID, &r.Moved, &r.Undone, &r.Last); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// A previously filed path appearing loose again is a correspondent's decision,
// including a return made in Explorer. Keep it beyond the UI history window.
func (s *Store) DesktopFiled(ctx context.Context, root string) (map[string]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT DISTINCT from_path FROM file_move WHERE area='Desktop' AND kind='move'")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		if strings.EqualFold(filepath.Dir(p), filepath.Clean(root)) {
			out[strings.ToLower(filepath.Base(p))] = true
		}
	}
	return out, rows.Err()
}
