package web

import (
	"errors"
	"net/http"
	"runtime"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type CloudView struct {
	Available bool           `json:"available"`
	Ready     bool           `json:"ready"`
	Mode      string         `json:"mode"`
	Provider  string         `json:"provider"`
	Hired     bool           `json:"hired"` // a caretaker reads every gauge
	Expenses  store.Expenses `json:"expenses"`
}
type CloudRequest struct {
	Action   string `json:"action"`
	Key      string `json:"key"`
	Mode     string `json:"mode"`
	Provider string `json:"provider"`
}

func (s *Server) cloudAvailable() bool {
	return runtime.GOOS == "windows" && !s.observationOnly && s.Cfg.Realm == config.RealmProd && s.Cfg.HasModel()
}
func (s *Server) v1Cloud(r *http.Request) (any, error) {
	p, e := advisor.Policy(r.Context(), s.Cfg, s.Store)
	if e != nil {
		return nil, e
	}
	v := CloudView{Mode: p.Mode, Provider: p.Model, Available: s.cloudAvailable() && s.samePeer != nil}
	v.Ready = v.Available && advisor.Ready()
	job, e := s.Store.CaretakerPolicy(r.Context())
	if e != nil {
		return nil, e
	}
	v.Hired = job.Hired
	v.Expenses, e = s.Store.Expenses(r.Context(), time.Now())
	return v, e
}
func (s *Server) saveCloud(w http.ResponseWriter, r *http.Request) error {
	if !s.cloudAvailable() || s.samePeer == nil {
		return errors.New("use the same-user Windows production site")
	}
	switch r.FormValue("action") {
	case "key":
		key := []byte(r.FormValue("key"))
		defer clear(key)
		if advisor.SaveKey(key) != nil {
			return errors.New("check the OpenRouter key and Windows Credential Manager")
		}
	case "policy":
		mode, p := r.FormValue("mode"), r.FormValue("provider")
		if p != "luna" && p != "haiku" {
			return errors.New("choose Luna or Haiku")
		}
		switch mode {
		case "local":
		case "local-first", "hosted-first", "cloud":
			if !advisor.Ready() {
				return errors.New("save a key first")
			}
		default:
			return errors.New("unknown inference mode")
		}
		if err := s.Store.SetCloudPolicy(r.Context(), mode, p); err != nil {
			return errors.New("could not save inference mode")
		}
	default:
		return errors.New("choose a settings action")
	}
	return wrote(w)
}
