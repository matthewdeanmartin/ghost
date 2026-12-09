package fixture

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// Source replays a fixture through the sensor.Source seam.
//
// THE ONLY DIFFERENCE between a simulated run and a real one is which Source
// was constructed. Everything downstream -- the model call, the grammar, the
// validators, the store, the Maildir write -- is identical code. If a simulated
// run took a different branch anywhere else, the simulation would be testing
// the wrong program.
type Source struct {
	dir *Dir
	// Live supplies the sensor list and, crucially, the severity CLASSIFIERS:
	// a replayed reading must be graded by the same Go code as a live one, or
	// the fixture tests the fixture rather than the ghost.
	tiers map[string]sensor.Tier
}

func NewSource(d *Dir) *Source {
	tiers := map[string]sensor.Tier{}
	for _, s := range sensor.All() {
		tiers[s.Name()] = s.Tier()
	}
	return &Source{dir: d, tiers: tiers}
}

func (s *Source) Manifest() Manifest { return s.dir.Manifest }

func (s *Source) Sensors() []sensor.Sensor {
	out := []sensor.Sensor{}
	for _, name := range s.dir.Manifest.Sensors {
		out = append(out, replayed{dir: s.dir, name: name, tier: s.tiers[name]})
	}
	return out
}

type replayed struct {
	dir  *Dir
	name string
	tier sensor.Tier
}

func (r replayed) Name() string      { return r.name }
func (r replayed) Tier() sensor.Tier { return r.tier }

// Read returns the recorded payload, re-graded by the live classifier.
//
// Re-grading matters: the stored severity could be stale if a threshold
// changed, and a fixture that carried its own severity would silently test an
// old policy. The payload is ground truth; the verdict is recomputed.
func (r replayed) Read(ctx context.Context) sensor.Reading {
	raw, err := r.dir.SensorJSON(r.name)
	if err != nil {
		return sensor.Fail(r.name, fmt.Errorf("replay %s: %w", r.name, err))
	}
	// The recorded file is a full Reading if recorded by `ghost fixtures
	// record`, or a bare payload if hand-written. Accept both.
	var full struct {
		Sensor  string          `json:"sensor"`
		TakenAt time.Time       `json:"taken_at"`
		OK      *bool           `json:"ok"`
		Err     string          `json:"err"`
		Payload json.RawMessage `json:"payload"`
	}
	payload := raw
	okFlag := true
	errStr := ""
	if json.Unmarshal(raw, &full) == nil && full.Payload != nil {
		payload = full.Payload
		if full.OK != nil {
			okFlag = *full.OK
		}
		errStr = full.Err
	}
	if !okFlag {
		return sensor.Fail(r.name, fmt.Errorf("%s", errStr))
	}
	rd, err := sensor.Revive(r.name, payload)
	if err != nil {
		return sensor.Fail(r.name, err)
	}
	return rd
}
