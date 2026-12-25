package web

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestHiveAndHostedModels(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	if err := st.StartRun(ctx, "r1", "schedule"); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"reflection", "bookshelf", "disk", "disk"} {
		id, err := st.BeginWaking(ctx, store.Waking{RunID: "r1", Sensor: kind, Prompt: "x", Model: "tiny-3b", Started: time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		if err := st.AddUtterance(ctx, store.Utterance{WakingID: id, Attempt: 1, Raw: "no", Reason: "echo"}); err != nil {
			t.Fatal(err)
		}
	}
	var h HivePage
	if code := getJSON(t, s, "/api/v1/hive", &h); code != 200 {
		t.Fatal(code)
	}
	if len(h.Zombies) != 1 || h.Zombies[0].Kind != "disk" || h.Zombies[0].Wakings != 2 || h.Zombies[0].Refused != 2 || h.Zombies[0].Lost != 2 {
		t.Errorf("%+v", h.Zombies)
	}
	for _, b := range h.Bees {
		if b.Kind == "bookshelf" && b.Wakings != 1 || b.Kind == "reflection" {
			t.Errorf("%+v", b)
		}
	}
	if len(h.Recent) != 3 || !h.Small {
		t.Errorf("%d recent, small %v", len(h.Recent), h.Small)
	}
	// Nobody is hired and nothing is hosted, so nothing leaves.
	for _, j := range h.Jobs {
		if j.Sends != "" || j.Who == "The caretaker" {
			t.Errorf("%+v", j)
		}
	}

	id, err := st.StartCloud(ctx, "openai/gpt-6-luna", "books", 0.01)
	if err != nil {
		t.Fatal(err)
	}
	cost := 0.002
	if err := st.EndCloud(ctx, id, "complete", 100, 20, &cost); err != nil {
		t.Fatal(err)
	}
	if _, err := st.StartCloud(ctx, "someone/older", "chat", 0.01); err != nil {
		t.Fatal(err)
	}
	var p HostedPage
	getJSON(t, s, "/api/v1/harness/hosted", &p)
	if len(p.Models) != 5 || p.Models[0].Uses[0].Cost != cost || p.Models[0].InUse || p.Models[4].About.ID != "someone/older" {
		t.Errorf("%+v", p.Models)
	}

	post := func(body string) int {
		r := httptest.NewRequest("POST", "/api/v1/caretaker/memory/set", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set(WriteHeader, "1")
		r.RemoteAddr = "127.0.0.1:1"
		w := httptest.NewRecorder()
		s.secure(s.mux).ServeHTTP(w, r)
		return w.Code
	}
	if c := post(`{"action":"keep","about":"person","body":"Likes short letters."}`); c != 200 {
		t.Fatal(c)
	}
	if post(`{"action":"keep","about":"weather","body":"x"}`) != 400 || post(`{"action":"put_away","id":"99"}`) != 400 {
		t.Error("a bad memory was accepted")
	}
	if c := post(`{"action":"put_away","id":"1"}`); c != 200 {
		t.Fatal(c)
	}
	if m, err := st.CaretakerMemories(ctx, true); err != nil || len(m) != 1 || m[0].By != "you" || m[0].PutAwayBy != "you" {
		t.Fatal(m, err)
	}
}
