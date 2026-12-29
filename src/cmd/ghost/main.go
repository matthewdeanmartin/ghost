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
	"cmp"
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

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/fixture"
	"github.com/matthewdeanmartin/ghost/internal/ghost"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/planner"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"github.com/matthewdeanmartin/ghost/internal/resident"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/runlog"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/vault"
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

  ghost curate --pile cards.json           read-only filing proposal from supplied evidence
  ghost harnessbench curation [--prompt NAME] [--case NAME] [--repeat N] [--model NAME] [--temperature T]
  ghost harnessbench tone [--suite reflection|reflection-v1|reflection-v2|workers|workers-v1|lab|memory] [--case NAME] [--repeat N]
  ghost harnessbench model_gpu [--case NAME] [--repeat N]
  ghost identity reboot --why TEXT [--prod]   archive this ghost and start a new one
  ghost harnessbench identity [--arms LIST] [--seeds LIST] [--days N] [--hosted MODEL --budget USD]
  ghost tidy undo --run RUN_ID [--area Desktop|Downloads] [--prod]
  ghost photos <import|pending|caption|preview|curate|status|undo> --prod  manage Pictures and its Immich copies
  ghost photos review --prod --vision qwen --limit 20  suggest local albums without Immich
  ghost photos reviews --prod           list recent private review records
  ghost photos file-reviewed --prod --item ID --folder ALBUM   file one reviewed image
  ghost photos curation-enabled --prod    print whether photo curation is on
  ghost books [--prod]        review the free reading shelf if due (default: canary mailbox)
  ghost recover-self --repository DIR [--key FILE] --snapshot ID --out NEW_DIR
  ghost run [--once] [--prod] [--early]  one wake-up. --once is manual (all tiers) and CANARY unless --prod.
                             --early: do not wait for the day (tidy, quiet jobs, backup push, reckoning).
                             --reckon also writes the weekly digest and letter now.
  ghost changed [--since 7d]  what is different since then, from the ghost's own record
  ghost hub [status|sync]  cases and pen pal letters shared with an agent outside the house. Off until hub.json exists.
  ghost caretaker [status|hire [--yearly 5]|dismiss|case|charter]  the hosted caretaker.
                             "case" prints everything it would be told, and sends nothing.
  ghost caretaker interview <run|judge|score>  other models answer the same days; you pick, blind
  ghost space [path]        where the space went: a bounded scan (default C:\)
  ghost probe <sensor>      run one sensor, print JSON, store nothing
  ghost probe --all         run every sensor, print JSON, store nothing
  ghost doctor              check everything a run depends on
  ghost letters [--last N]  recent letters from the store
  ghost fixtures <list|record NAME|scrub NAME|show NAME>
  ghost runbook check        validate the runbook and print the action allowlist
  ghost serve [--canary]     admin site on 127.0.0.1 (https://ghost.local/ once ghost tls is done)
  ghost tls                  certificate status, and how to make one
  ghost schedule <install|status|remove|xml>   the wake-up, admin-site and model-server tasks
  ghost signal report        is the alerting any good? (not ghostbench)
  ghost signal label ID yes|no   label a finding as worth sending, or noise

Config: config.json (committed) + config.local.json (gitignored).
Env:    GHOST_RECIPIENT, GHOST_DISPLAY_NAME, GHOST_STATE, GHOST_MODEL_URL
`)
}

func run() int {
	if len(os.Args) < 2 {
		usage()
		return exitConfig
	}
	if os.Args[1] == "recover-self" {
		return recoverSelf(os.Args[2:])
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

	if code, handled := platformCommand(ctx, cfg, os.Args[1:]); handled {
		return code
	}

	switch os.Args[1] {
	case "harnessbench", "curate":
		args := os.Args[2:]
		bench := os.Args[1] == "harnessbench"
		if bench {
			if len(args) > 0 && args[0] == "tone" {
				if err := cmdTone(ctx, cfg, args[1:]); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return exitFailed
				}
				return exitOK
			}
			if len(args) > 0 && args[0] == "identity" {
				if err := cmdIdentityBench(ctx, cfg, args[1:]); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return exitFailed
				}
				return exitOK
			}
			if len(args) > 0 && args[0] == "model_gpu" {
				if err := cmdGPUBench(ctx, cfg, args[1:]); err != nil {
					fmt.Fprintln(os.Stderr, err)
					return exitFailed
				}
				return exitOK
			}
			if len(args) == 0 || args[0] != "curation" {
				usage()
				return exitConfig
			}
			args = args[1:]
		}
		if err := cmdCuration(ctx, cfg, bench, args); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		return exitOK
	case "books":
		fs := flag.NewFlagSet("books", flag.ContinueOnError)
		prod := fs.Bool("prod", false, "deliver to the recipient's Ghost mailbox")
		if err := fs.Parse(os.Args[2:]); err != nil || fs.NArg() != 0 {
			return exitConfig
		}
		if !*prod {
			cfg.UseCanary()
		}
		lock, err := runlock.Acquire(cfg.LockDir())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		defer lock.Release()
		g, cleanup, err := build(cfg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitConfig
		}
		defer cleanup()
		ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		if err := routeText(ctx, g); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		note, err := g.ManualBooks(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		fmt.Println(note)
		return exitOK
	case "changed":
		return cmdChanged(ctx, cfg)
	case "caretaker":
		return cmdCaretaker(ctx, cfg)
	case "hub":
		return cmdHub(ctx, cfg)
	case "identity":
		return cmdIdentity(ctx, cfg)
	case "photos":
		return cmdPhotos(ctx, cfg)
	case "tidy":
		return cmdTidy(ctx, cfg)
	case "run":
		return cmdRun(ctx, cfg)
	case "space":
		return cmdSpace(ctx)
	case "probe":
		configureSensors(cfg, nil)
		return cmdProbe(ctx, cfg)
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
	case "tls":
		return cmdTLS(cfg)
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

func immichRunBudget(ordinary time.Duration, pending []store.Proposal, now time.Time) time.Duration {
	for _, p := range pending {
		expires, err := time.Parse(time.RFC3339, p.ExpiresAt)
		if err == nil && expires.After(now) {
			return max(ordinary, 30*time.Minute)
		}
	}
	return ordinary
}

func cmdRun(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	opportunity := fs.Bool("opportunity", false, "coalesce adjacent calendar and logon triggers")
	once := fs.Bool("once", false, "manual run: all tiers, trigger=manual")
	fixName := fs.String("fixtures", "", "replay a recorded fixture instead of reading the machine")
	timeout := fs.Duration("timeout", 10*time.Minute, "hard ceiling on one run (30m by default for an approved Immich start)")
	prod := fs.Bool("prod", false, "production: the real record, the real diary, real mail")
	canary := fs.Bool("canary", false, "canary: a separate avatar in its own state dir")
	reckon := fs.Bool("reckon", false, "also do the weekly reckoning now, due or not")
	early := fs.Bool("early", false, "don't wait for the day: run the daily tidy, quiet jobs and backup push, and the weekly reckoning, now (declines and cooldowns still hold)")
	fs.Parse(os.Args[2:])

	// WHICH GHOST IS THIS? Decided before anything is opened.
	//
	// The operator's rule: development runs are canary unless asked otherwise.
	// Before S13 every agent smoke run (`ghost run --once`) wrote into the real
	// record and diary and could mail the operator. The scheduled task is
	// production. A fixture replay is ALWAYS canary -- a replay recorded into
	// the production record is a fabricated observation.
	realm, err := chooseRealm(*once, *prod, *canary, *fixName != "", cfg.IsCanary())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitConfig
	}
	if realm == config.RealmCanary && !cfg.IsCanary() {
		cfg.UseCanary()
	}
	if cfg.IsCanary() {
		if err := ensureCanary(cfg); err != nil {
			fmt.Fprintln(os.Stderr, "canary:", err)
			return exitConfig
		}
		fmt.Printf("CANARY run: state in %s (production untouched)\n", cfg.StateDir)
	}

	began := time.Now()

	// Battery policy BEFORE taking the lock: declining to observe should not
	// make a concurrent run look blocked.
	if ok, why := batteryGate(ctx, cfg); !ok {
		fmt.Println(why)
		return exitOK
	}

	// One lock for the machine, not per realm: one GPU, one resident model.
	lock, err := runlock.Acquire(cfg.LockDir())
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
	if *early {
		g.Early = true
		*reckon = true
		fmt.Println("EARLY: daily and weekly pacing ignored for this run")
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
	// The real first Immich start took 18 minutes to pull its three images.
	// Only that approved action gets extra time. Explicit --timeout wins.
	explicitTimeout := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "timeout" {
			explicitTimeout = true
		}
	})
	budget := *timeout
	if !explicitTimeout && !g.IsSimulated() && cfg.Immich.Dir != "" {
		pending, e := g.Store.ApprovedToDo(ctx, "restart_immich")
		if e != nil {
			fmt.Fprintln(os.Stderr, "Immich approval lookup:", e)
		}
		budget = immichRunBudget(budget, pending, began)
	}
	ctx, cancelRun := context.WithDeadline(ctx, began.Add(budget))
	defer cancelRun()
	if err := g.Store.RecoverJobs(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	if !g.IsSimulated() {
		if err := g.DrainMail(ctx); err != nil {
			fmt.Fprintln(os.Stderr, "outbox:", err)
			return exitFailed
		}
	}
	if *opportunity && trigger == "schedule" {
		last, state, e := g.Store.LastScheduled(ctx)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			return exitFailed
		}
		if (planner.Plan{Now: began}).Duplicate(last, state, time.Duration(cfg.Schedule.EveryHours)*time.Hour) {
			fmt.Println("already observed this interval")
			return exitOK
		}
	}
	g.Weekly = !g.IsSimulated() && (*reckon || (trigger == "schedule" && g.ReckoningDue()))
	g.Scheduled = trigger == "schedule"
	if !g.IsSimulated() {
		if err := routeText(ctx, g); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitFailed
		}
		if g.Model.Cloud == nil {
			resident.Prepare(ctx, cfg, g.Model)
		}
	}
	out, err := g.Run(ctx, trigger)

	fmt.Printf("run %s: %d readings, %d findings, %d letters",
		out.RunID, out.Readings, out.Findings, out.Letters)
	if out.Ruled > 0 {
		fmt.Printf(" (%d by rule, no model)", out.Ruled)
	}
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

func cmdProbe(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("probe", flag.ExitOnError)
	all := fs.Bool("all", false, "every registered sensor")
	fs.Parse(os.Args[2:])

	var list []sensor.Sensor
	switch {
	case *all:
		for _, s := range sensor.All() {
			if cfg.UsesSensor(s.Name()) {
				list = append(list, s)
			}
		}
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
	cert, key := tlsFiles(cfg)
	g := &ghost.Ghost{
		AdminURL:   cmp.Or(cfg.Site.URL, defaultSiteURL(cfg.IsCanary(), tlsHost(cfg, fileExists(cert) && fileExists(key)))),
		ObserveGPU: sensor.ObserveGPU,
		Cfg:        cfg, Store: st, Model: mc, Book: book,
		Mail:   newMaildir(cfg),
		Source: sensor.Live(),
		Log:    lg.Logf,
		Diary:  &diary.Diary{Path: cfg.DiaryPath()},
	}
	if g.Hub, err = hub.Load(cfg.StateDir); err != nil {
		lg.Logf("hub: %v", err) // a bad file must not stop a wake-up
	}
	if !cfg.ManagedModel() {
		g.ObserveGPU = nil
	}
	g.QuietForRun = func(ctx context.Context) *quiet.Registry { return buildQuiet(ctx, g, cfg, st) }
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
	if cfg.Realm == config.RealmProd && vault.Open(cfg.StateDir).Enrolled() {
		sensor.Register(sensor.IdentityBackup{State: cfg.StateDir})
	}
	sensor.Register(sensor.Process{})
	sensor.Register(sensor.Browser{
		Enabled:      cfg.Quiet.Browser.Enabled,
		ProfileDir:   cfg.Quiet.Browser.ProfileDir,
		WindowDays:   cfg.Quiet.Browser.WindowDays,
		BaselineDays: cfg.Quiet.Browser.BaselineDays,
		TopN:         cfg.Quiet.Browser.TopN,
	})
	s := sensor.Settings{
		ModelBaseURL:   cfg.Model.BaseURL,
		CalibreEnabled: cfg.Books.Enabled,
		ImmichDir:      cfg.Immich.Dir, ImmichURL: cfg.Immich.URL, CheckImmichReleases: cfg.Immich.CheckReleases, RunDir: cfg.RunDir(),
		IgnoreVolumes:  cfg.Known.IgnoreVolumes,
		DiskWarnFreeGB: cfg.Thresholds.DiskWarnFreeGB,
		DiskCritFreeGB: cfg.Thresholds.DiskCriticalFreeGB,
		DiskFillDays:   cfg.Thresholds.DiskFillDays,
		DiskJumpGB:     cfg.Thresholds.DiskJumpGB,
	}
	s.Home, _ = os.UserHomeDir()
	if st != nil {
		s.DiskHistory = diskHistory(st)
		s.PeakFreeGB = st.PeakFreeGB
		s.CPUHistory = func(ctx context.Context) ([]sensor.DockerCPUPayload, error) {
			rows, err := st.PayloadsSince(ctx, "docker_cpu", 15, 2000)
			if err != nil {
				return nil, err
			}
			var history []sensor.DockerCPUPayload
			for _, row := range rows {
				var p sensor.DockerCPUPayload
				if err := json.Unmarshal(row.Payload, &p); err != nil {
					return nil, err
				}
				history = append(history, p)
			}
			return history, nil
		}
		s.DiskUsageLast = func(ctx context.Context) (*sensor.DiskUsagePayload, error) {
			raw, err := st.LatestSpaceScans(ctx)
			if err != nil {
				return nil, err
			}
			var p sensor.DiskUsagePayload
			return &p, json.Unmarshal(raw, &p)
		}
		s.Harness = &sensor.HarnessSettings{
			DBPath:        cfg.DBPath(),
			Logs:          sensor.HarnessLogs(cfg.RunDir(), cfg.LockDir()),
			SitePorts:     []int{portProdTLS, portProdHTTP},
			EveryHours:    cfg.Schedule.EveryHours,
			SkipModelTask: !cfg.ManagedModel(),
			ScheduleLate: func(ctx context.Context) bool {
				return !cfg.IsCanary() && st.ScheduleLate(ctx, time.Now(), cfg.Schedule.EveryHours)
			},
			QuickCheck:    st.QuickCheck,
			LastScheduled: st.LastScheduled,
		}
	}
	sensor.Configure(s)
	platformSensors(cfg)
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

// buildQuiet assembles the quiet-time jobs.
//
// Returns nil when nothing is enabled, so the calm path skips the whole block
// rather than iterating an empty registry -- and so that a machine with none
// of this configured behaves exactly as it did before the feature existed.
func buildQuiet(ctx context.Context, g *ghost.Ghost, cfg *config.Config, st *store.Store) *quiet.Registry {
	var jobs []quiet.Job

	if cfg.Quiet.Suggest.Enabled || cfg.Quiet.Idea.Enabled {
		hosts, seen := lastQuietInputs(st)
		if cfg.Quiet.Suggest.Enabled {
			cat, err := quiet.LoadCatalogue(cfg.CataloguePath())
			if err != nil {
				// A missing or malformed catalogue disables suggestions rather
				// than failing the run. The catalogue is an enhancement; fault
				// detection is the job, and it must not depend on this file
				// parsing.
				cfg.Quiet.Suggest.Enabled = false
			} else {
				// THE TWO INPUTS COME FROM THE LAST RUN'S STORED READINGS, not
				// from reading the machine again. The sensors already captured
				// them, the payloads are already scrubbed, and re-reading would
				// mean a 20 MB SQLite copy on every calm run for data that is
				// minutes old.
				declined := map[string]bool{}
				for _, candidate := range cat {
					isDeclined, err := st.Declined(ctx, "catalogue", candidate.ID)
					if err != nil || isDeclined {
						declined[candidate.ID] = true
					}
				}
				jobs = append(jobs, quiet.Suggest{
					Enabled:          true,
					Catalogue:        cat,
					NewHosts:         hosts,
					Seen:             seen,
					AlreadySuggested: lastSuggestedAt(st), Declined: declined,
					Cooldown: time.Duration(cfg.Quiet.Suggest.CooldownDays) *
						24 * time.Hour,
				})
			}
		}

		if cfg.Quiet.Idea.Enabled {
			jobs = append(jobs, quiet.IdeaJob{Seen: seen, NewHosts: hosts, LabDir: cfg.LabDir, Ask: g.AskIdea,
				Declined: func(ctx context.Context, title string) (bool, error) { return st.Declined(ctx, "idea", title) }})
		}
	}
	if len(jobs) == 0 {
		return nil
	}
	r := quiet.NewRegistry(jobs...)
	if cfg.Quiet.MaxJobsPerRun > 0 {
		r.MaxPerRun = cfg.Quiet.MaxJobsPerRun
	}
	return r
}

// lastQuietInputs reads the newest browser and process payloads from the store.
//
// Failures are silent and return empty, which makes every candidate with a
// precondition ineligible -- so a missing input produces NO suggestions rather
// than suggestions based on nothing. That is the safe direction: a suggestion
// engine that fires when it cannot see the machine is worse than one that
// stays quiet.
func lastQuietInputs(st *store.Store) ([]string, map[string]int) {
	ctx := context.Background()
	hosts := []string{}
	seen := map[string]int{}

	if raw, err := st.LatestPayload(ctx, "browser_novelty"); err == nil {
		var p sensor.BrowserPayload
		if json.Unmarshal(raw, &p) == nil {
			for _, h := range p.NewHosts {
				hosts = append(hosts, h.Host)
			}
		}
	}
	if weekly, err := st.WeeklyProcesses(ctx); err == nil {
		seen = weekly
	}
	return hosts, seen
}

// lastSuggestedAt powers the cooldown.
//
// Without this every calm day re-suggests the same thing, which is nagging --
// the failure mode that gets a tool muted, after which none of its suggestions
// are read at all.
func lastSuggestedAt(st *store.Store) map[string]time.Time {
	out, err := st.SuggestedAt(context.Background())
	if err != nil {
		// An empty map means no cooldown, so a storage failure makes the ghost
		// MORE talkative. Acceptable: the alternative is suppressing every
		// suggestion on a storage hiccup, and a repeat is a smaller harm than
		// silence that looks like a working feature.
		return map[string]time.Time{}
	}
	return out
}

// Called only for actual work, after replay and realm selection. Diagnostic
// commands and synthetic benchmarks never inherit production cloud consent.
func routeText(ctx context.Context, g *ghost.Ghost) error {
	policy, err := advisor.Policy(ctx, g.Cfg, g.Store)
	if err != nil {
		return fmt.Errorf("cannot load inference policy")
	}
	g.Cfg.Help = policy
	if policy.Mode == "cloud" {
		advisor.Attach(g.Model, g.Store, policy.Model, "waking")
		g.Cfg.Model.Name = g.Model.Model
		g.ObserveGPU = nil
	}
	return nil
}
