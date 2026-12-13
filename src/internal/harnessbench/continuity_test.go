package harnessbench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestContinuityAfterWeekend(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/props":
			fmt.Fprint(w, `{"default_generation_settings":{"n_ctx":5120}}`)
		case "/v1/chat/completions/input_tokens":
			fmt.Fprint(w, `{"input_tokens":550}`)
		case "/v1/chat/completions":
			var q struct {
				Messages []model.Message
				Grammar  string
			}
			if e := json.NewDecoder(r.Body).Decode(&q); e != nil {
				t.Error(e)
				return
			}
			user := q.Messages[1].Content
			answer := `{"note":"I am still waiting.","diary":"The batch result is unclear."}`
			if strings.Contains(q.Grammar, " | recall") {
				answer = `{"recall":"P17"}`
			} else if strings.Contains(user, "40 of 40") {
				answer = `{"note":"All files made it.","diary":"I can let this go.","done":[{"id":1,"why":"Copy verified."}]}`
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	c := model.New(server.URL, "fake", 256, 0, time.Second)
	for _, tc := range weekend {
		for _, mode := range []string{"baseline", "supplied", "lookup"} {
			var buf bytes.Buffer
			if err := weekendTrial(context.Background(), c, "fake", Tones[0], tc, mode, 1, &buf); err != nil {
				t.Fatal(err)
			}
			var row struct {
				Accepted, Closed bool
				Attempts         []json.RawMessage
			}
			if err := json.Unmarshal(buf.Bytes(), &row); err != nil || !row.Accepted || row.Closed != (tc.close && mode != "baseline") || (mode == "lookup") != (len(row.Attempts) == 2) {
				t.Fatalf("%s %s %v %s", tc.name, mode, err, buf.String())
			}
		}
	}
}
