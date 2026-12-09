package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

// ---------------------------------------------------------------- read API

func (s *Server) apiHealth(r *http.Request) (any, error) {
	st, err := s.Store.Stats(r.Context())
	if err != nil {
		return nil, err
	}
	out := map[string]any{
		"db":       s.Store.Path(),
		"runs":     st.Runs,
		"readings": st.Readings,
		"findings": st.Findings,
		"letters":  st.Letters,
	}
	if st.HaveLastRun {
		out["last_delivered_run"] = st.LastRunAt.Format(time.RFC3339)
		out["hours_since"] = time.Since(st.LastRunAt).Hours()
	} else {
		// Absent, not zero. The same discipline as void detection: "never
		// delivered" and "delivered 0 hours ago" are different facts.
		out["last_delivered_run"] = nil
	}
	return out, nil
}

func (s *Server) apiRuns(r *http.Request) (any, error) {
	return s.Store.Runs(r.Context(), qint(r, "limit", 50), r.URL.Query().Get("trigger"))
}

func (s *Server) apiFindings(r *http.Request) (any, error) {
	q := r.URL.Query()
	return s.Store.Findings(r.Context(), qint(r, "limit", 100),
		q.Get("sensor"), q.Get("severity"))
}

func (s *Server) apiSensors(r *http.Request) (any, error) {
	return s.Store.Sensors(r.Context())
}

func (s *Server) apiProposals(r *http.Request) (any, error) {
	pending := r.URL.Query().Get("state") != "all"
	ps, err := s.Store.Proposals(r.Context(), pending, qint(r, "limit", 100))
	if err != nil {
		return nil, err
	}
	// Attach the hash the client must echo back. Computed from the SAME fields
	// the operator is about to read, so a tab left open overnight cannot
	// approve revised prose.
	out := make([]map[string]any, 0, len(ps))
	for _, p := range ps {
		out = append(out, map[string]any{
			"id": p.ID, "run_id": p.RunID, "kind": p.Kind, "action": p.Action,
			"params": p.Params, "rationale": p.Rationale,
			"created_at": p.CreatedAt, "expires_at": p.ExpiresAt,
			"decision": p.Decision, "sensor": p.Sensor, "severity": p.Severity,
			"rationale_hash": store.RationaleHash(p.Action, p.Params, p.Rationale),
		})
	}
	return out, nil
}

func (s *Server) apiSeries(r *http.Request) (any, error) {
	q := r.URL.Query()
	sensor, field := q.Get("sensor"), q.Get("field")
	if sensor == "" {
		return store.SeriesFields(), nil // discoverability without guessing
	}
	pts, err := s.Store.Series(r.Context(), sensor, field, qint(r, "days", 30))
	if err != nil {
		return nil, err
	}
	out := make([][2]any, 0, len(pts))
	for _, p := range pts {
		out = append(out, [2]any{p.At.Format(time.RFC3339), p.Value})
	}
	return map[string]any{"sensor": sensor, "field": field, "points": out}, nil
}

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
	return s.redirectBack(w, r, "/classic/approvals")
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
	return s.redirectBack(w, r, "/classic/approvals")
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
	return s.redirectBack(w, r, "/classic/findings")
}

// redirectBack returns to the page the form was on, so the operator keeps
// their place. Only same-site paths are honoured.
func (s *Server) redirectBack(w http.ResponseWriter, r *http.Request, def string) error {
	if isJSON(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		return json.NewEncoder(w).Encode(WriteResult{OK: true})
	}
	to := r.FormValue("back")
	if to == "" || !isLocalPath(to) {
		to = def
	}
	http.Redirect(w, r, to, http.StatusSeeOther)
	return nil
}

// isLocalPath rejects anything that could leave the site. A redirect target
// from a form field is caller-controlled, and "//evil.example" is a valid
// protocol-relative URL that most naive checks let through.
func isLocalPath(p string) bool {
	return len(p) > 0 && p[0] == '/' && (len(p) == 1 || p[1] != '/')
}

func itoa(i int64) string { return fmt.Sprintf("%d", i) }
