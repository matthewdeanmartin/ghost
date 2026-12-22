package life

import (
	"slices"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/garden"
)

func TestGardenBecomesMoments(t *testing.T) {
	g := garden.New()
	var all []Moment
	for i, move := range []string{"move violet", "water poppy", "read", "pass"} {
		day := []string{"2031-03-03", "2031-03-04", "2031-03-05", "2031-03-06"}[i]
		if i == 3 {
			g.Arrive(garden.Weather{Kind: garden.Snow, Why: "it restarted."})
		}
		if err := g.Apply(day, move); err != nil {
			t.Fatal(err)
		}
		all = append(all, Garden(g.Visits[len(g.Visits)-1])...)
	}
	var text []string
	for _, m := range all {
		text = append(text, m.Text)
	}
	got := strings.Join(text, "\n")
	for _, want := range []string{"you moved the violet into the shade", "you watered the poppy", `It says: "Seeds can travel by wind"`, "it snowed on your windowsill"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "Slip ID") || strings.Contains(got, "bloomed\"") {
		t.Error(got)
	}
}

func TestRememberBringsBackWhatBelongs(t *testing.T) {
	past := []Moment{
		{Day: "2031-03-03", Kind: Water, About: "poppy", Text: "you watered the poppy"},
		{Day: "2031-03-03", Kind: Hope, About: "bloom:poppy", Text: "see the poppy bloom"},
		{Day: "2031-03-04", Kind: Move, About: "violet", Text: "you moved the violet into the shade"},
		{Day: "2031-03-05", Kind: Like, About: "poppy", Text: "the poppy is what you like best here"},
	}
	bloom := []Moment{{Day: "2031-03-06", Kind: Water, About: "poppy", Text: "you watered the poppy"}, {Day: "2031-03-06", Kind: Bloom, About: "poppy", Text: "the poppy bloomed"}}
	got := Remember(past, bloom, "2031-03-06")
	want := []string{
		"On Monday you were looking forward to this: to see the poppy bloom. Now it has happened.",
		"You first watered the poppy on Monday, and twice since you came.",
		"Yesterday you said the poppy is what you like best here.",
	}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if _, open := Waiting(append(past, bloom...), "2031-03-06"); open {
		t.Error("still waiting for what came")
	}
	if _, open := Waiting(past, "2031-03-20"); open {
		t.Error("waited for ever")
	}
	quiet := []Moment{{Day: "2031-03-07", Kind: Water, About: "daisy", Text: "you watered the daisy"}}
	if got := Remember(past, quiet, "2031-03-07"); len(got) != 0 {
		t.Errorf("a refrain: %q", got)
	}
}

func TestChoices(t *testing.T) {
	list := Hopes([]Moment{{Kind: Hope, About: "bloom:poppy"}}, []string{"poppy", "daisy"}, "memory in use")
	for _, c := range list {
		if c.About == "bloom:poppy" {
			t.Error("the same hope twice running")
		}
	}
	if len(list) != 4 {
		t.Error(list)
	}
	if _, g := Ask("Q?", list); !strings.Contains(g, `"seeing the daisy bloom"`) {
		t.Error(g)
	}
}

func TestWeekCounts(t *testing.T) {
	w := Moment{Day: "2031-03-04", Kind: Water, About: "poppy", Text: "you watered the poppy"}
	got := Week([]Moment{{Day: "2031-03-01", Kind: Sow, Text: "you sowed three new seedlings"}, w, w, Guessed("2031-03-05", Right, "x"), Guessed("2031-03-06", Wrong, "y")}, "2031-03-03")
	if !slices.Equal(got, []string{"You watered the poppy, twice.", "You were right about 1 of 2 guesses."}) {
		t.Errorf("%q", got)
	}
}
