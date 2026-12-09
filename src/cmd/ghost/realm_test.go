package main

import (
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

func TestChooseRealm(t *testing.T) {
	const P, C = config.RealmProd, config.RealmCanary
	cases := []struct {
		name                               string
		once, prod, canary, replay, envCan bool
		want                               string
		err                                bool
	}{
		{"scheduled task", false, false, false, false, false, P, false},
		{"agent smoke run", true, false, false, false, false, C, false},
		{"operator real look", true, true, false, false, false, P, false},
		{"replay", false, false, false, true, false, C, false},
		{"replay forced to prod", false, true, false, true, false, "", true},
		{"replay with --once --prod", true, true, false, true, false, "", true},
		{"env canary scheduled", false, false, false, false, true, C, false},
		{"env canary vs --prod", false, true, false, false, true, "", true},
		{"both flags", true, true, true, false, false, "", true},
		{"explicit canary", false, false, true, false, false, C, false},
	}
	for _, c := range cases {
		got, err := chooseRealm(c.once, c.prod, c.canary, c.replay, c.envCan)
		if (err != nil) != c.err || got != c.want {
			t.Errorf("%s: got %q err=%v, want %q err=%t", c.name, got, err, c.want, c.err)
		}
	}
}

func TestCanaryPathsNeverTouchProduction(t *testing.T) {
	cfg := config.Default()
	cfg.StateDir = t.TempDir()
	cfg.ProdStateDir = cfg.StateDir
	prod := []string{cfg.DBPath(), cfg.MaildirPath(), cfg.DiaryPath(), cfg.BuddhaPath(), cfg.RunDir()}
	cfg.UseCanary()
	canary := []string{cfg.DBPath(), cfg.MaildirPath(), cfg.DiaryPath(), cfg.BuddhaPath(), cfg.RunDir()}
	for i := range prod {
		if prod[i] == canary[i] {
			t.Errorf("canary shares %s with production", prod[i])
		}
	}
	// The machine-wide things stay shared, on purpose.
	if cfg.LockDir() != prod[4] {
		t.Errorf("the run lock must be the production one for both realms: %s", cfg.LockDir())
	}
}
