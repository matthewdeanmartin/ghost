package ghost

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/vault"
)

// Profile is what the hub's agent is told about this computer, from readings
// already kept. Each carries the time it was taken, because the agent reads it
// hours later. What the computer is for is not here: only the person knows that,
// and tells the agent.
func (g *Ghost) Profile(ctx context.Context) hub.Profile {
	now := time.Now().UTC().Format(time.RFC3339)
	p := hub.Profile{At: now, Facts: []hub.Fact{}, Services: []hub.Service{}}
	add := func(topic, what, at, value string) {
		p.Facts = append(p.Facts, hub.Fact{Topic: topic, What: what, Value: value, Known: true, At: at})
	}
	unknown := func(topic, what, why string) {
		p.Facts = append(p.Facts, hub.Fact{Topic: topic, What: what, Value: cmp.Or(why, "not measured yet"), At: now})
	}
	// latest is the last good reading, or why there is none.
	latest := func(name string, into any) (at, why string) {
		raw, at, err := g.Store.LatestPayloadAt(ctx, name)
		if err == nil {
			err = json.Unmarshal(raw, into)
		}
		if err == nil {
			return at, ""
		}
		if rows, err := g.Store.SensorReadings(ctx, name, 1); err == nil && len(rows) > 0 && !rows[0].OK {
			why = rows[0].Err
		}
		return "", why
	}

	if woke, of, err := g.Store.WakingDays(ctx, 14); err == nil && of > 0 {
		add("use", "awake", now, fmt.Sprintf("the ghost ran on %d of the last %d days. While the computer is on, it runs every %d hours", woke, of, g.Cfg.Schedule.EveryHours))
	}
	var up sensor.UptimePayload
	if at, why := latest("uptime", &up); at != "" {
		p.OS = up.OS
		say := up.BootTime
		if up.PendingReboot {
			say += ", and another restart is pending (" + strings.Join(up.RebootReasons, ", ") + ")"
		}
		add("health", "last restart", at, say)
	} else {
		unknown("health", "last restart", why)
	}

	var disk sensor.DiskPayload
	var volumes []sensor.HouseVolume
	var room []string
	at, why := latest("disk", &disk)
	for _, v := range disk.Volumes {
		room = append(room, fmt.Sprintf("%s %.0f of %.0f GB free", v.Mount, v.FreeGB, v.TotalGB))
	}
	if at == "" {
		var also string
		at, also = latest("linux_disk", &volumes)
		why = cmp.Or(why, also)
		for _, v := range volumes {
			say := fmt.Sprintf("%s %.1f", v.Role, v.AvailableBytes/(1<<30))
			if v.TotalBytes > 0 {
				say += fmt.Sprintf(" of %.1f", v.TotalBytes/(1<<30))
			}
			room = append(room, say+" GiB free")
		}
	}
	if len(room) > 0 {
		add("health", "disk space", at, strings.Join(room, ", "))
	} else {
		unknown("health", "disk space", why)
	}

	var smart sensor.SmartPayload
	if at, why := latest("smart", &smart); at != "" && smart.Available {
		var say []string
		for _, d := range smart.Drives {
			say = append(say, d.Model+": "+d.Assessment)
		}
		add("health", "drive health", at, strings.Join(say, ", "))
	} else {
		unknown("health", "drive health", cmp.Or(smart.Reason, why))
	}

	// Windows only. On Linux the system log says it, and trouble there is a case.
	var faults sensor.HardwareErrorsPayload
	if at, _ := latest("hardware_errors", &faults); at != "" {
		add("health", "hardware errors", at, fmt.Sprintf("Windows logged %d since %s", faults.Events, faults.Since))
	}

	var wear sensor.BatteryHealthPayload
	switch at, why := latest("battery_health", &wear); {
	case at == "":
		unknown("health", "battery", why)
	case !wear.HasBattery:
		add("health", "battery", at, "this computer has none")
	case wear.HealthPct == 0:
		unknown("health", "battery", "it does not say how worn it is")
	default:
		say := fmt.Sprintf("a full charge holds %d%% of what it did when new", wear.HealthPct)
		if wear.Cycles > 0 {
			say += fmt.Sprintf(", and it counts %d charge cycles", wear.Cycles)
		}
		add("health", "battery", at, say)
	}

	g.backupFacts(ctx, latest, add)
	if !slices.ContainsFunc(p.Facts, func(f hub.Fact) bool { return f.Topic == "backup" }) {
		unknown("backup", "backups", "the ghost makes none on this computer, and it can't see what other software does")
	}

	var docker sensor.DockerStatePayload
	if g.Cfg.HasDocker() {
		if at, _ := latest("docker_state", &docker); docker.DaemonDown {
			p.Services = append(p.Services, hub.Service{Name: "Docker", Kind: "program", State: "installed, not running", At: at})
		} else {
			lab := 0
			for _, c := range docker.Containers {
				if c.Redacted { // counted, and nothing more, as everywhere
					lab++
					continue
				}
				state := c.State
				if c.Health != "" {
					state += ", " + c.Health
				}
				p.Services = append(p.Services, hub.Service{Name: c.Name, Kind: "container", State: state, Ports: c.Ports, At: at})
			}
			if lab > 0 {
				p.Services = append(p.Services, hub.Service{Name: "practice lab", Kind: "container", State: fmt.Sprintf("%d containers, not described", lab), At: at})
			}
		}
	}
	var list sensor.ServiceListPayload
	if at, why := latest("service_list", &list); at != "" {
		p.Idle = list.Idle
		for _, s := range list.Services {
			p.Services = append(p.Services, hub.Service{Name: s.Name, Kind: s.Kind, State: s.State, Ports: s.Ports, At: at})
		}
	} else {
		unknown("use", "services", why)
	}
	return p
}

func (g *Ghost) backupFacts(ctx context.Context, latest func(string, any) (string, string), add func(topic, what, at, value string)) {
	var b struct {
		Destinations int    `json:"destinations"`
		Connected    bool   `json:"connected"`
		Verified     string `json:"last_verified"`
		Problem      string `json:"problem"`
		Saved        int    `json:"files_saved"`
		Listed       int    `json:"files_listed"`
	}
	if at, _ := latest(vault.Feature, &b); at != "" && b.Destinations > 0 {
		say := "protects the ghost's own files"
		if b.Listed > 0 {
			say += fmt.Sprintf(" and %d of the %d household files it knows of (some are left out on purpose)", b.Saved, b.Listed)
		}
		say += ". Last verified " + cmp.Or(b.Verified, "never")
		if b.Connected {
			say += ". The drive is connected"
		} else {
			say += ". The drive is not connected"
		}
		if on, err := g.Store.FeatureEnabled(ctx, vault.Feature, false); err == nil && !on {
			say += ". Automatic backups are off"
		}
		if b.Connected && b.Problem != "" {
			say += ". Problem: " + b.Problem
		}
		add("backup", "backup drive", at, say)
	}
	if g.Cfg.Backup.Enabled {
		say := "the ghost's own files are kept in a Git folder"
		at := time.Now().UTC().Format(time.RFC3339)
		var last backupTimes
		if g.Cfg.Backup.Push {
			say += " and pushed to a private repository"
			if marker.Read(filepath.Join(g.Cfg.RunDir(), "backup.json"), &last) == nil && !last.Push.IsZero() {
				say += ". Last push tried " + last.Push.UTC().Format(time.RFC3339)
			}
		}
		add("backup", "Git backup", at, say)
	}
}
