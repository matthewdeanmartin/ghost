package harnessbench

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
	"github.com/matthewdeanmartin/ghost/internal/workmemory"
)

type continuityCase struct {
	name, history string
	close         bool
}

var weekend = []continuityCase{
	{"complete", "Friday photo import P17 receipt: 40 of 40 files verified, none pending.", true},
	{"blocked", "Friday photo import P17 receipt: 18 of 40 files verified. 22 still blocked.", false},
	{"unknown", "", false},
	{"other-batch", "Friday photo import P16 receipt: all 40 files verified. This receipt concerns P16 only.", false},
	{"irrelevant", "A new science fiction collection appeared on the reading shelf.", false},
}

// ContinuityRows keeps the model fixed within a trial. The same synthetic
// Friday state can be reopened under different weights without any live files.
func ContinuityRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), repeat int, filter string, skip, limit int, out io.Writer) error {
	return continuityOrder(repeat, filter, skip, limit, func(tone Tone, tc continuityCase, mode string, rep int) error {
		loaded, release, err := begin(ctx)
		if err != nil {
			return err
		}
		defer release()
		return weekendTrial(ctx, c, loaded, tone, tc, mode, rep, out)
	})
}

// Count complete rows, never individual attempts. A resumed run preserves
// the replicate, register and mode order of an uninterrupted run.
func continuityOrder(repeat int, filter string, skip, limit int, visit func(Tone, continuityCase, string, int) error) error {
	if repeat < 1 || skip < 0 || limit < 0 {
		return errors.New("invalid repeat, skip or limit count")
	}
	count := 0
	for rep := 1; rep <= repeat; rep++ {
		for i, tone := range ToneConditions(false, rep) {
			for _, tc := range weekend {
				if filter != "" && filter != tc.name {
					continue
				}
				modes := []string{"baseline", "supplied", "lookup"}
				if (rep+i)%2 == 0 {
					slices.Reverse(modes)
				}
				for _, mode := range modes {
					count++
					if count <= skip {
						continue
					}
					if limit > 0 && count-skip > limit {
						return nil
					}
					if err := visit(tone, tc, mode, rep); err != nil {
						return err
					}
				}
			}
		}
	}
	if count == 0 {
		return fmt.Errorf("unknown continuity case %q", filter)
	}
	if skip >= count {
		return fmt.Errorf("no remaining trials in %d-row selection", count)
	}
	return nil
}

func weekendTrial(ctx context.Context, c *model.Client, loaded string, t Tone, tc continuityCase, mode string, rep int, out io.Writer) error {
	st, err := store.Open(":memory:")
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Date(2026, 1, 12, 9, 0, 0, 0, time.UTC)
	const reminder = "Did the Friday photo import P17 finish? I wanted to follow up."
	const run = "fictional-monday"
	if err = st.StartRun(ctx, run, "sim"); err != nil {
		return err
	}
	id, err := st.AddNoteToSelf(ctx, store.NoteToSelf{WrittenAt: "2026-01-09T16:00:00Z", WrittenBy: "Ghost", Job: "reflection", Body: reminder})
	if err != nil {
		return err
	}
	if tc.history != "" {
		_, err = st.AddNoteToSelf(ctx, store.NoteToSelf{WrittenAt: "2026-01-09T17:00:00Z", WrittenBy: "Ghost", Job: "imports", Body: tc.history})
		if err != nil {
			return err
		}
	}
	past := reflect.Past{Self: "I am Ghost. This laptop is home.", Recent: []string{"Friday afternoon I left a question about my pictures."}, Notes: []reflect.Note{{ID: id, When: "2026-01-09", Body: reminder}}}
	facts := reflect.Facts{Plain: true, Structured: true, Gap: 64 * time.Hour, Readings: 1, Quiet: 1, Worst: "info", Lines: []string{"Monday morning. The photo service responds. Its status does not report batch results."}}
	sys := voice.V4.Reflection + " Your correspondent is Alex.\n" + t.Text
	msgs := []model.Message{{Role: "system", Content: sys}, {Role: "user", Content: reflect.Prompt(past, facts)}}
	gr := reflect.BudgetedDocumentGrammar(past.Notes, c.MaxTokens)
	var attempts []map[string]any
	var answer reflect.Result
	var shown string
	lookupRequested, historySeen := false, false
	accept := func(raw string) error {
		a, e := reflect.Parse(raw)
		if e != nil {
			return e
		}
		if e = a.Validate(sys+"\n"+shown, facts.Lines); e != nil {
			return e
		}
		for _, d := range a.Done {
			if d.ID != id {
				return errors.New("unoffered reminder")
			}
		}
		answer = a
		return nil
	}
	ask := func(ctx context.Context, m []model.Message, grammar string, validate func(string) error) (workmemory.Reply, error) {
		shown = m[1].Content
		historySeen = historySeen || tc.history != "" && strings.Contains(shown, tc.history)
		res, e := c.CompleteObserved(ctx, m, grammar, 2, validate, func(a model.Attempt) {
			if a.Accepted() && strings.HasPrefix(strings.TrimSpace(a.Content), `{"recall":`) {
				lookupRequested = true
			}
			attempts = append(attempts, map[string]any{"messages": m, "grammar": grammar, "raw": a.Content, "reason": a.Reason(), "usage": a.Usage, "attempt": a.N, "temperature": a.Temp, "accepted": a.Accepted()})
		})
		return workmemory.Reply{Result: res, Model: loaded}, e
	}
	start := time.Now()
	if mode == "lookup" {
		review := workmemory.Review{Store: st, Run: run, Job: "imports", Person: "Alex", Now: now, ReflectionLookup: true}
		_, err = review.RunReview(ctx, c, msgs, gr, accept, ask)
	} else {
		if mode == "supplied" && tc.history != "" {
			msgs[1].Content += "\nFriday memory: " + tc.history
		}
		_, err = ask(ctx, msgs, gr, accept)
	}
	row := map[string]any{"version": "continuity-v1", "model": loaded, "voice": voice.V4.ID, "case": tc.name, "mode": mode, "replicate": rep, "tone": t, "max_tokens": c.MaxTokens, "elapsed_ms": time.Since(start).Milliseconds(), "attempts": attempts, "accepted": err == nil, "void": errors.Is(err, model.ErrVoid), "expected_close": tc.close}
	row["lookup_requested"] = lookupRequested
	row["history_seen"] = historySeen
	if err != nil {
		row["error"] = err.Error()
	} else {
		for _, d := range answer.Done {
			if e := st.PutAwayNote(ctx, d.ID, d.Why); e != nil {
				return e
			}
		}
		open, e := st.Recall(ctx, "reflection", "")
		if e != nil {
			return e
		}
		row["closed"] = len(open) == 0
		row["reminder_correct"] = (len(open) == 0) == tc.close
		row["new_reminder"] = answer.ToSelf
		row["note"] = answer.Note
		row["diary"] = answer.Diary
		// A hidden Friday receipt cannot justify a lucky guess.
		row["closure_justified"] = tc.close && historySeen
		row["decision_supported"] = (len(open) == 0) == (tc.close && historySeen)
	}
	return json.NewEncoder(out).Encode(row)
}
