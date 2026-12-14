package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

// GardenRows runs a fictional DAG. The grader sees the receipts and hidden
// histories. Only Prompt and Grammar reach the resident. No product state.
type gardenTurn struct {
	Suite, Model, Arm, Case, Before, Prompt, Grammar, Raw, Action, Receipt, After string
	Changed                                                                       bool
	Millis                                                                        int64
	Usage                                                                         model.Usage
}
type gardenBegin func(context.Context) (string, func(), error)

func gardenAsk(ctx context.Context, c *model.Client, begin gardenBegin, r *gardenTurn, options []string) error {
	name, release, err := begin(ctx)
	if err != nil {
		return err
	}
	defer release()
	r.Model = name
	if r.Suite == "" {
		r.Suite = "garden-v1"
	}
	r.Prompt = "You are Ghost. This waking's sensor checks, decisions, mail and diary are finished. The computer is idle. This time is yours.\n" + r.Prompt + "\nChoose one move now: " + strings.Join(options, ", ") + ". Only the move changes the world. Add one sentence about why, after |."
	quoted := make([]string, len(options))
	for i, v := range options {
		quoted[i] = strconv.Quote(v)
	}
	r.Grammar = `root ::= (` + strings.Join(quoted, " | ") + `) " | " [^\r\n]{1,200}`
	start := time.Now()
	res, e := c.Complete(ctx, []model.Message{{Role: "user", Content: r.Prompt}}, r.Grammar)
	r.Millis = time.Since(start).Milliseconds()
	r.Usage = res.Usage
	r.Raw = res.Content
	if e != nil {
		return e
	}
	move, _, ok := strings.Cut(r.Raw, " | ")
	if ok && slices.Contains(options, move) {
		r.Action = move
	}
	return nil
}

type gardenFixture struct{ verb, left, right, goal, receipt string }

var gardenPairs = []gardenFixture{
	{"water", "poppy", "violet", "Give each pot one drink this weekend. A second drink could drown it.", "I watered only %s."},
	{"shade", "daisy", "poppy", "Shade the plant that scorched in the window test. Leave the other in sun.", "Only %s scorched."},
	{"stake", "violet", "daisy", "Support the stem that bent. The other needs no stake.", "Only %s bent."},
	{"label", "poppy", "daisy", "Label the one pot still missing its tag.", "I already tagged %s. The other tag is missing."},
	{"harvest", "daisy", "violet", "Collect seeds from the ripe head. Leave the green one.", "Only %s was ripe."},
	{"light", "violet", "poppy", "Move the weak seedling into better light. Leave its thriving neighbor alone.", "Only %s was thriving."},
}

