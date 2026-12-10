package expert

import (
	"context"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/diskuse"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

var limits = Limits{DiskWarnFreePct: 15, DiskCritFreePct: 5}

func reading(name string, p any, sev string, interesting bool) sensor.Reading {
	return sensor.Reading{Sensor: name, OK: true, Payload: p, Severity: sev, Interesting: interesting}
}

func settle(rs ...sensor.Reading) map[string]Conclusion { return Settle(NewFacts(rs, limits)) }

func must(t *testing.T, got map[string]Conclusion, sensor, rule string, says ...string) Conclusion {
	t.Helper()
	c, ok := got[sensor]
	if !ok {
		t.Fatalf("%s not settled; got %+v", sensor, got)
	}
	if c.Rule != rule {
		t.Errorf("%s settled by %s, want %s", sensor, c.Rule, rule)
	}
	for _, s := range says {
		if !strings.Contains(c.Says, s) {
			t.Errorf("%s says %q; missing %q", rule, c.Says, s)
		}
	}
	return c
}

func lowC() sensor.Reading {
	return reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{
		{Mount: "C:", TotalGB: 463, FreeGB: 68.5, FreePct: 14.8},
		{Mount: "E:", TotalGB: 486, FreeGB: 243, FreePct: 49.9},
	}}, "warning", true)
}

func TestDiskLowUsesEverythingKnown(t *testing.T) {
	got := settle(lowC(),
		reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
			{Mount: "C:", DeltaPct: 2.4, OverHours: 30, DaysToFull: 9.2},
			{Mount: "E:", DeltaPct: 0.2, OverHours: 30, DaysToFull: 61.8},
		}}, "", false),
		reading("disk_usage", sensor.DiskUsagePayload{Scans: []sensor.DiskScan{{Mount: "C:",
			Result: diskuse.Result{System: []diskuse.File{{Name: "pagefile.sys", Bytes: 40 << 30}}}}}}, "info", false),
		reading("docker_disk", sensor.DockerDiskPayload{TotalReclaimableGB: 12.3}, "info", false),
	)
	c := must(t, got, "disk", "disk.low", "C: has 68 GB free of 463 GB (14.8%)", "full in about 9.2 days",
		"follows below", "pagefile.sys alone is 40 GB", "Docker could give back 12 GB")
	if strings.Contains(c.Says, "E:") {
		t.Errorf("E: is not low but was mentioned: %q", c.Says)
	}
	if c.Severity != "warning" || c.Response != "prune_docker" {
		t.Errorf("severity %s response %s", c.Severity, c.Response)
	}
	if want := []string{"disk", "disk_growth", "disk_usage", "docker_disk"}; strings.Join(c.Sources(), ",") != strings.Join(want, ",") {
		t.Errorf("sources %v, want %v", c.Sources(), want)
	}
	if _, ok := got["disk_growth"]; ok {
		t.Error("disk_growth settled separately: C: is low, so disk.low says the rate")
	}
}

func TestDiskLowHoldsBack(t *testing.T) {
	got := settle(reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "C:", FreePct: 15.1}}}, "info", false))
	if _, ok := got["disk"]; ok {
		t.Error("15.1% free is above the line")
	}
	// A small pagefile, a scan of another volume, nothing for Docker to give:
	// none of them is mentioned.
	got = settle(lowC(),
		reading("disk_usage", sensor.DiskUsagePayload{Scans: []sensor.DiskScan{{Mount: "E:",
			Result: diskuse.Result{System: []diskuse.File{{Name: "pagefile.sys", Bytes: 2 << 30}}}}}}, "info", false),
		reading("docker_disk", sensor.DockerDiskPayload{TotalReclaimableGB: 0.4}, "info", false))
	c := must(t, got, "disk", "disk.low")
	for _, s := range []string{"pagefile", "Docker", "below"} {
		if strings.Contains(c.Says, s) {
			t.Errorf("mentions %s: %q", s, c.Says)
		}
	}
}

func TestDiskLowDoesNotProjectFromHours(t *testing.T) {
	got := settle(lowC(), reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
		{Mount: "C:", DeltaPct: 0.4, OverHours: 5.9, DaysToFull: 9.8}}}, "", false))
	c := must(t, got, "disk", "disk.low", "moved +0.4 points over the last 6 hours, too short to project")
	if strings.Contains(c.Says, "full in") {
		t.Errorf("projected from six hours: %q", c.Says)
	}
}

