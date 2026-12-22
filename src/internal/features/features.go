// Package features resolves operator switches against the current realm's
// database and the job prerequisites in config.
package features

import (
	"context"
	"fmt"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

const (
	Desktop   = "desktop"
	Downloads = "downloads"
	Photos    = "photos"

	// HostedSorting lets the caretaker see the names and excerpts of loose
	// files. It is a question of its own, because they leave the computer.
	HostedSorting = "hosted_sorting"
)

type Flag struct {
	ID          string `json:"id"`
	Enabled     bool   `json:"enabled"`
	Unavailable string `json:"unavailable"`
}

func definition(cfg *config.Config, id string) (available, initial bool, reason string, err error) {
	switch id {
	case Desktop:
		return cfg.Desktop.Dir != "", false, "Set desktop.dir in config.local.json to enable Desktop curation.", nil
	case Downloads:
		return cfg.Tidy.Dir != "", cfg.Tidy.Enabled, "Set tidy.dir in config.local.json to enable Downloads curation.", nil
	case Photos:
		if cfg.IsCanary() {
			return false, false, "Photo curation runs in production.", nil
		}
		return true, true, "", nil
	case HostedSorting:
		if cfg.IsCanary() {
			return false, false, "Photo curation runs in production.", nil
		}
		return true, false, "", nil
	default:
		return false, false, "", fmt.Errorf("unknown feature")
	}
}

func Read(ctx context.Context, st *store.Store, cfg *config.Config, id string) (Flag, error) {
	flag := Flag{ID: id}
	available, initial, reason, err := definition(cfg, id)
	if err != nil {
		return flag, err
	}
	if !available {
		flag.Unavailable = reason
		return flag, nil
	}
	flag.Enabled, err = st.FeatureEnabled(ctx, id, initial)
	return flag, err
}

func Set(ctx context.Context, st *store.Store, cfg *config.Config, id string, enabled bool) error {
	available, _, reason, err := definition(cfg, id)
	if err != nil {
		return err
	}
	if !available {
		return fmt.Errorf("%s", reason)
	}
	return st.SetFeatureEnabled(ctx, id, enabled)
}
