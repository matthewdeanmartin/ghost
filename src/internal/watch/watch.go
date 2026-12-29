// Package watch keeps an eye on the house between wake-ups. A waking sees one
// moment in six hours. The site process never sleeps, so it asks the same few
// addresses every twenty minutes and remembers when one stopped answering.
//
// It opens a connection, or asks a website for one page. It sends no
// credentials and changes nothing. The addresses come from local configuration.
package watch

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
)

// Target is one thing to ask: tcp://host:port, or a website.
type Target struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	// Dial replaces the host when connecting, for a name this machine cannot
	// look up. The website still hears its own name.
	Dial string `json:"dial,omitempty"`
	// Also are other addresses that count. One answer is enough.
	Also []string `json:"also,omitempty"`
}

// Outage is a stretch with no answer. An empty To has not ended.
type Outage struct {
	Name string    `json:"name"`
	From time.Time `json:"from"`
	To   time.Time `json:"to"`
	Why  string    `json:"why"`
}

type State struct {
	Name    string    `json:"name"`
	Checks  int       `json:"checks"`
	Misses  int       `json:"misses"` // in a row
	First   time.Time `json:"first_miss"`
	Why     string    `json:"why,omitempty"`
	Down    bool      `json:"down"`
	Millis  []int     `json:"millis,omitempty"` // the last day of answers
	Expires time.Time `json:"expires"`          // a website's certificate
}

// Log is what the watch remembers.
type Log struct {
	Since   time.Time `json:"since"` // watching without a break since
	Seen    time.Time `json:"seen"`
	States  []State   `json:"states"`
	Outages []Outage  `json:"outages"`
}

const (
	Every = 20 * time.Minute
	// One lost packet is not an outage, so a miss is asked about once more,
	// this much later.
	again    = time.Minute
	patience = 2
	keep     = 14 * 24 * time.Hour
	// A gap longer than this means nobody was watching.
	Stale = 2*Every + 5*time.Minute
)

func Path(state string) string { return filepath.Join(state, "run", "watch.json") }

func (t Target) Valid() error {
	if strings.TrimSpace(t.Name) == "" || len(t.Name) > 60 || strings.ContainsAny(t.Name, "\r\n") {
		return errors.New("a watched address needs a short name")
	}
	for _, raw := range append([]string{t.URL}, t.Also...) {
		u, err := url.Parse(raw)
		if err != nil || u.User != nil || u.Hostname() == "" {
			return fmt.Errorf("%s: use http, https or tcp://host:port, with no password in it", t.Name)
		}
		switch u.Scheme {
		case "http", "https":
		case "tcp":
			if u.Port() == "" {
				return fmt.Errorf("%s: tcp needs a port", t.Name)
			}
		default:
			return fmt.Errorf("%s: use http, https or tcp://host:port", t.Name)
		}
	}
	return nil
}

// Ask tries a target once. expires is a website's certificate end.
func Ask(ctx context.Context, t Target) (took time.Duration, expires time.Time, err error) {
	for _, raw := range append([]string{t.URL}, t.Also...) {
		if took, expires, err = ask(ctx, raw, t.Dial); err == nil {
			return
		}
	}
	return
}

func ask(ctx context.Context, raw, dial string) (time.Duration, time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	u, err := url.Parse(raw)
	if err != nil {
		return 0, time.Time{}, err
	}
	start := time.Now()
	d := &net.Dialer{}
	if u.Scheme == "tcp" {
		addr := u.Host
		if dial != "" {
			addr = dial
		}
		c, err := d.DialContext(ctx, "tcp", addr)
		if err == nil {
			c.Close()
		} else if errors.Is(err, syscall.ECONNREFUSED) {
			err = nil // something is there to refuse
		}
		return time.Since(start), time.Time{}, plain(err)
	}
	client := http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{DisableKeepAlives: true,
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				if dial != "" {
					addr = dial
				}
				return d.DialContext(ctx, network, addr)
			},
			// Asks whether the site answers and when its certificate ends. A
			// house certificate is signed by the house. Nothing private is sent.
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return 0, time.Time{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, time.Time{}, plain(err)
	}
	resp.Body.Close()
	var expires time.Time
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		expires = resp.TLS.PeerCertificates[0].NotAfter
	}
	if resp.StatusCode == 404 || resp.StatusCode >= 500 {
		return time.Since(start), expires, fmt.Errorf("it answered %d", resp.StatusCode)
	}
	return time.Since(start), expires, nil
}

