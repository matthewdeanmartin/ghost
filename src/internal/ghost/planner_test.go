package ghost

import (
	"context"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"os"
	"strings"
	"testing"
	"time"
)

type plannedSensor struct {
	fixed
	tier sensor.Tier
	fail bool
}

func (p *plannedSensor) Tier() sensor.Tier { return p.tier }
func (p *plannedSensor) Read(ctx context.Context) sensor.Reading {
	r := p.fixed.Read(ctx)
	r.OK = !p.fail
	return r
}
func TestScheduledObservationsAcrossWakings(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, st := noteGhost(t, "", &asked)
	g.Cfg.Machine.Profile = "go-only"
	g.AllTiers = false
	src := g.Source.Sensors()
	daily := &plannedSensor{fixed: fixed{name: "daily"}, tier: sensor.Tier2}
	alternate := &plannedSensor{fixed: fixed{name: "alternate"}, tier: sensor.Tier1}
	retry := &plannedSensor{fixed: fixed{name: "retry"}, tier: sensor.Tier2, fail: true}
	manual := &plannedSensor{fixed: fixed{name: "probe"}, tier: sensor.OnDemand}
	g.Source = fixedSource{src[0], daily, alternate, retry, manual}
	for i, want := range []int{4, 2, 2} {
		out, e := g.Run(ctx, "schedule")
		if e != nil || out.Readings != want || i == 0 && out.Status != "partial" {
			t.Fatalf("run %d %+v %v", i, out, e)
		}
		retry.fail = false
	}
	plan, e := st.LatestPlan(ctx)
	if e != nil || len(plan) < 5 || plan[1].State != "deferred" || plan[2].State != "done" {
		t.Fatalf("%v %v", plan, e)
	}
	if len(asked) != 0 {
		t.Fatal("go-only generated text")
	}
	g.AllTiers = true
	if out, e := g.Run(ctx, "manual"); e != nil || out.Readings != 5 {
		t.Fatal(out, e)
	}
	daily.fail = true
	g.Source = fixedSource{daily}
	if out, e := g.Run(ctx, "manual"); e == nil || out.Status != "failed" {
		t.Fatal(out, e)
	}
}
func TestWeeklyDeliveryAndDigestIndependent(t *testing.T) {
	g, _ := reckonGhost(t, "bad")
	ctx := context.Background()
	path, e := g.Reckon(ctx, "r1")
	if path == "" || e == nil || g.ReckoningDue() {
		t.Fatal("fallback mail should settle delivery", path, e)
	}
	if _, e := os.Stat(g.digestPath()); !os.IsNotExist(e) {
		t.Fatal("unexpected digest")
	}
	records, err := g.Store.Wakings(ctx, 2)
	if err != nil || len(records) != 1 {
		t.Fatalf("weekly transcript: %+v %v", records, err)
	}
	w, attempts, err := g.Store.Waking(ctx, records[0].ID)
	if err != nil || w.RunID != "r1" || w.Sensor != "reckoning" || w.Ended.IsZero() || w.Attempts != 2 || len(attempts) != 2 {
		t.Fatalf("weekly transcript: %+v %d attempts %v", w, len(attempts), err)
	}
	for _, a := range attempts {
		if a.Accepted || a.Raw != "bad" || a.Reason == "" {
			t.Fatalf("lost rejected reply: %+v", a)
		}
	}
	if g.digestRetry(ctx) {
		t.Fatal("retry needs backoff")
	}
}
func TestResumeAfterMailRename(t *testing.T) {
	g, _ := reckonGhost(t, "unused")
	ctx := context.Background()
	l := store.PendingLetter{RunID: "r1", MessageID: "fixed", Subject: "[ghost] the week", Body: []byte("exact bytes")}
	if e := g.Store.QueueLetter(ctx, l); e != nil {
		t.Fatal(e)
	}
	p, e := g.Mail.PublishQueued(l.MessageID, l.Body)
	if e != nil {
		t.Fatal(e)
	}
	for range 2 {
		if e = g.DrainMail(ctx); e != nil {
			t.Fatal(e)
		}
	}
	ls, e := g.Store.RecentLetters(ctx, 10)
	if e != nil || len(ls) != 1 || ls[0].Path != p || g.ReckoningDue() {
		t.Fatal(ls, e)
	}
}
func TestWakingAvailability(t *testing.T) {
	g, _ := reckonGhost(t, "unused")
	ctx := context.Background()
	s := g.Store
	start := time.Now()
	for i := 0; i <= 25; i++ {
		if e := s.Pulse(ctx, start.Add(time.Duration(i)*5*time.Minute), true); e != nil {
			t.Fatal(e)
		}
	}
	if !s.ScheduleLate(ctx, start.Add(125*time.Minute), 1) {
		t.Fatal("missed eligible intervals")
	}
	for _, shift := range []time.Duration{24 * time.Hour, 48 * time.Hour} {
		now := start.Add(shift)
		s.Pulse(ctx, now, true)
		if s.ScheduleLate(ctx, now, 1) {
			t.Fatal("offline gap counted")
		}
	}
	if _, e := s.StartJob(ctx, "r1", "scan", "test", "running", ""); e != nil {
		t.Fatal(e)
	}
	if e := s.RecoverJobs(ctx); e != nil {
		t.Fatal(e)
	}
	jobs, e := s.LatestPlan(ctx)
	if e != nil || len(jobs) != 1 || !strings.Contains(jobs[0].State, "interrupted") {
		t.Fatal(jobs, e)
	}
}
