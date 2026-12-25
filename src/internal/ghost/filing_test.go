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
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/tidy"
)

func TestResidentFolderReview(t *testing.T) {
	if os.Getenv("GHOST_TEST_FILING") != "1" {
		t.Skip("set GHOST_TEST_FILING=1 for fictional folder previews on resident weights")
	}
	cfg, err := config.Load(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	lock, err := runlock.Acquire(cfg.LockDir())
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Release()
	var asked []string
	g, st := noteGhost(t, "", &asked)
	ctx := context.Background()
	g.Model = model.New(cfg.Model.BaseURL, cfg.Model.Name, 256, 0, 2*time.Minute)
	g.Cfg.Model.Name = cfg.Model.Name
	g.loaded = g.loadedModel(ctx)
	g.Cfg.Realm = config.RealmCanary
	g.currentRun = "fictional-folders"
	if err := st.StartRun(ctx, g.currentRun, "manual"); err != nil {
		t.Fatal(err)
	}
	for _, area := range []string{"Downloads", "Desktop"} {
		root := filepath.Join(t.TempDir(), area)
		if err := os.MkdirAll(filepath.Join(root, "Radio club"), 0700); err != nil {
			t.Fatal(err)
		}
		for name, body := range map[string]string{"notes.txt": "Radio club antenna tuning notes for our field day.", filepath.Join("Radio club", "Antenna log.txt"): "Field day antenna log."} {
			path := filepath.Join(root, name)
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
			old := time.Now().Add(-21 * 24 * time.Hour)
			if err := os.Chtimes(path, old, old); err != nil {
				t.Fatal(err)
			}
		}
		g.Cfg.Tidy.Enabled, g.Cfg.Tidy.Dir, g.Cfg.Desktop.Mode, g.Cfg.Desktop.Dir = true, root, "review", root
		if area == "Desktop" {
			if err := features.Set(ctx, st, g.Cfg, features.Desktop, true); err != nil {
				t.Fatal(err)
			}
		}
		note, err := g.reviewFolder(ctx, nil, g.currentRun, area)
		if err != nil {
			t.Fatal(err)
		}
		wakings, err := st.Wakings(ctx, 1)
		if err != nil || len(wakings) != 1 || wakings[0].Sensor != "curate_"+strings.ToLower(area) {
			t.Fatalf("missing live review for %s: %v %v", area, wakings, err)
		}
		if _, err := os.Stat(filepath.Join(root, "notes.txt")); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s read-only review, proposed a group: %t", area, note != "")
	}
}

func TestFolderReviewAndApproval(t *testing.T) {
	for _, area := range []string{"Downloads", "Desktop"} {
		t.Run(area, func(t *testing.T) {
			var asked []string
			g, st := noteGhost(t, "a.txt: \"Field notebook\"\nb.txt: leave here", &asked)
			ctx := context.Background()
			root := filepath.Join(t.TempDir(), area)
			folder := filepath.Join(root, "Field notebook")
			if err := os.MkdirAll(folder, 0700); err != nil {
				t.Fatal(err)
			}
			old := time.Now().Add(-21 * 24 * time.Hour)
			for name, body := range map[string]string{"a.txt": "Tern nesting survey", "b.txt": "Bus ticket", filepath.Join("Field notebook", "Heron census.txt"): "Tallies"} {
				path := filepath.Join(root, name)
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Chtimes(path, old, old); err != nil {
					t.Fatal(err)
				}
			}
			g.Cfg.Tidy.Enabled, g.Cfg.Tidy.Dir, g.Cfg.Tidy.MaxMoves = true, root, 5
			g.Cfg.Desktop.Mode, g.Cfg.Desktop.Dir = "review", root
			g.loaded, g.Cfg.Model.Name, g.currentRun = "fake-weights", "fake-weights", "fiction"
			if err := st.StartRun(ctx, g.currentRun, "manual"); err != nil {
				t.Fatal(err)
			}
			feature := strings.ToLower(area)
			if area == "Desktop" {
				if note, err := g.reviewFolder(ctx, nil, g.currentRun, area); note != "" || err != nil || len(asked) != 0 {
					t.Fatalf("Desktop should start off: review %q, prompts %d, error %v", note, len(asked), err)
				}
				if err := features.Set(ctx, st, g.Cfg, feature, true); err != nil {
					t.Fatal(err)
				}
			}
			note, err := g.reviewFolder(ctx, nil, g.currentRun, area)
			if err != nil || !strings.Contains(note, "Field notebook") || len(asked) != 1 || !strings.Contains(asked[0], "Heron census") || !strings.Contains(asked[0], "Tern nesting survey") {
				t.Fatalf("review %q, prompts %q, error %v", note, asked, err)
			}
			ps, err := st.ServiceProposals(ctx, filingAction)
			if err != nil || len(ps) != 1 {
				t.Fatalf("proposals %v: %v", ps, err)
			}
			g.applyFilings(ctx, g.currentRun)
			src, dst := filepath.Join(root, "a.txt"), filepath.Join(folder, "a.txt")
			if _, err := os.Stat(src); err != nil {
				t.Fatal(err)
			}
			p := ps[0]
			if err := st.Decide(ctx, p.ID, "approved", "", store.RationaleHash(p.Action, p.Params, p.Rationale)); err != nil {
				t.Fatal(err)
			}
			if err := features.Set(ctx, st, g.Cfg, feature, false); err != nil {
				t.Fatal(err)
			}
			g.applyFilings(ctx, g.currentRun)
			if _, err := os.Stat(src); err != nil {
				t.Fatal("paused approval moved a file:", err)
			}
			if err := features.Set(ctx, st, g.Cfg, feature, true); err != nil {
				t.Fatal(err)
			}
			g.applyFilings(ctx, g.currentRun)
			if runtime.GOOS != "windows" {
				if b, err := os.ReadFile(src); err != nil || string(b) != "Tern nesting survey" {
					t.Fatal("unsupported move changed source")
				}
				if _, err := os.Stat(dst); !os.IsNotExist(err) {
					t.Fatal("unsupported move created destination")
				}
				return
			}
			if b, err := os.ReadFile(dst); err != nil || string(b) != "Tern nesting survey" {
				t.Fatalf("approved file: %q %v", b, err)
			}
			moves, err := st.MovesToUndo(ctx, g.currentRun)
			if err != nil || len(moves) != 1 || moves[0].Area != area {
				t.Fatalf("missing %s journal entry: %+v %v", area, moves, err)
			}
			if why := tidy.UndoArea(area, root, src, dst, func(from, to string) error { return st.RecordAreaMove(ctx, area, g.currentRun, from, to, moves[0].ID) }); why != "" {
				t.Fatal(why)
			}
		})
	}
}
