package web

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestRecordedChatBrowseAndContinue(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	if err := st.StartRun(ctx, "night", "schedule"); err != nil {
		t.Fatal(err)
	}
	var latest int64
	for i := 0; i < 21; i++ {
		id, err := st.BeginWaking(ctx, store.Waking{RunID: "night", Sensor: "gpu", Started: time.Now(), Prompt: "original instruction" + store.PromptSeparator + "observed signal"})
		if err != nil {
			t.Fatal(err)
		}
		latest = id
	}
	for i, raw := range []string{"first answer", "final answer"} {
		if err := st.AddUtterance(ctx, store.Utterance{WakingID: latest, Attempt: i + 1, Raw: raw, Accepted: i == 1, Reason: "format"}); err != nil {
			t.Fatal(err)
		}
	}
	get := func(path string) RecordedPage {
		v, err := s.recordedChats(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		return v.(RecordedPage)
	}
	first := get("/")
	second := get(fmt.Sprintf("/?before=%d", first.Next))
	if len(first.Wakings) != 20 || len(second.Wakings) != 1 || second.Next != 0 || first.Wakings[0].ID != latest || first.Wakings[0].Trigger != "schedule" || second.Wakings[0].ID >= first.Next {
		t.Fatal("incorrect archive pages")
	}
	source, err := s.recordedContext(ctx, latest)
	if err != nil {
		t.Fatal(err)
	}
	if source.Answer != "final answer" || !strings.Contains(source.Prompt, "original instruction") || !strings.Contains(source.Prompt, "observed signal") || !strings.Contains(source.Prompt, "first answer") {
		t.Errorf("missing transcript: %+v", source)
	}
	for _, invalid := range []string{"waking.0", "waking.-4", "waking.01", "waking.foo"} {
		if _, err := sourceID(invalid); err == nil {
			t.Error(invalid)
		}
	}
	if _, err := s.recordedContext(ctx, latest+1); err == nil {
		t.Error("missing waking accepted")
	}
	threads, err := st.ChatThreads(ctx)
	if err != nil || len(threads) != 0 {
		t.Fatal("browsing created a chat")
	}
}
