package web

import (
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/features"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// HivePage is the workers without a self, and who does which job in this house
// at the moment.
type HivePage struct {
	Hired   bool        `json:"hired"`
	Small   bool        `json:"small"`   // the local model is too small for skilled work
	Weights float64     `json:"weights"` // billions, 0 when the server does not say
	Local   string      `json:"local"`
	Jobs    []Job       `json:"jobs"`
	Bees    []Worker    `json:"bees"`
	Zombies []Worker    `json:"zombies"`
	Recent  []WakingRow `json:"recent"`
}

// Job is one row of "who does what".
type Job struct {
	Name  string `json:"name"`
	Who   string `json:"who"`   // Go, Ghost, a bee, a zombie, the caretaker or nobody
	Model string `json:"model"` // empty when no model is involved
	Sends string `json:"sends"` // what leaves the computer, empty for nothing
	Why   string `json:"why"`
}

// Worker is one kind of bee or zombie and its record.
type Worker struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Does    string `json:"does"`
	Now     string `json:"now"` // who does this today
	Wakings int    `json:"wakings"`
	Tries   int    `json:"tries"`
	Refused int    `json:"refused"`
	Lost    int    `json:"lost"`
	LastAt  string `json:"lastAt"`
	LastID  int64  `json:"lastId"`
	LastBy  string `json:"lastBy"`
}

// The ghost's own wakings. Everything else in the record is a worker.
var ghostKinds = []string{"reflection", "reckoning", "diary-backfill"}

// A bee is called for an errand. Any other worker kind is a gauge's name, and
// that is a zombie.
var bees = []struct{ kind, job, name, does string }{
	{"curate_downloads", "filing", "Downloads filer", "Looks at loose files in Downloads and suggests a folder. Go makes the moves you approved."},
	{"curate_desktop", "filing", "Desktop filer", "The same for loose files on the Desktop."},
	{"bookshelf", "books", "Book picker", "Reads a short list of new books once a week and picks any you might enjoy."},
	{"lab_idea", "", "Lab ideas", "Suggests something to try on this computer."},
}

func beeKind(kind string) bool {
	return slices.ContainsFunc(bees, func(b struct{ kind, job, name, does string }) bool { return b.kind == kind })
}

func (s *Server) v1Hive(r *http.Request) (any, error) {
	ctx := r.Context()
	job, err := s.Store.CaretakerPolicy(ctx)
	if err != nil {
		return nil, err
	}
	policy, err := advisor.Policy(ctx, s.Cfg, s.Store)
	if err != nil {
		return nil, err
	}
	records, err := s.Store.KindRecords(ctx)
	if err != nil {
		return nil, err
	}
	client := model.New(s.Cfg.Model.BaseURL, s.Cfg.Model.Name, 16, 0, 5*time.Second)
	shell := s.shell(ctx)
	local := shell.Loaded
	if local == "" {
		local = s.Cfg.Model.Name
	}
	var weights int64
	if shell.Up {
		weights = client.Weights(ctx)
	}
	v := HivePage{Small: advisor.Small(weights, local), Weights: float64(weights) / 1e9, Local: local, Bees: []Worker{}, Zombies: []Worker{}, Recent: []WakingRow{}}
	mind, _ := advisor.Caretaker(ctx, s.Cfg, s.Store)
	v.Hired = mind != nil
	helped := v.Hired && v.Small && policy.Mode != "cloud"
	hosted := advisor.Model(job.Mind)
	sorts, err := features.Read(ctx, s.Store, s.Cfg, features.HostedSorting)
	if err != nil {
		return nil, err
	}
	home := local
	if policy.Mode == "cloud" {
		home = advisor.Model(policy.Model)
	}
	v.Jobs = s.jobs(r, v.Hired, helped, sorts.Enabled, policy, home, hosted)

	by := map[string]store.KindRecord{}
	for _, k := range records {
		by[k.Kind] = k
	}
	worker := func(kind, name, does, now string) Worker {
		k := by[kind]
		return Worker{kind, name, does, now, k.Wakings, k.Attempts, k.Refused, k.Lost, k.LastAt, k.LastID, k.LastBy}
	}
	for _, b := range bees {
		now := "A bee · " + home
		switch {
		case b.job == "filing" && helped && !sorts.Enabled:
			now = "Nobody. Hosted sorting is off in Settings"
		case b.job != "" && helped:
			now = "The caretaker · " + hosted
		case b.job == "" && v.Hired:
			now = "Nobody, while there is a caretaker"
		}
		v.Bees = append(v.Bees, worker(b.kind, b.name, b.does, now))
	}
	for _, k := range records {
		if beeKind(k.Kind) || slices.Contains(ghostKinds, k.Kind) {
			continue
		}
		now := "A zombie · " + home + ", when the rules can’t settle it"
		if v.Hired {
			now = "Go’s rules, then the caretaker"
		}
		v.Zombies = append(v.Zombies, worker(k.Kind, strings.ReplaceAll(k.Kind, "_", " "), "", now))
	}
	ws, err := s.Store.Wakings(ctx, 500)
	if err != nil {
		return nil, err
	}
	for _, w := range ws {
		if slices.Contains(ghostKinds, w.Sensor) || len(v.Recent) == 60 {
			continue
		}
		v.Recent = append(v.Recent, wakingRow(w))
	}
	return v, nil
}

