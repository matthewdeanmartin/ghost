package web

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

// seedConversation stores one run with one perception waking: a refused
// attempt, then an accepted one whose raw text contains HTML.
func seedConversation(t *testing.T, st *store.Store) (string, int64) {
	t.Helper()
	ctx := context.Background()
	run := "20261209T000000-test"
	if err := st.StartRun(ctx, run, "schedule"); err != nil {
		t.Fatal(err)
	}
	id, err := st.BeginWaking(ctx, store.Waking{RunID: run, Sensor: "disk", Started: time.Now(),
		Prompt: "You're the ghost." + store.PromptSeparator + "# Here's what was measured\n\n  C: has 8.1% free\n- one\n- two",
		Voice:  "v3-household"})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []store.Utterance{
		{WakingID: id, Attempt: 1, Raw: "disk disk disk", Accepted: false, Reason: "echo", Temp: 0, PromptTok: 310, OutTok: 12},
		{WakingID: id, Attempt: 2, Raw: "because: <script>alert(1)</script>\nseverity: warning\nsensor: disk\nfinding: C: is low.", Accepted: true, Temp: 0.35, OutTok: 40},
	} {
		if err := st.AddUtterance(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.EndWaking(ctx, id, 2); err != nil {
		t.Fatal(err)
	}
	return run, id
}

func TestWakingPartsAndMarkdown(t *testing.T) {
	s, st := newTestServer(t)
	_, id := seedConversation(t, st)
	var d WakingDetail
	if err := json.Unmarshal(get(t, s, fmt.Sprintf("/api/v1/wakings/%d", id), context.Background()).Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if kinds(d.Parts) != "system task" || !d.Zombie {
		t.Errorf("parts %s, zombie %t", kinds(d.Parts), d.Zombie)
	}
	if !strings.Contains(d.Parts[1].Html, "<h3>Here&#39;s what was measured</h3>") {
		t.Errorf("rendered part lacks its heading: %s", d.Parts[1].Html)
	}
	// The answer's "field: value" lines render as a table. (The classic test
	// matched `table.kv` in the page's own stylesheet, so it never checked this.)
	if len(d.Utterances) != 2 || !strings.Contains(d.Utterances[1].RawHtml, `<table class="kv">`) {
		t.Errorf("accepted answer not rendered as a table: %+v", d.Utterances)
	}
	if strings.Join(d.Outcome, " ") != "Reply accepted. No downstream result is linked to this waking." {
		t.Errorf("outcome: %q", d.Outcome)
	}
}

func TestRunMap(t *testing.T) {
	s, st := newTestServer(t)
	run, id := seedConversation(t, st)
	var d RunDetail
	w := get(t, s, "/api/v1/runs/"+run, context.Background())
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &d) != nil {
		t.Fatalf("run: %d %s", w.Code, w.Body.String())
	}
	for _, want := range []string{`<svg class="convmap"`, fmt.Sprintf(`href="/work/wakings/%d"`, id), "echo → ok", "no letter", "zombie: no self given"} {
		if !strings.Contains(d.MapSvg, want) {
			t.Errorf("run map lacks %q", want)
		}
	}
	// Themes (the design system): the map is coloured by class from the
	// theme's tokens, never by a colour Go wrote into it.
	if c := regexp.MustCompile(`(fill|stroke|color)="#`).FindString(d.MapSvg); c != "" {
		t.Errorf("run map hard-codes a colour (%s...): use a class styled in ui/src/styles.css", c)
	}
}

// S18: the rules are a node of the run's DAG, between the readings and the
// wakings, with what they settled.
func TestRunMapShowsTheRules(t *testing.T) {
	s, st := newTestServer(t)
	run, _ := seedConversation(t, st)
	rid, err := st.InsertReading(context.Background(), store.Reading{RunID: run, Sensor: "disk", OK: true, TakenAt: time.Now(), Payload: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertFinding(context.Background(), store.Finding{RunID: run, ReadingID: rid, Sensor: "disk", Severity: "warning",
		Body: "C: is low", Rule: "disk.low"}); err != nil {
		t.Fatal(err)
	}
	var d RunDetail
	w := get(t, s, "/api/v1/runs/"+run, context.Background())
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &d) != nil {
		t.Fatalf("run: %d %s", w.Code, w.Body.String())
	}
	for _, want := range []string{"expert rules", "1 settled, no model", "disk.low: warning", "context"} {
		if !strings.Contains(d.MapSvg, want) {
			t.Errorf("run map lacks %q", want)
		}
	}
}
