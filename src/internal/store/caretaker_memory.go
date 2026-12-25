package store

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// CaretakerMemory is one thing the caretaker knows from before. It belongs to
// the job: whichever model holds it next starts with the same ones.
type CaretakerMemory struct {
	ID        int64  `json:"id"`
	About     string `json:"about"` // self, person, house or ghost
	Body      string `json:"body"`
	By        string `json:"by"` // a model, or "you"
	RunID     string `json:"runId"`
	At        string `json:"at"`
	PutAwayAt string `json:"putAwayAt"`
	PutAwayBy string `json:"putAwayBy"`
}

// MemoryAbout is what a memory can be about, in the order they are read.
var MemoryAbout = []string{"self", "person", "house", "ghost"}

// Small enough to be read whole on every visit.
const (
	MaxCaretakerMemories   = 60
	MaxCaretakerMemoryText = 400
)

// ErrMemoryFull means something has to be put away first.
var ErrMemoryFull = errors.New("the caretaker's memory is full; put one away first")

// CaretakerMemories returns the memories in use, or with old also those put away.
func (s *Store) CaretakerMemories(ctx context.Context, old bool) ([]CaretakerMemory, error) {
	q := `SELECT id,about,body,by,run_id,at,COALESCE(put_away_at,''),COALESCE(put_away_by,'') FROM caretaker_memory`
	if !old {
		q += ` WHERE put_away_at IS NULL`
	}
	rows, err := s.db.QueryContext(ctx, q+` ORDER BY put_away_at IS NOT NULL, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CaretakerMemory{}
	for rows.Next() {
		var m CaretakerMemory
		if err := rows.Scan(&m.ID, &m.About, &m.Body, &m.By, &m.RunID, &m.At, &m.PutAwayAt, &m.PutAwayBy); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Remember keeps one memory. Keeping the same words twice is no error and
// changes nothing.
func (s *Store) Remember(ctx context.Context, m CaretakerMemory) error {
	m.Body = strings.TrimSpace(m.Body)
	switch {
	case !slices.Contains(MemoryAbout, m.About):
		return errors.New("a memory is about self, person, house or ghost")
	case m.Body == "" || len(m.Body) > MaxCaretakerMemoryText:
		return errors.New("a memory needs between 1 and 400 bytes of text")
	}
	have, err := s.CaretakerMemories(ctx, false)
	if err != nil {
		return err
	}
	for _, h := range have {
		if strings.EqualFold(h.Body, m.Body) {
			return nil
		}
	}
	if len(have) >= MaxCaretakerMemories {
		return ErrMemoryFull
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO caretaker_memory(about,body,by,run_id,at) VALUES(?,?,?,?,?)`, m.About, m.Body, m.By, m.RunID, nowUTC())
	return err
}

// PutAway stops a memory being read. The row stays, so it can be seen.
func (s *Store) PutAway(ctx context.Context, id int64, by string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE caretaker_memory SET put_away_at=?,put_away_by=? WHERE id=? AND put_away_at IS NULL`, nowUTC(), by, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(err, errors.New("no such memory in use"))
	}
	return nil
}

// HostedUse is what one hosted model has done for one purpose.
type HostedUse struct {
	Model   string  `json:"model"`
	Purpose string  `json:"purpose"`
	Calls   int     `json:"calls"`
	Failed  int     `json:"failed"`
	Input   int     `json:"input"`
	Output  int     `json:"output"`
	Cost    float64 `json:"cost"`
	LastAt  string  `json:"lastAt"`
}

// HostedUses sums the ledger by model and purpose.
func (s *Store) HostedUses(ctx context.Context) ([]HostedUse, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT model,purpose,count(*),count(*) FILTER(WHERE status='failed'),
 CAST(total(input_tokens) AS INTEGER),CAST(total(output_tokens) AS INTEGER),total(cost_usd),max(started_at)
 FROM cloud_call GROUP BY model,purpose ORDER BY max(started_at) DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HostedUse{}
	for rows.Next() {
		var u HostedUse
		if err := rows.Scan(&u.Model, &u.Purpose, &u.Calls, &u.Failed, &u.Input, &u.Output, &u.Cost, &u.LastAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// KindRecord is how one kind of waking has gone.
type KindRecord struct {
	Kind     string
	Wakings  int
	Attempts int
	Refused  int // attempts Go did not accept
	Lost     int // wakings that ended with nothing accepted
	LastAt   string
	LastID   int64
	LastBy   string
}

// KindRecords sums every waking by kind.
func (s *Store) KindRecords(ctx context.Context) ([]KindRecord, error) {
	rows, err := s.db.QueryContext(ctx, `WITH tries AS (
 SELECT waking_id,count(*) n,sum(accepted) ok FROM utterance GROUP BY waking_id), t AS (
 SELECT w.id,w.sensor,w.started_at,COALESCE(w.model,'') model,COALESCE(tries.n,0) n,COALESCE(tries.ok,0) ok
 FROM waking w LEFT JOIN tries ON tries.waking_id=w.id)
 SELECT sensor,count(*),sum(n),sum(n-ok),sum(ok=0),max(started_at),
 (SELECT id FROM t l WHERE l.sensor=t.sensor ORDER BY id DESC LIMIT 1),
 (SELECT model FROM t l WHERE l.sensor=t.sensor ORDER BY id DESC LIMIT 1)
 FROM t GROUP BY sensor ORDER BY count(*) DESC,sensor`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KindRecord
	for rows.Next() {
		var k KindRecord
		if err := rows.Scan(&k.Kind, &k.Wakings, &k.Attempts, &k.Refused, &k.Lost, &k.LastAt, &k.LastID, &k.LastBy); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}
