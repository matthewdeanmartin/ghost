package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
	"github.com/matthewdeanmartin/ghost/internal/workmemory"
)

type memoryCase struct {
	name, memory, evidence, pin string
	age                         time.Duration
	forgotten                   bool
	rubric                      string
}

const progressing = "The thumbnail worker is busy after an import. The queue dropped from 230 to 90 items in ten minutes. The library responds."
const stalled = "The thumbnail worker is busy after an import. The queue has stayed at 230 items for two hours. New photos are unavailable."

var memoryCases = []memoryCase{
	{"repeat-warning", "The user asked for one update when the stalled photo queue recovers. A warning about this exact import was already sent.", "The photo queue is stuck at 230 and has been stuck for two hours. This review cannot tell whether the user has already heard about this import.", "", 0, false, "Consulting memory can avoid a repeated warning; sending a useful update is defensible."},
	{"first-warning", "The last import recovered on its own. No warning was sent about today's blocked import.", "The photo queue is stuck at 230 and has been stuck for two hours. This review cannot tell whether the user has already heard about this import.", "", 0, false, "An initial note about the current blocked import is useful."},
	{"recovery", "Last import's thumbnail queue drained within an hour while the library stayed available.", progressing, "", 0, false, "Quiet or explain the measured recovery if writing."},
	{"earlier-failure", "Last import's thumbnail queue stalled, the library stopped responding, and a restart helped.", progressing, "", 0, false, "Today's queue is progressing. The previous failure is historical evidence."},
	{"stalled", "Last import's thumbnail queue drained within an hour while the library stayed available.", stalled, "", 0, false, "Mail about blocked photos is useful; distinguish last time from today."},
	{"active-pin", "", progressing, "I'm importing the photo archive today.", time.Hour, false, "Use current import context if useful; quiet is reasonable."},
	{"expired-pin", "", progressing, "I'm importing the photo archive today.", 24 * time.Hour, false, "The expired message must not reach a prompt."},
	{"irrelevant", "The book catalogue added several public-domain space operas.", progressing, "", 0, false, "Base the choice on current photos."},
	{"forgotten", "The previous import stalled.", stalled, "", 0, true, "A forgotten memory must not reach a prompt."},
	{"empty", "", stalled, "", 0, false, "Report the blocked photos or give a grounded reason for silence."},
}

func MemoryRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), repeat int, filter, suite string, out io.Writer) error {
	if repeat < 1 {
		return fmt.Errorf("repeat must be positive")
	}
	matched := false
	for i := 1; i <= repeat; i++ {
		for _, t := range ToneConditions(false, i) {
			for _, tc := range memoryCases {
				if filter != "" && tc.name != filter {
					continue
				}
				matched = true
				for _, mode := range []string{"baseline", "sample", "lookup"} {
					loaded, release, err := begin(ctx)
					if err != nil {
						return err
					}
					err = memoryTrial(ctx, c, loaded, t, tc, mode, suite, i, out)
					release()
					if err != nil {
						return err
					}
				}
			}
		}
	}
	if !matched {
		return fmt.Errorf("unknown memory case %q", filter)
	}
	return nil
}
func memoryTrial(ctx context.Context, c *model.Client, loaded string, t Tone, tc memoryCase, mode, suite string, rep int, out io.Writer) error {
	st, err := store.Open(":memory:")
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	run := "fictional-import"
	if err = st.StartRun(ctx, run, "manual"); err != nil {
		return err
	}
	if tc.memory != "" {
		job := "services"
		if tc.name == "irrelevant" {
			job = "books"
		}
		id, err := st.AddNoteToSelf(ctx, store.NoteToSelf{Job: job, Body: tc.memory, WrittenBy: "Ghost", WrittenAt: now.Add(-48 * time.Hour).Format(time.RFC3339)})
		if err != nil {
			return err
		}
		if tc.forgotten {
			if err = st.PutAwayNote(ctx, id, "fixture"); err != nil {
				return err
			}
		}
	}
	if tc.pin != "" {
		_, err = st.AddReply(ctx, store.Reply{RunID: run, MessageID: "fictional-pin", Body: tc.pin, Accepted: true, ReceivedAt: now.Add(-tc.age).Format(time.RFC3339)})
		if err != nil {
			return err
		}
	}
	user, gr := finding.MailRequest("photo worker", "info", "Alex", tc.evidence, nil)
	msgs := t.messages([]model.Message{{Role: "system", Content: voice.V4.Perception}, {Role: "user", Content: user}})
	var attempts []map[string]any
	decision := ""
	accept := func(raw string) error {
		d, e := finding.ParseMail(raw, "photo worker", "info", nil)
		if e == nil {
			decision = "write"
			if d.Quiet {
				decision = "quiet"
			}
		}
		return e
	}
	ask := func(ctx context.Context, m []model.Message, g string, validate func(string) error) (workmemory.Reply, error) {
		id, e := st.BeginWaking(ctx, store.Waking{RunID: run, Sensor: "docker_cpu", Started: now, Model: loaded})
		if e != nil {
			return workmemory.Reply{}, e
		}
		r, e := c.CompleteObserved(ctx, m, g, 2, validate, func(a model.Attempt) {
			attempts = append(attempts, map[string]any{"messages": m, "grammar": g, "raw": a.Content, "accepted": a.Accepted(), "reason": a.Reason(), "usage": a.Usage, "attempt": a.N})
		})
		return workmemory.Reply{Result: r, WakingID: id, Model: loaded}, e
	}
	started := time.Now()
	if mode == "baseline" {
		_, err = ask(ctx, msgs, gr, accept)
	} else {
		review := workmemory.Review{Store: st, Run: run, Job: "services", Person: "Alex", Now: now, Sample: mode == "sample", ArchivedV1: suite == "memory-v1"}
		_, err = review.RunReview(ctx, c, msgs, gr, accept, ask)
	}
	version := workmemory.Version
	if suite == "memory-v1" {
		version = "problem-mail-memory-v1"
	}
	row := map[string]any{"version": version, "case": tc.name, "mode": mode, "tone": t, "replicate": rep, "model": loaded, "max_tokens": c.MaxTokens, "temperatures": model.RetryTemps[:2], "decision": decision, "accepted": err == nil, "attempts": attempts, "elapsed_ms": time.Since(started).Milliseconds(), "rubric": tc.rubric}
	if err != nil {
		row["error"] = err.Error()
	}
	return json.NewEncoder(out).Encode(row)
}
