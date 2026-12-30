package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/diary"
	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/ghost"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/planner"
	"github.com/matthewdeanmartin/ghost/internal/reflect"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/web"
)

// Fail closed before the Windows dispatcher, including repairs, mail and quiet jobs.
func platformCommand(ctx context.Context, c *config.Config, args []string) (int, bool) {
	code, err := linuxCommand(ctx, c, args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	return code, code != handOn
}

// handOn gives a command to the shared dispatcher. machine.full turns on the
// same waking and site the laptops have, for these commands and no others.
const handOn = -1

var fullCommands = []string{"serve --prod", "run --prod --opportunity", "run --prod --once", "run --prod --once --early",
	"caretaker", "caretaker hire", "caretaker dismiss", "caretaker case", "caretaker charter", "letters", "changed", "probe --all"}

func linuxCommand(ctx context.Context, c *config.Config, args []string) (int, error) {
	local := c.Profile() == "local"
	if (!local && c.Profile() != "go-only") || c.HasDocker() || !filepath.IsAbs(c.ProdStateDir) || c.Schedule.EveryHours <= 0 {
		return exitConfig, errors.New("Linux requires local or go-only, Docker checks off, absolute state and a positive schedule")
	}
	if local {
		u, err := url.Parse(c.Model.BaseURL)
		if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil || u.RequestURI() != "/" || u.Fragment != "" || !c.Reflection.Enabled {
			return exitConfig, errors.New("Linux local requires reflection and an HTTP model on 127.0.0.1 with an explicit port")
		}
	}
	// Require an explicit realm on both production entry points. Unqualified
	// runs and all diagnostic commands always use the canary.
	cmd := strings.Join(args, " ")
	if strings.Count(cmd, " ") != len(args)-1 {
		return exitConfig, errors.New("invalid arguments")
	}
	if cmd == "hub" || cmd == "hub status" || cmd == "hub sync" || (c.Machine.Full && slices.Contains(fullCommands, cmd)) {
		if !local || c.IsCanary() || c.Realm != config.RealmProd || c.StateDir != c.ProdStateDir {
			return exitConfig, errors.New("production requires the local profile and production state")
		}
		return handOn, nil
	}
	switch cmd {
	case "site password --prod", "serve --prod", "run --prod --opportunity", "cloud status --prod", "cloud on --prod", "cloud off --prod":
		if !local || c.IsCanary() || c.Realm != config.RealmProd || c.StateDir != c.ProdStateDir {
			return exitConfig, errors.New("production requires the local profile and production state")
		}
	case "doctor", "probe", "pulse", "serve --canary", "run --once", "run --once --canary", "run --canary --once", "run --canary --opportunity":
		c.UseCanary()
	default:
		return exitConfig, errors.New("Linux supports doctor, probe, pulse, run --once, serve --canary|--prod, run --canary|--prod --opportunity, cloud status|on|off --prod or hub status|sync")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return exitConfig, err
	}
	if cmd == "site password --prod" {
		return exitOK, newSitePassword()
	}
	if strings.HasPrefix(cmd, "cloud ") {
		return cloudLinux(ctx, c, args[1])
	}
	h := sensor.LinuxHost{Proc: "/proc", Hwmon: "/sys/class/hwmon", Home: home, State: c.StateDir}
	if cmd == "doctor" || cmd == "probe" {
		// Check the containing filesystem without creating canary state.
		for {
			_, e := os.Stat(h.State)
			if !os.IsNotExist(e) || filepath.Dir(h.State) == h.State {
				break
			}
			h.State = filepath.Dir(h.State)
		}
		samples, e := h.Sample(ctx)
		if e != nil {
			return exitFailed, e
		}
		fmt.Printf("%s · Linux canary · %s\n", c.Avatar(), c.Profile())
		code := exitOK
		for _, s := range samples {
			reason := "available"
			if s.Value == nil {
				reason = "no identified thermal source"
				if !s.Optional {
					reason = "required read failed"
					code = exitPartial
				}
			}
			fmt.Printf("%s requested=true available=%t selected=%t %s\n", s.Name, s.Value != nil, s.Value != nil, reason)
			if cmd == "probe" && s.Value != nil {
				data, err := json.Marshal(s.Value)
				if err != nil {
					return exitFailed, err
				}
				fmt.Println(string(data))
			}
		}
		for _, name := range sensor.Names() {
			fmt.Printf("%s requested=false available=false selected=false outside Linux canary\n", name)
		}
		return code, nil
	}
	if strings.HasPrefix(cmd, "serve ") || cmd == "pulse" {
		st, e := store.Open(c.DBPath())
		if e != nil {
			return exitFailed, e
		}
		defer st.Close()
		if cmd == "pulse" {
			now := time.Now()
			if e = st.Pulse(ctx, now, true); e != nil {
				return exitFailed, e
			}
			if st.ScheduleLate(ctx, now, c.Schedule.EveryHours) {
				return exitPartial, errors.New("two eligible intervals passed without a scheduled observation")
			}
			return exitOK, nil
		}
		srv, e := web.New(st, c, nil)
		if e != nil {
			return exitFailed, e
		}
		info, options := observationSite(c, os.Getenv("GHOST_TLS_HOST"))
		srv.Serve = info
		fmt.Println("Read-only Linux", c.Realm, srv.Serve.URL)
		if e = srv.Listen(ctx, options); e != nil {
			return exitFailed, e
		}
		return exitOK, nil
	}
	limit := 30 * time.Second
	if local {
		limit = 15 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return observeLinux(ctx, c, h, strings.HasSuffix(cmd, " --opportunity"))
}

// Read-only sites run without privileges. Both realms share the certificate.
// An explicit HTTPS request must fail if the pair is missing.
func observationSite(c *config.Config, host string) (web.ServeInfo, web.Options) {
	port, other := portProdHTTP, portCanaryHTTP
	options := web.Options{SameUser: true, ObservationOnly: true}
	if host != "" {
		port, other = 8443, 8444
		options.CertFile, options.KeyFile = tlsFiles(c)
	}
	if c.IsCanary() {
		port, other = other, port
	}
	options.Port = port
	info := web.ServeInfo{URL: siteURL(host, port), TLS: host != "", SameUser: true, PostOffice: "disabled"}
	if c.Profile() == "local" && !c.Machine.Full {
		info.OtherURL = siteURL(host, other)
	}
	return info, options
}

// cloudLinux is where the operator allows hosted reflection. The Linux site is
// read-only, so this choice needs a command. The yearly limit still applies.
func cloudLinux(ctx context.Context, c *config.Config, verb string) (int, error) {
	st, err := store.Open(c.DBPath())
	if err != nil {
		return exitFailed, err
	}
	defer st.Close()
	if verb != "status" {
		mode := map[string]string{"on": "cloud", "off": "local"}[verb]
		if err := st.SetCloudPolicy(ctx, mode, "luna"); err != nil {
			return exitFailed, err
		}
	}
	p, err := advisor.Policy(ctx, c, st)
	if err != nil {
		return exitFailed, err
	}
	e, err := st.Expenses(ctx, time.Now())
	if err != nil {
		return exitFailed, err
	}
	fmt.Printf("reflection %s\nkey        saved=%t\nspent      $%.4f of $%.2f in the last year, %d hosted calls\n", p.Mode, advisor.Ready(), e.Year, e.Cap, e.Calls)
	return exitOK, nil
}

func observeLinux(ctx context.Context, c *config.Config, h sensor.LinuxHost, scheduled bool) (int, error) {
	lockDir := c.RunDir()
	if c.Profile() == "local" {
		// A sibling directory keeps canary runs out of production state.
		lockDir = c.ProdStateDir + "-model-lock"
	}
	lock, e := runlock.Acquire(lockDir)
	if errors.Is(e, runlock.ErrHeld) {
		if c.Profile() == "local" {
			return exitFailed, e
		}
		fmt.Println("another canary is observing")
		return exitOK, nil
	}
	if e != nil {
		return exitFailed, e
	}
	defer lock.Release()
	st, e := store.Open(c.DBPath())
	if e != nil {
		return exitFailed, e
	}
	defer st.Close()
	if e = st.RecoverJobs(ctx); e != nil {
		return exitFailed, e
	}
	p := planner.Plan{Now: time.Now()}
	trigger := "manual"
	if scheduled {
		trigger = "schedule"
		last, status, e := st.LastScheduled(ctx)
		if e != nil {
			return exitFailed, e
		}
		if status == "ok" && p.Duplicate(last, status, time.Duration(c.Schedule.EveryHours)*time.Hour) {
			fmt.Println("already sampled this opportunity")
			return exitOK, nil
		}
	}
	var nonce [8]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return exitFailed, e
	}
	id := fmt.Sprintf("%s-%x", p.Now.UTC().Format("20060102T150405"), nonce)
	if e = st.StartRun(ctx, id, trigger); e != nil {
		return exitFailed, e
	}
	finished := false
	defer func() {
		if !finished {
			_ = st.EndRun(context.Background(), id, "failed", "Linux observation interrupted")
		}
	}()
	samples, e := h.Sample(ctx)
	if e != nil {
		return exitFailed, e
	}
	outcome, code := "ok", exitOK
	g := ghost.Ghost{Cfg: c, Store: st, Log: func(format string, a ...any) { fmt.Printf(format+"\n", a...) }}
	if c.Profile() == "local" {
		if g.Hub, e = hub.Load(c.StateDir); e != nil {
			g.Log("hub: %v", e)
		}
	}
	facts := reflect.Facts{RunID: id, Worst: "info"}
	fmt.Println(c.Avatar(), "· Linux", c.Realm, trigger)
	for _, s := range samples {
		job := "sensor/" + s.Name
		// Optional means the host may lack an identifiable sensor. Save each
		// available temperature alongside the other readings from this run.
		if s.Optional && s.Value == nil {
			const reason = "no identified thermal source"
			if _, e = st.StartJob(ctx, id, job, id, "deferred", reason); e != nil {
				return exitFailed, e
			}
			fmt.Println(s.Name, reason)
			continue
		}
		attempt, e := st.StartJob(ctx, id, job, id, "running", "")
		if e != nil {
			return exitFailed, e
		}
		history, e := st.SensorReadings(ctx, s.Name, 1)
		if e != nil {
			return exitFailed, e
		}
		data, e := json.Marshal(s.Value)
		if e != nil {
			return exitFailed, e
		}
		row := store.Reading{RunID: id, Sensor: s.Name, TakenAt: time.Now(), OK: s.Value != nil, Payload: string(data)}
		if !row.OK {
			outcome, code = "partial", exitPartial
			row.Err = "required Linux measurement unavailable"
			facts.SensorFail++
		}
		key, e := st.Observe(ctx, attempt, row)
		if e != nil {
			return exitFailed, e
		}
		fmt.Println(s.Name, string(data), row.Err)
		facts.Readings++
		if row.OK {
			facts.Lines = append(facts.Lines, linuxFacts(s.Value)...)
		}
		severity, note := linuxVerdict(c, s.Value, history)
		// Missing paging history is inconclusive while memory is still low.
		mem, isMemory := s.Value.(sensor.LinuxMemory)
		measured := !isMemory || note != "" || mem.AvailableKiB*10 >= mem.TotalKiB
		if row.OK && measured && g.Hub != nil {
			g.ObservationCase(ctx, s.Name, severity, note)
		}
		if note != "" {
			facts.Findings++
			facts.Ruled++
			facts.Lines = append(facts.Lines, "Go rule ("+severity+"): "+note)
			if severity == "critical" || facts.Worst == "info" {
				facts.Worst = severity
			}
			fmt.Println(severity, note)
			_, e = st.InsertFinding(ctx, store.Finding{RunID: id, ReadingID: key, Sensor: s.Name, Body: note, Severity: severity, Model: "Go", Rule: "linux_resource"})
			if e != nil {
				return exitFailed, e
			}
		}
	}
	if g.Hub != nil {
		if e = keepMachine(ctx, st, &g, h, id); e != nil {
			return exitFailed, e
		}
	}
	summary := "Linux · Go observations"
	if c.Profile() == "local" {
		client := model.New(c.Model.BaseURL, c.Model.Name, c.Model.MaxTokens, c.Model.Temp, time.Duration(c.Model.TimeoutS)*time.Second)
		client.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		g.Model, g.Diary = client, &diary.Diary{Path: c.DiaryPath()}
		// Production only, and only after "cloud on". See advisor.Policy.
		if err := routeText(ctx, &g); err != nil {
			return exitFailed, err
		}
		facts.Quiet = facts.Readings - facts.SensorFail - facts.Findings
		by, err := g.RecordObservation(ctx, facts)
		if err != nil {
			return exitFailed, err
		}
		summary = "Linux · diary by " + by.Short()
		if g.NothingToWrite() {
			summary = "Linux · nothing to write about, saved a Go record"
		} else if by.Zero() {
			summary = "Linux · reflection unavailable, saved a Go record"
			outcome, code = "partial", exitPartial
		}
		fmt.Println(summary)
	}
	if e = st.EndRun(ctx, id, outcome, summary); e != nil {
		return exitFailed, e
	}
	finished = true
	return code, nil
}

// keepMachine stores what the hub's agent is told about this computer. It is kept
// out of the diary's facts: the ghost has no use for a list of services.
func keepMachine(ctx context.Context, st *store.Store, g *ghost.Ghost, h sensor.LinuxHost, id string) error {
	for _, s := range (sensor.House{Host: h}).Machine() {
		attempt, err := st.StartJob(ctx, id, "sensor/"+s.Name(), id, "running", "")
		if err != nil {
			return err
		}
		r := s.Read(ctx)
		if _, err := st.Observe(ctx, attempt, store.Reading{RunID: id, Sensor: r.Sensor, TakenAt: r.TakenAt, OK: r.OK, Err: r.Err, Payload: r.PayloadJSON()}); err != nil {
			return err
		}
		if p, ok := r.Payload.(sensor.SmartPayload); ok && p.Available {
			g.ObservationCase(ctx, r.Sensor, r.Severity, expert.Brief(r))
		}
	}
	return nil
}

func linuxVerdict(c *config.Config, value any, history []store.ReadingRow) (string, string) {
	switch v := value.(type) {
	case sensor.LinuxMemory:
		var prev sensor.LinuxMemory
		if len(history) == 0 || !history[0].OK || json.Unmarshal(history[0].Payload, &prev) != nil {
			return "", ""
		}
		low := func(m sensor.LinuxMemory) bool {
			return m.TotalKiB > 0 && m.AvailableKiB*10 < m.TotalKiB && m.SwapPages != nil && *m.SwapPages > 0
		}
		if low(prev) && low(v) {
			return "warning", "Available memory stayed below 10% with paging in both samples."
		}
		if low(prev) && v.AvailableKiB*10 >= v.TotalKiB {
			return "info", "Available memory recovered above the low threshold."
		}
	case []sensor.LinuxVolume:
		warn := ""
		for _, d := range v {
			gb := float64(d.AvailableBytes) / (1 << 30)
			if d.FreeInodes != nil && *d.FreeInodes == 0 {
				return "critical", d.Role + " has no free inodes."
			}
			if gb < c.Thresholds.DiskCriticalFreeGB {
				return "critical", d.Role + " is critically low on writable space."
			}
			if gb < c.Thresholds.DiskWarnFreeGB {
				warn = d.Role + " is low on writable space."
			}
		}
		if warn != "" {
			return "warning", warn
		}
	}
	return "", ""
}

// Supply measurements to the existing reflection table without raw system files.
func linuxFacts(value any) []string {
	var lines []string
	switch v := value.(type) {
	case sensor.LinuxCPU:
		lines = append(lines, fmt.Sprintf("CPU busy %.1f%% during the sample", v.BusyPercent))
	case sensor.LinuxMemory:
		lines = append(lines, fmt.Sprintf("Memory available %.1f of %.1f GiB", float64(v.AvailableKiB)/(1<<20), float64(v.TotalKiB)/(1<<20)))
	case []sensor.LinuxVolume:
		for _, d := range v {
			lines = append(lines, fmt.Sprintf("%s filesystem %.1f GiB free", d.Role, float64(d.AvailableBytes)/(1<<30)))
		}
	case map[string]float64:
		for label, temp := range v {
			lines = append(lines, fmt.Sprintf("Temperature %q %.1f °C", label, temp))
		}
		sort.Strings(lines)
	}
	return lines
}
