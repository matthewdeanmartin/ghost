package harnessbench

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/curate"
	"github.com/matthewdeanmartin/ghost/internal/model"
)

func (c curationCase) grade(p curate.Proposal) string {
	verdict, _ := c.assess(p)
	return verdict
}

func TestCurationWorkloadThroughChatEndpoint(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Grammar  string
			Messages []model.Message
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			return
		}
		calls++
		if r.URL.Path != "/v1/chat/completions" || !strings.HasPrefix(request.Grammar, "root ::=") ||
			strings.Contains(request.Messages[1].Content, "$leave") {
			t.Error("wrong endpoint, missing grammar, or grading key exposed")
		}
		names := []string{"order.pdf", "image.png", "report.pdf", "diagram.png"}
		if strings.Index(request.Grammar, "diagram.png") < strings.Index(request.Grammar, "order.pdf") {
			names = []string{"diagram.png", "report.pdf", "image.png", "order.pdf"}
		}
		var rows []string
		for _, name := range names {
			rows = append(rows, name+": leave here")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": model.Message{Content: strings.Join(rows, "\n")}}}})
	}))
	defer s.Close()
	client := model.New(s.URL, "fictional-model", 256, 0, time.Second)
	var log bytes.Buffer
	var releases int
	begin := func(context.Context) (string, func(), error) {
		return "fictional-model", func() { releases++ }, nil
	}
	counts, err := RunCuration(context.Background(), client, begin, "batch", "no-connection", 2, &log, true)
	if err != nil || counts != (Counts{Passed: 4, Total: 4}) || calls != 4 || releases != 4 {
		t.Fatalf("%+v calls=%d err=%v\n%s", counts, calls, err, &log)
	}
	for _, line := range strings.Split(strings.TrimSpace(log.String()), "\n") {
		var trial Trial
		if err := json.Unmarshal([]byte(line), &trial); err != nil || trial.Calls != 1 || trial.Raw == "" {
			t.Fatal(line)
		}
	}
}

func TestFixtureKeysAndGrading(t *testing.T) {
	var cases []curationCase
	if err := json.Unmarshal(casesJSON, &cases); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if seen[c.ID] || c.ID == "" {
			t.Fatalf("duplicate or empty case %q", c.ID)
		}
		seen[c.ID] = true
		if err := c.Pile.Validate(); err != nil {
			t.Fatal(c.ID, err)
		}
		p := curate.Proposal{Leave: c.Destination == "$leave"}
		if !p.Leave {
			g := curate.Group{Folder: c.Destination, Existing: c.Destination != "$new"}
			for _, f := range c.Pile.Files {
				if slices.Contains(c.Members, f.Name) {
					g.Members = append(g.Members, curate.Member{File: f.Name})
				}
			}
			p.Groups = []curate.Group{g}
			if c.grade(curate.Proposal{Leave: true}) == "pass" {
				t.Fatal("missed group passed", c.ID)
			}
		}
		if c.grade(p) != "pass" {
			t.Fatal("inconsistent key", c.ID)
		}
	}
}

func TestInstallerPairChangesOnlyOwnerPreference(t *testing.T) {
	var cases []curationCase
	if err := json.Unmarshal(casesJSON, &cases); err != nil {
		t.Fatal(err)
	}
	index := map[string]curationCase{}
	for _, c := range cases {
		index[c.ID] = c
	}
	a, b := index["msi-project"], index["msi-library"]
	if a.Destination == b.Destination || a.Pile.Preference == b.Pile.Preference ||
		!slices.Equal(a.Pile.Files, b.Pile.Files) || !slices.Equal(a.Pile.Folders, b.Pile.Folders) {
		t.Fatal("the installer pair must isolate the effect of the owner's preference")
	}
	p := curate.Proposal{Groups: []curate.Group{{Folder: b.Destination, Existing: true, Members: []curate.Member{{File: "setup.msi"}}}}}
	if a.grade(p) != "wrong destination" || b.grade(p) != "pass" {
		t.Fatal("fixed installer destination passed both cases")
	}
	p.Groups[0].Members = append(p.Groups[0].Members, curate.Member{File: "notes.txt"})
	if b.grade(p) != "wrong members" {
		t.Fatal("allowed an unrelated file")
	}
}

func TestMultipleFoldersScoreIndependentlyOfGroupOrder(t *testing.T) {
	cases, err := loadCases()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if c.ID != "two-projects" {
			continue
		}
		p := curate.Proposal{}
		for _, key := range c.Groups {
			g := curate.Group{Folder: key.Destination, Existing: true}
			for _, f := range key.Members {
				g.Members = append(g.Members, curate.Member{File: f})
			}
			p.Groups = append(p.Groups, g)
		}
		slices.Reverse(p.Groups)
		if c.grade(p) != "pass" {
			t.Fatal("order changed grade")
		}
		p.Groups[1] = p.Groups[0]
		if c.grade(p) == "pass" {
			t.Fatal("same group satisfied both keys")
		}
		return
	}
	t.Fatal("missing multi-folder fixture")
}

