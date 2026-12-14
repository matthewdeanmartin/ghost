package web

import (
	"errors"
	"net/http"

	"github.com/matthewdeanmartin/ghost/internal/vault"
)

type BackupRequest struct {
	Action string `json:"action"`
	Device string `json:"device"`
}

func (s *Server) v1Backups(r *http.Request) (any, error) {
	if !s.provider("backups") {
		return nil, errors.New("backups unavailable")
	}
	status := vault.Open(s.Cfg.StateDir).Status()
	var err error
	status.Automatic, err = s.Store.FeatureEnabled(r.Context(), vault.Feature, false)
	return status, err
}
func (s *Server) apiBackup(w http.ResponseWriter, r *http.Request) error {
	if !s.provider("backups") {
		return errors.New("backups unavailable")
	}
	v := vault.Open(s.Cfg.StateDir)
	switch r.FormValue("action") {
	case "enroll":
		if v.Enroll(r.FormValue("device")) != nil {
			return errors.New("cannot enroll this drive, check connection and state permissions")
		}
	case "run":
		if !v.Enrolled() {
			return errors.New("enroll first")
		}
		if _, e := v.Run(); e != nil {
			return errors.New("backup could not be verified, check the drive, available space and identity files")
		}
	case "enable", "disable":
		enable := r.FormValue("action") == "enable"
		if enable && !v.Enrolled() {
			return errors.New("enroll first")
		}
		if e := s.Store.SetFeatureEnabled(r.Context(), vault.Feature, enable); e != nil {
			return e
		}
	default:
		return errors.New("unknown backup action")
	}
	return wrote(w)
}
