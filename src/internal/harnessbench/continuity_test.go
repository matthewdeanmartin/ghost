package harnessbench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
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
				Supported        bool `json:"decision_supported"`
				Justified        bool `json:"closure_justified"`
				Note, Diary      string
				Requested        bool `json:"lookup_requested"`
				Seen             bool `json:"history_seen"`
				Attempts         []json.RawMessage
			}
			lookup := mode == "lookup"
			seen := tc.history != "" && (mode == "supplied" || lookup && strings.Contains(tc.history, "P17"))
			if err := json.Unmarshal(buf.Bytes(), &row); err != nil ||
				row.Requested != lookup || row.Seen != seen || lookup != (len(row.Attempts) == 2) ||
				!row.Accepted || !row.Supported || row.Note == "" || row.Diary == "" || row.Justified != row.Closed || row.Closed != (tc.close && seen) {
				t.Fatalf("%s %s %v %s", tc.name, mode, err, buf.String())
			}
		}
	}
}

func TestContinuityResume(t *testing.T) {
	collect := func(filter string, skip, limit int) []string {
		var rows []string
		err := continuityOrder(2, filter, skip, limit, func(tone Tone, c continuityCase, mode string, rep int) error {
			rows = append(rows, fmt.Sprintf("%d/%s/%s/%s", rep, tone.ID, c.name, mode))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	rows := collect("", 0, 0)
	seen := map[string]bool{}
	for _, row := range rows {
		seen[row] = true
	}
	if len(rows) != 300 || len(seen) != 300 {
		t.Fatal("unbalanced panel")
	}
	for _, filter := range []string{"", "blocked"} {
		all := collect(filter, 0, 0)
		rest := collect(filter, 37, 0)
		if !slices.Equal(append(collect(filter, 0, 37), rest...), all) {
			t.Fatal("split panel changed trial order")
		}
		if !slices.Equal(all[37:], rest) {
			t.Fatal("resume changed trial order")
		}
	}
}
