package main

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"os"
	"path/filepath"
	"testing"
)

func TestTidyUndoRealmAndRetry(t *testing.T) {
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	cfg := config.Default()
	cfg.ProdStateDir = filepath.Join(t.TempDir(), "state")
	cfg.UseCanary()
	os.Args = []string{"ghost", "tidy", "undo", "--run", "some-run", "--prod"}
	if rc := cmdTidy(context.Background(), cfg); rc != exitConfig {
		t.Fatal("forced canary accepted --prod", rc)
	}
	os.Args = os.Args[:len(os.Args)-1]
	if rc := cmdTidy(context.Background(), cfg); rc != exitConfig {
		t.Fatal("unknown run reported success", rc)
	}
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.StartRun(context.Background(), "some-run", "manual"); err != nil {
		st.Close()
		t.Fatal(err)
	}
	st.Close()
	if rc := cmdTidy(context.Background(), cfg); rc != exitOK {
		t.Fatal("nothing left to undo", rc)
	}
}
