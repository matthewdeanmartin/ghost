package ghost

import (
	"context"
	"errors"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func (g *Ghost) inventoryScope() string {
	if g.IsSimulated() {
		return "fixture:" + g.Simulated.Name
	}
	return "live"
}

func inventoryImpact(s inventory.Snapshot, readings []sensor.Reading) (endpoint, repair string) {
	endpoint = "unmeasured"
	for _, r := range readings {
		if !r.OK {
			continue
		}
		var answering, canRepair bool
		switch p := r.Payload.(type) {
		case sensor.ImmichPayload:
			if s.Project != inventory.Immich || r.Sensor != "immich" || p.DockerDown {
				continue
			}
			answering = p.Answering
			canRepair = true
		case sensor.CalibrePayload:
			if s.Project != inventory.Books || r.Sensor != "calibre_web" || p.DockerDown {
				continue
			}
			answering = p.Answering
			canRepair = !p.Exposed
		default:
			continue
		}
		endpoint = "not answering"
		if answering {
			endpoint = "answering"
		}
		if canRepair {
			for _, name := range s.MissingReplicas() {
				if s.Project == inventory.Immich {
					repair = "restart_immich"
				} else if name == "calibre-web" {
					repair = "restart_calibre_web"
				}
			}
		}
		return
	}
	return
}

func (g *Ghost) inventoryDecision(ctx context.Context, r sensor.Reading, v inventory.Review) (finding.Result, model.Usage, Byline, bool, error) {
	if g.Model == nil {
		return finding.Result{}, model.Usage{}, Byline{}, false, errors.New("inventory review awaits the local model")
	}
	var d inventory.Reply
	client := *g.Model
	client.MaxTokens = inventory.ReviewTokens
	raw, by, err := g.completeWakingWith(ctx, &client, r.Sensor, v.Messages(g.Cfg.Correspondent()), v.Grammar(), 2, func(raw string) error {
		var err error
		d, err = v.Parse(raw)
		return err
	})
	out := finding.Result{Sensor: r.Sensor, Severity: r.Severity, Body: d.Assessment, Quiet: d.Decision == "keep", Response: d.Decision}
	if d.Decision == "propose" {
		out.Action = v.Repair
	}
	return out, raw.Usage, by, errors.Is(err, model.ErrVoid), err
}
