package sensor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

func init() {
	Register(DockerState{})
	Register(DockerDisk{})
}

// forbiddenStacks are NEVER probed beyond counting whether they are running.
//
// This is an ALLOWLIST CHECK expressed as a denylist of names, and the
// distinction matters: Juice Shop and WebGoat in security-lab are deliberately
// vulnerable, and aws-sandbox holds credentials-shaped material. Reading their
// logs or touching their endpoints is permanently out of scope -- not merely
// out of scope for this sprint (CONTRIBUTING.md safety rule #6).
//
// Do not "improve" this by adding log collection with an exception. There is no
// version of reaching into those stacks that is in charter.
var forbiddenStacks = map[string]string{
	"security-lab": "deliberately vulnerable (Juice Shop, WebGoat)",
	"aws-sandbox":  "credential-shaped material",
}

// Forbidden reports whether a compose project may only be counted.
func Forbidden(project string) (string, bool) {
	p := strings.ToLower(project)
	for name, why := range forbiddenStacks {
		if p == name || strings.Contains(p, name) {
			return why, true
		}
	}
	return "", false
}

type Container struct {
	Name     string `json:"name"`
	Project  string `json:"project,omitempty"`
	State    string `json:"state"`
	Status   string `json:"status"`
	Health   string `json:"health,omitempty"`
	Restarts int    `json:"restarts,omitempty"`
	// Redacted is true when the container belongs to a forbidden stack: it is
	// counted, and nothing else about it is recorded.
	Redacted bool   `json:"redacted,omitempty"`
	Why      string `json:"why,omitempty"`
}

type DockerStatePayload struct {
	Available  bool        `json:"docker_available"`
	Containers []Container `json:"containers"`
	Running    int         `json:"running"`
	Stopped    int         `json:"stopped"`
	Unhealthy  int         `json:"unhealthy"`
}

type DockerState struct{}

func (DockerState) Name() string { return "docker_state" }
func (DockerState) Tier() Tier   { return Tier1 }

func (d DockerState) Read(ctx context.Context) Reading {
	// LITERAL argument slice. Every element is a compile-time constant; nothing
	// here derives from model output or user input (CONTRIBUTING.md safety rule #1).
	out, err := runLiteral(ctx, "docker", "ps", "-a", "--no-trunc", "--format", "{{json .}}")
	if err != nil {
		return Fail(d.Name(), err)
	}
	p := DockerStatePayload{Available: true}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw struct {
			Names  string `json:"Names"`
			State  string `json:"State"`
			Status string `json:"Status"`
			Labels string `json:"Labels"`
		}
		if json.Unmarshal([]byte(line), &raw) != nil {
			continue
		}
		c := Container{Name: raw.Names, State: raw.State, Status: raw.Status}
		c.Project = labelValue(raw.Labels, "com.docker.compose.project")
		if why, bad := Forbidden(c.Project); bad {
			// Counted only. Name, status and health are dropped on purpose.
			c = Container{Project: c.Project, State: c.State,
				Redacted: true, Why: why}
		}
		switch {
		case strings.Contains(strings.ToLower(raw.Status), "unhealthy"):
			p.Unhealthy++
			if !c.Redacted {
				c.Health = "unhealthy"
			}
		case strings.Contains(strings.ToLower(raw.Status), "healthy"):
			if !c.Redacted {
				c.Health = "healthy"
			}
		}
		if strings.EqualFold(raw.State, "running") {
			p.Running++
		} else {
			p.Stopped++
		}
		p.Containers = append(p.Containers, c)
	}
	sev, interesting := p.Classify()
	return ok(d.Name(), p, sev, interesting)
}

func labelValue(labels, key string) string {
	for _, kv := range strings.Split(labels, ",") {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v
		}
	}
	return ""
}

func (p DockerStatePayload) Classify() (string, bool) {
	if p.Unhealthy > 0 {
		return "warning", true
	}
	return "info", false
}

// ---------------------------------------------------------------- disk usage

type DockerDiskPayload struct {
	Images             reclaimable `json:"images"`
	Containers         reclaimable `json:"containers"`
	Volumes            reclaimable `json:"volumes"`
	BuildCache         reclaimable `json:"build_cache"`
	TotalReclaimableGB float64     `json:"total_reclaimable_gb"`
}

type reclaimable struct {
	Count         int     `json:"count"`
	SizeGB        float64 `json:"size_gb"`
	ReclaimableGB float64 `json:"reclaimable_gb"`
}

type DockerDisk struct{}

func (DockerDisk) Name() string { return "docker_disk" }
func (DockerDisk) Tier() Tier   { return Tier1 }

func (d DockerDisk) Read(ctx context.Context) Reading {
	out, err := runLiteral(ctx, "docker", "system", "df", "--format", "{{json .}}")
	if err != nil {
		return Fail(d.Name(), err)
	}
	p := DockerDiskPayload{}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var raw struct {
			Type        string `json:"Type"`
			TotalCount  string `json:"TotalCount"`
			Size        string `json:"Size"`
			Reclaimable string `json:"Reclaimable"`
		}
		if json.Unmarshal([]byte(strings.TrimSpace(line)), &raw) != nil {
			continue
		}
		r := reclaimable{
			Count:         atoiSafe(raw.TotalCount),
			SizeGB:        parseSizeGB(raw.Size),
			ReclaimableGB: parseSizeGB(raw.Reclaimable),
		}
		switch raw.Type {
		case "Images":
			p.Images = r
		case "Containers":
			p.Containers = r
		case "Local Volumes":
			p.Volumes = r
		case "Build Cache":
			p.BuildCache = r
		}
	}
	p.TotalReclaimableGB = round1(p.Images.ReclaimableGB + p.Containers.ReclaimableGB +
		p.Volumes.ReclaimableGB + p.BuildCache.ReclaimableGB)
	sev, interesting := p.Classify()
	return ok(d.Name(), p, sev, interesting)
}

// Classify: reclaimable space is only interesting when the disk is also tight,
// but this sensor cannot see the disk. It reports the number and lets the
// letter correlate -- a sensor that guesses at another sensor's data is how
// two true readings become one false conclusion.
func (p DockerDiskPayload) Classify() (string, bool) {
	if p.TotalReclaimableGB >= 10 {
		return "info", true
	}
	return "info", false
}

// runLiteral runs a command whose every argument is a caller-side literal.
//
// It exists so there is ONE place to audit, and so the boundary test has a
// single helper to allowlist instead of a growing list of call sites. It
// deliberately takes variadic strings rather than a single command line: there
// is no shell, no quoting, and no string to accidentally interpolate into.
func runLiteral(ctx context.Context, name string, args ...string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, name, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		// Include stderr and the exit status. "exit status 1" on its own is
		// useless in a letter and worse in a bug report: the whole point of a
		// sensor reporting OK=false is that the operator learns WHY.
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(string(out))
		}
		if msg == "" {
			msg = "no output"
		}
		if len(msg) > 300 {
			msg = msg[:300] + "..."
		}
		if errors.Is(err, exec.ErrNotFound) {
			return "", fmt.Errorf("%s is not on PATH", name)
		}
		if cctx.Err() != nil {
			return "", fmt.Errorf("%s timed out after 25s", name)
		}
		return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, msg)
	}
	return string(out), nil
}
