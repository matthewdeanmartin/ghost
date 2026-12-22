package advisor

import (
	"context"
	"errors"
	"net/http"
	"runtime"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// Room for a letter, a notebook page and the thinking before them. A reasoning
// model that runs out of tokens has been paid to say nothing.
const caretakerTokens = 6000

// Caretaker returns the hired mind, or nil with the reason nobody is on duty.
// Hiring is one explicit choice, separate from how ordinary questions are
// routed: a house can have a hosted caretaker and a local ghost.
func Caretaker(ctx context.Context, c *config.Config, s *store.Store) (caretaker.Mind, string) {
	p, err := s.CaretakerPolicy(ctx)
	switch {
	case err != nil:
		return nil, "caretaker settings unavailable"
	case !p.Hired:
		return nil, "nobody holds the job"
	case p.Mind != "luna":
		return nil, "the chosen model is unknown"
	case runtime.GOOS != "windows" || c.Realm != config.RealmProd:
		return nil, "the caretaker visits the production ghost on Windows"
	case !Ready():
		return nil, "no OpenRouter key is saved"
	}
	return func(ctx context.Context, q caretaker.Question) (caretaker.Answer, error) {
		return visit(ctx, s, p.Mind, q, credential, http.DefaultTransport)
	}, ""
}

func visit(ctx context.Context, s *store.Store, mind string, q caretaker.Question, key func() ([]byte, error), transport http.RoundTripper) (caretaker.Answer, error) {
	name := Model(mind)
	// Dismissal takes effect even on a visit already being prepared.
	if p, err := s.CaretakerPolicy(ctx); err != nil || !p.Hired || p.Mind != mind || name == "" {
		return caretaker.Answer{}, errors.New("nobody holds the job")
	}
	return consult(ctx, s, name, "caretaker", q, key, transport)
}

// Candidate is a hosted model sitting the interview. The person starts it by
// hand and it spends from the same yearly limit; it needs no job to apply.
func Candidate(c *config.Config, s *store.Store, name string) (caretaker.Mind, error) {
	switch {
	case name != "luna" && name != "haiku":
		return nil, errors.New("the candidates are luna, haiku and local")
	case runtime.GOOS != "windows" || c.Realm != config.RealmProd:
		return nil, errors.New("hosted candidates are interviewed on the production ghost on Windows")
	case !Ready():
		return nil, errors.New("no OpenRouter key is saved")
	}
	return func(ctx context.Context, q caretaker.Question) (caretaker.Answer, error) {
		return consult(ctx, s, Model(name), "interview", q, credential, http.DefaultTransport)
	}, nil
}

func consult(ctx context.Context, s *store.Store, name, purpose string, q caretaker.Question, key func() ([]byte, error), transport http.RoundTripper) (caretaker.Answer, error) {
	secret, err := key()
	if err != nil || !validKey(secret) {
		return caretaker.Answer{}, cloudError
	}
	defer clear(secret)
	payload := map[string]any{
		"model": name, "stream": false, "max_tokens": caretakerTokens,
		"messages": []map[string]string{
			{"role": "system", "content": scrub(q.Charter, secret)},
			{"role": "user", "content": scrub(q.Case, secret)},
		},
		"reasoning":       map[string]string{"effort": "low"},
		"provider":        map[string]any{"allow_fallbacks": false, "require_parameters": true, "data_collection": "deny", "max_price": map[string]float64{"prompt": priceIn, "completion": priceOut}},
		"response_format": map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "visit", "strict": true, "schema": q.Schema}},
	}
	res, status, done, err := send(ctx, s, name, purpose, payload, secret, transport, 3*time.Minute)
	if err == nil && res.Content == "" {
		err = errors.New("the caretaker returned nothing")
	}
	if err == nil {
		status = "complete"
	}
	done(status)
	return caretaker.Answer{Model: name, Text: res.Content}, err
}