// plain is a reason a person can read.
func plain(err error) error {
	var dns *net.DNSError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &dns):
		return errors.New("its name could not be looked up")
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("no answer in 8 seconds")
	case errors.Is(err, syscall.ECONNREFUSED):
		return errors.New("the connection was refused")
	case errors.Is(err, syscall.EHOSTUNREACH), errors.Is(err, syscall.ENETUNREACH):
		return errors.New("there was no route to it")
	}
	return errors.New("the connection failed")
}

// Note records one try. It reports whether something started or ended.
func (l *Log) Note(name string, now time.Time, took time.Duration, expires time.Time, err error) bool {
	i := slices.IndexFunc(l.States, func(s State) bool { return s.Name == name })
	if i < 0 {
		l.States = append(l.States, State{Name: name})
		i = len(l.States) - 1
	}
	s := &l.States[i]
	s.Checks++
	if !expires.IsZero() {
		s.Expires = expires
	}
	if err == nil {
		s.Millis = append(s.Millis, int(took.Milliseconds()))
		if n := len(s.Millis); n > 72 {
			s.Millis = s.Millis[n-72:]
		}
		was := s.Down
		s.Misses, s.Down, s.Why = 0, false, ""
		if was {
			for j := range l.Outages {
				if l.Outages[j].Name == name && l.Outages[j].To.IsZero() {
					l.Outages[j].To = now
				}
			}
		}
		return was
	}
	if s.Misses == 0 {
		s.First = now
	}
	s.Misses++
	s.Why = err.Error()
	if s.Misses != patience || s.Down {
		return false
	}
	s.Down = true
	l.Outages = append(l.Outages, Outage{Name: name, From: s.First, Why: s.Why})
	return true
}

// Resume opens a saved log. Time spent switched off is not an outage, and an
// outage open when the watch stopped ends where the watching did.
func (l *Log) Resume(now time.Time, names []string) {
	if l.Seen.IsZero() || now.Sub(l.Seen) > Stale || now.Before(l.Seen) {
		for i := range l.Outages {
			if l.Outages[i].To.IsZero() {
				l.Outages[i].To = l.Seen
			}
		}
		for i := range l.States {
			l.States[i].Down, l.States[i].Misses = false, 0
		}
		l.Since = now
	}
	l.States = slices.DeleteFunc(l.States, func(s State) bool { return !slices.Contains(names, s.Name) })
	l.Outages = slices.DeleteFunc(l.Outages, func(o Outage) bool {
		return !o.To.IsZero() && now.Sub(o.To) > keep || o.To.IsZero() && !slices.Contains(names, o.Name)
	})
}

// next is how long to wait before asking again.
func (l *Log) next() time.Duration {
	if slices.ContainsFunc(l.States, func(s State) bool { return s.Misses > 0 && !s.Down }) {
		return again
	}
	return Every
}

// Run watches until ctx is done.
func Run(ctx context.Context, path string, targets []Target, logf func(string, ...any)) {
	var l Log
	_ = marker.Read(path, &l)
	var names []string
	for _, t := range targets {
		names = append(names, t.Name)
	}
	l.Resume(time.Now(), names)
	for {
		type answer struct {
			took    time.Duration
			expires time.Time
			err     error
		}
		answers := make([]chan answer, len(targets))
		for i, t := range targets {
			answers[i] = make(chan answer, 1)
			go func() {
				took, expires, err := Ask(ctx, t)
				answers[i] <- answer{took, expires, err}
			}()
		}
		for i, t := range targets {
			a := <-answers[i]
			if ctx.Err() != nil {
				return
			}
			if l.Note(t.Name, time.Now(), a.took, a.expires, a.err) {
				if a.err != nil {
					logf("watch: %s stopped answering: %v", t.Name, a.err)
				} else {
					logf("watch: %s is answering again", t.Name)
				}
			}
		}
		l.Seen = time.Now()
		if err := marker.Write(path, l); err != nil {
			logf("watch: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(l.next()):
		}
	}
}
