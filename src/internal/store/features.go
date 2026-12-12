package store

import (
	"context"
	"database/sql"
)

func (s *Store) FeatureEnabled(ctx context.Context, key string, fallback bool) (bool, error) {
	var enabled bool
	err := s.db.QueryRowContext(ctx, "SELECT enabled FROM feature_flag WHERE key=?", key).Scan(&enabled)
	if err == sql.ErrNoRows {
		return fallback, nil
	}
	return enabled, err
}

func (s *Store) SetFeatureEnabled(ctx context.Context, key string, enabled bool) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO feature_flag(key, enabled) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET enabled=excluded.enabled`, key, enabled)
	return err
}
