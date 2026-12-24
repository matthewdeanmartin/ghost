package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/life"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

func (g *Ghost) visitGarden(ctx context.Context, out Outcome) {
	// Once a day, whatever the machine is doing. It used to wait for a waking
	// with no findings and no mail, and was visited once in ten days.
	if out.Status == "failed" || !g.mayPlay(ctx) {
		return
	}
	on, err := g.Store.FeatureEnabled(ctx, garden.Feature, true)
	if err != nil || !on {
		return
	}
	state, err := g.Store.Garden(ctx)
	if err != nil {
		g.decision(ctx, "garden", "failed", "garden unavailable")
		return
	}
	day := g.plan.Day()
	if len(state.Visits) > 0 && state.Visits[len(state.Visits)-1].Day >= day {
		return
	}
	turn, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := *g.Model
	client.MaxTokens = 24
	client.Temp = 0
	client.RejectTruncation = true
	if busy, e := client.SlotBusy(turn); e != nil || busy {
		g.decision(ctx, "garden", "deferred", "no idle slot")
		return
	}
	weather, boot := g.weather(turn, state.Boot)
	state.Arrive(weather)
	if boot != "" {
		state.Boot = boot
	}
	var known []string
	if past, fresh, err := g.Store.Moments(turn); err == nil {
		known = life.Known(append(past, fresh...), day)
	}
	prompt, grammar := state.Prompt(g.wakingTime(), known...)

	result, err := client.Complete(turn, []model.Message{{Role: "system", Content: g.Cfg.Character() + " You keep a garden across wakings."}, {Role: "user", Content: prompt}}, grammar)
	if err != nil || state.Apply(day, strings.TrimSpace(result.Content)) != nil {
		g.decision(ctx, "garden", "deferred", "no valid move")
		return
	}
	if err = g.Store.SaveGarden(turn, state); err != nil {
		g.decision(ctx, "garden", "deferred", "visit not saved")
		return
	}
	visit := state.Visits[len(state.Visits)-1]
	g.keepMoments(ctx, life.Garden(visit)...)
	g.decision(ctx, "garden", "done", visit.Receipt)
}

// weather is what the computer's own body has been through since the last
// visit. boot is when it last started, to remember for next time.
func (g *Ghost) weather(ctx context.Context, lastBoot string) (garden.Weather, string) {
	var up struct {
		Boot string `json:"boot_time"`
	}
	if raw, err := g.Store.LatestPayload(ctx, "uptime"); err == nil && json.Unmarshal(raw, &up) == nil && restarted(lastBoot, up.Boot) {
		return garden.Weather{Kind: garden.Snow, Why: "the computer restarted since your last visit."}, up.Boot
	}
	// This card is at its thermal limit nearly every day, so the limit is not
	// news. Hotter than its own usual peak is.
	rows, err := g.Store.PayloadsSince(ctx, "model_gpu", 12, 200)
	if err != nil || len(rows) == 0 {
		return garden.Weather{}, up.Boot
	}
	peaks, newest := map[string]int{}, ""
	for _, r := range rows {
		var p struct {
			Workload struct{ Samples []struct{ TempC *int } }
		}
		if json.Unmarshal(r.Payload, &p) != nil {
			continue
		}
		day := r.At.Local().Format(time.DateOnly)
		for _, s := range p.Workload.Samples {
			if s.TempC != nil {
				peaks[day] = max(peaks[day], *s.TempC)
				newest = max(newest, day)
			}
		}
	}
	now := peaks[newest]
	delete(peaks, newest)
	if len(peaks) < 5 {
		return garden.Weather{}, up.Boot
	}
	var before []int
	for _, c := range peaks {
		before = append(before, c)
	}
	slices.Sort(before)
	usual := before[len(before)/2]
	if now > usual {
		return garden.Weather{Kind: garden.Warm, Why: fmt.Sprintf("the graphics card reached %d C, and its usual peak is %d C.", now, usual)}, up.Boot
	}
	return garden.Weather{}, up.Boot
}

// restarted compares two boot times. Windows works its boot time out from the
// clock, so the same boot can move by a few seconds.
func restarted(before, now string) bool {
	a, err1 := time.Parse(time.RFC3339, before)
	b, err2 := time.Parse(time.RFC3339, now)
	return err1 == nil && err2 == nil && b.Sub(a) > 10*time.Minute
}
