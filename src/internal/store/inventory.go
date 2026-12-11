package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
)

// One row per measured transition. The latest revision is the open issue
// while it has differences. Rechecking an unchanged snapshot appends nothing.
func (s *Store) ObserveInventory(ctx context.Context, scope string, p inventory.Snapshot, endpoint string) (inventory.State, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return inventory.State{}, err
	}
	defer tx.Rollback()
	var data string
	var old inventory.State
	err = tx.QueryRowContext(ctx, "SELECT state FROM inventory_event WHERE scope=? AND project=? ORDER BY revision DESC LIMIT 1", scope, p.Project).Scan(&data)
	if err == nil {
		if err = json.Unmarshal([]byte(data), &old); err != nil {
			return old, err
		}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return old, err
	}
	next := inventory.Advance(old, p, endpoint)
	if next.Revision != old.Revision {
		encoded, err := json.Marshal(next)
		if err != nil {
			return old, err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO inventory_event(scope,project,revision,state,observed_at) VALUES(?,?,?,?,?)", scope, p.Project, next.Revision, string(encoded), nowUTC())
		if err != nil {
			return old, err
		}
	}
	return next, tx.Commit()
}
func (s *Store) ReviewedInventory(ctx context.Context, scope, project string, revision int, decision string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE inventory_event SET state=json_set(state,'$.Reviewed',json('true'),'$.LastDecision',?) WHERE scope=? AND project=? AND revision=? AND json_extract(state,'$.Reviewed')=0`, decision, scope, project, revision)
	return err
}
