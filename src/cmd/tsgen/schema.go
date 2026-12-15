package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

type column struct {
	Name, Type string
	PK         int
	Required   bool
}
type link struct {
	From, Target, To string
	Logical          bool
}
type dbIndex struct {
	Name    string
	Unique  bool
	Columns []string
}
type entity struct {
	Name    string
	Columns []column
	Links   []link
	Indexes []dbIndex
}

// Open only a fresh database. Never consult the operator's config or state.
func diagram() ([]byte, error) {
	dir, err := os.MkdirTemp("", "ghost-schema-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "empty.db")
	st, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	if err = st.Close(); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return metadata(db)
}

func collect[T any](db *sql.DB, q string, scan func(*sql.Rows, *T) error, args ...any) ([]T, error) {
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []T{}
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func metadata(db *sql.DB) ([]byte, error) {
	// These run IDs are recorded by the application without a REFERENCES clause.
	logical := []string{"job_attempt", "reading", "finding", "outbox", "letter", "proposal", "execution", "label"}
	tables, err := collect(db, `SELECT name FROM sqlite_schema WHERE type='table' AND name NOT GLOB 'sqlite_*' ORDER BY name`, func(r *sql.Rows, t *entity) error { return r.Scan(&t.Name) })
	if err != nil {
		return nil, err
	}
	for i := range tables {
		t := &tables[i]
		t.Columns, err = collect(db, `SELECT name,type,pk,"notnull" FROM pragma_table_xinfo(?) ORDER BY cid`, func(r *sql.Rows, c *column) error { return r.Scan(&c.Name, &c.Type, &c.PK, &c.Required) }, t.Name)
		if err != nil {
			return nil, err
		}
		t.Links, err = collect(db, `SELECT "from","table",coalesce("to",'PRIMARY KEY') FROM pragma_foreign_key_list(?) ORDER BY id,seq`, func(r *sql.Rows, l *link) error { return r.Scan(&l.From, &l.Target, &l.To) }, t.Name)
		if err != nil {
			return nil, err
		}
		if t.Name == "finding" && !slices.ContainsFunc(t.Links, func(l link) bool { return l.From == "waking_id" }) {
			t.Links = append(t.Links, link{"waking_id", "waking", "id", true})
		}
		if slices.Contains(logical, t.Name) {
			if !slices.ContainsFunc(t.Columns, func(c column) bool { return c.Name == "run_id" }) {
				return nil, fmt.Errorf("review %s.run_id", t.Name)
			}
			if !slices.ContainsFunc(t.Links, func(l link) bool { return l.From == "run_id" }) {
				t.Links = append(t.Links, link{"run_id", "run", "run_id", true})
			}
		}
		t.Indexes, err = collect(db, `SELECT name,"unique" FROM pragma_index_list(?) ORDER BY name`, func(r *sql.Rows, x *dbIndex) error { return r.Scan(&x.Name, &x.Unique) }, t.Name)
		if err != nil {
			return nil, err
		}
		for j := range t.Indexes {
			x := &t.Indexes[j]
			x.Columns, err = collect(db, `SELECT coalesce(name,'(expression)') FROM pragma_index_info(?) ORDER BY seqno`, func(r *sql.Rows, s *string) error { return r.Scan(s) }, x.Name)
			if err != nil {
				return nil, err
			}
		}
	}
	return json.MarshalIndent(tables, "", "  ")
}
