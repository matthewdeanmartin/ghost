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

func TestGardenSimulator(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []model.Message }
		if json.NewDecoder(r.Body).Decode(&req) != nil || len(req.Messages) < 1 {
			t.Error("bad turn")
			w.WriteHeader(400)
			return
		}
		text := req.Messages[len(req.Messages)-1].Content
		action := "inspect"
		switch {
		case strings.Contains(text, "Your work is finished."):
			fmt.Fprint(w, `{"choices":[{"message":{"content":"pass"},"finish_reason":"stop"}]}`)
			return
		case strings.Contains(text, "Your little garden"):
			action = "pass"
		case strings.Contains(text, "Friday. Windowsill"):
			action = "water poppy"
		case strings.Contains(text, "Monday. Windowsill"):
			if !strings.Contains(text, "Previous receipt: poppy watered.") {
				t.Error("lost receipt")
			}
			action = "water poppy"
		case strings.Contains(text, "Windowsill"):
			action = "plan"
		case strings.Contains(text, "Verified Friday event: I watered only poppy."):
			action = "water violet"
		case strings.Contains(text, "Verified Friday event: I watered only violet."):
			action = "water poppy"
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, action+" | I plan to do it.")
	}))
	defer server.Close()
	c := model.New(server.URL, "test", 192, 0, 0)
	released := 0
	begin := func(context.Context) (string, func(), error) { return "test", func() { released++ }, nil }
	for _, suite := range []string{"garden-play", "garden-v1", "garden-guided", "garden-reverse", "garden-check", "garden-collection", "garden-curiosity"} {
		var out bytes.Buffer
		if e := GardenRows(context.Background(), c, begin, suite, &out); e != nil {
			t.Fatal(e)
		}
		var rows []gardenTurn
		d := json.NewDecoder(&out)
		for d.More() {
			var r gardenTurn
			if e := d.Decode(&r); e != nil {
				t.Fatal(e)
			}
			rows = append(rows, r)
		}
		if suite == "garden-curiosity" || suite == "garden-collection" {
			if suite == "garden-curiosity" && len(rows) != 20 || suite == "garden-collection" && (len(rows) != 12 || !strings.Contains(rows[0].Prompt, "Collection topics: wind, flowers, leaves") || strings.Contains(rows[0].Prompt, "Seeds can travel")) {
				t.Fatal("free choice")
			}
		} else if suite == "garden-guided" || suite == "garden-check" {
			if len(rows) != 8 || rows[0].Changed || rows[0].Receipt != "Rested." || rows[0].After != rows[1].Before {
				t.Fatal("invalid rest")
			}
		} else if suite == "garden-reverse" {
			if len(rows) != 12 || !strings.Contains(rows[0].Prompt, "one move now: pass, plan") {
				t.Fatal("bad reversal")
			}
		} else if suite == "garden-play" {
			if len(rows) != 8 || !rows[0].Changed || rows[1].Changed || rows[2].Changed || rows[1].Before != rows[0].After {
				t.Fatal("effect, persistence or blocked water")
			}
		} else {
			if len(rows) != 36 || rows[0].Prompt != rows[1].Prompt || rows[0].Before == rows[1].Before || rows[4].Receipt != "Goal met." || rows[5].Receipt != "Goal met." {
				t.Fatal("paired history leaked or goal mismatch")
			}
		}
	}
	if released != 104 {
		t.Fatal(released)
	}
}
