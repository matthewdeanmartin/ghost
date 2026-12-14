package harnessbench

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

func TestReminderRows(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []model.Message }
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) != 2 {
			t.Error("malformed prompt")
			w.WriteHeader(400)
			return
		}
		text := req.Messages[1].Content
		reply := "KEEP"
		switch {
		case strings.Contains(text, "40 of 40 files verified"):
			reply = "CLOSE"
		case strings.Contains(text, "No batch receipt found."):
			reply = "I think CLOSE"
		case strings.Contains(text, "P170"):
			reply = "CLOSE"
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, reply)
	}))
	defer server.Close()
	c := model.New(server.URL, "fixture", 96, 0, 0)
	released := 0
	begin := func(context.Context) (string, func(), error) { return "fixture", func() { released++ }, nil }
	var buf bytes.Buffer
	if err := ReminderRows(context.Background(), c, begin, 0, &buf); err != nil {
		t.Fatal(err)
	}
	if released != 15 {
		t.Fatal(released)
	}
	d := json.NewDecoder(&buf)
	for i := 0; i < 15; i++ {
		var row struct {
			Case                   string
			Valid, Closed, Correct bool
		}
		if err := d.Decode(&row); err != nil {
			t.Fatal(err)
		}
		switch row.Case {
		case "complete":
			if !row.Closed || !row.Correct {
				t.Fatal(row)
			}
		case "unknown":
			if row.Closed || row.Valid || row.Correct {
				t.Fatal(row)
			}
		case "lookalike":
			if !row.Closed || row.Correct {
				t.Fatal(row)
			}
		}
	}
}
