package expert

import (
	"fmt"
	"sort"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// Rules, in order. For each sensor the first that fires settles it.
var Rules = []Rule{
	immichRule("docker_down", "Docker is stopped.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		if p.DockerDown {
			return Conclusion{Quiet: true, Because: []string{"immich: Docker not running"}}, true
		}
		return Conclusion{}, false
	}),
	immichRule("down", "All containers are stopped.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		up := false
		for _, c := range p.Containers {
			if c.Name != "immich_machine_learning" && c.State == "running" {
				up = true
			}
		}
		if !up {
			return immichFinding("Immich isn't running: none of its containers are up", "none running"), true
		}
		return Conclusion{}, false
	}),
	immichRule("partial", "All three services must be running.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		if miss := p.Missing(); len(miss) > 0 {
			names := strings.Join(miss, ", ")
			return immichFinding("Immich is partly down: "+names+" not running", names+" not running"), true
		}
		return Conclusion{}, false
	}),
	immichRule("unhealthy", "A running container can be unhealthy.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		if name := p.Unhealthy(); name != "" {
			return immichFinding("Immich's "+name+" reports itself unhealthy", name+" unhealthy"), true
		}
		return Conclusion{}, false
	}),
	immichRule("not_answering", "A running server must answer its ping.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		if !p.Answering {
			return immichFinding("Immich's containers are up but its server isn't answering at "+p.URL, "server ping failed"), true
		}
		return Conclusion{}, false
	}),
	immichRule("exposed", "A wildcard port publishes the service on every address.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		for _, c := range p.Containers {
			if c.Exposed && c.Name != "immich_machine_learning" {
				return Conclusion{Severity: "warning", Response: "describe_only", Says: "Immich can be reached from other machines on this network: port 2283 is published on every address. To keep it on this laptop, change its ports line to '127.0.0.1:2283:2283'", Because: []string{"immich: " + c.Name + " port published on every address"}}, true
			}
		}
		return Conclusion{}, false
	}),
	immichRule("outdated", "Compare the running version with the cached release.", func(p sensor.ImmichPayload, f Facts) (Conclusion, bool) {
		latest, _ := get[sensor.ImmichReleasePayload](f, "immich_release")
		if latest.Latest != "" && p.Version != "" && latest.Latest != p.Version {
			return Conclusion{Severity: "info", Response: "describe_only", Says: "Immich " + latest.Latest + " is out; this laptop runs " + p.Version, Because: []string{"immich: " + p.Version, "immich_release: " + latest.Latest}}, true
		}
		return Conclusion{}, false
	}),
	{ID: "immich_release.latest", Speaks: "immich_release", Knows: "The release is read by the version comparison.", Decide: func(Facts) (Conclusion, bool) {
		return Conclusion{Quiet: true, Because: []string{"immich_release: used by immich.outdated"}}, true
	}},
	{ID: "disk.low", Speaks: "disk", Decide: diskLow,
		Knows: "A low disk is a question of how fast it is filling and what can go, not of a percentage."},
	{ID: "disk.filling", Speaks: "disk_growth", Decide: diskFilling,
		Knows: "A disk that still has room but will be full within a week needs saying before it crosses the line."},
	{ID: "memory.commit", Speaks: "memory", Decide: memoryPressure,
		Knows: "Commit, not RAM, is what runs out first on Windows, and when it does nothing can start."},
	{ID: "thermal.throttled", Speaks: "thermal", Decide: throttled,
		Knows: "A slow clock means nothing on an idle machine and a great deal on a busy one, unless it is on battery."},
	{ID: "uptime.reboot", Speaks: "uptime", Decide: rebootPending,
		Knows: "A pending restart is the step that lets queued Windows updates finish."},
	{ID: "updates.with_reboot", Speaks: "updates_pending", Decide: updatesWithReboot,
		Knows: "Updates waiting on a pending restart are the same news as the restart."},
	{ID: "updates.waiting", Speaks: "updates_pending", Decide: updatesWaiting,
		Knows: "Queued Windows updates are worth one line, with their names."},
	{ID: "winget.outdated", Speaks: "winget_outdated", Decide: wingetOutdated,
		Knows: "Outdated programs are a list for the operator, not a judgement."},
	{ID: "lab.changed", Speaks: "lab_drift", Decide: labChanged,
		Knows: "Changed lab files are a list; the forbidden stacks are counted, never named."},
	{ID: "docker.stopped", Speaks: "docker_state", Decide: dockerStopped,
		Knows: "Docker not running is a fact with a remedy the operator can approve: start Docker Desktop."},
	{ID: "docker.disk_unknown", Speaks: "docker_disk", Decide: dockerDiskUnknown,
		Knows: "With Docker stopped its disk use is unknown, and that is said once, with the stop."},
}

