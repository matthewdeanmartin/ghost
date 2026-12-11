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

func cmdTone(ctx context.Context, cfg *config.Config, args []string) error {
	fs := flag.NewFlagSet("tone", flag.ContinueOnError)
	task := fs.String("suite", "reflection", "reflection (structured), reflection-v1 (archived) or workers")
	repeat := fs.Int("repeat", 2, "matched replicates in opposite order")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	client := model.New(cfg.Model.BaseURL, cfg.Model.Name, 96, 0, 150*time.Second)
	if *task == "workers" {
		return harnessbench.WorkerToneRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, os.Stdout)
	}
	if *task != "reflection" && *task != "reflection-v1" {
		return errors.New("unknown tone suite")
	}
	return harnessbench.ToneRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, os.Stdout, *task == "reflection")
}
