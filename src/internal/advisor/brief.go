// Package advisor accepts only categorical questions about specific readings.
// No local conversation or model-supplied arguments cross this boundary.
package advisor

import (
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// A sealed set of observations. Never serialize an arbitrary reading.
type Brief struct {
	gpu   bool
	facts []string
}

func Preflight(r sensor.Reading) (Brief, bool) {
	var b Brief
	if !r.OK || !r.Interesting || r.Err != "" {
		return b, false
	}
	switch p := r.Payload.(type) {
	case sensor.HarnessPayload:
		if r.Sensor != "harness" || r.Severity != "warning" {
			return b, false
		}
		if severity, interesting := p.Classify(); !interesting || severity != "warning" {
			return b, false
		}
		if p.ScheduleLate {
			b.facts = append(b.facts, "Scheduled work is late across available intervals.")
		}
		if !p.SiteUp {
			b.facts = append(b.facts, "The local admin site did not answer.")
		}
		if p.WALMB > sensor.WALWarnMB {
			b.facts = append(b.facts, "The database write-ahead log is unusually large.")
		}
		for _, l := range p.Logs {
			if l.MB > sensor.LogWarnMB {
				b.facts = append(b.facts, "A monitored log exceeds its size threshold.")
				break
			}
		}
		var missing, failed, idle bool
		for _, task := range p.Tasks {
			switch {
			case !task.Registered:
				missing = true
			case strings.HasPrefix(task.Verdict, "failed"):
				failed = true
			case task.Name == sensor.TaskModel && strings.EqualFold(task.Status, "Ready"):
				idle = true
			}
		}
		if missing {
			b.facts = append(b.facts, "A background task is missing.")
		}
		if failed {
			b.facts = append(b.facts, "A background task failed.")
		}
		if idle {
			b.facts = append(b.facts, "The model task is idle. The server may be running independently.")
		}
	case sensor.ModelGPUPayload:
		if r.Sensor != "model_gpu" || r.Severity != "info" || p.Window == nil || p.Reviewed {
			return Brief{}, false
		}
		b.gpu = true
		for _, signal := range p.Window.Signals() {
			switch signal {
			case gpureview.LowActivity, gpureview.OtherAdapter, gpureview.Throttling, gpureview.HighTemperature, gpureview.SlowReply, gpureview.FullMemory:
				b.facts = append(b.facts, signal)
			default:
				return Brief{}, false
			}
		}
	default:
		return Brief{}, false
	}
	return b, len(b.facts) > 0
}

// Render locally. A provider cannot choose the text, identity, severity or
// remedy. A warning is always delivered, even with a routine priority.
func (b Brief) Render(choice string) (body string, quiet bool) {
	if b.gpu && choice == "routine" {
		return "", true
	}
	lead := "Worth checking at the next maintenance window."
	if choice == "prompt" {
		lead = "Worth checking soon."
	}
	return lead + " " + strings.Join(b.facts, " "), false
}
