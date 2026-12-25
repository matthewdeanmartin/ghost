package web

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/garden"
)

func (s *Server) chatCharacter(ctx context.Context, prompt string, seed uint64) string {
	now := time.Now()
	text := calendar.Today(now) + " " + s.Cfg.Character() + " " + config.StyleCue(seed)
	if !s.provider("garden") {
		return text
	}
	on, err := s.Store.FeatureEnabled(ctx, garden.Feature, true)
	if err != nil || !on {
		return text
	}
	g, err := s.Store.Garden(ctx)
	if err != nil {
		return text
	}
	text += "\n" + g.Pin(now)
	if query, ok := strings.CutPrefix(strings.ToLower(strings.TrimSpace(prompt)), "/facts "); ok {
		matches := g.Search(query, 3)
		if len(matches) == 0 {
			return text + "\nNo matching slips."
		}
		for _, c := range matches {
			text += "\n" + c.Result()
			if c.Day != "" {
				text += " Collected " + calendar.Date(now, c.Day) + "."
			}
		}
	}
	return text
}
