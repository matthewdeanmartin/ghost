package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// ErrStaleRationale means the operator approved something other than what is
// now on screen.
var ErrStaleRationale = errors.New("rationale changed since it was displayed")

// ErrExpired means the proposal is too old to act on.
var ErrExpired = errors.New("proposal has expired")

// Proposal is something the ghost suggests doing.
type Proposal struct {
	ID         int64
	RunID      string
	FindingID  int64
	Kind       string // ghost_action | operator_action | threshold_change
	Action     string // an ALLOWLISTED IDENTIFIER, never a command string
	Params     string // JSON
	Rationale  string // the model's prose. DISPLAY ONLY.
	CreatedAt  string
	ExpiresAt  string
	Decision   string // latest decision, or "" if undecided
	DecidedAt  string
	DecidedBy  string
	Note       string
	Sensor     string
	Severity   string
	FindingTxt string
	// DoneAt and DoneNote: the ghost carried it out, or refused at execution.
	DoneAt   string
	DoneNote string
}

// RationaleHash is what the approve button carries back.
//
// WHY A HASH AND NOT JUST AN ID. The operator reads a rationale on screen and
// clicks approve. If the proposal's text could change between render and click
// -- a later run revising it, a replayed form, a stale tab left open overnight
// -- the approval would attach to prose the operator never read. That is the
// difference between an audit trail and a plausible story about one.
//
// So the decision carries a hash of exactly what was displayed, and a mismatch
// is a 409: re-read and decide again. The hash covers the action and params
// too, because approving "empty the recycle bin" must not become approval of
// "empty the recycle bin on E:".
func RationaleHash(action, params, rationale string) string {
	h := sha256.New()
	// Length-prefixed, so ("ab","c") and ("a","bc") cannot collide. Cheap, and
	// the alternative is a hash whose inputs are ambiguous.
	for _, s := range []string{action, params, rationale} {
		fmt.Fprintf(h, "%d:%s", len(s), s)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (s *Store) InsertProposal(ctx context.Context, p Proposal) (int64, error) {
	// NULL, not 0, when there is no finding.
	//
	// finding_id is a foreign key, so 0 fails the constraint -- and a proposal
	// with no finding behind it is legitimate: S7's calm-day suggestions
	// ("nothing is wrong, here is something the lab could do") arise from no
	// finding at all. Writing 0 would have made that whole category
	// uninsertable, found by a test that passed no finding.
	var fid any
	if p.FindingID > 0 {
		fid = p.FindingID
	}
	var exp any
	if p.ExpiresAt != "" {
		exp = p.ExpiresAt
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO proposal (run_id, finding_id, kind, action, params, rationale,
		                       created_at, expires_at)
		 VALUES (?,?,?,?,?,?,?,?)`,
		p.RunID, fid, p.Kind, p.Action, p.Params, p.Rationale,
		nowUTC(), exp)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Shared with the atomic insert so the model and operator see the same queue.
const blockingServiceRequest = ` FROM proposal p LEFT JOIN approval a ON a.id = (
		  SELECT id FROM approval WHERE proposal_id=p.id ORDER BY decided_at DESC,id DESC LIMIT 1)
		 WHERE p.action=? AND (
		  (COALESCE(a.decision,'') IN ('','deferred') AND COALESCE(julianday(p.expires_at),1e9)>=julianday(?))
		  OR (a.decision='approved' AND p.done_at IS NULL)
		  OR (?=0 AND a.decision='rejected' AND julianday(a.decided_at)>julianday(?)))`

func (s *Store) ServiceRequestState(ctx context.Context, action string, human bool) (string, error) {
	now := time.Now().UTC()
	var state string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(a.decision,'pending')`+blockingServiceRequest+` ORDER BY p.id DESC LIMIT 1`,
		action, now.Format(time.RFC3339), boolInt(human), now.Add(-7*24*time.Hour).Format(time.RFC3339)).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	switch state {
	case "approved":
		return "Approved and waiting for a waking to recheck the repair.", nil
	case "rejected":
		return "Recently rejected. Background requests pause for a week.", nil
	case "deferred":
		return "The operator deferred this request.", nil
	default:
		return "Already waiting for approval.", nil
	}
}

// RequestService uses one SQLite write so concurrent requests from the site
// and a waking share a single pending approval. An explicit human request
// may revisit a recent rejection; background suggestions respect it for a week.
func (s *Store) RequestService(ctx context.Context, run string, finding int64, action, rationale string, human bool) (bool, error) {
	now := time.Now().UTC()
	result, err := s.db.ExecContext(ctx, `INSERT INTO proposal
		(run_id,finding_id,kind,action,params,rationale,created_at,expires_at)
		SELECT ?,NULLIF(?,0),'ghost_action',?,'{}',?,?,?
		WHERE NOT EXISTS (
		 SELECT 1`+blockingServiceRequest+`
		)`, run, finding, action, rationale, now.Format(time.RFC3339), now.Add(48*time.Hour).Format(time.RFC3339),
		action, now.Format(time.RFC3339), boolInt(human), now.Add(-7*24*time.Hour).Format(time.RFC3339))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

// Proposals lists proposals, optionally only those awaiting a decision.
func (s *Store) Proposals(ctx context.Context, pendingOnly bool, limit int) ([]Proposal, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	return s.proposals(ctx, pendingOnly, limit, "")
}

// HasPendingProposalForRun decides whether this run's letter needs a link to approvals.
func (s *Store) HasPendingProposalForRun(ctx context.Context, run string) (bool, error) {
	var pending bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM proposal p
		WHERE p.run_id=? AND p.done_at IS NULL AND (p.expires_at IS NULL OR p.expires_at>?)
		AND COALESCE((SELECT decision FROM approval WHERE proposal_id=p.id ORDER BY decided_at DESC,id DESC LIMIT 1),'') IN ('','deferred'))`, run, nowUTC()).Scan(&pending)
	return pending, err
}

// ServiceProposals includes older approvals even when other actions filled the UI page.
func (s *Store) ServiceProposals(ctx context.Context, action string) ([]Proposal, error) {
	return s.proposals(ctx, false, -1, action)
}

func (s *Store) proposals(ctx context.Context, pendingOnly bool, limit int, action string) ([]Proposal, error) {
	rows, err := s.db.QueryContext(ctx, `
	  SELECT p.id, p.run_id, COALESCE(p.finding_id,0), p.kind, p.action, p.params,
	         p.rationale, p.created_at, COALESCE(p.expires_at,''),
	         COALESCE(a.decision,''), COALESCE(a.decided_at,''), COALESCE(a.note,''), COALESCE(a.decided_by,''),
	         COALESCE(f.sensor,''), COALESCE(f.severity,''), COALESCE(f.body,''),
	         COALESCE(p.done_at,''), COALESCE(p.done_note,'')
	    FROM proposal p
	    LEFT JOIN finding f ON f.id = p.finding_id
	    LEFT JOIN approval a ON a.id = (
	          SELECT id FROM approval WHERE proposal_id = p.id
	           ORDER BY decided_at DESC, id DESC LIMIT 1)
	   WHERE (? = 0 OR a.decision IS NULL OR a.decision = 'deferred')
	   AND (? = '' OR p.action = ?)
 ORDER BY p.id DESC
 LIMIT ?`, boolInt(pendingOnly), action, action, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Proposal
	for rows.Next() {
		var p Proposal
		if err := rows.Scan(&p.ID, &p.RunID, &p.FindingID, &p.Kind, &p.Action, &p.Params,
			&p.Rationale, &p.CreatedAt, &p.ExpiresAt, &p.Decision, &p.DecidedAt, &p.Note, &p.DecidedBy,
			&p.Sensor, &p.Severity, &p.FindingTxt, &p.DoneAt, &p.DoneNote); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Proposal(ctx context.Context, id int64) (Proposal, error) {
	ps, err := s.Proposals(ctx, false, 500)
	if err != nil {
		return Proposal{}, err
	}
	for _, p := range ps {
		if p.ID == id {
			return p, nil
		}
	}
	return Proposal{}, fmt.Errorf("no proposal %d", id)
}

// Decide records the operator's decision. THE ONLY WRITE the admin site makes
// to the approval chain, besides a label.
//
// Append-only: a change of mind inserts another row. The history of decisions
// is itself worth keeping, and an UPDATE would destroy it.
func (s *Store) Decide(ctx context.Context, id int64, decision, note, gotHash string) error {
	return s.decide(ctx, id, decision, note, gotHash, "operator")
}
func (s *Store) ApproveRecovery(ctx context.Context, id int64, note, hash string) error {
	return s.decide(ctx, id, "approved", note, hash, "go")
}
func (s *Store) decide(ctx context.Context, id int64, decision, note, gotHash, actor string) error {
	switch decision {
	case "approved", "rejected", "deferred":
	default:
		return fmt.Errorf("decision must be approved, rejected or deferred, not %q", decision)
	}
	var action, params, rationale, expires string
	err := s.db.QueryRowContext(ctx,
		`SELECT action, params, rationale, COALESCE(expires_at,'') FROM proposal WHERE id = ?`,
		id).Scan(&action, &params, &rationale, &expires)
	if err != nil {
		return err
	}
	// Check the hash BEFORE anything else: if the operator did not approve what
	// is in the database, nothing else about the request matters.
	if want := RationaleHash(action, params, rationale); want != gotHash {
		return fmt.Errorf("%w (displayed %s..., stored %s...)",
			ErrStaleRationale, safePrefix(gotHash), safePrefix(want))
	}
	// An expired proposal may still be REJECTED or DEFERRED -- saying no to
	// something stale is always valid, and recording the no is useful. Only
	// approval is refused, because approval is what leads to execution.
	if decision == "approved" && expires != "" {
		if t, perr := time.Parse(timeFmt, expires); perr == nil && time.Now().UTC().After(t) {
			return fmt.Errorf("%w (expired %s)", ErrExpired, expires)
		}
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO approval (proposal_id, decision, note, decided_at, decided_by)
		 VALUES (?,?,?,?,?)`,
		id, decision, note, nowUTC(), actor)
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func safePrefix(s string) string {
	if len(s) > 8 {
		return s[:8]
	}
	return s
}

// InsertInferredLabel records a label DERIVED from an approval decision.
//
// Kept separate from InsertLabel so the two can never be pooled: an explicit
// thumb up/down is the operator answering "was this worth sending?", while this
// is a guess from a different question ("should we do the proposed action?").
// They usually agree. When they disagree, the explicit one is right, and a
// statistic that averaged them would be quietly wrong.
func (s *Store) InsertInferredLabel(ctx context.Context, findingID int64, mattered bool, note string) error {
	m := 0
	if mattered {
		m = 1
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO label (finding_id, run_id, mattered, note, labelled_at, labelled_by)
		 SELECT ?, run_id, ?, ?, ?, 'inferred' FROM finding WHERE id = ?`,
		findingID, m, note, nowUTC(), findingID)
	return err
}

// ApprovedToDo returns proposals for one action whose latest decision is
// approval and which have not been carried out. Expiry is NOT checked here:
// the caller refuses an expired one and says so, so it is not silently left.
func (s *Store) ApprovedToDo(ctx context.Context, action string) ([]Proposal, error) {
	ps, err := s.ServiceProposals(ctx, action)
	if err != nil {
		return nil, err
	}
	var out []Proposal
	for i := len(ps) - 1; i >= 0; i-- { // oldest first: amendments apply in order
		if p := ps[i]; p.Decision == "approved" && p.DoneAt == "" {
			out = append(out, p)
		}
	}
	return out, nil
}

// MarkProposalDone records that an approved proposal was carried out, or
// refused at execution time; note says which and why. Once only.
func (s *Store) MarkProposalDone(ctx context.Context, id int64, note string) error {
	return s.MarkProposalDoneAt(ctx, id, note, time.Now())
}

// MarkProposalDoneAt is MarkProposalDone at a given time: for tests of what
// follows an action, and for nothing that invents history.
func (s *Store) MarkProposalDoneAt(ctx context.Context, id int64, note string, at time.Time) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE proposal SET done_at = ?, done_note = ? WHERE id = ? AND done_at IS NULL`, at.UTC().Format(timeFmt), note, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("proposal %d: already done or missing", id)
	}
	return nil
}
