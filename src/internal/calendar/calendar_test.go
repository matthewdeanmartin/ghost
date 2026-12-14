package calendar

import (
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestLocalDays(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ now, at, want string }{
		{"2026-03-09", "2026-03-08", "yesterday"},
		{"2026-11-02", "2026-10-31", "the day before yesterday"},
		{"2026-01-01", "2025-12-29", "3 days ago"},
		{"2026-01-01", "2026-01-01T02:59:59Z", "yesterday"},
		{"2026-01-01", "2026-01-02", "tomorrow"},
		{"2026-01-01", "2026-01-01", "today"},
	} {
		now, _ := time.ParseInLocation(time.DateOnly, tc.now, loc)
		if got := Date(now, tc.at); !strings.HasPrefix(got, tc.want+" (") {
			t.Errorf("%+v: %s", tc, got)
		}
	}
}
