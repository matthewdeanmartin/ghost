package ghost

import (
	"context"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func TestInventoryChoicesReachMailAndProposalOnlyWhenChosen(t *testing.T) {
	for _, choice := range []string{"keep", "send", "propose"} {
		t.Run(choice, func(t *testing.T) {
			var asked []string
			g, st := noteGhost(t, `{"assessment":"The missing photo service explains why the endpoint is down.","decision":"`+choice+`"}`, &asked)
			g.Cfg.Reflection.Enabled = false
			ctx := context.Background()
			p := inventory.Snapshot{Project: inventory.Immich, Expected: map[string]int{"photos": 1}, Running: map[string]int{}}
			g = withReadings(g, fixed{"immich_inventory", sensor.Reading{Payload: p, Severity: "info"}}, fixed{"immich", sensor.Reading{Payload: sensor.ImmichPayload{}, Severity: "info"}})
			out, err := g.Run(ctx, "manual")
			if err != nil {
				t.Fatal(err)
			}
			if len(asked) != 1 || !strings.Contains(asked[0], "Service endpoint: not answering") {
				t.Fatal(asked)
			}
			want := 1
			if choice == "keep" {
				want = 0
			}
			if out.Findings != want {
				t.Fatal(out)
			}
			if choice != "keep" && out.Letters != 1 {
				t.Fatal("missing letter", out)
			}
			proposals, err := st.ServiceProposals(ctx, "restart_immich")
			if err != nil || (len(proposals) == 1) != (choice == "propose") {
				t.Fatal(proposals, err)
			}
			out, err = g.Run(ctx, "manual")
			if err != nil || len(asked) != 1 || out.Findings != 0 {
				t.Fatal("same issue repeated", out, asked, err)
			}
		})
	}
}
func TestInventoryExtraReplicaCannotSelectRepair(t *testing.T) {
	p := inventory.Snapshot{Project: inventory.Immich, Expected: map[string]int{"photos": 1}, Running: map[string]int{"photos": 2}}
	endpoint, repair := inventoryImpact(p, []sensor.Reading{{Sensor: "immich", OK: true, Payload: sensor.ImmichPayload{Answering: true}}})
	if endpoint != "answering" || repair != "" {
		t.Fatal(endpoint, repair)
	}
	if _, err := (inventory.Review{Repair: repair}).Parse(`{"assessment":"Try removing it.","decision":"propose"}`); err == nil {
		t.Fatal("unoffered action")
	}
	r, err := (inventory.Review{}).Parse(`{"decision":"keep","assessment":"The library still answers.\n  Is the extra worker intentional?"}`)
	if err != nil || r.Assessment != "The library still answers. Is the extra worker intentional?" || r.Decision != "keep" {
		t.Fatal("ordinary formatting changed the outcome", r, err)
	}
}

func TestRecoveredInventoryKeepsEndpointFaultSeparate(t *testing.T) {
	ctx := context.Background()
	var asked []string
	g, _ := noteGhost(t, `{"assessment":"Keep this in the log.","decision":"keep"}`, &asked)
	g.Cfg.Reflection.Enabled = false
	snap := inventory.Snapshot{Project: inventory.Immich, Expected: map[string]int{"photos": 1}, Running: map[string]int{}}
	check := func() Outcome {
		t.Helper()
		g = withReadings(g, fixed{"immich_inventory", sensor.Reading{Payload: snap, Severity: "info"}}, fixed{"immich", sensor.Reading{Payload: sensor.ImmichPayload{}, Severity: "info"}})
		out, err := g.Run(ctx, "manual")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if check().Findings != 0 {
		t.Fatal("quiet opening sent a finding")
	}
	snap.Running["photos"] = 1
	out := check()
	if out.Ruled != 1 || len(asked) != 2 || !strings.Contains(asked[1], "Inventory issue: recovered") || !strings.Contains(asked[1], "Service endpoint: not answering") {
		t.Fatal(out, asked)
	}
	if len(findingsOf(t, g.Store, "immich.not_answering")) != 1 {
		t.Fatal("unanswered service lost when inventory recovered")
	}
	check()
	if len(asked) != 2 {
		t.Fatal("recovery notification repeated")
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
