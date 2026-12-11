package sensor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/marker"
)

type Immich struct{ URL string }

func (Immich) Name() string { return "immich" }
func (Immich) Tier() Tier   { return Tier1 }

type ImmichPayload struct {
	DockerDown bool              `json:"docker_down,omitempty"`
	Containers []ImmichContainer `json:"containers"`
	Answering  bool              `json:"answering"`
	Version    string            `json:"version,omitempty"`
	Latest     string            `json:"latest,omitempty"`
	URL        string            `json:"url,omitempty"`
}
type ImmichContainer struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Health  string `json:"health,omitempty"`
	Exposed bool   `json:"exposed,omitempty"`
}

func (p ImmichPayload) Missing() []string {
	var missing []string
	for _, name := range []string{"immich_server", "immich_redis", "immich_postgres"} {
		running := false
		for _, c := range p.Containers {
			if name == c.Name && c.State == "running" {
				running = true
				break
			}
		}
		if !running {
			missing = append(missing, name)
		}
	}
	return missing
}
func (p ImmichPayload) Unhealthy() string {
	for _, c := range p.Containers {
		if c.Health == "unhealthy" && c.Name != "immich_machine_learning" {
			return c.Name
		}
	}
	return ""
}

func (s Immich) Read(ctx context.Context) Reading {
	out, err := runLiteral(ctx, "docker", "ps", "-a", "--filter", "label=com.docker.compose.project=immich", "--format", "{{json .}}")
	if daemonDown(err) {
		return ok(s.Name(), ImmichPayload{DockerDown: true}, "info", false)
	}
	if err != nil {
		return Fail(s.Name(), err)
	}
	p, err := s.observe(ctx, out)
	if err != nil {
		return Fail(s.Name(), err)
	}
	return ok(s.Name(), p, "info", false)
}

func (s Immich) observe(ctx context.Context, out string) (ImmichPayload, error) {
	p := ImmichPayload{URL: s.URL}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		var row struct{ Names, State, Status, Ports string }
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return p, err
		}
		if row.Names == "immich_machine_learning" {
			continue
		}
		c := ImmichContainer{Name: row.Names, State: row.State}
		for _, health := range []string{"unhealthy", "healthy"} {
			if strings.Contains(strings.ToLower(row.Status), "("+health+")") {
				c.Health = health
				break
			}
		}
		for _, port := range strings.Split(row.Ports, ",") {
			binding, _, published := strings.Cut(strings.TrimSpace(port), "->")
			host, _, err := net.SplitHostPort(binding)
			if published && err == nil && net.ParseIP(host).IsUnspecified() {
				c.Exposed = true
			}
		}
		p.Containers = append(p.Containers, c)
	}
	var ping struct{ Res string }
	p.Answering = immichJSON(ctx, s.URL+"/api/server/ping", 5*time.Second, false, &ping) && ping.Res == "pong"
	if p.Answering {
		var v struct{ Major, Minor, Patch *int }
		if immichJSON(ctx, s.URL+"/api/server/version", 5*time.Second, false, &v) && v.Major != nil && v.Minor != nil && v.Patch != nil {
			p.Version = fmt.Sprintf("v%d.%d.%d", *v.Major, *v.Minor, *v.Patch)
		}
	}
	return p, nil
}

// Neither a loopback probe nor a release check may follow a redirect to another host.
var immichTransport = &http.Transport{DisableCompression: true}

func immichJSON(ctx context.Context, url string, timeout time.Duration, release bool, dst any) bool {
	client := http.Client{Transport: immichTransport, Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	if release {
		req.Header.Set("User-Agent", "ghost")
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200 && json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(dst) == nil
}

type ImmichRelease struct {
	RunDir   string
	endpoint string
}
type ImmichReleasePayload struct {
	Latest    string `json:"latest"`
	CheckedAt string `json:"checked_at"`
}

func (ImmichRelease) Name() string { return "immich_release" }
func (ImmichRelease) Tier() Tier   { return Tier1 }
func (s ImmichRelease) Read(ctx context.Context) Reading {
	endpoint := s.endpoint
	if endpoint == "" {
		endpoint = "https://api.github.com/repos/immich-app/immich/releases/latest"
	}
	p, err := cachedRelease(ctx, s.RunDir, "immich_release.json", endpoint)
	if err != nil {
		return Fail(s.Name(), err)
	}
	return ok(s.Name(), p, "info", false)
}

func cachedRelease(ctx context.Context, dir, filename, endpoint string) (ImmichReleasePayload, error) {
	path := filepath.Join(dir, filename)
	var cache struct {
		CheckedAt time.Time `json:"checked_at"`
		Tag       string    `json:"tag"`
	}
	if err := marker.Read(path, &cache); err != nil || time.Since(cache.CheckedAt) >= 24*time.Hour {
		var release struct {
			Tag string `json:"tag_name"`
		}
		cache.CheckedAt, cache.Tag = time.Now().UTC(), ""
		// Reserve the day before sending, including when the network is away.
		if err := marker.Write(path, cache); err != nil {
			return ImmichReleasePayload{}, err
		}
		if immichJSON(ctx, endpoint, 10*time.Second, true, &release) {
			cache.Tag = release.Tag
			if err := marker.Write(path, cache); err != nil {
				return ImmichReleasePayload{}, err
			}
		}
	}
	return ImmichReleasePayload{cache.Tag, cache.CheckedAt.Format(time.RFC3339)}, nil
}
