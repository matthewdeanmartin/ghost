package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/photos"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// The private .env sits beside the repo config. Read only the key this job needs.
func photosKey() string {
	if key := os.Getenv("IMMICH_API_KEY"); key != "" {
		return key
	}
	f, err := os.Open(filepath.Join(configDir(), ".env"))
	if err != nil {
		return ""
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		name, value, found := strings.Cut(s.Text(), "=")
		if found && strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")) == "IMMICH_API_KEY" {
			return strings.Trim(strings.TrimSpace(value), "'\u0022")
		}
	}
	return ""
}

func cmdPhotos(ctx context.Context, cfg *config.Config) (code int) {
	if len(os.Args) < 3 {
		return exitConfig
	}
	fs := flag.NewFlagSet("photos", flag.ContinueOnError)
	prod := fs.Bool("prod", false, "operate on the signed-in user's Pictures and Immich")
	limit := fs.Int("limit", 40, "maximum images per caption or curation batch")
	vision := fs.String("vision", "qwen", "local review model: qwen or smol")
	item := fs.Int64("item", 0, "reviewed picture ID")
	folder := fs.String("folder", "", "operator-selected album")
	batch := fs.String("run", "", "curation batch to undo")
	if fs.Parse(os.Args[3:]) != nil || fs.NArg() != 0 || *limit < 1 {
		return exitConfig
	}
	if !*prod || cfg.IsCanary() {
		fmt.Fprintln(os.Stderr, "photos requires --prod for the real Pictures folder and Immich library")
		return exitConfig
	}
	activity := map[string]int{}
	op := os.Args[2]
	switch op {
	case "curation-enabled", "caption", "preview", "curate", "review", "file-reviewed":
		enabled, err := photoCurationEnabled(ctx, cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		if op == "curation-enabled" {
			fmt.Println(enabled)
			return exitOK
		}
		if !enabled {
			if op == "caption" {
				fmt.Println(0)
			} else {
				fmt.Println("Photo curation is off in Ghost Settings")
			}
			return exitOK
		}
	}
	switch op {
	case "import", "caption", "curate", "undo", "file-reviewed":
		defer func() {
			if code != exitOK {
				activity[op+" incomplete"]++
			} else {
				activity["checks"]++
			}
			st, err := store.Open(cfg.DBPath())
			if err == nil {
				defer st.Close()
				for label, count := range activity {
					if err = st.RecordActivity(context.WithoutCancel(ctx), "pictures", label, count); err != nil {
						break
					}
				}
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "photo activity record:", err)
			}
		}()
	}
	root, err := picturesFolder()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	lock, err := runlock.Acquire(filepath.Join(cfg.StateDir, "photos-lock"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer lock.Release()
	var key, endpoint string
	switch op {
	case "import", "pending", "caption", "preview", "curate":
		key, endpoint = photosKey(), cfg.Immich.URL
	}
	lib, err := photos.Open(root, cfg.StateDir, endpoint, key)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer lib.DB.Close()
	switch os.Args[2] {
	case "review", "reviews":
		enc := json.NewEncoder(os.Stdout)
		emit := func(r photos.Review) error { return enc.Encode(r) }
		if op == "review" {
			err = lib.ReviewLocal(ctx, *vision, *limit, emit)
		} else {
			err = lib.Reviews(ctx, *limit, emit)
		}
	case "file-reviewed":
		var id string
		id, err = lib.FileReviewed(ctx, *item, *folder)
		if err == nil {
			activity["filed"]++
			fmt.Printf("Filed one picture. Undo batch %s\n", id)
		}
	case "status":
		err = lib.Status(ctx, os.Stdout)
	case "import":
		publishTags, flagErr := photoCurationEnabled(ctx, cfg)
		if flagErr != nil {
			fmt.Fprintln(os.Stderr, "Skipping photo tags:", flagErr)
		}
		stats, e := lib.Import(ctx, publishTags && flagErr == nil)
		activity["imported"] = stats.Created
		activity["tagged"] = stats.Tagged
		err = e
		fmt.Printf("Immich: %d created, %d already present, %d in trash, %d tagged\n", stats.Created, stats.Existing, stats.Trashed, stats.Tagged)
	case "pending", "caption":
		var n int
		n, err = lib.Captions(ctx, *limit, os.Args[2] == "caption")
		activity["captioned"] = n
		fmt.Println(n)
	case "preview", "curate":
		var s photos.Curation
		s, err = lib.Curate(ctx, *limit, os.Args[2] == "preview")
		activity["filed"] = s.Moved
		activity["blocked"] = s.Blocked
		fmt.Printf("Batch %s: %d planned, %d moved, %d kept, %d collisions or refusals\n", s.Batch, s.Planned, s.Moved, s.Kept, s.Blocked)
	case "undo":
		var n int
		n, err = lib.Undo(ctx, *batch)
		activity["put back"] = n
		fmt.Printf("%d returned\n", n)
	default:
		err = errors.New("unknown photos operation")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	return exitOK
}

func photoCurationEnabled(ctx context.Context, cfg *config.Config) (bool, error) {
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return false, err
	}
	defer st.Close()
	flag, err := features.Read(ctx, st, cfg, features.Photos)
	return flag.Enabled, err
}
