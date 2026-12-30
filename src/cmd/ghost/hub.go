package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// cmdHub shows how the hub is doing, or calls it now.
func cmdHub(ctx context.Context, cfg *config.Config) int {
	verb := "status"
	if len(os.Args) > 2 {
		verb = os.Args[2]
	}
	if len(os.Args) > 3 || verb != "status" && verb != "sync" {
		fmt.Fprintln(os.Stderr, "usage: ghost hub [status | sync]")
		return exitConfig
	}
	h, err := hub.Load(cfg.StateDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	if h == nil {
		fmt.Printf("No hub. Cases stay on this computer.\nTo join one, see hub/README.md. It writes %s.\n", filepath.Join(cfg.StateDir, hub.File))
		return exitOK
	}
	g, cleanup, err := build(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	defer cleanup()
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	if verb == "sync" {
		if err := g.SyncHub(ctx, true); err != nil {
			return fail(err)
		}
	}
	state, err := g.Store.HubState(ctx)
	if err != nil {
		return fail(err)
	}
	cases, err := g.Store.OpenCases(ctx)
	if err != nil {
		return fail(err)
	}
	never := func(s string) string {
		if s == "" {
			return "never"
		}
		return s
	}
	fmt.Printf("this computer  %s\nlast call      %s\n%-14s %s\n", h.Machine, never(state.At), h.Agent+" read", never(state.AgentSeen))
	if state.Problem != "" {
		fmt.Println("problem       ", state.Problem)
	}
	who := map[string]string{store.ForAgent: h.Agent, store.ForPerson: "you", store.ForMachine: "this computer"}
	fmt.Printf("open cases     %d\n", len(cases))
	for _, c := range cases {
		fmt.Printf("  %d [%s] %s (%s, waiting on %s)\n", c.ID, c.Severity, c.Title, c.Status, who[c.WaitingOn])
	}
	p := g.Profile(ctx)
	fmt.Printf("\nWhat %s is told about this computer\n  %s\n", h.Agent, p.OS)
	for _, f := range p.Facts {
		value := f.Value
		if !f.Known {
			value = "not known, " + value
		}
		fmt.Printf("  %-6s %s: %s\n", f.Topic, f.What, value)
	}
	for _, s := range p.Services {
		fmt.Printf("  %s %s: %s %s\n", s.Kind, s.Name, s.State, strings.Join(s.Ports, ", "))
	}
	return exitOK
}
