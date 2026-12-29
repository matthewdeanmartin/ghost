package ghost

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func only(t *testing.T, st *store.Store) store.HouseCase {
	t.Helper()
	list, err := st.RecentCases(context.Background(), 10)
	if err != nil || len(list) != 1 {
		t.Fatal(len(list), "cases", err)
	}
	return list[0]
}

func TestGoKeepsOneCasePerProblem(t *testing.T) {
	ctx := context.Background()
	g, st := pageGhost(t, "", new([]string))
	read := func(c expert.Conclusion) {
		c.Sensor = "disk"
		v := map[string]expert.Conclusion{}
		if c.Rule != "" {
			v["disk"] = c
		}
		g.casesFrom(ctx, []taken{{r: sensor.Reading{Sensor: "disk", OK: true}}}, v)
	}
	low := expert.Conclusion{Rule: "disk.low", Severity: finding.SevWarning, Says: "Q: has 12 GB free. Clear the cache.", Because: []string{"disk: 12"}}
	read(low)
	low.Says = "Q: has 11 GB free. Clear the cache."
	read(low)
	if c := only(t, st); c.Title != "Q: has 11 GB free" || len(c.Comments) != 0 || c.WaitingOn != store.ForPerson {
		t.Fatalf("%+v", c)
	}
	low.Severity = finding.SevCritical
	read(low)
	if c := only(t, st); c.Severity != finding.SevCritical || len(c.Comments) != 1 {
		t.Fatalf("%+v", c)
	}
	// Quiet means another reading speaks for this one. That is not a fix.
	read(expert.Conclusion{Rule: "disk.other", Quiet: true})
	if c := only(t, st); c.Status != store.CaseOpen {
		t.Fatal("a quiet reading was taken for a fix")
	}
	read(expert.Conclusion{})
	if c := only(t, st); c.Status != store.CaseFixed {
		t.Fatal(c.Status)
	}
	read(low)
	c := only(t, st) // the same trouble a moment later is the same case
	if c.Status != store.CaseOpen {
		t.Fatal(c.Status)
	}
	// Left alone on purpose, it stays left alone until it has gone away once.
	c.Status = store.CaseClosed
	if err := st.SaveCase(ctx, &c); err != nil {
		t.Fatal(err)
	}
	read(low)
	if c := only(t, st); c.Status != store.CaseClosed {
		t.Fatal("reopened a case somebody closed")
	}
	read(expert.Conclusion{})
	read(low)
	if list, _ := st.OpenCases(ctx); len(list) != 1 || list[0].ID == c.ID {
		t.Fatal("trouble that came back has no case", list)
	}
}

// fakeHub answers one line on the first case, once, and remembers what it got.
type fakeHub struct {
	calls []map[string]any
	seen  string
	then  string
	down  bool
	taken bool
}

func (f *fakeHub) serve(t *testing.T) *hub.Config {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if f.down {
			w.WriteHeader(500)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		if json.Unmarshal(raw, &m) != nil || r.Header.Get("Authorization") != "Bearer key" || r.URL.Path != "/v1/sync" {
			t.Error("bad call", r.URL.Path)
		}
		f.calls = append(f.calls, m)
		out := map[string]any{"answers": []any{}, "letters": []any{}, "agent_seen": f.seen}
		if ids, _ := m["taken"].([]any); len(ids) > 0 {
			f.taken = true
		}
		if f.then != "" && !f.taken {
			at := time.Now().UTC().Format(time.RFC3339)
			out["answers"] = []any{map[string]any{"id": "answer-0001", "number": 1, "body": "Which folder grew?", "at": at, "status": "open", "waiting_on": f.then, "snooze_until": ""}}
			out["letters"] = []any{map[string]any{"id": "letter-0001", "body": "Is it snowing there?", "at": at}}
		}
		_ = json.NewEncoder(w).Encode(out)
	}))
	t.Cleanup(s.Close)
	return &hub.Config{URL: s.URL, Machine: "attic", Key: "key", Agent: "Dot"}
}

