package web

import (
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// The tasks page: the ghost's own service. What wakes it, what keeps it
// running, its logs and database, and how this site is being served.
//
// THIS PACKAGE STILL EXECUTES NOTHING (property 3). Asking Task Scheduler is a
// subprocess, so it happens in the harness sensor, run by `ghost serve` on a
// timer outside any request; the API only returns the latest reading.

// ServeInfo is how the site is being served, set once by `ghost serve`.
type ServeInfo struct {
	URL        string
	OtherURL   string // the other realm's site (canary from prod, prod from canary)
	TLS        bool
	CertNames  string
	CertExpiry time.Time
	SameUser   bool
	// PostOffice says where the post office listens (S46), or why it
	// does not.
	PostOffice string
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
