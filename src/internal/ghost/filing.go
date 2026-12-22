package ghost

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/runbook"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/tidy"
)

const filingAction = "file_curated_group"

type filingArea struct {
	root, preference string
	preview          bool
	age              time.Duration
	limit            int
}

func (g *Ghost) filingArea(area string) filingArea {
	switch area {
	case "Downloads":
		c := g.Cfg.Tidy
		return filingArea{c.Dir, c.Preference, g.Cfg.IsCanary(), time.Duration(c.MinAgeHours) * time.Hour, c.MaxMoves}
	case "Desktop":
		c := g.Cfg.Desktop
		return filingArea{c.Dir, c.Preference, g.Cfg.IsCanary() || c.Mode == "preview", 14 * 24 * time.Hour, 5}
	}
	return filingArea{}
}

type folderReview struct {
	Root, AfterFile, AfterFolder, LastPile string
	Checked                                time.Time
	Quiet                                  bool
}
type filingWaking struct {
	g    *Ghost
	area string
	hand *model.Client // the caretaker, or nil for the local model
}

func (w filingWaking) Complete(ctx context.Context, msgs []model.Message, grammar string) (model.Result, error) {
	var client model.Client
	if w.hand != nil {
		client = *w.hand
	} else {
		client = *w.g.Model
		client.MaxTokens = 256
	}
	client.Temp = 0
	r, _, err := w.g.completeWakingWith(ctx, &client, "curate_"+strings.ToLower(w.area), msgs, grammar, 1, nil)
	return r, err
}

func (g *Ghost) reviewFolder(ctx context.Context, hand *model.Client, run, area string) (string, error) {
	if g.IsSimulated() || g.Model == nil {
		return "", nil
	}
	feature := strings.ToLower(area)
	flag, err := features.Read(ctx, g.Store, g.Cfg, feature)
	if err != nil || !flag.Enabled {
		if err == nil {
			g.decision(ctx, "filing/"+area, "deferred", "feature disabled")
		}
		return "", err
	}
	a := g.filingArea(area)
	path := filepath.Join(g.Cfg.RunDir(), "curation-"+strings.ToLower(area)+".json")
	var last folderReview
	if err := marker.Read(path, &last); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if !strings.EqualFold(last.Root, a.root) {
		last = folderReview{Root: a.root}
	}
	if !g.paced(last.Checked, 24*time.Hour) {
		g.decision(ctx, "filing/"+area, "deferred", "reviewed in the last day")
		return "", nil
	}
	if hand == nil && !strings.EqualFold(strings.TrimSuffix(g.loaded, ".gguf"), strings.TrimSuffix(g.Cfg.Model.Name, ".gguf")) {
		g.decision(ctx, "filing/"+area, "deferred", "configured model unavailable")
		return "", nil
	}
	if hand == nil {
		busy, err := g.Model.SlotBusy(ctx)
		if err != nil || busy {
			if busy && err == nil {
				g.decision(ctx, "filing/"+area, "deferred", "model busy")
			}
			return "", err
		}
	}
	held := map[string]bool{}
	if area == "Desktop" {
		held, err = g.Store.DesktopFiled(ctx, a.root)
		if err != nil {
			return "", err
		}
	}
	history, err := g.Store.ServiceProposals(ctx, filingAction)
	if err != nil {
		return "", err
	}
	seen := map[string]bool{}
	for _, p := range history {
		var m tidy.Filing
		if json.Unmarshal([]byte(p.Params), &m) != nil || m.Area != area || !strings.EqualFold(m.Root, a.root) {
			continue
		}
		until, _ := time.Parse(time.RFC3339, p.ExpiresAt)
		pending := p.DoneAt == "" && p.Decision != "rejected" && time.Now().Before(until)
		if pending {
			for _, f := range m.Files {
				held[strings.ToLower(f.Name)] = true
			}
		}
		if pending || p.Decision == "rejected" || (p.DoneAt != "" && strings.HasPrefix(p.DoneNote, "Filed all")) {
			seen[p.Params] = true
		}
	}
	pile, refs, err := tidy.Gather(ctx, a.root, area, a.preference, last.AfterFile, last.AfterFolder, a.age, min(5, a.limit), held)
	if err != nil {
		return "", err
	}
	last.Checked = time.Now().UTC()
	save := func() error {
		if err := marker.Write(path, last); err != nil {
			return err
		}
		g.decision(ctx, "filing/"+area, "done", "folder checked")
		return nil
	}
	if len(pile.Files) == 0 {
		last.LastPile = ""
		return "", save()
	}
	last.AfterFile = pile.Files[len(pile.Files)-1].Name
	if len(pile.Folders) > 0 {
		last.AfterFolder = pile.Folders[len(pile.Folders)-1].Name
	}
	b, _ := json.Marshal(struct {
		Pile    curate.Pile
		Refs    map[string]tidy.FilingFile
		Preview bool
	}{pile, refs, a.preview})
	digest := fmt.Sprintf("%x", sha256.Sum256(b))
	if last.LastPile == digest && (a.preview || last.Quiet) {
		return "", save()
	}
	proposal, _, err := curate.Preview(ctx, filingWaking{g, area, hand}, pile, curate.ShippingPrompt)
	if err != nil {
		return "", err
	}
	flag, err = features.Read(ctx, g.Store, g.Cfg, feature)
	if err != nil || !flag.Enabled {
		return "", err
	}
	var notes []string
	for _, group := range proposal.Groups {
		var files []string
		for _, f := range group.Members {
			files = append(files, fmt.Sprintf("%q", f.File))
		}
		summary := fmt.Sprintf("%s: %s → %q", area, strings.Join(files, ", "), group.Folder)
		if a.preview {
			notes = append(notes, "Preview — "+summary)
			continue
		}
		m, err := tidy.Manifest(ctx, a.root, area, group, refs)
		if err != nil {
			g.logf("%s proposal skipped: %v", area, err)
			continue
		}
		params, err := json.Marshal(m)
		if err != nil {
			return "", err
		}
		if seen[string(params)] {
			continue
		}
		id, err := g.Store.InsertProposal(ctx, store.Proposal{RunID: run, Kind: "ghost_action", Action: filingAction,
			Params: string(params), Rationale: summary, ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC3339)})
		if err != nil {
			return strings.Join(notes, "\n"), err
		}
		notes = append(notes, fmt.Sprintf("Review proposal %d in Approvals — %s", id, summary))
	}
	last.LastPile = digest
	last.Quiet = proposal.Leave
	return strings.Join(notes, "\n"), save()
}

