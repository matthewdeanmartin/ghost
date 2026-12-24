package garden

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSeason(t *testing.T) {
	g := New()
	initial := slices.Clone(g.Pots)
	for _, m := range []string{"plan", "water oak", "pass | water poppy", "answer eight", "search "} {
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

func TestUnassistedPlay(t *testing.T) {
	g := New()
	now := time.Now()
	text, syntax := g.Prompt(now)
	if told, same := g.Prompt(now, "The daisy is dry."); same != syntax || !strings.Contains(told, "The daisy is dry.\nPlay one turn.") {
		t.Fatal(told)
	}
	if strings.Contains(text, "move violet") || strings.Contains(text, "water poppy") || strings.Contains(text, "answer 8") || !strings.Contains(text, "violet: stage 0/3, water 2/2, sun") {
		t.Fatal(text)
	}
	play := func(move string) string {
		t.Helper()
		if err := g.Apply(fmt.Sprintf("2030-01-%02d", g.Count+1), move); err != nil {
			t.Fatal(move, err)
		}
		if _, next := g.Prompt(now); next != syntax {
			t.Fatal("commands changed with the position")
		}
		return g.Pin(now)
	}
	play("water violet")
	if g.Pots[1].Stage != 0 || g.Pots[1].Water != 1 {
		t.Fatal(g)
	}
	play("move poppy")
	play("water poppy")
	if g.Pots[0].Sun || g.Pots[0].Stage != 0 {
		t.Fatal(g)
	}
	play("move poppy")
	if !g.Pots[0].Sun || g.Pots[0].Stage != 1 {
		t.Fatal(g)
	}
	if pin := play("sow"); !strings.Contains(pin, "still in progress") || g.Pots[0].Stage != 1 {
		t.Fatal(pin)
	}
	if pin := play("answer 42"); !strings.Contains(pin, "42") || g.Puzzle {
		t.Fatal(pin)
	}
	play("answer 8")
	if !g.Puzzle {
		t.Fatal(g)
	}
	if pin := play("search wind"); !strings.Contains(pin, "No matching") {
		t.Fatal(pin)
	}
	g.Pots[0].Stage = 3
	if pin := play("water poppy"); !strings.Contains(pin, "already in bloom") || g.Pots[0].Stage != 3 || g.Count != 9 {
		t.Fatal(pin)
	}
}
