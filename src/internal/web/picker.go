package web

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/chat"
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

type SwitchRequest struct {
	ID       string `json:"id"`
	Resident string `json:"resident"`
}

func (s *Server) provider(id string) bool {
	for _, flag := range features.Admin(s.Cfg, s.observationOnly) {
		if flag.ID == id {
			return flag.Enabled
		}
	}
	return false
}
func (s *Server) v1Picker(r *http.Request) (any, error) {
	if !s.provider("picker") {
		return nil, errors.New("model picker unavailable")
	}
	return chat.Candidates(r.Context(), s.Cfg), nil
}
func (s *Server) apiSwitchModel(w http.ResponseWriter, r *http.Request) error {
	if !s.provider("switch_model") {
		return errors.New("switching unavailable")
	}
	lock, err := runlock.Acquire(s.Cfg.LockDir())
	if err != nil {
		return errors.New("shared model in use")
	}
	defer lock.Release()
	view := chat.Candidates(r.Context(), s.Cfg)
	target, err := view.Target(r.FormValue("id"), r.FormValue("resident"))
	if err != nil {
		return err
	}
	if !chat.SlotIdle(r.Context(), s.Cfg.Model.BaseURL) {
		return errors.New("shared slot busy or unavailable")
	}
	// A browser closing mid-switch must not interrupt recovery.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 3*time.Minute)
	defer cancel()
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(4 * time.Minute))
	err = chat.SwitchSession(ctx, s.Cfg.Model.BaseURL, target, s.Cfg.SwitchProfile() == "hp", view.Resident)
	s.shellC.mu.Lock()
	s.shellC.at = time.Time{}
	s.shellC.mu.Unlock()
	s.slotC.mu.Lock()
	s.slotC.at = time.Time{}
	s.slotC.mu.Unlock()
	if err != nil {
		return errors.New("switch failed, refresh the resident status and inspect the launcher")
	}
	return wrote(w)
}