func immichRule(id, knows string, decide func(sensor.ImmichPayload, Facts) (Conclusion, bool)) Rule {
	return Rule{ID: "immich." + id, Speaks: "immich", Knows: knows, Decide: func(f Facts) (Conclusion, bool) {
		p, ok := get[sensor.ImmichPayload](f, "immich")
		if !ok {
			return Conclusion{}, false
		}
		return decide(p, f)
	}}
}
func immichFinding(says, fact string) Conclusion {
	return Conclusion{Severity: "warning", Response: "restart_immich", Says: says, Because: []string{"immich: " + fact}}
}

// ---- docker (S26)

func dockerStopped(f Facts) (Conclusion, bool) {
	d, _ := get[sensor.DockerStatePayload](f, "docker_state")
	if !d.DaemonDown {
		return Conclusion{}, false
	}
	return Conclusion{Severity: "info", Response: "start_docker",
		Says:    "Docker isn't running, so its containers and disk use are unknown",
		Because: []string{"docker_state: the Docker engine did not answer"}}, true
}

func dockerDiskUnknown(f Facts) (Conclusion, bool) {
	d, _ := get[sensor.DockerDiskPayload](f, "docker_disk")
	if !d.DaemonDown {
		return Conclusion{}, false
	}
	return Conclusion{Quiet: true, Because: []string{"docker_disk: Docker not running, said with docker_state"}}, true
}

// ---- disk

func diskLow(f Facts) (Conclusion, bool) {
	d, _ := get[sensor.DiskPayload](f, "disk")
	var low []sensor.Volume
	for _, v := range d.Volumes {
		if v.FreePct < f.Limits.DiskWarnFreePct {
			low = append(low, v)
		}
	}
	if len(low) == 0 {
		return Conclusion{}, false
	}
	c := Conclusion{Response: "describe_only"}
	growth, _ := get[sensor.DiskGrowthPayload](f, "disk_growth")
	usage, _ := get[sensor.DiskUsagePayload](f, "disk_usage")
	var says []string
	for _, v := range low {
		line := fmt.Sprintf("%s has %s free of %s (%.1f%%), under the %.0f%% line.",
			v.Mount, gb(v.FreeGB), gb(v.TotalGB), v.FreePct, f.Limits.DiskWarnFreePct)
		c.Because = append(c.Because, fmt.Sprintf("disk: %s %.1f%% free, warning below %.0f%%", v.Mount, v.FreePct, f.Limits.DiskWarnFreePct))
		for _, p := range growth.Points {
			if p.Mount != v.Mount || p.OverHours < 1 {
				continue
			}
			// A projection needs a day of samples: a few hours of a
			// pagefile growing is not a trend. Shorter, say what happened.
			switch {
			case p.OverHours < 24 && p.DeltaPct != 0:
				line += fmt.Sprintf(" Use moved %+.1f points over the last %s, too short to project.", p.DeltaPct, days(p.OverHours))
			case p.DaysToFull > 0:
				line += fmt.Sprintf(" At the rate of the last %s it is full in about %s.", days(p.OverHours), days(p.DaysToFull*24))
			case p.DeltaPct < 0:
				line += fmt.Sprintf(" It is not filling: use fell %.1f points over the last %s.", -p.DeltaPct, days(p.OverHours))
			default:
				line += fmt.Sprintf(" Use has held steady over the last %s.", days(p.OverHours))
			}
			c.Because = append(c.Because, fmt.Sprintf("disk_growth: %s %+.1f points over %.1f hours", p.Mount, p.DeltaPct, p.OverHours))
		}
		for _, s := range usage.Scans {
			if s.Mount != v.Mount {
				continue
			}
			line += " Where the space is follows below."
			c.Because = append(c.Because, "disk_usage: "+s.Mount+" scanned this run")
			for _, sf := range s.Result.System {
				if strings.EqualFold(sf.Name, "pagefile.sys") && sf.Bytes >= 8<<30 {
					line += fmt.Sprintf(" pagefile.sys alone is %s: Windows grows it when memory commit runs short.", gb(float64(sf.Bytes)/(1<<30)))
					c.Because = append(c.Because, fmt.Sprintf("disk_usage: pagefile.sys %s", gb(float64(sf.Bytes)/(1<<30))))
				}
			}
		}
		says = append(says, line)
	}
	if dd, ok := get[sensor.DockerDiskPayload](f, "docker_disk"); ok && dd.TotalReclaimableGB >= 1 {
		says = append(says, fmt.Sprintf("Docker could give back %s (images %s, build cache %s) with a prune, which the operator can approve.",
			gb(dd.TotalReclaimableGB), gb(dd.Images.ReclaimableGB), gb(dd.BuildCache.ReclaimableGB)))
		c.Because = append(c.Because, fmt.Sprintf("docker_disk: %.1f GB reclaimable", dd.TotalReclaimableGB))
		c.Response = "prune_docker"
	}
	c.Says = strings.Join(says, " ")
	return c, true
}

