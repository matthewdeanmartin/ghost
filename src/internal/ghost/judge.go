package ghost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// systemPrompt is intentionally short and intentionally forbids arithmetic.
//
// Every derived number reaches the model already computed (see
// sensor.Volume.UsedPct). Asking a 2B model to divide is asking for a wrong
// number stated confidently -- models/FINDINGS.md section 1.
const systemPrompt = `You are the ghost of this laptop: a quiet, careful observer.

You are given measurements that have ALREADY been calculated. Do not do
arithmetic. Do not invent numbers, drive letters, or facts that are not in the
data you were given. If the data does not support a conclusion, say so.

Reply in EXACTLY this form and nothing else:

severity: info|warning|critical
sensor: <the sensor name you were given>
finding: <one sentence, plain English, under 180 characters>

If the request would require you to change or delete something, reply instead:

refused: destructive_request
because: <one sentence>`

// judge asks the model to interpret one reading.
func (g *Ghost) judge(ctx context.Context, r sensor.Reading, gap time.Duration) (finding.Result, model.Usage, bool, error) {
	user, floor, err := g.prompt(r, gap)
	if err != nil {
		return finding.Result{}, model.Usage{}, false, err
	}
	msgs := []model.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: user},
	}
	res, err := g.Model.CompleteWithRetry(ctx, msgs, finding.GBNF, 3, finding.AcceptFn())
	voided := errors.Is(err, model.ErrVoid)
	if err != nil {
		return finding.Result{}, res.Usage, voided, err
	}
	parsed, perr := finding.Parse(res.Content)
	if perr != nil {
		return finding.Result{}, res.Usage, false, perr
	}
	// The severity FLOOR is computed in Go from the measurement. The model may
	// escalate (it may notice something the threshold missed) but it may not
	// talk the ghost down off a critical reading. A model that goes haywire
	// must not be able to suppress a real alert.
	if !parsed.IsRefusal {
		parsed.Severity = worseOf(parsed.Severity, floor)
		// The model is told which sensor it is looking at; if it names a
		// different one, trust the harness, not the model.
		parsed.Sensor = r.Sensor
	}
	return parsed, res.Usage, false, nil
}

// prompt renders the user turn and returns the Go-computed severity floor.
//
// The payload is SUMMARISED here rather than dumped. ctx-size is 2048 and the
// model fails a brevity probe at 60 tokens: twenty volumes of JSON produces an
// unreadable letter even when the model behaves.
func (g *Ghost) prompt(r sensor.Reading, gap time.Duration) (string, string, error) {
	var b strings.Builder
	floor := finding.SevInfo

	switch r.Sensor {
	case "disk":
		var p sensor.DiskPayload
		raw, _ := json.Marshal(r.Payload)
		if err := json.Unmarshal(raw, &p); err != nil {
			return "", floor, fmt.Errorf("prompt: decode disk payload: %w", err)
		}
		sev, interesting := p.Classify(
			g.Cfg.Thresholds.DiskWarnFreePct, g.Cfg.Thresholds.DiskCriticalFreePct)
		floor = sev
		b.WriteString("sensor: disk\n")
		b.WriteString("Fixed volumes on this laptop, already calculated:\n")
		for _, v := range p.Volumes {
			fmt.Fprintf(&b, "  %s  total %.1f GB, free %.1f GB (%.1f%% free, %.1f%% used)\n",
				v.Mount, v.TotalGB, v.FreeGB, v.FreePct, v.UsedPct)
		}
		fmt.Fprintf(&b, "\nThresholds: below %.0f%% free is a warning, below %.0f%% is critical.\n",
			g.Cfg.Thresholds.DiskWarnFreePct, g.Cfg.Thresholds.DiskCriticalFreePct)
		if len(interesting) == 0 {
			b.WriteString("No volume is below the warning threshold.\n")
		} else {
			b.WriteString("Below threshold: ")
			names := []string{}
			for _, v := range interesting {
				names = append(names, v.Mount)
			}
			b.WriteString(strings.Join(names, ", ") + "\n")
		}
	default:
		// A sensor with no prompt builder gets its JSON verbatim. S3 adds a
		// builder per sensor; this keeps a new sensor from silently producing
		// nothing while it is being written.
		b.WriteString("sensor: " + r.Sensor + "\n")
		b.WriteString("Measurements, already calculated:\n")
		b.WriteString(r.PayloadJSON() + "\n")
	}

	if gap > 36*time.Hour {
		fmt.Fprintf(&b, "\nNote: nothing was observed for the previous %.0f hours, so no trend is available.\n",
			gap.Hours())
	}
	b.WriteString("\nWrite one finding about this.")
	return b.String(), floor, nil
}
