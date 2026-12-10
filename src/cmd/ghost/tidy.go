package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/tidy"
)

func cmdTidy(ctx context.Context, cfg *config.Config) int {
	if len(os.Args) < 3 || os.Args[2] != "undo" {
		fmt.Fprintln(os.Stderr, "usage: ghost tidy undo --run RUN_ID [--prod]")
		return exitConfig
	}
	fs := flag.NewFlagSet("tidy undo", flag.ContinueOnError)
	run := fs.String("run", "", "run to undo")
	prod := fs.Bool("prod", false, "use production")
	if err := fs.Parse(os.Args[3:]); err != nil || *run == "" || fs.NArg() != 0 {
		return exitConfig
	}
	realm, err := chooseRealm(true, *prod, false, false, cfg.IsCanary())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	if realm == config.RealmCanary && !cfg.IsCanary() {
		cfg.UseCanary()
	}
	lock, err := runlock.Acquire(cfg.LockDir())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer lock.Release()
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer st.Close()
	moves, err := st.MovesToUndo(ctx, *run)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Fprintln(os.Stderr, "usage: ghost tidy undo --run RUN_ID [--prod]")
		return exitConfig
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	for _, m := range moves {
		why := tidy.Undo(cfg.Tidy.Dir, m.From, m.To, func(from, to string) error { return st.RecordMove(ctx, *run, from, to, m.ID) })
		if why == "" {
			fmt.Println("put back: " + m.From)
		} else {
			fmt.Printf("left: %s (%s)\n", m.To, why)
		}
	}
	return exitOK
}