// diskFilling speaks only when the volume is NOT already low (disk.low says
// the rate then), and only on a rate measured over a day or more: a few
// hours of a pagefile growing is not a trend.
func diskFilling(f Facts) (Conclusion, bool) {
	g, _ := get[sensor.DiskGrowthPayload](f, "disk_growth")
	d, _ := get[sensor.DiskPayload](f, "disk")
	free := map[string]float64{}
	for _, v := range d.Volumes {
		free[v.Mount] = v.FreePct
	}
	for _, p := range g.Points {
		fp, known := free[p.Mount]
		if !known || fp < f.Limits.DiskWarnFreePct || p.OverHours < 24 || p.DaysToFull <= 0 || p.DaysToFull > 7 {
			continue
		}
		return Conclusion{
			Severity: "warning",
			Says: fmt.Sprintf("%s still has %.1f%% free, but use rose %.1f points over the last %s: at that rate it is full in about %s.",
				p.Mount, fp, p.DeltaPct, days(p.OverHours), days(p.DaysToFull*24)),
			Because: []string{
				fmt.Sprintf("disk_growth: %s %+.1f points over %.1f hours, %.1f days to full", p.Mount, p.DeltaPct, p.OverHours, p.DaysToFull),
				fmt.Sprintf("disk: %s %.1f%% free", p.Mount, fp),
			},
			Response: "describe_trend",
		}, true
	}
	return Conclusion{}, false
}

// ---- memory

func memoryPressure(f Facts) (Conclusion, bool) {
	m, _ := get[sensor.MemoryPayload](f, "memory")
	commitHigh, ramHigh := m.CommitPct >= 90, m.UsedPct >= 85
	if !commitHigh && !ramHigh {
		return Conclusion{}, false
	}
	c := Conclusion{Because: []string{
		fmt.Sprintf("memory: commit %.1f of %.1f GB (%.0f%%), RAM %.0f%% used", m.CommitGB, m.CommitTotal, m.CommitPct, m.UsedPct),
	}}
	if commitHigh {
		c.Says = fmt.Sprintf("Memory commit is at %.0f%% of its limit (%s of %s) while RAM is %.0f%% used. When commit runs out nothing can allocate: programs fail to start and the screen can go with them.",
			m.CommitPct, gb(m.CommitGB), gb(m.CommitTotal), m.UsedPct)
	} else {
		c.Says = fmt.Sprintf("RAM is %.0f%% used (%s of %s available).", m.UsedPct, gb(m.AvailableGB), gb(m.TotalGB))
	}
	top := append([]sensor.ProcMem(nil), m.TopProcesses...)
	sort.SliceStable(top, func(i, j int) bool {
		if commitHigh {
			return top[i].CommitMB > top[j].CommitMB
		}
		return top[i].WorkingMB > top[j].WorkingMB
	})
	var names []string
	for i, p := range top {
		if i == 3 {
			break
		}
		mb := p.WorkingMB
		if commitHigh {
			mb = p.CommitMB
		}
		names = append(names, fmt.Sprintf("%s (%s)", p.Name, gb(mb/1024)))
	}
	if len(names) > 0 {
		c.Says += " Largest: " + strings.Join(names, ", ") + "."
		c.Because = append(c.Because, "memory: top processes "+strings.Join(names, ", "))
	}
	return c, true
}

// ---- thermal

// throttled: the clock ratio is the only heat signal an unelevated process
// has. Alone it is meaningless (an idle CPU clocks down to save power), which
// is why the thermal sensor is never interesting by itself.
func throttled(f Facts) (Conclusion, bool) {
	th, ok1 := get[sensor.ThermalPayload](f, "thermal")
	cpu, ok2 := get[sensor.CPULoadPayload](f, "cpu_load")
	if !ok1 || !ok2 || th.MaxMHz == 0 || th.ClockRatioPct >= 70 || cpu.BusyPct < 50 {
		return Conclusion{}, false
	}
	c := Conclusion{Because: []string{
		fmt.Sprintf("thermal: clock %d of %d MHz (%.0f%%)", th.CurrentMHz, th.MaxMHz, th.ClockRatioPct),
		fmt.Sprintf("cpu_load: %.0f%% busy", cpu.BusyPct),
	}}
	if b, ok := get[sensor.BatteryPayload](f, "battery"); ok && b.HasBattery && (!b.OnAC || b.SaverEnabled) {
		c.Severity = "info"
		c.Says = fmt.Sprintf("The CPU is %.0f%% busy at %.0f%% of its top clock, on battery%s: that is power saving, not heat.",
			cpu.BusyPct, th.ClockRatioPct, map[bool]string{true: " with saver on", false: ""}[b.SaverEnabled])
		c.Because = append(c.Because, fmt.Sprintf("battery: on AC %t, saver %t", b.OnAC, b.SaverEnabled))
		return c, true
	}
	c.Severity = "warning"
	c.Says = fmt.Sprintf("The CPU is %.0f%% busy but running at %.0f%% of its top clock (%d of %d MHz), on mains power: it is holding itself back, most likely from heat. Worth checking the vents and what is running.",
		cpu.BusyPct, th.ClockRatioPct, th.CurrentMHz, th.MaxMHz)
	return c, true
}

