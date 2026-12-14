package planner

import (
	"testing"
	"time"
	_ "time/tzdata"
)

// Keep the original spring trace as the baseline. A repeated hour must
// neither erase receipts nor create an extra local day.
// No loop runs at all on the days the laptop is off.
func TestFortnight(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, season := range []struct {
		name  string
		month time.Month
		day   int
		week  time.Duration
	}{
		{"spring", time.March, 2, 167 * time.Hour}, {"fall", time.October, 26, 169 * time.Hour},
	} {
		t.Run(season.name, func(t *testing.T) {
			monday := time.Date(2026, season.month, season.day, 9, 0, 0, 0, loc)
			if monday.AddDate(0, 0, 7).Sub(monday) != season.week {
				t.Fatal("fixture must cross clock change")
			}
			replayFortnight(t, monday)
		})
	}
}

func replayFortnight(t *testing.T, monday time.Time) {
	type delay struct {
		job, reason string
		first, done time.Time
	}
	var delays []delay
	pending := map[string]int{}
	deferJob := func(job, reason string, at time.Time) {
		if _, ok := pending[job]; ok {
			return
		}
		pending[job] = len(delays)
		delays = append(delays, delay{job: job, reason: reason, first: at})
	}
	finish := func(job string, at time.Time) {
		if n, ok := pending[job]; ok {
			delays[n].done = at
			delete(pending, job)
		}
	}
	var last, quiet, failed time.Time
	var daily, alternate, attempts, quietDone int
	for day := 0; day < 14; day++ {
		if day == 5 || day == 6 || day == 12 || day == 13 {
			continue
		}
		p := Plan{Now: monday.AddDate(0, 0, day), Done: map[string]bool{}}
		if p.Duplicate(last, "ok", 6*time.Hour) {
			t.Fatal("new day coalesced", day)
		}
		for i := 0; i < 3; i++ {
			p.Now = monday.AddDate(0, 0, day).Add(time.Duration(i) * 5 * time.Hour)
			if day == 2 && i == 0 {
				continue
			} // low battery
			if day == 8 && i > 0 {
				continue
			} // only one opportunity
			// A low battery skips the opportunity entirely. A short remaining
			// window defers a due optional job until the next usable waking.
			p.Deadline = p.Now.Add(10 * time.Minute)
			if day == 4 && i == 0 {
				p.Deadline = p.Now.Add(time.Minute)
			}
			if !p.Done["optional"] {
				if why := p.Optional(p.Now, 2*time.Minute); why != "" {
					deferJob("optional", why, p.Now)
				} else {
					finish("optional", p.Now)
					p.Done["optional"] = true
				}
			}
			if p.Observe("scan", true, false, false, false) == "" {
				attempts++
				if day == 3 && i == 0 {
					deferJob("scan", "interrupted", p.Now)
					continue
				} // interrupted before receipt
				finish("scan", p.Now)
				p.Done["scan"] = true
				daily++
			}
			if p.Observe("cpu", false, true, false, false) == "" {
				alternate++
				p.Done["cpu"] = true
			}
			if p.Observe("manual", false, false, true, false) == "" {
				t.Fatal("ran manual probe")
			}
			if p.Quiet(quiet, failed, false) == "" {
				if day == 0 && i == 0 {
					failed = p.Now
					deferJob("quiet", "failed", p.Now)
				} else {
					finish("quiet", p.Now)
					quiet = p.Now
					quietDone++
				}
			}
			last = p.Now
			p.Completed++
			overlap := Plan{Now: p.Now.Add(2 * time.Minute)}
			if !overlap.Duplicate(last, "ok", 6*time.Hour) || overlap.Duplicate(last, "failed", 6*time.Hour) {
				t.Fatal(day, i)
			}
		}
	}
	// Cooldowns and already-satisfied periods are not missed work.
	if len(pending) != 0 || len(delays) != 3 {
		t.Fatalf("deferrals %+v", delays)
	}
	for i, d := range delays {
		wantDay := []int{0, 3, 4}[i]
		wantJob := []string{"quiet", "scan", "optional"}[i]
		if d.job != wantJob || !d.first.Equal(monday.AddDate(0, 0, wantDay)) || d.done.Sub(d.first) != 5*time.Hour {
			t.Fatalf("unexpected recovery %+v", d)
		}
		t.Logf("%s %s first eligible %s completed %s waited %s", d.job, d.reason, d.first.Format(time.RFC3339), d.done.Format(time.RFC3339), d.done.Sub(d.first))
	}
	if daily != 10 || attempts != 11 || alternate != 17 || quietDone != 10 {
		t.Fatalf("daily %d attempts %d alternate %d quiet %d", daily, attempts, alternate, quietDone)
	}
	p := Plan{Now: monday, Deadline: monday.Add(time.Minute)}
	if p.Optional(monday, 2*time.Minute) == "" || p.Quiet(time.Time{}, monday, false) == "" {
		t.Fatal("ignored budget or retry backoff")
	}
}

func TestFortnightRepeatedHour(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	first := time.Date(2026, time.November, 1, 5, 30, 0, 0, time.UTC).In(loc)
	p := Plan{Now: first.Add(time.Hour), Done: map[string]bool{"scan": true}}
	if first.Format("15:04") != p.Now.Format("15:04") || first.Format(time.DateOnly) != p.Day() {
		t.Fatal("fixture missed repeated hour")
	}
	if !p.Duplicate(first, "ok", 6*time.Hour) || p.Duplicate(first, "failed", 6*time.Hour) || p.Observe("scan", true, false, false, false) == "" {
		t.Fatal("second 01:30 lost the receipt or suppressed recovery")
	}
}
