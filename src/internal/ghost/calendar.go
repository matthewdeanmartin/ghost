package ghost

import (
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
)

// One clock per waking, including turns close to midnight.
func (g *Ghost) wakingTime() time.Time {
	if g.IsSimulated() {
		if t, e := time.Parse(time.RFC3339, g.Simulated.RecordedAt); e == nil {
			return t.Local()
		}
	}
	if !g.plan.Now.IsZero() {
		return g.plan.Now
	}
	return time.Now()
}

func (g *Ghost) datedSystem(system string) string {
	today := calendar.Today(g.wakingTime())
	if strings.HasSuffix(system, today) {
		return system
	}
	return system + "\n" + today
}
