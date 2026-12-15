package ghost

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/advisor"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type helpCall func(context.Context, string, advisor.Brief) (advisor.Opinion, error)

func (g *Ghost) helpFor(ctx context.Context, r sensor.Reading, day string) (advisor.Brief, helpCall) {
	if ctx.Err() != nil || !g.Cfg.Help.Enabled || !g.Scheduled || g.AllTiers || g.IsSimulated() || g.Cfg.Realm != config.RealmProd || g.Store == nil || g.currentRun == "" || !g.Cfg.HasModel() || g.speaking().ID != voice.V4.ID || advisor.Model(g.Cfg.Help.Model) == "" {
		return advisor.Brief{}, nil
	}
	b, ok := advisor.Preflight(r)
	if !ok || !g.Store.HelpAvailable(ctx, day) {
		return advisor.Brief{}, nil
	}
	if g.testHelp != nil {
		return b, g.testHelp
	}
	if !advisor.Ready() {
		return advisor.Brief{}, nil
	}
	return b, advisor.Ask
}

// In local-first mode a local decision wins, including silence. ask_help is a literal grammar
// branch without arguments. The provider never sees this conversation.
func (g *Ghost) reviewDecision(ctx context.Context, c *model.Client, r sensor.Reading, msgs []model.Message, grammar string, attempts int, parse func(string) (finding.Result, error)) (finding.Result, model.Usage, Byline, bool, error) {
	day := time.Now().Format(time.DateOnly)
	brief, call := g.helpFor(ctx, r, day)
	if call != nil && g.Cfg.Help.Mode == "hosted-first" {
		if decision, usage, ok := g.consult(ctx, r, day, "hosted-first review", brief, call); ok {
			return decision, usage, Byline{}, false, nil
		}
		if ctx.Err() != nil {
			return finding.Result{}, model.Usage{}, Byline{}, false, ctx.Err()
		}
		// A failed or contested reservation falls back locally without another offer.
		call = nil
	}
	localMsgs, gr := msgs, grammar
	if call != nil {
		localMsgs = append([]model.Message(nil), msgs...)
		localMsgs[1].Content += "\nIf you would like a second opinion on urgency, you can reply ask_help. A second reviewer receives only predefined observations."
		root, rest, _ := strings.Cut(gr, "\n")
		gr = root + ` | "ask_help"` + "\n" + rest
	}
	var result finding.Result
	accept := func(raw string) error {
		var e error
		result, e = parse(raw)
		return e
	}
	requested := false
	res, by, err := g.reviewBeforeMail(ctx, c, r.Sensor, localMsgs, gr, attempts, func(raw string) error {
		if call != nil && strings.TrimSpace(raw) == "ask_help" {
			requested = true
			return nil
		}
		return accept(raw)
	})
	if requested && ctx.Err() != nil {
		return finding.Result{}, res.Usage, by, false, ctx.Err()
	}
	if call == nil || (!requested && err == nil) || ctx.Err() != nil || by.Attempt == 0 {
		return result, res.Usage, by, errors.Is(err, model.ErrVoid), err
	}
	trigger := "local failure"
	if requested {
		trigger = "local request"
	}
	if decision, usage, ok := g.consult(ctx, r, day, trigger, brief, call); ok {
		return decision, usage, Byline{}, false, nil
	}

	if requested {
		// Preserve the original local path when the daily budget is exhausted,
		// the provider abstains or credentials fail. No second offer or tool loop.
		res, by, err = g.completeWakingWith(ctx, c, r.Sensor, msgs, grammar, attempts, accept)
	}
	return result, res.Usage, by, errors.Is(err, model.ErrVoid), err
}

func (g *Ghost) consult(ctx context.Context, r sensor.Reading, day, trigger string, brief advisor.Brief, call helpCall) (finding.Result, model.Usage, bool) {
	if g.testHelp == nil {
		mode, provider, err := g.Store.CloudPolicy(ctx)
		if err != nil || (mode != "" && (mode != g.Cfg.Help.Mode || provider != g.Cfg.Help.Model)) {
			return finding.Result{}, model.Usage{}, false
		}
	}
	name := g.Cfg.Help.Model
	if g.Cfg.Help.Mode == "cloud" {
		name = advisor.Escalation(name)
	}
	reason := fmt.Sprintf("%s %s, %s", r.Sensor, advisor.Model(name), trigger)
	id, e := g.Store.ReserveHelp(ctx, g.currentRun, day, reason)
	if e == nil && id != 0 {
		advice, problem := call(ctx, name, brief)
		state := "failed"
		var cost *float64
		if problem == nil || advice.Priced {
			cost = &advice.Cost
		}
		if problem == nil {
			reason += fmt.Sprintf(", %s, %d in, %d out, $%.9f", advice.Priority, advice.Input, advice.Output, advice.Cost)
			if advice.Priority == "routine" || advice.Priority == "prompt" {
				state = "done"
			}
		} else {
			reason += ", unavailable"
		}
		if e := g.Store.FinishHelp(context.WithoutCancel(ctx), id, state, reason, cost); e != nil {
			g.logf("could not record help outcome")
		}
		if state == "done" {
			body, quiet := brief.Render(advice.Priority)
			// The finding is Go-rendered. Attribute the priority decision explicitly.
			return finding.Result{Sensor: r.Sensor, Severity: r.Severity, Quiet: quiet, Body: body, Because: "Priority reviewed by " + advisor.Model(name) + " (" + trigger + ")."}, model.Usage{PromptTokens: advice.Input, CompletionTokens: advice.Output}, true
		}
	}
	return finding.Result{}, model.Usage{}, false
}
