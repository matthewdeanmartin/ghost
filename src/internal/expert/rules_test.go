package expert

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diskuse"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

var limits = Limits{DiskWarnFreeGB: 20, DiskCritFreeGB: 5, DiskFillDays: 30, DiskJumpGB: 20}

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
		{Mount: "C:", TotalGB: 463, FreeGB: 18.5, FreePct: 4},
		{Mount: "E:", TotalGB: 486, FreeGB: 243, FreePct: 49.9},
	}}, "warning", true)
}

// The operator's case, 2026-12-10: 67 GB free on a 463 GB drive (14.5%) is
// "an ocean of empty space". Under the old 15% rule it was a warning.
func TestSixtySevenGBIsNotLow(t *testing.T) {
	got := settle(reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{
		{Mount: "C:", TotalGB: 463, FreeGB: 67, FreePct: 14.5}}}, "info", false))
	if _, ok := got["disk"]; ok {
		t.Error("67 GB free was called low")
	}
	if sev, low := (sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "C:", TotalGB: 463, FreeGB: 67, FreePct: 14.5}}}).Classify(20, 5); sev != "info" || len(low) != 0 {
		t.Errorf("the sensor still calls it %s", sev)
	}
}

func TestDiskLowUsesEverythingKnown(t *testing.T) {
	got := settle(lowC(),
		reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
			{Mount: "C:", DeltaPct: 2.4, OverHours: 300, Days: 12, MedianPctPerDay: 0.43, DaysToFull: 9.2},
			{Mount: "E:", DeltaPct: 0.2, OverHours: 300, Days: 12, MedianPctPerDay: 0.01, DaysToFull: 61.8},
		}}, "", false),
		reading("disk_usage", sensor.DiskUsagePayload{Scans: []sensor.DiskScan{{Mount: "C:",
			Result: diskuse.Result{System: []diskuse.File{{Name: "pagefile.sys", Bytes: 40 << 30}}}}}}, "info", false),
		reading("docker_disk", sensor.DockerDiskPayload{TotalReclaimableGB: 12.3}, "info", false),
	)
	c := must(t, got, "disk", "disk.low", "C: has 18 GB free of 463 GB, under the 20 GB Windows needs", "median day of the last 12 it gains 2.0 GB", "full in about 9.2 days",
		"follows below", "pagefile.sys alone is 40 GB", "Docker reports 12 GB reclaimable")
	if strings.Contains(c.Says, "E:") || strings.Contains(c.Says, "%") {
		t.Errorf("E: mentioned, or a percentage: %q", c.Says)
	}
	if c.Severity != "warning" || c.Response != "describe_only" {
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
	got := settle(reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "C:", TotalGB: 100, FreeGB: 20.1}}}, "info", false))
	if _, ok := got["disk"]; ok {
		t.Error("20.1 GB free is above the floor")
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

func TestDiskLowDoesNotProjectFromFewDays(t *testing.T) {
	got := settle(lowC(), reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
		{Mount: "C:", DeltaPct: 0.4, OverHours: 70, Days: 3, MedianPctPerDay: 0.1}}}, "", false))
	c := must(t, got, "disk", "disk.low", "moved +1.9 GB over the last 2.9 days, too short to project")
	if strings.Contains(c.Says, "full in") {
		t.Errorf("projected from three days: %q", c.Says)
	}
}

func TestDiskLowSaysWhenItIsNotFilling(t *testing.T) {
	got := settle(lowC(), reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
		{Mount: "C:", DeltaPct: -2.5, OverHours: 300, Days: 12, MedianPctPerDay: -0.01}}}, "", false))
	must(t, got, "disk", "disk.low", "not filling: its median day of the last 12 added nothing")
}

