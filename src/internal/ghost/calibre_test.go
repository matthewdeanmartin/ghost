package ghost

import (
	"context"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func TestCalibreActsOnFreshApprovalOnceInProduction(t *testing.T) {
	g, _ := dockerGhost(t)
	g.Cfg.Books.Enabled = true
	ctx := context.Background()
	readings := []sensor.Reading{
		{Sensor: "calibre_web", OK: true, Payload: sensor.CalibrePayload{}},
		{Sensor: "memory", OK: true, Payload: sensor.MemoryPayload{CommitPct: 50}},
	}
	calls := 0
	repair := func(context.Context) string { calls++; return "started: test" }
	if ok, err := g.proposeService(ctx, "r1", 0, "restart_calibre_web", "test"); err != nil || !ok {
		t.Fatal(ok, err)
	}
	g.applyCalibre(ctx, readings, repair)
	p := decide(t, g, "approved")
	g.Cfg.Realm = config.RealmCanary
	g.applyCalibre(ctx, readings, repair)
	g.Cfg.Realm = config.RealmProd
	g.applyCalibre(ctx, readings[:1], repair)
	if calls != 0 {
		t.Fatal("repair before production approval and both readings")
	}
	g.applyCalibre(ctx, readings, repair)
	g.applyCalibre(ctx, readings, repair)
	done, err := g.Store.Proposal(ctx, p.ID)
	if err != nil || calls != 1 || done.DoneNote != "started: test" {
		t.Fatal(calls, done, err)
	}
}
