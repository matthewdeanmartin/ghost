package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"

	"github.com/matthewdeanmartin/ghost/internal/harnessbench"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// pipeTransport only exchanges synthetic turns over stdin/stdout. No network,
// configuration, production store, server timings or credentials in this process.
type pipeTransport struct {
	in  *json.Decoder
	out *json.Encoder
}

func (p pipeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	// The fixed fixtures fit even with a conservative byte bound. These
	// admission checks never supply the billable usage, which comes from the API.
	if req.URL.Path == "/props" {
		return pipeReply([]byte(`{"default_generation_settings":{"n_ctx":5120}}`)), nil
	}
	if req.URL.Path == "/v1/chat/completions/input_tokens" {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		data, _ := json.Marshal(map[string]int{"input_tokens": len(b) + 128})
		return pipeReply(data), nil
	}
	if req.Method != "POST" || req.URL.Path != "/v1/chat/completions" {
		return nil, errors.New("unexpected request")
	}
	var request json.RawMessage
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		return nil, err
	}
	if err := p.out.Encode(map[string]any{"request": request}); err != nil {
		return nil, err
	}
	var reply json.RawMessage
	if err := p.in.Decode(&reply); err != nil {
		return nil, err
	}
	return pipeReply(reply), nil
}

func pipeReply(b []byte) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b)), Header: make(http.Header)}
}

func syntheticPipe(suite, name string, skip int) error {
	p := pipeTransport{json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)}
	c := model.New("http://synthetic.invalid", name, budget, 0, 0)
	c.HTTP.Transport = p
	ctx := context.Background()
	if suite == "bee-v2" {
		var r round
		for _, job := range questions(v2) {
			t := trial{client: c, Baseline: job.baseline, Skill: job.skill, Pair: job.pair, Variant: job.variant, Target: job.target}
			choice, err := job.ask(ctx, &t)
			if err != nil && t.Finish == "" {
				return err
			}
			t.Choice = choice
			t.Status = t.grade(err)
			r.add(t)
		}
		return p.out.Encode(map[string]any{"result": r})
	}
	if suite == "lookup-first" {
		c.MaxTokens = 256
		return harnessbench.LookupRows(ctx, c, name, skip, os.Stdout)
	}
	if suite == "reminder-v1" {
		return harnessbench.ReminderRows(ctx, c, func(context.Context) (string, func(), error) { return name, func() {}, nil }, skip, os.Stdout)
	}
	if suite != "continuity-v1" && suite != "controls" {
		return errors.New("unsupported pipe suite")
	}
	filter, limit := "complete", 30
	if suite == "controls" {
		filter, limit = "", 15
	}
	c.MaxTokens = 256
	return harnessbench.ContinuityRows(ctx, c, func(context.Context) (string, func(), error) { return name, func() {}, nil }, 1, filter, skip, limit-skip, os.Stdout)
}
