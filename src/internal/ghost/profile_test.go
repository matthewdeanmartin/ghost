package ghost

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestProfileSaysWhatIsKnownAndWhatIsNot(t *testing.T) {
	ctx := context.Background()
	g, st := pageGhost(t, "", new([]string))
	at := time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	keep := func(name string, ok bool, why string, payload any) {
		raw, _ := json.Marshal(payload)
		if _, err := st.InsertReading(ctx, store.Reading{RunID: "before", Sensor: name, TakenAt: at, OK: ok, Err: why, Payload: string(raw)}); err != nil {
			t.Fatal(err)
		}
	}
	keep("disk", true, "", sensor.DiskPayload{Volumes: []sensor.Volume{{Mount: "Q:", FreeGB: 5, TotalGB: 100}}})
	keep("uptime", true, "", sensor.UptimePayload{OS: "TestOS", BootTime: "2031-02-03T04:05:06Z"})
	keep("smart", true, "", sensor.SmartPayload{Reason: "no drive here reports its health"})
	keep("battery_health", true, "", sensor.BatteryHealthPayload{HasBattery: true, HealthPct: 71})
	keep("service_list", false, "the list timed out", nil)
	yes := true
	g.Cfg.Machine.Docker = &yes
	keep("docker_state", true, "", sensor.DockerStatePayload{Available: true, Containers: []sensor.Container{{Name: "photos", State: "exited"}, {Project: "security-lab", State: "running", Redacted: true}}})

	fact := func(p hub.Profile, what string) hub.Fact {
		i := slices.IndexFunc(p.Facts, func(f hub.Fact) bool { return f.What == what })
		if i < 0 {
			t.Fatalf("nothing about %s in %+v", what, p.Facts)
		}
		return p.Facts[i]
	}
	p := g.Profile(ctx)
	if f := fact(p, "disk space"); !f.Known || f.Value != "Q: 5 of 100 GB free" || f.At != at.Format(time.RFC3339) {
		t.Fatalf("%+v", f)
	}
	if f := fact(p, "drive health"); f.Known || f.Value != "no drive here reports its health" {
		t.Fatalf("%+v", f)
	}
	if f := fact(p, "services"); f.Known || f.Value != "the list timed out" {
		t.Fatalf("%+v", f)
	}
	if f := fact(p, "backups"); f.Known {
		t.Fatalf("%+v", f)
	}
	if f := fact(p, "awake"); !strings.Contains(f.Value, "ran on 1 of the last 1 days") {
		t.Fatalf("%+v", f)
	}
	if raw, _ := json.Marshal(p.Services); p.OS != "TestOS" || len(p.Services) != 2 || strings.Contains(string(raw), "security-lab") {
		t.Fatalf("%+v", p)
	}

	keep("identity_backup", true, "", map[string]any{"destinations": 1, "connected": false, "last_verified": "2031-01-01T00:00:00Z"})
	if f := fact(g.Profile(ctx), "backup drive"); !strings.Contains(f.Value, "Last verified 2031-01-01") || !strings.Contains(f.Value, "not connected") {
		t.Fatalf("%+v", f)
	}
}

// What a waking measures goes out in that waking, even with no case to send.
func TestWakingSendsWhatItMeasured(t *testing.T) {
	g, _ := pageGhost(t, "The disk hums.", new([]string))
	g.Source = fixedSource{lowDisk(12)}
	f := &fakeHub{seen: time.Now().UTC().Format(time.RFC3339)}
	g.Hub = f.serve(t)
	if _, err := g.Run(context.Background(), "manual"); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(f.calls[len(f.calls)-1]["profile"])
	if !strings.Contains(string(raw), "12 of ") {
		t.Fatalf("%s", raw)
	}
}

func TestUnreadDriveDoesNotSettleItsCase(t *testing.T) {
	ctx := context.Background()
	g, st := pageGhost(t, "", new([]string))
	read := func(p sensor.SmartPayload) {
		sev, interesting := p.Classify()
		g.casesFrom(ctx, []taken{{r: sensor.Reading{Sensor: "smart", OK: true, Payload: p, Severity: sev, Interesting: interesting}}}, nil)
	}
	read(sensor.SmartPayload{Available: true, Drives: []sensor.SmartDrive{{Model: "Fictional", Assessment: "SMART predicts a failure"}}})
	if c := only(t, st); c.Severity != finding.SevCritical || !strings.Contains(c.Title, "Fictional") {
		t.Fatalf("%+v", c)
	}
	read(sensor.SmartPayload{Reason: "timed out"})
	if c := only(t, st); c.Status != store.CaseOpen {
		t.Fatal("a drive nobody could ask was called healthy")
	}
	read(sensor.SmartPayload{Available: true, Drives: []sensor.SmartDrive{{Model: "Fictional", Assessment: "Healthy"}}})
	if c := only(t, st); c.Status != store.CaseFixed {
		t.Fatal(c.Status)
	}
}
