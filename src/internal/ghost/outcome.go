package ghost

// CHECKING THE RESULT AFTER ACTING (S42). The wake-up after an action reads
// the sensor the action was meant to change and says whether it worked. Go
// decides; no model is asked. See spec/sprints/S42-verify-after-acting.md.

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/inventory"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// outcomeWindow is how long an action waits for a reading of its sensor
// before its verdict is "unknown".
const outcomeWindow = 24 * time.Hour

// outcomeCheck reads one sensor's payload and says whether an action worked,
// with the evidence in Go's words.
type outcomeCheck struct {
	sensor string
	judge  func(sensor.Reading) (worked bool, evidence string)
}

var outcomeChecks = map[string]outcomeCheck{
	"restart_calibre_web": {"calibre_web", func(r sensor.Reading) (bool, string) {
		p, ok := r.Payload.(sensor.CalibrePayload)
		if ok && p.Running && p.Answering && !p.Exposed {
			return true, "Calibre-Web is running and its local sign-in page answers"
		}
		return false, "Calibre-Web did not return to a healthy, local-only state"
	}},
	restartDockerDesktopAction: {"docker_desktop", func(r sensor.Reading) (bool, string) {
		p, _ := r.Payload.(sensor.DockerDesktopPayload)
		switch {
		case !p.AppRunning:
			return false, "Docker Desktop is not running"
		case p.Engine == "ok":
			return true, "the engine answers"
		}
		return false, "the app is up and the engine is " + engineWord(p.Engine)
	}},
	"start_docker": {"docker_state", func(r sensor.Reading) (bool, string) {
		p, _ := r.Payload.(sensor.DockerStatePayload)
		if p.Available && !p.DaemonDown {
			return true, fmt.Sprintf("Docker answers: %d container(s) running", p.Running)
		}
		return false, "Docker is not answering"
	}},
	"restart_immich": {"immich", func(r sensor.Reading) (bool, string) {
		p, _ := r.Payload.(sensor.ImmichPayload)
		missing := p.Missing()
		switch {
		case p.DockerDown:
			return false, "Docker is not running, so Immich cannot be"
		case len(missing) == 0 && p.Answering:
			return true, "all three containers run and the server answers"
		case len(missing) == 0:
			return false, "its containers run but the server does not answer"
		}
		return false, "not running: " + strings.Join(missing, ", ")
	}},
	"docker_prune_build_cache": {"docker_disk", func(r sensor.Reading) (bool, string) {
		p, _ := r.Payload.(sensor.DockerDiskPayload)
		if p.DaemonDown {
			return false, "Docker is not running"
		}
		if p.BuildCache.ReclaimableGB < 0.1 {
			return true, "the build cache is empty"
		}
		return false, fmt.Sprintf("%.1f GB of build cache is still reclaimable", p.BuildCache.ReclaimableGB)
	}},
}

func engineWord(e string) string {
	if e == "" {
		return "unknown"
	}
	return e
}

// acted reports whether a done note says the action was carried out.
func acted(note string) bool {
	n := strings.TrimSpace(note)
	return n != "" && !strings.HasPrefix(n, "refused") && !strings.HasPrefix(n, "not needed")
}

// checkOutcomes gives a verdict on each action done before this run began
// that has none yet, from this run's readings. It returns the verdicts that
// should be said, as conclusions on the sensor read.
func (g *Ghost) checkOutcomes(ctx context.Context, runID string, began time.Time, perceived []taken) []ruledReading {
	if g.IsSimulated() || g.Store == nil {
		return nil
	}
	ps, err := g.Store.Proposals(ctx, false, 500)
	if err != nil {
		g.logf("outcomes: %v", err)
		return nil
	}
	checked, err := g.Store.ActionChecks(ctx)
	if err != nil {
		g.logf("outcomes: %v", err)
		return nil
	}
	read := map[string]taken{}
	for _, t := range perceived {
		read[t.r.Sensor] = t
	}
	var out []ruledReading
	for _, p := range ps {
		chk, known := outcomeChecks[p.Action]
		if !known || !acted(p.DoneNote) {
			continue
		}
		if _, done := checked[p.ID]; done {
			continue
		}
		at, err := time.Parse(time.RFC3339, p.DoneAt)
		if err != nil || !at.Before(began) {
			continue // done during this run: the next one checks it
		}
		var verdict, evidence string
		t, have := read[chk.sensor]
		switch {
		case have && t.r.OK:
			worked, ev := serviceOutcome(p.Action, chk, t.r, read)
			verdict, evidence = "failed", ev
			if worked {
				verdict = "worked"
			}
		case time.Since(at) > outcomeWindow:
			verdict, evidence = "unknown", "no reading came in the day after"
		default:
			continue // wait for a wake-up that reads the sensor
		}
		if err := g.Store.AddActionCheck(ctx, store.ActionCheck{ProposalID: p.ID, RunID: runID,
			Verdict: verdict, Evidence: evidence}); err != nil {
			g.logf("outcomes: proposal %d: %v", p.ID, err)
			continue
		}
		out = append(out, ruledReading{t: t, c: outcomeConclusion(p, at, chk.sensor, verdict, evidence)})
	}
	return out
}

