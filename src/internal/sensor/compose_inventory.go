package sensor

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/inventory"
)

// Only the two managed deployments have an expectation of continuous service.
type ComposeInventory struct{ Project, Dir string }

func (s ComposeInventory) Name() string {
	if s.Project == inventory.Books {
		return "calibre_inventory"
	}
	return "immich_inventory"
}
func (ComposeInventory) Tier() Tier { return Tier1 }

var composeName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func (s ComposeInventory) Read(parent context.Context) Reading {
	ctx, cancel := context.WithTimeout(parent, 20*time.Second)
	defer cancel()
	p := inventory.Snapshot{Project: s.Project}
	unknown := func(reason string) Reading { p.Unknown = reason; return ok(s.Name(), p, "info", false) }
	if !filepath.IsAbs(s.Dir) {
		return unknown("deployment directory unavailable")
	}
	// Config can contain expanded credentials. Decode only name, scale and replicas;
	// neither command output nor stderr is stored or sent to the model.
	var cfg, profiles *exec.Cmd
	switch s.Project {
	case inventory.Immich:
		cfg = exec.CommandContext(ctx, "docker", "compose", "config", "--format", "json")
		profiles = exec.CommandContext(ctx, "docker", "compose", "--profile", "*", "config", "--services")
	case inventory.Books:
		cfg = exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "config", "--format", "json")
		profiles = exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "--profile", "*", "config", "--services")
	default:
		return unknown("unmanaged project")
	}
	cfg.Dir, profiles.Dir = s.Dir, s.Dir
	data, err := cfg.Output()
	if err != nil {
		return unknown("active Compose configuration unavailable")
	}
	expected, err := declaredServices(data, s.Project)
	if err != nil {
		return unknown("active Compose configuration could not be verified")
	}
	p.Expected = expected
	names, err := profiles.Output()
	if err != nil {
		return unknown("profile membership unavailable")
	}
	disabled := map[string]bool{}
	for _, name := range strings.Fields(string(names)) {
		if _, ok := expected[name]; !ok {
			disabled[name] = true
		}
	}
	var raw string
	if s.Project == inventory.Immich {
		raw, err = runLiteral(ctx, "docker", "ps", "-a", "--filter", "label=com.docker.compose.project=immich", "--format", "{{json .}}")
	} else {
		raw, err = runLiteral(ctx, "docker", "ps", "-a", "--filter", "label=com.docker.compose.project=ghost-books", "--format", "{{json .}}")
	}
	if err != nil {
		return unknown("running inventory unavailable from Docker")
	}
	p.Running, err = runningServices(raw, s.Project, disabled)
	if err != nil {
		return unknown("Docker service membership could not be verified")
	}
	return ok(s.Name(), p, "info", false) // The waking compares this observation with its open issue.
}

func declaredServices(data []byte, project string) (map[string]int, error) {
	var cfg struct {
		Name     string
		Services map[string]struct {
			Scale  *int
			Deploy struct {
				Replicas *int
				Mode     string
			}
			DependsOn map[string]struct{ Condition string } `json:"depends_on"`
		}
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Name != project || cfg.Services == nil {
		return nil, errors.New("unexpected project or empty inventory")
	}
	expected := map[string]int{}
	jobs := map[string]bool{}
	for _, svc := range cfg.Services {
		for name, dep := range svc.DependsOn {
			if dep.Condition == "service_completed_successfully" {
				jobs[name] = true
			}
		}
	}
	for name, svc := range cfg.Services {
		if jobs[name] || svc.Deploy.Mode == "replicated-job" || svc.Deploy.Mode == "global-job" {
			continue
		}
		if svc.Deploy.Mode != "" && svc.Deploy.Mode != "replicated" {
			return nil, errors.New("unknown replica expectation for deployment mode")
		}
		n := 1
		if svc.Deploy.Replicas != nil {
			n = *svc.Deploy.Replicas
		}
		if svc.Scale != nil {
			if svc.Deploy.Replicas != nil && n != *svc.Scale {
				return nil, errors.New("inconsistent service scale")
			}
			n = *svc.Scale
		}
		if !composeName.MatchString(name) || n < 0 {
			return nil, errors.New("invalid service declaration")
		}
		expected[name] = n
	}
	return expected, nil
}

func runningServices(data, project string, disabled map[string]bool) (map[string]int, error) {
	counts := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(data), "\n") {
		if line == "" {
			continue
		}
		var c struct{ State, Labels string }
		if err := json.Unmarshal([]byte(line), &c); err != nil {
			return nil, err
		}
		if labelValue(c.Labels, "com.docker.compose.project") != project || c.State == "" {
			return nil, errors.New("unverified container")
		}
		if c.State != "running" || strings.EqualFold(labelValue(c.Labels, "com.docker.compose.oneoff"), "true") {
			continue
		}
		name := labelValue(c.Labels, "com.docker.compose.service")
		if !composeName.MatchString(name) {
			return nil, errors.New("unidentified service")
		}
		if !disabled[name] {
			counts[name]++
		}
	}
	return counts, nil
}
