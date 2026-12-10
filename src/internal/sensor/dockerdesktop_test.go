package sensor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The day it happened: the 500 from the pipe means the app is up and its
// engine is not -- not "Docker is stopped".
func TestEngineState(t *testing.T) {
	for _, tc := range []struct {
		err  string
		want string
	}{
		{"", EngineOK},
		{"request returned Internal Server Error for API route and version http://%2F%2F.%2Fpipe%2Fdocker_engine/v1.24/version", EngineUnreachable},
		{"open //./pipe/docker_engine: The system cannot find the file specified.", EngineDown},
		{"something else entirely", EngineError},
	} {
		var err error
		if tc.err != "" {
			err = errors.New(tc.err)
		}
		if got, _ := engineState("", err); got != tc.want {
			t.Errorf("%q: %s, want %s", tc.err, got, tc.want)
		}
	}
}

const hungLog = `[2026-12-10T02:25:51.952476800Z][com.docker.backend.exe.WSLBootstrap] pause pausing: Docker Desktop is pausing...
[2026-12-10T02:26:51.955010800Z][com.docker.backend.exe.idle][E] pausing VM: request failed and retry attempts exhausted: Post "http://ipc/pause": context deadline exceeded
[2026-12-10T02:26:52.000000000Z][com.docker.backend.exe.apiproxy][W] Proxy error handling "/_ping": connect tcp 192.168.65.7:2375: no route to host
[2026-12-10T02:26:55.000000000Z][com.docker.backend.exe.apiproxy][W] Proxy error handling "/_ping": connect tcp 192.168.65.7:2375: no route to host
[2026-12-10T02:27:00.000000000Z][com.docker.backend.exe.engines][W] (4f2a91cc) 6609958f-engines C<-S strange new failure 1234 in module 77
[2026-12-10T02:28:00.000000000Z][com.docker.backend.exe.engines][W] (5b3c02dd) 6609958f-engines C<-S strange new failure 5678 in module 77
[2026-12-08T01:00:00.000000000Z][com.docker.backend.exe.idle][E] pausing VM: request failed (too old to count)
`

func desktopFixture(t *testing.T, current, rotated string) (DockerDesktop, string) {
	t.Helper()
	root := t.TempDir()
	exe := filepath.Join(root, "Docker", "Docker Desktop.exe")
	logs := filepath.Join(root, "log")
	for _, d := range []string{filepath.Dir(exe), filepath.Join(filepath.Dir(exe), "resources"), logs} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		exe: "",
		filepath.Join(filepath.Dir(exe), "resources", "componentsVersion.json"): `{"appVersion":"4.99.0","dockerCLIVersion":"29.9.3"}`,
		filepath.Join(logs, "com.docker.backend.exe.log"):                       current,
	}
	if rotated != "" {
		files[filepath.Join(logs, "com.docker.backend.exe.log.20261210-081349.913")] = rotated
	}
	for p, c := range files {
		if err := os.WriteFile(p, []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return DockerDesktop{
		LogDir: logs, Exe: exe, Settings: filepath.Join(root, "settings-store.json"),
		Now:       func() time.Time { return time.Date(2026, 12, 10, 8, 20, 0, 0, time.UTC) },
		Processes: func() ([]string, error) { return []string{"explorer.exe", "Docker Desktop.exe"}, nil },
		Run: func(context.Context, string, ...string) (string, error) {
			return "", errors.New("request returned Internal Server Error for API route and version http://%2F%2F.%2Fpipe%2Fdocker_engine/v1.24/version")
		},
	}, logs
}

// The evidence was in the ROTATED log by the time anyone looked: Docker
// Desktop starts a new log on every start.
func TestDesktopReadsTheRotatedLog(t *testing.T) {
	d, _ := desktopFixture(t, "[2026-12-10T08:13:49.9Z][com.docker.backend.exe.auth] checking token\n", hungLog)
	r := d.Read(context.Background())
	p := r.Payload.(DockerDesktopPayload)
	if !p.AppRunning || p.Engine != EngineUnreachable || p.LogsRead != 2 || p.DesktopVersion != "4.99.0" || p.BundledCLI != "29.9.3" {
		t.Fatalf("%+v", p)
	}
	if r.Severity != "warning" || !r.Interesting {
		t.Fatalf("app up and engine gone is %s", r.Severity)
	}
	pause, ok := p.Sig("pause_failed")
	if !ok || pause.Count != 1 || pause.First.Hour() != 2 {
		t.Fatalf("pause_failed %+v (the two-day-old one must not count)", pause)
	}
	if s, _ := p.Sig("engine_no_route"); s.Count != 2 {
		t.Fatalf("no route counted %d", s.Count)
	}
	// Unknown lines: the two "strange new failure" lines are one, once ids
	// and numbers are taken out.
	if len(p.Unknown) != 1 || p.Unknown[0].Count != 2 || !strings.Contains(p.Unknown[0].Text, "strange new failure") {
		t.Fatalf("unknown %+v", p.Unknown)
	}
}

// Without the rotated file the cause is lost -- this is why it is read.
func TestDesktopWithoutRotatedLogKnowsNoCause(t *testing.T) {
	d, _ := desktopFixture(t, "[2026-12-10T08:13:49.9Z][com.docker.backend.exe.auth] checking token\n", "")
	p := d.Read(context.Background()).Payload.(DockerDesktopPayload)
	if _, ok := p.Sig("pause_failed"); ok || p.LogsRead != 1 {
		t.Fatalf("%+v", p)
	}
}

// Not installed: nothing, ever.
func TestDesktopNotInstalled(t *testing.T) {
	r := DockerDesktop{Exe: filepath.Join(t.TempDir(), "absent.exe")}.Read(context.Background())
	if p := r.Payload.(DockerDesktopPayload); p.Installed || r.Interesting {
		t.Fatalf("%+v", r)
	}
}
