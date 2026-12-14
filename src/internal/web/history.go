package web

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

type HistorySeries struct {
	Label        string        `json:"label"`
	Unit         string        `json:"unit"`
	Warning      float64       `json:"warning"`
	WarningLabel string        `json:"warningLabel"`
	Points       []SeriesPoint `json:"points"`
}

func (s *Server) v1History(r *http.Request, name string) (any, error) {
	if _, known := sensor.Get(name); !known {
		rows, err := s.Store.SensorReadings(r.Context(), name, 1)
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			return nil, errNotFound{"unknown sensor"}
		}
	}
	days := min(90, max(1, qint(r, "days", 30)))
	return s.history(r.Context(), name, days)
}

// Revive decodes today's and older readings just as the sensor detail page
// does. For an ambiguous zero, check whether the measurement was present.
func (s *Server) history(ctx context.Context, name string, days int) ([]HistorySeries, error) {
	out := []HistorySeries{}
	switch name {
	case "disk", "memory", "model_gpu", "battery":
	default:
		if observationRules[name] == "" {
			return out, nil
		}
	}
	rows, err := s.Store.PayloadsSince(ctx, name, days, 2000)
	if err != nil {
		return nil, err
	}
	charts := map[string]*HistorySeries{}
	for _, row := range rows {
		point := func(label, unit string, warning float64, why string, v float64) {
			h := charts[label]
			if h == nil {
				h = &HistorySeries{Label: label, Unit: unit, Warning: warning, WarningLabel: why}
				charts[label] = h
			}
			h.Points = append(h.Points, SeriesPoint{At: stamp(row.At), Value: v})
		}
		if observationRules[name] != "" {
			observationValues(name, row.Payload, func(label, unit string, v float64) {
				if name == "linux_disk" {
					point(label, unit, s.Cfg.Thresholds.DiskWarnFreeGB, "Low space below", v)
				} else {
					point(label, unit, 0, "", v)
				}
			})
			continue
		}
		r, err := sensor.Revive(name, row.Payload)
		if err != nil {
			continue
		}
		switch p := r.Payload.(type) {
		case sensor.DiskPayload:
			for _, v := range p.Volumes {
				if v.Mount != "" && (v.FreeGB != 0 || recordedFreeGB(row.Payload, v.Mount)) {
					point(v.Mount, "GB free", s.Cfg.Thresholds.DiskWarnFreeGB, "Low space below", v.FreeGB)
				}
			}
		case sensor.MemoryPayload:
			if p.CommitPct != 0 || recordedNumber(row.Payload, "commit_pct") {
				point("Memory commit", "%", sensor.CommitWarnPct, "Warning at", p.CommitPct)
			}
		case sensor.ModelGPUPayload:
			if p.VRAMUsedMB != 0 || recordedNumber(row.Payload, "vram_used_mb") {
				point("GPU memory used", "MB", 0, "", float64(p.VRAMUsedMB))
			}
		case sensor.BatteryPayload:
			if p.HasBattery && p.PercentLeft >= 0 && p.PercentLeft <= 100 && (p.PercentLeft != 0 || recordedNumber(row.Payload, "percent_left")) {
				point("Battery charge", "%", sensor.BatteryWarnPct, "Low on battery at or below", float64(p.PercentLeft))
			}
		}
	}
	for _, h := range charts {
		out = append(out, *h)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Label < out[j].Label })
	return out, nil
}

func recordedNumber(raw []byte, key string) bool {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return false
	}
	n := fields[key]
	return len(n) > 0 && string(n) != "null"
}

func recordedFreeGB(raw []byte, mount string) bool {
	var p struct {
		Volumes []struct {
			Mount  string
			FreeGB *float64 `json:"free_gb"`
		}
	}
	if json.Unmarshal(raw, &p) == nil {
		for _, v := range p.Volumes {
			if v.Mount == mount {
				return v.FreeGB != nil
			}
		}
	}
	return false
}
