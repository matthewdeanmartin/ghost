package main

import (
	"context"
	"errors"
	"flag"
	"os"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/harnessbench"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

func cmdGPUBench(ctx context.Context, cfg *config.Config, args []string) error {
	fs := flag.NewFlagSet("model_gpu", flag.ContinueOnError)
	historical := fs.Bool("historical", false, "replay the original GPU prompt and grammar")
	filter := fs.String("case", "", "one fictional GPU episode")
	version := fs.String("prompt", "v3", "v3 request analysis or the archived v2 short question")
	repeat := fs.Int("repeat", 1, "trials per case")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 || *repeat < 1 {
		return errors.New("expected a positive repeat count and no extra arguments")
	}
	if *version != "v2" && *version != "v3" {
		return errors.New("unknown GPU prompt")
	}
	client := model.New(cfg.Model.BaseURL, cfg.Model.Name, 144, 0, 120*time.Second)
	return harnessbench.RunGPU(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *filter, *repeat, os.Stdout, *historical, *version)
}