// ---- restarts and updates

func rebootPending(f Facts) (Conclusion, bool) {
	u, _ := get[sensor.UptimePayload](f, "uptime")
	if !u.PendingReboot {
		return Conclusion{}, false
	}
	c := Conclusion{Response: "mention_reboot", Because: []string{
		fmt.Sprintf("uptime: up %.0f hours, restart pending (%s)", u.UptimeHours, strings.Join(u.RebootReasons, ", ")),
	}}
	why := ""
	if len(u.RebootReasons) > 0 {
		why = " (" + strings.Join(u.RebootReasons, ", ") + ")"
	}
	c.Says = fmt.Sprintf("A restart is waiting%s; the machine has been up %s.", why, days(u.UptimeHours))
	if up, ok := get[sensor.UpdatesPayload](f, "updates_pending"); ok && up.Count > 0 {
		c.Says += fmt.Sprintf(" %d Windows update(s) are queued; the restart lets them finish.", up.Count)
		c.Because = append(c.Because, fmt.Sprintf("updates_pending: %d queued", up.Count))
	}
	return c, true
}

func updatesWithReboot(f Facts) (Conclusion, bool) {
	u, _ := get[sensor.UptimePayload](f, "uptime")
	up, _ := get[sensor.UpdatesPayload](f, "updates_pending")
	if !u.PendingReboot || up.Count == 0 {
		return Conclusion{}, false
	}
	return Conclusion{Quiet: true, Because: []string{
		fmt.Sprintf("updates_pending: %d queued", up.Count), "uptime: restart pending, said there",
	}}, true
}

func updatesWaiting(f Facts) (Conclusion, bool) {
	up, _ := get[sensor.UpdatesPayload](f, "updates_pending")
	if up.Count == 0 {
		return Conclusion{}, false
	}
	var titles []string
	for _, u := range up.Updates {
		titles = append(titles, u.Title)
	}
	says := fmt.Sprintf("%d Windows update(s) are waiting to install", up.Count)
	if len(titles) > 0 {
		says += ": " + list(titles, 3)
	}
	return Conclusion{Says: says + ".", Because: []string{fmt.Sprintf("updates_pending: %d queued", up.Count)}}, true
}

func wingetOutdated(f Facts) (Conclusion, bool) {
	w, _ := get[sensor.WingetPayload](f, "winget_outdated")
	if !f.interesting("winget_outdated") || w.Count == 0 {
		return Conclusion{}, false
	}
	var names []string
	for _, p := range w.Packages {
		names = append(names, programName(p.Name))
	}
	return Conclusion{
		Says:     fmt.Sprintf("%d programs have newer versions, among them %s. `winget upgrade` lists them all; the ghost installs nothing.", w.Count, list(names, 3)),
		Because:  []string{fmt.Sprintf("winget_outdated: %d upgradable", w.Count)},
		Response: "list_upgrades",
	}, true
}

// ---- the lab

func labChanged(f Facts) (Conclusion, bool) {
	l, _ := get[sensor.LabDriftPayload](f, "lab_drift")
	if len(l.Recent) == 0 {
		return Conclusion{}, false
	}
	var named []string
	forbidden := 0
	for _, it := range l.Recent {
		if it.Forbidden {
			forbidden++
			continue
		}
		named = append(named, fmt.Sprintf("%s (%s)", it.File, it.ModifiedAgo))
	}
	says := fmt.Sprintf("%d lab file(s) changed recently", len(l.Recent))
	if len(named) > 0 {
		says += ": " + list(named, 4)
	}
	if forbidden > 0 {
		says += fmt.Sprintf(" (%d in stacks the ghost does not look into)", forbidden)
	}
	return Conclusion{Says: says + ".", Because: []string{fmt.Sprintf("lab_drift: %d of %d files changed", len(l.Recent), l.Checked)}}, true
}

// programName drops what winget's table puts after the name: the package id
// (Publisher.Package, one token with a dot) and the version inside the name.
func programName(s string) string {
	f := strings.Fields(s)
	for len(f) > 1 {
		last := f[len(f)-1]
		if strings.Contains(last, ".") || strings.IndexFunc(last, func(r rune) bool { return r < '0' || r > '9' }) < 0 {
			f = f[:len(f)-1]
			continue
		}
		break
	}
	return strings.Join(f, " ")
}
