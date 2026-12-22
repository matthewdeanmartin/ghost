package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// cmdIdentity starts a new ghost in the same house. The one before is moved to
// an archive folder and nothing of it is deleted. The garden, the readings and
// the caretaker's notebook stay, because they belong to the house.
func cmdIdentity(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("identity", flag.ContinueOnError)
	prod := fs.Bool("prod", false, "the production ghost (default: canary)")
	why := fs.String("why", "", "a few words for the record")
	if len(os.Args) < 3 || os.Args[2] != "reboot" || fs.Parse(os.Args[3:]) != nil || fs.NArg() != 0 || strings.TrimSpace(*why) == "" {
		fmt.Fprintln(os.Stderr, `usage: ghost identity reboot --why "a few words" [--prod]`)
		return exitConfig
	}
	if !*prod {
		cfg.UseCanary()
	}
	dir, err := rebootIdentity(ctx, cfg, filepath.Join(configDir(), "BUDDHA_NATURE.template.md"), *why, time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "identity:", err)
		return exitFailed
	}
	fmt.Println("the ghost before is in", dir)
	fmt.Println("a new one has moved in. Its first page is due on the next wake-up.")
	return exitOK
}

func rebootIdentity(ctx context.Context, cfg *config.Config, template, why string, now time.Time) (string, error) {
	// Read the new charter first. A house without one is not left empty.
	charter, err := os.ReadFile(template)
	if err != nil {
		return "", err
	}
	if len(strings.TrimSpace(string(charter))) == 0 {
		return "", errors.New("the charter template is empty")
	}
	lock, err := runlock.Acquire(cfg.LockDir())
	if err != nil {
		return "", err
	}
	defer lock.Release()
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return "", err
	}
	defer st.Close()
	dir := filepath.Join(cfg.StateDir, "archive", "identity-"+now.Format("20060102-150405"))
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return "", err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", err
	}
	names, err := filepath.Glob(filepath.Join(cfg.StateDir, "buddha_nature*"))
	if err != nil {
		return "", err
	}
	for _, n := range []string{"days.md", "digest.md", "digests.md"} {
		names = append(names, filepath.Join(cfg.StateDir, n))
	}
	for _, from := range names {
		if err := os.Rename(from, filepath.Join(dir, filepath.Base(from))); err != nil && !os.IsNotExist(err) {
			return "", fmt.Errorf("stopped with part of the old ghost in %s: %w", dir, err)
		}
	}
	if err := os.WriteFile(cfg.BuddhaPath(), charter, 0o600); err != nil {
		return "", err
	}
	return dir, st.BeginLife(ctx, why)
}
