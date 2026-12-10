package sensor

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// DOCKER DESKTOP, AS AN OPERATOR WOULD LOOK AT IT (2026-12-10).
//
// Written the day Docker Desktop broke for real. What it took to find out,
// in order, and where each step now lives:
//
//  1. `docker version` answered 500 Internal Server Error, not "cannot
//     connect": the app was up and its engine was not. -> Engine, here.
//  2. The app's processes were running. -> AppRunning, here.
//  3. Its backend log repeated "no route to host" to the engine hundreds of
//     times: noise, but it dates the trouble. -> Signatures, here.
//  4. The first failure, hours earlier: "pausing VM: request failed and
//     retry attempts exhausted". Resource Saver froze the VM and it never
//     woke. -> a signature here, a cause in expert/rules.go.
//  5. Quit, `wsl --terminate docker-desktop`, start, check. -> the runbook
//     action restart_docker_desktop (ghost/dockerdesktop.go).
//
// Plain code finds the facts; the rules turn known facts into a cause and a
// remedy; when the log holds errors no rule knows, the reading goes to a
// small model with those lines (ghost/judge.go); the finding reaches the
// diary like any other.
//
// THE LOG ROTATES ON EVERY START. Last night's evidence was in
// com.docker.backend.exe.log.20261210-081349.913 by the time anyone looked,
// so the newest rotated file is read as well as the current one.

const (
	// dockerLogTail bounds the read of each log file (no unbounded reads).
	dockerLogTail = 512 << 10
	// dockerLogAge: a rotated log older than this is about another day.
	dockerLogAge = 48 * time.Hour
	// dockerUnknownMax is how many distinct unrecognised error lines are kept.
	dockerUnknownMax = 8
)

// Engine states.
const (
	EngineOK          = "ok"
	EngineDown        = "down"        // no pipe: the engine is not running
	EngineUnreachable = "unreachable" // the pipe answers 500: app up, engine not
	EngineError       = "error"       // anything else
)

// Signature is one known log line, recognised by a regular expression.
type Signature struct {
	ID    string    `json:"id"`
	Count int       `json:"count"`
	First time.Time `json:"first"`
	Last  time.Time `json:"last"`
}

// LogLine is an error line no signature knows, normalised and counted.
type LogLine struct {
	Text  string    `json:"text"`
	Count int       `json:"count"`
	Last  time.Time `json:"last"`
}

type DockerDesktopPayload struct {
	Installed      bool   `json:"installed"`
	AppRunning     bool   `json:"app_running"`
	Engine         string `json:"engine"`
	EngineErr      string `json:"engine_err,omitempty"`
	ServerVersion  string `json:"server_version,omitempty"`
	ClientVersion  string `json:"client_version,omitempty"`
	ClientPath     string `json:"client_path,omitempty"`
	DesktopVersion string `json:"desktop_version,omitempty"`
	// BundledCLI is the docker CLI Docker Desktop ships; ClientVersion is
	// the one first on PATH. They differ when an old docker.exe shadows it.
	BundledCLI string `json:"bundled_cli,omitempty"`
	// ResourceSaver is Docker Desktop's own setting (settings-store.json):
	// the feature that paused the VM and hung it, twice, on 2026-12-10.
	ResourceSaver bool        `json:"resource_saver"`
	Signatures    []Signature `json:"signatures,omitempty"`
	Unknown       []LogLine   `json:"unknown,omitempty"`
	LogsRead      int         `json:"logs_read"`
}

// dockerSignatures: what a person who has debugged Docker Desktop on
// Windows recognises on sight. Order is not significance; the rules decide.
var dockerSignatures = []struct {
	id string
	re *regexp.Regexp
}{
	// Resource Saver tried to pause the VM and the pause never finished.
	{"pause_failed", regexp.MustCompile(`pausing VM: request failed`)},
	// The backend cannot reach the engine inside the VM.
	{"engine_no_route", regexp.MustCompile(`Proxy error handling .*no route to host`)},
	{"engine_refused", regexp.MustCompile(`Proxy error handling .*connection refused`)},
	// The VM itself did not answer the backend.
	{"vm_no_answer", regexp.MustCompile(`(NoResponse|ConnectionClosed) .*context deadline exceeded`)},
	// WSL could not start or reach the VM.
	{"wsl_failed", regexp.MustCompile(`(?i)wsl(\.exe)? .*(failed|error|exit status)`)},
	// Docker Desktop's update check could not reach the internet: offline,
	// not broken.
	{"update_offline", regexp.MustCompile(`failed to get appcast`)},
}

