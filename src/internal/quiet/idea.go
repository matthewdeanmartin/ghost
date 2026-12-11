package quiet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/matthewdeanmartin/ghost/internal/grammar"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

type IdeaText struct{ Title, Why, Cost string }

func (i IdeaText) Note() string {
	return "An idea of my own: " + i.Title + ". " + i.Why + " Cost: " + i.Cost
}

type IdeaJob struct {
	// ReplayTitleCheck reproduces the historical benchmark that rejected
	// titles consisting of program or host names, even for a useful new use.
	ReplayTitleCheck bool
	Seen             map[string]int
	NewHosts         []string
	LabDir           string
	Ask              func(context.Context, string, string, func(string) error) (model, byline string, err error)
	Declined         func(context.Context, string) (bool, error)
}

func (IdeaJob) Name() string                                { return "lab_idea" }
func (IdeaJob) Wakes() string                               { return "a day has passed" }
func (IdeaJob) Fresh(context.Context) (bool, string, error) { return true, "a day has passed", nil }

// The worker can suggest a worthwhile change and its tradeoffs or stay quiet.
const ideaSystem = voice.WorkerCharter + " A useful suggestion can help someone get more from the home lab."
const IdeaGrammarV1 = `root ::= "quiet" | "IDEA: " line "\nWHY: " line "\nCOST: " line
line ::= [^\r\n]+`

// Reserve space for the reason and cost. A title that consumes the entire
// generation budget cannot become a usable idea, however relevant it is.
const IdeaGrammar = `root ::= "null" | "{\"title\":" title ",\"why\":" why ",\"cost\":" cost "}"
title ::= "\"" char{1,64} "\""
why ::= "\"" char{1,120} "\""
cost ::= "\"" char{1,72} "\""` + "\n" + grammar.JSONChar

const ideaUser = `Programs running here this week:
%s

Recently visited websites:
%s

What is in the home-lab folder:
%s

Is there a worthwhile addition or a new use for something already here?
What would someone get out of it, and what would it take in disk space, memory or time?
If nothing stands out, quiet is welcome.`

var ideaLabel = regexp.MustCompile(`(?i)^[#>*_\s-]*(idea|why|cost)[*_\s]*:[*_\s]*(.*)$`)

func (j IdeaJob) Run(ctx context.Context) (Result, error) {
	var processes, folders []string
	for p := range j.Seen {
		processes = append(processes, p)
	}
	sort.Slice(processes, func(a, b int) bool {
		x, y := processes[a], processes[b]
		if j.Seen[x] == j.Seen[y] {
			return x < y
		}
		return j.Seen[x] > j.Seen[y]
	})
	processes = processes[:min(len(processes), 15)]
	hosts := j.NewHosts[:min(len(j.NewHosts), 15)]
	if j.LabDir != "" {
		dirs, err := os.ReadDir(j.LabDir)
		if err != nil {
			return Result{}, err
		}
		for _, e := range dirs {
			if e.IsDir() {
				folders = append(folders, e.Name())
				if len(folders) == 20 {
					break
				}
			}
		}
	}
	prompt := fmt.Sprintf(ideaUser, strings.Join(processes, "\n"), strings.Join(hosts, "\n"), strings.Join(folders, "\n"))
	res := Result{Job: j.Name()}
	var rejection error
	model, by, err := j.Ask(ctx, ideaSystem, prompt, func(raw string) error {
		rejection = nil
		if word := strings.TrimSpace(raw); word == "quiet" || word == "null" {
			return nil
		}
		var oldInputs []string
		if j.ReplayTitleCheck {
			oldInputs = append(append([]string(nil), processes...), hosts...)
		}
		idea, why := parseIdea(raw, oldInputs)
		if why == nil && j.Declined != nil {
			var declined bool
			declined, why = j.Declined(ctx, idea.Title)
			if declined && why == nil {
				why = errors.New("declined")
			}
		}
		if why != nil {
			rejection = why
			return why
		}
		res.Idea = &idea
		return nil
	})
	if rejection != nil {
		return res, rejection
	}
	if err != nil {
		return res, err
	}
	res.Model, res.Byline = model, by
	return res, nil
}
func parseIdea(raw string, inputs []string) (IdeaText, error) {
	var i IdeaText
	if strings.HasPrefix(strings.TrimSpace(raw), "{") {
		if err := json.Unmarshal([]byte(raw), &i); err != nil {
			return i, err
		}
		i.Title, i.Why, i.Cost = strings.TrimSpace(i.Title), strings.TrimSpace(i.Why), strings.TrimSpace(i.Cost)
		if strings.ContainsAny(i.Title+i.Why+i.Cost, "\r\n") {
			return i, errors.New("idea fields must each fit on one line")
		}
	} else {
		fields := map[string]string{}
		for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			m := ideaLabel.FindStringSubmatch(strings.TrimSpace(line))
			if m == nil {
				return IdeaText{}, errors.New("unexpected line")
			}
			label := strings.ToLower(m[1])
			if _, ok := fields[label]; ok {
				return IdeaText{}, errors.New("duplicate label")
			}
			fields[label] = strings.TrimSpace(m[2])
		}
		i = IdeaText{fields["idea"], fields["why"], fields["cost"]}
	}
	if i.Title == "" || i.Why == "" || i.Cost == "" {
		return i, errors.New("missing label")
	}
	if utf8.RuneCountInString(i.Title) > 80 || utf8.RuneCountInString(i.Why)+utf8.RuneCountInString(i.Cost) > 400 {
		return i, errors.New("too long")
	}
	if len(inputs) == 0 {
		return i, nil
	}
	rest := strings.ToLower(i.Title)
	// Match complete items, longest first (a process can itself contain spaces).
	names := append([]string(nil), inputs...)
	sort.SliceStable(names, func(a, b int) bool { return len(names[a]) > len(names[b]) })
	for rest != "" {
		rest = strings.TrimLeft(rest, " \t,;|/")
		if rest == "" {
			break
		}
		matched := false
		for _, n := range names {
			n = strings.ToLower(n)
			if n != "" && strings.HasPrefix(rest, n) {
				tail := rest[len(n):]
				if tail == "" || strings.ContainsAny(tail[:1], " \t,;|/") {
					rest = tail
					matched = true
					break
				}
			}
		}
		if !matched {
			return i, nil
		}
	}
	return i, errors.New("echoed inputs")
}
