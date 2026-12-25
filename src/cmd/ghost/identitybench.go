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
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/harnessbench"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

// cmdIdentityBench writes invented diaries for a reader to grade. Hosted runs
// use a key of their own from GHOST_BENCH_KEY. The caretaker's key, its ledger
// and the household's records are never involved.
func cmdIdentityBench(ctx context.Context, cfg *config.Config, args []string) error {
	fs := flag.NewFlagSet("identity", flag.ContinueOnError)
	arms := fs.String("arms", strings.Join(harnessbench.IdentityArms, ","), "versions to run")
	seeds := fs.String("seeds", "2,3", "invented fortnights")
	days := fs.Int("days", 14, "days in each")
	charter := fs.String("charter", "BUDDHA_NATURE.template.md", "charter for the charter version")
	hosted := fs.String("hosted", "", "an OpenRouter model id; needs GHOST_BENCH_KEY")
	budget := fs.Float64("budget", 0.25, "most a hosted run may cost, in USD")
	if err := fs.Parse(args); err != nil {
		return err
	}
	raw, err := os.ReadFile(*charter)
	if err != nil {
		return err
	}
	invented := *cfg
	invented.DisplayName, invented.Machine.Model = "Robin", "ThinkPad"
	plan := harnessbench.IdentityPlan{Arms: strings.Split(*arms, ","), Days: *days, Charter: strings.TrimSpace(invented.RenderCharter(string(raw)))}
	for _, s := range strings.Split(*seeds, ",") {
		n, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		plan.Seeds = append(plan.Seeds, n)
	}
	client := model.New(cfg.Model.BaseURL, cfg.Model.Name, 160, 0, 150*time.Second)
	begin := waitForBench(residentBench(cfg, client, cfg.Model.Name))
	if *hosted != "" {
		key := os.Getenv("GHOST_BENCH_KEY")
		if key == "" {
			return errors.New("GHOST_BENCH_KEY is not set")
		}
		spent := 0.0
		plan.Label = *hosted
		client = model.New("", *hosted, 1200, 0, 90*time.Second)
		client.Cloud = func(ctx context.Context, c *model.Client, msgs []model.Message, _ string) (model.Result, error) {
			if spent >= *budget {
				return model.Result{}, fmt.Errorf("budget of $%.2f used", *budget)
			}
			res, cost, err := askOpenRouter(ctx, key, c, msgs)
			spent += cost
			return res, err
		}
		begin = func(context.Context) (string, func(), error) { return *hosted, func() {}, nil }
		defer func() { fmt.Fprintf(os.Stderr, "%s cost $%.5f\n", *hosted, spent) }()
	}
	return harnessbench.IdentityRows(ctx, client, begin, plan, os.Stdout)
}

func askOpenRouter(ctx context.Context, key string, c *model.Client, msgs []model.Message) (model.Result, float64, error) {
	var out model.Result
	body, err := json.Marshal(map[string]any{"model": c.Model, "messages": msgs, "max_tokens": c.MaxTokens, "temperature": c.Temp,
		"provider": map[string]string{"data_collection": "deny"}, "usage": map[string]bool{"include": true}})
	if err != nil {
		return out, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://openrouter.ai/api/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return out, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	start := time.Now()
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return out, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return out, 0, err
	}
	var v struct {
		Choices []struct{ Message struct{ Content string } }
		Usage   struct {
			Prompt     int     `json:"prompt_tokens"`
			Completion int     `json:"completion_tokens"`
			Cost       float64 `json:"cost"`
		}
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &v) != nil || len(v.Choices) == 0 {
		return out, v.Usage.Cost, fmt.Errorf("OpenRouter HTTP %d: %.200s", resp.StatusCode, raw)
	}
	out.Content = strings.Join(strings.Fields(v.Choices[0].Message.Content), " ")
	out.Usage.PromptTokens, out.Usage.CompletionTokens, out.Elapsed = v.Usage.Prompt, v.Usage.Completion, time.Since(start)
	return out, v.Usage.Cost, nil
}
