// Bee Bench exercises isolated worker decisions on synthetic evidence. It
// never opens Ghost state, changes models, calls tools or delivers anything.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

const endpoint = "http://127.0.0.1:18931"
const version = "bee-v1"
const budget = 96

type timings struct {
	Tokens int     `json:"predicted_n"`
	Millis float64 `json:"predicted_ms"`
	Rate   float64 `json:"predicted_per_second"`
}
type trial struct {
	Baseline                              string      `json:",omitempty"`
	Cost                                  *serverCost `json:",omitempty"`
	Skill                                 string      `json:",omitempty"`
	Pair, Variant, Target, Choice, Status string
	Prompt, Grammar, Raw, Finish          string
	PromptTokens, OutputTokens            int
	WallMS                                int64
	Decode                                timings
	client                                *model.Client
	meter                                 meter
}

type serverCost struct {
	Cycles, PeakWorkingSetBytes uint64
}

type meter func() (serverCost, error)

// Fold the charter into the user turn on every model. Some tiny templates
// silently discard a system turn. Save the exact text and decoder rules.
func (t *trial) Complete(ctx context.Context, msgs []model.Message, gr string) (model.Result, error) {
	if len(msgs) != 2 || msgs[0].Role != "system" || msgs[1].Role != "user" {
		return model.Result{}, errors.New("unexpected worker turns")
	}
	t.Prompt = msgs[0].Content + "\n\n" + msgs[1].Content
	t.Grammar = gr
	body, err := json.Marshal(map[string]any{
		"model": t.client.Model, "messages": []model.Message{{Role: "user", Content: t.Prompt}},
		"grammar": gr, "max_tokens": budget, "temperature": 0, "seed": 17, "cache_prompt": false, "stream": false,
	})
	if err != nil {
		return model.Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", t.client.BaseURL+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return model.Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	var before serverCost
	if t.meter != nil {
		before, err = t.meter()
		if err != nil {
			return model.Result{}, err
		}
	}
	start := time.Now()
	resp, err := t.client.HTTP.Do(req)
	if err != nil {
		return model.Result{}, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	t.WallMS = time.Since(start).Milliseconds()
	if err != nil {
		return model.Result{}, err
	}
	if resp.StatusCode != 200 {
		return model.Result{}, fmt.Errorf("server %d: %.300s", resp.StatusCode, data)
	}
	if t.meter != nil {
		after, err := t.meter()
		if err != nil {
			return model.Result{}, err
		}
		if after.Cycles < before.Cycles {
			return model.Result{}, errors.New("invalid server cycle counter")
		}
		after.Cycles -= before.Cycles
		t.Cost = &after
	}
	var reply struct {
		Choices []struct {
			Message model.Message
			Finish  string `json:"finish_reason"`
		}
		Usage   model.Usage
		Timings timings
	}
	if err := json.Unmarshal(data, &reply); err != nil {
		return model.Result{}, err
	}
	if len(reply.Choices) != 1 {
		return model.Result{}, errors.New("expected one completion")
	}
	t.Raw = reply.Choices[0].Message.Content
	t.Finish = reply.Choices[0].Finish
	t.PromptTokens, t.OutputTokens = reply.Usage.PromptTokens, reply.Usage.CompletionTokens
	t.Decode = reply.Timings
	return model.Result{Content: t.Raw, Usage: reply.Usage}, nil
}

func (t trial) grade(parseErr error) string {
	switch {
	case strings.TrimSpace(t.Raw) == "":
		return "void"
	case t.Finish == "length":
		return "truncated"
	case t.Skill == "draft":
		return "review"
	case parseErr != nil || t.Choice == "":
		return "invalid"
	case t.Choice == t.Target:
		return "match"
	default:
		return "miss"
	}
}

type round struct {
	Skills map[string]score `json:",omitempty"`
	Trials []trial
	score
	DecodeTPS float64
}

type score struct{ Matches, Scored, Pairs, ScoredPairs int }

// Exclude voids, free text and incomplete pairs from the denominators.
func (r *round) add(t trial) {
	r.Trials = append(r.Trials, t)
	if t.Status == "void" || t.Skill == "draft" {
		return
	}
	var previous string
	for _, prev := range r.Trials[:len(r.Trials)-1] {
		if prev.Skill == t.Skill && prev.Pair == t.Pair && prev.Status != "void" {
			previous = prev.Status
			break
		}
	}
	r.score.record(t.Status, previous)
	if t.Skill != "" {
		if r.Skills == nil {
			r.Skills = make(map[string]score)
		}
		s := r.Skills[t.Skill]
		s.record(t.Status, previous)
		r.Skills[t.Skill] = s
	}
}

func (s *score) record(status, previous string) {
	s.Scored++
	if status == "match" {
		s.Matches++
	}
	if previous != "" {
		s.ScoredPairs++
		if previous == "match" && status == "match" {
			s.Pairs++
		}
	}
}

type report struct {
	Version, Model string
	Budget         int
	Rounds         []round
	Stopped        string `json:",omitempty"`
}

func runSuite(ctx context.Context, c *model.Client, repeats int, suite string) (report, error) {
	return measure(ctx, c, repeats, suite, nil)
}

func measure(ctx context.Context, c *model.Client, repeats int, suite string, meter meter) (report, error) {
	rep := report{Version: suite, Model: c.Model, Budget: budget}
	jobs := questions(suite)
	for i := 0; i < repeats; i++ {
		loaded, err := c.LoadedModel(ctx)
		if err != nil {
			return rep, err
		}
		if loaded != c.Model {
			return rep, fmt.Errorf("expected %q, got %q", c.Model, loaded)
		}
		batch := slices.Clone(jobs)
		if i%2 == 1 {
			slices.Reverse(batch)
		}
		var r round
		var n int
		var ms float64
		for _, job := range batch {
			t := trial{client: c, meter: meter, Baseline: job.baseline, Skill: job.skill, Pair: job.pair, Variant: job.variant, Target: job.target}
			t.Choice, err = job.ask(ctx, &t)
			if err != nil && t.Finish == "" {
				return rep, fmt.Errorf("%s/%s: %w", t.Pair, t.Variant, err)
			}
			t.Status = t.grade(err)
			r.add(t)
			// llama.cpp counts the first token but computes it during prefill.
			n += max(0, t.Decode.Tokens-1)
			ms += t.Decode.Millis
			if ms > 0 {
				r.DecodeTPS = 1000 * float64(n) / ms
			}
			// A one-token "quiet" is too short to estimate sustained decode speed.
			if i == 0 && n >= 8 && ms > 0 && r.DecodeTPS < 10 {
				rep.Stopped = "decode below 10 tokens/s"
				break
			}
		}
		if ms <= 0 || n == 0 {
			return rep, errors.New("server supplied no decode timings")
		}
		rep.Rounds = append(rep.Rounds, r)
		if rep.Stopped != "" {
			break
		}
	}
	return rep, nil
}

func main() {
	suite := flag.String("suite", version, "bee-v1, bee-v2 or bee-summary-v1")
	pid := flag.Uint("server-pid", 0, "optional dedicated llama-server PID for Windows CPU cycles and peak working set")
	name := flag.String("model", "", "expected model basename on the dedicated local bench server")
	repeats := flag.Int("repeat", 3, "repetitions with alternating case order")
	pipe := flag.Bool("synthetic-pipe", false, "exchange synthetic requests and responses over stdio instead of using llama.cpp")
	skip := flag.Int("skip", 0, "skip completed synthetic continuity rows")
	flag.Parse()
	if *pipe && *name != "" && *skip >= 0 && *skip < 30 && (*suite != "controls" || *skip < 15) && *pid == 0 && flag.NArg() == 0 {
		if err := syntheticPipe(*suite, *name, *skip); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *pipe || *skip != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if *name == "" || *repeats < 1 || flag.NArg() != 0 || uint(uint32(*pid)) != *pid || (*suite != version && *suite != v2 && *suite != specialist) {
		flag.Usage()
		os.Exit(2)
	}
	c := model.New(endpoint, *name, budget, 0, 30*time.Second)
	c.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	var meter meter
	if *pid != 0 {
		sample, closeMeter, err := openMeter(uint32(*pid))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer closeMeter()
		meter = sample
	}
	rep, err := measure(context.Background(), c, *repeats, *suite, meter)
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(rep)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
