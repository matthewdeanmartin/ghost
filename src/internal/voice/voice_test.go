package voice

import (
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestLookup(t *testing.T) {
	if v, err := Lookup(""); err != nil || v.ID != Default {
		t.Fatalf("empty id should give the default, got %q, %v", v.ID, err)
	}
	// An unknown voice must be refused, not quietly replaced: a run labelled
	// as testing one register while using another is worse than no run.
	if _, err := Lookup("v9-nonexistent"); err == nil {
		t.Fatal("unknown voice accepted")
	}
	for _, id := range IDs() {
		if _, err := Lookup(id); err != nil {
			t.Fatalf("listed voice %q not found: %v", id, err)
		}
	}
}

// Every voice must fill every slot, and every format string must take the same
// arguments in the same order as v1. A voice that drops a %s silently loses a
// measurement; one that adds a verb prints %!s(MISSING) into a prompt.
func TestVoicesAreInterchangeable(t *testing.T) {
	verbs := regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)
	base := reflect.ValueOf(V1Taskmaster.Lines)
	for _, id := range IDs() {
		v, _ := Lookup(id)
		if v.Perception == "" || v.Reflection == "" {
			t.Errorf("%s: empty system prompt", id)
		}
		lines := reflect.ValueOf(v.Lines)
		for i := 0; i < lines.NumField(); i++ {
			name := lines.Type().Field(i).Name
			got := lines.Field(i).String()
			if got == "" {
				t.Errorf("%s: %s is empty", id, name)
			}
			want := verbs.FindAllString(base.Field(i).String(), -1)
			have := verbs.FindAllString(got, -1)
			// Precision may differ between voices (%.0f vs %.1f); the verb
			// letter and count may not.
			if len(want) != len(have) {
				t.Errorf("%s: %s has %d format verbs, v1 has %d", id, name, len(have), len(want))
				continue
			}
			for j := range want {
				if want[j][len(want[j])-1] != have[j][len(have[j])-1] {
					t.Errorf("%s: %s verb %d is %s, v1 has %s", id, name, j, have[j], want[j])
				}
			}
		}
	}
}

// text is every string a voice can put in front of the model.
func text(v Voice) string {
	all := v.Perception + "\n" + v.Reflection + "\n" + v.ReckoningPrompt()
	lines := reflect.ValueOf(v.Lines)
	for i := 0; i < lines.NumField(); i++ {
		all += "\n" + lines.Field(i).String()
	}
	return all
}

// Every voice after v1 is checked against the mechanical parts of
// spec/PROMPT-RUBRIC.md. v1 is kept verbatim as the harnessbench baseline and
// is exempt: it is the counterexample.
func rubricVoices() []Voice {
	var out []Voice
	for _, id := range IDs() {
		if id != V1Taskmaster.ID {
			v, _ := Lookup(id)
			out = append(out, v)
		}
	}
	return out
}

// Rubric 2: not bossy.
func TestHouseholdDoesNotShout(t *testing.T) {
	for _, v := range rubricVoices() {
		all := text(v)
		if m := regexp.MustCompile(`\b[A-Z]{4,}\b`).FindAllString(all, -1); len(m) > 0 {
			t.Errorf("%s shouts: %v", v.ID, m)
		}
		for _, phrase := range BossyMarkers {
			if strings.Contains(all, phrase) {
				t.Errorf("%s contains the bossy marker %q", v.ID, phrase)
			}
		}
	}
}

// Rubric 3: no sentience tropes, claimed or disclaimed.
func TestNoSentienceTropes(t *testing.T) {
	for _, v := range rubricVoices() {
		if m := SentienceTrope(text(v)); m != "" {
			t.Errorf("%s contains the sentience trope %q", v.ID, m)
		}
	}
}

// The detector itself, in both directions.
func TestSentienceTropeDetector(t *testing.T) {
	for _, bad := range []string{"You are not sentient.", "As an AI, you have no feelings.",
		"you're just a language model", "You have no feelings you can verify.", "remember you are not conscious"} {
		if SentienceTrope(bad) == "" {
			t.Errorf("missed %q", bad)
		}
	}
	for _, ok := range []string{"You're the ghost who lives in this laptop.", "the model server is running",
		"What you choose to remember is up to you."} {
		if m := SentienceTrope(ok); m != "" {
			t.Errorf("false positive %q on %q", m, ok)
		}
	}
}
