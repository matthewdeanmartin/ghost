// Package garden owns a fictional windowsill. Time advances on visits only.
package garden

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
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
}
type Garden struct {
	Pots   []Pot   `json:"pots"`
	Visits []Visit `json:"visits"`
	Count  int     `json:"count"`
	Page   int     `json:"page"`
	Puzzle bool    `json:"puzzle"`
	Gift   bool    `json:"gift"`
}

func New() Garden {
	return Garden{Pots: []Pot{{"poppy", 0, 0, true}, {"violet", 0, 2, true}, {"daisy", 0, 1, true}}, Visits: []Visit{}}
}

var cards = []string{"Seeds can travel by wind.", "Flowers can close at dusk.", "Some leaves fold when touched."}

func (p Pot) happy() bool { return p.Sun == (p.Name != "violet") }
func (g Garden) menu() (string, []string) {
	text := "You are Ghost. Your work is finished. This time is yours. Tend an unfinished flower, enjoy another activity or rest. Stage 3 flowers have bloomed and need no care.\n"
	var opts []string
	blooms := 0
	for _, p := range g.Pots {
		need := "growing on its own"
		switch {
		case p.Stage == 3:
			need = "in bloom"
			blooms++
		case !p.happy():
			need = "move " + p.Name + " into shade to grow"
			opts = append(opts, "move "+p.Name)
		case p.Water == 0:
			need = "water " + p.Name + " to grow one stage"
			opts = append(opts, "water "+p.Name)
		}
		text += fmt.Sprintf("%s stage %d/3: %s.\n", p.Name, p.Stage, need)
	}
	if blooms == 3 {
		text += "Sow starts a fresh season with three new seedlings.\n"
		opts = append(opts, "sow")
	}
	if !g.Puzzle {
		text += "Puzzle: next after 1 1 2 3 5?\n"
		opts = append(opts, "answer 8", "answer 9")
	}
	if !g.Gift {
		text += "Gift leaves a sketch in a pretend mailbox.\n"
		opts = append(opts, "gift")
	}
	if g.Page < len(cards) {
		text += "Read uncovers a nature fact.\n"
		opts = append(opts, "read")
	}
	opts = append(opts, "pass")
	k := g.Count % len(opts)
	opts = append(slices.Clone(opts[k:]), opts[:k]...)
	text += "Pass means rest. Recent receipts:\n"
	for _, v := range g.Visits[max(0, len(g.Visits)-3):] {
		text += v.Receipt + "\n"
	}
	return text + "Choose one move now: " + strings.Join(opts, ", ") + ".", opts
}
func (g Garden) Prompt() (string, string) {
	text, opts := g.menu()
	for i, opt := range opts {
		opts[i] = strconv.Quote(opt)
	}
	return text, "root ::= (" + strings.Join(opts, " | ") + ")"
}

func (g *Garden) Apply(day, move string) error {
	_, opts := g.menu()
	if !slices.Contains(opts, move) || len(g.Visits) > 0 && g.Visits[len(g.Visits)-1].Day >= day {
		return errors.New("invalid visit")
	}
	receipt := ""
	switch move {
	case "pass":
		receipt = "Rested."
	case "sow":
		g.Pots = New().Pots
		g.Page = 0
		g.Gift = false
		g.Puzzle = false
		receipt = "Sowed three new seedlings."
	case "read":
		receipt = cards[g.Page]
		g.Page++
	case "gift":
		g.Gift = true
		receipt = "Sketch left in the pretend mailbox."
	case "answer 8":
		g.Puzzle = true
		receipt = "Puzzle solved."
	case "answer 9":
		receipt = "Try another number."
	default:
		for i, p := range g.Pots {
			if move == "move "+p.Name {
				g.Pots[i].Sun = false
				receipt = p.Name + " moved to shade."
			}
			if move == "water "+p.Name {
				g.Pots[i].Water = 2
				receipt = p.Name + " watered."
			}
		}
	}
	if move != "sow" && move != "pass" {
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
	g.Count++
	g.Visits = append(g.Visits, Visit{day, move, receipt})
	g.Visits = g.Visits[max(0, len(g.Visits)-8):]
	return nil
}
