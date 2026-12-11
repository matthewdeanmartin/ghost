package ghost

import (
	"context"
	"testing"
)

// S37: the reflection's note to the correspondent is kept for the overview, and only
// when the reflection was the ghost's own.
func TestTheNoteToTheOwnerIsKept(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: The disk is fine; nothing for you today.\ndiary: A quiet evening.", &asked)
	out, err := g.Run(ctx, "manual")
	if err != nil {
		t.Fatal(err)
	}
	ns, err := st.DayNotes(ctx, 5)
	if err != nil || len(ns) != 1 {
		t.Fatalf("notes %+v, %v", ns, err)
	}
	if n := ns[0]; n.Body != "The disk is fine; nothing for you today." || n.RunID != out.RunID || n.Model != "fake-weights" || n.Voice == "" {
		t.Errorf("%+v", n)
	}
}

func TestNoNoteWhenTheDayFellBackToGo(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "I cannot answer in that shape.", &asked)
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	if ns, _ := st.DayNotes(ctx, 5); len(ns) != 0 {
		t.Errorf("a fallback day left a note: %+v", ns)
	}
}

func TestAReplayLeavesNoNote(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "note: from a replay\ndiary: d", &asked)
	g.Simulated.Name = "replay"
	if _, err := g.Run(ctx, "manual"); err != nil {
		t.Fatal(err)
	}
	if ns, _ := st.DayNotes(ctx, 5); len(ns) != 0 {
		t.Errorf("a replay left a note: %+v", ns)
	}
}
