package web

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

// ---------------------------------------------------------------- writes

// apiDecide records approve / reject / defer.
//
// It writes an approval row and NOTHING ELSE. It does not run the action, and
// this package has no way to: approval is not execution. The ghost re-checks
// the compiled-in allowlist at execution time, so an approval of an
// operator-only action still refuses -- which is why `uninstall_application`
// can be approved here and still never run.
func (s *Server) apiDecide(w http.ResponseWriter, r *http.Request) error {
	id, err := formInt64(r, "id")
	if err != nil {
		return err
	}
	decision := r.FormValue("decision")
	hash := r.FormValue("rationale_hash")
	if hash == "" {
		return fmt.Errorf("rationale_hash is required: it proves you decided on what was displayed")
	}
	if err := s.Store.Decide(r.Context(), id, decision, r.FormValue("note"), hash); err != nil {
		return err
	}
	s.logf("proposal %d: %s", id, decision)

	// A REJECTION IS A LABELLED FALSE POSITIVE.
	//
	// This is the line that makes S6 possible without a separate chore: the
	// operator was already deciding, and the decision carries the signal.
	// Recorded as 'inferred', never pooled with an explicit label, because
	// rejecting a proposed ACTION is not quite the same as saying the FINDING
	// was not worth sending.
	if p, perr := s.Store.Proposal(r.Context(), id); perr == nil && p.FindingID > 0 {
		switch decision {
		case "approved":
			s.Store.InsertInferredLabel(r.Context(), p.FindingID, true, "approved proposal "+itoa(id))
		case "rejected":
			s.Store.InsertInferredLabel(r.Context(), p.FindingID, false, "rejected proposal "+itoa(id))
		}
	}
	return wrote(w)
}

// apiUndecide appends a 'deferred' row. It never deletes, because how an
// opinion moved is itself data.
func (s *Server) apiUndecide(w http.ResponseWriter, r *http.Request) error {
	id, err := formInt64(r, "id")
	if err != nil {
		return err
	}
	p, err := s.Store.Proposal(r.Context(), id)
	if err != nil {
		return err
	}
	// Recompute the hash server-side here: undecide reverts to a neutral state
	// rather than endorsing anything, so there is nothing for the operator to
	// have mis-read.
	h := store.RationaleHash(p.Action, p.Params, p.Rationale)
	if err := s.Store.Decide(r.Context(), id, "deferred", "undecided by operator", h); err != nil {
		return err
	}
	s.logf("proposal %d: undecided (appended deferred)", id)
	return wrote(w)
}

// apiLabel is the explicit thumb up/down that feeds internal/signal.
func (s *Server) apiLabel(w http.ResponseWriter, r *http.Request) error {
	id, err := formInt64(r, "id")
	if err != nil {
		return err
	}
	var mattered bool
	switch r.FormValue("mattered") {
	case "yes", "1", "true":
		mattered = true
	case "no", "0", "false":
		mattered = false
	default:
		return fmt.Errorf("mattered must be yes or no")
	}
	if err := s.Store.InsertLabel(r.Context(), id, mattered, r.FormValue("note")); err != nil {
		return err
	}
	s.logf("finding %d labelled mattered=%t", id, mattered)
	return wrote(w)
}

func (s *Server) apiDecline(w http.ResponseWriter, r *http.Request) error {
	if err := s.Store.Decline(r.Context(), r.FormValue("kind"), r.FormValue("ref")); err != nil {
		return err
	}
	return wrote(w)
}

// wrote answers a write that succeeded.
func wrote(w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(WriteResult{OK: true})
}

func itoa(i int64) string { return fmt.Sprintf("%d", i) }
