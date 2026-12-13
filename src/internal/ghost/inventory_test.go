package ghost

import (
	"context"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestInventoryChangesAloneDoNotWakeGhost(t *testing.T) {
	var asked []string
	g, st := noteGhost(t, "", &asked)
	g.Cfg.Reflection.Enabled = false
	ctx := context.Background()
	if err := st.StartRun(ctx, "previous", "manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsertLetter(ctx, store.Letter{RunID: "previous", MessageID: "prior", Path: "prior"}); err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{0, 1, 3, 1} {
		snap := inventory.Snapshot{Project: inventory.Immich, Expected: map[string]int{"photos": 1}, Running: map[string]int{"photos": count}}
		g = withReadings(g, fixed{"immich_inventory", sensor.Reading{Payload: snap, Severity: "info", Interesting: true}},
			fixed{"immich", sensor.Reading{Payload: sensor.ImmichPayload{Answering: true}, Severity: "info"}})
		out, err := g.Run(ctx, "manual")
		if err != nil || len(asked) > 0 || out.Findings != 0 || out.Letters != 0 {
			t.Fatalf("count %d: %+v asked=%v err=%v", count, out, asked, err)
		}
	}
	proposals, err := st.ServiceProposals(ctx, "restart_immich")
	if err != nil || len(proposals) != 0 {
		t.Fatal(proposals, err)
	}
}

func TestInventoryOnlyCollectedOnRequest(t *testing.T) {
	g := Ghost{}
	if g.tierDue((sensor.ComposeInventory{}).Tier(), "inventory") == "" {
		t.Fatal("inventory scheduled")
	}
	g.AllTiers = true
	if g.tierDue((sensor.ComposeInventory{}).Tier(), "inventory") != "" {
		t.Fatal("inventory unavailable")
	}
}

func TestUnmeasuredInventoryDoesNotCountAsHealthy(t *testing.T) {
	var asked []string
	g, _ := noteGhost(t, "", &asked)
	g.Cfg.Reflection.Enabled = false
	g = withReadings(g, fixed{"immich_inventory", sensor.Reading{Payload: inventory.Snapshot{Project: inventory.Immich, Unknown: "engine unavailable"}, Severity: "info"}})
	out, err := g.Run(context.Background(), "manual")
	if err != nil || len(asked) != 0 || out.Findings != 0 || out.Quiet != 0 || out.Readings != 1 {
		t.Fatal(out, asked, err)
	}
}
