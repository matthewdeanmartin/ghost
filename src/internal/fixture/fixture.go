// Package fixture records and replays real sensor readings.
//
// THE READINGS ARE RECORDED FROM THE REAL MACHINE, never invented. S1 made this
// possible on purpose by storing raw unjudged reading.payload separately from
// the model's interpretation, so every real run deposits a future fixture.
//
// Invented fixtures drift from reality in exactly the ways that matter:
// plausible numbers no real disk produces, field combinations that cannot
// occur. The bench learned this the expensive way -- a test whose control
// condition is subtly wrong looks fine and reports noise.
//
// RULE: a fixture is a transcript, or it is LABELLED a synthetic. A letter
// generated from any fixture is watermarked in its subject, so a simulated
// letter can never be mistaken for an observation. That is the same discipline
// as the void/fail distinction: the system must be able to say "this is not a
// real measurement".
package fixture

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Source values. Only these two.
const (
	SourceTranscript = "transcript" // recorded from the real machine, unedited
	SourceSynthetic  = "synthetic"  // derived from a transcript, edits declared
)

type Edit struct {
	Sensor string `json:"sensor"`
	Path   string `json:"path"`
	From   any    `json:"from"`
	To     any    `json:"to"`
	Why    string `json:"why"`
}

type Manifest struct {
	Name       string   `json:"name"`
	RecordedAt string   `json:"recorded_at"`
	Source     string   `json:"source"`
	Base       string   `json:"base,omitempty"` // for a synthetic: its transcript
	Edits      []Edit   `json:"edits"`
	Note       string   `json:"note,omitempty"`
	Sensors    []string `json:"sensors"`
	// Scrubbed records that operator traces were removed and the fixture is
	// safe to commit. An unscrubbed fixture must never be committed: it is
	// recorded from a real machine and can contain volume labels and SSIDs.
	Scrubbed bool `json:"scrubbed"`
}

// IsSynthetic reports whether any value was hand-edited.
func (m Manifest) IsSynthetic() bool {
	return m.Source == SourceSynthetic || len(m.Edits) > 0
}

// Validate catches the two ways a manifest can lie.
func (m Manifest) Validate() error {
	if m.Name == "" {
		return fmt.Errorf("fixture has no name")
	}
	switch m.Source {
	case SourceTranscript:
		// A transcript with edits is a synthetic that forgot to say so. This
		// is the check that keeps the distinction meaningful.
		if len(m.Edits) > 0 {
			return fmt.Errorf("fixture %q claims source=transcript but declares %d edits; "+
				"an edited fixture is a synthetic", m.Name, len(m.Edits))
		}
	case SourceSynthetic:
		if len(m.Edits) == 0 {
			return fmt.Errorf("fixture %q claims source=synthetic but declares no edits; "+
				"say what was changed or call it a transcript", m.Name)
		}
		for i, e := range m.Edits {
			if e.Why == "" {
				return fmt.Errorf("fixture %q edit %d has no reason", m.Name, i)
			}
		}
	default:
		return fmt.Errorf("fixture %q has source %q; must be %q or %q",
			m.Name, m.Source, SourceTranscript, SourceSynthetic)
	}
	return nil
}

// Dir is a fixture on disk: a manifest plus one JSON per sensor.
type Dir struct {
	Path     string
	Manifest Manifest
}

const manifestName = "manifest.json"

