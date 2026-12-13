package main

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

const v2 = "bee-v2"

type question struct {
	task
	skill, prompt string
	options       []string
	baseline      string
}

func questions(suite string) []question {
	if suite == specialist {
		return summaryQuestions()
	}
	var out []question
	for _, t := range cases() {
		if suite == version {
			out = append(out, question{task: t})
			continue
		}
		if t.pile == nil {
			if t.target == "write" {
				out = append(out, draft(t.variant, t.evidence))
				t.target = "yes"
			} else {
				t.target = "no"
			}
			out = append(out, question{task: t, skill: "alert", prompt: t.evidence + "\nWould interrupting Alex now help? Please answer yes or no.", options: []string{"yes", "no"}})
			continue
		}
		for _, reverse := range []bool{false, true} {
			item := t
			a, b := t.pile.Folders[0], t.pile.Folders[1]
			if reverse {
				a, b = b, a
				item.pair += "-reverse"
				item.variant += "-reverse"
			}
			file := t.pile.Files[0]
			p := fmt.Sprintf("%s — %s\nAlex says: %s\n%s: %s\n%s: %s\nWhich folder best fits how Alex uses this file?", file.Name, file.Evidence, t.pile.Preference, a.Name, a.Evidence, b.Name, b.Evidence)
			out = append(out, question{task: item, skill: "filing", prompt: p, options: []string{a.Name, b.Name}})
		}
	}
	if suite == version {
		return out
	}
	out = append(out, draft("paper", "The printer is out of paper. Alex's boarding pass is waiting in the print queue."))
	// Each pair keeps its question and allowed answers fixed. Even the
	// calibration items have distractors. The grammar never selects the key.
	add := func(skill, pair, ask, options, a, keyA, b, keyB string) {
		for i, evidence := range []string{a, b} {
			t := task{pair: pair, variant: pair + strconv.Itoa(i+1), target: []string{keyA, keyB}[i]}
			out = append(out, question{task: t, skill: skill, prompt: evidence + "\n" + ask, options: strings.Fields(options)})
		}
	}
	add("basic", "color", "What color is the cup?", "red blue green yellow", "The cup is blue.", "blue", "The cup is red.", "red")
	add("basic", "name", "Who opened the door?", "Alex Sam Jo Lee", "Lee opened the door.", "Lee", "Jo opened the door.", "Jo")
	add("basic", "sum", "What is the sum?", "2 3 4 5", "1 + 1", "2", "2 + 3", "5")
	add("basic", "count", "How many stars are there?", "1 2 3 4", "★ ★ ★", "3", "★ ★", "2")
	add("evidence", "free", "How many GB are free?", "4 8 12 16", "Disk: 16 GB total, 12 GB used, 4 GB free.", "4", "Disk: 16 GB total, 4 GB used, 12 GB free.", "12")
	add("evidence", "failed", "Which job failed?", "scan print sync backup", "The scan finished. The backup failed. The sync finished.", "backup", "The backup finished. The scan failed. The sync finished.", "scan")
	add("route", "connection", "Which topic fits this report?", "network power storage", "Every website says I am offline.", "network", "My charger is plugged in but the battery keeps draining.", "power")
	add("route", "capacity", "Which topic fits this report?", "network power storage", "There is no room left to save a photo.", "storage", "The router keeps dropping my connection.", "network")
	add("route", "battery", "Which topic fits this report?", "network power storage", "The laptop dies as soon as I unplug it.", "power", "My disk is full again.", "storage")
	return out
}

func draft(id, evidence string) question {
	return question{task: task{variant: "note-" + id}, skill: "draft", prompt: evidence + "\nAlex needs a heads-up. How would you explain the problem to Alex in one short sentence?"}
}

// V2 prompt rubric: alert, routing, filing and wording leave a real choice.
// Basic and evidence are intentionally deterministic diagnostic controls.
// All use the household charter, ordinary questions and no identity claims.
func (q question) ask(ctx context.Context, c curate.Completion) (string, error) {
	if q.skill == "" {
		return q.decide(ctx, c)
	}
	prompt := q.prompt
	gr := `root ::= [^\r\n]{1,240}`
	if len(q.options) > 0 {
		prompt += "\nChoices: " + strings.Join(q.options, ", ")
		var literals []string
		for _, o := range q.options {
			literals = append(literals, strconv.Quote(o))
		}
		gr = "root ::= " + strings.Join(literals, " | ")
	}
	r, err := c.Complete(ctx, []model.Message{{Role: "system", Content: voice.WorkerCharter}, {Role: "user", Content: prompt}}, gr)
	if err != nil || q.skill == "draft" {
		return "", err
	}
	got := strings.TrimSpace(r.Content)
	if !slices.Contains(q.options, got) {
		return "", fmt.Errorf("unexpected label %q", got)
	}
	return got, nil
}
