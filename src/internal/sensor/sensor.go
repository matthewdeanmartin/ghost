// Package sensor holds the ghost's read-only machine readers.
//
// Sensors READ. They never change machine state. Where a fix is obvious, the
// ghost's output is a recommendation for the operator -- see CONTRIBUTING.md
// constraints #2 and #4.
package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
)

// Tier controls how often a sensor runs. One wake-up should not run everything:
// the chosen model fails a brevity probe at 60 tokens, so a twenty-sensor dump
// cannot produce a readable letter.
type Tier int

const (
	Tier0    Tier = iota // cheap, every run
	Tier1                // moderate, a few times a day
	Tier2                // expensive or noisy, daily at most
	OnDemand             // explicit probe, manual run or fixture only
)

// Reading is one sensor execution.
type Reading struct {
	Sensor  string    `json:"sensor"`
	TakenAt time.Time `json:"taken_at"`
	OK      bool      `json:"ok"`
	Err     string    `json:"err,omitempty"`
	Payload any       `json:"payload"`

	// Severity is the floor computed IN GO from the measurement, before any
	// model sees it. The model may escalate but never talk it down: a model
	// that goes haywire must not be able to suppress a real alert.
	Severity string `json:"severity"`

	// Interesting is whether this reading is worth a model call at all.
	//
	// With fourteen sensors, judging every reading separately would mean
	// fourteen generations per wake-up at ~36 tok/s -- minutes of GPU for a
	// letter saying everything is fine. Go decides what is worth saying; the
	// model only judges and phrases what Go flagged. A quiet sensor is still
	// RECORDED in full, it just does not get prose.
	Interesting bool `json:"interesting"`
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
//
// A failed sensor is Interesting only if it USED to work: a sensor that has
// never been able to run on this machine (smart without smartmontools, thermal
// without elevation) is a known gap, and reporting it every six hours is noise.
// Callers that know better can override.
func Fail(name string, err error) Reading {
	msg := "unknown error"
	if err != nil {
		msg = err.Error()
	}
	return Reading{Sensor: name, TakenAt: time.Now().UTC(), OK: false,
		Err: msg, Payload: map[string]any{}, Severity: "info"}
}

// ok builds a successful reading with its Go-computed severity floor.
func ok(name string, payload any, severity string, interesting bool) Reading {
	if severity == "" {
		severity = "info"
	}
	return Reading{Sensor: name, TakenAt: time.Now().UTC(), OK: true,
		Payload: payload, Severity: severity, Interesting: interesting}
}

// ---------------------------------------------------------------- registry

var (
	mu  sync.RWMutex
	reg = map[string]Sensor{}
)

// Register adds a sensor. Called from each sensor file's init().
func Register(s Sensor) {
	mu.Lock()
	defer mu.Unlock()
	reg[s.Name()] = s
}

func Get(name string) (Sensor, bool) {
	mu.RLock()
	defer mu.RUnlock()
	s, ok := reg[name]
	return s, ok
}

// All returns every registered sensor, name-sorted so output is stable. A
// nondeterministic sensor order would make two otherwise identical runs produce
// different-looking letters, which makes real changes hard to spot.
func All() []Sensor {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Sensor, 0, len(reg))
	for _, s := range reg {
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

// Only replaces the registry, for an installation with its own set.
func Only(list []Sensor) {
	mu.Lock()
	defer mu.Unlock()
	clear(reg)
	for _, s := range list {
		reg[s.Name()] = s
	}
}

// Settings is what the ghost pushes into the registry before a run.
//
// Sensors deliberately do not import config: a sensor that reaches into global
// configuration cannot be tested in isolation, and S4's fixtures depend on
// constructing them freely. Settings are pushed in, never pulled.
type Settings struct {
	ModelBaseURL                 string
	CalibreEnabled               bool
	ImmichDir, ImmichURL, RunDir string
	CheckImmichReleases          bool
	IgnoreVolumes                map[string]string
	DiskWarnFreeGB               float64
	DiskCritFreeGB               float64
	DiskFillDays                 float64
	DiskJumpGB                   float64
	PeakFreeGB                   func(context.Context, time.Time, time.Time) (map[string]float64, error)
	// DiskHistory backs the derived disk_growth sensor. When nil, disk_growth
	// is not registered at all -- better absent than present and always failing.
	DiskHistory func(ctx context.Context, n int) ([]DiskSample, error)
	CPUHistory  func(context.Context) ([]DockerCPUPayload, error)
	// DiskUsageLast returns the latest stored disk_usage scans, for comparison
	// and cooldown. Home is the one user profile disk_usage scans.
	DiskUsageLast func(ctx context.Context) (*DiskUsagePayload, error)
	Home          string
	// Harness backs the harness sensor (the ghost's own service). Nil: not
	// registered, as with DiskHistory.
	Harness *HarnessSettings
}

// Configure applies operator settings to registered sensors.
func Configure(st Settings) {
	mu.Lock()
	defer mu.Unlock()
	reg["model_gpu"] = ModelGPU{BaseURL: st.ModelBaseURL, RunDir: st.RunDir}
	if d, ok := reg["disk"].(Disk); ok {
		d.Skip = st.IgnoreVolumes
		d.WarnFreeGB = st.DiskWarnFreeGB
		d.CritFreeGB = st.DiskCritFreeGB
		reg["disk"] = d
	}
	if d, ok := reg["disk_usage"].(DiskUsage); ok {
		d.Skip = st.IgnoreVolumes
		d.WarnFreeGB = st.DiskWarnFreeGB
		d.Home = st.Home
		d.JumpGB = st.DiskJumpGB
		d.PeakFreeGB = st.PeakFreeGB
		d.Last = st.DiskUsageLast
		reg["disk_usage"] = d
	}
	reg["docker_cpu"] = DockerCPU{History: st.CPUHistory}
	delete(reg, "immich")
	delete(reg, "calibre_web")
	delete(reg, "calibre_inventory")
	delete(reg, "immich_inventory")
	if st.CalibreEnabled {
		reg["calibre_web"] = Calibre{RunDir: st.RunDir}
		reg["calibre_inventory"] = ComposeInventory{inventory.Books, filepath.Join(os.Getenv("LOCALAPPDATA"), "Ghost", "CalibreWeb")}
	}
	delete(reg, "immich_release")
	if st.ImmichDir != "" {
		reg["immich"] = Immich{URL: st.ImmichURL}
		reg["immich_inventory"] = ComposeInventory{inventory.Immich, st.ImmichDir}
		if st.CheckImmichReleases {
			reg["immich_release"] = ImmichRelease{RunDir: st.RunDir}
		}
	}
	if st.DiskHistory != nil {
		reg["disk_growth"] = DiskGrowth{History: st.DiskHistory, FillDays: st.DiskFillDays}
	}
	if st.Harness != nil {
		reg["harness"] = Harness{Cfg: *st.Harness}
	}
}

// Revive turns a recorded JSON payload back into a typed Reading, re-graded by
// the SAME classifier a live reading goes through.
//
// It lives in this package because only this package knows the payload types,
// and because re-grading is the point: a fixture that carried its own stored
// severity would silently test whatever policy was in force when it was
// recorded. The payload is ground truth; the verdict is always recomputed.
//
// A sensor whose payload type is not listed here replays as a generic reading
// with no severity, which is honest -- better than guessing a verdict.
func Revive(name string, payload []byte) (Reading, error) {
	// Older fixtures retain their raw observation without reviving the retired mtime rule.
	if name == "lab_drift" && json.Valid(payload) {
		return ok(name, json.RawMessage(payload), "info", false), nil
	}
	mu.RLock()
	s, known := reg[name]
	mu.RUnlock()
	if !known {
		return Reading{}, fmt.Errorf("revive: no sensor named %q is registered", name)
	}
	rd, err := revivePayload(name, payload, s)
	if err != nil {
		return Reading{}, fmt.Errorf("revive %s: %w", name, err)
	}
	rd.TakenAt = time.Now().UTC()
	return rd, nil
}