// Load reads a fixture directory.
func Load(path string) (*Dir, error) {
	b, err := os.ReadFile(filepath.Join(path, manifestName))
	if err != nil {
		return nil, fmt.Errorf("fixture: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("fixture %s: %w", path, err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &Dir{Path: path, Manifest: m}, nil
}

// SensorJSON returns the recorded payload for one sensor.
func (d *Dir) SensorJSON(sensor string) ([]byte, error) {
	return os.ReadFile(filepath.Join(d.Path, sensor+".json"))
}

// List enumerates fixtures under root.
func List(root string) ([]*Dir, error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []*Dir
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		d, err := Load(filepath.Join(root, e.Name()))
		if err != nil {
			// A broken fixture must be visible, not skipped silently.
			return out, err
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Manifest.Name < out[j].Manifest.Name })
	return out, nil
}

// Write saves a fixture: the manifest plus one file per sensor payload.
func Write(root string, m Manifest, payloads map[string]json.RawMessage) (string, error) {
	if err := m.Validate(); err != nil {
		return "", err
	}
	dir := filepath.Join(root, m.Name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	m.Sensors = nil
	for s := range payloads {
		m.Sensors = append(m.Sensors, s)
	}
	sort.Strings(m.Sensors)
	if m.RecordedAt == "" {
		m.RecordedAt = time.Now().UTC().Format(time.RFC3339)
	}
	mb, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, manifestName), append(mb, '\n'), 0o600); err != nil {
		return "", err
	}
	for s, p := range payloads {
		var pretty any
		if json.Unmarshal(p, &pretty) == nil {
			if b, err := json.MarshalIndent(pretty, "", "  "); err == nil {
				p = append(b, '\n')
			}
		}
		if err := os.WriteFile(filepath.Join(dir, s+".json"), p, 0o600); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// ---------------------------------------------------------------- scrubbing

// Scrub removes operator traces from a payload so the fixture can be committed.
//
// This repo is PUBLIC. A recorded fixture can contain SSIDs (where the laptop
// has been), volume labels and user paths. Scrub drops or replaces them; the
// measurements that make the fixture useful -- percentages, sizes, counts,
// states -- are untouched.
//
// SCRUBBING IS BY VALUE SHAPE, NOT BY KEY NAME.
//
// The first version dropped any key called "profiles", which duly destroyed
// `firewall.profiles` -- the Domain/Private/Public firewall profiles, which are
// not operator traces at all and are the entire point of that sensor. Keying on
// a name is guessing; two sensors are allowed to use the same word.
//
// So: an array element is dropped only if it is an OBJECT CONTAINING AN "ssid"
// KEY. That is the actual shape of the thing being protected, and it cannot
// collide with a firewall profile, which has no such field.
func Scrub(payload []byte) ([]byte, []string, error) {
	var v any
	if err := json.Unmarshal(payload, &v); err != nil {
		return nil, nil, err
	}
	var removed []string
	v = scrubValue(v, "", &removed)
	out, err := json.Marshal(v)
	return out, removed, err
}

// hasSSID reports whether a value is an object carrying an ssid field.
func hasSSID(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for k := range m {
		if strings.EqualFold(k, "ssid") {
			return true
		}
	}
	return false
}

func scrubValue(v any, key string, removed *[]string) any {
	switch t := v.(type) {
	case map[string]any:
		for k, child := range t {
			if strings.EqualFold(k, "ssid") {
				t[k] = "<scrubbed-ssid>"
				*removed = append(*removed, "ssid")
				continue
			}
			// An array of ssid-bearing objects is the SSID list, whatever the
			// field happens to be called. The COUNT lives in a separate field
			// and is what has analytic value, so dropping the list costs the
			// fixture nothing.
			if arr, isArr := child.([]any); isArr && len(arr) > 0 && hasSSID(arr[0]) {
				t[k] = []any{}
				*removed = append(*removed, k+" (ssid list)")
				continue
			}
			if str, isStr := child.(string); isStr && looksLikeUserPath(str) {
				t[k] = redactPath(str)
				*removed = append(*removed, k+" (path)")
				continue
			}
			t[k] = scrubValue(child, k, removed)
		}
		return t
	case []any:
		kept := make([]any, 0, len(t))
		for _, child := range t {
			if hasSSID(child) {
				*removed = append(*removed, key+" (ssid entry)")
				continue
			}
			kept = append(kept, scrubValue(child, key, removed))
		}
		return kept
	case string:
		if looksLikeUserPath(t) {
			*removed = append(*removed, key+" (path)")
			return redactPath(t)
		}
		return t
	}
	return v
}

func looksLikeUserPath(s string) bool {
	l := strings.ToLower(s)
	return strings.Contains(l, `:\users\`) || strings.Contains(l, ":/users/") ||
		strings.Contains(l, "/home/")
}

// redactPath keeps the shape of a path while dropping the username.
func redactPath(s string) string {
	for _, marker := range []string{`\Users\`, `/Users/`, "/home/"} {
		i := strings.Index(s, marker)
		if i < 0 {
			// try case-insensitively
			i = strings.Index(strings.ToLower(s), strings.ToLower(marker))
		}
		if i < 0 {
			continue
		}
		rest := s[i+len(marker):]
		sep := strings.IndexAny(rest, `\/`)
		if sep < 0 {
			return s[:i] + marker + "<user>"
		}
		return s[:i] + marker + "<user>" + rest[sep:]
	}
	return s
}
