package ghost

import (
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diary"
)

// S24: the reflection sees the days since Monday of last week, at most max,
// at least recallMin, so the window grows through the week instead of
// sliding (and breaking the cached prefix) every waking.
func TestRecallWindowIsAnchoredToTheWeek(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) // a Wednesday
	if got := weekStart(now); !got.Equal(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("week starts %s", got)
	}
	at := func(days ...int) []diary.Entry { // days before now, newest first
		var es []diary.Entry
		for _, d := range days {
			es = append(es, diary.Entry{At: now.AddDate(0, 0, -d)})
		}
		return es
	}
	cases := []struct {
		name    string
		entries []diary.Entry
		max     int
		want    int
	}{
		{"last week and this week count, older does not", at(0, 1, 5, 9, 10, 20), 60, 4},
		{"capped by max", at(0, 1, 2, 3, 4), 2, 2},
		{"a long quiet still keeps the last words", at(30, 31, 32, 33), 60, recallMin},
		{"fewer entries than the minimum", at(40), 60, 1},
		{"none", nil, 60, 0},
	}
	for _, c := range cases {
		if got := recallWindow(c.entries, c.max, now); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}
