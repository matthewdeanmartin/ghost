// Package hub carries cases and pen pal letters to the hub, and brings back what
// the agent there said.
//
// Go calls out. Nothing calls in, so no port is opened for this. What comes back
// is text to read and one of a few words for a case's state. None of it is run.
package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// File sits in the state directory, so a canary and production report to
// different hubs. Without it this computer reports to nobody.
const File = "hub.json"

type Config struct {
	URL     string `json:"url"`
	Machine string `json:"machine"`
	Key     string `json:"key"`
	// Agent is what the household calls whoever answers. Dot, unless it says.
	Agent string `json:"agent,omitempty"`
}

// Load returns nil when no hub is set up.
func Load(stateDir string) (*Config, error) {
	if stateDir == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(filepath.Join(stateDir, File))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c := Config{Agent: "Dot"}
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("%s is not readable JSON", File)
	}
	u, err := url.Parse(c.URL)
	local := err == nil && u.Scheme == "http" && u.Hostname() == "127.0.0.1"
	if err != nil || u.Host == "" || u.User != nil || u.Scheme != "https" && !local {
		return nil, fmt.Errorf("%s needs an https address", File)
	}
	if c.Machine == "" || c.Key == "" {
		return nil, fmt.Errorf("%s has no machine name or key", File)
	}
	return &c, nil
}

// Answer is what the agent said on a case.
type Answer struct {
	ID          string `json:"id"`
	Number      int64  `json:"number"`
	Body        string `json:"body"`
	At          string `json:"at"`
	Status      string `json:"status"`
	WaitingOn   string `json:"waiting_on"`
	SnoozeUntil string `json:"snooze_until"`
}

type Letter struct {
	ID   string `json:"id"`
	Body string `json:"body"`
	At   string `json:"at"`
}

type Reply struct {
	Answers   []Answer `json:"answers"`
	Letters   []Letter `json:"letters"`
	AgentSeen string   `json:"agent_seen"`
}

type wireCase struct {
	Number      int64    `json:"number"`
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Severity    string   `json:"severity"`
	Status      string   `json:"status"`
	WaitingOn   string   `json:"waiting_on"`
	OpenedBy    string   `json:"opened_by"`
	Summary     string   `json:"summary"`
	Evidence    []string `json:"evidence"`
	NextStep    string   `json:"next_step"`
	FixedWhen   string   `json:"fixed_when"`
	OpenedAt    string   `json:"opened_at"`
	UpdatedAt   string   `json:"updated_at"`
	SnoozeUntil string   `json:"snooze_until"`
	Reason      string   `json:"reason"`
}

type wireComment struct {
	ID     string `json:"id"`
	Number int64  `json:"number"`
	Author string `json:"author"`
	Body   string `json:"body"`
	At     string `json:"at"`
}

type request struct {
	Version  string        `json:"version"`
	About    string        `json:"about"`
	Profile  *Profile      `json:"profile,omitempty"`
	Cases    []wireCase    `json:"cases"`
	Comments []wireComment `json:"comments"`
	Letters  []Letter      `json:"letters"`
	Taken    []string      `json:"taken"`
}

// Profile is what Go knows about this computer, so the agent can tell trouble
// from a computer that nobody is using. The hub keeps only the latest.
type Profile struct {
	At       string    `json:"at"`
	OS       string    `json:"os"`
	Facts    []Fact    `json:"facts"`
	Services []Service `json:"services"`
	// Idle counts services that are installed and neither run nor try to.
	Idle int `json:"idle_services"`
}

// Fact is one measurement in Go's words. Known is false when it could not be
// measured, and Value then says why. That is never the same as healthy.
type Fact struct {
	Topic string `json:"topic"` // use, health or backup
	What  string `json:"what"`
	Value string `json:"value"`
	Known bool   `json:"known"`
	At    string `json:"at"`
}

type Service struct {
	Name  string   `json:"name"`
	Kind  string   `json:"kind"`
	State string   `json:"state"`
	Ports []string `json:"ports"`
	At    string   `json:"at"`
}

// clean is a profile as it leaves the house.
func (p Profile) clean() *Profile {
	c := Profile{At: p.At, OS: out(p.OS, 200), Facts: []Fact{}, Services: []Service{}, Idle: p.Idle}
	for _, f := range p.Facts[:min(40, len(p.Facts))] {
		f.What, f.Value = out(f.What, 100), out(f.Value, 1000)
		c.Facts = append(c.Facts, f)
	}
	for _, s := range p.Services[:min(100, len(p.Services))] {
		s.Name, s.State, s.Ports = out(s.Name, 200), out(s.State, 100), append([]string{}, s.Ports[:min(20, len(s.Ports))]...)
		c.Services = append(c.Services, s)
	}
	return &c
}

// out is text as it leaves the house: without anything that looks like a key,
// and within the hub's limits, which count UTF-16 units.
func out(s string, n int) string {
	s = strings.ToValidUTF8(advisor.Redact(s), "")
	if r := []rune(s); len(r) > n/2 {
		return string(r[:n/2-1]) + "…"
	}
	return s
}

var version = regexp.MustCompile(`^[\w.+-]{1,80}$`)

// Send makes one call.
func (c Config) Send(ctx context.Context, release, about string, p *Profile, u store.Unsent) (Reply, error) {
	var r Reply
	if !version.MatchString(release) {
		release = "unknown"
	}
	body := request{Version: release, About: out(about, 200), Cases: []wireCase{}, Comments: []wireComment{}, Letters: []Letter{}, Taken: u.Taken}
	if body.Taken == nil {
		body.Taken = []string{}
	}
	if p != nil {
		body.Profile = p.clean()
	}
	for _, k := range u.Cases {
		w := wireCase{Number: k.ID, Key: out(k.Key, 200), Title: out(k.Title, 300), Severity: k.Severity, Status: k.Status, WaitingOn: k.WaitingOn, OpenedBy: k.OpenedBy,
			Summary: out(k.Summary, 4000), Evidence: []string{}, NextStep: out(k.NextStep, 1000), FixedWhen: out(k.FixedWhen, 500),
			OpenedAt: k.OpenedAt, UpdatedAt: k.UpdatedAt, SnoozeUntil: k.SnoozeUntil, Reason: out(k.Reason, 1000)}
		for _, e := range k.Evidence[:min(20, len(k.Evidence))] {
			w.Evidence = append(w.Evidence, out(e, 1000))
		}
		body.Cases = append(body.Cases, w)
	}
	for _, m := range u.Comments {
		body.Comments = append(body.Comments, wireComment{m.ID, m.CaseID, m.Author, out(m.Body, 4000), m.At})
	}
	for _, l := range u.Letters {
		body.Letters = append(body.Letters, Letter{l.ID, out(l.Body, 4000), l.At})
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return r, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.URL, "/")+"/v1/sync", bytes.NewReader(raw))
	if err != nil {
		return r, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return r, errors.New("the hub did not answer") // the full error names its address
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return r, errors.New("the hub's answer was cut short")
	}
	if res.StatusCode != http.StatusOK {
		var why struct{ Error, At string }
		_ = json.Unmarshal(answer, &why)
		return r, fmt.Errorf("the hub refused: %d %s", res.StatusCode, strings.TrimSpace(clean(why.Error+" "+why.At, 80)))
	}
	if err := json.Unmarshal(answer, &r); err != nil {
		return r, errors.New("the hub's answer was not readable")
	}
	return r, nil
}

func clean(s string, n int) string {
	s = strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' {
			return ' '
		}
		return r
	}, s)
	return s[:min(n, len(s))]
}
