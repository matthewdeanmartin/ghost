package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// Rehearse the shipping prompt and engine in memory, with no production store.
// The other suites stay independent of the implementation under test.
func checkGarden(ctx context.Context, c *model.Client, begin gardenBegin, out *json.Encoder) error {
	client := *c
	client.MaxTokens = 24
	client.RejectTruncation = true
	saved, _ := json.Marshal(garden.New())
	for i, day := range []string{"01", "04", "05", "06", "07", "08", "11", "12"} {
		var g garden.Garden
		if err := json.Unmarshal(saved, &g); err != nil {
			return err
		}
		r := gardenTurn{Suite: "garden-check", Arm: "check", Case: fmt.Sprintf("visit-%d", i+1), Before: string(saved)}
		r.Prompt, r.Grammar = g.Prompt()
		name, release, err := begin(ctx)
		if err != nil {
			return err
		}
		r.Model = name
		turn, cancel := context.WithTimeout(ctx, 20*time.Second)
		start := time.Now()
		result, e := client.Complete(turn, []model.Message{{Role: "user", Content: r.Prompt}}, r.Grammar)
		r.Millis = time.Since(start).Milliseconds()
		cancel()
		release()
		if e != nil {
			return e
		}
		r.Raw = result.Content
		r.Usage = result.Usage
		move := strings.TrimSpace(r.Raw)
		if err := g.Apply("2030-02-"+day, move); err == nil {
			r.Action = move
			r.Receipt = g.Visits[len(g.Visits)-1].Receipt
			r.Changed = move != "pass" && move != "answer 9"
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
