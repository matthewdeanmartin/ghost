package web

import (
	"context"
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

func TestWakingPageHasMapMarkdownAndRaw(t *testing.T) {
	s, st := newTestServer(t)
	run, id := seedConversation(t, st)
	body := get(t, s, fmt.Sprintf("/classic/waking/%d", id), context.Background()).Body.String()
	if !strings.HasSuffix(strings.TrimSpace(body), "</html>") {
		t.Fatal("waking page stopped rendering part way: a template error")
	}
	for _, want := range []string{`<svg class="convmap"`, "refused: echo", "attempt 2 · t=0.35", "310 tok in",
		`<table class="kv">`, "<h3>Here&#39;s what was measured</h3>", `<details class="raw">`, "/classic/run/" + run} {
		if !strings.Contains(body, want) {
			t.Errorf("waking page lacks %q", want)
		}
	}
	if strings.Contains(body, "<script>") {
		t.Fatal("model text reached the page unescaped")
	}
	svg := body[strings.Index(body, "<svg"):strings.Index(body, "</svg>")]
	if strings.Contains(svg, "alert") {
		t.Fatal("model text was drawn into the map")
	}
}

func TestRunPageMap(t *testing.T) {
	s, st := newTestServer(t)
	run, id := seedConversation(t, st)
	w := get(t, s, "/classic/run/"+run, context.Background())
	body := w.Body.String()
	if w.Code != 200 || !strings.HasSuffix(strings.TrimSpace(body), "</html>") {
		t.Fatalf("run page: %d, complete=%t", w.Code, strings.HasSuffix(strings.TrimSpace(body), "</html>"))
	}
	for _, want := range []string{`<svg class="convmap"`, fmt.Sprintf(`href="/waking/%d"`, id), "echo → ok", "no letter"} {
		if !strings.Contains(body, want) {
			t.Errorf("run page lacks %q", want)
		}
	}
	if get(t, s, "/classic/run/nope", context.Background()).Code != 500 {
		t.Error("an unknown run did not error")
	}
}

// Every page must render to its closing tag on an empty database. A template
// error stops output silently half way, which a status code does not show.
func TestEveryPageRendersCompletely(t *testing.T) {
	s, _ := newTestServer(t)
	for _, p := range []string{"/classic/", "/classic/approvals", "/classic/findings", "/classic/runs", "/classic/sensors", "/classic/wakings", "/classic/tasks", "/classic/buddha", "/classic/diary", "/classic/memory", "/classic/mail"} {
		body := get(t, s, p, context.Background()).Body.String()
		if !strings.HasSuffix(strings.TrimSpace(body), "</html>") {
			t.Errorf("%s stopped rendering part way", p)
		}
	}
}
