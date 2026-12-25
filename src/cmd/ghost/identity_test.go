package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestRebootArchivesTheGhostAndKeepsTheHouse(t *testing.T) {
	ctx := context.Background()
	cfg := config.Default()
	cfg.StateDir = t.TempDir()
	cfg.ProdStateDir = cfg.StateDir
	template := filepath.Join(t.TempDir(), "t.md")
	write := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(cfg.BuddhaPath(), "old charter")
	write(cfg.DiaryPath(), "old days")
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddMoments(ctx, life.Moment{Day: "2031-01-01", Kind: life.Water, About: "poppy", Text: "you watered the poppy"}); err != nil {
		t.Fatal(err)
	}
	st.Close()

	if _, err := rebootIdentity(ctx, cfg, template, "test", time.Now()); err == nil {
		t.Fatal("rebooted without a charter to give the new ghost")
	}
	if b, _ := os.ReadFile(cfg.DiaryPath()); string(b) != "old days" {
		t.Fatal("a failed reboot took the diary")
	}
	write(template, "new charter")
	dir, err := rebootIdentity(ctx, cfg, template, "test", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]string{filepath.Join(dir, "buddha_nature.md"): "old charter", filepath.Join(dir, "days.md"): "old days", cfg.BuddhaPath(): "new charter"} {
		if b, err := os.ReadFile(p); err != nil || string(b) != want {
			t.Errorf("%s: %q %v", p, b, err)
		}
	}
	if _, err := os.Stat(cfg.DiaryPath()); !os.IsNotExist(err) {
		t.Error("the new ghost has the old diary")
	}
	st, err = store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	past, fresh, err := st.Moments(ctx)
	born, berr := st.Born(ctx)
	if err != nil || berr != nil || len(past)+len(fresh) != 0 || born.IsZero() {
		t.Fatal(past, fresh, born, err, berr)
	}
}
