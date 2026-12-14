// Package calendar labels structured memories using the waking's local date.
package calendar

import (
	"fmt"
	"time"
)

func Today(now time.Time) string { return "Today is " + now.Format("Monday, January 2, 2006") + "." }

// Compare civil dates at UTC midnight. A local day may last 23 or 25 hours.
func civil(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
func Label(now, at time.Time) string {
	if at.IsZero() {
		return "date unknown"
	}
	at = at.In(now.Location())
	days := int(civil(now).Sub(civil(at)) / (24 * time.Hour))
	var age string
	switch days {
	case 0:
		age = "today"
	case 1:
		age = "yesterday"
	case 2:
		age = "the day before yesterday"
	case -1:
		age = "tomorrow"
	default:
		if days < 0 {
			age = fmt.Sprintf("in %d days", -days)
		} else {
			age = fmt.Sprintf("%d days ago", days)
		}
	}
	return age + " (" + at.Format("Mon 2006-01-02") + ")"
}
func Date(now time.Time, value string) string {
	if t, err := time.ParseInLocation(time.DateOnly, value, now.Location()); err == nil {
		return Label(now, t)
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return Label(now, t)
	}
	return value
}
func Stamp(now, at time.Time) string {
	return Label(now, at) + " " + at.In(now.Location()).Format("15:04")
}
