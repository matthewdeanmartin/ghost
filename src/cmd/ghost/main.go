// Command ghost is the laptop's ghost: it wakes, looks around, and writes.
//
// Exit codes are part of the contract -- Windows Task Scheduler surfaces them
// as LastTaskResult, which is how a silently broken scheduled run gets noticed.
//
//	0  ok, or nothing to do (including "another run holds the lock")
//	1  partial: something was stored, something failed
//	2  failed before anything useful was stored
//	3  misconfiguration -- `ghost doctor` would have caught it
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/ghost"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/runlog"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

const (
	exitOK      = 0
	exitPartial = 1
	exitFailed  = 2
	exitConfig  = 3
)

func main() {
	os.Exit(run())
}

func usage() {
	fmt.Fprint(os.Stderr, `ghost -- the laptop's ghost

  ghost run [--once]        one wake-up. --once marks it manual (runs all tiers).
  ghost probe <sensor>      run one sensor, print JSON, store nothing
  ghost probe --all         run every sensor, print JSON, store nothing
  ghost doctor              check everything a run depends on
  ghost letters [--last N]  recent letters from the store
  ghost schedule <install|status|remove|xml>
  ghost fixtures <list|record NAME|scrub NAME|show NAME>
  ghost runbook check        validate the runbook and print the action allowlist
  ghost serve [--port N]     admin site on 127.0.0.1 (see and approve)
  ghost signal report        is the alerting any good? (not ghostbench)
  ghost signal label ID yes|no   label a finding as worth sending, or noise

Config: config.json (committed) + config.local.json (gitignored).
Env:    GHOST_OWNER, GHOST_STATE, GHOST_MODEL_URL
`)
}

func run() int {
	if len(os.Args) < 2 {
		usage()
		return exitConfig
	}
	// Ctrl-C must leave the store readable and the run row marked incomplete,
	// which the deferred EndRun in ghost.Run handles.
	// A RUN HAS A DEADLINE, because the run lock does not.
	//
	// The lock is an OS handle, released when the process dies -- which is the
	// right design, since it survives a crash. But a process that never dies
	// never releases it, and a wedged model call does not die. One stuck run
	// would mean the ghost silently never observes again, with every later
	// scheduled invocation printing "another ghost run is in progress" and
	// exiting 0. Nothing would look broken.
	//
	// So the run itself is bounded. The ceiling is generous: a slow run with
	// retries up the temperature ladder legitimately takes a couple of
	// minutes, and killing a working run is worse than a late letter.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfgDir := configDir()
	cfg, err := config.Load(cfgDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		return exitConfig
	}

	switch os.Args[1] {
	case "run":
		return cmdRun(ctx, cfg)
	case "probe":
		configureSensors(cfg, nil)
		return cmdProbe(ctx)
	case "doctor":
		return cmdDoctor(ctx, cfg, cfgDir)
	case "letters":
		return cmdLetters(ctx, cfg)
	case "schedule":
		return cmdSchedule(cfg)
	case "fixtures":
		return cmdFixtures(ctx, cfg)
	case "runbook":
		return cmdRunbook(cfg)
	case "signal":
		return cmdSignal(ctx, cfg)
	case "serve":
		return cmdServe(ctx, cfg)
	case "-h", "--help", "help":
		usage()
		return exitOK
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		return exitConfig
	}
}

