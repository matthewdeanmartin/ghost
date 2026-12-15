package web

// THE HARNESS MODULE (S38): the ghost's own machinery. The model server it
// thinks with, paid assistance usage and local storage. The status check
// checks key availability locally without calling OpenRouter.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/resident"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type Assistance struct {
	Mode   string          `json:"mode"`
	Model  string          `json:"model"`
	Status string          `json:"status"`
	Usage  store.HelpUsage `json:"usage"`
}

func (s *Server) assistance(ctx context.Context) (Assistance, error) {
	cfg := s.Cfg
	policy, err := advisor.Policy(ctx, cfg, s.Store)
	if err != nil {
		return Assistance{}, err
	}
	usage, err := s.Store.HelpUsage(ctx, time.Now())
	a := Assistance{Mode: policy.Mode, Model: advisor.Model(policy.Model), Usage: usage}
	switch {
	case runtime.GOOS != "windows" || s.observationOnly:
		a.Status = "Windows only"
	case cfg.Realm != config.RealmProd:
		a.Status = "Production only"
	case !policy.Enabled:
		a.Status = "Off"
	case !cfg.HasModel() || cfg.Model.Voice != voice.V4.ID && cfg.Model.Voice != "":
		a.Status = "Requires a local model and v4 voice"
	case !advisor.Ready():
		a.Status = "Credential missing"
	case policy.Mode == "cloud":
		a.Status = "Whole Ghost cloud"
	case usage.UsedToday:
		a.Status = "Daily limit reached"
	default:
		a.Status = "Configured"
	}
	return a, err
}

type HarnessModel struct {
	Assistance Assistance              `json:"assistance"`
	Recovery   resident.RecoveryStatus `json:"recovery"`
	Runtime    RuntimeView             `json:"runtime"`
	Shell      Shell                   `json:"shell"`
	GPU        GPUState                `json:"gpu"`   // Read false: no reading yet
	Slot       SlotState               `json:"slot"`  // Up false: the server did not answer
	Cache      []CacheRow              `json:"cache"` // the last 7 days, as on the wakings page
	Warm       WarmState               `json:"warm"`  // File "": none yet
}

type GPUState struct {
	Placement string `json:"placement"`
	Read      bool   `json:"read"`
	TakenAt   string `json:"takenAt"`
	GPU       string `json:"gpu"`
	UsedMB    int    `json:"usedMb"`
	TotalMB   int    `json:"totalMb"`
	Processes int    `json:"processes"`
}

type SlotState struct {
	Up      bool `json:"up"`
	Tokens  int  `json:"tokens"`
	Busy    bool `json:"busy"`
	Unknown bool `json:"unknown"`
}

type WarmState struct {
	File    string  `json:"file"`
	SizeMB  float64 `json:"sizeMb"`
	SavedAt string  `json:"savedAt"`
}

type HarnessStorage struct {
	StateDir string       `json:"stateDir"`
	Files    []StoredFile `json:"files"`
}

// StoredFile is one thing the ghost keeps, by size. Files counts the files
// in a folder; 0 for a file.
type StoredFile struct {
	Name    string  `json:"name"`
	Exists  bool    `json:"exists"`
	MB      float64 `json:"mb"`
	Files   int     `json:"files"`
	Changed string  `json:"changed"`
}

// The slot is asked live, cached like the shell: a page load should not
// queue behind a generation.
const slotTTL = 10 * time.Second

type slotCache struct {
	mu   sync.Mutex
	at   time.Time
	slot SlotState
}

func (s *Server) slot(ctx context.Context) SlotState {
	if !s.Cfg.HasModel() {
		return SlotState{}
	}
	s.slotC.mu.Lock()
	defer s.slotC.mu.Unlock()
	if time.Since(s.slotC.at) < slotTTL {
		return s.slotC.slot
	}
	cctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	c := model.New(s.Cfg.Model.BaseURL, s.Cfg.Model.Name, s.Cfg.Model.MaxTokens, s.Cfg.Model.Temp, 3*time.Second)
	var st SlotState
	if n, err := c.SlotTokens(cctx); err == nil {
		st.Up, st.Tokens = true, n
		if b, err := c.SlotBusy(cctx); err == nil {
			st.Busy = b
		} else {
			st.Unknown = true
		}
	}
	s.slotC.at, s.slotC.slot = time.Now(), st
	return st
}

