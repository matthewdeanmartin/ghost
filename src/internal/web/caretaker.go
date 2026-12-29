package web

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/changes"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// CaretakerPage is who holds the job, what it has cost, and their notebook.
type CaretakerPage struct {
	Available bool                    `json:"available"`
	Ready     bool                    `json:"ready"`
	Hired     bool                    `json:"hired"`
	Model     string                  `json:"model"`
	Yearly    float64                 `json:"yearly"`
	Spent     float64                 `json:"spent"`
	Charter   string                  `json:"charter"`
	Visits    []store.CaretakerVisit  `json:"visits"`
	Memories  []store.CaretakerMemory `json:"memories"`
	Room      int                     `json:"room"` // how many memories fit
}
type CaretakerRequest struct {
	Hired  string `json:"hired"`
	Yearly string `json:"yearly"`
}

func (s *Server) v1Caretaker(r *http.Request) (any, error) {
	ctx := r.Context()
	p, err := s.Store.CaretakerPolicy(ctx)
	if err != nil {
		return nil, err
	}
	bill, err := s.Store.Expenses(ctx, time.Now())
	if err != nil {
		return nil, err
	}
	v := CaretakerPage{Available: s.cloudAvailable() && s.samePeer != nil, Hired: p.Hired, Model: advisor.Model(p.Mind), Yearly: p.YearlyUSD, Spent: bill.Year}
	v.Ready = v.Available && advisor.Ready()
	if v.Charter, err = caretaker.Charter(s.Cfg.StateDir, s.Cfg.Machine.Full); err != nil {
		return nil, err
	}
	if v.Visits, err = s.Store.CaretakerVisits(ctx, 60); err != nil {
		return nil, err
	}
	v.Room = store.MaxCaretakerMemories
	v.Memories, err = s.Store.CaretakerMemories(ctx, true)
	return v, err
}

// CaretakerMemoryRequest keeps a memory for the caretaker, or puts one away.
type CaretakerMemoryRequest struct {
	Action string `json:"action"` // keep or put_away
	About  string `json:"about"`
	Body   string `json:"body"`
	ID     string `json:"id"`
}

func (s *Server) saveCaretakerMemory(w http.ResponseWriter, r *http.Request) error {
	var err error
	switch r.FormValue("action") {
	case "keep":
		err = s.Store.Remember(r.Context(), store.CaretakerMemory{About: r.FormValue("about"), Body: r.FormValue("body"), By: "you"})
	case "put_away":
		var id int64
		if id, err = strconv.ParseInt(r.FormValue("id"), 10, 64); err == nil {
			err = s.Store.PutAway(r.Context(), id, "you")
		}
	default:
		err = errors.New("keep a memory or put one away")
	}
	if err != nil {
		return err
	}
	return wrote(w)
}

func (s *Server) saveCaretaker(w http.ResponseWriter, r *http.Request) error {
	if !s.cloudAvailable() || s.samePeer == nil {
		return errors.New("use the same-user Windows production site")
	}
	hired := r.FormValue("hired")
	if hired != "yes" && hired != "no" {
		return errors.New("choose whether to hire a caretaker")
	}
	yearly, err := strconv.ParseFloat(r.FormValue("yearly"), 64)
	if err != nil {
		return errors.New("the yearly budget must be a number of dollars")
	}
	if err := s.Store.SetCaretakerPolicy(r.Context(), store.CaretakerPolicy{Hired: hired == "yes", Mind: "luna", YearlyUSD: yearly}); err != nil {
		return err
	}
	return wrote(w)
}

// ChangesPage answers "what changed?" over a number of days.
type ChangesPage struct {
	Days    int      `json:"days"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Watched []string `json:"watched"`
	Changes []Change `json:"changes"`
}

// Change is one difference and the two readings it lies between.
type Change struct {
	Sensor string `json:"sensor"`
	Kind   string `json:"kind"`
	Text   string `json:"text"`
	From   string `json:"from"`
	To     string `json:"to"`
}

func (s *Server) v1Changes(r *http.Request) (any, error) {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil || days < 1 || days > 365 {
		days = 7
	}
	now := time.Now()
	list, from, err := s.Store.Changed(r.Context(), now.AddDate(0, 0, -days), now)
	if err != nil {
		return nil, err
	}
	p := ChangesPage{Days: days, From: from.Format(time.RFC3339), To: now.Format(time.RFC3339), Watched: changes.Watched(), Changes: []Change{}}
	for _, c := range list {
		p.Changes = append(p.Changes, Change{c.Sensor, c.Kind, c.Text, c.From.Format(time.RFC3339), c.To.Format(time.RFC3339)})
	}
	return p, nil
}
