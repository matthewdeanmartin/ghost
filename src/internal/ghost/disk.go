package ghost

import (
	"fmt"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// Reflection also reads old diary entries. Pair a recollected disk warning
// with today's measurement and the current operating limit.
func diskObservations(readings []sensor.Reading, floor float64) []string {
	var disk sensor.DiskPayload
	var trend sensor.DiskGrowthPayload
	for _, r := range readings {
		if !r.OK {
			continue
		}
		switch p := r.Payload.(type) {
		case sensor.DiskPayload:
			disk = p
		case sensor.DiskGrowthPayload:
			trend = p
		}
	}
	var lines []string
	for _, v := range disk.Volumes {
		status := "above the low-space threshold"
		if v.FreeGB < floor {
			status = "below the low-space threshold"
		} else if v.FreeGB == floor {
			status = "at the low-space threshold"
		}
		lines = append(lines, fmt.Sprintf("Current disk measurement: %s %.1f GB free, %s of %.1f GB.", fence(v.Mount), v.FreeGB, status, floor))
	}
	if len(disk.Volumes) > 0 {
		return lines
	}
	// Historical replays may carry a trend observation alone.
	for _, p := range trend.Points {
		if p.OverHours <= 0 || p.FromPct == p.ToPct {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s historical disk use: %.1f%% to %.1f%% over %.1f hours", fence(p.Mount), p.FromPct, p.ToPct, p.OverHours))
	}
	return lines
}
