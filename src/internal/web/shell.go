package web

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// ShellView answers the operator's question, shown at the top of every page:
//
//	"the Admin UI needs to say what tuning regime is active now and what
//	 specific ghost is in the shell right now (minicpm? temperature? etc?)"
//
// "In the shell" is asked of the SERVER, live, not read from config: config is
// an intention, the server is an observation. Both are shown, and a mismatch
// is called out, because that mismatch is the silent model swap DESIGN.md
// warns about.
//
// READ-ONLY. This makes two GETs to llama-server (/v1/models, /props) and
// nothing else -- the ghost observes the server, it never manages it.
type ShellView struct {
	Up              bool
	Loaded          string // basename the server reported, without .gguf
	Ctx             int
	Configured      string
	Mismatch        bool
	Err             string
	Build           string
	Checked, LastOK time.Time
	LastBuild       string

	Voice      string
	VoiceOK    bool
	Ladder     string // "0.00 -> 0.35 -> 0.80"
	MaxTokens  int
	Reflection bool

	// LastRunModel is what answered in the most recent run, for the case
	// where the server has changed since.
	LastRunModel string
	LastRunVoice string
	LastRunAt    time.Time
}

// The probe is cached briefly: every page shows the shell, and a page load
// should not cost two round trips to a GPU server mid-generation.
const shellTTL = 10 * time.Second

type shellCache struct {
	mu   sync.Mutex
	at   time.Time
	view ShellView
}

func (s *Server) shell(ctx context.Context) ShellView {
	s.shellC.mu.Lock()
	defer s.shellC.mu.Unlock()
	if time.Since(s.shellC.at) < shellTTL {
		return s.shellC.view
	}
	v := ShellView{
		Configured: s.Cfg.Model.Name,
		Voice:      s.Cfg.Model.Voice,
		MaxTokens:  s.Cfg.Model.MaxTokens,
		Reflection: s.Cfg.Reflection.Enabled,
	}
	if v.Voice == "" {
		v.Voice = voice.Default
	}
	_, verr := voice.Lookup(v.Voice)
	v.VoiceOK = verr == nil
	steps := make([]string, 0, len(model.RetryTemps))
	for _, t := range model.RetryTemps {
		steps = append(steps, fmt.Sprintf("%.2f", t))
	}
	v.Ladder = strings.Join(steps, " -> ")

	if !s.Cfg.HasModel() {
		v.Configured = "disabled by machine profile"
		return v
	}
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	c := model.New(s.Cfg.Model.BaseURL, s.Cfg.Model.Name, s.Cfg.Model.MaxTokens, s.Cfg.Model.Temp, 2*time.Second)
	if id, err := c.LoadedModel(pctx); err != nil {
		v.Err = "Local model list unavailable. Check the listener and launch settings."
		if pctx.Err() != nil {
			v.Err = "Model probe timed out. The server may be busy."
		}
	} else {
		v.Up = true
		v.Loaded = strings.TrimSuffix(id, ".gguf")
		v.Mismatch = v.Loaded != v.Configured
		if props, err := c.Properties(pctx); err == nil {
			v.Ctx = props.Defaults.Size
			if buildInfo.MatchString(props.Build) {
				v.Build = props.Build
			}
		}
	}
	v.Checked = time.Now()
	v.LastOK, v.LastBuild = s.shellC.view.LastOK, s.shellC.view.LastBuild
	if v.Up {
		v.LastOK, v.LastBuild = v.Checked, v.Build
	}
	if s.Store != nil {
		if sh, ok, err := s.Store.LastShell(ctx); err == nil && ok {
			v.LastRunModel, v.LastRunVoice, v.LastRunAt = sh.Model, sh.Voice, sh.At
		}
	}
	s.shellC.at, s.shellC.view = time.Now(), v
	return v
}
