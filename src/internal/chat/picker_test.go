package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReviewedTargets(t *testing.T) {
	var rows []Candidate
	if err := json.Unmarshal(catalog, &rows); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"hp", "lenovo"} {
		p := Picker{Resident: "granite-4.1"}
		n := 0
		for _, row := range rows {
			if row.Machine != kind {
				continue
			}
			if _, ok := Find(row.ID); !ok || row.Tuning == "" {
				t.Fatal(row)
			}
			if row.Recommended {
				n++
			}
			row.Installed = true
			p.Choices = append(p.Choices, row)
		}
		if n != 1 {
			t.Fatal(kind)
		}
		if _, err := p.Target("minicpm5", p.Resident); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{p.Resident, "../bad", ""} {
			if _, err := p.Target(id, p.Resident); err == nil {
				t.Fatal(id)
			}
		}
		if _, err := p.Target("minicpm5", "unknown"); err == nil {
			t.Fatal("stale switch")
		}
		if _, err := p.Target("minicpm5-15b", p.Resident); (err == nil) != (kind == "hp") {
			t.Fatal(kind)
		}
	}
}
func TestIdleNeedsExplicitSlot(t *testing.T) {
	for body, want := range map[string]bool{`[{"is_processing":false}]`: true, `[{"is_processing":true}]`: false, "[{}]": false, "[]": false} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		if SlotIdle(context.Background(), s.URL) != want {
			t.Error(body)
		}
		s.Close()
	}
}
