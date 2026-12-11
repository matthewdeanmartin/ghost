package ghost

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// ReckonEvery is how often the ghost compacts its week (spec/GHOST.md 8.4).
const ReckonEvery = 7 * 24 * time.Hour

func (g *Ghost) digestPath() string  { return filepath.Join(g.Cfg.StateDir, "digest.md") }
func (g *Ghost) digestsPath() string { return filepath.Join(g.Cfg.StateDir, "digests.md") }

// ReckoningDue reports whether a week has passed since the last digest.
// A ghost that has never reckoned is due.
func (g *Ghost) ReckoningDue() bool {
	st, err := os.Stat(g.digestPath())
	return err != nil || time.Since(st.ModTime()) >= ReckonEvery
}

// Reckon is the weekly call. It runs AFTER a run, attached to that run's id,
// rather than as a run of its own: a reckoning observes nothing, and a run
// row for it would look like an observation to the gap and heartbeat logic.
//
// It always sends the weekly letter ("emails a digest regardless",
// spec/GHOST.md 8.4): the one scheduled letter the operator always gets, so
// the ghost's silence the rest of the week means something. If the model's
// part fails, the letter carries Go's count of the week and says why.
func (g *Ghost) Reckon(ctx context.Context, runID string) (string, error) {
	if g.IsSimulated() {
		return "", errors.New("a replay does not reckon: it has no week")
	}
	if g.loaded == "" {
		g.loaded = g.loadedModel(ctx)
	}
	since := time.Now().Add(-ReckonEvery)
	week, entries, err := g.weekSoFar(ctx, since)
	if err != nil {
		return "", err
	}

	res, self, by, rerr := g.reckonWithModel(ctx, entries, week)
	var parts []string
	var charterPending bool
	if rerr == nil {
		var b strings.Builder
		b.WriteString(res.Note + "\n")
		writeByline(&b, by)
		b.WriteString("\nWhat I'm carrying forward:\n\n" + res.Digest + "\n")
		writeByline(&b, by)
		if res.Charter != "" {
			if id, err := g.proposeCharter(ctx, runID, self, res.Charter); err != nil {
				g.logf("reckoning: charter proposal refused: %v", err)
			} else {
				charterPending = true
				fmt.Fprintf(&b, "\nI'd like to add this to my charter (proposal %d, on the approvals page):\n\n  %s\n", id, res.Charter)
				writeByline(&b, by)
			}
		}
		parts = append(parts, b.String())
		if err := g.keepDigest(res.Digest, by); err != nil {
			rerr = fmt.Errorf("digest not saved: %w", err)
			parts = append(parts, "(The digest above could not be saved: "+err.Error()+")\n")
		}
	} else {
		g.logf("reckoning: %v", rerr)
		parts = append(parts, "The ghost's own account of the week wasn't written: "+rerr.Error()+
			"\nThe count below is Go's. Last week's digest is unchanged.\n")
	}
	parts = append(parts, "The week, counted:\n\n"+week.Table())

	var body strings.Builder
	body.WriteString(strings.Join(parts, "\n"))
	body.WriteString("\n" + strings.Repeat("-", 60) + "\n")
	body.WriteString("Lines marked ~ were written by the model named there. Everything else,\n" +
		"including every count, was written by Go.\n")
	fmt.Fprintf(&body, "\nmodel: %s\nvoice: %s\nrun:   %s\n", g.loaded, g.speaking().ID, runID)
	path, err := g.post(ctx, runID, mail.Letter{Subject: "[ghost] the week", Body: body.String(), ReviewPending: charterPending})
	if err != nil {
		return "", err
	}
	g.logf("weekly letter -> %s", path)
	return path, rerr
}

