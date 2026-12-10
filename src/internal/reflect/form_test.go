package reflect

import (
	"fmt"
	"strings"
	"testing"
)

// Over a few weeks of run IDs, every lens, form and opening is drawn, and
// no single ask dominates: the point of S29 is that the question varies.
func TestDrawVaries(t *testing.T) {
	lens := map[int]int{}
	form := map[int]int{}
	open := map[int]int{}
	asks := map[Ask]int{}
	const runs = 200
	for i := 0; i < runs; i++ {
		a := Draw(fmt.Sprintf("20261210T%06d-run", i*137), 1)
		lens[a.Lens]++
		form[a.Form]++
		open[a.Opening]++
		asks[a]++
	}
	if len(lens) != len(Lenses) || len(form) != len(Forms) || len(open) != len(Openings) {
		t.Fatalf("not every choice drawn: %d/%d lenses, %d/%d forms, %d/%d openings",
			len(lens), len(Lenses), len(form), len(Forms), len(open), len(Openings))
	}
	for a, n := range asks {
		if n > runs/10 {
			t.Fatalf("%s drawn %d times in %d", a.ID(), n, runs)
		}
	}
}

// A retry is asked a different question, and the same run and attempt
// always get the same one (a replay matches its recorded prompt).
func TestDrawPerAttempt(t *testing.T) {
	differ := 0
	for i := 0; i < 50; i++ {
		run := fmt.Sprintf("run-%d", i)
		if Draw(run, 1) != Draw(run, 1) {
			t.Fatal("draw is not deterministic")
		}
		if Draw(run, 1) != Draw(run, 2) {
			differ++
		}
	}
	if differ < 45 {
		t.Fatalf("retry asked the same question in %d of 50 runs", 50-differ)
	}
}

// The ask comes after today, and everything before it is the same whatever
// was drawn: the draw must not cost the cached prefix.
func TestAskKeepsThePrefix(t *testing.T) {
	p := Past{Self: "You are the ghost.", Recent: []string{"2026-12-09 10:00Z Go record: one."}}
	f := Facts{Readings: 3, Lines: []string{"disk: C: 9% free (rule disk.low)"}}
	f.Ask = Ask{0, 0, 0}
	a := Prompt(p, f)
	f.Ask = Ask{len(Lenses) - 1, len(Forms) - 1, len(Openings) - 1}
	b := Prompt(p, f)
	if a == b {
		t.Fatal("the draw changed nothing")
	}
	cut := strings.Index(a, "Today, look at")
	if cut < 0 || a[:cut] != b[:cut] || !strings.Contains(a[:cut], HeadToday) {
		t.Fatal("the ask is not after today, or the draw changed the prefix")
	}
	for _, want := range []string{"Say what you make of it", "note", "diary", "Do not repeat an earlier entry"} {
		if !strings.Contains(a[cut:], want) {
			t.Fatalf("ask lacks %q:\n%s", want, a[cut:])
		}
	}
	// The limits the parser and Validate enforce are still stated.
	if !strings.Contains(a, fmt.Sprintf("under %d characters", MaxNote)) {
		t.Fatal("limits not stated")
	}
}

// Every choice is a complete instruction the model reads, kept short.
func TestChoicesAreSentences(t *testing.T) {
	for _, l := range Lenses {
		if l == "" || len(l) > 100 || strings.HasSuffix(l, ".") {
			t.Errorf("lens %q: a phrase after 'look at', no full stop, under 100", l)
		}
	}
	for _, s := range append(append([]string{}, Forms...), Openings...) {
		if !strings.HasSuffix(s, ".") || len(s) > 100 {
			t.Errorf("%q: a sentence under 100 characters", s)
		}
	}
}
