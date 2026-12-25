// Package garden owns a fictional windowsill. Time advances on visits only.
package garden

import (
	"errors"
	"fmt"
	"regexp"

	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
)

const Feature = "garden"

type Pot struct {
	Name  string `json:"name"`
	Stage int    `json:"stage"`
	Water int    `json:"water"`
	Sun   bool   `json:"sun"`
}
type Visit struct {
	Day     string `json:"day"`
	Action  string `json:"action"`
	Receipt string `json:"receipt"`
	Weather string `json:"weather,omitempty"`
}

// Weather is what the computer's body does to the windowsill. Why is Go's
// sentence about the reading behind it.
type Weather struct{ Kind, Why string }

const (
	Snow = "snow" // the computer restarted since the last visit
	Warm = "warm" // the graphics card ran hotter than it usually does
)

// Arrive lets the weather happen before the turn is played.
func (g *Garden) Arrive(w Weather) {
	g.weather = w
	if w.Kind == Warm {
		for i, p := range g.Pots {
			g.Pots[i].Water = max(0, p.Water-1)
		}
	}
}

func (w Weather) says() string {
	switch w.Kind {
	case Snow:
		return "Snow on the windowsill: " + w.Why + " Nothing grows or dries today."
	case Warm:
		return "A warm spell: " + w.Why + " Every pot lost 1 water before you came."
	}
	return ""
}

type Garden struct {
	Slips  []Slip  `json:"slips"`
	Pots   []Pot   `json:"pots"`
	Visits []Visit `json:"visits"`
	Count  int     `json:"count"`
	Page   int     `json:"page"`
	Puzzle bool    `json:"puzzle"`
	Gift   bool    `json:"gift"`
	// Boot is when the computer had last started, as of the newest visit.
	Boot    string `json:"boot,omitempty"`
	weather Weather
}

func New() Garden {
	return Garden{Slips: []Slip{}, Pots: []Pot{{"poppy", 0, 0, true}, {"violet", 0, 2, true}, {"daisy", 0, 1, true}}, Visits: []Visit{}}
}

func (p Pot) happy() bool { return p.Sun == (p.Name != "violet") }

// The grammar describes the language of the game. It never depends on which
// actions would succeed, or even on what the player has already done.
const grammar = `root ::= ("water " plant | "move " plant | "answer " [0-9]{1,3} | "search " [a-zA-Z0-9-]{1,20} | "read" | "gift" | "sow" | "pass")
plant ::= "poppy" | "violet" | "daisy"`

var validMove = regexp.MustCompile(`^((water|move) (poppy|violet|daisy)|answer [0-9]{1,3}|search [a-zA-Z0-9-]{1,20}|read|gift|sow|pass)$`)

// Look is the garden at a glance, for a choice made away from it.
func (g Garden) Look() []string {
	var out []string
	for _, p := range g.Pots {
		out = append(out, fmt.Sprintf("Your %s is at stage %d of 3, with water %d of 2.", p.Name, p.Stage, p.Water))
	}
	return append(out, fmt.Sprintf("You have %d of the %d nature cards.", len(g.Slips), len(deck)))
}

// Prompt asks for one move. known is what else bears on it, such as what the
// player is looking forward to. What to do about it is the player's business.
func (g Garden) Prompt(now time.Time, known ...string) (string, string) {
	var b strings.Builder
	fmt.Fprintln(&b, calendar.Today(now), g.Pin(now))
	b.WriteString(`Your work is finished. This time is yours.
A plant grows one stage per active turn with water and its preferred light. Stage 3 is bloom. Poppies and daisies prefer sun. Violets prefer shade.
"water <plant>" fills the pot to 2. Water drops by 1 after growth each turn. "move <plant>" switches sun and shade. "sow" starts a new season once all three bloom. "pass" rests and freezes time.
"read" collects a nature card. "search <word>" looks through your collection. "gift" shares a flower sketch on the garden page once per season.
"answer <number>" attempts the puzzle. What comes next after 1 1 2 3 5?
`)
	for _, p := range g.Pots {
		fmt.Fprintf(&b, "%s: stage %d/3, water %d/2, %s.\n", p.Name, p.Stage, p.Water, light(p.Sun))
	}
	if says := g.weather.says(); says != "" {
		fmt.Fprintln(&b, says)
	}
	fmt.Fprintf(&b, "Puzzle solved: %t. Sketch shared: %t. Cards collected: %d/%d.\n", g.Puzzle, g.Gift, len(g.Slips), len(deck))
	if topics := g.topics(); len(topics) > 0 {
		fmt.Fprintln(&b, "Collection topics:", strings.Join(topics, ", "))
	}
	for _, line := range known {
		fmt.Fprintln(&b, line)
	}
	b.WriteString("Play one turn. Reply with just the command.")
	return b.String(), grammar
}

