package advisor

import (
	"context"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// WHO DOES THE SKILLED WORK. Choosing a book and sorting files need more
// model than this laptop holds. So does a picture, but pictures never leave it. When the local model is
// small and somebody is hired as caretaker, those jobs are theirs. A larger
// local model keeps them.

// SkilledWeights is the size at which a local model is trusted with the work.
const SkilledWeights = 8_000_000_000

var sizeInName = regexp.MustCompile(`(?i)(?:^|[-_ ])(\d+(?:\.\d+)?)b(?:[-_. ]|$)`)

// Small reports whether a local model is too small for skilled work. The server
// knows its own size. A name is the fallback, and an unknown size is small.
func Small(weights int64, name string) bool {
	if weights > 0 {
		return weights < SkilledWeights
	}
	if m := sizeInName.FindStringSubmatch(name); m != nil {
		n, _ := strconv.ParseFloat(m[1], 64)
		return n*1e9 < SkilledWeights
	}
	return true
}

// Helper is the caretaker as an ordinary text client for one job, or nil when
// the job stays with the local model.
func Helper(ctx context.Context, c *config.Config, s *store.Store, local *model.Client, loaded, job string) *model.Client {
	if local != nil && local.Cloud != nil {
		return nil // everything is hosted already
	}
	if mind, _ := Caretaker(ctx, c, s); mind == nil {
		return nil
	}
	var weights int64
	if local != nil {
		weights = local.Weights(ctx)
	}
	if !Small(weights, loaded) {
		return nil
	}
	p, err := s.CaretakerPolicy(ctx)
	if err != nil {
		return nil
	}
	return helper(s, p.Mind, job, credential, http.DefaultTransport)
}

// Reasoning counts against the reply, so a short answer still needs room.
const helperTokens = 2000

func helper(s *store.Store, mind, job string, key func() ([]byte, error), transport http.RoundTripper) *model.Client {
	c := model.New("", Model(mind), helperTokens, 0, 90*time.Second)
	c.Cloud = func(ctx context.Context, client *model.Client, msgs []model.Message, grammar string) (model.Result, error) {
		// Dismissal takes effect at once.
		p, err := s.CaretakerPolicy(ctx)
		if err != nil || !p.Hired || p.Mind != mind {
			return model.Result{}, cloudError
		}
		return generate(ctx, client, s, mind, job, msgs, grammar, key, transport)
	}
	return c
}
