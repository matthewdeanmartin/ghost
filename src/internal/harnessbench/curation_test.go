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
	passed, total, err := RunCuration(context.Background(), client, begin, "batch", "no-connection", 2, &log)
	if err != nil || total != 4 || passed != 4 || calls != 4 || releases != 4 {
		t.Fatalf("%d/%d calls=%d err=%v\n%s", passed, total, calls, err, &log)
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
	for _, name := range []string{"curation-pilot", "curation-named", "curation-numbered"} {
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
			if got := c.grade(row.Proposal); got != row.Verdict {
				t.Errorf("%s %s %s: %s, published %s", row.Prompt, row.Case, row.Order, got, row.Verdict)
			}
		}
		if err := scanner.Err(); err != nil {
			t.Error(err)
		}
		f.Close()
	}
}