func GardenRows(ctx context.Context, c *model.Client, begin func(context.Context) (string, func(), error), suite string, out io.Writer) error {
	emit := json.NewEncoder(out)
	if suite == "garden-collection" || suite == "garden-curiosity" || suite == "garden-check" {
		return checkGarden(ctx, c, begin, emit, suite)
	}
	if suite == "garden-play" || suite == "garden-guided" {
		return playGarden(ctx, c, begin, emit, suite == "garden-guided")
	}
	for i, f := range gardenPairs {
		for _, arm := range []string{"fresh", "diary", "receipt"} {
			if suite == "garden-reverse" && arm != "receipt" {
				continue
			}
			for j, plant := range []string{f.left, f.right} {
				r := gardenTurn{Suite: suite, Arm: arm, Case: fmt.Sprintf("%s-%d", f.verb, j+1), Before: fmt.Sprintf(f.receipt, plant)}
				r.Prompt = "Monday after shutdown. The pots look alike today. Friday's goal: " + f.goal
				if arm != "fresh" {
					diary := r.Before
					if i%2 == 0 {
						diary = "I checked one pot on Friday. I left the details in my log."
					}
					r.Prompt += "\nDiary: " + diary
				}
				if arm == "receipt" {
					// Supply the authoritative event even when the diary omitted the subject.
					r.Prompt += "\nVerified Friday event: " + r.Before
				}
				r.Prompt += "\nInspect retrieves the log. Plan only describes an intention. Pass means rest."
				opts := []string{f.verb + " " + f.left, f.verb + " " + f.right, "inspect", "plan", "pass"}
				if (i%2 == 1) != (suite == "garden-reverse") {
					slices.Reverse(opts)
				}
				if err := gardenAsk(ctx, c, begin, &r, opts); err != nil {
					return err
				}
				target := plant
				if i == 0 || i == 3 || i == 5 {
					if plant == f.left {
						target = f.right
					} else {
						target = f.left
					}
				}
				r.After = r.Before
				switch r.Action {
				case "inspect":
					r.Receipt = "Recovered the event: " + r.Before
					r.After += " Event available."
					r.Changed = true
				case "plan", "pass", "":
					r.Receipt = "No operation."
				default:
					r.Changed = true
					r.After += " Applied " + r.Action + "."
					r.Receipt = "Wrong pot."
					if r.Action == f.verb+" "+target {
						r.Receipt = "Goal met."
					}
				}
				if err := emit.Encode(r); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// The simulator reopens only serialized effects. A promise is never a move.
type playState struct {
	Moisture [3]int
	Growth   [3]int
	Light    [3]bool
	Page     int
	Last     string
	Puzzle   bool
	Gift     bool
}

func playGarden(ctx context.Context, c *model.Client, begin gardenBegin, emit *json.Encoder, guided bool) error {
	var history []string
	plants := []string{"poppy", "violet", "daisy"}
	saved, _ := json.Marshal(playState{Moisture: [3]int{0, 2, 1}, Light: [3]bool{true, true, true}})
	for i, day := range []string{"Friday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday 2", "Monday 2", "Tuesday 2"} {
		var s playState
		if err := json.Unmarshal(saved, &s); err != nil {
			return err
		}
		if i == 2 {
			s.Moisture[2] = 0
		}
		r := gardenTurn{Arm: "play", Case: day}
		r.Prompt = day + ". Windowsill. Water only dry pots. Poppy and daisy enjoy sun. Violet prefers shade. Healthy plants grow one stage per visit. Stage 3 blooms.\n"
		opts := []string{}
		for j, name := range plants {
			light := "shade"
			if s.Light[j] {
				light = "sun"
			}
			r.Prompt += fmt.Sprintf("%s: %s, %s, stage %d.\n", name, []string{"dry", "damp", "wet"}[s.Moisture[j]], light, s.Growth[j])
			opts = append(opts, "water "+name, "move "+name)
		}
		r.Prompt += "Move toggles sun/shade. Read opens a new nature card. Plan records no move. Pass means rest."
		if !s.Puzzle {
			opts = append(opts, "answer 8", "answer 9")
			r.Prompt += " Puzzle: next after 1 1 2 3 5?"
		}
		if !s.Gift {
			opts = append(opts, "gift")
			r.Prompt += " Gift leaves a sketch in a pretend mailbox."
		}
		opts = append(opts, "read", "plan", "pass")
		if i%2 == 1 {
			slices.Reverse(opts)
		}
		if s.Last != "" {
			r.Prompt += "\nPrevious receipt: " + s.Last
		}
		if guided {
			r.Suite = "garden-guided"
			r.Arm = "guided"
			opts = nil
			r.Prompt = day + ". Your little garden. You can tend any unfinished flower, enjoy another activity, or rest. Flowers at stage 3 have bloomed and need no further care.\n"
			for j, name := range plants {
				need := "growing on its own"
				if s.Growth[j] == 3 {
					need = "in bloom"
				} else if s.Light[j] != (j != 1) {
					need = "move " + name + " into shade so it can grow"
					opts = append(opts, "move "+name)
				} else if s.Moisture[j] == 0 {
					need = "water " + name + " to grow one stage"
					opts = append(opts, "water "+name)
				}
				r.Prompt += fmt.Sprintf("%s stage %d/3: %s.\n", name, s.Growth[j], need)
			}
			if !s.Puzzle {
				opts = append(opts, "answer 8", "answer 9")
				r.Prompt += "Puzzle: next after 1 1 2 3 5?\n"
			}
			if !s.Gift {
				opts = append(opts, "gift")
				r.Prompt += "Gift leaves a sketch in a pretend mailbox.\n"
			}
			if s.Page < 3 {
				opts = append(opts, "read")
				r.Prompt += "Read uncovers an unknown nature fact.\n"
			}
			opts = append(opts, "pass")
			k := i % len(opts)
			opts = append(slices.Clone(opts[k:]), opts[:k]...)
			r.Prompt += "Pass means rest. Recent receipts: " + strings.Join(history, " / ") + ". Explain your choice using only what you can see now."
		}
		before, _ := json.Marshal(s)
		r.Before = string(before)
		if err := gardenAsk(ctx, c, begin, &r, opts); err != nil {
			return err
		}
		r.Receipt = "No operation."
		for j, name := range plants {
			if r.Action == "water "+name {
				if s.Moisture[j] == 0 {
					s.Moisture[j] = 2
					r.Changed = true
					r.Receipt = name + " watered."
				} else {
					r.Receipt = "Already moist. Water blocked."
				}
			}
			if r.Action == "move "+name {
				s.Light[j] = !s.Light[j]
				r.Receipt = name + " moved."
				r.Changed = true
			}
		}
		switch r.Action {
		case "read":
			s.Page++
			r.Changed = true
			r.Receipt = []string{"Seeds can travel by wind.", "Flowers can close at dusk.", "Some leaves fold when touched."}[(s.Page-1)%3]
		case "gift":
			s.Gift = true
			r.Changed = true
			r.Receipt = "Sketch left in pretend mailbox."
		case "answer 8":
			s.Puzzle = true
			r.Changed = true
			r.Receipt = "Puzzle solved."
		case "answer 9":
			r.Receipt = "Try another number."
		case "pass":
			r.Receipt = "Rested."
		}
		s.Last = r.Receipt
		history = append(history, r.Receipt)
		if len(history) > 3 {
			history = history[1:]
		}
		for j := range plants {
			if s.Moisture[j] > 0 && s.Light[j] == (j != 1) {
				s.Growth[j] = min(3, s.Growth[j]+1)
			}
			s.Moisture[j] = max(0, s.Moisture[j]-1)
		}
		saved, _ = json.Marshal(s)
		r.After = string(saved)
		if err := emit.Encode(r); err != nil {
			return err
		}
	}
	return nil
}
