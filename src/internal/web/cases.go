package web

import (
	"net/http"

	"github.com/matthewdeanmartin/ghost/internal/hub"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// CasesPage is every case, how the hub is doing, and the pen pal letters.
type CasesPage struct {
	Hub     bool              `json:"hub"`
	Agent   string            `json:"agent"`
	State   store.HubState    `json:"state"`
	Cases   []store.HouseCase `json:"cases"`
	Letters []store.PenLetter `json:"letters"`
}

func (s *Server) v1Cases(r *http.Request) (any, error) {
	v := CasesPage{Agent: "the agent"}
	h, err := hub.Load(s.Cfg.StateDir)
	if err != nil {
		v.State.Problem = err.Error()
	} else if h != nil {
		v.Hub, v.Agent = true, h.Agent
		if v.State, err = s.Store.HubState(r.Context()); err != nil {
			return nil, err
		}
	}
	if v.Cases, err = s.Store.RecentCases(r.Context(), 100); err != nil {
		return nil, err
	}
	v.Letters, err = s.Store.PenLetters(r.Context(), 60)
	return v, err
}
