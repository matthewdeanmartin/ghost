package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// Rehearse the shipping prompt and engine in memory, with no production store.
// The other suites stay independent of the implementation under test.
func checkGarden(ctx context.Context, c *model.Client, begin gardenBegin, out *json.Encoder, suite string) error {
	client := *c
	client.MaxTokens = 24
	client.RejectTruncation = true
	initial := garden.New()
	if suite == "garden-collection" {
		// Seed three distinct topics. A rest makes the pin neutral about which to revisit.
		for i, action := range []string{"read", "read", "read", "pass"} {
			if e := initial.Apply(fmt.Sprintf("2030-01-%02d", 28+i), action); e != nil {
				return e
			}
		}
	}
	saved, _ := json.Marshal(initial)
	days := []string{"01", "04", "05", "06", "07", "08", "11", "12"}
	if suite == "garden-collection" {
		days = append(days, "13", "14", "15", "18")
	}
	if suite == "garden-curiosity" {
		days = append(days, "13", "14", "15", "18", "19", "20", "21", "22", "25", "26", "27", "28")
	}
	for i, day := range days {
		var g garden.Garden
		if err := json.Unmarshal(saved, &g); err != nil {
			return err
		}
		r := gardenTurn{Suite: suite, Arm: "check", Case: fmt.Sprintf("visit-%d", i+1), Before: string(saved)}
		now, _ := time.Parse(time.DateOnly, "2030-02-"+day)
		r.Prompt, r.Grammar = g.Prompt(now)
		name, release, err := begin(ctx)
		if err != nil {
			return err
		}
		r.Model = name
		turn, cancel := context.WithTimeout(ctx, 20*time.Second)
		start := time.Now()
		system := config.BaseCharacter("Pip") + " You keep a garden across wakings."
		result, e := client.Complete(turn, []model.Message{{Role: "system", Content: system}, {Role: "user", Content: r.Prompt}}, r.Grammar)
		r.Prompt = system + "\n" + r.Prompt
		r.Millis = time.Since(start).Milliseconds()
		cancel()
		release()
		if e != nil {
			return e
		}
		r.Raw = result.Content
		r.Usage = result.Usage
		move := strings.TrimSpace(r.Raw)
		before := g
		before.Pots = slices.Clone(g.Pots)
		if err := g.Apply("2030-02-"+day, move); err == nil {
			r.Action = move
			r.Receipt = g.Visits[len(g.Visits)-1].Receipt
			r.Changed = !slices.Equal(before.Pots, g.Pots) || before.Gift != g.Gift || before.Puzzle != g.Puzzle || len(before.Slips) != len(g.Slips)
			saved, _ = json.Marshal(g)
		} else {
			r.Receipt = "No operation."
		}
		r.After = string(saved)
		if err := out.Encode(r); err != nil {
			return err
		}
	}
	return nil
}
