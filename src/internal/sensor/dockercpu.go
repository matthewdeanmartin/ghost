package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

func init() { Register(DockerCPU{}) }

type DockerCPU struct {
	History func(context.Context) ([]DockerCPUPayload, error)
}

func (DockerCPU) Name() string { return "docker_cpu" }
func (DockerCPU) Tier() Tier   { return Tier1 }

type DockerCPUPayload struct {
	Started    time.Time      `json:"started"`
	Ended      time.Time      `json:"ended"`
	DaemonDown bool           `json:"daemon_down,omitempty"`
	Containers []ContainerCPU `json:"containers"`
}
type ContainerCPU struct {
	Name           string    `json:"name"`
	Image          string    `json:"image"`
	Samples        []float64 `json:"samples_pct"`
	HistoryWindows int       `json:"history_windows"`
	HistoryDays    int       `json:"history_days"`
	Median         float64   `json:"usual_median_pct"`
	P90            float64   `json:"usual_p90_pct"`
}

// ForReview identifies a sustained departure from this service's normal range.
// Allow one percentage point of jitter before spending a model call.
func (c ContainerCPU) ForReview() bool {
	if c.HistoryDays < 3 || c.HistoryWindows < 6 || len(c.Samples) != 3 {
		return false
	}
	for _, v := range c.Samples {
		if v <= c.P90+1 {
			return false
		}
	}
	return true
}

// Comparison renders the evidence for one complete window for both the
// sensor page and the reviewer. An empty history has no median.
func (c ContainerCPU) Comparison() string {
	if len(c.Samples) != 3 {
		return "Incomplete sampling window."
	}
	now := fmt.Sprintf("%.2f%%, %.2f%%, %.2f%%.", c.Samples[0], c.Samples[1], c.Samples[2])
	if c.HistoryWindows == 0 {
		return now + " No earlier windows for this name and image."
	}
	return fmt.Sprintf("%s Usual median %.2f%%, 90th percentile %.2f%% (%d windows on %d previous days).", now, c.Median, c.P90, c.HistoryWindows, c.HistoryDays)
}

func (p DockerCPUPayload) interesting() bool {
	for _, c := range p.Containers {
		if c.ForReview() {
			return true
		}
	}
	return false
}

type cpuSample struct{ ID, Name, Image, CPU string }

// Select full immutable IDs BEFORE stats. An empty argument list to docker
// stats means "every container", hence the explicit empty case. Compose labels
// include the project and config file path. Only validated engine IDs become
// native arguments; names, labels and model text never become commands.
const cpuSnapshotScript = `$ErrorActionPreference = 'Stop'
$engine = 'npipe:////./pipe/docker_engine'
$rows = docker --host $engine ps --no-trunc --format '{{json .}}'
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$allowed = @{}
foreach ($line in $rows) {
  $c = $line | ConvertFrom-Json
  if (($c.Labels + ' ' + $c.Names) -match '` + securityLab + `|` + awsSandbox + `') { continue }
  if ($c.ID -cnotmatch '^[0-9a-f]{64}$') { throw 'Incomplete container ID' }
  $allowed[$c.ID] = $c
}
if ($allowed.Count -eq 0) { exit 0 }
$ids = @($allowed.Keys)
$stats = docker --host $engine stats --no-stream --no-trunc --format '{{json .}}' @ids
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
foreach ($line in $stats) {
  $s = $line | ConvertFrom-Json
  $c = $allowed[$s.Container]
  if ($null -eq $c) { throw 'Unknown container in stats' }
  @{ID=$c.ID; Name=$c.Names; Image=$c.Image; CPU=$s.CPUPerc} | ConvertTo-Json -Compress
}`

func cpuSnapshot(ctx context.Context) ([]cpuSample, error) {
	const script = cpuSnapshotScript
	out, err := runLiteral(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	if err != nil {
		// runLiteral includes the arguments. Keep the engine diagnostic in the
		// reading without copying the collector's entire script into it.
		return nil, fmt.Errorf("docker stats: %s", strings.ReplaceAll(err.Error(), script, "(collector)"))
	}
	var rows []cpuSample
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var row cpuSample
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (d DockerCPU) Read(ctx context.Context) Reading {
	return d.read(ctx, cpuSnapshot, time.Minute)
}

func (d DockerCPU) read(ctx context.Context, snapshot func(context.Context) ([]cpuSample, error), interval time.Duration) Reading {
	p := DockerCPUPayload{Started: time.Now().UTC(), Containers: []ContainerCPU{}}
	active := map[string]*ContainerCPU{}
	for i := 0; i < 3; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return Fail(d.Name(), ctx.Err())
			case <-time.After(interval):
			}
		}
		rows, err := snapshot(ctx)
		if err != nil {
			if state, _ := engineState("", err); state == EngineDown {
				p.DaemonDown = true
				break
			}
			return Fail(d.Name(), err)
		}
		if len(rows) == 0 {
			break
		}
		for _, row := range rows {
			raw, hasPercent := strings.CutSuffix(row.CPU, "%")
			pct, err := strconv.ParseFloat(raw, 64)
			if !hasPercent || err != nil || pct < 0 || math.IsNaN(pct) || math.IsInf(pct, 0) {
				return Fail(d.Name(), fmt.Errorf("invalid CPU percentage from docker stats"))
			}
			if i == 0 {
				active[row.ID] = &ContainerCPU{Name: row.Name, Image: row.Image}
			}
			if c := active[row.ID]; c != nil && len(c.Samples) == i {
				c.Samples = append(c.Samples, pct)
			}
		}
	}
	p.Ended = time.Now().UTC()
	for _, c := range active {
		if len(c.Samples) == 3 {
			p.Containers = append(p.Containers, *c)
		}
	}
	sort.Slice(p.Containers, func(i, j int) bool { return p.Containers[i].Name < p.Containers[j].Name })
	if d.History != nil && len(p.Containers) > 0 {
		h, err := d.History(ctx)
		if err != nil {
			return Fail(d.Name(), err)
		}
		p.compare(h)
	}
	return ok(d.Name(), p, "info", p.interesting())
}

// Compare with observations of this named service running this image in the
// previous fortnight. Exclude today so a long incident cannot teach itself
// to look normal halfway through the same day.
func (p *DockerCPUPayload) compare(history []DockerCPUPayload) {
	today := p.Started.UTC().Truncate(24 * time.Hour)
	type key struct{ name, image string }
	type past struct {
		values []float64
		days   map[time.Time]bool
	}
	base := map[key]*past{}
	for _, window := range history {
		day := window.Ended.UTC().Truncate(24 * time.Hour)
		if day.Before(today.AddDate(0, 0, -14)) || !day.Before(today) {
			continue
		}
		for _, c := range window.Containers {
			if len(c.Samples) != 3 {
				continue
			}
			k := key{c.Name, c.Image}
			b := base[k]
			if b == nil {
				b = &past{days: map[time.Time]bool{}}
				base[k] = b
			}
			b.values = append(b.values, c.Samples...)
			b.days[day] = true
		}
	}
	for i := range p.Containers {
		c := &p.Containers[i]
		b := base[key{c.Name, c.Image}]
		if b == nil {
			continue
		}
		sort.Float64s(b.values)
		n := len(b.values)
		c.HistoryDays = len(b.days)
		c.HistoryWindows = n / 3
		c.Median = (b.values[(n-1)/2] + b.values[n/2]) / 2
		c.P90 = b.values[(9*n+9)/10-1]
	}
}
