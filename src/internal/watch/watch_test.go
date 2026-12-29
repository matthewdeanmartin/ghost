package watch

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOneMissIsNotAnOutage(t *testing.T) {
	var l Log
	at := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)
	no := errors.New("no answer")
	l.Resume(at, []string{"internet"})
	if l.Note("internet", at, 0, time.Time{}, no) || l.Note("internet", at.Add(Every), time.Millisecond, time.Time{}, nil) || len(l.Outages) != 0 {
		t.Fatal("one lost packet became news", l)
	}
	if l.next() != Every {
		t.Fatal("a calm house is asked too often")
	}
	l.Note("internet", at.Add(2*Every), 0, time.Time{}, no)
	if l.next() != again {
		t.Fatal("a miss was not checked again soon")
	}
	if !l.Note("internet", at.Add(3*Every), 0, time.Time{}, no) || l.Note("internet", at.Add(4*Every), 0, time.Time{}, no) {
		t.Fatal("an outage starts once")
	}
	if l.next() != Every {
		t.Fatal("a known outage is asked too often")
	}
	if !l.Note("internet", at.Add(9*Every), time.Millisecond, time.Time{}, nil) {
		t.Fatal("the end was missed")
	}
	if o := l.Outages; len(o) != 1 || o[0].To.Sub(o[0].From) != 7*Every {
		t.Fatal(o)
	}
}

func TestTimeSwitchedOffIsNotAnOutage(t *testing.T) {
	at := time.Date(2026, 12, 26, 3, 0, 0, 0, time.UTC)
	l := Log{Seen: at, Since: at.Add(-time.Hour), States: []State{{Name: "site", Down: true}, {Name: "gone"}},
		Outages: []Outage{{Name: "site", From: at.Add(-time.Minute)}, {Name: "old", From: at.Add(-60 * 24 * time.Hour), To: at.Add(-59 * 24 * time.Hour)}}}
	l.Resume(at.Add(8*time.Hour), []string{"site"})
	if len(l.Outages) != 1 || !l.Outages[0].To.Equal(at) || l.States[0].Down || len(l.States) != 1 || !l.Since.Equal(at.Add(8*time.Hour)) {
		t.Fatal(l)
	}
}

func TestAsk(t *testing.T) {
	code := 401
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
	addr := srv.Listener.Addr().String()
	site := Target{Name: "site", URL: "https://site.invalid/", Dial: addr}
	if _, expires, err := Ask(context.Background(), site); err != nil || expires.IsZero() {
		t.Fatal("a site asking for a password is up", expires, err)
	}
	for _, code = range []int{404, 502} { // what a proxy says when nothing is behind it
		if _, _, err := Ask(context.Background(), site); err == nil {
			t.Fatal(code)
		}
	}
	srv.Close()
	if _, _, err := Ask(context.Background(), site); err == nil {
		t.Fatal("a closed site is up")
	}
	for _, bad := range []Target{{URL: "tcp://a:1"}, {Name: "x", URL: "tcp://a"}, {Name: "x", URL: "file:///etc"}, {Name: "x", URL: "https://u:p@a/"}} {
		if bad.Valid() == nil {
			t.Fatal(bad)
		}
	}
}
