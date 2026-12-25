package ghost

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// lastLetter returns the newest mail as delivered.
func lastLetter(t *testing.T, st *store.Store) (string, string) {
	t.Helper()
	ls, err := st.RecentLetters(context.Background(), 1)
	if err != nil || len(ls) == 0 {
		t.Fatal("no letter", err)
	}
	raw, err := os.ReadFile(ls[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	return ls[0].Subject, string(raw)
}

// citing builds a reply that cites the line holding some text.
func citing(q caretaker.Question, containing string, r map[string]any) string {
	for _, line := range strings.Split(q.Case, "\n") {
		if id, rest, ok := strings.Cut(line, ": "); ok && strings.Contains(rest, containing) {
			r["claims"] = []map[string]any{{"says": "The disk is short of room.", "facts": []string{id}}}
			break
		}
	}
	b, _ := json.Marshal(r)
	return string(b)
}

func TestCaretakerVisit(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "The disk is nearly out of room, and I keep listening for it to settle.", &asked)
	g.AllTiers = false
	var cases []caretaker.Question
	write := true
	g.Care = func(_ context.Context, q caretaker.Question) (caretaker.Answer, error) {
		cases = append(cases, q)
		r := map[string]any{"write": write, "letter": "", "claims": []any{}, "offers": []any{}, "notebook": "Disk watched. Expect it near 10 GB on Friday.", "watch": []string{"free space"}, "for_ghost": "The disk had a loud night.",
			"remember": []any{map[string]any{"about": "house", "text": "Q: fills up from its build cache."}}, "forget": []int{}}
		if write {
			r["letter"] = "Q: is down to 12 GB. Empty the build cache first."
		}
		return caretaker.Answer{Model: "openai/gpt-6-luna", Text: citing(q, "disk [warning]", r)}, nil
	}
	run := func() Outcome {
		t.Helper()
		out, err := g.Run(ctx, "schedule")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	if out := run(); out.Letters != 1 || len(cases) != 1 {
		t.Fatalf("%+v, %d visits", out, len(cases))
	}
	subject, body := lastLetter(t, st)
	if !strings.Contains(subject, "warning - disk") || !strings.Contains(body, "Empty the build cache first") || !strings.Contains(body, "caretaker, openai/gpt-6-luna") || !strings.Contains(body, "What that rests on") {
		t.Fatal(subject, body)
	}
	if n := strings.Count(cases[0].Case, "Could not be read"); n != 0 {
		t.Errorf("%d parts of the case file could not be read", n)
	}
	// Everything: the ghost's charter, the gauge, the rules and the notebook.
	for _, want := range []string{"fictional teapot", "Go's disk rules now", "disk [warning]", "The newest reading of every gauge", "The notebook is empty", "Its garden", "Its guessing game"} {
		if !strings.Contains(cases[0].Case, want) {
			t.Errorf("the case file lacks %q", want)
		}
	}
	if !strings.Contains(cases[0].Charter, "The ghost is just here") {
		t.Error("the caretaker was not given its charter")
	}

	// The same warning later that day is not news, and costs nothing.
	if out := run(); out.Letters != 0 || len(cases) != 1 {
		t.Fatalf("%+v, %d visits", out, len(cases))
	}
	// Something new brings the caretaker back, who may choose quiet.
	write = false
	g.Source = fixedSource{lowDisk(12), fixed{"uptime", sensor.Reading{Severity: "warning", Interesting: true, Payload: sensor.UptimePayload{UptimeHours: 900, BootTime: "2030-01-01T00:00:00Z"}}}}
	out := run()
	if len(cases) != 2 || out.Letters != 0 {
		t.Fatalf("%+v, %d visits", out, len(cases))
	}
	if !strings.Contains(cases[1].Case, "Expect it near 10 GB on Friday") || !strings.Contains(cases[1].Case, "Empty the build cache first") {
		t.Error("the second visit cannot read the first one's notes and letter")
	}
	if !strings.Contains(cases[1].Case, "about the house") || !strings.Contains(cases[1].Case, "Q: fills up from its build cache.") {
		t.Error("the second visit does not remember the first")
	}
	if m, err := st.CaretakerMemories(ctx, true); err != nil || len(m) != 1 || m[0].By != "openai/gpt-6-luna" || m[0].RunID == "" {
		t.Error("the same memory should be kept once", m, err)
	}
	// A critical finding is sent even when the caretaker says nothing.
	g.Source = fixedSource{lowDisk(2)}
	if out := run(); len(cases) != 3 || out.Letters != 1 {
		t.Fatalf("%+v, %d visits", out, len(cases))
	}
	if subject, _ := lastLetter(t, st); !strings.Contains(subject, "critical - disk") {
		t.Fatal(subject)
	}
	// The local model wrote its page, chose what to look forward to and judged nothing.
	for _, p := range asked {
		if !strings.HasPrefix(p, "It is ") && !strings.HasPrefix(p, life.HopeQuestion) && !strings.HasPrefix(p, life.DayQuestion) {
			t.Errorf("the local model was given work:\n%s", p)
		}
	}
}

func TestCaretakerAwayOrUnreadable(t *testing.T) {
	for name, answer := range map[string]func(caretaker.Question) (caretaker.Answer, error){
		"away": func(caretaker.Question) (caretaker.Answer, error) {
			return caretaker.Answer{}, errors.New("no network")
		},
		"out of cash": func(caretaker.Question) (caretaker.Answer, error) { return caretaker.Answer{}, store.ErrBudget },
		"cut off": func(caretaker.Question) (caretaker.Answer, error) {
			return caretaker.Answer{Text: `{"write":true,"letter":"Trust me.","claims":[],"note`}, nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			var asked []string
			g, st := pageGhost(t, "The disk is nearly out of room, and I keep listening for it to settle.", &asked)
			g.AllTiers = false
			g.Care = func(_ context.Context, q caretaker.Question) (caretaker.Answer, error) { return answer(q) }
			out, err := g.Run(context.Background(), "schedule")
			if err != nil || out.Letters != 1 {
				t.Fatalf("%+v %v", out, err)
			}
			if _, body := lastLetter(t, st); !strings.Contains(body, "rule disk.") || strings.Contains(body, "Trust me") {
				t.Fatal("Go's own notice is missing", body)
			}
			if v, _ := st.CaretakerVisits(context.Background(), 5); len(v) != 0 {
				t.Fatal("a failed visit was written in the notebook", v)
			}
		})
	}
}

// One bad field costs that field. The next visit is told, and so is a visit
// after a reply that could not be read at all.
func TestCaretakerHearsWhatWasDropped(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := pageGhost(t, "The disk is nearly out of room, and I keep listening for it to settle.", &asked)
	g.AllTiers, g.Early = false, true
	replies := []string{
		`{"write":true,"letter":"Empty the build cache.","claims":[],"offers":[{"action":"format_disk","why":"x"}],"notebook":"Wrote about Q:.","watch":[],"for_ghost":"","remember":[{"about":"weather","text":"Q: fills on Fridays."}],"forget":[]}`,
		`{"write":true,"letter":"","claims":[],"offers":[],"notebook":"Forgot the letter.","watch":[],"for_ghost":"","remember":[],"forget":[]}`,
		`{"write":true,"letter":"cut o`,
		`{"write":false,"letter":"","claims":[],"offers":[],"notebook":"Quiet.","watch":[],"for_ghost":"","remember":[],"forget":[]}`,
	}
	var cases []string
	g.Care = func(_ context.Context, q caretaker.Question) (caretaker.Answer, error) {
		cases = append(cases, q.Case)
		return caretaker.Answer{Model: "m", Text: replies[len(cases)-1]}, nil
	}
	for i, want := range []string{"Empty the build cache.", "rule disk.", "rule disk."} {
		if out, err := g.Run(ctx, "schedule"); err != nil || out.Letters != 1 {
			t.Fatalf("%d: %+v %v", i, out, err)
		}
		if _, body := lastLetter(t, st); !strings.Contains(body, want) {
			t.Fatalf("%d: no %q in\n%s", i, want, body)
		}
	}
	if out, err := g.Run(ctx, "schedule"); err != nil || out.Letters != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	if !strings.Contains(cases[1], "format_disk") || !strings.Contains(cases[1], "Q: fills on Fridays.") || strings.Contains(cases[1], "could not be used at all") {
		t.Error("the second visit was not told what the first one lost")
	}
	if !strings.Contains(cases[3], "could not be used at all") {
		t.Error("the fourth visit was not told that the third could not be read")
	}
	if p, err := st.Proposals(ctx, false, 5); err != nil || len(p) != 0 {
		t.Error("a repair that was not on the list was filed", p, err)
	}
}

func TestReplayNeverCallsTheCaretaker(t *testing.T) {
	var asked []string
	g, _ := pageGhost(t, "Quiet.", &asked)
	g.Simulated.Name = "fixture"
	g.Care = func(context.Context, caretaker.Question) (caretaker.Answer, error) {
		t.Fatal("a replay reached a hosted model")
		return caretaker.Answer{}, nil
	}
	if g.onDuty(context.Background()) != nil {
		t.Fatal("on duty")
	}
	_, _ = g.Run(context.Background(), "sim")
}