func TestAgentAnswersAndTheCaretakerReplies(t *testing.T) {
	ctx := context.Background()
	g, st := pageGhost(t, "The disk hums.", new([]string))
	g.AllTiers = false
	f := &fakeHub{seen: time.Now().UTC().Format(time.RFC3339)}
	g.Hub = f.serve(t)
	var files []string
	g.Care = func(_ context.Context, q caretaker.Question) (caretaker.Answer, error) {
		files = append(files, q.Case)
		r := map[string]any{"write": false, "letter": "", "claims": []any{}, "notebook": "Looked.", "watch": []any{}, "for_ghost": "", "remember": []any{}, "forget": []any{}, "cases": []any{}}
		if strings.Contains(q.Case, "Which folder grew?") {
			r["cases"] = []any{map[string]any{"case": 1, "title": "", "says": "The build cache.", "next": "agent"},
				map[string]any{"case": 1, "title": "", "says": "Never mind.", "next": "close"},
				map[string]any{"case": 0, "title": "The clock runs fast", "says": "Two minutes a week.", "next": "agent"}}
		}
		b, _ := json.Marshal(r)
		return caretaker.Answer{Model: "m", Text: string(b)}, nil
	}
	run := func() Outcome {
		t.Helper()
		out, err := g.Run(ctx, "schedule")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	run()
	if c := only(t, st); c.WaitingOn != store.ForAgent || !strings.Contains(files[0], "Case 1 [warning], open, waiting on the agent") {
		t.Fatalf("%+v\n%s", c, files[0])
	}
	sent := 0
	for _, c := range f.calls {
		sent += len(c["cases"].([]any))
	}
	if sent != 1 {
		t.Fatal("cases sent:", sent)
	}
	// The answer is a reason to look again on the same day.
	f.then = store.ForMachine
	run()
	if len(files) != 2 {
		t.Fatal("the caretaker was not told of the answer")
	}
	list, err := st.OpenCases(ctx)
	if err != nil || len(list) != 2 {
		t.Fatal(list, err)
	}
	if c := list[0]; c.WaitingOn != store.ForAgent || c.Status != store.CaseOpen || len(c.Comments) != 3 {
		t.Fatalf("%+v", c) // Go's case is not the caretaker's to close
	}
	if u, err := st.Unsent(ctx); err != nil || !u.Empty() || !f.taken {
		t.Fatalf("%+v %v", u, err)
	}
	past, fresh, err := st.Moments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range append(past, fresh...) {
		if m.About == penPal {
			n++
		}
	}
	if n != 1 {
		t.Fatal("letters that reached the ghost:", n)
	}
	// Told on arrival only.
	if run(); len(files) != 2 {
		t.Fatal("asked again with nothing new")
	}
}

func TestWarningRestsOnlyWhileTheAgentReads(t *testing.T) {
	for name, tc := range map[string]struct {
		free    float64
		seen    time.Duration
		down    bool
		letters int
	}{
		"the agent reads":      {12, time.Hour, false, 0},
		"the agent is away":    {12, 5 * 24 * time.Hour, false, 1},
		"the hub is down":      {12, time.Hour, true, 1},
		"critical goes anyway": {2, time.Hour, false, 1},
	} {
		t.Run(name, func(t *testing.T) {
			g, st := pageGhost(t, "The disk hums.", new([]string))
			g.Source = fixedSource{lowDisk(tc.free)}
			f := &fakeHub{seen: time.Now().Add(-tc.seen).UTC().Format(time.RFC3339), down: tc.down}
			g.Hub = f.serve(t)
			out, err := g.Run(context.Background(), "manual")
			if err != nil {
				t.Fatal(err)
			}
			// This ghost has never written, so a calm run still sends the note that
			// says it is alive. What counts is whether the warning is in it.
			if _, body := lastLetter(t, st); strings.Contains(body, "GB") != (tc.letters > 0) {
				t.Fatalf("%+v\n%s", out, body)
			}
		})
	}
}

func TestGhostWritesToItsPenPal(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "write a letter", &asked, "The poppy drank all of its water today.")
	g.Cfg.Realm, g.Hub, g.currentRun = config.RealmCanary, (&fakeHub{}).serve(t), "test"
	g.plan.Now = time.Now()
	if err := st.StartRun(ctx, "test", "schedule"); err != nil {
		t.Fatal(err)
	}
	g.writePenPal(ctx)
	if len(asked) != 0 {
		t.Fatal("asked for a letter with nothing to tell", asked)
	}
	if err := st.AddMoments(ctx, life.Moment{Day: g.plan.Day(), Kind: life.Water, About: "poppy", Text: "you watered the poppy"}); err != nil {
		t.Fatal(err)
	}
	g.writePenPal(ctx)
	letters, err := st.PenLetters(ctx, 5)
	if err != nil || len(letters) != 1 || letters[0].Author != "ghost" || !strings.HasPrefix(letters[0].Body, "The poppy drank") {
		t.Fatal(letters, err, asked)
	}
	if len(asked) != 2 || !strings.Contains(asked[1], "you watered the poppy") || !strings.Contains(asked[1], "Dot") {
		t.Fatal(asked)
	}
	if list, err := st.OpenCases(ctx); err != nil || len(list) != 0 {
		t.Fatal("a letter became a case", list, err)
	}
}

func TestGhostAsksAboutASmallThingOnce(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "clock", &asked)
	g.Cfg.Realm, g.Hub, g.currentRun = config.RealmCanary, (&fakeHub{}).serve(t), "test"
	g.plan.Now = time.Now()
	if err := st.StartRun(ctx, "test", "schedule"); err != nil {
		t.Fatal(err)
	}
	v := map[string]expert.Conclusion{"clock": {Severity: finding.SevInfo, Says: "The clock is slow by two minutes."},
		"disk": {Severity: finding.SevWarning, Says: "Q: is low."}, "battery": {Quiet: true}}
	g.wonder(ctx, v)
	if c := only(t, st); c.OpenedBy != "ghost" || c.Key != "ghost/clock" || strings.Contains(asked[0], "Q: is low") {
		t.Fatalf("%+v %v", c, asked)
	}
	g.wonder(ctx, v)
	if len(asked) != 1 {
		t.Fatal("asked again about the same thing")
	}
}
