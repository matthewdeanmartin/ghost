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
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// ReckonEvery is how often the ghost compacts its week (S15).
const ReckonEvery = 7 * 24 * time.Hour

func (g *Ghost) digestPath() string  { return filepath.Join(g.Cfg.StateDir, "digest.md") }
func (g *Ghost) digestsPath() string { return filepath.Join(g.Cfg.StateDir, "digests.md") }

// The delivered letter is the weekly clock. Compaction has its own receipt.
func (g *Ghost) ReckoningDue() bool {
	last, err := g.Store.LastWeekly(context.Background())
	if err != nil {
		g.logf("weekly history: %v", err)
		return false
	}
	return time.Since(last) >= ReckonEvery
}

// Retry only the missed digest on the next available day.
func (g *Ghost) digestRetry(ctx context.Context) bool {
	if !g.Cfg.HasModel() {
		return false
	}
	last, _, e := g.Store.LastJob(ctx, "digest", "done")
	if e != nil {
		return false
	}
	failed, _, e := g.Store.LastJob(ctx, "digest", "failed")
	return e == nil && failed.After(last) && time.Since(failed) >= 24*time.Hour
}

// Reckon is the weekly call. It runs after operational mail, attached to that run's id,
// rather than as a run of its own: a reckoning observes nothing, and a run
// row for it would look like an observation to the gap and heartbeat logic.
//
// It always sends the weekly letter ("emails a digest regardless",
// S15): the one scheduled letter the operator always gets, so
// the ghost's silence the rest of the week means something. If the model's
// part fails, the letter carries Go's count of the week and says why.
func (g *Ghost) Reckon(ctx context.Context, runID string) (string, error) {
	return g.reckon(ctx, runID, true)
}
func (g *Ghost) reckon(ctx context.Context, runID string, send bool) (string, error) {
	if g.IsSimulated() {
		return "", errors.New("a replay does not reckon: it has no week")
	}
	if g.loaded == "" && g.Cfg.HasModel() {
		g.loaded = g.loadedModel(ctx)
	}
	since, _, err := g.Store.LastJob(ctx, "digest", "done")
	if err != nil {
		return "", err
	}
	if since.IsZero() {
		since = time.Now().Add(-ReckonEvery)
		if fi, e := os.Stat(g.digestPath()); e == nil && fi.ModTime().Before(since) {
			since = fi.ModTime()
		}
	}
	week, entries, err := g.weekSoFar(ctx, since)
	if err != nil {
		return "", err
	}

	attempt, err := g.Store.StartJob(ctx, runID, "digest", since.UTC().Format(time.RFC3339), "running", "")
	if err != nil {
		return "", err
	}
	modelCtx, cancel := reserve(ctx, 10*time.Second)
	defer cancel()
	var res reflect.Reckoning
	var self string
	var by Byline
	var rerr error
	own := g.Model != nil && g.Model.Cloud == nil && g.Cfg.HasModel() && g.Cfg.Reflection.Style != "full"
	if own {
		res, by, rerr = g.lookBack(modelCtx, since)
	} else {
		res, self, by, rerr = g.reckonWithModel(modelCtx, entries, week)
	}
	var parts []string
	var charterPending bool
	if rerr == nil {
		var b strings.Builder
		b.WriteString(res.Note + "\n")
		writeByline(&b, by)
		if res.Margin != "" {
			b.WriteString(res.Margin + "\n")
		}
		if own {
			b.WriteString("\nThe week it was looking back on, counted by Go:\n\n" + res.Digest + "\n")
		} else {
			b.WriteString("\nWhat I'm carrying forward:\n\n" + res.Digest + "\n")
			writeByline(&b, by)
		}
		if send && res.Charter != "" {
			if id, err := g.proposeCharter(ctx, runID, self, res.Charter); err != nil {
				g.logf("reckoning: charter proposal refused: %v", err)
			} else {
				charterPending = true
				fmt.Fprintf(&b, "\nI'd like to add this to my charter (proposal %d, on the approvals page):\n\n  %s\n", id, res.Charter)
				writeByline(&b, by)
			}
		}
		parts = append(parts, b.String())
		signed := by.Short()
		if own {
			signed = "Go"
		}
		if err := g.keepDigest(res.Digest, signed); err != nil {
			rerr = fmt.Errorf("digest not saved: %w", err)
			parts = append(parts, "(The digest above could not be saved: "+err.Error()+")\n")
		}
	} else {
		g.logf("reckoning: %v", rerr)
		parts = append(parts, "The ghost's own account of the week wasn't written: "+rerr.Error()+
			"\nThe count below is Go's. Last week's digest is unchanged.\n")
	}
	state, reason := "done", "digest saved"
	if rerr != nil {
		state, reason = "failed", "digest unchanged"
	}
	if errors.Is(rerr, errQuietWeek) {
		state, reason, rerr = "done", "a quiet week", nil
	}
	if !g.Cfg.HasModel() {
		state, reason, rerr = "deferred", "model disabled", nil
	}
	if err := g.Store.FinishJob(ctx, attempt, state, reason); err != nil {
		return "", err
	}
	if !send {
		return "", rerr
	}
	parts = append(parts, "The week, counted:\n\n"+week.Table())

	var body strings.Builder
	body.WriteString(strings.Join(parts, "\n"))
	body.WriteString("\n" + strings.Repeat("-", 60) + "\n")
	body.WriteString("Lines marked ~ were written by the model named there. Everything else,\n" +
		"including every count, was written by Go.\n")
	fmt.Fprintf(&body, "\nmodel: %s\nvoice: %s\nrun:   %s\n", g.loaded, g.speaking().ID, runID)
	delivery, err := g.Store.StartJob(ctx, runID, "weekly mail", time.Now().Format(time.DateOnly), "running", "")
	if err != nil {
		return "", err
	}
	path, err := g.post(ctx, runID, mail.Letter{Subject: "[ghost] the week", Body: body.String(), ReviewPending: charterPending})
	if err != nil {
		g.Store.FinishJob(ctx, delivery, "failed", "check outbox")
	} else {
		err = g.Store.FinishJob(ctx, delivery, "done", "delivered")
	}
	if err != nil {
		return "", err
	}
	g.logf("weekly letter -> %s", path)
	return path, rerr
}

