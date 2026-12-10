package web

import (
	"context"
	"encoding/json"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"testing"
)

func TestSuggestionDeclineRoundTrip(t *testing.T) {
	s, st := newTestServer(t)
	ctx := context.Background()
	if err := st.StartRun(ctx, "r", "manual"); err != nil {
		t.Fatal(err)
	}
	if err := st.OfferCandidate(ctx, "r", "photos", "Organise photos"); err != nil {
		t.Fatal(err)
	}
	idea := store.Idea{Title: "Read together", Why: "There are books.", Cost: "Time.", Model: "test"}
	for range 2 {
		if err := st.OfferIdea(ctx, "r", idea); err != nil {
			t.Fatal(err)
		}
	}
	for _, req := range []DeclineRequest{{"catalogue", "photos"}, {"idea", "READ   together"}} {
		for range 2 {
			if w := postJSON(s, "/api/v1/suggestions/decline", req, true); w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
		}
	}
	var got []Suggestion
	w := get(t, s, "/api/v1/suggestions", ctx)
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got) != 3 {
		t.Fatal(got, err)
	}
	for _, row := range got {
		if !row.Declined {
			t.Fatal(row)
		}
	}
	if st.OfferIdea(ctx, "r", idea) == nil || st.OfferCandidate(ctx, "r", "photos", "new words") == nil {
		t.Fatal("declined recommendation offered")
	}
}
