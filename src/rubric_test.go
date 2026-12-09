package main_test

import (
	"os"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// The charter template is the head of every reflection prompt, so the
// mechanical parts of spec/PROMPT-RUBRIC.md apply to it as to the voices.
// HTML comments are stripped before the model sees the file, and are exempt.
func TestCharterTemplateFollowsTheRubric(t *testing.T) {
	b, err := os.ReadFile("../BUDDHA_NATURE.template.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for {
		i := strings.Index(s, "<!--")
		if i < 0 {
			break
		}
		j := strings.Index(s[i:], "-->")
		if j < 0 {
			t.Fatal("unclosed comment in the charter template")
		}
		s = s[:i] + s[i+j+3:]
	}
	if m := voice.SentienceTrope(s); m != "" {
		t.Errorf("charter template contains the sentience trope %q", m)
	}
	for _, p := range voice.BossyMarkers {
		if strings.Contains(s, p) {
			t.Errorf("charter template contains the bossy marker %q", p)
		}
	}
}