func light(sun bool) string {
	if sun {
		return "sun"
	}
	return "shade"
}

func (g *Garden) Apply(day, move string) error {
	if !validMove.MatchString(move) || len(g.Visits) > 0 && g.Visits[len(g.Visits)-1].Day >= day {
		return errors.New("invalid visit")
	}
	advance := move != "pass" && g.weather.Kind != Snow
	receipt := ""
	switch move {
	case "pass":
		receipt = "Rested."
	case "sow":
		receipt = "The season is still in progress."
		if len(g.Pots) == 3 && g.Pots[0].Stage == 3 && g.Pots[1].Stage == 3 && g.Pots[2].Stage == 3 {
			advance = false
			g.Pots = New().Pots
			g.Page = 0
			g.Gift = false
			g.Puzzle = false
			receipt = "Sowed three new seedlings."
		}
	case "read":
		if c, ok := g.next(); ok {
			c.Day = day
			g.Slips = append(g.Slips, c)
			receipt = c.Result()
			g.Page++
		} else {
			receipt = "The collection is complete."
		}
	case "gift":
		if g.Gift {
			receipt = "This season’s sketch was already shared."
		} else {
			g.Gift = true
			receipt = "A flower sketch for you."
		}
	default:
		verb, arg, _ := strings.Cut(move, " ")
		switch verb {
		case "answer":
			switch {
			case g.Puzzle:
				receipt = "The puzzle was already solved."
			case strings.TrimLeft(arg, "0") == "8":
				g.Puzzle = true
				receipt = "Puzzle solved."
			default:
				receipt = "That number did not fit the sequence."
			}
		case "search":
			// Prefer a named topic over incidental words in other cards.
			var choices []Slip
			for _, card := range g.Slips {
				if strings.EqualFold(arg, card.Topic) || strings.EqualFold(arg, card.ID) {
					choices = append(choices, card)
				}
			}
			if len(choices) == 0 {
				choices = g.Search(arg, len(g.Slips))
			}
			receipt = "No matching card."
			if len(choices) > 0 {
				receipt = choices[g.Count%len(choices)].Result()
			}
		case "move", "water":
			for i, p := range g.Pots {
				if p.Name != arg {
					continue
				}
				if verb == "move" {
					g.Pots[i].Sun = !p.Sun
					receipt = p.Name + " moved to " + light(!p.Sun) + "."
				} else {
					g.Pots[i].Water = 2
					receipt = p.Name + " watered."
					if p.Stage == 3 {
						receipt += " It was already in bloom."
					} else if p.Water == 2 {
						receipt += " The pot was already full."
					}
				}
				break
			}
			if receipt == "" {
				return errors.New("unknown plant")
			}
		}
	}
	if advance {
		for i, p := range g.Pots {
			if p.Water > 0 && p.happy() && p.Stage < 3 {
				g.Pots[i].Stage++
				if p.Stage == 2 {
					receipt += " " + p.Name + " bloomed."
				}
			}
			g.Pots[i].Water = max(0, p.Water-1)
		}
	}
	switch g.weather.Kind {
	case Snow:
		receipt += " It had snowed, because the computer restarted."
	case Warm:
		receipt += " The soil was drier than you left it, because the graphics card ran hot."
	}
	g.Count++
	g.Visits = append(g.Visits, Visit{day, move, receipt, g.weather.Kind})
	g.weather = Weather{}
	g.Visits = g.Visits[max(0, len(g.Visits)-8):]
	return nil
}
