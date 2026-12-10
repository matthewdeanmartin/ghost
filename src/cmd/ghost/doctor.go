package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/mail"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/web"
)

func newMaildir(cfg *config.Config) *mail.Maildir { return mail.New(cfg.MaildirPath()) }

type check struct {
	name string
	ok   bool
	warn bool
	msg  string
}

// cmdDoctor is the first thing to run when something is wrong. Every failure
// mode the spine has is meant to have a line here -- especially the
// thinking-disabled smoke test, which is the difference between a model that
// looks stupid and a model that was never asked.
func cmdDoctor(ctx context.Context, cfg *config.Config, cfgDir string) int {
	var cs []check
	add := func(name string, ok bool, msg string) {
		cs = append(cs, check{name: name, ok: ok, msg: msg})
	}
	addWarn := func(name string, msg string) {
		cs = append(cs, check{name: name, warn: true, msg: msg})
	}

	add("config dir", true, cfgDir)
	if cfg.Owner == "" {
		add("owner address", false,
			"not set -- put `owner` in config.local.json or set GHOST_OWNER. "+
				"Never commit it: this repo is public.")
	} else {
		// Deliberately NOT printed. The address is private (CONTRIBUTING.md) and
		// doctor output gets pasted into bug reports.
		add("owner address", true, "set")
	}
	add("state dir", true, cfg.StateDir)

	// --- store
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		add("sqlite", false, err.Error())
	} else {
		defer st.Close()
		stats, serr := st.Stats(ctx)
		if serr != nil {
			add("sqlite", false, serr.Error())
		} else {
			add("sqlite", true, fmt.Sprintf("%s -- %d runs, %d readings, %d findings, %d letters",
				cfg.DBPath(), stats.Runs, stats.Readings, stats.Findings, stats.Letters))
			// A silently broken scheduler shows up here and nowhere else.
			if stats.HaveLastRun {
				age := time.Since(stats.LastRunAt)
				limit := 2 * time.Duration(cfg.Schedule.EveryHours) * time.Hour
				if age > limit {
					addWarn("last delivered run",
						fmt.Sprintf("%.1f hours ago, which is over twice the %dh cadence -- is the scheduled task still registered?",
							age.Hours(), cfg.Schedule.EveryHours))
				} else {
					add("last delivered run", true,
						fmt.Sprintf("%.1f hours ago", age.Hours()))
				}
			} else {
				addWarn("last delivered run", "never delivered -- run `ghost run --once`")
			}
		}
	}

	// --- maildir
	md := newMaildir(cfg)
	if err := md.Ensure(); err != nil {
		add("maildir", false, err.Error())
	} else {
		n := 0
		if ents, err := os.ReadDir(filepath.Join(md.Root, "new")); err == nil {
			n = len(ents)
		}
		add("maildir", true, fmt.Sprintf("%s (%d undelivered in new/)", md.Root, n))
		// Thunderbird fetches these over POP3 from the post office that
		// `ghost serve` runs (S46); the site must be up for mail to flow.
		pop := portProdPOP3
		if cfg.IsCanary() {
			pop = portCanaryPOP3
		}
		if c, err := net.DialTimeout("tcp", net.JoinHostPort(web.Loopback, strconv.Itoa(pop)), 2*time.Second); err == nil {
			c.Close()
			add("post office", true, fmt.Sprintf("POP3 answers on %s:%d", web.Loopback, pop))
		} else {
			addWarn("post office", fmt.Sprintf("POP3 not answering on %s:%d: is the admin site running? (%v)", web.Loopback, pop, err))
		}
	}

	// --- sensors
	configureSensors(cfg, nil)
	names := sensor.Names()
	add("sensors registered", len(names) > 0, fmt.Sprintf("%v", names))
	for _, s := range sensor.All() {
		r := s.Read(ctx)
		if r.OK {
			add("sensor "+s.Name(), true, "reads")
		} else {
			// A sensor needing elevation is EXPECTED, not broken: the ghost is
			// unelevated by charter and reports honestly instead of pretending.
			addWarn("sensor "+s.Name(), r.Err)
		}
	}

	// --- model
	mc := model.New(cfg.Model.BaseURL, cfg.Model.Name, cfg.Model.MaxTokens,
		cfg.Model.Temp, time.Duration(cfg.Model.TimeoutS)*time.Second)
	h := mc.SmokeTest(ctx)
	switch {
	case !h.Reachable:
		add("llama-server", false, fmt.Sprintf("%s unreachable: %s", cfg.Model.BaseURL, h.Err))
	case !h.ThinkingDisabled:
		// THE check. Reported as a hard failure because a run in this state
		// produces void findings that look like a stupid model.
		add("thinking disabled", false, h.Err)
	default:
		add("llama-server", true, cfg.Model.BaseURL+" replied "+shorten(h.Content, 20))
		// A SILENT MODEL SWAP is the failure this catches.
		//
		// The model stays resident across runs by design, so if someone
		// restarts llama-server with a different GGUF, every later run
		// succeeds and the findings sit in one table looking comparable to the
		// earlier ones. They are not. Config says what was intended; the
		// server says what is actually loaded. Trust the server.
		if loaded, lerr := mc.LoadedModel(ctx); lerr != nil {
			addWarn("resident model", "could not ask the server what is loaded: "+lerr.Error())
		} else if cfg.Model.Name != "" && !strings.Contains(loaded, cfg.Model.Name) {
			addWarn("resident model",
				fmt.Sprintf("server has %q loaded but config expects %q -- findings from before and after a swap are NOT comparable",
					loaded, cfg.Model.Name))
		} else {
			add("resident model", true, loaded+" (switch cost is why it stays loaded)")
		}
		// WHICH CARD. Objective evidence from the driver, not from the launch
		// flags: see sensor/modelgpu.go for why a pinned device index is not
		// proof. Decoded generically so doctor does not depend on the
		// Windows-only payload type.
		for _, s := range sensor.All() {
			if s.Name() != "model_gpu" {
				continue
			}
			r := s.Read(ctx)
			var g struct {
				GPU      string `json:"gpu"`
				Used     int    `json:"vram_used_mb"`
				Total    int    `json:"vram_total_mb"`
				Running  bool   `json:"server_running"`
				OnNVIDIA bool   `json:"on_nvidia"`
			}
			switch {
			case !r.OK:
				addWarn("model GPU", "no evidence which card the model is on: "+r.Err)
			case json.Unmarshal([]byte(r.PayloadJSON()), &g) != nil:
				addWarn("model GPU", "could not read the model_gpu reading")
			case !g.Running:
				addWarn("model GPU", "no llama-server process found")
			case !g.OnNVIDIA || r.Interesting:
				add("model GPU", false, fmt.Sprintf("llama-server is NOT on %s: it is on the display GPU or split across both", g.GPU))
			default:
				add("model GPU", true, fmt.Sprintf("llama-server is on %s (%d of %d MB in use)", g.GPU, g.Used, g.Total))
			}
		}
		add("thinking disabled", true, "no reasoning tokens -- scores are trustworthy")
	}

	// --- report
	fails, warns := 0, 0
	for _, c := range cs {
		switch {
		case c.warn:
			warns++
			fmt.Printf("  WARN  %-22s %s\n", c.name, c.msg)
		case c.ok:
			fmt.Printf("  ok    %-22s %s\n", c.name, c.msg)
		default:
			fails++
			fmt.Printf("  FAIL  %-22s %s\n", c.name, c.msg)
		}
	}
	fmt.Printf("\n%d ok, %d warnings, %d failures\n", len(cs)-fails-warns, warns, fails)
	if fails > 0 {
		return exitConfig
	}
	return exitOK
}

func shorten(s string, n int) string {
	if len(s) <= n {
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprintf("%q...", s[:n])
}
