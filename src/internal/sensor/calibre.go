package sensor

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type Calibre struct{ RunDir string }

func (Calibre) Name() string { return "calibre_web" }
func (Calibre) Tier() Tier   { return Tier1 }

type CalibrePayload struct {
	DockerDown bool   `json:"docker_down,omitempty"`
	Running    bool   `json:"running"`
	Answering  bool   `json:"answering"`
	Exposed    bool   `json:"exposed,omitempty"`
	Version    string `json:"version,omitempty"`
	Latest     string `json:"latest,omitempty"`
}

func (s Calibre) Read(ctx context.Context) Reading {
	var p CalibrePayload
	raw, err := runLiteral(ctx, "docker", "ps", "-a", "--filter", "label=com.docker.compose.project=ghost-books", "--format", "{{json .}}")
	if daemonDown(err) {
		p.DockerDown = true
		return ok(s.Name(), p, "info", false)
	}
	if err != nil {
		return Fail(s.Name(), err)
	}
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		if line == "" {
			continue
		}
		var row struct{ Names, State, Ports, Labels string }
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return Fail(s.Name(), err)
		}
		if row.Names != "calibre-web" && labelValue(row.Labels, "com.docker.compose.service") != "calibre-web" {
			continue
		}
		p.Running = p.Running || row.State == "running"
		for _, port := range strings.Split(row.Ports, ",") {
			binding, _, published := strings.Cut(strings.TrimSpace(port), "->")
			host, _, err := net.SplitHostPort(binding)
			if published && (err != nil || !net.ParseIP(host).IsLoopback()) {
				p.Exposed = true
			}
		}
		for _, label := range strings.Split(row.Labels, ",") {
			if v, ok := strings.CutPrefix(label, "org.opencontainers.image.version="); ok {
				p.Version = v
			}
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8083/login", nil)
	if err != nil {
		return Fail(s.Name(), err)
	}
	client := http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if resp, err := client.Do(req); err == nil {
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 128<<10))
		p.Answering = err == nil && resp.StatusCode == 200 && strings.Contains(string(body), `name="username"`) && strings.Contains(string(body), `name="csrf_token"`)
	}
	if p.Version != "" {
		release, err := cachedRelease(ctx, s.RunDir, "calibre_release.json", "https://api.github.com/repos/linuxserver/docker-calibre-web/releases/latest")
		if err == nil {
			p.Latest = strings.TrimPrefix(release.Latest, "v")
		}
	}
	return ok(s.Name(), p, "info", false)
}
