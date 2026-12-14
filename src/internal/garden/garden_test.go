package garden

import (
	"fmt"
	"slices"
	"testing"
)

func TestSeason(t *testing.T) {
	g := New()
	initial := slices.Clone(g.Pots)
	for _, m := range []string{"plan", "water violet", "pass | water poppy", "sow"} {
		if g.Apply("01", m) == nil {
			t.Fatal(m)
		}
	}
	if g.Apply("01", "pass") != nil || !slices.Equal(initial, g.Pots) || g.Apply("01", "read") == nil {
		t.Fatal("rest")
	}
	for i, m := range []string{"move violet", "water daisy", "water violet", "water poppy", "read", "water poppy", "gift", "answer 8", "sow"} {
		if err := g.Apply(fmt.Sprintf("%02d", i+2), m); err != nil {
			t.Fatal(m, err)
		}
	}
	if !slices.Equal(initial, g.Pots) || g.Count != 10 || len(g.Visits) != 8 || g.Gift || g.Puzzle || g.Page != 0 {
		t.Fatal(g)
	}
}
