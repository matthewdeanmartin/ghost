package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChatDetachesAndKeepsBackgroundReply(t *testing.T) {
	s, st := newTestServer(t)
	s.Cfg.ProdStateDir = t.TempDir()
	started, finish := make(chan struct{}), make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"granite-4.2-3b-Q3_K_S.gguf"}]}`)
		case "/props":
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":2048}}`)
		case "/v1/chat/completions/input_tokens":
			fmt.Fprint(w, `{"input_tokens":12}`)
		case "/v1/chat/completions":
			var q struct {
				Stream  bool
				Options map[string]bool `json:"chat_template_kwargs"`
			}
			json.NewDecoder(r.Body).Decode(&q)
			if !q.Stream || !q.Options["thinking"] {
				t.Error("model did not receive streaming and thinking settings")
			}
			fmt.Fprintln(w, "data: "+`{"choices":[{"delta":{"reasoning_content":"Thinking."}}]}`)
			w.(http.Flusher).Flush()
			close(started)
			<-finish
			fmt.Fprintln(w, "data: "+`{"choices":[{"delta":{"content":"Hello"},"finish_reason":"stop"}],"timings":{"cache_n":9,"predicted_per_second":6.1}}`)
			fmt.Fprintln(w, "data: [DONE]")
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	s.Cfg.Model.BaseURL = upstream.URL
	post := ChatRequest{ID: "a", Thread: "one", Prompt: "Hello?", Model: "granite-4.2", Thinking: true, Mode: "auto"}
	if w := postJSON(s, "/api/v1/chat/send", post, true); w.Code != 200 {
		t.Fatal(w.Body)
	}
	select {
	case <-started:
	case <-time.After(4 * time.Second):
		t.Fatal("no upstream request")
	}
	if w := postJSON(s, "/api/v1/chat/send", post, true); w.Code != 200 {
		t.Error("retry failed")
	}
	data, err := s.v1ChatThread(httptest.NewRequest("GET", "/api/v1/chat/thread?id=one", nil))
	if err != nil {
		t.Fatal(err)
	}
	turn := data.(ChatDetail).Turns[0]
	if !turn.Slow || turn.Status != "generating" || turn.Reasoning != "" {
		t.Error("background reply leaked progress")
	}
	close(finish)
	ctx := context.Background()
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
		turns, err := st.ChatTurns(ctx, "one")
		if err != nil {
			t.Fatal(err)
		}
		turn = turns[0]
		if turn.Status != "generating" {
			break
		}
		time.Sleep(time.Millisecond * 10)
	}
	if turn.Status != "complete" || turn.Answer != "Hello" || turn.Reasoning != "Thinking." || !turn.Unread || turn.TPS != 6.1 || turn.Cached != 9 {
		t.Fatal(turn)
	}
	if n, _ := st.ChatUnread(ctx); n != 1 {
		t.Error("missing notification")
	}
	postJSON(s, "/api/v1/chat/read", ChatRead{ID: "a"}, true)
	if n, _ := st.ChatUnread(ctx); n != 0 {
		t.Error("notification not acknowledged")
	}
	post.Model = "downloaded.gguf"
	post.ID = "b"
	if w := postJSON(s, "/api/v1/chat/send", post, true); w.Code != 400 {
		t.Errorf("unsupported model accepted: %d", w.Code)
	}
}
