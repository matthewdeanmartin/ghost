package garden

import (
	"strings"
	"testing"
	"time"
)

func TestWeather(t *testing.T) {
	g := New()
	g.Pots[0].Water = 2
	g.Arrive(Weather{Snow, "it restarted."})
	if text, _ := g.Prompt(time.Now()); !strings.Contains(text, "Snow on the windowsill: it restarted.") {
		t.Fatal(text)
	}
	if err := g.Apply("01", "water daisy"); err != nil {
		t.Fatal(err)
	}
	// Watering still works in the snow. Nothing grows and nothing dries.
	if g.Pots[0].Stage != 0 || g.Pots[0].Water != 2 || g.Pots[2].Water != 2 || g.Visits[0].Weather != Snow || !strings.Contains(g.Visits[0].Receipt, "snowed") {
		t.Fatal(g)
	}
	g.Arrive(Weather{Warm, "it ran hot."})
	if text, _ := g.Prompt(time.Now()); !strings.Contains(text, "poppy: stage 0/3, water 1/2") {
		t.Fatal(text)
	}
	if err := g.Apply("02", "read"); err != nil || g.Pots[0].Stage != 1 || g.Pots[0].Water != 0 {
		t.Fatal(g, err)
	}
	// Weather is over when the visit is.
	if text, _ := g.Prompt(time.Now()); strings.Contains(text, "warm spell") || g.Apply("03", "read") != nil || g.Visits[2].Weather != "" {
		t.Fatal(g)
	}
}
