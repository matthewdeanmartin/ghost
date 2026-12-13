// Package quiet holds the ghost's quiet-time jobs.
//
// WHY THESE EXIST. A watchdog that only reports faults is silent on a healthy
// machine, which is most days -- and a 2B model fed the same disk percentages
// every six hours will produce the same sentence forever. In the operator's
// words, it is "circling the toilet bowl of looking at its own weight over and
// over." Quiet-time jobs are what the ghost does with a calm day: useful work
// that needs new input rather than a fault.
//
// THE TRIGGER IS NEW DATA, NOT A SCHEDULE.
//
// A job keyed to a clock runs when there is nothing to do and produces filler.
// Each job here declares what new data wakes it -- new browsing history, new
// files in Downloads, new images -- and does not run otherwise. That is also
// why these can be expensive: they fire rarely, and on a calm day the only
// cost is electricity.
//
// NOTHING HERE MAY DELETE. This is the operator's constraint and it is
// structural, not a matter of care: quiet_nodelete_test.go fails the build if
// any file in this package references a removal or truncation call. A job that
// wants to reorganise files emits a PROPOSAL and waits for approval through
// the same path as any other action, so a bad idea costs a click to decline
// rather than a restore from backup.
//
// MOVES ARE PROPOSED, NOT PERFORMED. Sorting Downloads topically means moving
// files, and a wrong move is a lost file even without a delete. So a curation
// job produces a manifest the operator approves, and the manifest records the
// original path of every file so that any move can be undone exactly.
package quiet

import (
	"context"
	"fmt"
	"time"
)

// Job is one quiet-time task.
type Job interface {
	Name() string
	// Wakes describes the new data that makes this job worth running, in a
	// sentence the operator can check. A job that cannot say what wakes it is
	// a job that runs on a timer, which is the failure mode this avoids.
	Wakes() string
	// Fresh reports whether that new data is present. It must be cheap: it is
	// consulted on every calm run, and a job whose freshness check costs more
	// than the job itself has the economics backwards.
	Fresh(ctx context.Context) (bool, string, error)
	// Run does the work. It returns proposals for anything that would touch
	// the filesystem, and notes for anything that is purely advisory.
	Run(ctx context.Context) (Result, error)
}

// Move is a single proposed file move, with enough information to reverse it.
//
// From is recorded even though To is where the file will be, because the whole
// value of a proposal over an action is that it can be undone; a move whose
// origin was not written down is a delete with extra steps.
type Move struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Reason string `json:"reason"`
}

// Result is what a job produces.
type Result struct {
	CandidateID   string
	Idea          *IdeaText
	Model, Byline string
	Job           string `json:"job"`
	// Notes are advisory text for the letter. Nothing acts on them.
	Notes []string `json:"notes,omitempty"`
	// Moves require approval before anything happens. An empty slice means
	// the job found nothing worth reorganising, which is a valid outcome and
	// must not be padded.
	Moves []Move `json:"moves,omitempty"`
	// Why is the job's own account of its reasoning, one or two sentences.
	// Required: a suggestion whose basis is not stated cannot be judged.
	Why string `json:"why"`
	// Ran records how long it took, because these jobs are allowed to be
	// expensive and that permission should be measured rather than assumed.
	Ran time.Duration `json:"ran"`
}

// Registry is the set of jobs the ghost may run on a calm day.
type Registry struct {
	jobs []Job
	// MaxPerRun caps how many jobs fire on one calm run.
	//
	// Not for compute -- the operator is explicit that "the tokens only cost
	// electricity" -- but for the letter. Three suggestions in one message
	// get read; eight get skimmed, which wastes the work rather than saving
	// it. The constraint is the reader's attention, which is the one resource
	// here that is genuinely scarce.
	MaxPerRun int
}

func NewRegistry(jobs ...Job) *Registry {
	return &Registry{jobs: jobs, MaxPerRun: 2}
}

func (r *Registry) Jobs() []Job { return r.jobs }

// Due returns the jobs whose input has new data, capped at MaxPerRun.
//
// A job that errors during its freshness check is SKIPPED, not failed: a
// quiet-time job is a bonus, and a broken one must never turn a calm run into
// a reported problem. The error is returned for the log and nothing else.
func (r *Registry) Due(ctx context.Context) ([]Job, []string) {
	return r.DueWhen(ctx, nil)
}

// DueWhen applies scheduling policy before freshness and the per-letter job cap.
func (r *Registry) DueWhen(ctx context.Context, skip func(Job) string) ([]Job, []string) {
	var log []string
	due := r.Select(ctx, skip, func(j Job, due bool, reason string) { log = append(log, j.Name()+": "+reason) })
	return due, log
}

// Select exposes decisions before they are formatted for the human log.
func (r *Registry) Select(ctx context.Context, skip func(Job) string, record func(Job, bool, string)) []Job {
	var due []Job
	cap := r.MaxPerRun
	if cap <= 0 {
		cap = 2
	}
	for _, j := range r.jobs {
		if skip != nil {
			if why := skip(j); why != "" {
				record(j, false, why)
				continue
			}
		}
		if len(due) >= cap {
			record(j, false, fmt.Sprintf("skipped, %d-job limit reached", cap))
			continue
		}
		fresh, why, err := j.Fresh(ctx)
		switch {
		case err != nil:
			record(j, false, "freshness check failed")
		case !fresh:
			record(j, false, fmt.Sprintf("nothing new (%s)", why))
		default:
			record(j, true, fmt.Sprintf("DUE (%s)", why))
			due = append(due, j)
		}
	}
	return due
}
