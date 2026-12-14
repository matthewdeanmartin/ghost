package web

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/vault"
)

type backupWorker struct {
	mu     sync.Mutex
	ctx    context.Context
	repo   string
	status vault.ManualStatus
}

func (b *backupWorker) update(status vault.ManualStatus) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.status = status
}

func (b *backupWorker) start(id string, v vault.Vault) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.status.Running {
		return errors.New("a manual backup is already running")
	}
	b.repo = id
	b.status = vault.ManualStatus{Running: true, Message: "Backing up and verifying Ghost…"}
	ctx := b.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	// The admin server owns the job, so leaving the page or an HTTP timeout
	// cannot interrupt a transfer. Keep the unlocked vault only for this run.
	go func() {
		result := v.BackUpNow(ctx, b.update)
		result.Finished = time.Now().UTC().Format(time.RFC3339)
		b.update(result)
	}()
	return nil
}

type BackupRequest struct {
	Remember    bool   `json:"remember"`
	Revision    string `json:"revision"`
	NewPassword string `json:"newPassword"`
	Repository  string `json:"repository"`
	Password    string `json:"password"`
	Priority    string `json:"priority"`
	Name        string `json:"name"`
	Reserve     int    `json:"reserve"`
	Action      string `json:"action"`
	Device      string `json:"device"`
	Group       string `json:"group"`
}

func (s *Server) v1Backups(r *http.Request) (any, error) {
	if !s.provider("backups") {
		return nil, errors.New("backups unavailable")
	}
	enabled, e := s.Store.FeatureEnabled(r.Context(), vault.Feature, false)
	if e != nil {
		return nil, e
	}
	status, e := vault.Open(s.Cfg.StateDir).Dashboard(r.URL.Query().Get("repository"), enabled)
	if e != nil {
		return nil, e
	}
	s.backups.mu.Lock()
	if s.backups.repo == status.Repository {
		status.Manual = s.backups.status
	}
	s.backups.mu.Unlock()
	return status, nil
}
func (s *Server) apiBackup(w http.ResponseWriter, r *http.Request) error {
	if !s.provider("backups") {
		return errors.New("backups unavailable")
	}
	root := vault.Open(s.Cfg.StateDir)
	action := r.FormValue("action")
	enabled, e := s.Store.FeatureEnabled(r.Context(), vault.Feature, false)
	if e != nil {
		return e
	}
	pass := r.PostFormValue("password")
	remember := r.PostFormValue("remember") == "true"
	if action == "enroll" || action == "encrypt" || action == "password" {
		mode := map[string]string{"enroll": "readable", "encrypt": "key", "password": "password"}[action]
		reserve, _ := strconv.Atoi(r.FormValue("reserve"))
		if root.Register(r.FormValue("device"), r.FormValue("name"), mode, r.FormValue("priority"), pass, reserve, enabled, remember) != nil {
			return errors.New("cannot enroll this drive, check its policy and passphrase")
		}
		return wrote(w)
	}
	id := r.FormValue("repository")
	v, e := root.Select(id)
	if e != nil {
		return errors.New("select an active destination")
	}
	// A tab opened before the upgrade can still send the previous button names.
	if action == "now" || action == "run" || action == "copy" {
		if id == "" || !v.Enrolled() {
			return errors.New("choose an enrolled destination")
		}
		if remember && pass != "" {
			if e = root.Configure(id, "remember", pass, enabled); e != nil {
				return errors.New("could not remember this passphrase, check it and try again")
			}
			v, e = root.Select(id)
			if e != nil {
				return errors.New("refresh the destination")
			}
			pass = ""
		}
		v, e = v.Unlock(pass)
		if e != nil {
			return errors.New("cannot unlock this backup, check the passphrase or forget the saved password and enter it again")
		}
		if e = s.backups.start(id, v); e != nil {
			return e
		}
		return wrote(w)
	}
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
	case "category-include", "category-high", "category-skip", "category-review":
		if err := v.Category(r.FormValue("group"), strings.TrimPrefix(action, "category-"), r.FormValue("revision")); err != nil {
			return errors.New("refresh the category list and try again")
		}
	case "include", "include-high", "include-normal", "reset-file", "skip", "review", "high", "normal", "inherit", "approve-list":
		if err := v.Choose(r.FormValue("group"), r.FormValue("action")); err != nil {
			return errors.New("cannot change this group, refresh and check the drive registration")
		}
	case "scan":
		if err := v.Household(r.Context(), false, false, nil); err != nil {
			return errors.New("could not scan the household files")
		}
	case "change-password":
		if e = root.ChangePassword(id, pass, r.PostFormValue("newPassword")); e != nil {
			return errors.New("check both passphrases")
		}
	case "forget", "confirm-drill", "enable", "disable", "retire", "limit-high", "limit-all":
		if e = root.Configure(id, strings.TrimPrefix(action, "limit-"), pass, enabled); e != nil {
			return errors.New("check destination and passphrase")
		}
		if action == "enable" && !enabled {
			if e := s.Store.SetFeatureEnabled(r.Context(), vault.Feature, true); e != nil {
				return e
			}
		}
	default:
		return errors.New("unknown backup action")
	}
	return wrote(w)
}