var (
	logStamp   = regexp.MustCompile(`^\[(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d+)?Z)\]`)
	logIsError = regexp.MustCompile(`\]\[(E|W)\]`)
	logVersion = regexp.MustCompile(`Docker-Desktop/(\d+\.\d+\.\d+)`)
	// normalising unknown lines so repeats count as one
	logNoise = regexp.MustCompile(`\[[^\]]*\]|\([0-9a-f-]{6,}(-\d+)?\)|[0-9a-f]{8}-[0-9a-f-]{27,}|\b\d+(\.\d+)?(ms|µs|s)?\b`)
)

// DockerDesktop reads the app, its engine and its log.
type DockerDesktop struct {
	// LogDir is %LOCALAPPDATA%\Docker\log\host; empty means the default.
	LogDir string
	// Exe is Docker Desktop's executable; empty means the default path.
	// Settings is %APPDATA%\Docker\settings-store.json; empty means the default.
	Settings string
	Exe      string
	// Now and processes stand in for the clock and the process table in tests.
	Now       func() time.Time
	Processes func() ([]string, error)
	Run       func(ctx context.Context, name string, args ...string) (string, error)
}

func init() { Register(DockerDesktop{}) }

func (DockerDesktop) Name() string { return "docker_desktop" }
func (DockerDesktop) Tier() Tier   { return Tier1 }

func (d DockerDesktop) Read(ctx context.Context) Reading {
	now := time.Now
	if d.Now != nil {
		now = d.Now
	}
	exe := d.Exe
	if exe == "" {
		exe = `C:\Program Files\Docker\Docker\Docker Desktop.exe`
	}
	p := DockerDesktopPayload{}
	if _, err := os.Stat(exe); err != nil {
		// Not installed: nothing to say, ever.
		return ok(d.Name(), p, "info", false)
	}
	p.Installed = true

	procs := d.Processes
	if procs == nil {
		procs = processNames
	}
	if names, err := procs(); err == nil {
		for _, n := range names {
			if strings.EqualFold(n, "Docker Desktop.exe") || strings.EqualFold(n, "com.docker.backend.exe") {
				p.AppRunning = true
			}
		}
	}

	run := d.Run
	if run == nil {
		run = runLiteral
	}
	out, err := run(ctx, "docker", "version", "--format", "{{.Client.Version}}|{{.Server.Version}}")
	p.Engine, p.EngineErr = engineState(out, err)
	if parts := strings.SplitN(strings.TrimSpace(out), "|", 2); len(parts) == 2 {
		p.ClientVersion, p.ServerVersion = parts[0], parts[1]
	}
	if path, err := exec.LookPath("docker"); err == nil {
		p.ClientPath = path
	}

	// The installed version, from Docker Desktop's own manifest.
	if raw, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "resources", "componentsVersion.json")); err == nil {
		var v struct {
			App string `json:"appVersion"`
			CLI string `json:"dockerCLIVersion"`
		}
		if json.Unmarshal(raw, &v) == nil {
			p.DesktopVersion, p.BundledCLI = v.App, v.CLI
		}
	}

	settings := d.Settings
	if settings == "" {
		settings = filepath.Join(os.Getenv("APPDATA"), "Docker", "settings-store.json")
	}
	if raw, err := os.ReadFile(settings); err == nil {
		var s struct {
			UseResourceSaver bool `json:"UseResourceSaver"`
		}
		if json.Unmarshal(raw, &s) == nil {
			p.ResourceSaver = s.UseResourceSaver
		}
	}

	dir := d.LogDir
	if dir == "" {
		dir = filepath.Join(os.Getenv("LOCALAPPDATA"), "Docker", "log", "host")
	}
	p.readLogs(dir, now())

	sev, interesting := p.Classify()
	return ok(d.Name(), p, sev, interesting)
}

// Classify: a running app whose engine is unreachable is a warning; Docker
// simply not running is docker_state's news (S26), not this sensor's.
func (p DockerDesktopPayload) Classify() (string, bool) {
	if p.AppRunning && (p.Engine == EngineUnreachable || p.Engine == EngineError) {
		return "warning", true
	}
	return "info", false
}

