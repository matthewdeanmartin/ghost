// Package sensor holds the ghost's read-only machine readers.
//
// Sensors READ. They never change machine state. Where a fix is obvious, the
// ghost's output is a recommendation for the operator -- see AGENTS.md
// constraints #2 and #4.
package sensor

import (
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"
)

// Tier controls how often a sensor runs. One wake-up should not run everything:
// the chosen model fails a brevity probe at 60 tokens, so a twenty-sensor dump
// cannot produce a readable letter.
type Tier int

const (
	Tier0 Tier = iota // cheap, every run
	Tier1             // moderate, a few times a day
	Tier2             // expensive or noisy, daily at most
)

// Reading is one sensor execution.
type Reading struct {
	Sensor  string    `json:"sensor"`
	TakenAt time.Time `json:"taken_at"`
	OK      bool      `json:"ok"`
	Err     string    `json:"err,omitempty"`
	Payload any       `json:"payload"`
}

func (r Reading) PayloadJSON() string {
	if r.Payload == nil {
		return "{}"
	}
	b, err := json.Marshal(r.Payload)
	if err != nil {
		// A payload that will not marshal is a programming error, but losing
		// the whole reading over it would be worse than recording the problem.
		b, _ = json.Marshal(map[string]string{"marshal_error": err.Error()})
	}
	return string(b)
}

// Sensor is the one interface every reader implements.
//
// Read deliberately returns NO error. A sensor that fails is itself a fact
// worth storing -- "the temperature sensor needs admin and we are unelevated"
// is useful -- and returning an error invites a caller to drop it on the floor.
// Failure is a Reading with OK=false and Err set.
type Sensor interface {
	Name() string
	Tier() Tier
	Read(ctx context.Context) Reading
}

// Fail is the conventional way for a sensor to report its own failure.
func Fail(name string, err error) Reading {
	msg := "unknown error"
	if err != nil {
		msg = err.Error()
	}
	return Reading{Sensor: name, TakenAt: time.Now().UTC(), OK: false,
		Err: msg, Payload: map[string]any{}}
}

// ---------------------------------------------------------------- registry

var (
	mu       sync.RWMutex
	registry = map[string]Sensor{}
)

// Register adds a sensor. Called from each sensor file's init().
func Register(s Sensor) {
	mu.Lock()
	defer mu.Unlock()
	registry[s.Name()] = s
}

func Get(name string) (Sensor, bool) {
	mu.RLock()
	defer mu.RUnlock()
	s, ok := registry[name]
	return s, ok
}

// All returns every registered sensor, name-sorted so output is stable. A
// nondeterministic sensor order would make two otherwise identical runs produce
// different-looking letters, which makes real changes hard to spot.
func All() []Sensor {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Sensor, 0, len(registry))
	for _, s := range registry {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

func Names() []string {
	out := []string{}
	for _, s := range All() {
		out = append(out, s.Name())
	}
	return out
}

// Source is the seam that makes S4's recorded fixtures possible: a simulated
// run and a live run differ ONLY in which Source was constructed. Everything
// downstream -- model call, grammar, store, Maildir write -- is identical code.
type Source interface {
	Sensors() []Sensor
}

type liveSource struct{}

func (liveSource) Sensors() []Sensor { return All() }

// Live returns the real registry.
func Live() Source { return liveSource{} }
