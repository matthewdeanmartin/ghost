package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// CASES. A case is a help desk ticket about this computer, and Go checks the
// fix. Anybody on the ladder may add to one: Go, the ghost, the caretaker, and
// the agent at the hub. See DESIGN.md, "Cases".

// Who has a case next.
const (
	ForAgent   = "agent"
	ForPerson  = "person"
	ForMachine = "machine"
)

const (
	CaseOpen    = "open"
	CaseSnoozed = "snoozed"
	CaseFixed   = "fixed"
	CaseClosed  = "closed"
)

// Agent is how the hub's agent signs a case or a letter.
const Agent = "agent"

type CaseComment struct {
	ID     string `json:"id"`
	CaseID int64  `json:"caseId"`
	Author string `json:"author"`
	Body   string `json:"body"`
	At     string `json:"at"`
}

type HouseCase struct {
	ID          int64         `json:"id"`
	Key         string        `json:"key"`
	Title       string        `json:"title"`
	Severity    string        `json:"severity"`
	Status      string        `json:"status"`
	WaitingOn   string        `json:"waitingOn"`
	OpenedBy    string        `json:"openedBy"`
	Summary     string        `json:"summary"`
	Evidence    []string      `json:"evidence"`
	NextStep    string        `json:"nextStep"`
	FixedWhen   string        `json:"fixedWhen"`
	OpenedAt    string        `json:"openedAt"`
	UpdatedAt   string        `json:"updatedAt"`
	SnoozeUntil string        `json:"snoozeUntil"`
	Reason      string        `json:"reason"`
	Comments    []CaseComment `json:"comments"`

	// GoneAt is when the trouble behind a closed case went away. Until then a
	// repeat is the trouble that somebody already decided to leave.
	GoneAt string `json:"-"`
	Rev    int64  `json:"-"`
}

type PenLetter struct {
	ID     string `json:"id"`
	Author string `json:"author"`
	Body   string `json:"body"`
	At     string `json:"at"`
}

// NewID names something that is sent to the hub, so sending it twice adds it once.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err) // the system has no randomness, and nothing here is safe to name
	}
	return hex.EncodeToString(b[:])
}

const caseCols = `id,key,title,severity,status,waiting_on,opened_by,summary,evidence,next_step,fixed_when,opened_at,updated_at,snooze_until,reason,gone_at,rev`

func scanCase(row interface{ Scan(...any) error }) (HouseCase, error) {
	var c HouseCase
	var evidence string
	err := row.Scan(&c.ID, &c.Key, &c.Title, &c.Severity, &c.Status, &c.WaitingOn, &c.OpenedBy, &c.Summary, &evidence, &c.NextStep, &c.FixedWhen, &c.OpenedAt, &c.UpdatedAt, &c.SnoozeUntil, &c.Reason, &c.GoneAt, &c.Rev)
	if err != nil {
		return c, err
	}
	c.Comments = []CaseComment{}
	return c, json.Unmarshal([]byte(evidence), &c.Evidence)
}