// A service check can answer even while its inventory is short of replicas.
func serviceOutcome(action string, chk outcomeCheck, reading sensor.Reading, readings map[string]taken) (bool, string) {
	name := ""
	switch action {
	case "restart_immich":
		name = "immich_inventory"
	case "restart_calibre_web":
		name = "calibre_inventory"
	default:
		return chk.judge(reading)
	}
	snap, ok := readings[name].r.Payload.(inventory.Snapshot)
	if !ok {
		return chk.judge(reading)
	} // Historical samples predate service inventory.
	worked, ev := chk.judge(reading)
	if health, ok := reading.Payload.(sensor.ImmichPayload); ok {
		worked = !health.DockerDown && health.Answering && health.Unhealthy() == ""
		if worked {
			ev = "Immich answers and its containers report no unhealthy checks"
		} else {
			ev = "Immich has not returned to healthy service"
		}
	}
	if !snap.Known() {
		return worked, ev + "; replica inventory unmeasured"
	}
	if missing := snap.MissingReplicas(); len(missing) > 0 {
		return false, "still short of declared replicas: " + strings.Join(missing, ", ")
	}
	return worked, ev
}

func outcomeConclusion(p store.Proposal, at time.Time, sensorName, verdict, evidence string) expert.Conclusion {
	what := p.Action
	if spec, ok := runbook.Spec(p.Action); ok && spec.Summary != "" {
		what = spec.Summary
	}
	when := at.Local().Format("Jan 2 15:04")
	c := expert.Conclusion{Rule: "outcome." + p.Action, Sensor: sensorName, Severity: "info",
		Because: []string{sensorName + ": " + evidence}}
	switch verdict {
	case "worked":
		c.Says = fmt.Sprintf("It worked: at %s I did this: %s. Now %s.", when, what, evidence)
	case "failed":
		c.Severity = "warning"
		c.Says = fmt.Sprintf("It did not work: at %s I did this: %s. Now %s.", when, what, evidence)
	default:
		c.Says = fmt.Sprintf("I can't tell whether it worked: at %s I did this: %s, and %s.", when, what, evidence)
	}
	return c
}

// restartBlocked reports why the ghost must not restart Docker Desktop on its
// own: its last restart failed and the engine has not answered since.
func (g *Ghost) restartBlocked(ctx context.Context) string {
	c, ok, err := g.Store.LatestCheckOf(ctx, restartDockerDesktopAction)
	if err != nil || !ok || c.Verdict != "failed" {
		return ""
	}
	since, err := time.Parse(time.RFC3339, c.CheckedAt)
	if err != nil {
		return ""
	}
	ps, err := g.Store.PayloadsSince(ctx, "docker_desktop", 30, 2000)
	if err != nil {
		return ""
	}
	for _, tp := range ps {
		var d sensor.DockerDesktopPayload
		if tp.At.After(since) && json.Unmarshal(tp.Payload, &d) == nil && d.Engine == "ok" {
			return ""
		}
	}
	p, err := g.Store.Proposal(ctx, c.ProposalID)
	when := "last time"
	if err == nil {
		if at, err := time.Parse(time.RFC3339, p.DoneAt); err == nil {
			when = "at " + at.Local().Format("Jan 2 15:04")
		}
	}
	return fmt.Sprintf(". I restarted Docker Desktop %s and the engine did not come back, so I won't restart it again; this one is yours", when)
}