func (g *Ghost) applyFilings(ctx context.Context, run string) {
	if g.Cfg.IsCanary() || g.IsSimulated() {
		return
	}
	proposals, err := g.Store.ApprovedToDo(ctx, filingAction)
	if err != nil {
		g.logf("curation approvals: %v", err)
		return
	}
	for _, p := range proposals {
		note, err := g.applyFiling(ctx, run, p)
		if err != nil {
			g.logf("curation approval %d: %v", p.ID, err)
			continue
		}
		if note == "" {
			continue
		}
		if err := g.Store.MarkProposalDone(ctx, p.ID, note); err != nil {
			g.logf("curation completion: %v", err)
		}
	}
}

// An empty note leaves a paused approval pending until its usual expiry.
func (g *Ghost) applyFiling(ctx context.Context, run string, p store.Proposal) (string, error) {
	if ok, why := runbook.MayGhostPerform(filingAction); !ok {
		return why, nil
	}
	exp, err := time.Parse(time.RFC3339, p.ExpiresAt)
	if err != nil || !time.Now().Before(exp) {
		return "Refused expired approval", nil
	}
	var m tidy.Filing
	if err := json.Unmarshal([]byte(p.Params), &m); err != nil {
		return "Refused unreadable approval", nil
	}
	a := g.filingArea(m.Area)
	if a.root == "" || a.preview {
		return "Refused because filing is unavailable or preview-only", nil
	}
	flag, err := features.Read(ctx, g.Store, g.Cfg, strings.ToLower(m.Area))
	if err != nil || !flag.Enabled {
		return "", err
	}
	var filed map[string]bool
	if m.Area == "Desktop" {
		filed, err = g.Store.DesktopFiled(ctx, a.root)
		if err != nil {
			return err.Error(), nil
		}
	}
	results, err := tidy.FileApproved(ctx, a.root, m.Area, m, a.age, a.limit, filed, func(from, to string) error { return g.Store.RecordAreaMove(ctx, m.Area, run, from, to, 0) })
	var failures []string
	if err != nil {
		failures = append(failures, err.Error())
	}
	n := 0
	for _, r := range results {
		if r.Done {
			n++
		} else {
			failures = append(failures, filepath.Base(r.From)+": "+r.Why)
		}
	}
	if n == len(m.Files) && len(failures) == 0 {
		return fmt.Sprintf("Filed all %d in run %s", n, run), nil
	}
	return fmt.Sprintf("Filed %d of %d in run %s. %s", n, len(m.Files), run, strings.Join(failures, ". ")), nil
}