func TestDiskFilling(t *testing.T) {
	disk := reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "C:", TotalGB: 400, FreeGB: 60}}}, "info", false)
	trend := func(days int, toFull float64) sensor.Reading {
		return reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
			{Mount: "C:", Days: days, MedianPctPerDay: 0.5, DaysToFull: toFull}}}, "", false)
	}
	c := must(t, settle(disk, trend(20, 25)), "disk_growth", "disk.filling", "60 GB free", "median day of the last 20 it gains 2.0 GB", "full in about 25.0 days")
	if c.Severity != "warning" {
		t.Errorf("severity %s", c.Severity)
	}
	if c := must(t, settle(disk, trend(20, 4)), "disk_growth", "disk.filling"); c.Severity != "critical" {
		t.Errorf("full in 4 days is %s", c.Severity)
	}
	for name, r := range map[string]sensor.Reading{"three days is not a trend": trend(3, 2), "beyond the 30-day horizon": trend(20, 31)} {
		if _, ok := settle(disk, r)["disk_growth"]; ok {
			t.Error(name)
		}
	}
}

func TestDiskJump(t *testing.T) {
	disk := reading("disk", sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "C:", TotalGB: 463, FreeGB: 44}}}, "info", false)
	day := func(pct float64) sensor.Reading {
		return reading("disk_growth", sensor.DiskGrowthPayload{Points: []sensor.GrowthPoint{
			{Mount: "C:", Days: 20, MedianPctPerDay: 0, DayPct: pct}}}, "", false)
	}
	c := must(t, settle(disk, day(5)), "disk_growth", "disk.jump", "C: lost 23 GB since yesterday; 44 GB left, plenty.")
	if c.Severity != "info" {
		t.Errorf("a big day on a roomy drive is %s", c.Severity)
	}
	if _, ok := settle(disk, day(4))["disk_growth"]; ok {
		t.Error("18.5 GB is under the 20 GB jump")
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
	if c := got["uptime"]; !c.Quiet || c.Rule != "uptime.reboot" {
		t.Fatalf("routine reboot would interrupt the operator: %+v", c)
	}
	if c := got["updates_pending"]; !c.Quiet || c.Rule != "updates.with_reboot" {
		t.Errorf("updates not folded into the restart: %+v", c)
	}
	// The queue alone is routine maintenance too.
	got = settle(reading("uptime", sensor.UptimePayload{UptimeHours: 5}, "info", false), upd)
	if _, ok := got["uptime"]; ok {
		t.Error("no restart pending, but uptime spoke")
	}
	if c := got["updates_pending"]; !c.Quiet || c.Rule != "updates.waiting" {
		t.Fatalf("routine updates would send mail: %+v", c)
	}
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

func TestUnreadSensorsAreLeftAlone(t *testing.T) {
	// A payload that WOULD fire, on a reading marked failed.
	failed := lowC()
	failed.OK = false
	if got := settle(failed); len(got) != 0 {
		t.Errorf("a failed reading was reasoned about: %+v", got)
	}
}

func TestEveryRuleIsDocumentedAndSpeaksForARealSensor(t *testing.T) {
	// disk_growth and the managed services exist only once configured.
	sensor.Configure(sensor.Settings{CalibreEnabled: true, ImmichDir: t.TempDir(), CheckImmichReleases: true,
		DiskHistory: func(context.Context, int) ([]sensor.DiskSample, error) { return nil, nil }})
	sensor.Register(sensor.IdentityBackup{State: t.TempDir()}) // cmd/ghost does this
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

func desktop(engine string, sigs ...sensor.Signature) sensor.Reading {
	return reading("docker_desktop", sensor.DockerDesktopPayload{Installed: true, AppRunning: true, Engine: engine,
		ClientVersion: "29.9.3", BundledCLI: "29.9.3", Signatures: sigs}, "warning", engine != sensor.EngineOK)
}

// The day it happened: the log's "pausing VM failed" names the cause and
// the remedy, and docker.stopped no longer proposes starting an app that
// is already running.
func TestDesktopPauseHung(t *testing.T) {
	at := time.Date(2026, 12, 10, 2, 26, 51, 0, time.UTC)
	got := settle(desktop(sensor.EngineUnreachable,
		sensor.Signature{ID: "pause_failed", Count: 1, First: at, Last: at},
		sensor.Signature{ID: "engine_no_route", Count: 300, First: at, Last: at}),
		reading("docker_state", sensor.DockerStatePayload{DaemonDown: true}, "info", false))
	c := must(t, got, "docker_desktop", "docker_desktop.paused_hung", "Resource Saver tried to pause the Linux VM",
		at.Local().Format("15:04 on Jan 2"), "turning Resource Saver off")
	if c.Response != "restart_docker_desktop" || c.Severity != "warning" {
		t.Errorf("%s %s", c.Response, c.Severity)
	}
	if s := got["docker_state"]; !s.Quiet {
		t.Errorf("docker.stopped spoke while the app runs: %+v", s)
	}
}

func TestDesktopVMSilent(t *testing.T) {
	at := time.Date(2026, 12, 10, 2, 26, 0, 0, time.UTC)
	got := settle(desktop(sensor.EngineUnreachable, sensor.Signature{ID: "engine_no_route", Count: 40, First: at, Last: at},
		sensor.Signature{ID: "vm_no_answer", Count: 2, First: at.Add(time.Hour), Last: at.Add(time.Hour)}))
	must(t, got, "docker_desktop", "docker_desktop.vm_silent", "42 requests to its Linux VM going unanswered")
}

// No signature a rule knows: left for the worker bee.
func TestDesktopUnknownCauseGoesToTheModel(t *testing.T) {
	if _, ok := settle(desktop(sensor.EngineUnreachable))["docker_desktop"]; ok {
		t.Error("a rule settled an engine failure it has no cause for")
	}
	if _, ok := settle(desktop(sensor.EngineOK))["docker_desktop"]; ok {
		t.Error("a healthy Docker Desktop was spoken about")
	}
}

func TestDesktopCLIShadowed(t *testing.T) {
	r := reading("docker_desktop", sensor.DockerDesktopPayload{Installed: true, AppRunning: true, Engine: sensor.EngineOK,
		ClientVersion: "20.10.10", ClientPath: `E:\docker\docker.exe`, BundledCLI: "29.9.3"}, "info", false)
	c := must(t, settle(r), "docker_desktop", "docker_desktop.cli_shadowed", "version 20.10.10", `E:\docker\docker.exe`, "29.9.3")
	if c.Severity != "info" {
		t.Error(c.Severity)
	}
}

func TestDesktopSaverRisk(t *testing.T) {
	at := time.Date(2026, 12, 10, 13, 9, 42, 0, time.UTC)
	p := sensor.DockerDesktopPayload{Installed: true, AppRunning: true, Engine: sensor.EngineOK, ResourceSaver: true,
		Signatures: []sensor.Signature{{ID: "pause_failed", Count: 2, First: at.Add(-11 * time.Hour), Last: at}}}
	must(t, settle(reading("docker_desktop", p, "info", false)), "docker_desktop", "docker_desktop.saver_risk",
		"hung the Linux VM 2 time(s)", at.Local().Format("15:04 on Jan 2"), "still on")
	p.ResourceSaver = false
	if _, ok := settle(reading("docker_desktop", p, "info", false))["docker_desktop"]; ok {
		t.Error("spoke about Resource Saver after it was turned off")
	}
}

func TestStaleBackupIsSaid(t *testing.T) {
	ago := func(days int, connected bool) sensor.Reading {
		r := reading("identity_backup", map[string]any{"destinations": 1, "connected": connected, "last_verified": time.Now().AddDate(0, 0, -days).UTC().Format(time.RFC3339)}, "info", false)
		r.TakenAt = time.Now()
		return r
	}
	c := must(t, settle(ago(15, false)), "identity_backup", "backup.stale", "15 days ago")
	if c.Severity != "warning" || !strings.Contains(c.Says, "not connected") {
		t.Errorf("%+v", c)
	}
	if got := settle(ago(3, false)); len(got) != 0 {
		t.Errorf("a fresh backup was called stale: %+v", got)
	}
	if got := settle(reading("identity_backup", map[string]any{"destinations": 0, "last_verified": ""}, "info", false)); len(got) != 0 {
		t.Errorf("nobody set up a backup, and it was called stale: %+v", got)
	}
}