// configDir looks beside the executable first so a scheduled task finds the
// config regardless of its working directory, which Task Scheduler does not
// set the way a shell would.
func configDir() string {
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		if _, err := os.Stat(filepath.Join(d, "config.json")); err == nil {
			return d
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func cmdRun(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	once := fs.Bool("once", false, "manual run: all tiers, trigger=manual")
	fixName := fs.String("fixtures", "", "replay a recorded fixture instead of reading the machine")
	timeout := fs.Duration("timeout", 10*time.Minute, "hard ceiling on one run")
	fs.Parse(os.Args[2:])

	// Bound the run. See the note on the deadline at the signal context: the
	// run lock releases on process death, so a process that never dies holds
	// it forever and every later scheduled run exits 0 saying "another ghost
	// run is in progress". Nothing would look broken while the ghost quietly
	// stopped observing.
	//
	// 10 minutes is deliberately generous -- a slow run with retries up the
	// temperature ladder takes a couple of minutes, and killing a working run
	// is worse than a late letter.
	ctx, cancelRun := context.WithTimeout(ctx, *timeout)
	defer cancelRun()

	// Battery policy BEFORE taking the lock: declining to observe should not
	// make a concurrent run look blocked.
	if ok, why := batteryGate(ctx, cfg); !ok {
		fmt.Println(why)
		return exitOK
	}

	lock, err := runlock.Acquire(cfg.RunDir())
	if errors.Is(err, runlock.ErrHeld) {
		// Not a failure. The scheduler overlapping itself is normal.
		fmt.Println("another ghost run is in progress; nothing to do")
		return exitOK
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "lock:", err)
		return exitFailed
	}
	defer lock.Release()

	g, cleanup, err := build(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	defer cleanup()

	trigger := "schedule"
	if *once {
		trigger = "manual"
		g.AllTiers = true
	}
	// THE ONLY DIFFERENCE between a simulated run and a real one: which Source
	// was constructed. Everything downstream is identical code -- model call,
	// grammar, validators, store, Maildir write. If a simulated run took a
	// different branch anywhere else, it would be testing the wrong program.
	if *fixName != "" {
		d, err := fixture.Load(filepath.Join(fixturesDir(cfg), *fixName))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitConfig
		}
		g.Source = fixture.NewSource(d)
		g.Simulated = d.Manifest
		// A replay serves the whole fixture regardless of how it was invoked:
		// the recording defines the sensor set, and filtering it by today's
		// schedule would replay a different observation than the one recorded.
		g.AllTiers = true
		trigger = "sim"
		fmt.Printf("REPLAYING fixture %q (%s)\n", d.Manifest.Name, d.Manifest.Source)
	}
	out, err := g.Run(ctx, trigger)
	fmt.Printf("run %s: %d readings, %d findings, %d letters",
		out.RunID, out.Readings, out.Findings, out.Letters)
	if out.Voids > 0 {
		fmt.Printf(", %d VOID", out.Voids)
	}
	if out.SensorFail > 0 {
		fmt.Printf(", %d sensor failures", out.SensorFail)
	}
	fmt.Printf(" [%s]\n", out.Status)

	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		if out.Voids > 0 {
			fmt.Fprintln(os.Stderr,
				"hint: VOID means the model spent its budget thinking and returned nothing.\n"+
					"      Start llama-server with --chat-template-kwargs '{\"enable_thinking\":false}'\n"+
					"      and confirm with `ghost doctor`.")
		}
		if out.Readings > 0 {
			return exitPartial
		}
		return exitFailed
	}
	if out.Status == "partial" {
		return exitPartial
	}
	return exitOK
}

func cmdProbe(ctx context.Context) int {
	fs := flag.NewFlagSet("probe", flag.ExitOnError)
	all := fs.Bool("all", false, "every registered sensor")
	fs.Parse(os.Args[2:])

	var list []sensor.Sensor
	switch {
	case *all:
		list = sensor.All()
	case fs.NArg() == 1:
		s, ok := sensor.Get(fs.Arg(0))
		if !ok {
			fmt.Fprintf(os.Stderr, "unknown sensor %q; have: %s\n",
				fs.Arg(0), strings.Join(sensor.Names(), ", "))
			return exitConfig
		}
		list = []sensor.Sensor{s}
	default:
		fmt.Fprintf(os.Stderr, "usage: ghost probe <sensor>|--all   (have: %s)\n",
			strings.Join(sensor.Names(), ", "))
		return exitConfig
	}
	bad := false
	for _, s := range list {
		r := s.Read(ctx)
		b, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(b))
		if !r.OK {
			bad = true
		}
	}
	if bad {
		return exitPartial
	}
	return exitOK
}

