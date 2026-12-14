package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"path/filepath"

	"github.com/matthewdeanmartin/ghost/internal/garden"
)

// Explicit allowlist. A reminder survives its originating run, but cannot
// restore a tool request, approval, delivery, feature flag or scheduled job.
type continuity struct {
	Version   int
	Garden    *garden.Garden
	Open      []reminder
	DiaryDays []string `json:"diaryDays,omitempty"`
}

type reminder struct {
	ID                              int64
	Job, WrittenBy, Body, WrittenAt string
	ReadCount                       int
	LastReadAt                      *string
}

// ExportContinuity uses one SQLite snapshot, including committed WAL rows.
// It never migrates or creates the source database.
func ExportContinuity(path string) ([]byte, error) {
	p := filepath.ToSlash(path)
	if filepath.VolumeName(path) != "" {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p, RawQuery: "mode=ro&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	c := continuity{Version: 1}
	var body string
	var revision int
	err = tx.QueryRow("SELECT revision,body FROM garden WHERE id=1").Scan(&revision, &body)
	if err == nil {
		var g garden.Garden
		if json.Unmarshal([]byte(body), &g) != nil || g.Count != revision || !validGarden(g) {
			return nil, errors.New("invalid garden")
		}
		g.RestoreSlips()
		c.Garden = &g
	} else if err != sql.ErrNoRows {
		return nil, err
	}
	rows, err := tx.Query(`SELECT id,job,written_by,body,written_at,read_count,last_read_at
 FROM note_to_self WHERE deleted_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n reminder
		if err = rows.Scan(&n.ID, &n.Job, &n.WrittenBy, &n.Body, &n.WrittenAt, &n.ReadCount, &n.LastReadAt); err != nil {
			return nil, err
		}
		c.Open = append(c.Open, n)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	days, err := tx.Query("SELECT day FROM diary_presence ORDER BY day")
	if err != nil {
		return nil, err
	}
	defer days.Close()
	for days.Next() {
		var day string
		if err = days.Scan(&day); err != nil {
			return nil, err
		}
		c.DiaryDays = append(c.DiaryDays, day)
	}
	if err = days.Err(); err != nil {
		return nil, err
	}
	return json.Marshal(c)
}

// ImportContinuity runs only on a newly created offline store.
func (s *Store) ImportContinuity(data []byte) error {
	var c continuity
	if json.Unmarshal(data, &c) != nil || c.Version != 1 {
		return errors.New("unsupported memory snapshot")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if g := c.Garden; g != nil {
		if !validGarden(*g) {
			return errors.New("invalid garden")
		}
		b, err := json.Marshal(g)
		if err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO garden(id,revision,body) VALUES(1,?,?)", g.Count, string(b)); err != nil {
			return err
		}
	}
	for _, n := range c.Open {
		if _, err = tx.Exec(`INSERT INTO note_to_self(id,job,written_by,body,written_at,read_count,last_read_at)
 VALUES(?,?,?,?,?,?,?)`, n.ID, n.Job, n.WrittenBy, n.Body, n.WrittenAt, n.ReadCount, n.LastReadAt); err != nil {
			return err
		}
	}
	for _, day := range c.DiaryDays {
		if _, err = tx.Exec("INSERT INTO diary_presence(day) VALUES(?)", day); err != nil {
			return err
		}
	}
	return tx.Commit()
}
