package web

// THE DOCKER MODULE (S40). Enough of Docker that when the ghost says "I
// restarted Docker Desktop", the correspondent can see why and what happened next.
// Everything here is the newest stored reading; the page asks Docker nothing.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

type DockerPage struct {
	Desktop    DesktopState        `json:"desktop"`
	Containers ContainersState     `json:"containers"`
	Immich     LibraryServiceState `json:"immich"`
	Calibre    LibraryServiceState `json:"calibre"`
	Disk       DockerDiskState     `json:"disk"`
	Actions    []DockerAction      `json:"actions"`
}

// Each state's TakenAt is "" when there is no reading yet.
type DesktopState struct {
	TakenAt        string         `json:"takenAt"`
	AppRunning     bool           `json:"appRunning"`
	Engine         string         `json:"engine"`
	EngineErr      string         `json:"engineErr"`
	DesktopVersion string         `json:"desktopVersion"`
	ResourceSaver  bool           `json:"resourceSaver"`
	ClientVersion  string         `json:"clientVersion"`
	ClientPath     string         `json:"clientPath"`
	BundledCLI     string         `json:"bundledCli"`
	CLIShadowed    bool           `json:"cliShadowed"`
	Signatures     []DockerSig    `json:"signatures"`
	Unknown        []DockerLogRow `json:"unknown"`
}

type DockerSig struct {
	ID    string `json:"id"`
	Count int    `json:"count"`
	First string `json:"first"`
	Last  string `json:"last"`
}

type DockerLogRow struct {
	Text  string `json:"text"`
	Count int    `json:"count"`
	Last  string `json:"last"`
}

type ContainersState struct {
	TakenAt    string           `json:"takenAt"`
	DaemonDown bool             `json:"daemonDown"`
	Running    int              `json:"running"`
	Stopped    int              `json:"stopped"`
	Unhealthy  int              `json:"unhealthy"`
	List       []ContainerState `json:"list"`
	Hidden     int              `json:"hidden"` // redacted lab containers
}

type ContainerState struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Health string `json:"health"`
	Status string `json:"status"`
}

type LibraryServiceState struct {
	Configured bool   `json:"configured"`
	TakenAt    string `json:"takenAt"`
	Up         int    `json:"up"`
	Answering  bool   `json:"answering"`
	Version    string `json:"version"`
	Latest     string `json:"latest"`
	Exposed    bool   `json:"exposed"`
	DockerDown bool   `json:"dockerDown"`
}

type DockerDiskState struct {
	TakenAt      string  `json:"takenAt"`
	DaemonDown   bool    `json:"daemonDown"`
	ImagesGB     float64 `json:"imagesGb"`
	VolumesGB    float64 `json:"volumesGb"`
	BuildCacheGB float64 `json:"buildCacheGb"`
}

type DockerAction struct {
	At          string `json:"at"`
	Action      string `json:"action"`
	Summary     string `json:"summary"`
	State       string `json:"state"` // by the ghost | on your approval | waiting for you | declined | expired
	Note        string `json:"note"`
	FindingBody string `json:"findingBody"`
	Outcome     string `json:"outcome"` // S42; see DidItem
	Evidence    string `json:"evidence"`
}

// dockerActions are the runbook actions that touch Docker.
var dockerActions = map[string]bool{
	"restart_calibre_web": true,
	"start_docker":        true, "restart_docker_desktop": true, "restart_immich": true, "docker_prune_build_cache": true,
}