func cmdLetters(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("letters", flag.ExitOnError)
	last := fs.Int("last", 10, "how many")
	fs.Parse(os.Args[2:])

	st, err := store.Open(cfg.DBPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer st.Close()
	ls, err := st.RecentLetters(ctx, *last)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	if len(ls) == 0 {
		fmt.Println("no letters yet")
		return exitOK
	}
	for _, l := range ls {
		fmt.Printf("%s  %s\n    %s\n",
			l.CreatedAt.Local().Format("2006-01-02 15:04"), l.Subject, l.Path)
	}
	return exitOK
}

func build(cfg *config.Config) (*ghost.Ghost, func(), error) {
	st, err := store.Open(cfg.DBPath())
	if err != nil {
		return nil, nil, err
	}
	configureSensors(cfg, st)
	mc := model.New(cfg.Model.BaseURL, cfg.Model.Name, cfg.Model.MaxTokens,
		cfg.Model.Temp, time.Duration(cfg.Model.TimeoutS)*time.Second)
	lg, err := runlog.Open(cfg.RunDir(), true)
	if err != nil {
		st.Close()
		return nil, nil, err
	}
	book, err := runbook.Load(cfg.RunbookPath)
	if err != nil {
		// A bad runbook is a MISCONFIGURATION, not a reason to run blind: the
		// runbook is what keeps the model choosing from a list instead of
		// improvising. Fail loudly at startup.
		lg.Close()
		st.Close()
		return nil, nil, err
	}
	g := &ghost.Ghost{
		Cfg: cfg, Store: st, Model: mc, Book: book,
		Mail:   newMaildir(cfg),
		Source: sensor.Live(),
		Log:    lg.Logf,
	}
	return g, func() { lg.Close(); st.Close() }, nil
}

// configureSensors pushes operator settings into the sensor registry BEFORE
// anything reads. Sensors never pull from config (see sensor.Settings).
//
// EVERY entry point that reads a sensor must call this -- probe and doctor
// included. An earlier version configured only the run path, so `ghost probe
// disk` reported a volume the operator had declared dead, which is exactly the
// nagging this setting exists to stop.
func configureSensors(cfg *config.Config, st *store.Store) {
	// The browser sensor is registered ALWAYS and gated INTERNALLY by
	// Enabled, rather than registered conditionally. A conditionally-present
	// sensor makes a fixture unreplayable on a machine configured differently
	// -- which is exactly the class of bug that made a replay serve 4 of 16
	// sensors earlier today.
	sensor.Register(sensor.Process{})
	sensor.Register(sensor.Browser{
		Enabled:      cfg.Quiet.Browser.Enabled,
		ProfileDir:   cfg.Quiet.Browser.ProfileDir,
		WindowDays:   cfg.Quiet.Browser.WindowDays,
		BaselineDays: cfg.Quiet.Browser.BaselineDays,
		TopN:         cfg.Quiet.Browser.TopN,
	})
	s := sensor.Settings{
		IgnoreVolumes:   cfg.Known.IgnoreVolumes,
		DiskWarnFreePct: cfg.Thresholds.DiskWarnFreePct,
		DiskCritFreePct: cfg.Thresholds.DiskCriticalFreePct,
		LabDir:          cfg.LabDir,
	}
	if st != nil {
		s.DiskHistory = diskHistory(st)
	}
	sensor.Configure(s)
}

// diskHistory adapts the store to what the derived disk_growth sensor needs,
// so the sensor package never imports the store.
func diskHistory(st *store.Store) func(context.Context, int) ([]sensor.DiskSample, error) {
	return func(ctx context.Context, n int) ([]sensor.DiskSample, error) {
		rows, err := st.DiskHistory(ctx, n)
		if err != nil {
			return nil, err
		}
		out := make([]sensor.DiskSample, 0, len(rows))
		for _, r := range rows {
			out = append(out, sensor.DiskSample{At: r.At, UsedPct: r.UsedPct})
		}
		return out, nil
	}
}

// cmdRunbook validates the runbook and prints what the ghost may actually do.
//
// Worth running after any runbook edit: the ACTION ALLOWLIST is compiled in, so
// a runbook can name an action it is not permitted to use, and that must fail
// here rather than silently do nothing at 3am.
func cmdRunbook(cfg *config.Config) int {
	b, err := runbook.Load(cfg.RunbookPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	_ = b
	fmt.Println("runbook: valid")
	fmt.Println()
	fmt.Println("action allowlist -- the ghost's ENTIRE repertoire:")
	ids := runbook.ActionIDs()
	names := make([]string, 0, len(ids))
	for id := range ids {
		names = append(names, id)
	}
	sort.Strings(names)
	for _, id := range names {
		spec := ids[id]
		mayDo, whyNot := runbook.MayGhostPerform(id)
		mayAuto, _ := runbook.MayBeAutonomous(id)
		verdict := "PROPOSE ONLY"
		switch {
		case mayAuto:
			verdict = "autonomous"
		case mayDo:
			verdict = "ghost may do when approved"
		case spec.OperatorOnly:
			verdict = "OPERATOR ONLY, permanently"
		case !spec.Implemented:
			verdict = "not implemented yet"
		}
		fmt.Printf("  %-28s %-26s %s\n", id, verdict, spec.Summary)
		if !mayDo && whyNot != "" && spec.OperatorOnly {
			fmt.Printf("  %-28s   why: %s\n", "", whyNot)
		}
	}
	return exitOK
}
