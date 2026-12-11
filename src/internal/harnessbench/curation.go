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

type expectedGroup struct {
	Members     []string `json:"members"`
	Destination string   `json:"destination"`
}

type curationCase struct {
	ID   string      `json:"id"`
	Pile curate.Pile `json:"pile"`
	expectedGroup
	Groups        []expectedGroup `json:"groups,omitempty"`
	suite, digest string
}

func (c curationCase) grade(p curate.Proposal) string {
	if p.Leave && c.Destination == "$leave" {
		return "pass"
	}
	if p.Leave {
		return "missed group"
	}
	if c.Destination == "$leave" {
		return "unwanted group"
	}
	expected := slices.Clone(c.Groups)
	if len(expected) == 0 {
		expected = []expectedGroup{c.expectedGroup}
	}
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
	Suite, Case, Order, Prompt, Model string
	FixtureSHA256                     string
	Repeat                            int
	Calls                             int
	Temperature                       float64
	Verdict                           string
	Proposal                          curate.Proposal
	Raw                               string
	InputTokens, OutputTokens         int
	ElapsedMS                         int64
	Error                             string `json:",omitempty"`
}

type measuredClient struct {
	*model.Client
	calls int
	err   error
}

func (m *measuredClient) Complete(ctx context.Context, msgs []model.Message, grammar string) (model.Result, error) {
	m.calls++
	reply, err := m.Client.Complete(ctx, msgs, grammar)
	m.err = err
	return reply, err
}

func RunCuration(ctx context.Context, client *model.Client, begin func(context.Context) (string, func(), error), version, filter string, repeats int, w io.Writer) (passed, total int, err error) {
	if repeats < 1 || !curate.KnownPrompt(version) {
		return 0, 0, errors.New("choose a positive repeat count and a supported prompt")
	}
	cases, err := loadCases()
	if err != nil {
		return 0, 0, err
	}
	enc := json.NewEncoder(w)
	for _, c := range cases {
		if filter != "" && c.ID != filter {
			continue
		}
		for n := 1; n <= repeats; n++ {
			for _, order := range []string{"listed", "reversed"} {
				if ctx.Err() != nil {
					return passed, total, ctx.Err()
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
					return passed, total, err
				}
				start := time.Now()
				meter := &measuredClient{Client: client}
				proposal, result, err := curate.Preview(ctx, meter, pile, version)
				release()
				trial := Trial{
					Suite: c.suite, FixtureSHA256: c.digest,
					Case: c.ID, Order: order, Prompt: version, Model: loaded, Repeat: n,
					Temperature: client.Temp, Calls: meter.calls, Raw: result.Content, Proposal: proposal,
					InputTokens: result.Usage.PromptTokens, OutputTokens: result.Usage.CompletionTokens,
					ElapsedMS: time.Since(start).Milliseconds(),
				}
				switch {
				case errors.Is(err, model.ErrVoid):
					trial.Verdict = "void"
				case meter.err != nil:
					trial.Verdict = "unmeasured"
				case err != nil:
					trial.Verdict = "invalid proposal"
				default:
					trial.Verdict = c.grade(proposal)
				}
				if err != nil {
					trial.Error = err.Error()
				}
				if err := enc.Encode(trial); err != nil {
					return passed, total, err
				}
				total++
				if trial.Verdict == "pass" {
					passed++
				}
			}
		}
	}
	if total == 0 {
		return 0, 0, fmt.Errorf("no curation case %q", filter)
	}
	return passed, total, nil
}
