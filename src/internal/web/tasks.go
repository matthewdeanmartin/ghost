package web

import (
	"net/http"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// The tasks page: the ghost's own service. What wakes it, what keeps it
// running, its logs and database, and how this site is being served.
//
// THIS PACKAGE STILL EXECUTES NOTHING (property 3). Asking Task Scheduler is a
// subprocess, so it happens in the harness sensor, run by `ghost serve` on a
// timer outside any request; this page only renders the latest reading.

// ServeInfo is how the site is being served, set once by `ghost serve`.
type ServeInfo struct {
	URL        string
	TLS        bool
	CertNames  string
	CertExpiry time.Time
	SameUser   bool
}

type harnessBox struct {
	mu sync.Mutex
	r  sensor.Reading
}

// SetHarness stores the latest harness reading for the tasks page.
func (s *Server) SetHarness(r sensor.Reading) {
	s.harness.mu.Lock()
	s.harness.r = r
	s.harness.mu.Unlock()
}

func (s *Server) handleTasks(r *http.Request) (string, any, error) {
	s.harness.mu.Lock()
	rd := s.harness.r
	s.harness.mu.Unlock()
	m := map[string]any{"Nav": "tasks", "Serve": s.Serve, "Reading": rd}
	if p, ok := rd.Payload.(sensor.HarnessPayload); ok {
		crit, warn := p.Problems()
		m["P"], m["Crit"], m["Warn"] = p, crit, warn
	}
	if !s.Serve.CertExpiry.IsZero() {
		m["CertDays"] = int(time.Until(s.Serve.CertExpiry).Hours() / 24)
	}
	return "tasks", m, nil
}
