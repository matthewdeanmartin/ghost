package web

import (
	"fmt"
	"net/http"

	"github.com/matthewdeanmartin/ghost/internal/features"
)

type FeatureRequest struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

func (s *Server) v1Settings(r *http.Request) (any, error) {
	flags := make([]features.Flag, 0, 4)
	for _, id := range []string{features.Desktop, features.Downloads, features.Photos, features.HostedSorting} {
		flag, err := features.Read(r.Context(), s.Store, s.Cfg, id)
		if err != nil {
			return nil, err
		}
		flags = append(flags, flag)
	}
	return flags, nil
}

func (s *Server) apiSetFeature(w http.ResponseWriter, r *http.Request) error {
	state := r.FormValue("state")
	if state != "on" && state != "off" {
		return fmt.Errorf("feature state must be on or off")
	}
	if err := features.Set(r.Context(), s.Store, s.Cfg, r.FormValue("id"), state == "on"); err != nil {
		return err
	}
	return wrote(w)
}

// Provider capabilities follow the running platform and private machine
// configuration. They never grant access to a handler.
func (s *Server) v1Capabilities(*http.Request) (any, error) {
	return features.Admin(s.Cfg, s.observationOnly), nil
}