// weekSoFar counts the week in Go and collects its diary entries, oldest first.
func (g *Ghost) weekSoFar(ctx context.Context, since time.Time) (reflect.Week, []string, error) {
	w := reflect.Week{Days: int(ReckonEvery.Hours() / 24)}
	runs, err := g.Store.Runs(ctx, 500, "")
	if err != nil {
		return w, nil, err
	}
	for _, r := range runs {
		at, err := time.Parse(time.RFC3339, r.StartedAt)
		if err != nil || at.Before(since) || r.Trigger == "sim" {
			continue
		}
		w.Runs++
		if r.Outcome == "failed" {
			w.Failed++
		}
		w.Findings += r.Findings
		w.Letters += r.Letters
	}
	journal := diary.Diary{Path: g.Cfg.DiaryPath()}
	all, err := journal.Read()
	if err != nil {
		return w, nil, err
	}
	var entries []string
	for i := len(all) - 1; i >= 0; i-- { // Read gives newest first
		if !all[i].At.IsZero() && all[i].At.After(since) {
			entries = append(entries, all[i].At.Format("2006-01-02 15:04Z")+" "+all[i].Body)
		}
	}
	w.Entries = len(entries)
	return w, entries, nil
}

// reckonWithModel also returns the charter text the model was shown, which
// a charter proposal is made against.
func (g *Ghost) reckonWithModel(ctx context.Context, entries []string, week reflect.Week) (reflect.Reckoning, string, Byline, error) {
	raw, err := os.ReadFile(g.Cfg.BuddhaPath())
	if err != nil {
		return reflect.Reckoning{}, "", Byline{}, fmt.Errorf("no charter: %w", err)
	}
	res, by, err := g.reckonPrompted(ctx, g.Cfg.RenderCharter(string(raw)), entries, week)
	return res, string(raw), by, err
}

func (g *Ghost) reckonPrompted(ctx context.Context, self string, entries []string, week reflect.Week) (reflect.Reckoning, Byline, error) {
	var res reflect.Reckoning
	var by Byline
	prev, err := os.ReadFile(g.digestPath())
	if err != nil && !os.IsNotExist(err) {
		return res, by, err
	}
	size, err := g.Model.ContextSize(ctx)
	if err != nil {
		return res, by, err
	}
	limit := min(g.Cfg.Reflection.PromptTokens, size-g.Model.MaxTokens)
	system := g.speaking().ReckoningPrompt()
	grammar := ""
	structured := g.speaking().ID == voice.V4.ID
	if structured {
		grammar = reflect.WeeklyGrammar
	}
	msgs := []model.Message{{Role: "system", Content: system}, {Role: "user"}}
	// Fit: drop the OLDEST entries first. What survives is the most recent
	// part of the week, and the prompt says how many were left out.
	kept := entries
	for {
		msgs[1].Content = reflect.WeekPrompt(self, string(prev), kept, week, structured)
		if dropped := len(entries) - len(kept); dropped > 0 {
			msgs[1].Content += fmt.Sprintf("\n(%d earlier entries from this week didn't fit and are left out.)\n", dropped)
		}
		n, err := g.Model.InputTokens(ctx, msgs)
		if err != nil {
			return res, by, err
		}
		if n <= limit {
			break
		}
		if len(kept) == 0 {
			return res, by, fmt.Errorf("charter and digest alone need %d tokens, budget %d", n, limit)
		}
		kept = kept[1:]
	}
	_, by, err = g.completeWaking(ctx, "reckoning", msgs, grammar, 2, func(raw string) error {
		var perr error
		res, perr = reflect.ParseReckoning(raw)
		if perr != nil {
			return perr
		}
		return res.Validate(system+"\n"+msgs[1].Content, kept)
	})
	return res, by, err
}

// keepDigest replaces digest.md atomically and appends to digests.md, the
// append-only history of every digest. The current digest is what reflection
// reads; the history is so no week's choice is ever lost by the next one.
func (g *Ghost) keepDigest(digest string, by Byline) error {
	stamp := time.Now().UTC().Format("2006-01-02 15:04Z")
	h, err := os.OpenFile(g.digestsPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, werr := fmt.Fprintf(h, "## %s (%s)\n\n%s\n\n", stamp, by.Short(), digest)
	if cerr := h.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	tmp := g.digestPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(digest+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, g.digestPath())
}
