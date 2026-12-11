package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// A Waking is a moment the BOT was awake, as opposed to a run.
//
// THE DISTINCTION, which is the operator's and is sharper than it first looks:
// a run is a wake-up of the SCHEDULER. Since the calm-day gate landed, a calm
// run reads nineteen sensors, consults the model zero times and sends nothing
// -- so most runs contain no conversation at all. Only a waking does.
type Waking struct {
	ID      int64
	RunID   string
	Sensor  string
	Started time.Time
	Ended   time.Time
	Prompt  string
	Grammar string
	Model   string // what the server reported as loaded
	// Configured is what config asked for. Shown beside Model; the two
	// differing is how an unnoticed model swap becomes visible.
	Configured string
	Voice      string
	Attempts   int
}

// PromptSeparator joins the system message and the user turn in
// Waking.Prompt. The admin site splits on it to tell the two apart.
const PromptSeparator = "\n\n---\n\n"

// An Utterance is one thing the model said, INCLUDING what was refused.
type Utterance struct {
	ID        int64
	WakingID  int64
	Attempt   int
	Raw       string
	Accepted  bool
	Reason    string
	PromptTok int
	OutTok    int
	GenTokS   float64
	// CacheTok and FreshTok are the server's prompt-cache accounting (S22):
	// prompt tokens served from cache, and read fresh. Zero when unreported.
	CacheTok, FreshTok int
	// PromptMs is the server's time to read FreshTok (S25).
	PromptMs float64
	// Temp is the sampling temperature of this attempt. The retry ladder
	// climbs, so attempts in one waking are not sampled alike.
	Temp   float64
	SaidAt time.Time
}

// BeginWaking records that the bot was woken, and what it was told.
//
// THE PROMPT IS STORED AS SENT, which is the operator's rule:
//
//	"Total outputs of a tool should not be stored, but the stuff given to the
//	 bot. e.g. if ls returns a gb, we store what we told the bot."
//
// The prompt is the right artifact and not merely the cheap one. It is already
// scrubbed, already summarised, and already bounded by the context window --
// so it is simultaneously the smallest record and the most faithful one. The
// upstream payload is neither: unbounded, possibly containing material the
// scrubber stripped on the way to the prompt, and not what the model saw.
//
// The test of this record is that "what did the bot know?" must be answerable
// from storage alone, with nothing re-run.
func (s *Store) BeginWaking(ctx context.Context, w Waking) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
	  INSERT INTO waking(run_id, sensor, started_at, prompt, prompt_bytes, grammar, model,
	                     model_configured, voice, attempts)
	  VALUES(?,?,?,?,?,?,?,?,?,0)`,
		w.RunID, w.Sensor, w.Started.UTC().Format(timeFmt),
		w.Prompt, len(w.Prompt), w.Grammar, w.Model,
		nullIfEmpty(w.Configured), nullIfEmpty(w.Voice))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AddUtterance appends one attempt. Append-only, enforced by a trigger: a
// transcript that can be rewritten is not evidence.
func (s *Store) AddUtterance(ctx context.Context, u Utterance) error {
	_, err := s.db.ExecContext(ctx, `
	  INSERT INTO utterance(waking_id, attempt, raw_text, accepted, reject_reason,
	                        prompt_tok, out_tok, gen_tok_s, said_at, temperature,
	                        cache_tok, fresh_tok, prompt_ms)
	  VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		u.WakingID, u.Attempt, u.Raw, boolInt(u.Accepted), nullIfEmpty(u.Reason),
		u.PromptTok, u.OutTok, u.GenTokS, time.Now().UTC().Format(timeFmt), u.Temp,
		u.CacheTok, u.FreshTok, u.PromptMs)
	return err
}

