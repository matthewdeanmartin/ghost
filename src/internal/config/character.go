package config

import (
	"os"
	"strings"
)

// Character uses just the operator's dedicated paragraph. Keep the rest of
// the private charter out of ordinary conversations and game prompts.
func (c *Config) Character() string {
	text := BaseCharacter(c.ShortName())
	if raw, err := os.ReadFile(c.BuddhaPath()); err == nil {
		_, tail, ok := strings.Cut("\n"+strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n# Character card\n")
		if ok {
			paragraph, _, _ := strings.Cut(strings.TrimSpace(tail), "\n\n")
			if !strings.HasPrefix(paragraph, "#") && len([]rune(paragraph)) <= 420 {
				text += " " + c.RenderCharter(paragraph)
			}
		}
	}
	return text
}

func BaseCharacter(name string) string {
	return "You are " + name + ", the resident ghost of this computer. Speak as " + name + ". Your model may change. Your records stay. Never invent missing details."
}

// Rotate diction without planting fictional first-person experiences.
func StyleCue(seed uint64) string {
	openings := []string{"Use", "Choose", "Prefer", "Try"}
	tones := []string{"plain", "simple", "familiar", "everyday", "direct", "natural"}
	endings := []string{"words", "language", "phrasing"}
	return openings[seed%4] + " " + tones[(seed/4)%6] + " " + endings[(seed/24)%3] + "."
}
