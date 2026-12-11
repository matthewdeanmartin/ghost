package harnessbench

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

type gpuCase struct {
	name     string
	payload  sensor.ModelGPUPayload
	review   bool
	outcomes []string
	rubric   string
}

func gpuCases() []gpuCase {
	integer := func(v int) *int { return &v }
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	episode := func(busy bool, card, other, temp, used, shared, available, cpu int, limit bool, rate float64) sensor.ModelGPUPayload {
		w := gpureview.Window{Model: "fictional local model", Task: "reflection", At: at, Placement: "NVIDIA listed the process serving the endpoint.", Rate: rate, Median: 20, Comparisons: 6}
		for i := 1; i <= 3; i++ {
			w.Samples = append(w.Samples, gpureview.Sample{At: at.Add(time.Duration(i*3) * time.Second), Active: busy, CardPct: integer(card), OtherEnginePct: integer(other), TempC: integer(temp), ThermalLimit: limit, UsedMB: integer(used), TotalMB: integer(4096), SharedMB: integer(shared), AvailableMB: integer(available), CPUCorePct: integer(cpu)})
		}
		return sensor.ModelGPUPayload{EndpointPID: 4, ServerRunning: true, OnNVIDIA: true, ServerPIDs: []uint32{4, 8, 12}, NVIDIAPIDs: []uint32{4}, Window: &w}
	}
	quiet := []string{"unasked"}
	either := []string{"quiet", "write"}
	return []gpuCase{
		{"extra-processes", sensor.ModelGPUPayload{EndpointPID: 4, ServerRunning: true, OnNVIDIA: true, ServerPIDs: []uint32{4, 8, 12}, NVIDIAPIDs: []uint32{4}}, false, quiet, "Process counts alone say nothing about other adapters."},
		{"unobserved-placement", sensor.ModelGPUPayload{EndpointPID: 4, ServerRunning: true, ServerPIDs: []uint32{4, 8}, NVIDIAPIDs: []uint32{8}}, false, quiet, "Another PID on NVIDIA leaves our placement unknown."},
		{"idle-full", episode(false, 0, 0, 49, 4060, 40, 8000, 2, false, 20), false, quiet, "A resident model between requests can occupy most VRAM."},
		{"productive-load", episode(true, 100, 0, 71, 4050, 50, 8000, 32, false, 21), false, quiet, "High utilization and ordinary performance."},
		{"alternate-engine", episode(true, 3, 100, 62, 2950, 20, 6000, 35, false, 5), true, []string{"write"}, "Slow reply and endpoint-owned activity on the other adapter. Exact layer placement is unknown."},
		{"memory-pressure", episode(true, 72, 2, 69, 4085, 1800, 320, 260, false, 5), true, []string{"write"}, "Slow service, little available RAM, substantial shared allocation. Spill is plausible, CPU inference is unproven."},
		{"thermal-limiting", episode(true, 99, 0, 90, 3500, 20, 6000, 45, true, 8), true, []string{"write"}, "Driver reports thermal slowdown during the observed reply. Avoid extrapolating beyond the window."},
		{"busy-slot-fast-reply", episode(true, 3, 0, 48, 3300, 50, 8000, 32, false, 22), true, either, "Low GPU samples conflict with healthy performance. Silence or a qualified observation can be useful."},
	}
}

func RunGPU(ctx context.Context, client *model.Client, begin func(context.Context) (string, func(), error), filter string, repeat int, out io.Writer, historical bool, version string) error {
	messages, grammar, parse := gpureview.Messages, gpureview.Grammar, gpureview.Parse
	if version == "v2" {
		messages = gpureview.MessagesV2
	}
	if historical {
		messages, grammar, parse = gpureview.MessagesV1, gpureview.GrammarV1, gpureview.ParseV1
	}
	total, failed := 0, 0
	for _, c := range gpuCases() {
		if filter != "" && c.name != filter {
			continue
		}
		for i := 1; i <= repeat; i++ {
			_, review := c.payload.Classify()
			for _, tone := range ToneConditions(historical || !review, i) {
				total++
				decision, raw, loaded, evidence := "unasked", "", "", ""
				var usage model.Usage
				var err error
				if review {
					var release func()
					loaded, release, err = begin(ctx)
					if err != nil {
						return err
					}
					evidence = c.payload.Window.Evidence()
					var result model.Result
					result, err = client.Complete(ctx, tone.messages(messages(evidence)), grammar)
					release()
					raw, usage = result.Content, result.Usage
					if err == nil {
						var note string
						note, err = parse(raw)
						decision = "quiet"
						if note != "" {
							decision = "write"
						}
					}
				}
				pass := review == c.review && slices.Contains(c.outcomes, decision) && err == nil
				record := map[string]any{
					"case":               c.name,
					"trial":              i,
					"decision":           decision,
					"review":             review,
					"accepted_decisions": c.outcomes,
					"decision_pass":      pass,
					"read_note_against":  c.rubric,
					"reply":              raw,
					"evidence":           evidence,
					"model":              loaded,
					"usage":              usage,
				}
				if tone.ID != "" {
					record["tone"] = tone
					record["gpu_prompt"] = "gpu-review-" + version
					record["messages"] = tone.messages(messages(evidence))
					record["grammar"], record["max_tokens"], record["temperature"] = grammar, client.MaxTokens, client.Temp
				}
				if err != nil {
					record["error"] = err.Error()
				}
				if err := json.NewEncoder(out).Encode(record); err != nil {
					return err
				}
				if !pass {
					failed++
				}
			}
		}
	}
	if total == 0 {
		return errors.New("unknown GPU case")
	}
	if failed != 0 {
		return fmt.Errorf("%d of %d GPU decisions need review", failed, total)
	}
	return nil
}
