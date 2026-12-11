package tidy

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/quiet"
)

func TestDesktopPreviewAndExecutionCheckTheSameFiles(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Desktop")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	old := now.Add(-15 * 24 * time.Hour)
	for _, name := range []string{"a.pdf", "b.pdf", "receipt.URL", "invoice.LnK", "returned.pdf", "new.pdf"} {
		p := filepath.Join(root, name)
		put(t, p, name)
		if name != "new.pdf" {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	filed := map[string]bool{"returned.pdf": true}
	ms, err := DesktopPlan(context.Background(), root, now, filed)
	if err != nil || len(ms) != 2 {
		t.Fatal(ms, err)
	}
	if err := os.Chtimes(ms[0].From, now, now); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "documents")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	put(t, ms[1].To, "other")
	for _, name := range []string{"receipt.URL", "invoice.LnK", "returned.pdf"} {
		ms = append(ms, quiet.Move{From: filepath.Join(root, name), To: filepath.Join(target, name)})
	}
	results, err := FileDesktop(root, ms, now, filed, func(string, string) error { t.Fatal("unexpected move"); return nil })
	if err != nil || len(results) != 2 || results[0].Why != "changed too recently" || results[1].Why != occupied {
		t.Fatal(results, err)
	}
	if b := body(t, ms[1].To); b != "other" {
		t.Fatal(b)
	}
}
