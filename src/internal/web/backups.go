package web

import (
	"errors"
	"net/http"

	"github.com/matthewdeanmartin/ghost/internal/vault"
)

type BackupRequest struct {
	Action string `json:"action"`
	Device string `json:"device"`
	Group  string `json:"group"`
}

func (s *Server) v1Backups(r *http.Request) (any, error) {
	if !s.provider("backups") {
		return nil, errors.New("backups unavailable")
	}
	status := vault.Open(s.Cfg.StateDir).Status()
	status.Coverage = vault.Open(s.Cfg.StateDir).Coverage()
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
	case "exclude-archives", "review-archives":
		choice := "skip"
		if r.FormValue("action") == "review-archives" {
			choice = "review"
		}
		if err := v.Choose("archive-policy", choice); err != nil {
			return errors.New("could not change archive policy")
		}
		if err := v.Household(r.Context(), false, false, nil); err != nil {
			return errors.New("policy saved, refresh the inventory")
		}
	case "include", "skip", "review":
		if err := v.Choose(r.FormValue("group"), r.FormValue("action")); err != nil {
			return errors.New("cannot change this group, refresh and check the drive registration")
		}
	case "scan", "copy":
		if err := v.Household(r.Context(), r.FormValue("action") == "copy", false, nil); err != nil {
			return errors.New("could not finish this batch, check the drive and coverage report")
		}
	case "enroll", "encrypt":
		if v.Enroll(r.FormValue("device"), r.FormValue("action") == "encrypt") != nil {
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
