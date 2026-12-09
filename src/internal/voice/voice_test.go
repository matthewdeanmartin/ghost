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

// The household voice was written to drop the bureaucratic register. These are
// the markers of that register in v1; if one creeps back into v2 during an
// edit, the voice has quietly stopped being what its id says it is.
func TestHouseholdDoesNotShout(t *testing.T) {
	all := V2Household.Perception + V2Household.Reflection
	lines := reflect.ValueOf(V2Household.Lines)
	for i := 0; i < lines.NumField(); i++ {
		all += lines.Field(i).String()
	}
	// Four or more capitals in a row is shouting. "GB" and "AC" are units.
	if m := regexp.MustCompile(`\b[A-Z]{4,}\b`).FindAllString(all, -1); len(m) > 0 {
		t.Errorf("v2 shouts: %v", m)
	}
	for _, phrase := range []string{"EXACTLY", "and nothing else", "must not", "Do not", "Never "} {
		if strings.Contains(all, phrase) {
			t.Errorf("v2 contains the v1 register marker %q", phrase)
		}
	}
}
