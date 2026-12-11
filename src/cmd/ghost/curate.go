package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/harnessbench"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

func readPile(path string) (curate.Pile, error) {
	var pile curate.Pile
	f, err := os.Open(path)
	if err != nil {
		return pile, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 64*1024+1))
	if err != nil {
		return pile, err
	}
	if len(b) > 64*1024 {
		return pile, errors.New("pile too large")
	}
	if err = json.Unmarshal(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}), &pile); err != nil {
		return pile, err
	}
	return pile, pile.Validate()
}

func cmdCuration(ctx context.Context, cfg *config.Config, bench bool, args []string) error {
	fs := flag.NewFlagSet("curation", flag.ContinueOnError)
	version := fs.String("prompt", "", "curation prompt (batch-v4, batch-note, batch-v3, batch-v2, single-v2, batch, single, v3, v2 or v1)")
	var path, filter string
	var repeat int
	var historical bool
	expectedModel := cfg.Model.Name
	temperature := 0.0
	if bench {
		fs.BoolVar(&historical, "historical", false, "replay the specified archived prompt without tone variants")
		fs.StringVar(&filter, "case", "", "run only this fictional case")
		fs.IntVar(&repeat, "repeat", 1, "runs in each order")
		fs.StringVar(&expectedModel, "model", cfg.Model.Name, "expected resident model at the configured endpoint")
		fs.Float64Var(&temperature, "temperature", 0, "sampling temperature, 0 to 2")
	} else {
		fs.StringVar(&path, "pile", "", "file containing supplied cards and seed folder descriptions")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *version == "" {
		*version = curate.ShippingPrompt
		if historical {
			*version = "batch-v2"
		}
	}
	if fs.NArg() != 0 || !curate.KnownPrompt(*version) || math.IsNaN(temperature) || temperature < 0 || temperature > 2 || (bench && repeat <= 0) {
		return errors.New("check the prompt, repeat count, temperature and extra arguments")
	}
	client := model.New(cfg.Model.BaseURL, expectedModel, 256, temperature, 120*time.Second)
	begin := residentBench(cfg, client, expectedModel)
	if bench {
		counts, err := harnessbench.RunCuration(ctx, client, waitForBench(begin), *version, filter, repeat, os.Stdout, historical)
		if err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "%d/%d trials passed\n", counts.Passed, counts.Total)
		if counts.OutsideLayouts > 0 {
			fmt.Fprintf(os.Stderr, "%d outside the recorded layouts await human review\n", counts.OutsideLayouts)
		}
		if counts.Passed != counts.Total {
			return errors.New("review the nonpassing trials")
		}
		return nil
	}
	pile, err := readPile(path)
	if err != nil {
		return err
	}
	_, release, err := begin(ctx)
	if err != nil {
		return err
	}
	defer release()
	proposal, _, err := curate.Preview(ctx, client, pile, *version)
	if err != nil {
		return err
	}
	if proposal.Reason != "" {
		fmt.Println("Proposed arrangement:", proposal.Reason)
	}
	if proposal.Leave {
		fmt.Println("Ghost would leave this pile alone.")
		return nil
	}
	for _, group := range proposal.Groups {
		kind := "Suggested folder"
		if group.Existing {
			kind = "Existing folder"
		}
		fmt.Printf("%s: %s\n", kind, group.Folder)
		for _, member := range group.Members {
			fmt.Printf("  %s — %s\n", member.File, member.Quote)
		}
	}
	return nil
}

var errResidentBusy = errors.New("resident model busy")

type benchWindow = func(context.Context) (string, func(), error)

// A scheduled waking can take the shared slot between two trials. Give it
// time to finish without losing the rest of a matched panel.
func waitForBench(begin benchWindow) benchWindow {
	return func(ctx context.Context) (string, func(), error) {
		window, cancel := context.WithTimeout(ctx, 3*time.Minute)
		defer cancel()
		for {
			name, release, err := begin(window)
			if !errors.Is(err, runlock.ErrHeld) && !errors.Is(err, errResidentBusy) {
				return name, release, err
			}
			select {
			case <-window.Done():
				return "", nil, fmt.Errorf("waiting for an idle model slot: %w", window.Err())
			case <-time.After(time.Second):
			}
		}
	}
}

func residentBench(cfg *config.Config, client *model.Client, expectedModel string) benchWindow {
	return func(ctx context.Context) (string, func(), error) {
		lock, err := runlock.Acquire(cfg.LockDir())
		if err != nil {
			return "", nil, err
		}
		loaded, err := client.LoadedModel(ctx)
		if err == nil && !strings.EqualFold(strings.TrimSuffix(loaded, ".gguf"), strings.TrimSuffix(expectedModel, ".gguf")) {
			err = fmt.Errorf("expected %s; resident model reports %s", expectedModel, loaded)
		}
		if err == nil {
			var busy bool
			busy, err = client.SlotBusy(ctx)
			if err == nil && busy {
				err = errResidentBusy
			}
		}
		if err != nil {
			lock.Release()
			return "", nil, err
		}
		return loaded, func() { lock.Release() }, nil
	}
}
