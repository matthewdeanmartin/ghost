package web

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/sensor"
)

// RuntimeRecord is operator-supplied inventory. It never drives the launcher.
type RuntimeRecord struct {
	Installed     string `json:"installed"`
	Configured    string `json:"configured"`
	Benchmark     string `json:"benchmark"`
	Release       string `json:"release"`
	ReleaseBuild  string `json:"releaseBuild"`
	Published     string `json:"published"`
	Prerelease    bool   `json:"prerelease"`
	Graphics      string `json:"graphics"`
	BudgetPercent int    `json:"budgetPercent"`
}
type RuntimeView struct {
	Profile     string        `json:"profile"`
	Record      RuntimeRecord `json:"record"`
	RecordAt    string        `json:"recordAt"`
	RecordError bool          `json:"recordError"`
	Checked     string        `json:"checked"`
	LastOK      string        `json:"lastOk"`
	LastBuild   string        `json:"lastBuild"`
	Build       string        `json:"build"`
	Sampled     string        `json:"sampled"`
	Total       int           `json:"total"`
	Available   int           `json:"available"`
	Resident    int           `json:"resident"`
	Peak        int           `json:"peak"`
	Budget      int           `json:"budget"`
	LaunchAt    string        `json:"launchAt"`
	Backend     string        `json:"backend"`
	Threads     int           `json:"threads"`
	CacheType   string        `json:"cacheType"`
	Requested   string        `json:"requested"`
	Offloaded   string        `json:"offloaded"`
}

var (
	buildInfo  = regexp.MustCompile(`^b[0-9]{1,8}(-[a-fA-F0-9]{7,40})?$`)
	releaseTag = regexp.MustCompile(`^(v[0-9]{1,4}\.[0-9]{1,4}\.[0-9]{1,4}|b[0-9]{1,8})$`)
)

func readRecord(path string) (RuntimeRecord, string, bool) {
	var rec RuntimeRecord
	f, err := os.Open(path)
	if err != nil {
		return rec, "", !os.IsNotExist(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return rec, "", true
	}
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil || json.Unmarshal(data, &rec) != nil {
		return RuntimeRecord{}, "", true
	}
	valid := rec.BudgetPercent >= 0 && rec.BudgetPercent <= 100
	for _, b := range []string{rec.Installed, rec.Configured, rec.Benchmark, rec.ReleaseBuild} {
		if b != "" && !buildInfo.MatchString(b) {
			valid = false
		}
	}
	if rec.Graphics != "" && rec.Graphics != "shared" && rec.Graphics != "dedicated" {
		valid = false
	}
	if rec.Release != "" && !releaseTag.MatchString(rec.Release) {
		valid = false
	}
	if rec.Published != "" {
		if _, err := time.Parse(time.DateOnly, rec.Published); err != nil {
			valid = false
		}
	}
	if !valid {
		return RuntimeRecord{}, "", true
	}
	return rec, stamp(info.ModTime()), false
}

// Read only the startup prefix. Extract narrow fields, never log lines, paths or prompts.
var (
	launchPattern  = regexp.MustCompile(`(?m)^ghost-launch ([0-9T:Z-]{20}) (CPU|Vulkan|CUDA) ([0-9]{1,4})\r?$`)
	threadsPattern = regexp.MustCompile(`\bn_threads\s*=\s*([0-9]{1,4})\b`)
	layersPattern  = regexp.MustCompile(`offloaded ([0-9]{1,4}/[0-9]{1,4}) layers to GPU`)
	cachePattern   = regexp.MustCompile(`K \((f16|f32|bf16|q[458]_[01])\).*?V \((f16|f32|bf16|q[458]_[01])\)`)
)

func (v *RuntimeView) launch(r io.Reader) {
	data, err := io.ReadAll(io.LimitReader(r, 256<<10))
	if err != nil {
		return
	}
	header := launchPattern.FindSubmatch(data)
	if header == nil {
		return
	}
	if _, err := time.Parse(time.RFC3339, string(header[1])); err != nil {
		return
	}
	v.LaunchAt, v.Backend, v.Requested = string(header[1]), string(header[2]), string(header[3])
	if m := threadsPattern.FindSubmatch(data); m != nil {
		v.Threads, _ = strconv.Atoi(string(m[1]))
	}
	if m := layersPattern.FindSubmatch(data); m != nil {
		v.Offloaded = string(m[1])
	}
	if m := cachePattern.FindSubmatch(data); m != nil {
		v.CacheType = strings.Join([]string{string(m[1]), string(m[2])}, " / ")
	}
}
func (s *Server) runtimeView(sh ShellView) RuntimeView {
	v := RuntimeView{Profile: s.Cfg.Profile(), Checked: stamp(sh.Checked), LastOK: stamp(sh.LastOK), LastBuild: sh.LastBuild, Build: sh.Build, Sampled: stamp(time.Now())}
	v.Record, v.RecordAt, v.RecordError = readRecord(filepath.Join(s.Cfg.StateDir, "llama-runtime.json"))
	base := ""
	if sh.Up {
		base = s.Cfg.Model.BaseURL
	}
	v.Total, v.Available, v.Resident, v.Peak = sensor.ServerMemory(base)
	v.Budget = v.Total * v.Record.BudgetPercent / 100
	if s.Cfg.ManagedModel() {
		if f, err := os.Open(filepath.Join(filepath.Dir(s.slotDir()), "llama-server.log")); err == nil {
			defer f.Close()
			v.launch(f)
		}
	}
	return v
}