func (s *Server) v1HarnessModel(r *http.Request) (any, error) {
	ctx := r.Context()
	probe, cancel := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer cancel()
	v := s.shell(probe)
	h := HarnessModel{Recovery: resident.Status(s.Cfg), Shell: s.shellResponse(v), Slot: s.slot(probe), Runtime: s.runtimeView(v)}
	raw, at, err := s.Store.LatestPayloadAt(ctx, "model_gpu")
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return nil, err
	default:
		var p sensor.ModelGPUPayload
		if json.Unmarshal(raw, &p) == nil {
			h.GPU = GPUState{Read: true, TakenAt: at, GPU: p.GPU, UsedMB: p.VRAMUsedMB, TotalMB: p.VRAMTotalMB,
				Processes: len(p.NVIDIAPIDs)}
			h.GPU.Placement = "Placement unconfirmed for the model endpoint."
			if p.EndpointPID != 0 && p.OnNVIDIA {
				h.GPU.Placement = "NVIDIA listed the process serving the model endpoint."
			}
		}
	}
	cs, err := s.Store.CacheStats(ctx, time.Now().AddDate(0, 0, -7))
	if err != nil {
		return nil, err
	}
	h.Cache = cacheRows(cs)
	if m := v.LastRunModel; m != "" {
		name := model.WarmName(m, s.Cfg.StateDir)
		if fi, err := os.Stat(filepath.Join(s.slotDir(), name)); err == nil && !fi.IsDir() {
			h.Warm = WarmState{File: name, SizeMB: mb(fi.Size()), SavedAt: stamp(fi.ModTime())}
		}
	}
	h.Assistance, err = s.assistance(ctx)
	return h, err
}

// slotDir is the model server's --slot-save-path: production's state folder,
// whichever realm this site shows (start-model.sh).
func (s *Server) slotDir() string {
	base := s.Cfg.ProdStateDir
	if base == "" {
		base = s.Cfg.StateDir
	}
	return filepath.Join(base, "run", "slots")
}

func (s *Server) v1HarnessStorage(r *http.Request) (any, error) {
	dir := s.Cfg.StateDir
	out := HarnessStorage{StateDir: profileRelative(dir), Files: []StoredFile{}}
	for _, n := range []string{"ghost.db", "ghost.db-wal", "days.md", "buddha_nature.md", "digest.md", "digests.md"} {
		out.Files = append(out.Files, statOne(n, filepath.Join(dir, n)))
	}
	if s.observationOnly {
		return out, nil
	}
	mail := folderSize("mail", s.Cfg.MaildirPath(), "new", "cur")
	out.Files = append(out.Files, mail, folderSize("model slots", s.slotDir(), ""))
	// The logs the tasks page lists.
	logs := sensor.HarnessLogs(s.Cfg.RunDir(), s.Cfg.LockDir())
	names := make([]string, 0, len(logs))
	for n := range logs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		out.Files = append(out.Files, statOne(n, logs[n]))
	}
	return out, nil
}

func statOne(name, path string) StoredFile {
	f := StoredFile{Name: name}
	if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
		f.Exists, f.MB, f.Changed = true, mb(fi.Size()), stamp(fi.ModTime())
	}
	return f
}

// folderSize totals the files in the named subfolders of dir ("" for dir
// itself), ONE LEVEL each: never a recursive walk.
func folderSize(name, dir string, subs ...string) StoredFile {
	f := StoredFile{Name: name}
	var newest time.Time
	var bytes int64
	for _, sub := range subs {
		ents, err := os.ReadDir(filepath.Join(dir, sub))
		if err != nil {
			continue
		}
		f.Exists = true
		for _, e := range ents {
			if e.IsDir() {
				continue
			}
			fi, err := e.Info()
			if err != nil {
				continue
			}
			f.Files++
			bytes += fi.Size()
			if fi.ModTime().After(newest) {
				newest = fi.ModTime()
			}
		}
	}
	f.MB = mb(bytes)
	f.Changed = stamp(newest)
	return f
}

func mb(n int64) float64 { return float64(n) / (1 << 20) }

// profileRelative shows a path under the user profile as %USERPROFILE%\...,
// so a screenshot of the page does not carry the account name.
func profileRelative(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	// Config may spell it with either slash; compare one spelling.
	ps, hs := filepath.ToSlash(p), filepath.ToSlash(home)
	if len(ps) >= len(hs) && strings.EqualFold(ps[:len(hs)], hs) {
		return "%USERPROFILE%" + filepath.FromSlash(ps[len(hs):])
	}
	return p
}
