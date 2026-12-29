package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/life"
)

// Born is when the present ghost moved in: the last reboot of its identity, or
// zero for a ghost that has never been rebooted.
func (s *Store) Born(ctx context.Context) (time.Time, error) {
	var at string
	err := s.db.QueryRowContext(ctx, "SELECT born_at FROM ghost_life ORDER BY id DESC LIMIT 1").Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, at)
}

// BeginLife starts a new ghost. The one before keeps its rows.
func (s *Store) BeginLife(ctx context.Context, note string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "INSERT INTO ghost_life(born_at,note) VALUES(?,?)", nowUTC(), note); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE note_to_self SET deleted_at=?,deleted_why='identity reboot' WHERE deleted_at IS NULL", nowUTC()); err != nil {
		return err
	}
	return tx.Commit()
}

// AddMoments keeps things that happened to the present ghost.
func (s *Store) AddMoments(ctx context.Context, list ...life.Moment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, m := range list {
		if _, err := tx.ExecContext(ctx, `INSERT INTO moment(life,day,kind,about,text) VALUES((SELECT COALESCE(MAX(id),0) FROM ghost_life),?,?,?,?)`,
			m.Day, m.Kind, m.About, m.Text); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Moments are the present ghost's, oldest first, split into those it has
// written a page after and those it has not. Moments of the retired guessing
// game stay in the table and are not told again.
func (s *Store) Moments(ctx context.Context) (past, fresh []life.Moment, err error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,day,kind,about,text,told_at IS NOT NULL FROM moment
 WHERE life=(SELECT COALESCE(MAX(id),0) FROM ghost_life) AND about<>'guesses' ORDER BY id`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var m life.Moment
		var told bool
		if err := rows.Scan(&m.ID, &m.Day, &m.Kind, &m.About, &m.Text, &told); err != nil {
			return nil, nil, err
		}
		if told || m.Kind == life.Hope || m.Kind == life.Like {
			past = append(past, m)
		} else {
			fresh = append(fresh, m)
		}
	}
	return past, fresh, rows.Err()
}

// ToldMoments marks everything up to id as written about.
func (s *Store) ToldMoments(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "UPDATE moment SET told_at=? WHERE told_at IS NULL AND id<=?", nowUTC(), id)
	return err
}
