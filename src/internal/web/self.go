package web

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
)

// These pages show the ghost rather than the machine.
//
// DELIBERATELY NOT A MAIL CLIENT. The operator's instruction was "don't
// reinvent gmail, it should be pretty bare bones but readable" -- so there is
// no threading, no search, no compose, no unread count, no pagination. A flat
// list of letters with their text, newest first. Every one of those omitted
// features would be a second implementation of something Thunderbird already
// does better, reading the same Maildir.

// handleBuddha shows the ghost's self-document.
func (s *Server) handleBuddha(r *http.Request) (string, any, error) {
	raw, err := os.ReadFile(s.Cfg.BuddhaPath())
	missing := os.IsNotExist(err)
	if err != nil && !missing {
		return "", nil, err
	}
	return "buddha", map[string]any{
		"Missing": missing,
		"Path":    s.Cfg.BuddhaPath(),
		"Text":    string(raw),
		// Shown because this file is prefilled into every single prompt: the
		// spec budgets it at 600-800 tokens, and a self so elaborate that it
		// crowds out the task is a design failure rather than a richer
		// identity. The number is the only way to notice that happening.
		"Bytes":    len(raw),
		"AboutTok": len(raw) / 4,
	}, nil
}

// handleDiary shows days.md.
func (s *Server) handleDiary(r *http.Request) (string, any, error) {
	d := diary.Diary{Path: s.Cfg.DiaryPath()}
	es, err := d.Read()
	if err != nil {
		return "", nil, err
	}
	return "diary", map[string]any{
		"Entries": es,
		"Path":    s.Cfg.DiaryPath(),
	}, nil
}

// Letter is one message in the Maildir.
type Letter struct {
	File    string
	Subject string
	Date    time.Time
	Body    string
	Folder  string
}

// handleMail lists the Maildir, flat and newest first.
//
// READ-ONLY, and that is not an omission. The ghost's mail is delivered to a
// Maildir that Thunderbird also reads; a web page that could mark, move or
// delete would be a second writer to the same spool, racing a real mail client
// over the same files. Reading is safe; writing is how a Maildir gets
// corrupted.
func (s *Server) handleMail(r *http.Request) (string, any, error) {
	var out []Letter
	for _, folder := range []string{"new", "cur"} {
		dir := filepath.Join(s.Cfg.MaildirPath(), folder)
		ents, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			raw, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
			if rerr != nil {
				continue
			}
			l := Letter{File: e.Name(), Folder: folder}
			if fi, ierr := e.Info(); ierr == nil {
				l.Date = fi.ModTime()
			}
			l.Subject, l.Body = splitMessage(string(raw))
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Date.After(out[j].Date) })
	// Capped at 100: this is a reading page, not an archive. Thunderbird has
	// the whole spool.
	if len(out) > 100 {
		out = out[:100]
	}
	return "mail", map[string]any{"Letters": out, "Dir": s.Cfg.MaildirPath()}, nil
}

// splitMessage pulls the subject and body out of an RFC822-ish message.
//
// Hand-rolled rather than net/mail because these are messages this program
// wrote minutes ago, and a full parser would add a dependency and a class of
// failure (a malformed header aborting the page) for no benefit here.
func splitMessage(raw string) (subject, body string) {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	i := strings.Index(raw, "\n\n")
	head := raw
	if i >= 0 {
		head, body = raw[:i], strings.TrimSpace(raw[i+2:])
	}
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(strings.ToLower(line), "subject:") {
			subject = strings.TrimSpace(line[len("subject:"):])
			break
		}
	}
	if subject == "" {
		subject = "(no subject)"
	}
	return subject, body
}

// Memory is one thing the ghost has been told or has decided.
type Memory struct {
	When time.Time
	Kind string
	What string
	Who  string
}

// handleMemory shows what the ghost has learned.
//
// WHAT COUNTS AS A MEMORY, and this needed a decision rather than a guess.
// Not the sensor history -- that is the machine's past, shown on /runs. Not
// the diary -- that is the ghost's own narration, shown on /diary. A MEMORY
// here is something that CHANGES FUTURE BEHAVIOUR:
//
//   - a label: the operator said a finding mattered or did not, which moves
//     the thresholds and the priors
//   - a decision: a proposal approved, declined or deferred, which is standing
//     instruction about what may happen again
//   - a suggestion: something already offered, which must not be offered again
//     until its cooldown expires
//
// All three already exist in append-only tables, so this page invents no new
// storage. That is the point: "what does it remember" should be answerable
// from what already constrains it, not from a separate memory file that could
// disagree with the tables that actually govern behaviour.
func (s *Server) handleMemory(r *http.Request) (string, any, error) {
	ms, err := s.Store.Memories(r.Context(), 300)
	if err != nil {
		return "", nil, err
	}
	out := make([]Memory, 0, len(ms))
	for _, m := range ms {
		out = append(out, Memory{When: m.When, Kind: m.Kind, What: m.What, Who: m.Who})
	}
	return "memory", map[string]any{
		"Memories": out,
		"Counts":   countKinds(out),
	}, nil
}

func countKinds(ms []Memory) map[string]int {
	c := map[string]int{}
	for _, m := range ms {
		c[m.Kind]++
	}
	return c
}

var _ = fmt.Sprintf