// EndWaking closes the record.
func (s *Store) EndWaking(ctx context.Context, id int64, attempts int) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE waking SET ended_at = ?, attempts = ? WHERE id = ?`,
		time.Now().UTC().Format(timeFmt), attempts, id)
	return err
}

// Wakings lists conversations, newest first.
func (s *Store) Wakings(ctx context.Context, limit int) ([]Waking, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT id, run_id, sensor, started_at, COALESCE(ended_at,''),
	         prompt, COALESCE(grammar,''), COALESCE(model,''),
	         COALESCE(model_configured,''), COALESCE(voice,''), attempts
	    FROM waking ORDER BY started_at DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Waking
	for rows.Next() {
		var w Waking
		var started, ended string
		if err := rows.Scan(&w.ID, &w.RunID, &w.Sensor, &started, &ended,
			&w.Prompt, &w.Grammar, &w.Model, &w.Configured, &w.Voice, &w.Attempts); err != nil {
			return nil, err
		}
		w.Started, _ = time.Parse(timeFmt, started)
		if ended != "" {
			w.Ended, _ = time.Parse(timeFmt, ended)
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// Waking returns one conversation and everything said in it.
func (s *Store) Waking(ctx context.Context, id int64) (Waking, []Utterance, error) {
	var w Waking
	var started, ended string
	err := s.db.QueryRowContext(ctx, `
	  SELECT id, run_id, sensor, started_at, COALESCE(ended_at,''),
	         prompt, COALESCE(grammar,''), COALESCE(model,''),
	         COALESCE(model_configured,''), COALESCE(voice,''), attempts
	    FROM waking WHERE id = ?`, id).Scan(&w.ID, &w.RunID, &w.Sensor,
		&started, &ended, &w.Prompt, &w.Grammar, &w.Model, &w.Configured, &w.Voice, &w.Attempts)
	if err == sql.ErrNoRows {
		return w, nil, fmt.Errorf("no waking %d", id)
	}
	if err != nil {
		return w, nil, err
	}
	w.Started, _ = time.Parse(timeFmt, started)
	if ended != "" {
		w.Ended, _ = time.Parse(timeFmt, ended)
	}

	rows, err := s.db.QueryContext(ctx, `
	  SELECT id, attempt, COALESCE(raw_text,''), accepted, COALESCE(reject_reason,''),
	         COALESCE(prompt_tok,0), COALESCE(out_tok,0), COALESCE(gen_tok_s,0), said_at,
	         COALESCE(temperature,0), COALESCE(cache_tok,0), COALESCE(fresh_tok,0)
	    FROM utterance WHERE waking_id = ? ORDER BY attempt`, id)
	if err != nil {
		return w, nil, err
	}
	defer rows.Close()
	var us []Utterance
	for rows.Next() {
		var u Utterance
		var acc int
		var said string
		if err := rows.Scan(&u.ID, &u.Attempt, &u.Raw, &acc, &u.Reason,
			&u.PromptTok, &u.OutTok, &u.GenTokS, &said, &u.Temp, &u.CacheTok, &u.FreshTok); err != nil {
			return w, nil, err
		}
		u.WakingID = id
		u.Accepted = acc == 1
		u.SaidAt, _ = time.Parse(timeFmt, said)
		us = append(us, u)
	}
	return w, us, rows.Err()
}

// RetryStats summarises refusals by reason.
//
// This is the number that matters for both quality and latency: a rising
// repetition count means the prompt has drifted out of distribution, and every
// retry is ~10 s that prompt caching cannot win back.
func (s *Store) RetryStats(ctx context.Context, since time.Time) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `
	  SELECT COALESCE(u.reject_reason,'accepted'), COUNT(*)
	    FROM utterance u JOIN waking w ON w.id = u.waking_id
	   WHERE w.started_at >= ?
	   GROUP BY 1`, since.UTC().Format(timeFmt))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var k string
		var n int
		if rows.Scan(&k, &n) == nil {
			out[k] = n
		}
	}
	return out, rows.Err()
}

// CacheStat is what the prompt cache did for one kind of waking (S25).
type CacheStat struct {
	Kind     string // "reflection", "reckoning" or "perception"
	Attempts int
	Cached   int     // prompt tokens served from cache
	Fresh    int     // prompt tokens read fresh
	FreshMs  float64 // the server's time reading them
}

// CacheStats sums the cache accounting by kind of waking since a time. Only
// attempts the server reported timings for are counted.
func (s *Store) CacheStats(ctx context.Context, since time.Time) ([]CacheStat, error) {
	rows, err := s.db.QueryContext(ctx, `
	  SELECT CASE WHEN w.sensor IN ('reflection','reckoning') THEN w.sensor ELSE 'perception' END,
	         COUNT(*), SUM(u.cache_tok), SUM(u.fresh_tok), SUM(COALESCE(u.prompt_ms,0))
	    FROM utterance u JOIN waking w ON w.id = u.waking_id
	   WHERE w.started_at >= ? AND (u.cache_tok > 0 OR u.fresh_tok > 0)
	   GROUP BY 1 ORDER BY 1`, since.UTC().Format(timeFmt))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CacheStat
	for rows.Next() {
		var c CacheStat
		if err := rows.Scan(&c.Kind, &c.Attempts, &c.Cached, &c.Fresh, &c.FreshMs); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// MemoryRow is a historical feedback, approval or suggestion event.
type MemoryRow struct {
	RunID string
	When  time.Time
	Kind  string
	What  string
	Who   string
}

// Memories unions labels, decisions and suggestions, newest first.
//
// UNION ALL, not a view: these are three different kinds of fact and the Kind
// column keeps them distinguishable. Pooling them into one undifferentiated
// list would repeat the mistake of mixing inferred and operator labels, where
// the merge destroyed the only information that mattered.
func (s *Store) Memories(ctx context.Context, limit int) ([]MemoryRow, error) {
	if limit <= 0 || limit > 1000 {
		limit = 300
	}
	rows, err := s.db.QueryContext(ctx, `
	  SELECT labelled_at AS at, 'label' AS kind,
	         CASE WHEN mattered = 1 THEN 'this mattered' ELSE 'this was noise' END
	           || COALESCE(' — ' || f.sensor || ': ' || f.body,'') || COALESCE(' (' || NULLIF(l.note,'') || ')','') AS what,
	         labelled_by AS who, l.run_id
	    FROM label l LEFT JOIN finding f ON f.id=l.finding_id
	  UNION ALL
	  SELECT a.decided_at, 'decision',
	         a.decision || ' ' || p.action || COALESCE(' -- ' || a.note, ''),
	         CASE WHEN p.action='restart_docker_desktop' AND a.note='by the ghost, on its own (operator, 2026-12-10)' THEN 'go' ELSE a.decided_by END, p.run_id
	    FROM approval a JOIN proposal p ON p.id = a.proposal_id
	  UNION ALL
	  SELECT suggested_at, 'suggestion',
	         'offered ' || candidate_id || ' (' || job || ')', 'ghost', run_id
	    FROM suggestion
	  ORDER BY at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MemoryRow
	for rows.Next() {
		var m MemoryRow
		var at string
		if err := rows.Scan(&at, &m.Kind, &m.What, &m.Who, &m.RunID); err != nil {
			return nil, err
		}
		m.When, _ = time.Parse(timeFmt, at)
		out = append(out, m)
	}
	return out, rows.Err()
}