func TestCompetingLayouts(t *testing.T) {
	var cases []curationCase
	if err := json.Unmarshal(alternativesJSON, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			if err := c.Pile.Validate(); err != nil {
				t.Fatal(err)
			}
			seen := map[string]bool{}
			if len(c.Layouts) < 2 {
				t.Fatal("need at least two defensible arrangements")
			}
			for _, option := range c.Layouts {
				if option.Groups == nil || option.Name == "" || seen[option.Name] || option.Reason == "" {
					t.Fatal("each arrangement needs a distinct name, rationale and explicit group list", option)
				}
				seen[option.Name] = true
				proposal := curate.Proposal{Leave: len(option.Groups) == 0}
				placed := map[string]bool{}
				for _, key := range option.Groups {
					group := curate.Group{Folder: key.Destination, Existing: key.Destination != "$new"}
					if len(key.Members) == 0 || (group.Existing && !slices.ContainsFunc(c.Pile.Folders, func(f curate.Card) bool { return f.Name == key.Destination })) {
						t.Fatalf("empty group or unknown destination %+v", key)
					}
					for _, name := range key.Members {
						if placed[name] || !slices.ContainsFunc(c.Pile.Files, func(f curate.Card) bool { return f.Name == name }) {
							t.Fatal("duplicate or unknown member", name)
						}
						placed[name] = true
						group.Members = append(group.Members, curate.Member{File: name})
					}
					proposal.Groups = append(proposal.Groups, group)
				}
				slices.Reverse(proposal.Groups)
				if verdict, name := c.assess(proposal); verdict != "pass" || name != option.Name {
					t.Fatal(option.Name, verdict, name)
				}
			}
		})
	}
}

func TestBenchRecordsAlternativeAndFlagsUnlistedMove(t *testing.T) {
	// Both synthetic answers file by print task. The second also puts the
	// unrelated receipt with the print specifications.
	answers := []string{
		"river-front.pdf: \"Press artwork\"\nriver-spec.txt: \"Print settings\"\norbit-front.pdf: \"Press artwork\"\norbit-spec.txt: \"Print settings\"\nrenewal.pdf: leave here",
		"renewal.pdf: \"Print settings\"\norbit-spec.txt: \"Print settings\"\norbit-front.pdf: \"Press artwork\"\nriver-spec.txt: \"Print settings\"\nriver-front.pdf: \"Press artwork\"",
	}
	var calls int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Messages []model.Message }
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		for _, m := range req.Messages {
			if strings.Contains(m.Content, "Preparing a print run puts both finished designs together") {
				t.Error("grader rationale reached model")
			}
		}
		reply := answers[calls]
		calls++
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": model.Message{Content: reply}}}})
	}))
	defer s.Close()
	client := model.New(s.URL, "fixture", 256, 0, time.Second)
	begin := func(context.Context) (string, func(), error) { return "fixture", func() {}, nil }
	var log bytes.Buffer
	counts, err := RunCuration(context.Background(), client, begin, "batch-v3", "posters-two-ways", 1, &log, true)
	if err != nil || counts != (Counts{Passed: 1, OutsideLayouts: 1, Total: 2}) {
		t.Fatal(counts, err, log.String())
	}
	var accepted, pending Trial
	d := json.NewDecoder(&log)
	if err := d.Decode(&accepted); err != nil {
		t.Fatal(err)
	}
	if err := d.Decode(&pending); err != nil {
		t.Fatal(err)
	}
	if accepted.MatchedLayout != "by print task" || pending.MatchedLayout != "" || pending.Verdict != "outside recorded layouts" {
		t.Fatal(accepted, pending)
	}
}

func TestIndividuallyDefensibleDestinationsDoNotMakeARecordedLayout(t *testing.T) {
	cases, err := loadCases()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if c.ID != "posters-two-ways" {
			continue
		}
		p := curate.Proposal{Groups: []curate.Group{
			{Folder: "River Glass", Existing: true, Members: []curate.Member{{File: "river-front.pdf"}, {File: "river-spec.txt"}}},
			{Folder: "Press artwork", Existing: true, Members: []curate.Member{{File: "orbit-front.pdf"}}},
			{Folder: "Print settings", Existing: true, Members: []curate.Member{{File: "orbit-spec.txt"}}},
		}}
		if verdict, name := c.assess(p); verdict != "outside recorded layouts" || name != "" {
			t.Fatal(verdict, name)
		}
		return
	}
	t.Fatal("missing poster case")
}

// These records contain fictional proposals only. Re-grade the published
// decisions offline when the scorer changes.
func TestPublishedCurationGrades(t *testing.T) {
	cases, err := loadCases()
	if err != nil {
		t.Fatal(err)
	}
	index := map[string]curationCase{}
	for _, c := range cases {
		index[c.ID] = c
	}
	for _, name := range []string{"curation-pilot", "curation-named", "curation-numbered", "curation-taxonomy"} {
		f, err := os.Open("../../../models/harnessbench/" + name + ".jsonl")
		if err != nil {
			t.Fatal(err)
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			var row Trial
			if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
				t.Fatal(err)
			}
			if row.Error != "" {
				continue
			} // no decoded decision to score
			c, ok := index[row.Case]
			if !ok {
				t.Fatalf("missing published case %q", row.Case)
			}
			if got, layout := c.assess(row.Proposal); got != row.Verdict || layout != row.MatchedLayout {
				t.Errorf("%s %s %s: %s (%s), published %s (%s)", row.Prompt, row.Case, row.Order, got, layout, row.Verdict, row.MatchedLayout)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Error(err)
		}
		f.Close()
	}
}
