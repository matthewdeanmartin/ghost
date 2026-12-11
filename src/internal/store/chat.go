package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type ChatTurn struct {
	ID        string  `json:"id"`
	Thread    string  `json:"thread"`
	Prompt    string  `json:"prompt"`
	Answer    string  `json:"answer"`
	Reasoning string  `json:"reasoning"`
	Model     string  `json:"model"`
	Status    string  `json:"status"`
	Problem   string  `json:"problem"`
	Started   int64   `json:"started"`
	Elapsed   int64   `json:"elapsed"`
	TPS       float64 `json:"tps"`
	Cached    int     `json:"cached"`
	Omitted   int     `json:"omitted"`
	Seed      int64   `json:"-"`
	Slow      bool    `json:"slow"`
	Unread    bool    `json:"unread"`
}
type ChatThread struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Updated int64  `json:"updated"`
	Status  string `json:"status"`
	Unread  bool   `json:"unread"`
}

func (s *Store) ChatThreads(ctx context.Context) ([]ChatThread, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT thread,title,started,status,unread FROM (
 SELECT thread,first_value(substr(prompt,1,72)) OVER(PARTITION BY thread ORDER BY rowid) AS title,
 started,status,max(unread) OVER(PARTITION BY thread) AS unread,
 row_number() OVER(PARTITION BY thread ORDER BY rowid DESC) AS recent FROM chat_turn)
 WHERE recent=1 ORDER BY started DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChatThread{}
	for rows.Next() {
		var t ChatThread
		if err := rows.Scan(&t.ID, &t.Title, &t.Updated, &t.Status, &t.Unread); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) ChatTurns(ctx context.Context, thread string) ([]ChatTurn, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,thread,prompt,answer,reasoning,model,status,problem,started,elapsed,tps,cached,omitted,seed,slow,unread FROM chat_turn WHERE thread=? ORDER BY rowid`, thread)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ChatTurn{}
	for rows.Next() {
		var t ChatTurn
		if err := rows.Scan(&t.ID, &t.Thread, &t.Prompt, &t.Answer, &t.Reasoning, &t.Model, &t.Status, &t.Problem, &t.Started, &t.Elapsed, &t.TPS, &t.Cached, &t.Omitted, &t.Seed, &t.Slow, &t.Unread); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) ChatExists(ctx context.Context, id string) (bool, error) {
	var one int
	err := s.db.QueryRowContext(ctx, "SELECT 1 FROM chat_turn WHERE id=?", id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
func (s *Store) StartChat(ctx context.Context, t ChatTurn) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO chat_turn(id,thread,prompt,model,started,seed,slow) VALUES(?,?,?,?,?,?,?)`, t.ID, t.Thread, t.Prompt, t.Model, t.Started, t.Seed, t.Slow)
	return err
}
func (s *Store) FinishChat(ctx context.Context, t ChatTurn) error {
	_, err := s.db.ExecContext(ctx, `UPDATE chat_turn SET answer=?,reasoning=?,status=?,problem=?,elapsed=?,tps=?,cached=?,omitted=?,unread=? WHERE id=?`, t.Answer, t.Reasoning, t.Status, t.Problem, t.Elapsed, t.TPS, t.Cached, t.Omitted, t.Slow, t.ID)
	return err
}
func (s *Store) ChatUnread(ctx context.Context) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM chat_turn WHERE unread=1").Scan(&n)
	return n, err
}
func (s *Store) ReadChat(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE chat_turn SET unread=0 WHERE id=?`, id)
	return err
}

// Called after the site acquires its listener. A restarted worker cannot resume an upstream stream.
func (s *Store) InterruptChats(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `UPDATE chat_turn SET status='interrupted',problem='The admin site restarted during this reply.',elapsed=max(0,?-started),unread=slow WHERE status='generating'`, time.Now().UnixMilli())
	return err
}
