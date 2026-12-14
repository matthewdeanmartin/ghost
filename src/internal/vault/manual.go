package vault

import (
	"context"

	"github.com/matthewdeanmartin/ghost/internal/runlock"
)

type ManualStatus struct {
	Finished  string `json:"finished"`
	Running   bool   `json:"running"`
	Message   string `json:"message"`
	Copied    int    `json:"copied"`
	Remaining int    `json:"remaining"`
	Limited   bool   `json:"limited"`
	Failed    bool   `json:"failed"`
}

func (v Vault) BackUpNow(ctx context.Context, notify func(ManualStatus)) ManualStatus {
	return v.manual(ctx, householdRoots(), notify)
}

func (v Vault) manual(ctx context.Context, roots []sourceRoot, notify func(ManualStatus)) ManualStatus {
	result := ManualStatus{Failed: true, Message: "Another backup or setting change is in progress. Try again shortly."}
	writer, e := v.writer()
	if e != nil {
		return result
	}
	defer writer.Release()
	lock, e := runlock.Acquire(v.local("vault-lock"))
	if e != nil {
		return result
	}
	defer lock.Release()
	if _, e = v.runLocked(); e != nil {
		result.Message = "Could not verify Ghost. Check the drive, free space and identity files. Household files were not copied."
		return result
	}
	if v.profile.Protection == "key" {
		return ManualStatus{Message: "Ghost verified. This destination stores identity only."}
	}
	notify(ManualStatus{Running: true, Message: "Ghost verified. Checking selected files…"})
	work := workset{}
	for {
		before := work.copied
		err := v.batch(ctx, true, false, nil, roots, &work)
		result = ManualStatus{Copied: work.copied, Remaining: work.remaining, Limited: work.limited}
		if err != nil || ctx.Err() != nil || work.more && work.copied == before {
			result.Failed = true
			result.Message = "Ghost verified. File copying stopped. Check the connection and coverage report before retrying."
			return result
		}
		if !work.more {
			result.Message = "Ghost verified. Selected files in the scan are up to date."
			if work.remaining > 0 {
				result.Message = "Ghost verified. Some files did not fit or exceeded a limit. See Files for details."
			}
			return result
		}
		notify(ManualStatus{Running: true, Message: "Copying and verifying selected files…", Copied: work.copied, Remaining: work.remaining})
	}
}
