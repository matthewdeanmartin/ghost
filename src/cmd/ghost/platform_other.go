//go:build !linux

package main

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/config"
)

func platformSensors(*config.Config)                                        {}
func watchHouse(context.Context, *config.Config)                            {}
func platformCommand(context.Context, *config.Config, []string) (int, bool) { return 0, false }