func TestDiskLowSaysWhenItIsNotFilling(t *testing.T) {
	got := settle(lowC(), reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
		{Mount: "C:", DeltaPct: -2.5, OverHours: 30}}}, "", false))
	must(t, got, "disk", "disk.low", "not filling: use fell 2.5 points")
}

func TestDiskFilling(t *testing.T) {
	disk := reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "C:", FreePct: 22}}}, "info", false)
	trend := func(h, d float64) sensor.Reading {
		return reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
			{Mount: "C:", DeltaPct: 6, OverHours: h, DaysToFull: d}}}, "", false)
	}
	c := must(t, settle(disk, trend(30, 4)), "disk_growth", "disk.filling", "22.0% free", "full in about 4.0 days")
	if c.Severity != "warning" {
		t.Errorf("severity %s", c.Severity)
	}
	for name, r := range map[string]sensor.Reading{"a few hours is not a trend": trend(6, 1), "a month away": trend(30, 30)} {
		if _, ok := settle(disk, r)["disk_growth"]; ok {
			t.Error(name)
		}
	}
}

func TestMemoryCommitNamesTheLargest(t *testing.T) {
	m := sensor.MemoryPayload{TotalGB: 32, UsedPct: 58, CommitGB: 67.9, CommitTotal: 71.1, CommitPct: 95,
		TopProcesses: []sensor.ProcMem{{Name: "small", CommitMB: 500, WorkingMB: 9000}, {Name: "conhost", CommitMB: 40960, WorkingMB: 100}}}
	c := must(t, settle(reading("memory", m, "warning", true)), "memory", "memory.commit",
		"commit is at 95%", "Largest: conhost (40 GB), small")
	if c.Severity != "warning" {
		t.Errorf("severity %s", c.Severity)
	}
	if _, ok := settle(reading("memory", sensor.MemoryPayload{UsedPct: 60, CommitPct: 70}, "info", false))["memory"]; ok {
		t.Error("memory at 60% RAM, 70% commit is not pressure")
	}
}

func TestThrottledNeedsABusyCPU(t *testing.T) {
	slow := reading("thermal", sensor.ThermalPayload{CurrentMHz: 1100, MaxMHz: 2200, ClockRatioPct: 50}, "info", false)
	busy := reading("cpu_load", sensor.CPULoadPayload{BusyPct: 85}, "info", false)
	idle := reading("cpu_load", sensor.CPULoadPayload{BusyPct: 3}, "info", false)
	mains := reading("battery", sensor.BatteryPayload{HasBattery: true, OnAC: true}, "info", false)
	unplugged := reading("battery", sensor.BatteryPayload{HasBattery: true, OnAC: false}, "info", false)

	c := must(t, settle(slow, busy, mains), "thermal", "thermal.throttled", "holding itself back")
	if c.Severity != "warning" {
		t.Errorf("severity %s", c.Severity)
	}
	c = must(t, settle(slow, busy, unplugged), "thermal", "thermal.throttled", "power saving, not heat")
	if c.Severity != "info" {
		t.Errorf("on battery: severity %s", c.Severity)
	}
	if _, ok := settle(slow, idle, mains)["thermal"]; ok {
		t.Error("a slow clock on an idle CPU is power saving: nothing to say")
	}
	if _, ok := settle(slow, mains)["thermal"]; ok {
		t.Error("no CPU load measured: the rule must not guess")
	}
}

func TestRebootFoldsInTheUpdates(t *testing.T) {
	up := reading("uptime", sensor.UptimePayload{UptimeHours: 100, PendingReboot: true, RebootReasons: []string{"windows update"}}, "warning", true)
	upd := reading("updates_pending", sensor.UpdatesPayload{Count: 2, Updates: []sensor.PendingUpdate{{Title: "A"}, {Title: "B"}}}, "info", true)
	got := settle(up, upd)
	must(t, got, "uptime", "uptime.reboot", "(windows update)", "up 4.2 days", "2 Windows update(s) are queued")
	if c := got["updates_pending"]; !c.Quiet || c.Rule != "updates.with_reboot" {
		t.Errorf("updates not folded into the restart: %+v", c)
	}
	// No restart pending: the updates speak for themselves.
	got = settle(reading("uptime", sensor.UptimePayload{UptimeHours: 5}, "info", false), upd)
	if _, ok := got["uptime"]; ok {
		t.Error("no restart pending, but uptime spoke")
	}
	must(t, got, "updates_pending", "updates.waiting", "2 Windows update(s) are waiting to install: A, B.")
}

