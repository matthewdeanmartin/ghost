package ghost

// TALKING BACK BY MAIL (S33). The correspondent's replies arrive in the ghost's own
// Maildir by way of the post office (S46). Each wake-up reads new/, stores
// every message (accepted or not), and moves it to cur/. The ghost is the
// inbox's only reader, so that move is the ordinary Maildir one.
//
// What is accepted is data, never instructions: the reflection sees it
// quoted, and the ghost has no tool that could act on it.

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// inboxPerRun caps how many messages one wake-up reads; the rest wait.
const inboxPerRun = 20

// readInbox stores what arrived and returns one line per accepted letter for
// the top of this run's letter ("" when none came).
func (g *Ghost) readInbox(ctx context.Context, runID string) string {
	if g.IsSimulated() || g.Store == nil {
		return ""
	}
	root := g.Cfg.InboxPath()
	ents, err := os.ReadDir(filepath.Join(root, "new"))
	if err != nil {
		if !os.IsNotExist(err) {
			g.logf("inbox: %v", err)
		}
		return ""
	}
	sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
	if err := os.MkdirAll(filepath.Join(root, "cur"), 0o700); err != nil {
		g.logf("inbox: %v", err)
		return ""
	}
	var ack []string
	n := 0
	for _, e := range ents {
		if e.IsDir() || n == inboxPerRun {
			continue
		}
		n++
		src := filepath.Join(root, "new", e.Name())
		raw, err := os.ReadFile(src)
		if err != nil {
			g.logf("inbox: %v", err)
			continue
		}
		rec := store.Reply{RunID: runID, File: e.Name()}
		if info, err := e.Info(); err == nil {
			rec.ReceivedAt = info.ModTime().UTC().Format(time.RFC3339)
		}
		p, perr := mail.ParseReply(raw)
		switch {
		case perr != nil:
			rec.Why = "unreadable: " + perr.Error()
		case p.From == "" || !strings.EqualFold(p.From, g.Cfg.Recipient):
			rec.Why = "sender does not match the configured address"
		default:
			rec.Accepted = true
		}
		rec.MessageID, rec.InReplyTo, rec.From, rec.Subject, rec.Body = p.MessageID, p.InReplyTo, p.From, p.Subject, p.Body
		if rec.MessageID == "" {
			rec.MessageID = "file:" + e.Name()
		}
		if !rec.Accepted {
			rec.Body = "" // a stranger's words are not kept, only who and what about
		}
		if !p.Date.IsZero() {
			rec.SentAt = p.Date.UTC().Format(time.RFC3339)
		}
		added, err := g.Store.AddReply(ctx, rec)
		if err != nil {
			g.logf("inbox: %s: %v", e.Name(), err)
			continue // left in new/, read again next time
		}
		if err := os.Rename(src, filepath.Join(root, "cur", e.Name())); err != nil {
			g.logf("inbox: %v", err)
		}
		if !rec.Accepted {
			g.logf("inbox: not accepted (%s): %s", rec.Why, rec.Subject)
			continue
		}
		if added {
			when := time.Now()
			if !p.Date.IsZero() {
				when = p.Date
			}
			ack = append(ack, fmt.Sprintf("Your letter arrived, dated %s, %q.", when.Local().Format("Jan 2 15:04"), rec.Subject))
		}
	}
	if len(ack) == 0 {
		return ""
	}
	return strings.Join(ack, "\n") + "\n"
}

// incomingLetters are the accepted letters since the last note to the correspondent, at
// most three, for the reflection.
func (g *Ghost) incomingLetters(ctx context.Context) []reflect.IncomingLetter {
	if g.Store == nil {
		return nil
	}
	if g.IsSimulated() {
		return nil
	}
	since := time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)
	last, err := g.Store.LatestDayNoteAt(ctx)
	if err != nil {
		g.logf("inbox: %v", err)
		return nil
	}
	rs, err := g.Store.AcceptedSince(ctx, max(since, last), 3)
	if err != nil {
		g.logf("inbox: %v", err)
		return nil
	}
	var out []reflect.IncomingLetter
	for _, r := range rs {
		when := r.ReceivedAt
		if r.SentAt != "" {
			when = r.SentAt
		}
		if t, err := time.Parse(time.RFC3339, when); err == nil {
			when = calendar.Stamp(g.wakingTime(), t)
		}
		out = append(out, reflect.IncomingLetter{When: when, Subject: r.Subject, Body: r.Body})
	}
	return out
}