func (s *Store) cases(ctx context.Context, where string, args ...any) ([]HouseCase, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+caseCols+" FROM house_case "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HouseCase{}
	for rows.Next() {
		c, err := scanCase(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// OpenCases are the ones nobody has settled, snoozed ones included.
func (s *Store) OpenCases(ctx context.Context) ([]HouseCase, error) {
	return s.withComments(ctx, "WHERE status IN ('open','snoozed') ORDER BY id")
}

// RecentCases are the newest n of every status.
func (s *Store) RecentCases(ctx context.Context, n int) ([]HouseCase, error) {
	return s.withComments(ctx, "ORDER BY status IN ('open','snoozed') DESC, updated_at DESC LIMIT ?", n)
}

func (s *Store) withComments(ctx context.Context, where string, args ...any) ([]HouseCase, error) {
	out, err := s.cases(ctx, where, args...)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if out[i].Comments, err = s.comments(ctx, "WHERE case_id=? ORDER BY at,rowid", out[i].ID); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// GoCases are the ones Go opened about a sensor whose trouble has not been seen
// to go away.
func (s *Store) GoCases(ctx context.Context, sensor string) ([]HouseCase, error) {
	return s.cases(ctx, "WHERE opened_by='go' AND substr(key,1,length(?1)+1)=?1||'/' AND (status IN ('open','snoozed') OR status='closed' AND gone_at='') ORDER BY id", sensor)
}

// LastCase is the newest case about one problem.
func (s *Store) LastCase(ctx context.Context, key string) (HouseCase, bool, error) {
	c, err := scanCase(s.db.QueryRowContext(ctx, "SELECT "+caseCols+" FROM house_case WHERE key=? ORDER BY id DESC LIMIT 1", key))
	if errors.Is(err, sql.ErrNoRows) {
		return c, false, nil
	}
	return c, err == nil, err
}

// Case is one case by its number.
func (s *Store) Case(ctx context.Context, id int64) (HouseCase, error) {
	return scanCase(s.db.QueryRowContext(ctx, "SELECT "+caseCols+" FROM house_case WHERE id=?", id))
}

// SaveCase opens a case, or saves one that changed, with what somebody said
// about it. Either all of it is kept or none.
func (s *Store) SaveCase(ctx context.Context, c *HouseCase, said ...CaseComment) error {
	if c.Evidence == nil {
		c.Evidence = []string{}
	}
	evidence, err := json.Marshal(c.Evidence)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c.UpdatedAt = nowUTC()
	if c.ID == 0 {
		c.OpenedAt = c.UpdatedAt
		res, err := tx.ExecContext(ctx, `INSERT INTO house_case(key,title,severity,status,waiting_on,opened_by,summary,evidence,next_step,fixed_when,opened_at,updated_at,snooze_until,reason,gone_at)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, c.Key, c.Title, c.Severity, c.Status, c.WaitingOn, c.OpenedBy, c.Summary, string(evidence), c.NextStep, c.FixedWhen, c.OpenedAt, c.UpdatedAt, c.SnoozeUntil, c.Reason, c.GoneAt)
		if err != nil {
			return err
		}
		if c.ID, err = res.LastInsertId(); err != nil {
			return err
		}
	} else if _, err := tx.ExecContext(ctx, `UPDATE house_case SET title=?,severity=?,status=?,waiting_on=?,summary=?,evidence=?,next_step=?,fixed_when=?,updated_at=?,snooze_until=?,reason=?,gone_at=?,rev=rev+1 WHERE id=?`,
		c.Title, c.Severity, c.Status, c.WaitingOn, c.Summary, string(evidence), c.NextStep, c.FixedWhen, c.UpdatedAt, c.SnoozeUntil, c.Reason, c.GoneAt, c.ID); err != nil {
		return err
	}
	for _, m := range said {
		if m.ID == "" {
			m.ID = NewID()
		}
		if m.At == "" {
			m.At = c.UpdatedAt
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO case_comment(id,case_id,author,body,at) VALUES(?,?,?,?,?)", m.ID, c.ID, m.Author, m.Body, m.At); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) comments(ctx context.Context, where string, args ...any) ([]CaseComment, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,case_id,author,body,at FROM case_comment "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CaseComment{}
	for rows.Next() {
		var m CaseComment
		if err := rows.Scan(&m.ID, &m.CaseID, &m.Author, &m.Body, &m.At); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// HasComment says whether a line from the hub is already here.
func (s *Store) HasComment(ctx context.Context, id string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM case_comment WHERE id=?", id).Scan(&n)
	return n > 0, err
}

// AddPenLetter keeps a letter once. It reports whether the letter is new.
func (s *Store) AddPenLetter(ctx context.Context, l PenLetter) (bool, error) {
	if l.ID == "" {
		l.ID = NewID()
	}
	if l.At == "" {
		l.At = nowUTC()
	}
	res, err := s.db.ExecContext(ctx, "INSERT OR IGNORE INTO pen_letter(id,author,body,at) VALUES(?,?,?,?)", l.ID, l.Author, l.Body, l.At)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// PenLetters are the newest n, newest first.
func (s *Store) PenLetters(ctx context.Context, n int) ([]PenLetter, error) {
	return s.penLetters(ctx, "ORDER BY at DESC,rowid DESC LIMIT ?", n)
}

func (s *Store) penLetters(ctx context.Context, where string, args ...any) ([]PenLetter, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,author,body,at FROM pen_letter "+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PenLetter{}
	for rows.Next() {
		var l PenLetter
		if err := rows.Scan(&l.ID, &l.Author, &l.Body, &l.At); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// HubState is how the last call to the hub went.
type HubState struct {
	At        string `json:"at"` // last successful call
	Problem   string `json:"problem"`
	AgentSeen string `json:"agentSeen"`
}

func (s *Store) HubState(ctx context.Context) (HubState, error) {
	var h HubState
	err := s.db.QueryRowContext(ctx, "SELECT at,problem,agent_seen FROM hub_state WHERE id=1").Scan(&h.At, &h.Problem, &h.AgentSeen)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return h, err
}

// AimHub notes which hub this computer reports to. A new one has none of what
// the old one was sent, so everything goes again.
func (s *Store) AimHub(ctx context.Context, target string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var was string
	if err := tx.QueryRowContext(ctx, "SELECT target FROM hub_state WHERE id=1").Scan(&was); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if was == target {
		return nil
	}
	for _, q := range []string{"UPDATE house_case SET sent_rev=0", "UPDATE case_comment SET sent=0 WHERE author<>'agent'", "UPDATE pen_letter SET sent=0 WHERE author<>'agent'", "DELETE FROM hub_state"} {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO hub_state(id,target) VALUES(1,?)", target); err != nil {
		return err
	}
	return tx.Commit()
}

// HubProblem records a call that did not work.
func (s *Store) HubProblem(ctx context.Context, problem string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE hub_state SET problem=? WHERE id=1", problem)
	return err
}

// Unsent is what the hub has not been given yet.
type Unsent struct {
	Cases    []HouseCase
	Comments []CaseComment
	Letters  []PenLetter
	Taken    []string // the agent's lines and letters that arrived here
}

func (u Unsent) Empty() bool {
	return len(u.Cases)+len(u.Comments)+len(u.Letters)+len(u.Taken) == 0
}

// Unsent returns one call's worth, oldest first.
func (s *Store) Unsent(ctx context.Context) (Unsent, error) {
	var u Unsent
	var err error
	if u.Cases, err = s.cases(ctx, "WHERE rev>sent_rev ORDER BY id LIMIT 50"); err != nil {
		return u, err
	}
	// A line waits until its case has been sent, or is going with it.
	if u.Comments, err = s.comments(ctx, "WHERE sent=0 AND author<>'agent' AND case_id IN (SELECT id FROM house_case WHERE sent_rev>0 UNION SELECT * FROM (SELECT id FROM house_case WHERE rev>sent_rev ORDER BY id LIMIT 50)) ORDER BY at,rowid LIMIT 100"); err != nil {
		return u, err
	}
	if u.Letters, err = s.penLetters(ctx, "WHERE sent=0 AND author<>'agent' ORDER BY at LIMIT 20"); err != nil {
		return u, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT id FROM case_comment WHERE sent=0 AND author='agent' UNION ALL SELECT id FROM pen_letter WHERE sent=0 AND author='agent' LIMIT 200")
	if err != nil {
		return u, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return u, err
		}
		u.Taken = append(u.Taken, id)
	}
	return u, rows.Err()
}

// Sent records that the hub has a batch. A case that changed meanwhile stays unsent.
func (s *Store) Sent(ctx context.Context, u Unsent, agentSeen string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	run := func(q string, args ...any) {
		if err == nil {
			_, err = tx.ExecContext(ctx, q, args...)
		}
	}
	for _, c := range u.Cases {
		run("UPDATE house_case SET sent_rev=? WHERE id=?", c.Rev, c.ID)
	}
	for _, m := range u.Comments {
		run("UPDATE case_comment SET sent=1 WHERE id=?", m.ID)
	}
	for _, l := range u.Letters {
		run("UPDATE pen_letter SET sent=1 WHERE id=?", l.ID)
	}
	for _, id := range u.Taken {
		run("UPDATE case_comment SET sent=1 WHERE id=? AND author='agent'", id)
		run("UPDATE pen_letter SET sent=1 WHERE id=? AND author='agent'", id)
	}
	run("UPDATE hub_state SET at=?,problem='',agent_seen=? WHERE id=1", nowUTC(), agentSeen)
	if err != nil {
		return fmt.Errorf("record what the hub has: %w", err)
	}
	return tx.Commit()
}

// AgentAround says whether the agent has read cases within a while. Mail leans
// on this: a case that nobody reads is worse than a letter.
func (h HubState) AgentAround(now time.Time, within time.Duration) bool {
	for _, ts := range []string{h.At, h.AgentSeen} {
		at, err := time.Parse(time.RFC3339, ts)
		if err != nil || now.Sub(at) > within {
			return false
		}
	}
	return h.Problem == ""
}
