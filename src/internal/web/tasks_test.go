package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

func get(t *testing.T, s *Server, path string, ctx context.Context) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil).WithContext(ctx)
	req.RemoteAddr = "127.0.0.1:51000"
	w := httptest.NewRecorder()
	s.secure(s.mux).ServeHTTP(w, req)
	return w
}

func tasksPage(t *testing.T, s *Server) TasksPage {
	t.Helper()
	var p TasksPage
	w := get(t, s, "/api/v1/tasks", context.Background())
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &p) != nil {
		t.Fatalf("tasks: %d %s", w.Code, w.Body.String())
	}
	return p
}

func TestTasksReportHarness(t *testing.T) {
	s, _ := newTestServer(t)
	if tasksPage(t, s).Read {
		t.Fatal("before the first reading, the harness claims to have been read")
	}
	p := sensor.HarnessPayload{
		Tasks:      []sensor.TaskState{{Name: sensor.TaskRun, Registered: false, Verdict: "not registered"}},
		DBCheck:    "ok",
		EveryHours: 6, LastScheduledAgeH: -1, SiteUp: true,
	}
	s.SetHarness(sensor.Reading{Sensor: "harness", OK: true, TakenAt: time.Now(), Payload: p})
	got := tasksPage(t, s)
	if !got.Read || len(got.Tasks) != 1 || got.Tasks[0].Verdict != "not registered" ||
		got.DBCheck != "ok" || got.LastSchedAgoH != -1 ||
		!strings.Contains(strings.Join(got.Critical, " "), "nothing wakes the ghost") {
		t.Errorf("tasks: %+v", got)
	}
}

func TestCanaryIsReported(t *testing.T) {
	s, _ := newTestServer(t)
	canary := func() bool {
		var sh Shell
		if err := json.Unmarshal(get(t, s, "/api/v1/shell", context.Background()).Body.Bytes(), &sh); err != nil {
			t.Fatal(err)
		}
		return sh.Canary
	}
	if canary() {
		t.Fatal("production reports itself as the canary")
	}
	s.Cfg.ProdStateDir = t.TempDir()
	s.Cfg.UseCanary()
	if !canary() {
		t.Fatal("the canary does not say so")
	}
}

// With the same-user check on, a request must carry a passing verdict. No
// verdict at all (a code path that skipped the check) is a refusal.
func TestSameUserFailsClosed(t *testing.T) {
	s, _ := newTestServer(t)
	s.samePeer = func(net.Addr, net.Addr) error { return nil }
	if w := get(t, s, "/api/v1/runs", context.Background()); w.Code != http.StatusForbidden {
		t.Errorf("no verdict: status %d, want 403", w.Code)
	}
	bad := context.WithValue(context.Background(), peerKey{}, peerVerdict{err: errors.New("another user")})
	if w := get(t, s, "/api/v1/runs", bad); w.Code != http.StatusForbidden {
		t.Errorf("failing verdict: status %d, want 403", w.Code)
	}
	good := context.WithValue(context.Background(), peerKey{}, peerVerdict{})
	if w := get(t, s, "/api/v1/runs", good); w.Code != http.StatusOK {
		t.Errorf("passing verdict: status %d, want 200", w.Code)
	}
}

// End to end over a real socket: Listen with SameUser on, then this process
// (the same user, obviously) asks for a page and is answered.
func TestListenSameUserAnswersItsOwner(t *testing.T) {
	s, _ := newTestServer(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	errc := make(chan error, 1)
	go func() { errc <- s.Listen(ctx, Options{Port: port, SameUser: true}) }()
	var resp *http.Response
	for i := 0; i < 50; i++ {
		resp, err = http.Get("http://" + Addr(port) + "/api/v1/runs")
		if err == nil {
			break
		}
		select {
		case e := <-errc:
			t.Skipf("same-user check unavailable here: %v", e)
		case <-time.After(50 * time.Millisecond):
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("own process refused: %d %s", resp.StatusCode, b)
	}
}
