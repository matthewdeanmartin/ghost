package store

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MemoryRequest links an accepted tool request to its recorded conversation.
type MemoryRequest struct {
	WakingID int64  `json:"wakingId"`
	RunID    string `json:"runId"`
	Sensor   string `json:"sensor"`
	When     string `json:"when"`
	Action   string `json:"action"`
	Value    string `json:"value"`
}

func (s *Store) MemoryRequests(ctx context.Context) ([]MemoryRequest, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT w.id,w.run_id,w.sensor,u.said_at,j.key,CAST(j.value AS TEXT)
		FROM utterance u JOIN waking w ON w.id=u.waking_id
		JOIN json_each(CASE WHEN json_valid(u.raw_text) THEN u.raw_text ELSE '{}' END) j
		WHERE u.accepted=1 AND substr(ltrim(u.raw_text),1,1)='{' AND w.grammar LIKE '%memchar ::=%'
		AND j.key IN ('recall','remember','forget') ORDER BY u.id DESC LIMIT 15`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []MemoryRequest{}
	for rows.Next() {
		var item MemoryRequest
		if err := rows.Scan(&item.WakingID, &item.RunID, &item.Sensor, &item.When, &item.Action, &item.Value); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

type ContextMessage struct {
	Source  string `json:"source"`
	Sender  string `json:"sender"`
	Body    string `json:"body"`
	Arrived string `json:"arrived"`
	Expires string `json:"expires"`
	RunID   string `json:"runId"`
}

func (s *Store) PinMessage(ctx context.Context, sender, body string) error {
	body = strings.TrimSpace(body)
	if body == "" || utf8.RuneCountInString(body) > 500 {
		return fmt.Errorf("a pinned message needs 1 to 500 characters")
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO pinned_message(sender,body,arrived) VALUES(?,?,?)", sender, body, nowUTC())
	return err
}

// Derive Go's messages from timestamped repair receipts. Opening a page or waking
// after sleep never refreshes the original event. Each source gets room.
func (s *Store) ActiveMessages(ctx context.Context, now time.Time, person, job string) ([]ContextMessage, error) {
	limit := 2
	if job == "" {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `WITH messages(source,sender,body,arrived,run_id) AS (
 SELECT 'user',sender,body,arrived,'' FROM pinned_message WHERE arrived>?1 AND arrived<=?2
 UNION ALL SELECT 'user',?3,substr(subject || ' ' || body,1,500),received_at,run_id FROM reply WHERE accepted=1 AND received_at>?1 AND received_at<=?2
 UNION ALL SELECT 'go','Go · repair check',p.action || ' (' || c.verdict || ') ' || substr(c.evidence,1,400),c.checked_at,c.run_id
 FROM action_check c JOIN proposal p ON p.id=c.proposal_id WHERE c.checked_at>?1 AND c.checked_at<=?2 AND (?4 IN ('','services','reflection'))
 ), ranked AS (SELECT *,row_number() OVER(PARTITION BY source ORDER BY arrived DESC,body) priority FROM messages)
 SELECT source,sender,body,arrived,run_id FROM ranked WHERE priority<=?5 ORDER BY priority,source DESC`, now.Add(-24*time.Hour).UTC().Format(timeFmt), now.UTC().Format(timeFmt), person, job, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ContextMessage{}
	for rows.Next() {
		var m ContextMessage
		if err := rows.Scan(&m.Source, &m.Sender, &m.Body, &m.Arrived, &m.RunID); err != nil {
			return nil, err
		}
		at, err := time.Parse(timeFmt, m.Arrived)
		if err != nil {
			return nil, err
		}
		m.Expires = at.Add(24 * time.Hour).Format(timeFmt)
		out = append(out, m)
	}
	return out, rows.Err()
}

// Recent suggestions are job-local. An explicit lookup may find an earlier
// episode in another job, ranked by matching words, then job and recency.
func (s *Store) Recall(ctx context.Context, job, query string) ([]NoteToSelf, error) {
	args := []any{}
	score := "0"
	for _, w := range searchWords(query) {
		score += " + (instr(lower(body || ' ' || job),?)>0)"
		args = append(args, w)
	}
	filter := "job=?"
	if query != "" {
		filter = "score>0"
	} else {
		args = append(args, job)
	}
	args = append(args, job)
	// A long-lived reminder should get another turn even when the newest
	// three are unrelated. Text searches still rank by relevance first.
	order := "score DESC,(job=?) DESC,id DESC"
	if job == "reflection" && query == "" {
		order = "(job=?) DESC,read_count ASC,id DESC"
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,body,written_at,written_by,job,COALESCE(run_id,''),COALESCE(waking_id,0) FROM
 (SELECT *,(`+score+`) score FROM note_to_self WHERE deleted_at IS NULL AND written_by<>'go')
 WHERE `+filter+` ORDER BY `+order+` LIMIT 3`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NoteToSelf
	for rows.Next() {
		var n NoteToSelf
		if err := rows.Scan(&n.ID, &n.Body, &n.WrittenAt, &n.WrittenBy, &n.Job, &n.RunID, &n.WakingID); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
func searchWords(query string) []string {
	var out []string
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) }) {
		if len(w) < 2 || seen[w] || strings.Contains(" a an the and of to for did does what when was were has have is in about with my this that before last happened ", " "+w+" ") {
			continue
		}
		seen[w] = true
		out = append(out, w)
		if len(out) == 8 {
			break
		}
	}
	return out
}
