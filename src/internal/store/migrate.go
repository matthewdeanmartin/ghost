package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// added lists columns introduced after a table was first created.
//
// schema.sql is CREATE TABLE IF NOT EXISTS, which never alters an existing
// table, so a column added there alone would exist in fresh databases and be
// missing from the operator's. Every added column is listed here instead, and
// migrate adds whichever are absent. ADD COLUMN does not fire the append-only
// triggers: no existing row is rewritten, old rows simply read NULL.
//
// Append to this list; never edit or reorder an entry.
var added = []struct{ table, column, decl string }{
	// 2026-12-09, provenance. "From the admin UI, I can't tell who generated
	// any step." model is what the server REPORTED; model_configured is what
	// config asked for; they differ exactly when a swap went unnoticed.
	{"run", "model", "TEXT"},
	{"run", "voice", "TEXT"},
	{"waking", "model_configured", "TEXT"},
	{"waking", "voice", "TEXT"},
	// The retry ladder samples at 0.0, 0.35, 0.8. An accepted third attempt
	// came from a much hotter model than the first, and nothing said so.
	{"utterance", "temperature", "REAL"},
	{"finding", "waking_id", "INTEGER"},
	{"finding", "temperature", "REAL"},
	{"finding", "attempt", "INTEGER"},
	{"finding", "voice", "TEXT"},
	// S18: a finding concluded by a rule, not written by a model. model is
	// empty on those; rule names the expertise that settled it.
	{"finding", "rule", "TEXT"},
	// S19: an approved proposal the ghost has carried out (or refused to,
	// and why). Approval is the operator's decision; this is the act.
	{"proposal", "done_at", "TEXT"},
	{"proposal", "done_note", "TEXT"},
	// S22: what the server's prompt cache did for each attempt -- tokens
	// served from cache, and tokens read fresh.
	{"utterance", "cache_tok", "INTEGER"},
	{"utterance", "fresh_tok", "INTEGER"},
	// S25: the server's time to read the fresh tokens, for what the cache saved.
	{"utterance", "prompt_ms", "REAL"},
	{"suggestion", "description", "TEXT"},
	{"file_move", "area", "TEXT NOT NULL DEFAULT 'Downloads'"},
	{"note_to_self", "job", "TEXT NOT NULL DEFAULT ''"},
	{"job_attempt", "cost_usd", "REAL"},
	// 2026-12-22: what a hosted call could cost at worst, held until it is billed.
	{"cloud_call", "reserved_usd", "REAL"},
	// 2026-12-23: the parts of a caretaker's reply that Go could not use.
	{"caretaker_visit", "dropped", "TEXT NOT NULL DEFAULT '[]'"},
}

func migrate(db *sql.DB) error {
	for _, a := range added {
		have, err := hasColumn(db, a.table, a.column)
		if err != nil {
			return err
		}
		if have {
			continue
		}
		// Identifiers come from the literal table above, never from input.
		if _, err := db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", a.table, a.column, a.decl)); err != nil {
			return fmt.Errorf("add %s.%s: %w", a.table, a.column, err)
		}
	}
	return nil
}

func hasColumn(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, rows.Err()
}

// SetRunModel records which weights and which voice this run used.
//
// Written separately from StartRun because the run row must exist before any
// work happens (see StartRun), and asking the server what it has loaded is
// work that can fail.
func (s *Store) SetRunModel(ctx context.Context, runID, model, voice string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE run SET model = ?, voice = ? WHERE run_id = ?`, nullIfEmpty(model), nullIfEmpty(voice), runID)
	return err
}

// Shell is what was answering most recently: the newest run that recorded a
// model. The admin site shows the LIVE server alongside this, because the two
// disagreeing is itself worth seeing.
type Shell struct {
	Model string
	Voice string
	At    time.Time
}

func (s *Store) LastShell(ctx context.Context) (Shell, bool, error) {
	var sh Shell
	var at string
	err := s.db.QueryRowContext(ctx, `
	  SELECT COALESCE(model,''), COALESCE(voice,''), started_at
	    FROM run WHERE model IS NOT NULL
	   ORDER BY started_at DESC LIMIT 1`).Scan(&sh.Model, &sh.Voice, &at)
	if err == sql.ErrNoRows {
		return sh, false, nil
	}
	if err != nil {
		return sh, false, err
	}
	sh.At, _ = time.Parse(timeFmt, at)
	return sh, true, nil
}

func nullIfZero(n int64) any {
	if n == 0 {
		return nil
	}
	return n
}
