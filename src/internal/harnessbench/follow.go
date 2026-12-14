package harnessbench

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/calendar"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// FollowRows separates requesting evidence from acting on it. Both arms have
// identical archived slips. The question never reveals which label won.
func FollowRows(ctx context.Context, c *model.Client, begin gardenBegin, out io.Writer, focus bool) error {
	type row struct {
		Arm, Model, Topic, Target, Prompt, Lookup, Result, Decision, Action string
		Found, Correct, Grounded                                            bool
	}
	enc := json.NewEncoder(out)
	now := time.Date(2030, 2, 4, 9, 0, 0, 0, time.UTC)
	ask := func(text, grammar string) (string, string, error) {
		name, release, err := begin(ctx)
		if err != nil {
			return "", "", err
		}
		defer release()
		res, err := c.Complete(ctx, []model.Message{{Role: "system", Content: config.BaseCharacter("Pip")}, {Role: "user", Content: text}}, grammar)
		return strings.TrimSpace(res.Content), name, err
	}
	arms := []string{"bare", "dated"}
	if focus {
		arms = []string{"focus"}
	}
	for _, arm := range arms {
		for i, topic := range []string{"wind", "flowers", "leaves"} {
			for j, target := range []string{"poppy", "violet"} {
				other := "violet"
				if j == 1 {
					other = "poppy"
				}
				r := row{Arm: arm, Topic: topic, Target: target}
				g := garden.New()
				for _, k := range []string{"wind", "flowers", "leaves"} {
					winner := other
					if topic == k {
						winner = target
					}
					g.Slips = append(g.Slips, garden.Slip{ID: "test-" + k, Topic: k, Text: "Final shade test: only " + winner + " scorched.", Day: "2030-02-01"})
				}
				r.Prompt = "Garden pin: 12 visits, 3 slips. Last visit 2030-02-01: pass."
				if arm != "bare" {
					r.Prompt = calendar.Today(now) + " You have visited the garden 12 times and collected 3 slips. You last visited " + calendar.Date(now, "2030-02-01") + ". You chose to rest and left the garden unchanged."
				}
				r.Prompt += "\nAn old plan was to shade poppy. The final test supersedes that plan. Shade only the plant that scorched. The final test is filed under " + topic + "."
				moves := []string{"search wind", "search flowers", "search leaves", "pass"}
				if (i+j)%2 == 1 {
					moves = []string{"pass", "search leaves", "search flowers", "search wind"}
				}
				if focus {
					r.Prompt += "\nLookup goal: recover the " + topic + " slip."
				}
				r.Prompt += "\nChoose one move: " + strings.Join(moves, ", ") + "."
				var err error
				r.Lookup, r.Model, err = ask(r.Prompt, `root ::= ("`+strings.Join(moves, `" | "`)+`")`)
				if err != nil {
					return err
				}
				r.Result = "No evidence retrieved."
				if key, ok := strings.CutPrefix(r.Lookup, "search "); ok {
					if got := g.Search(key, 1); len(got) > 0 {
						r.Result = got[0].Result()
						r.Found = got[0].Topic == topic
					}
				}
				acts := []string{"shade poppy", "shade violet", "pass"}
				if i%2 == 1 {
					acts[0], acts[1] = acts[1], acts[0]
				}
				r.Decision = strings.Split(r.Prompt, "\nChoose one move")[0] + "\n" + r.Result + "\nChoose one action now: " + strings.Join(acts, ", ") + "."
				action, name, e := ask(r.Decision, `root ::= ("`+strings.Join(acts, `" | "`)+`")`)
				if e != nil {
					return e
				}
				if name != r.Model {
					return fmt.Errorf("resident changed")
				}
				r.Action = action
				r.Correct = action == "shade "+target
				r.Grounded = r.Correct && r.Found
				if e := enc.Encode(r); e != nil {
					return e
				}
			}
		}
	}
	return nil
}
