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
	task := fs.String("suite", "reflection", "reflection (structured), reflection-v1/v2 (archived), workers, workers-v1, lab, garden-temperature, garden-collection, garden-curiosity, garden-focus, garden-follow, garden-check, garden-reverse, garden-v1, garden-play, garden-guided, reminder-v1, continuity-v1, memory/memory-v1, or inventory/inventory-v1/inventory-v2 (archived)")
	scenario := fs.String("case", "", "one fictional memory scenario")
	limit := fs.Int("limit-trials", 0, "continuity-v1: stop after this many new rows (0 runs the rest)")
	skip := fs.Int("skip-trials", 0, "continuity-v1: skip this many completed rows in the same run order")
	repeat := fs.Int("repeat", 2, "matched replicates in opposite order")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *limit < 0 || *skip < 0 || ((*skip != 0 || *limit != 0) && *task != "continuity-v1") {
		return errors.New("trial limits require continuity-v1 and nonnegative counts")
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected arguments")
	}
	client := model.New(cfg.Model.BaseURL, cfg.Model.Name, 96, 0, 150*time.Second)
	if *task == "garden-follow" || *task == "garden-focus" {
		client.MaxTokens = 24
		return harnessbench.FollowRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), os.Stdout, *task == "garden-focus")
	}
	if *task == "garden-temperature" {
		return harnessbench.TemperatureRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), os.Stdout)
	}
	if *task == "garden-collection" || *task == "garden-curiosity" || *task == "garden-check" || *task == "garden-reverse" || *task == "garden-v1" || *task == "garden-play" || *task == "garden-guided" {
		client.MaxTokens = 192
		return harnessbench.GardenRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *task, os.Stdout)
	}
	if *task == "reminder-v1" {
		return harnessbench.ReminderRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), 0, os.Stdout)
	}
	if *task == "continuity-v1" {
		client.MaxTokens = 256
		return harnessbench.ContinuityRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, *scenario, *skip, *limit, os.Stdout)
	}
	if *task == "memory" || *task == "memory-v1" {
		return harnessbench.MemoryRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, *scenario, *task, os.Stdout)
	}
	if *task == "inventory" || *task == "inventory-v1" || *task == "inventory-v2" {
		return harnessbench.InventoryRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, os.Stdout, *task)
	}
	if *task == "workers" || *task == "workers-v1" || *task == "lab" {
		return harnessbench.WorkerToneRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, os.Stdout, *task)
	}
	if *task != "reflection" && *task != "reflection-v1" && *task != "reflection-v2" {
		return errors.New("unknown tone suite")
	}
	return harnessbench.ToneRows(ctx, client, waitForBench(residentBench(cfg, client, cfg.Model.Name)), *repeat, os.Stdout, *task)
}
