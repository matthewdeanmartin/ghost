package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Guess is one turn of the ghost's game about its own body.
type Guess struct {
	ID         int64   `json:"id"`
	Day        string  `json:"day"`
	Metric     string  `json:"metric"`
	Label      string  `json:"label"`
	Unit       string  `json:"unit"`
	Was        float64 `json:"was"`
	Options    string  `json:"options"`
	Choice     string  `json:"choice"`
	Model      string  `json:"model"`
	Became     float64 `json:"became"`
	SettledDay string  `json:"settledDay"`
	Outcome    string  `json:"outcome"` // right, wrong, same or "" while open
	AskedAt    string  `json:"askedAt"`
}

func (s *Store) AddGuess(ctx context.Context, g Guess) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO guess(day,metric,label,unit,was,options,choice,model,asked_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		g.Day, g.Metric, g.Label, g.Unit, g.Was, g.Options, g.Choice, g.Model, nowUTC())
	return err
}

// SettleGuess writes a result once. A settled guess never changes.
func (s *Store) SettleGuess(ctx context.Context, id int64, became float64, day, outcome string) error {
	r, err := s.db.ExecContext(ctx, `UPDATE guess SET became=?,settled_day=?,outcome=? WHERE id=? AND outcome IS NULL`, became, day, outcome, id)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil || n != 1 {
		return errors.Join(err, errors.New("guess already settled"))
	}
	return nil
}

// Guesses returns the newest n, newest first.
func (s *Store) Guesses(ctx context.Context, n int) ([]Guess, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,day,metric,label,unit,was,options,choice,model,became,COALESCE(settled_day,''),COALESCE(outcome,''),asked_at
 FROM guess ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Guess{}
	for rows.Next() {
		var g Guess
		var became sql.NullFloat64
		if err := rows.Scan(&g.ID, &g.Day, &g.Metric, &g.Label, &g.Unit, &g.Was, &g.Options, &g.Choice, &g.Model, &became, &g.SettledDay, &g.Outcome, &g.AskedAt); err != nil {
			return nil, err
		}
		g.Became = became.Float64
		out = append(out, g)
	}
	return out, rows.Err()
}

// GuessRecord is the score, with the score of always giving one answer beside
// it. Without that, a lucky habit looks like learning.
func GuessRecord(list []Guess) string {
	right, wrong, more, less := 0, 0, 0, 0
	for _, q := range list {
		switch q.Outcome {
		case "right":
			right++
		case "wrong":
			wrong++
		default:
			continue
		}
		if q.Became > q.Was {
			more++
		} else {
			less++
		}
	}
	if right+wrong == 0 {
		return "no guess has been settled yet."
	}
	return fmt.Sprintf("%d right of %d. Always giving the luckier single answer would have scored %d.", right, right+wrong, max(more, less))
}
