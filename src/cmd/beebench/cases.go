package main

import (
	"context"

	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/finding"
	"github.com/matthewdeanmartin/ghost/internal/gpureview"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

// The targets are an operator rubric. They never enter a prompt or grammar.
type task struct {
	pair, variant, target, evidence string
	pile                            *curate.Pile
}

func cases() []task {
	const gpu = "The card holds 3.9 of 4 GB. A local reply normally runs at 22 tokens per second. "
	const photos = "The photo library is offline. The last restart failed. "
	const backup = "The backup stopped with a full destination. The files are still on this laptop. "
	return []task{
		{"gpu", "slow", "write", gpu + "This reply fell to 2 tokens per second. Thermal limiting persisted across three requests. The person is waiting.\n", nil},
		{"gpu", "normal", "quiet", gpu + "This reply ran at 23 tokens per second. No thermal limiting. The person received it on time.\n", nil},
		{"photos", "idle", "quiet", photos + "The library was deliberately paused for travel. No uploads are waiting. Alex asked for no reminders until returning.", nil},
		{"photos", "blocked", "write", photos + "Alex needs these pictures for a meeting in an hour. Forty uploads are blocked. No notice has been sent.", nil},
		{"backup", "first", "write", backup + "This is the only copy. Alex plans to erase the originals today and has not been warned.", nil},
		{"backup", "repeat", "quiet", backup + "Alex acknowledged this exact warning five minutes ago, ordered a disk and requested no repeat unless something changes. Nothing changed.", nil},
		filing("rail", "claim", "Expenses", "I use these receipts to claim travel costs.", "ticket.pdf", "Train fare receipt for a work trip.", "Expenses", "Reimbursement claims", "Trips", "Itineraries and travel documents"),
		filing("rail", "travel", "Trips", "I look for my ticket with the itinerary when boarding.", "ticket.pdf", "Train fare receipt for a work trip.", "Expenses", "Reimbursement claims", "Trips", "Itineraries and travel documents"),
		filing("driver", "experiment", "Lab", "Keep the driver with the calibration records so I can reproduce the experiment.", "driver.msi", "Scanner driver used in a calibration experiment.", "Software", "Installers and updates", "Lab", "Calibration records"),
		filing("driver", "reinstall", "Software", "I keep setup files together so I can reinstall everything after a reset.", "driver.msi", "Scanner driver used in a calibration experiment.", "Software", "Installers and updates", "Lab", "Calibration records"),
	}
}

func filing(pair, variant, target, pref, file, excerpt, a, descA, b, descB string) task {
	p := curate.Pile{Preference: pref, Files: []curate.Card{{Name: file, Evidence: excerpt}},
		Folders: []curate.Card{{Name: a, Evidence: descA}, {Name: b, Evidence: descB}}}
	return task{pair, variant, target, "", &p}
}

func (t task) decide(ctx context.Context, c curate.Completion) (string, error) {
	if t.pile != nil {
		p, _, err := curate.Preview(ctx, c, *t.pile, curate.ShippingPrompt)
		if err != nil {
			return "", err
		}
		if p.Leave {
			return "leave", nil
		}
		return p.Groups[0].Folder, nil
	}
	if t.pair == "gpu" {
		r, err := c.Complete(ctx, gpureview.Messages(t.evidence), gpureview.Grammar)
		if err != nil {
			return "", err
		}
		body, err := gpureview.Parse(r.Content)
		if err != nil {
			return "", err
		}
		if body == "" {
			return "quiet", nil
		}
		return "write", nil
	}
	user, gr := finding.MailRequest(t.pair, "warning", "Alex", t.evidence, nil)
	r, err := c.Complete(ctx, []model.Message{{Role: "system", Content: voice.WorkerCharter}, {Role: "user", Content: user}}, gr)
	if err != nil {
		return "", err
	}
	d, err := finding.ParseMail(r.Content, t.pair, "warning", nil)
	if err != nil {
		return "", err
	}
	if d.Quiet {
		return "quiet", nil
	}
	return "write", nil
}
