package advisor

import (
	"context"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// Hosted is one OpenRouter model this program knows how to call.
type Hosted struct {
	Short   string  `json:"short"`
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Maker   string  `json:"maker"`
	Role    string  `json:"role"`
	Context int     `json:"context"` // tokens
	In      float64 `json:"in"`      // dollars per million tokens
	Out     float64 `json:"out"`
	Note    string  `json:"note"`
}

// CatalogRead is when the facts below were read from OpenRouter's public list.
const CatalogRead = "2026-12-22"

// Catalog is every hosted model with a use here. All four read pictures.
var Catalog = []Hosted{
	{"luna", Model("luna"), "GPT-6 Luna", "OpenAI", "The caretaker, and the skilled jobs a small local model can’t do. Also one of two models that can run the whole ghost.", 1_050_000, 0.1, 0.5, ""},
	{"haiku", Model("haiku"), "Claude Haiku 5.5", "Anthropic", "The other model that can run the whole ghost. It can also sit the caretaker interview.", 1_000_000, 0.1, 0.5, "Costs $0.50 and $2.50 above 100,000 prompt tokens. No prompt here gets near that, and Go refuses the higher price."},
	{"sol", Model("sol"), "GPT-6.2 Sol", "OpenAI", "Second opinion on one health review a day, when Luna runs the whole ghost and nobody is hired.", 1_050_000, 2, 10, ""},
	{"sonnet", Model("sonnet"), "Claude Sonnet 5.5", "Anthropic", "Second opinion on one health review a day, when Haiku runs the whole ghost and nobody is hired.", 1_000_000, 2, 10, ""},
}

// InUse names the models the current settings can call.
func InUse(ctx context.Context, c *config.Config, s *store.Store) (map[string]bool, error) {
	out := map[string]bool{}
	if !Ready() {
		return out, nil
	}
	job, err := s.CaretakerPolicy(ctx)
	if err != nil {
		return nil, err
	}
	policy, err := Policy(ctx, c, s)
	if err != nil {
		return nil, err
	}
	if job.Hired {
		out[job.Mind] = true
	}
	switch policy.Mode {
	case "cloud":
		out[policy.Model] = true
		if !job.Hired {
			out[Escalation(policy.Model)] = true
		}
	case "local-first", "hosted-first":
		// A caretaker reads every gauge, so nobody asks for a second opinion.
		if !job.Hired {
			out[policy.Model] = true
		}
	}
	return out, nil
}

// Sorter is Helper for a job that shows someone's files. The person has to have
// allowed that too.
func Sorter(ctx context.Context, c *config.Config, s *store.Store, local *model.Client, loaded, job string) *model.Client {
	allowed, err := features.Read(ctx, s, c, features.HostedSorting)
	if err != nil || !allowed.Enabled {
		return nil
	}
	return Helper(ctx, c, s, local, loaded, job)
}
