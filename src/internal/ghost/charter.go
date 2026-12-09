package ghost

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/charter"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// THE CHARTER CHANGES ONLY BY APPROVAL (S19).
//
// The weekly reckoning may ask to add one sentence. That becomes a proposal
// holding the sentence and the hash of the charter it was written against.
// On the first wake-up after the operator approves, Go adds exactly that
// sentence; if the charter changed in between, Go refuses, because the
// operator's own edit wins over a request made about an older text.

const amendAction = "amend_charter"

// charterProposalLife: a request not decided in two weeks is stale; the
// next reckoning can ask again.
const charterProposalLife = 14 * 24 * time.Hour

type amendParams struct {
	Add        string `json:"add"`
	BaseSHA256 string `json:"base_sha256"`
}

func (g *Ghost) proposeCharter(ctx context.Context, runID, self, add string) (int64, error) {
	if _, err := charter.Amend(self, add); err != nil {
		return 0, err
	}
	params, err := json.Marshal(amendParams{Add: add, BaseSHA256: charter.Hash(self)})
	if err != nil {
		return 0, err
	}
	return g.Store.InsertProposal(ctx, store.Proposal{
		RunID: runID, Kind: "ghost_action", Action: amendAction, Params: string(params),
		Rationale: "The ghost asks to add to its charter, under \"" + charter.Learned + "\":\n\n+ - " + add +
			"\n\nApproved, Go adds exactly this line on the next wake-up, unless the charter has changed since.",
		ExpiresAt: time.Now().UTC().Add(charterProposalLife).Format(time.RFC3339),
	})
}

// applyCharter carries out every approved, not-yet-done charter amendment,
// or refuses it and records why. Every outcome is recorded, so an approval
// never silently does nothing.
func (g *Ghost) applyCharter(ctx context.Context) {
	todo, err := g.Store.ApprovedToDo(ctx, amendAction)
	if err != nil {
		g.logf("charter: %v", err)
		return
	}
	for _, p := range todo {
		note := g.amendOne(p)
		if err := g.Store.MarkProposalDone(ctx, p.ID, note); err != nil {
			g.logf("charter: proposal %d: %v", p.ID, err)
			continue
		}
		g.logf("charter: proposal %d: %s", p.ID, note)
	}
}

func (g *Ghost) amendOne(p store.Proposal) string {
	// The allowlist is checked at execution, not only at proposal: approval
	// is a human decision and may be mistaken; the allowlist is code.
	if ok, why := runbook.MayGhostPerform(amendAction); !ok {
		return "refused: " + why
	}
	if p.ExpiresAt != "" {
		if t, err := time.Parse(time.RFC3339, p.ExpiresAt); err == nil && time.Now().After(t) {
			return "refused: expired " + p.ExpiresAt
		}
	}
	var a amendParams
	if err := json.Unmarshal([]byte(p.Params), &a); err != nil {
		return "refused: unreadable params: " + err.Error()
	}
	path := g.Cfg.BuddhaPath()
	cur, err := os.ReadFile(path)
	if err != nil {
		return "refused: " + err.Error()
	}
	if charter.Hash(string(cur)) != a.BaseSHA256 {
		return "refused: the charter changed since this was proposed; the operator's text wins"
	}
	next, err := charter.Amend(string(cur), a.Add)
	if err != nil {
		return "refused: " + err.Error()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".buddha-*.tmp")
	if err != nil {
		return "refused: " + err.Error()
	}
	_, werr := tmp.WriteString(next)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		os.Remove(tmp.Name())
		return fmt.Sprintf("refused: write failed: %v %v", werr, cerr)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		os.Remove(tmp.Name())
		return "refused: " + err.Error()
	}
	return "applied: added one line under " + charter.Learned
}
