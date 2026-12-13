package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/planner"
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
	return code, true
}

func linuxCommand(ctx context.Context, c *config.Config, args []string) (int, error) {
	if c.Profile() != "go-only" || c.HasDocker() || !filepath.IsAbs(c.ProdStateDir) || c.Schedule.EveryHours <= 0 {
		return exitConfig, errors.New("Linux requires an explicit go-only profile, Docker checks disabled, absolute state and a positive schedule")
	}
	// Match complete argv, including boundaries. No production entry point.
	cmd := strings.Join(args, " ")
	if strings.Count(cmd, " ") != len(args)-1 {
		return exitConfig, errors.New("invalid arguments")
	}
	switch cmd {
	case "doctor", "probe", "pulse", "serve --canary", "run --once", "run --once --canary", "run --canary --once", "run --canary --opportunity":
	default:
		return exitConfig, errors.New("Linux canary supports doctor, probe, pulse, serve --canary, run --once or run --canary --opportunity")
	}
	c.UseCanary()
	home, err := os.UserHomeDir()
	if err != nil {
		return exitConfig, err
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
		fmt.Printf("%s · Linux canary · go-only\n", c.Avatar())
		code := exitOK
		for _, s := range samples {
			reason := "available"
			if s.Value == nil {
				reason = "no labelled thermal source"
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
	if cmd == "serve --canary" || cmd == "pulse" {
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
		srv.Serve = web.ServeInfo{URL: siteURL(false, portCanaryHTTP), SameUser: true, PostOffice: "disabled"}
		fmt.Println("Read-only Linux canary", srv.Serve.URL)
		if e = srv.Listen(ctx, web.Options{Port: portCanaryHTTP, SameUser: true, ObservationOnly: true}); e != nil {
			return exitFailed, e
		}
		return exitOK, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return observeLinux(ctx, c, h, cmd == "run --canary --opportunity")
}

func observeLinux(ctx context.Context, c *config.Config, h sensor.LinuxHost, scheduled bool) (int, error) {
	lock, e := runlock.Acquire(c.RunDir())
	if errors.Is(e, runlock.ErrHeld) {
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
		p.Done, e = st.CompletedToday(ctx, p.Day())
		if e != nil {
			return exitFailed, e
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
	fmt.Println(c.Avatar(), "· Linux canary · Go ·", trigger)
	for _, s := range samples {
		job := "sensor/" + s.Name
		period := id
		if scheduled && s.Optional {
			period = p.Day()
		}
		reason := p.Observe(job, s.Optional, false, false, !scheduled)
		if s.Optional && s.Value == nil {
			reason = "no labelled thermal source"
		}
		if reason != "" {
			if _, e = st.StartJob(ctx, id, job, period, "deferred", reason); e != nil {
				return exitFailed, e
			}
			fmt.Println(s.Name, reason)
			continue
		}
		attempt, e := st.StartJob(ctx, id, job, period, "running", "")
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
		}
		key, e := st.Observe(ctx, attempt, row)
		if e != nil {
			return exitFailed, e
		}
		fmt.Println(s.Name, string(data), row.Err)
		severity, note := linuxVerdict(c, s.Value, history)
		if note != "" {
			fmt.Println(severity, note)
			_, e = st.InsertFinding(ctx, store.Finding{RunID: id, ReadingID: key, Sensor: s.Name, Body: note, Severity: severity, Model: "Go", Rule: "linux_resource"})
			if e != nil {
				return exitFailed, e
			}
		}
	}
	if e = st.EndRun(ctx, id, outcome, "Linux canary · Go observations"); e != nil {
		return exitFailed, e
	}
	finished = true
	return code, nil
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
