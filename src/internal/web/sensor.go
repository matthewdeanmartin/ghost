package web

// A SENSOR'S PAGE (S41): how the ghost reads it, what it read recently, and
// what it concluded. The ground for history and graphs. Payloads are shown
// flattened, as the model is given them: never raw JSON (DESIGN.md).

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/expert"
	"github.com/matthewdeanmartin/ghost/internal/flat"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

type SensorDetail struct {
	Upgrades []sensor.Upgradable `json:"upgrades"`
	Name     string              `json:"name"`
	Tier     string              `json:"tier"`
	Rules    []RuleInfo          `json:"rules"`
	Readings []ReadingRow        `json:"readings"` // newest first
	Findings []Finding           `json:"findings"` // its last 20
}

type RuleInfo struct {
	ID    string `json:"id"`
	Knows string `json:"knows"`
}

type ReadingRow struct {
	ID       int64  `json:"id"`
	RunID    string `json:"runId"`
	TakenAt  string `json:"takenAt"`
	OK       bool   `json:"ok"`
	Err      string `json:"err"`
	Severity string `json:"severity"` // graded by today's rules
	Summary  string `json:"summary"`  // expert.Brief
	Payload  string `json:"payload"`  // flattened key: value lines
}

func (s *Server) v1Sensor(r *http.Request) (any, error) {
	ctx := r.Context()
	name := strings.TrimPrefix(r.URL.Path, "/api/v1/sensors/")
	if sensorName, ok := strings.CutSuffix(name, "/series"); ok {
		return s.v1History(r, sensorName)
	}
	rs, err := s.Store.SensorReadings(ctx, name, qint(r, "n", 30))
	if err != nil {
		return nil, err
	}
	live, registered := sensor.Get(name)
	if !registered && len(rs) == 0 {
		return nil, errNotFound{fmt.Sprintf("no sensor named %q", name)}
	}
	d := SensorDetail{Upgrades: []sensor.Upgradable{}, Name: name, Tier: "unknown", Rules: []RuleInfo{}, Readings: []ReadingRow{}, Findings: []Finding{}}
	if rule := observationRules[name]; rule != "" {
		d.Tier = "every observation"
		d.Rules = append(d.Rules, RuleInfo{ID: name, Knows: rule})
	}
	if rule := houseRules[name]; rule != "" {
		d.Rules = append(d.Rules, RuleInfo{ID: name, Knows: rule})
	}
	if registered {
		d.Tier = tierName(live.Tier())
	}
	for _, ru := range expert.RulesFor(name) {
		d.Rules = append(d.Rules, RuleInfo{ID: ru.ID, Knows: ru.Knows})
	}
	for _, x := range rs {
		row := ReadingRow{ID: x.ID, RunID: x.RunID, TakenAt: x.TakenAt, OK: x.OK, Err: x.Err}
		if x.OK {
			row.Payload = flat.Flatten(string(x.Payload))
			if observationRules[name] != "" {
				row.Summary = observationSummary(name, x.Payload)
			} else if rd, err := sensor.Revive(name, x.Payload); err == nil {
				rd.OK = true
				row.Severity = rd.Severity
				row.Summary = expert.Brief(rd)
				if p, ok := rd.Payload.(sensor.WingetPayload); ok && len(d.Readings) == 0 {
					for _, pkg := range p.Packages {
						// Older readings included the ID at the end of the display name.
						if pkg.ID == "" {
							if i := strings.LastIndexByte(pkg.Name, ' '); i > 0 && strings.Contains(pkg.Name[i+1:], ".") {
								pkg.ID, pkg.Name = pkg.Name[i+1:], pkg.Name[:i]
							}
						}
						d.Upgrades = append(d.Upgrades, pkg)
					}
				}
				if p, ok := rd.Payload.(sensor.DockerCPUPayload); ok && len(p.Containers) > 0 {
					var b strings.Builder
					fmt.Fprintf(&b, "Three samples over %.0f seconds. 100%% is one core.\n", p.Ended.Sub(p.Started).Seconds())
					for _, c := range p.Containers {
						fmt.Fprintf(&b, "%s (%s): %s\n", c.Name, c.Image, c.Comparison())
					}
					row.Payload = strings.TrimSpace(b.String())
				}
			}
		}
		d.Readings = append(d.Readings, row)
	}
	fs, err := s.Store.Findings(ctx, 20, name, "")
	if err != nil {
		return nil, err
	}
	d.Findings = toFindings(fs)
	return d, nil
}

func tierName(t sensor.Tier) string {
	switch t {
	case sensor.OnDemand:
		return "on demand"
	case sensor.Tier0:
		return "0: every wake-up"
	case sensor.Tier1:
		return "1: a few times a day"
	case sensor.Tier2:
		return "2: daily at most"
	}
	return fmt.Sprint(int(t))
}
