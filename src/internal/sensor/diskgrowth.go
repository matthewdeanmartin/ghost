package sensor

import (
	"context"
	"math"
	"time"
)

// DiskGrowth is the first DERIVED sensor: it makes no OS call at all and reads
// the store's own history instead. It is the template for every later trend.
//
// It is constructed, not registered by init(), because it needs a history
// source. sensor.Configure wires it when the ghost has a store.
type DiskGrowth struct {
	// History returns used_pct per mount at past times, newest first, for the
	// last n real (non-simulated) readings of the disk sensor.
	History func(ctx context.Context, n int) ([]DiskSample, error)
}

// DiskSample is one historical point.
type DiskSample struct {
	At      time.Time          `json:"at"`
	UsedPct map[string]float64 `json:"used_pct"`
}

type GrowthPoint struct {
	Mount      string  `json:"mount"`
	FromPct    float64 `json:"from_pct"`
	ToPct      float64 `json:"to_pct"`
	DeltaPct   float64 `json:"delta_pct"`
	OverHours  float64 `json:"over_hours"`
	PctPerDay  float64 `json:"pct_per_day"`
	DaysToFull float64 `json:"days_to_full,omitempty"`
}

type DiskGrowthPayload struct {
	Points  []GrowthPoint `json:"points"`
	Samples int           `json:"samples"`
	Note    string        `json:"note,omitempty"`
}

func (DiskGrowth) Name() string { return "disk_growth" }
func (DiskGrowth) Tier() Tier   { return Tier1 }

func (g DiskGrowth) Read(ctx context.Context) Reading {
	if g.History == nil {
		return Fail(g.Name(), errNoHistory{})
	}
	samples, err := g.History(ctx, 12)
	if err != nil {
		return Fail(g.Name(), err)
	}
	p := DiskGrowthPayload{Samples: len(samples)}
	if len(samples) < 2 {
		// NOT a failure, and NOT an occasion to guess. There is no trend yet.
		// Inventing one is the confabulation the model is gated against, and
		// the harness must not model that behaviour either.
		p.Note = "fewer than two readings: no trend is computable yet"
		sev, interesting := p.Classify()
		return ok(g.Name(), p, sev, interesting)
	}
	newest, oldest := samples[0], samples[len(samples)-1]
	hours := newest.At.Sub(oldest.At).Hours()
	if hours <= 0 {
		p.Note = "readings share a timestamp: no interval to divide by"
		return Reading{Sensor: g.Name(), TakenAt: time.Now().UTC(), OK: true, Payload: p}
	}
	for mount, to := range newest.UsedPct {
		from, ok := oldest.UsedPct[mount]
		if !ok {
			continue // volume appeared partway through the window
		}
		delta := to - from
		perDay := delta / hours * 24
		pt := GrowthPoint{
			Mount: mount, FromPct: round1(from), ToPct: round1(to),
			DeltaPct: round1(delta), OverHours: round1(hours),
			PctPerDay: round1(perDay),
		}
		// Project only when actually growing. A negative rate would yield a
		// nonsense "days to full", and the model must never see a number it
		// could repeat as a prediction.
		if perDay > 0.05 {
			pt.DaysToFull = round1((100 - to) / perDay)
		}
		p.Points = append(p.Points, pt)
	}
	return Reading{Sensor: g.Name(), TakenAt: time.Now().UTC(), OK: true, Payload: p}
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

type errNoHistory struct{}

func (errNoHistory) Error() string {
	return "disk_growth has no history source; sensor.Configure was not called with a store"
}

// Classify flags a volume that will fill within a fortnight.
func (p DiskGrowthPayload) Classify() (string, bool) {
	sev, interesting := "info", false
	for _, pt := range p.Points {
		if pt.DaysToFull > 0 && pt.DaysToFull < 7 {
			return "critical", true
		}
		if pt.DaysToFull > 0 && pt.DaysToFull < 14 {
			sev, interesting = "warning", true
		}
	}
	return sev, interesting
}
