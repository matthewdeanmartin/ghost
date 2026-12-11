package store

import (
	"context"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
)

func TestInventoryIssuesSurviveMissingEvidenceAndFailedReviews(t *testing.T) {
	st := open(t)
	ctx := context.Background()
	p := inventory.Snapshot{Project: inventory.Immich, Expected: map[string]int{"api": 1}, Running: map[string]int{"api": 1}}
	observe := func(endpoint string) inventory.State {
		t.Helper()
		s, err := st.ObserveInventory(ctx, "live", p, endpoint)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if s := observe("answering"); s.Revision != 0 {
		t.Fatal(s)
	}
	p.Running = map[string]int{}
	first := observe("not answering")
	if first.Revision != 1 || first.Event != "opened" || first.Reviewed {
		t.Fatal(first)
	}
	if s := observe("not answering"); s != first {
		t.Fatal("retry changed issue", s)
	}
	if err := st.ReviewedInventory(ctx, "live", p.Project, first.Revision, "propose"); err != nil {
		t.Fatal(err)
	}
	books := inventory.Snapshot{Project: inventory.Books, Expected: map[string]int{"calibre-web": 1}, Running: map[string]int{}}
	bookIssue, err := st.ObserveInventory(ctx, "live", books, "not answering")
	if err != nil || bookIssue.Event != "opened" || bookIssue.Revision != 1 || bookIssue.Reviewed {
		t.Fatal("book and photo incidents must be independent", bookIssue, err)
	}
	if s := observe("not answering"); !s.Reviewed || s.LastDecision != "propose" || s.Revision != 1 {
		t.Fatal(s)
	}
	p.Unknown = "engine unavailable"
	if s := observe("unmeasured"); s.Revision != 1 || s.Difference == "" {
		t.Fatal("unknown closed issue", s)
	}
	p.Unknown = ""
	if s := observe("answering"); s.Revision != 2 || s.Event != "changed" || s.Reviewed {
		t.Fatal("endpoint impact change lost", s)
	}
	p.Running = map[string]int{"api": 1}
	s := observe("not answering")
	if s.Event != "recovered" || s.Revision != 3 || s.Difference != "" || s.Previous == "" || s.LastDecision != "propose" {
		t.Fatal(s)
	}
	if err := st.ReviewedInventory(ctx, "live", p.Project, 1, "keep"); err != nil {
		t.Fatal(err)
	}
	if s2 := observe("not answering"); s2 != s {
		t.Fatal("late ack closed newer transition", s2)
	}
	p.Running = map[string]int{}
	if s := observe("not answering"); s.Revision != 4 || s.Event != "opened" {
		t.Fatal(s)
	}
	if stillOpen, err := st.ObserveInventory(ctx, "live", books, "not answering"); err != nil || stillOpen != bookIssue {
		t.Fatal("photo recovery or reopening changed the book incident", stillOpen, err)
	}
	other, err := st.ObserveInventory(ctx, "fixture:test", p, "not answering")
	if err != nil || other.Revision != 1 {
		t.Fatal(other, err)
	}
}