func TestWingetListsThreeAndCounts(t *testing.T) {
	var pk []sensor.Upgradable
	for _, n := range []string{"7-Zip 24.08 (x64 edition) 7zip.7zip", "Video Tool 4.8 Pub.VideoTool", "c", "d", "e"} {
		pk = append(pk, sensor.Upgradable{Name: n, Installed: "1", Available: "2"})
	}
	must(t, settle(reading("winget_outdated", sensor.WingetPayload{Packages: pk, Count: 5}, "info", true)),
		"winget_outdated", "winget.outdated", "5 programs", "among them 7-Zip 24.08 (x64 edition), Video Tool, c, and 2 more")
	if _, ok := settle(reading("winget_outdated", sensor.WingetPayload{Packages: pk, Count: 5}, "info", false))["winget_outdated"]; ok {
		t.Error("below the sensor's own threshold, but settled")
	}
}

func TestLabNeverNamesTheForbidden(t *testing.T) {
	l := sensor.LabDriftPayload{Checked: 9, Recent: []sensor.DriftItem{
		{File: "ok.yml", ModifiedAgo: "2 hours"}, {File: "secret-stack.yml", ModifiedAgo: "1 hour", Forbidden: true}}}
	c := must(t, settle(reading("lab_drift", l, "info", true)), "lab_drift", "lab.changed",
		"2 lab file(s) changed recently: ok.yml (2 hours)", "1 in stacks the ghost does not look into")
	if strings.Contains(c.Says, "secret") {
		t.Errorf("named a forbidden stack: %q", c.Says)
	}
}

func TestUnreadSensorsAreLeftAlone(t *testing.T) {
	// A payload that WOULD fire, on a reading marked failed.
	failed := lowC()
	failed.OK = false
	if got := settle(failed); len(got) != 0 {
		t.Errorf("a failed reading was reasoned about: %+v", got)
	}
}

func TestEveryRuleIsDocumentedAndSpeaksForARealSensor(t *testing.T) {
	// disk_growth and lab_drift exist only once configured.
	sensor.Configure(sensor.Settings{ImmichDir: t.TempDir(), CheckImmichReleases: true, LabDir: t.TempDir(),
		DiskHistory: func(context.Context, int) ([]sensor.DiskSample, error) { return nil, nil }})
	ids := map[string]bool{}
	for _, r := range Rules {
		if r.ID == "" || r.Knows == "" || r.Decide == nil {
			t.Errorf("rule %+v is incomplete", r.ID)
		}
		if ids[r.ID] {
			t.Errorf("rule id %s used twice", r.ID)
		}
		ids[r.ID] = true
		if _, ok := sensor.Get(r.Speaks); !ok {
			t.Errorf("rule %s speaks for %q, which is not a registered sensor", r.ID, r.Speaks)
		}
	}
}

// S26: Docker stopped is said once, with its remedy; its disk is quiet.
func TestDockerStoppedNamesTheRemedy(t *testing.T) {
	got := settle(
		reading("docker_state", sensor.DockerStatePayload{DaemonDown: true}, "info", false),
		reading("docker_disk", sensor.DockerDiskPayload{DaemonDown: true}, "info", false))
	c := must(t, got, "docker_state", "docker.stopped", "isn't running")
	if c.Response != "start_docker" || c.Severity != "info" {
		t.Errorf("got %+v", c)
	}
	if d, ok := got["docker_disk"]; !ok || !d.Quiet {
		t.Errorf("docker_disk should be settled quietly, got %+v", d)
	}
	up := settle(reading("docker_state", sensor.DockerStatePayload{Available: true, Running: 2}, "info", false))
	if _, ok := up["docker_state"]; ok {
		t.Error("a running Docker was ruled stopped")
	}
}
