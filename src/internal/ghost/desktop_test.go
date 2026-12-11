package ghost

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/tidy"
)

func TestDesktopPreviewFileAndPutBack(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("real no-overwrite moves require Windows")
	}
	g, _ := dockerGhost(t)
	g.Cfg.StateDir = t.TempDir()
	root := filepath.Join(t.TempDir(), "Desktop")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	g.Cfg.Desktop.Dir, g.Cfg.Desktop.Mode = root, "auto"
	ctx := context.Background()
	now := time.Now()
	old := now.Add(-15 * 24 * time.Hour)
	for _, name := range []string{"alpha.pdf", "beta.pdf", "receipt.LNK", "invoice.URL", "fresh.pdf"} {
		p := filepath.Join(root, name)
		if err := os.WriteFile(p, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
		if name != "fresh.pdf" {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	check := func(days int, wantMove bool) {
		t.Helper()
		note, err := g.tidyDesktop(ctx, "r1", now.Add(time.Duration(days)*24*time.Hour))
		if err != nil || strings.Contains(note, "I filed") != wantMove {
			t.Fatal(days, note, err)
		}
	}
	check(0, false)
	check(0, false)
	review, err := tidy.ReadDesktopReview(g.Cfg.RunDir(), root)
	if err != nil || review.Previews != 1 || len(review.Proposed) != 2 || !review.PreviewAt.Equal(now) {
		t.Fatal(review, err)
	}
	check(1, false)
	if _, err := os.Stat(filepath.Join(root, "documents")); !os.IsNotExist(err) {
		t.Fatalf("preview created directory: %v", err)
	}
	g.Cfg.Realm = config.RealmCanary
	check(2, false)
	g.Cfg.Realm = config.RealmProd
	g.Cfg.Desktop.Mode = "preview"
	check(3, false)
	g.Cfg.Desktop.Mode = "auto"
	check(4, true)
	ms, err := g.Store.MovesToUndo(ctx, "r1")
	if err != nil || len(ms) != 2 {
		t.Fatalf("wanted two old PDFs: %+v, %v", ms, err)
	}
	for i, m := range ms {
		if m.Area != "Desktop" {
			t.Fatal(m)
		}
		if i == 0 { // Put one back in Explorer, one through the journal.
			if err := os.Rename(m.To, m.From); err != nil {
				t.Fatal(err)
			}
		} else if why := tidy.UndoArea("Desktop", root, m.From, m.To, func(from, to string) error { return g.Store.RecordAreaMove(ctx, "Desktop", "r1", from, to, m.ID) }); why != "" {
			t.Fatal(why)
		}
	}
	check(5, false)
	for _, name := range []string{"alpha.pdf", "beta.pdf", "receipt.LNK", "invoice.URL", "fresh.pdf"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || string(b) != name {
			t.Fatalf("%s: %s %v", name, b, err)
		}
	}
}
