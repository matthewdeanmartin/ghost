package planner

import (
	"testing"
	"time"
	_ "time/tzdata"
)

// A deterministic opportunity trace spanning US spring-forward weekend.
// No loop runs at all on the days the laptop is off.
func TestFortnight(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	monday := time.Date(2026, 3, 2, 9, 0, 0, 0, loc)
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
			if p.Observe("scan", true, false, false, false) == "" {
				attempts++
				if day == 3 && i == 0 {
					continue
				} // interrupted before receipt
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
				} else {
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
	if daily != 10 || attempts != 11 || alternate != 17 || quietDone != 10 {
		t.Fatalf("daily %d attempts %d alternate %d quiet %d", daily, attempts, alternate, quietDone)
	}
	p := Plan{Now: monday, Deadline: monday.Add(time.Minute)}
	if p.Optional(monday, 2*time.Minute) == "" || p.Quiet(time.Time{}, monday, false) == "" {
		t.Fatal("ignored budget or retry backoff")
	}
}
