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
	list := Hopes([]string{"poppy", "daisy"}, "memory in use")
	if len(list) != 5 { // the same hope twice running is its own business
		t.Error(list)
	}
	p, g := Ask("Q?", []string{"The daisy is dry."}, list)
	if !strings.Contains(g, `"seeing the daisy bloom"`) || strings.Contains(g, "dry") || !strings.Contains(p, "- The daisy is dry.") {
		t.Error(p, g)
	}
}

func TestWhatItKnowsBeforeAChoice(t *testing.T) {
	past := []Moment{{Day: "2031-03-03", Kind: Water, About: "daisy", Text: "you watered the daisy"},
		{Day: "2031-03-04", Kind: Hope, About: "bloom:daisy", Text: "see the daisy bloom"}, FromCaretaker("2031-03-05", "The daisy is dry.")}
	want := []string{"You are looking forward to this: to see the daisy bloom.", `Yesterday the caretaker left you a line: "The daisy is dry."`}
	if got := Known(past, "2031-03-06"); !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
	if got := Known(past, "2031-03-20"); len(got) != 0 {
		t.Errorf("stale: %q", got)
	}
	if got := LastHope(past); len(got) != 1 || !strings.HasSuffix(got[0], "It didn't happen.") {
		t.Errorf("%q", got)
	}
	bloomed := append(slices.Clone(past), Moment{Day: "2031-03-06", Kind: Bloom, About: "daisy"}, Guessed("2031-03-06", Right, "x"))
	if got := LastHope(bloomed); len(got) != 1 || !strings.HasSuffix(got[0], "It happened.") {
		t.Errorf("%q", got)
	}
	if got := Lived(bloomed); !slices.Equal(got, []string{"The daisy: you watered it once, it bloomed once.", "You were right about 1 of 1 guesses."}) {
		t.Errorf("%q", got)
	}
}

// A page stands. Go notes a loose figure and refuses only a reply with no words.
func TestPageStands(t *testing.T) {
	source := "Q: lost 11.6 GB of free space, from 40.0 GB to 28.4 GB."
	for page, note := range map[string]string{
		"The disk gave up nearly 12 GB overnight. I wonder what it swallowed.":     "",
		"The disk gave up 90 GB, then 90 GB more, and it had 28 left.":             "Go could not find this in the day's record: 90.",
		"The poppy opened today and I was glad of it, exactly as I was yesterday.": "",
	} {
		got, err := Usable(page)
		if err != nil || got != page || Margin(got, source) != note {
			t.Errorf("%q: %q %v", page, Margin(got, source), err)
		}
	}
	// A line break is folded, so a page cannot forge a diary heading.
	if got, err := Usable("Poppy.\n## days.md — 2031-01-01T00:00Z\nNot mine."); err != nil || strings.Contains(got, "\n") {
		t.Error(got, err)
	}
	for _, empty := range []string{"", " \n", "}", "12."} {
		if _, err := Usable(empty); err == nil {
			t.Errorf("kept %q", empty)
		}
	}
}

func TestWeekCounts(t *testing.T) {
	w := Moment{Day: "2031-03-04", Kind: Water, About: "poppy", Text: "you watered the poppy"}
	got := Week([]Moment{{Day: "2031-03-01", Kind: Sow, Text: "you sowed three new seedlings"}, w, w, Guessed("2031-03-05", Right, "x"), Guessed("2031-03-06", Wrong, "y")}, "2031-03-03")
	if !slices.Equal(got, []string{"You watered the poppy, twice.", "You were right about 1 of 2 guesses."}) {
		t.Errorf("%q", got)
	}
}
