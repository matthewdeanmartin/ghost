package web

import (
	"errors"
	"net/http"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/garden"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

type GardenPage struct {
	Pin     string        `json:"pin"`
	Enabled bool          `json:"enabled"`
	State   garden.Garden `json:"state"`
	Guesses []store.Guess `json:"guesses"`
	Record  string        `json:"record"`
}
type GardenRequest struct {
	Action string `json:"action"`
}

func (s *Server) v1Garden(r *http.Request) (any, error) {
	if !s.provider("garden") {
		return nil, errors.New("garden unavailable")
	}
	enabled, err := s.Store.FeatureEnabled(r.Context(), garden.Feature, true)
	if err != nil {
		return nil, err
	}
	state, err := s.Store.Garden(r.Context())
	if err != nil {
		return nil, err
	}
	guesses, err := s.Store.Guesses(r.Context(), 200)
	return GardenPage{state.Pin(time.Now()), enabled, state, guesses, store.GuessRecord(guesses)}, err
}
func (s *Server) apiGarden(w http.ResponseWriter, r *http.Request) error {
	a := r.FormValue("action")
	if !s.provider("garden") || (a != "enable" && a != "disable") {
		return errors.New("invalid garden setting")
	}
	if err := s.Store.SetFeatureEnabled(r.Context(), garden.Feature, a == "enable"); err != nil {
		return err
	}
	return wrote(w)
}
