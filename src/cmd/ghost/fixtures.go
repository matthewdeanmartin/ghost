package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// fixturesDir lives under $GHOST_STATE and is GITIGNORED by default.
//
// A recorded fixture comes off the real machine and can contain volume labels,
// SSIDs and user paths. It may only be committed after `ghost fixtures scrub`
// (CONTRIBUTING.md safety rule #6).
func fixturesDir(cfg *config.Config) string {
	// Production's dir in either realm: fixtures are recorded from the real
	// machine and replayed into the canary.
	return filepath.Join(cfg.ProdStateDir, "fixtures")
}

func cmdFixtures(ctx context.Context, cfg *config.Config) int {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr,
			"usage: ghost fixtures <list|record NAME|scrub NAME|show NAME>")
		return exitConfig
	}
	switch os.Args[2] {
	case "list":
		return fixturesList(cfg)
	case "record":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: ghost fixtures record NAME")
			return exitConfig
		}
		return fixturesRecord(ctx, cfg, os.Args[3])
	case "scrub":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: ghost fixtures scrub NAME")
			return exitConfig
		}
		return fixturesScrub(cfg, os.Args[3])
	case "show":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: ghost fixtures show NAME")
			return exitConfig
		}
		return fixturesShow(cfg, os.Args[3])
	default:
		fmt.Fprintf(os.Stderr, "unknown: %q\n", os.Args[2])
		return exitConfig
	}
}

func fixturesList(cfg *config.Config) int {
	ds, err := fixture.List(fixturesDir(cfg))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	if len(ds) == 0 {
		fmt.Printf("no fixtures in %s\n  record one with: ghost fixtures record quiet-machine\n",
			fixturesDir(cfg))
		return exitOK
	}
	fmt.Printf("%-28s %-12s %-10s %s\n", "name", "source", "scrubbed", "sensors")
	for _, d := range ds {
		m := d.Manifest
		scrub := "NO"
		if m.Scrubbed {
			scrub = "yes"
		}
		fmt.Printf("%-28s %-12s %-10s %d\n", m.Name, m.Source, scrub, len(m.Sensors))
		if m.Note != "" {
			fmt.Printf("  %s\n", m.Note)
		}
		for _, e := range m.Edits {
			fmt.Printf("  EDITED %s.%s: %v -> %v (%s)\n", e.Sensor, e.Path, e.From, e.To, e.Why)
		}
	}
	return exitOK
}

// fixturesRecord captures the live machine as a TRANSCRIPT.
//
// It records the full Reading, not just the payload, so a replay can tell a
// sensor that failed from one that read clean. The severity is NOT trusted on
// replay -- it is recomputed by the live classifier (see sensor.Revive) -- but
// keeping it makes a recorded fixture readable by a human.
func fixturesRecord(ctx context.Context, cfg *config.Config, name string) int {
	configureSensors(cfg, nil)
	payloads := map[string]json.RawMessage{}
	var failed []string
	for _, s := range sensor.All() {
		r := s.Read(ctx)
		b, err := json.Marshal(r)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  %s: %v\n", s.Name(), err)
			continue
		}
		payloads[s.Name()] = b
		if !r.OK {
			failed = append(failed, s.Name())
		}
	}
	m := fixture.Manifest{
		Name:   name,
		Source: fixture.SourceTranscript,
		Note:   "recorded from the live machine; UNSCRUBBED, do not commit",
	}
	dir, err := fixture.Write(fixturesDir(cfg), m, payloads)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	fmt.Printf("recorded %d sensors -> %s\n", len(payloads), dir)
	if len(failed) > 0 {
		fmt.Printf("  %d sensor(s) recorded as FAILED, which is itself worth replaying: %s\n",
			len(failed), strings.Join(failed, ", "))
	}
	fmt.Println("  NOT committable yet: run `ghost fixtures scrub " + name + "` first")
	return exitOK
}

// fixturesScrub removes operator traces so the fixture may be committed.
func fixturesScrub(cfg *config.Config, name string) int {
	dir := filepath.Join(fixturesDir(cfg), name)
	d, err := fixture.Load(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	allRemoved := map[string]bool{}
	for _, s := range d.Manifest.Sensors {
		raw, err := d.SensorJSON(s)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  %s: %v\n", s, err)
			continue
		}
		clean, removed, err := fixture.Scrub(raw)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  %s: %v\n", s, err)
			continue
		}
		var pretty any
		json.Unmarshal(clean, &pretty)
		out, _ := json.MarshalIndent(pretty, "", "  ")
		if err := os.WriteFile(filepath.Join(dir, s+".json"), append(out, '\n'), 0o600); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		for _, r := range removed {
			allRemoved[s+"."+r] = true
		}
	}
	m := d.Manifest
	m.Scrubbed = true
	m.Note = "scrubbed: operator traces removed; safe to commit"
	payloads := map[string]json.RawMessage{}
	for _, s := range m.Sensors {
		if raw, err := d.SensorJSON(s); err == nil {
			payloads[s] = raw
		}
	}
	if _, err := fixture.Write(fixturesDir(cfg), m, payloads); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	fmt.Printf("scrubbed %s\n", name)
	if len(allRemoved) == 0 {
		fmt.Println("  nothing needed removing")
	}
	for k := range allRemoved {
		fmt.Printf("  removed %s\n", k)
	}
	return exitOK
}

func fixturesShow(cfg *config.Config, name string) int {
	d, err := fixture.Load(filepath.Join(fixturesDir(cfg), name))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	b, _ := json.MarshalIndent(d.Manifest, "", "  ")
	fmt.Println(string(b))
	return exitOK
}
