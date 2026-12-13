//go:build !linux

package main

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/config"
)

func platformCommand(context.Context, *config.Config, []string) (int, bool) { return 0, false }
