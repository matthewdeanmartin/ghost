package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFitKeepsWakingAndFollowups(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/props" {
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":1024}}`)
			return
		}
		var q struct{ Messages []model.Message }
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			t.Error(err)
		}
		n := 0
		for _, m := range q.Messages {
			n += len(m.Content)
		}
		fmt.Fprintf(w, `{"input_tokens":%d}`, n)
	}))
	defer srv.Close()
	c := model.New(srv.URL, "test", 100, 0, time.Second)
	history := []store.ChatTurn{{Status: "complete", Prompt: "follow up", Answer: "prior answer"}}
	for _, src := range []Source{{"job instructions", "source reply", ""}, {strings.Repeat("large task ", 600), "source reply", ""}, {"task with no reply", "", ""}} {
		messages, _, _, shortened, err := fit(context.Background(), c, history, src, "current question")
		if err != nil {
			t.Fatal(err)
		}
		if messages[0].Role != "user" || messages[len(messages)-1].Content != "current question" || messages[len(messages)-2].Content != "prior answer" {
			t.Fatal(messages)
		}
		if src.Answer != "" && (messages[1].Role != "assistant" || messages[1].Content != src.Answer) {
			t.Fatal("lost original reply")
		}
		if shortened != (len(src.Prompt) > 1024) {
			t.Fatal("incorrect excerpt status")
		}
	}
}

func TestIncompleteStreamKeepsPartialWithoutReportingSuccess(t *testing.T) {
	var turn store.ChatTurn
	published := 0
	err := consume(strings.NewReader("data: "+`{"choices":[{"delta":{"content":"one"}}]}`+"\n"), &turn, func() { published++ })
	if err == nil || turn.Answer != "one" || published != 1 {
		t.Fatalf("%v %+v %d", err, turn, published)
	}
}
