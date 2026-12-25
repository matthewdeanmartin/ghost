package ghost

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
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
	wrote := false
	var note string
	var by Byline
	if g.Cfg.HasModel() && g.Cfg.Reflection.Enabled {
		// Notes to self belong to the live ghost: a replayed fixture neither
		// reads nor writes them, as it does not read the digest.
		var shown []store.NoteToSelf
		if !g.IsSimulated() {
			var err error
			if shown, err = g.retireNotes(ctx, time.Now()); err != nil {
				g.logf("notes to self unavailable: %v", err)
			}
		}
		var answer reflect.Result
		var ab Byline
		var err error
		if g.fullReflection(facts) {
			answer, ab, err = g.reflectDay(ctx, journal, facts, shown)
		} else {
			shown = nil // open reminders wait for a waking that can act on them
			answer, ab, err = g.writePage(ctx)
		}
		if errors.Is(err, errPassed) {
			entry, wrote, g.passed = "Go record: Ghost chose not to write today.", true, true
		} else if err != nil {
			g.logf("reflection unavailable: %v", err)
		} else {
			entry, wrote = "Ghost ("+ab.Short()+"): "+answer.Diary, true
			note, by = answer.Note, ab
			if !g.IsSimulated() {
				g.keepNotes(ctx, out.RunID, ab, shown, answer)
				// The note to the correspondent, kept for the overview (S37). A day
				// that fell back to the Go record has none.
				if strings.TrimSpace(answer.Note) != "" && g.Store != nil {
					if err := g.Store.AddDayNote(ctx, store.DayNote{RunID: out.RunID, Body: answer.Note,
						Model: ab.Model, Voice: ab.Voice}); err != nil {
						g.logf("note to the correspondent not kept: %v", err)
					}
				}
			}
		}
	}
	if !wrote && !g.AllTiers {
		// A second try that fails adds nothing to the line Go already left today.
		if n, err := g.Store.JobCount(ctx, "reflection", "fallback", g.plan.Day()); err == nil && n > 0 {
			return note, by, nil
		}
		if n, err := g.Store.JobCount(ctx, "reflection", "deferred", g.plan.Day()); err == nil && n > 0 {
			return note, by, nil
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
	now := g.wakingTime()
	past := reflect.Past{Self: g.Cfg.RenderCharter(string(self)), Notes: asPromptNotes(notes, now)}
	if !g.IsSimulated() {
		digest, err := os.ReadFile(filepath.Join(g.Cfg.StateDir, "digest.md"))
		if err != nil && !os.IsNotExist(err) {
			return answer, by, err
		}
		past.Digest = string(digest)
		pins, err := g.Store.ActiveMessages(ctx, time.Now(), g.Cfg.Correspondent(), "reflection")
		if err == nil {
			for _, pin := range pins {
				// New letters are presented separately. Answered mail remains context until expiry.
				duplicate := false
				for _, l := range facts.Letters {
					if pin.Source == "user" && pin.RunID != "" && (strings.HasPrefix(pin.Body, l.Subject+" "+l.Body) || strings.HasPrefix(l.Subject+" "+l.Body, pin.Body)) {
						duplicate = true
						break
					}
				}
				if duplicate {
					continue
				}
				facts.Messages = append(facts.Messages, fmt.Sprintf("%s (%s, expires %s): %q", pin.Sender, calendar.Date(now, pin.Arrived), calendar.Date(now, pin.Expires), pin.Body))
			}
		}
	}
	entries, err := journal.Read()
	if err != nil {
		return answer, by, err
	}
	history := recentProse(entries)
	window := recallWindow(entries, g.Cfg.Reflection.RecentEntries, time.Now().UTC())
	past.Omitted = len(entries) - window
	// Oldest first (S24): a new entry is appended, so the prompt up to it is
	// the previous waking's, and the server serves it from cache.
	for i := window - 1; i >= 0; i-- {
		entry := entries[i]
		body := entry.Body
		// The previous writer produced these entries before source labels existed.
		if strings.HasPrefix(body, "Woke, read ") {
			body = "Go record: " + body
		}
		past.Recent = append(past.Recent, calendar.Stamp(now, entry.At)+" "+body)
	}
	if !g.IsSimulated() {
		if on, _ := g.Store.FeatureEnabled(ctx, garden.Feature, true); on {
			if state, e := g.Store.Garden(ctx); e == nil && state.Count > 0 {
				past.Ledger = append(past.Ledger, state.Pin(now))
			}
		}
	}
	runs, err := g.Store.Runs(ctx, 11, "")
	if err != nil {
		return answer, by, err
	}
	for _, r := range runs {
		if r.EndedAt != "" && (r.Trigger == "sim") == g.IsSimulated() {
			past.Ledger = append(past.Ledger, fmt.Sprintf("%s %s: %d readings, %d findings", calendar.Date(now, r.StartedAt), r.Outcome, r.Readings, r.Findings))
		}
	}
	size, err := g.Model.ContextSize(ctx)
	if err != nil {
		return answer, by, err
	}
	limit := min(g.Cfg.Reflection.PromptTokens, size-g.Model.MaxTokens)
	system := g.Cfg.AvatarPrompt(g.speaking().Reflection)
	facts.Plain = g.speaking().ID == voice.V4.ID
	facts.Structured = facts.Plain
	grammar := ""
	if facts.Structured {
		grammar = reflect.DocumentGrammar(past.Notes)
		system += " Your correspondent is " + g.Cfg.Correspondent() + "."
	}
	system = g.datedSystem(system)
	// Each attempt gets its own waking record. The current voice uses a
	// second plain question on retry. Earlier voices draw another form.
	for attempt := 1; attempt <= 2; attempt++ {
		facts.Retry = attempt > 1
		facts.Ask = reflect.Draw(g.currentRun, attempt)
		msgs := []model.Message{{Role: "system", Content: system}, {Role: "user"}}
		prompt, ferr := reflect.Fit(past, facts, limit, func(user string) (int, error) {
			msgs[1].Content = user
			return g.Model.InputTokens(ctx, msgs)
		})
		if ferr != nil {
			return answer, by, ferr
		}
		msgs[1].Content = prompt
		if facts.Plain {
			g.logf("reflection: attempt %d asks for a plain reflection", attempt)
		} else {
			g.logf("reflection: attempt %d asks %s", attempt, facts.Ask.ID())
		}
		_, by, err = g.completeWaking(ctx, "reflection", msgs, grammar, 1, func(raw string) error {
			var parseErr error
			answer, parseErr = reflect.Parse(raw)
			if parseErr != nil {
				return parseErr
			}
			err := history.check(answer.Diary)
			if err == nil {
				// A real newline. This was "\\n" -- a literal backslash-n, the Bash
				// heredoc gotcha in AGENTS.md -- which glued the last
				// word of the system prompt to the first word of the user turn.
				err = answer.Validate(system+"\n"+prompt, facts.Lines)
			}
			if err != nil {
				// Give the existing retry today's evidence without a prose
				// template to copy. Keep the charter, digest and ledger.
				past.Omitted += len(past.Recent)
				past.Recent = nil
			}
			return err
		})
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	if err == nil {
		g.keepWarm(ctx, g.loaded)
	}
	return answer, by, err
}

// recallMin is how many of the newest entries are kept however old they
// are, so a ghost waking after a long quiet still has its last words.
const recallMin = 3

// recallWindow is how many of the newest entries (entries are newest first)
// the reflection is shown: those written since the start of last week, at
// most `most`, and at least recallMin.
//
// ANCHORED TO THE WEEK, NOT A COUNT (S24). A window of the last N entries
// slides by one every waking, which changes the first entry shown, which
// breaks the cached prefix right after the digest. Anchored to Monday of last
// week, the window only grows until the week turns; older days belong to the
// weekly digest. The budget (reflection.prompt_tokens) still trims the
// oldest when the window outgrows it.
func recallWindow(entries []diary.Entry, most int, now time.Time) int {
	n := min(len(entries), most)
	since := weekStart(now).AddDate(0, 0, -7)
	keep := 0
	for keep < n && !entries[keep].At.Before(since) {
		keep++
	}
	return max(keep, min(n, recallMin))
}

// weekStart is 00:00 UTC on the Monday of t's week.
func weekStart(t time.Time) time.Time {
	t = t.UTC()
	back := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-back, 0, 0, 0, 0, time.UTC)
}
