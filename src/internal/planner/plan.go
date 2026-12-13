// Package planner selects work without observing the machine or changing state.
package planner

import "time"

type Plan struct {
	Now       time.Time
	Completed int
	Done      map[string]bool
	Deadline  time.Time
}

// Duplicate covers the calendar catch-up and delayed logon arriving together.
// A failed waking, clock reversal or new local day always gets another turn.
func (p Plan) Duplicate(last time.Time, state string, interval time.Duration) bool {
	elapsed := p.Now.Sub(last)
	return state != "failed" && elapsed >= 0 && elapsed < interval/2 && last.In(p.Now.Location()).Format(time.DateOnly) == p.Day()
}

func (p Plan) Quiet(last, failed time.Time, early bool) string {
	if early {
		return ""
	}
	if p.Now.Sub(failed) < time.Hour {
		return "not run, last ran unsuccessfully less than an hour ago"
	}
	if p.Now.Sub(last) < 24*time.Hour {
		return "not run, last ran " + p.Now.Sub(last).Round(time.Second).String() + " ago"
	}
	return ""
}
func (p Plan) Day() string { return p.Now.Format(time.DateOnly) }
func (p Plan) Observe(job string, daily, alternate, manualOnly, all bool) string {
	switch {
	case all:
		return ""
	case manualOnly:
		return "on demand"
	case daily && p.Done[job]:
		return "already observed today"
	case alternate && p.Completed%2 != 0 && p.Done[job]:
		return "alternate waking"
	}
	return ""
}
func (p Plan) Optional(now time.Time, reserve time.Duration) string {
	if !p.Deadline.IsZero() && !now.Add(reserve).Before(p.Deadline) {
		return "time reserved for reflection and delivery"
	}
	return ""
}
