package sensor

import (
	"context"
	"testing"
	"time"
)

// history builds hourly-ish readings, newest first, from a used% per day.
func history(perDay []float64, now time.Time) []DiskSample {
	var out []DiskSample
	for i := len(perDay) - 1; i >= 0; i-- {
		day := now.Add(-time.Duration(len(perDay)-1-i) * 24 * time.Hour)
		for h := 0; h < 3; h++ { // three wakings a day, same reading
			out = append(out, DiskSample{At: day.Add(-time.Duration(h) * time.Hour), UsedPct: map[string]float64{"C:": perDay[i]}})
		}
	}
	return out
}

func readGrowth(t *testing.T, s []DiskSample) GrowthPoint {
	t.Helper()
	g := DiskGrowth{History: func(context.Context, int) ([]DiskSample, error) { return s, nil }}
	p := g.Read(context.Background()).Payload.(DiskGrowthPayload)
	if len(p.Points) != 1 {
		t.Fatalf("points %+v", p)
	}
	return p.Points[0]
}

// One 50 GB install in a month of slow creep: the median is the creep, and
// the projection is years, not days.
func TestGrowthMedianIgnoresOneBigDay(t *testing.T) {
	now := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	var days []float64
	used := 80.0
	for i := 0; i < 30; i++ {
		used += 0.02
		if i == 15 {
			used += 10.8 // about 50 GB of 463
		}
		days = append(days, used)
	}
	pt := readGrowth(t, history(days, now))
	if pt.Days < 25 || pt.MedianPctPerDay > 0.021 || pt.MedianPctPerDay < 0.019 {
		t.Fatalf("median %.3f over %d days, want 0.02", pt.MedianPctPerDay, pt.Days)
	}
	if pt.DaysToFull < 300 {
		t.Fatalf("one install became a trend: full in %.1f days", pt.DaysToFull)
	}
}

// A week is the least a projection is made from; the change since
// yesterday is still reported.
func TestGrowthNeedsAWeek(t *testing.T) {
	now := time.Date(2026, 12, 10, 18, 0, 0, 0, time.UTC)
	pt := readGrowth(t, history([]float64{80, 81, 82, 83, 84, 90}, now))
	if pt.DaysToFull != 0 || pt.Days != 5 {
		t.Fatalf("projected from %d days: %.1f", pt.Days, pt.DaysToFull)
	}
	if pt.DayPct != 6 {
		t.Fatalf("since yesterday %.1f, want 6", pt.DayPct)
	}
	pt = readGrowth(t, history([]float64{80, 81, 82, 83, 84, 85, 86, 87}, now))
	if pt.Days != 7 || pt.DaysToFull != 13 {
		t.Fatalf("a week of 1 point a day from 87: %+v", pt)
	}
}
