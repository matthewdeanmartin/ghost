package sensor

import (
	"context"
	"math"
	"sort"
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
	// FillDays is the horizon (operator, 2026-12-10: 30 days). Zero means 30.
	FillDays float64
}

// The rate is the MEDIAN DAILY CHANGE over the last 30 days (operator,
// 2026-12-10), not the slope between the oldest and newest of a dozen
// readings. A one-off install is one day in thirty and barely moves a
// median; steady creep moves every day and shows. A projection needs a week
// of days: fewer, and there is no rate, only what happened.
const (
	growthWindowDays = 30
	growthMinDays    = 7
	// growthReadings bounds the history read: a waking an hour for 35 days.
	growthReadings = 24 * 35
)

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
	// MedianPctPerDay is the median of the daily changes over Days days.
	MedianPctPerDay float64 `json:"median_pct_per_day"`
	Days            int     `json:"days"`
	// DayPct is the change since the last reading of the previous day.
	DayPct float64 `json:"day_pct"`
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
	samples, err := g.History(ctx, growthReadings)
	if err != nil {
		return Fail(g.Name(), err)
	}
	p := DiskGrowthPayload{Samples: len(samples)}
	if len(samples) < 2 {
		// NOT a failure, and NOT an occasion to guess. There is no trend yet.
		// Inventing one is the confabulation the model is gated against, and
		// the harness must not model that behaviour either.
		p.Note = "fewer than two readings: no trend is computable yet"
		sev, interesting := p.Classify(g.horizon())
		return ok(g.Name(), p, sev, interesting)
	}
	p.Points = growth(samples)
	if len(p.Points) == 0 {
		p.Note = "readings share a timestamp: no interval to divide by"
	}
	sev, interesting := p.Classify(g.horizon())
	return ok(g.Name(), p, sev, interesting)
}

func (g DiskGrowth) horizon() float64 {
	if g.FillDays <= 0 {
		return 30
	}
	return g.FillDays
}

// growth computes each mount's points from samples, newest first.
func growth(samples []DiskSample) []GrowthPoint {
	newest, oldest := samples[0], samples[len(samples)-1]
	hours := newest.At.Sub(oldest.At).Hours()
	if hours <= 0 {
		return nil
	}
	// The last reading of each UTC day, newest day first.
	type day struct {
		at   time.Time
		used map[string]float64
	}
	var days []day
	for _, smp := range samples {
		d := smp.At.UTC().Truncate(24 * time.Hour)
		if newest.At.Sub(smp.At) > growthWindowDays*24*time.Hour {
			break
		}
		if len(days) == 0 || !days[len(days)-1].at.Equal(d) {
			days = append(days, day{at: d, used: smp.UsedPct})
		}
	}
	var out []GrowthPoint
	for mount, to := range newest.UsedPct {
		from, ok := oldest.UsedPct[mount]
		if !ok {
			continue // volume appeared partway through the window
		}
		delta := to - from
		pt := GrowthPoint{
			Mount: mount, FromPct: round1(from), ToPct: round1(to),
			DeltaPct: round1(delta), OverHours: round1(hours),
			PctPerDay: round1(delta / hours * 24),
		}
		// Daily changes, per day elapsed (a missed day spreads its change).
		var rates []float64
		for i := 0; i+1 < len(days); i++ {
			a, aok := days[i].used[mount]
			b, bok := days[i+1].used[mount]
			gap := days[i].at.Sub(days[i+1].at).Hours() / 24
			if aok && bok && gap > 0 {
				rates = append(rates, (a-b)/gap)
			}
		}
		pt.Days = len(rates)
		if len(days) > 1 {
			if prev, ok := days[1].used[mount]; ok {
				pt.DayPct = round1(to - prev)
			}
		}
		if len(rates) > 0 {
			pt.MedianPctPerDay = math.Round(median(rates)*1000) / 1000
		}
		// Project only from a week of days and only when actually growing.
		// A negative rate would yield a nonsense "days to full", and the
		// model must never see a number it could repeat as a prediction.
		if pt.Days >= growthMinDays && pt.MedianPctPerDay > 0 {
			pt.DaysToFull = round1((100 - to) / pt.MedianPctPerDay)
		}
		out = append(out, pt)
	}
	return out
}

func median(xs []float64) float64 {
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }

type errNoHistory struct{}

func (errNoHistory) Error() string {
	return "disk_growth has no history source; sensor.Configure was not called with a store"
}

// Classify flags a volume that fills within the horizon at the median
// rate, and within a week as critical.
func (p DiskGrowthPayload) Classify(horizonDays float64) (string, bool) {
	sev, interesting := "info", false
	for _, pt := range p.Points {
		if pt.DaysToFull > 0 && pt.DaysToFull < 7 {
			return "critical", true
		}
		if pt.DaysToFull > 0 && pt.DaysToFull <= horizonDays {
			sev, interesting = "warning", true
		}
	}
	return sev, interesting
}