func (s *Server) v1Docker(r *http.Request) (any, error) {
	ctx := r.Context()
	p := DockerPage{Actions: []DockerAction{}}
	p.Desktop = DesktopState{Signatures: []DockerSig{}, Unknown: []DockerLogRow{}}
	p.Containers = ContainersState{List: []ContainerState{}}

	var dd sensor.DockerDesktopPayload
	if at, err := s.latest(ctx, "docker_desktop", &dd); err != nil {
		return nil, err
	} else if at != "" {
		d := &p.Desktop
		d.TakenAt, d.AppRunning, d.Engine, d.EngineErr = at, dd.AppRunning, dd.Engine, dd.EngineErr
		d.DesktopVersion, d.ResourceSaver = dd.DesktopVersion, dd.ResourceSaver
		d.ClientVersion, d.ClientPath, d.BundledCLI = dd.ClientVersion, dd.ClientPath, dd.BundledCLI
		d.CLIShadowed = major(dd.ClientVersion) > 0 && major(dd.ClientVersion) < major(dd.BundledCLI)
		for _, sg := range dd.Signatures {
			d.Signatures = append(d.Signatures, DockerSig{ID: sg.ID, Count: sg.Count, First: stamp(sg.First), Last: stamp(sg.Last)})
		}
		for _, l := range dd.Unknown {
			d.Unknown = append(d.Unknown, DockerLogRow{Text: l.Text, Count: l.Count, Last: stamp(l.Last)})
		}
	}

	var ds sensor.DockerStatePayload
	if at, err := s.latest(ctx, "docker_state", &ds); err != nil {
		return nil, err
	} else if at != "" {
		c := &p.Containers
		c.TakenAt, c.DaemonDown = at, ds.DaemonDown || !ds.Available
		c.Running, c.Stopped, c.Unhealthy = ds.Running, ds.Stopped, ds.Unhealthy
		for _, x := range ds.Containers {
			if x.Redacted {
				c.Hidden++
				continue
			}
			c.List = append(c.List, ContainerState{Name: x.Name, State: x.State, Health: x.Health, Status: x.Status})
		}
	}

	p.Immich.Configured = s.Cfg.Immich.Dir != ""
	if p.Immich.Configured {
		var im sensor.ImmichPayload
		if at, err := s.latest(ctx, "immich", &im); err != nil {
			return nil, err
		} else if at != "" {
			i := &p.Immich
			i.TakenAt, i.Answering, i.Version, i.Latest, i.DockerDown = at, im.Answering, im.Version, im.Latest, im.DockerDown
			for _, c := range im.Containers {
				if c.State == "running" {
					i.Up++
				}
				i.Exposed = i.Exposed || c.Exposed
			}
		}
	}

	if s.Cfg.Books.Enabled {
		var c sensor.CalibrePayload
		at, err := s.latest(ctx, "calibre_web", &c)
		if err != nil {
			return nil, err
		}
		p.Calibre = LibraryServiceState{Configured: true, TakenAt: at, Answering: c.Answering, Version: c.Version, Latest: c.Latest, Exposed: c.Exposed, DockerDown: c.DockerDown}
		if c.Running {
			p.Calibre.Up = 1
		}
	}
	var dk sensor.DockerDiskPayload
	if at, err := s.latest(ctx, "docker_disk", &dk); err != nil {
		return nil, err
	} else if at != "" {
		p.Disk = DockerDiskState{TakenAt: at, DaemonDown: dk.DaemonDown, ImagesGB: dk.Images.ReclaimableGB,
			VolumesGB: dk.Volumes.ReclaimableGB, BuildCacheGB: dk.BuildCache.ReclaimableGB}
	}

	ps, err := s.Store.Proposals(ctx, false, 500)
	if err != nil {
		return nil, err
	}
	checks, err := s.Store.ActionChecks(ctx)
	if err != nil {
		return nil, err
	}
	since := time.Now().AddDate(0, 0, -30)
	for _, pr := range ps {
		if !dockerActions[pr.Action] {
			continue
		}
		at := pr.CreatedAt
		if pr.DoneAt != "" {
			at = pr.DoneAt
		}
		if t, err := time.Parse(time.RFC3339, at); err == nil && t.Before(since) {
			continue
		}
		a := DockerAction{At: at, Action: pr.Action, Summary: pr.Action, Note: pr.DoneNote, FindingBody: pr.FindingTxt}
		if spec, ok := runbook.Spec(pr.Action); ok && spec.Summary != "" {
			a.Summary = spec.Summary
		}
		switch {
		case pr.Decision == "approved" && (pr.DecidedBy == "go" || (pr.Action == "restart_docker_desktop" && pr.Note == "by the ghost, on its own (operator, 2026-12-10)")):
			a.State = "automatic recovery by Go"
		case pr.Decision == "approved":
			a.State = "on your approval"
		case pr.Decision == "declined":
			a.State = "declined"
		case pr.Decision == "" || pr.Decision == "deferred":
			a.State = "waiting for you"
		default:
			a.State = pr.Decision
		}
		a.Outcome, a.Evidence = actionOutcome(pr, checks)
		p.Actions = append(p.Actions, a)
	}
	return p, nil
}

// latest decodes a sensor's newest real reading into v, returning when it
// was taken, or "" when there is none.
func (s *Server) latest(ctx context.Context, sensorName string, v any) (string, error) {
	raw, at, err := s.Store.LatestPayloadAt(ctx, sensorName)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return "", nil // a payload shape from an older ghost: say "no reading"
	}
	return at, nil
}

// major is a version's leading number: "20.10.10" -> 20. 0 when unknown.
func major(v string) int {
	n := 0
	for _, c := range strings.TrimPrefix(v, "v") {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}
