// Package harnessbench measures decisions through the same task path as the operator CLI.
package harnessbench

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

//go:embed testdata/curation.json
var casesJSON []byte

//go:embed testdata/multiple-folders.json
var multipleJSON []byte

//go:embed testdata/alternate-layouts.json
var alternativesJSON []byte

type expectedGroup struct {
	Members     []string `json:"members"`
	Destination string   `json:"destination"`
}

type layout struct {
	Name   string          `json:"name"`
	Reason string          `json:"reason"`
	Groups []expectedGroup `json:"groups"`
}

type curationCase struct {
	ID   string      `json:"id"`
	Pile curate.Pile `json:"pile"`
	expectedGroup
	Groups        []expectedGroup `json:"groups,omitempty"`
	Layouts       []layout        `json:"layouts,omitempty"`
	suite, digest string
}

func (c curationCase) assess(p curate.Proposal) (verdict, matchedLayout string) {
	if len(c.Layouts) > 0 {
		for _, option := range c.Layouts {
			if matchGroups(option.Groups, p) == "pass" {
				return "pass", option.Name
			}
		}
		return "outside recorded layouts", ""
	}
	expected := c.Groups
	if len(expected) == 0 && c.Destination != "$leave" {
		expected = []expectedGroup{c.expectedGroup}
	}
	return matchGroups(expected, p), ""
}

func matchGroups(groups []expectedGroup, p curate.Proposal) string {
	if p.Leave && len(groups) == 0 && len(p.Groups) == 0 {
		return "pass"
	}
	if p.Leave {
		return "missed group"
	}
	if len(groups) == 0 {
		return "unwanted group"
	}
	expected := slices.Clone(groups)
	if len(p.Groups) != len(expected) {
		return "wrong groups"
	}
	for _, group := range p.Groups {
		var got []string
		for _, m := range group.Members {
			got = append(got, m.File)
		}
		slices.Sort(got)
		match := -1
		for i := range expected {
			want := slices.Clone(expected[i].Members)
			slices.Sort(want)
			if slices.Equal(want, got) {
				match = i
				break
			}
		}
		if match < 0 {
			return "wrong members"
		}
		destination := expected[match].Destination
		expected = slices.Delete(expected, match, match+1)
		if destination == "$new" {
			if group.Existing {
				return "wrong destination"
			}
			continue
		}
		if !group.Existing || group.Folder != destination {
			return "wrong destination"
		}
	}
	return "pass"
}

func loadCases() ([]curationCase, error) {
	var cases []curationCase
	for _, suite := range []struct {
		name string
		data []byte
	}{
		{"curation-v2", casesJSON}, {"curation-multiple-v1", multipleJSON},
		{"curation-layouts-v1", alternativesJSON},
	} {
		var batch []curationCase
		if err := json.Unmarshal(suite.data, &batch); err != nil {
			return nil, err
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(suite.data))
		for i := range batch {
			batch[i].suite, batch[i].digest = suite.name, digest
		}
		cases = append(cases, batch...)
	}
	return cases, nil
}

type Trial struct {
	Tone                              *Tone             `json:",omitempty"`
	Requests                          []curationRequest `json:",omitempty"`
	Suite, Case, Order, Prompt, Model string
	FixtureSHA256                     string
	Repeat                            int
	Calls                             int
	Temperature                       float64
	Verdict                           string
	MatchedLayout                     string `json:",omitempty"`
	Proposal                          curate.Proposal
	Raw                               string
	InputTokens, OutputTokens         int
	ElapsedMS                         int64
	Error                             string `json:",omitempty"`
}

type measuredClient struct {
	*model.Client
	tone     Tone
	calls    int
	err      error
	requests []curationRequest
}

type curationRequest struct {
	Messages  []model.Message
	Grammar   string
	MaxTokens int
	Raw       string
}

func (m *measuredClient) Complete(ctx context.Context, msgs []model.Message, grammar string) (model.Result, error) {
	m.calls++
	msgs = m.tone.messages(msgs)
	reply, err := m.Client.Complete(ctx, msgs, grammar)
	if m.tone.ID != "" {
		m.requests = append(m.requests, curationRequest{msgs, grammar, m.MaxTokens, reply.Content})
	}
	m.err = err
	return reply, err
}

type Counts struct {
	Passed, OutsideLayouts, Total int
}

func RunCuration(ctx context.Context, client *model.Client, begin func(context.Context) (string, func(), error), version, filter string, repeats int, w io.Writer, historical bool) (Counts, error) {
	var counts Counts
	if repeats < 1 || !curate.KnownPrompt(version) {
		return counts, errors.New("choose a positive repeat count and a supported prompt")
	}
	cases, err := loadCases()
	if err != nil {
		return counts, err
	}
	enc := json.NewEncoder(w)
	for _, c := range cases {
		if filter != "" && c.ID != filter {
			continue
		}
		for n := 1; n <= repeats; n++ {
			for _, tone := range ToneConditions(historical, n) {
				for _, order := range []string{"listed", "reversed"} {
					if ctx.Err() != nil {
						return counts, ctx.Err()
					}
					pile := c.Pile
					if order == "reversed" {
						pile.Files = slices.Clone(pile.Files)
						slices.Reverse(pile.Files)
						pile.Folders = slices.Clone(pile.Folders)
						slices.Reverse(pile.Folders)
					}
					loaded, release, err := begin(ctx)
					if err != nil {
						return counts, err
					}
					start := time.Now()
					meter := &measuredClient{Client: client, tone: tone}
					proposal, result, err := curate.Preview(ctx, meter, pile, version)
					release()
					trial := Trial{
						Suite: c.suite, FixtureSHA256: c.digest,
						Case: c.ID, Order: order, Prompt: version, Model: loaded, Repeat: n,
						Temperature: client.Temp, Calls: meter.calls, Raw: result.Content, Proposal: proposal,
						InputTokens: result.Usage.PromptTokens, OutputTokens: result.Usage.CompletionTokens,
						ElapsedMS: time.Since(start).Milliseconds(),
					}
					if tone.ID != "" {
						trial.Tone = &tone
						trial.Requests = meter.requests
					}
					switch {
					case errors.Is(err, model.ErrVoid):
						trial.Verdict = "void"
					case meter.err != nil:
						trial.Verdict = "unmeasured"
					case err != nil:
						trial.Verdict = "invalid proposal"
					default:
						trial.Verdict, trial.MatchedLayout = c.assess(proposal)
					}
					if err != nil {
						trial.Error = err.Error()
					}
					if err := enc.Encode(trial); err != nil {
						return counts, err
					}
					counts.Total++
					switch trial.Verdict {
					case "pass":
						counts.Passed++
					case "outside recorded layouts":
						counts.OutsideLayouts++
					}
				}
			}
		}
	}
	if counts.Total == 0 {
		return counts, fmt.Errorf("no curation case %q", filter)
	}
	return counts, nil
}
