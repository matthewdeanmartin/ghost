package garden

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestCollection(t *testing.T) {
	g := New()
	if len(deck) < 366 || len(g.Search("wind", 3)) != 0 {
		t.Fatal("bad deck")
	}
	for i := range deck {
		if err := g.Apply(fmt.Sprintf("%05d", i), "read"); err != nil {
			t.Fatal(i, err)
		}
	}
	if len(g.Slips) != len(deck) || g.Apply("90001", "read") != nil || len(g.Slips) != len(deck) || !strings.Contains(g.Pin(time.Now()), "collection is complete") {
		t.Fatal("repeat")
	}
	if err := g.Apply("90002", "search wind"); err != nil || !strings.Contains(g.Pin(time.Now()), "Slip ID: leaf-1") {
		t.Fatal(g.Pin(time.Now()), err)
	}
	if len(g.Search("wind seeds", 1)) != 1 || len(g.Search("PARK", 3)) != 3 {
		t.Fatal("search")
	}
	text, _ := g.Prompt(time.Now())
	if len(text) > 1800 {
		t.Fatal("deck in prompt")
	}
	for i := range g.Pots {
		g.Pots[i].Stage = 3
	}
	if err := g.Apply("90003", "sow"); err != nil || len(g.Slips) != len(deck) {
		t.Fatal(err)
	}
}
func TestLegacyGarden(t *testing.T) {
	g := Garden{Page: 1, Visits: []Visit{{Day: "Monday", Action: "read", Receipt: "Flowers can close at dusk. daisy bloomed."}}}
	g.RestoreSlips()
	g.RestoreSlips()
	if len(g.Slips) != 2 || g.Slips[1].Day != "Monday" || g.Slips[0].Day != "" {
		t.Fatal(g.Slips)
	}
}

func TestGardenPinOnly(t *testing.T) {
	g := New()
	if err := g.Apply("2030-01-31", "read"); err != nil {
		t.Fatal(err)
	}
	if err := g.Apply("2030-02-01", "pass"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2030, 2, 4, 10, 0, 0, 0, time.UTC)
	prompt, _ := g.Prompt(now)
	if !strings.Contains(prompt, "3 days ago") || !strings.Contains(prompt, "chose to rest") || !strings.Contains(prompt, "Collection topics: wind") || strings.Contains(prompt, "Seeds can travel") {
		t.Fatal(prompt)
	}
}
