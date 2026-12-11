package main

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"os"
	"path/filepath"
	"runtime"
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

func TestTidyUndoMixedRunByArea(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("uses the Windows no-overwrite move")
	}
	args := os.Args
	t.Cleanup(func() { os.Args = args })
	cfg := config.Default()
	cfg.ProdStateDir = filepath.Join(t.TempDir(), "state")
	cfg.UseCanary()
	parent := t.TempDir()
	cfg.Desktop.Dir = filepath.Join(parent, "Desktop")
	cfg.Tidy.Dir = filepath.Join(parent, "Downloads")
	ctx := context.Background()
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.StartRun(ctx, "mixed", "manual"); err != nil {
		t.Fatal(err)
	}
	for _, root := range []string{cfg.Tidy.Dir, cfg.Desktop.Dir} {
		dir := filepath.Join(root, "documents")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		src, dst := filepath.Join(root, "test.pdf"), filepath.Join(dir, "test.pdf")
		if err := os.WriteFile(dst, []byte("pages"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := st.RecordAreaMove(ctx, filepath.Base(root), "mixed", src, dst, 0); err != nil {
			t.Fatal(err)
		}
	}
	os.Args = []string{"ghost", "tidy", "undo", "--run", "mixed", "--area", "Desktop"}
	if rc := cmdTidy(ctx, cfg); rc != exitOK {
		t.Fatal(rc)
	}
	if _, err := os.Stat(filepath.Join(cfg.Tidy.Dir, "test.pdf")); !os.IsNotExist(err) {
		t.Fatal("Downloads changed")
	}
	if b, err := os.ReadFile(filepath.Join(cfg.Desktop.Dir, "test.pdf")); err != nil || string(b) != "pages" {
		t.Fatal(err)
	}
	ms, err := st.MovesToUndo(ctx, "mixed")
	if err != nil || len(ms) != 1 || ms[0].Area != "Downloads" {
		t.Fatal(ms, err)
	}
}
