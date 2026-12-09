package web

import (
	"context"
	"encoding/json"
	"fmt"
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
		Prompt: "# Here's what was measured\n\n  C: has 8.1% free\n- one\n- two", Voice: "v3-household"})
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

func TestWakingMapAndMarkdown(t *testing.T) {
	s, st := newTestServer(t)
	_, id := seedConversation(t, st)
	var d WakingDetail
	if err := json.Unmarshal(get(t, s, fmt.Sprintf("/api/v1/wakings/%d", id), context.Background()).Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<svg class="convmap"`, "refused: echo", "attempt 2 · t=0.35", "310 tok in"} {
		if !strings.Contains(d.MapSvg, want) {
			t.Errorf("waking map lacks %q", want)
		}
	}
	if !strings.Contains(d.PromptHtml, "<h3>Here&#39;s what was measured</h3>") {
		t.Errorf("rendered prompt lacks its heading: %s", d.PromptHtml)
	}
	// The answer's "field: value" lines render as a table. (The classic test
	// matched `table.kv` in the page's own stylesheet, so it never checked this.)
	if len(d.Utterances) != 2 || !strings.Contains(d.Utterances[1].RawHtml, `<table class="kv">`) {
		t.Errorf("accepted answer not rendered as a table: %+v", d.Utterances)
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
	for _, want := range []string{`<svg class="convmap"`, fmt.Sprintf(`href="/waking/%d"`, id), "echo → ok", "no letter"} {
		if !strings.Contains(d.MapSvg, want) {
			t.Errorf("run map lacks %q", want)
		}
	}
}
