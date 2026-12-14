package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/matthewdeanmartin/ghost/internal/garden"
)

func validGarden(g garden.Garden) bool {
	return len(g.Pots) == 3 && g.Page >= 0 && g.Count >= 1 && len(g.Visits) > 0
}

func (s *Store) Garden(ctx context.Context) (garden.Garden, error) {
	var body string
	err := s.db.QueryRowContext(ctx, "SELECT body FROM garden WHERE id=1").Scan(&body)
	if err == sql.ErrNoRows {
		return garden.New(), nil
	}
	if err != nil {
		return garden.Garden{}, err
	}
	var g garden.Garden
	if err = json.Unmarshal([]byte(body), &g); err != nil {
		return g, err
	}
	if !validGarden(g) {
		return g, errors.New("invalid garden state")
	}
	g.RestoreSlips()
	return g, nil
}

// The operator can pause during inference. Recheck the flag and revision
// in the statement that publishes the receipt and its effects.
func (s *Store) SaveGarden(ctx context.Context, g garden.Garden) error {
	b, err := json.Marshal(g)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, `INSERT INTO garden(id,revision,body)
 SELECT 1,?,? WHERE COALESCE((SELECT enabled FROM feature_flag WHERE key='garden'),1)=1
 AND COALESCE((SELECT revision FROM garden WHERE id=1),0)=?
 ON CONFLICT(id) DO UPDATE SET revision=excluded.revision,body=excluded.body`, g.Count, string(b), g.Count-1)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("garden paused or changed")
	}
	return nil
}