// weekSoFar counts the week in Go and collects its diary entries, oldest first.
func (g *Ghost) weekSoFar(ctx context.Context, since time.Time) (reflect.Week, []string, error) {
	w := reflect.Week{Days: max(1, int(time.Since(since).Hours()/24))}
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
			entries = append(entries, calendar.Stamp(g.wakingTime(), all[i].At)+" "+all[i].Body)
		}
	}
	w.Entries = len(entries)
	return w, entries, nil
}

// reckonWithModel also returns the charter text the model was shown, which
// a charter proposal is made against.
func (g *Ghost) reckonWithModel(ctx context.Context, entries []string, week reflect.Week) (reflect.Reckoning, string, Byline, error) {
	if !g.Cfg.HasModel() || g.Model == nil {
		return reflect.Reckoning{}, "", Byline{}, errors.New("model disabled")
	}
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
	system := g.Cfg.AvatarPrompt(g.speaking().ReckoningPrompt())
	grammar := ""
	structured := g.speaking().ID == voice.V4.ID
	if structured {
		grammar = reflect.WeeklyGrammar
	}
	system = g.datedSystem(system)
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
	if omitted := len(entries) - len(kept); omitted > 0 {
		g.decision(ctx, "digest coverage", "omitted", fmt.Sprintf("%d entries from %s through %s remain in the diary", omitted, entries[0][:17], entries[omitted-1][:17]))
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
func (g *Ghost) keepDigest(digest, by string) error {
	stamp := time.Now().UTC().Format("2006-01-02 15:04Z")
	h, err := os.OpenFile(g.digestsPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, werr := fmt.Fprintf(h, "## %s (%s)\n\n%s\n\n", stamp, by, digest)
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
