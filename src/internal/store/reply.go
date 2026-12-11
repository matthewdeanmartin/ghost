package store

import (
	"context"
	"database/sql"
	"errors"
)

// Reply is one message the correspondent (or anyone) wrote to the ghost (S33).
type Reply struct {
	ID         int64
	MessageID  string
	InReplyTo  string
	From       string
	Subject    string
	Body       string
	SentAt     string // the message's Date header, RFC 3339; "" if none
	ReceivedAt string
	Accepted   bool
	Why        string // why it was not accepted
	RunID      string
	File       string
}

// AddReply stores a reply once: the same message id again is ignored, and
// added reports which it was.
func (s *Store) AddReply(ctx context.Context, r Reply) (added bool, err error) {
	if r.ReceivedAt == "" {
		r.ReceivedAt = nowUTC()
	}
	res, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO reply
	  (message_id, in_reply_to, from_addr, subject, body, sent_at, received_at, accepted, why, run_id, file)
	  VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		r.MessageID, r.InReplyTo, r.From, r.Subject, r.Body, r.SentAt, r.ReceivedAt, r.Accepted, r.Why, r.RunID, r.File)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

const replyCols = `id, message_id, in_reply_to, from_addr, subject, body, sent_at, received_at, accepted, why, run_id, file`

func scanReplies(rows *sql.Rows) ([]Reply, error) {
	defer rows.Close()
	out := []Reply{}
	for rows.Next() {
		var r Reply
		if err := rows.Scan(&r.ID, &r.MessageID, &r.InReplyTo, &r.From, &r.Subject, &r.Body, &r.SentAt,
			&r.ReceivedAt, &r.Accepted, &r.Why, &r.RunID, &r.File); err != nil {
			return nil, err
		}
		if r.Why == "not from the owner" {
			r.Why = "sender does not match the configured address"
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Replies returns the newest n replies, accepted or not, newest first.
func (s *Store) Replies(ctx context.Context, n int) ([]Reply, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+replyCols+` FROM reply ORDER BY id DESC LIMIT ?`, n)
	if err != nil {
		return nil, err
	}
	return scanReplies(rows)
}

// AcceptedSince returns the newest n accepted replies received after since
// (RFC 3339; "" for all), oldest first.
func (s *Store) AcceptedSince(ctx context.Context, since string, n int) ([]Reply, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT * FROM (SELECT `+replyCols+` FROM reply
	  WHERE accepted = 1 AND received_at > ? ORDER BY id DESC LIMIT ?) ORDER BY id`, since, n)
	if err != nil {
		return nil, err
	}
	return scanReplies(rows)
}

// LatestDayNoteAt is when the last note to the correspondent was written, "" if none.
func (s *Store) LatestDayNoteAt(ctx context.Context) (string, error) {
	var at string
	err := s.db.QueryRowContext(ctx, `SELECT written_at FROM day_note ORDER BY id DESC LIMIT 1`).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return at, err
}