// jobs is who does what under the current settings. It asks the same functions
// the wake-up asks.
func (s *Server) jobs(r *http.Request, hired, helped, sorts bool, policy config.HelpSettings, home, hosted string) []Job {
	cloud := policy.Mode == "cloud"
	diary := Job{Name: "The diary, the garden and the guessing game", Who: "Ghost", Model: home, Why: "This is its life. It isn’t given away."}
	if cloud {
		diary.Sends = "What Ghost is shown when it writes, plays or chats"
	}
	judge := Job{Name: "Deciding what matters, and writing to you", Who: "A zombie", Model: home, Why: "Go’s rules come first. A zombie reads what they can’t settle."}
	switch {
	case hired:
		judge = Job{Name: judge.Name, Who: "The caretaker", Model: hosted, Sends: "Everything Ghost has recorded, about once a day", Why: "You hired one. Go still mails anything critical by itself."}
	case cloud:
		judge.Sends = "The reading and its history"
	case policy.Mode == "local-first" || policy.Mode == "hosted-first":
		judge.Sends = "A few predefined health facts, once a day at most, to " + advisor.Model(policy.Model)
	}
	skilled := func(name, sends, who string) Job {
		switch {
		case helped:
			return Job{Name: name, Who: "The caretaker", Model: hosted, Sends: sends, Why: "The local model is under 8 billion parameters."}
		case cloud:
			return Job{Name: name, Who: who, Model: home, Sends: sends}
		}
		return Job{Name: name, Who: who, Model: home}
	}
	books := skilled("Recommending books", "Your genre and a list of new books", "A bee")
	pictures := Job{Name: "Sorting pictures", Who: "A bee", Model: "SmolVLM2 500M, then " + s.Cfg.Model.Name, Why: "One describes the picture and the other files the description. It’s often wrong. Pictures never leave this computer."}
	files := skilled("Sorting Downloads and the Desktop", "File and folder names, dates, sizes and short excerpts from files", "A bee")
	if helped && !sorts {
		files = Job{Name: files.Name, Who: "Nobody", Why: "The local model is too small, and the caretaker can’t see your files until you allow it in Settings."}
	}
	return []Job{
		{Name: "Reading gauges, moving files, making repairs", Who: "Go", Why: "Nothing a model writes is ever run."},
		judge, diary, books, files, pictures,
	}
}

func wakingRow(w store.Waking) WakingRow {
	row := WakingRow{ID: w.ID, RunID: w.RunID, Sensor: w.Sensor, Started: stamp(w.Started),
		Model: w.Model, Configured: w.Configured, Voice: w.Voice, PromptB: len(w.Prompt), Attempts: w.Attempts,
		Zombie: zombie(promptParts(w.Prompt))}
	if !w.Ended.IsZero() {
		row.Duration = w.Ended.Sub(w.Started).Round(100 * time.Millisecond).String()
	}
	if w.Attempts > 1 {
		row.Retries = w.Attempts - 1
	}
	return row
}

// HostedPage is every OpenRouter model with a part to play here.
type HostedPage struct {
	Ready      bool           `json:"ready"`
	Read       string         `json:"read"` // when the prices and sizes were read
	Models     []HostedModel  `json:"models"`
	Expenses   store.Expenses `json:"expenses"`
	Assistance Assistance     `json:"assistance"`
}

// HostedModel is one model, whether settings can call it, and what it has done.
type HostedModel struct {
	About advisor.Hosted    `json:"about"`
	InUse bool              `json:"inUse"`
	Uses  []store.HostedUse `json:"uses"`
}

func (s *Server) v1Hosted(r *http.Request) (any, error) {
	ctx := r.Context()
	p := HostedPage{Ready: s.cloudAvailable() && advisor.Ready(), Read: advisor.CatalogRead, Models: []HostedModel{}}
	uses, err := s.Store.HostedUses(ctx)
	if err != nil {
		return nil, err
	}
	active := map[string]bool{}
	if p.Ready {
		if active, err = advisor.InUse(ctx, s.Cfg, s.Store); err != nil {
			return nil, err
		}
	}
	known := map[string]bool{}
	add := func(h advisor.Hosted) {
		m := HostedModel{About: h, InUse: active[h.Short], Uses: []store.HostedUse{}}
		for _, u := range uses {
			if u.Model == h.ID {
				m.Uses = append(m.Uses, u)
			}
		}
		known[h.ID] = true
		p.Models = append(p.Models, m)
	}
	for _, h := range advisor.Catalog {
		add(h)
	}
	for _, u := range uses {
		if !known[u.Model] {
			add(advisor.Hosted{ID: u.Model, Name: u.Model, Role: "Used by an earlier version of Ghost."})
		}
	}
	if p.Expenses, err = s.Store.Expenses(ctx, time.Now()); err != nil {
		return nil, err
	}
	p.Assistance, err = s.assistance(ctx)
	return p, err
}
