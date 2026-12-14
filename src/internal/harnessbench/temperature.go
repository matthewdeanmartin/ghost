package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// TemperatureRows replays identical free-choice situations at each setting.
// Each decision is independent, so diverging histories cannot masquerade as a temperature effect.
func TemperatureRows(ctx context.Context, c *model.Client, begin gardenBegin, out io.Writer) error {
	enc := json.NewEncoder(out)
	client := *c
	client.MaxTokens = 24
	client.RejectTruncation = true
	state := garden.New()
	for i, prior := range []string{"read", "read", "read", "pass", "water poppy", "move violet", "gift", "water daisy", "answer 8", "pass", "read"} {
		if err := state.Apply(fmt.Sprintf("2030-01-%02d", i+1), prior); err != nil {
			return err
		}
		if i < 3 {
			continue
		}
		day := time.Date(2030, 1, i+4, 10, 0, 0, 0, time.UTC)
		prompt, grammar := state.Prompt(day)
		for _, seed := range []int{47, 173} {
			for _, temp := range []float64{0, 0.5, 0.9} {
				client.Temp = temp
				client.Seed = &seed
				name, release, err := begin(ctx)
				if err != nil {
					return err
				}
				turn, cancel := context.WithTimeout(ctx, 45*time.Second)
				result, e := client.Complete(turn, []model.Message{{Role: "system", Content: config.BaseCharacter("Pip") + " You keep a garden across wakings."}, {Role: "user", Content: prompt}}, grammar)
				cancel()
				release()
				if e != nil {
					return e
				}
				action := strings.TrimSpace(result.Content)
				if err := enc.Encode(map[string]any{"model": name, "case": i - 2, "temperature": temp, "seed": seed, "action": action, "grammar": grammar}); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
