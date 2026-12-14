package garden

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
)

type Slip struct {
	ID    string `json:"id"`
	Topic string `json:"topic"`
	Text  string `json:"text"`
	Day   string `json:"day"`
}

//go:embed parks.json
var parkData []byte
var deck = func() []Slip {
	var parks []Slip
	if err := json.Unmarshal(parkData, &parks); err != nil {
		panic(err)
	}
	return append([]Slip{
		{"leaf-1", "wind", "Seeds can travel by wind.", ""},
		{"leaf-2", "flowers", "Flowers can close at dusk.", ""},
		{"leaf-3", "leaves", "Some leaves fold when touched.", ""},
	}, parks...)
}()

// Restore the original three slips where the old page counter or a surviving
// receipt proves the visit. Older seasons left no reliable lifetime count.
func (g *Garden) RestoreSlips() {
	if g.Slips != nil {
		return
	}
	g.Slips = []Slip{}
	for i, c := range deck[:3] {
		for _, v := range g.Visits {
			if v.Action == "read" && strings.HasPrefix(v.Receipt, c.Text) {
				c.Day = v.Day
				break
			}
		}
		if i < g.Page || c.Day != "" {
			g.Slips = append(g.Slips, c)
		}
	}
}

func (g Garden) next() (Slip, bool) {
	seen := make(map[string]bool, len(g.Slips))
	for _, c := range g.Slips {
		seen[c.ID] = true
	}
	for _, c := range deck {
		if !seen[c.ID] {
			return c, true
		}
	}
	return Slip{}, false
}

func (c Slip) Result() string { return "Slip ID: " + c.ID + ". Topic: " + c.Topic + ". " + c.Text }

func (g Garden) Pin(now time.Time) string {
	if len(g.Visits) == 0 {
		return "This is your first opportunity to visit the garden. You haven't collected any nature cards yet."
	}
	last := g.Visits[len(g.Visits)-1]
	visits := fmt.Sprintf("%d times", g.Count)
	if g.Count == 1 {
		visits = "once"
	}
	facts := fmt.Sprintf("%d different nature cards", len(g.Slips))
	if len(g.Slips) == 1 {
		facts = "one nature card"
	}
	text := fmt.Sprintf("You have visited your garden %s and collected %s. You last visited %s. ", visits, facts, calendar.Date(now, last.Day))
	switch last.Action {
	case "pass":
		return text + "You chose to rest and left the garden as it was."
	case "read":
		if !strings.HasPrefix(last.Receipt, "Slip ID:") {
			return text + last.Receipt
		}
		return text + "You collected a new card. " + last.Receipt
	case "gift":
		if strings.HasPrefix(last.Receipt, "Sketch left") {
			return text + "You shared a flower sketch on the garden page."
		}
		return text + last.Receipt
	case "sow":
		return text + last.Receipt
	}
	if answer, ok := strings.CutPrefix(last.Action, "answer "); ok {
		return text + "You answered " + answer + ". " + last.Receipt
	}
	if topic, ok := strings.CutPrefix(last.Action, "search "); ok {
		text += "You searched your cards for " + topic + ". " + last.Receipt
		for _, c := range g.Slips {
			if c.Day != "" && strings.HasPrefix(last.Receipt, c.Result()) {
				return text + " You collected it " + calendar.Date(now, c.Day) + "."
			}
		}
		return text
	}
	if pot, ok := strings.CutPrefix(last.Action, "water "); ok {
		text += "You watered the " + pot + "."

	} else {
		return text + last.Receipt
	}
	if _, growth, ok := strings.Cut(last.Receipt, ". "); ok {
		text += " " + growth
	}
	return text
}

// Search only collected slips. Bound the context even with years of history.
func (g Garden) Search(query string, limit int) []Slip {
	var matches []Slip
	terms := strings.Fields(strings.ToLower(query))
	for i := len(g.Slips) - 1; i >= 0 && len(matches) < limit; i-- {
		c := g.Slips[i]
		text := strings.ToLower(c.ID + " " + c.Topic + " " + c.Text)
		match := len(terms) > 0
		for _, term := range terms {
			if !strings.Contains(text, term) {
				match = false
				break
			}
		}
		if match {
			matches = append(matches, c)
		}
	}
	return matches
}

func (g Garden) topics() []string {
	var topics []string
	seen := map[string]bool{}
	for _, c := range g.Slips {
		if !seen[c.Topic] {
			topics = append(topics, c.Topic)
			seen[c.Topic] = true
		}
	}
	return topics
}