// engineState reads `docker version`'s answer. A 500 from the pipe means the
// app is listening and its engine is not.
func engineState(out string, err error) (string, string) {
	if err == nil {
		return EngineOK, ""
	}
	m := err.Error()
	low := strings.ToLower(m)
	switch {
	case strings.Contains(low, "internal server error") || strings.Contains(low, "status 500") || strings.Contains(low, "error response from daemon"):
		return EngineUnreachable, trimErr(m)
	case strings.Contains(low, "cannot find the file specified") || strings.Contains(low, "daemon is not running") ||
		strings.Contains(low, "pipe/docker_engine: the system cannot find"):
		return EngineDown, trimErr(m)
	}
	return EngineError, trimErr(m)
}

func trimErr(m string) string {
	if len(m) > 200 {
		return m[:200]
	}
	return m
}

// readLogs reads the tail of the current backend log and of the newest
// rotated one younger than dockerLogAge.
func (p *DockerDesktopPayload) readLogs(dir string, now time.Time) {
	files := []string{filepath.Join(dir, "com.docker.backend.exe.log")}
	if rotated, _ := filepath.Glob(filepath.Join(dir, "com.docker.backend.exe.log.*")); len(rotated) > 0 {
		type f struct {
			path string
			mod  time.Time
		}
		var fs []f
		for _, r := range rotated {
			if fi, err := os.Stat(r); err == nil && now.Sub(fi.ModTime()) < dockerLogAge {
				fs = append(fs, f{r, fi.ModTime()})
			}
		}
		sort.Slice(fs, func(i, j int) bool { return fs[i].mod.After(fs[j].mod) })
		if len(fs) > 0 {
			files = append(files, fs[0].path)
		}
	}
	sigs := map[string]*Signature{}
	unknown := map[string]*LogLine{}
	for _, path := range files {
		if p.scanLog(path, now, sigs, unknown) {
			p.LogsRead++
		}
	}
	for _, s := range dockerSignatures {
		if sg, ok := sigs[s.id]; ok {
			p.Signatures = append(p.Signatures, *sg)
		}
	}
	for _, u := range unknown {
		p.Unknown = append(p.Unknown, *u)
	}
	sort.Slice(p.Unknown, func(i, j int) bool {
		if p.Unknown[i].Count != p.Unknown[j].Count {
			return p.Unknown[i].Count > p.Unknown[j].Count
		}
		return p.Unknown[i].Text < p.Unknown[j].Text
	})
	if len(p.Unknown) > dockerUnknownMax {
		p.Unknown = p.Unknown[:dockerUnknownMax]
	}
}

func (p *DockerDesktopPayload) scanLog(path string, now time.Time, sigs map[string]*Signature, unknown map[string]*LogLine) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Size() > dockerLogTail {
		if _, err := f.Seek(fi.Size()-dockerLogTail, 0); err != nil {
			return false
		}
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if v := logVersion.FindStringSubmatch(line); v != nil && p.DesktopVersion == "" {
			p.DesktopVersion = v[1]
		}
		m := logStamp.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		at, err := time.Parse(time.RFC3339Nano, m[1])
		if err != nil || now.Sub(at) > dockerLogAge {
			continue
		}
		matched := false
		for _, s := range dockerSignatures {
			if !s.re.MatchString(line) {
				continue
			}
			matched = true
			sg := sigs[s.id]
			if sg == nil {
				sg = &Signature{ID: s.id, First: at}
				sigs[s.id] = sg
			}
			sg.Count++
			if at.Before(sg.First) {
				sg.First = at
			}
			if at.After(sg.Last) {
				sg.Last = at
			}
		}
		if matched || !logIsError.MatchString(line) {
			continue
		}
		text := strings.Join(strings.Fields(logNoise.ReplaceAllString(line, " ")), " ")
		if len(text) > 160 {
			text = text[:160]
		}
		if text == "" {
			continue
		}
		u := unknown[text]
		if u == nil {
			u = &LogLine{Text: text}
			unknown[text] = u
		}
		u.Count++
		if at.After(u.Last) {
			u.Last = at
		}
	}
	return true
}

// Sig returns a signature by id.
func (p DockerDesktopPayload) Sig(id string) (Signature, bool) {
	for _, s := range p.Signatures {
		if s.ID == id {
			return s, true
		}
	}
	return Signature{}, false
}

// processNames lists running executables, from the Windows process table
// (no subprocess).
func processNames() ([]string, error) {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var names []string
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		names = append(names, syscall.UTF16ToString(e.ExeFile[:]))
	}
	return names, nil
}
