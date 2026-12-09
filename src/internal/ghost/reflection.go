package ghost

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// A single append happens before the mail gate. Simulations keep their own
// sequence, so tomorrow's live ghost never remembers a fixture as its past.
func (g *Ghost) recordDay(ctx context.Context, out Outcome, facts reflect.Facts) (string, Byline, error) {
	if g.Diary == nil {
		return "", Byline{}, nil
	}
	journal := *g.Diary
	if g.IsSimulated() {
		journal.Path = filepath.Join(filepath.Dir(journal.Path), "simulation-days.md")
	}
	// Every entry says who wrote it. "Go record:" is the deterministic
	// fallback; "Ghost (model, t=...):" is the reflection. The ghost reads
	// these back on its next waking, so the byline also tells it which of
	// its memories are its own words and which are the ledger's.
	// fallbackDiary writes its own "Go record:" byline; adding one here
	// doubled it in every fallback entry until S16.
	entry := fallbackDiary(out, facts.Worst)
	var note string
	var by Byline
	if g.Cfg.Reflection.Enabled {
		// Notes to self belong to the live ghost: a replayed fixture neither
		// reads nor writes them, as it does not read the digest.
		var shown []store.NoteToSelf
		if !g.IsSimulated() {
			var err error
			if shown, err = g.retireNotes(ctx, time.Now()); err != nil {
				g.logf("notes to self unavailable: %v", err)
			}
		}
		answer, ab, err := g.reflectDay(ctx, journal, facts, shown)
		if err != nil {
			g.logf("reflection unavailable: %v", err)
		} else {
			entry = "Ghost (" + ab.Short() + "): " + answer.Diary
			note, by = answer.Note, ab
			if !g.IsSimulated() {
				g.keepNotes(ctx, out.RunID, ab, shown, answer)
			}
		}
	}
	if err := journal.Append(diary.Entry{Body: entry}); err != nil {
		return "", Byline{}, fmt.Errorf("append diary: %w", err)
	}
	return note, by, nil
}

func (g *Ghost) reflectDay(ctx context.Context, journal diary.Diary, facts reflect.Facts, notes []store.NoteToSelf) (reflect.Result, Byline, error) {
	var answer reflect.Result
	var by Byline
	self, err := os.ReadFile(g.Cfg.BuddhaPath())
	if err != nil {
		return answer, by, err
	}
	if strings.TrimSpace(string(self)) == "" {
		return answer, by, fmt.Errorf("empty charter")
	}
	past := reflect.Past{Self: string(self), Notes: asPromptNotes(notes)}
	if !g.IsSimulated() {
		digest, err := os.ReadFile(filepath.Join(g.Cfg.StateDir, "digest.md"))
		if err != nil && !os.IsNotExist(err) {
			return answer, by, err
		}
		past.Digest = string(digest)
	}
	entries, err := journal.Read()
	if err != nil {
		return answer, by, err
	}
	window := min(len(entries), g.Cfg.Reflection.RecentEntries)
	past.Omitted = len(entries) - window
	for _, entry := range entries[:window] {
		body := entry.Body
		// The previous writer produced these entries before source labels existed.
		if strings.HasPrefix(body, "Woke, read ") {
			body = "Go record: " + body
		}
		past.Recent = append(past.Recent, entry.At.Format("2006-01-02 15:04Z")+" "+body)
	}
	runs, err := g.Store.Runs(ctx, 11, "")
	if err != nil {
		return answer, by, err
	}
	for _, r := range runs {
		if r.EndedAt != "" && (r.Trigger == "sim") == g.IsSimulated() {
			past.Ledger = append(past.Ledger, fmt.Sprintf("%s %s: %d readings, %d findings", r.StartedAt, r.Outcome, r.Readings, r.Findings))
		}
	}
	size, err := g.Model.ContextSize(ctx)
	if err != nil {
		return answer, by, err
	}
	limit := min(g.Cfg.Reflection.PromptTokens, size-g.Model.MaxTokens)
	system := g.speaking().Reflection
	msgs := []model.Message{{Role: "system", Content: system}, {Role: "user"}}
	prompt, err := reflect.Fit(past, facts, limit, func(user string) (int, error) {
		msgs[1].Content = user
		return g.Model.InputTokens(ctx, msgs)
	})
	if err != nil {
		return answer, by, err
	}
	msgs[1].Content = prompt
	// Two attempts since S15. With one, a single refusal dropped the day's
	// diary to a Go record; the second costs one more generation on a cached
	// prefix, once per run.
	_, by, err = g.completeWaking(ctx, "reflection", msgs, "", 2, func(raw string) error {
		var parseErr error
		answer, parseErr = reflect.Parse(raw)
		if parseErr != nil {
			return parseErr
		}
		// A real newline. This was "\\n" -- a literal backslash-n, the Bash
		// heredoc gotcha from HANDOFF.md section 7 -- which glued the last
		// word of the system prompt to the first word of the user turn.
		return answer.Validate(system+"\n"+prompt, facts.Lines)
	})
	return answer, by, err
}
