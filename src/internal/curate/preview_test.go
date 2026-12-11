package curate

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

type completer func([]model.Message, string) (model.Result, error)

func (f completer) Complete(_ context.Context, m []model.Message, g string) (model.Result, error) {
	return f(m, g)
}

func TestDestinationForms(t *testing.T) {
	p := Pile{Files: []Card{{"foo.txt", "Row H ticket"}, {"bar.png", "Building plan"}}, Folders: []Card{{"Evenings", "Tickets"}}}
	for _, version := range []string{"single", "batch"} {
		t.Run(version, func(t *testing.T) {
			calls := 0
			c := completer(func(m []model.Message, g string) (model.Result, error) {
				calls++
				if !strings.Contains(g, `"folder Evenings"`) || !strings.Contains(m[1].Content, "Building plan") {
					t.Fatal("missing seed grammar or context")
				}
				reply := "foo.txt: folder Evenings\nbar.png: leave here"
				if version == "single" {
					reply = []string{"folder Evenings", "leave here"}[calls-1]
				} else if !strings.Contains(g, `"foo.txt: " destination "\n" "bar.png: " destination`) {
					t.Fatal("filename rows are not decoder constrained")
				}
				return model.Result{Content: reply}, nil
			})
			got, _, err := Preview(context.Background(), c, p, version)
			if err != nil || len(got.Groups) != 1 || len(got.Groups[0].Members) != 1 || got.Groups[0].Members[0] != (Member{"foo.txt", "Row H ticket"}) || !got.Groups[0].Existing {
				t.Fatalf("proposal %+v, err %v", got, err)
			}
			if (version == "batch" && calls != 1) || (version == "single" && calls != 2) {
				t.Fatalf("unexpected call count %d", calls)
			}
		})
	}
}

func TestBatchV3ChangesQuestionWithSameEvidenceAndGrammar(t *testing.T) {
	p := Pile{Preference: "Keep experiment tools with the experiment.", Files: []Card{{"probe.msi", "Calibration driver."}, {"list.txt", "Groceries."}}, Folders: []Card{{"Experiment", "Probe records."}}}
	a, oldGrammar := destinationRequest(p, p.Files, "batch-v2")
	b, newGrammar := destinationRequest(p, p.Files, "batch-v3")
	if a[0] != b[0] || oldGrammar != newGrammar || a[1].Content == b[1].Content {
		t.Fatal("expected only the user question to vary")
	}
	for _, item := range []string{p.Preference, "Windows Installer package. Calibration driver.", "list.txt — Groceries.", "Experiment — Probe records."} {
		if !strings.Contains(a[1].Content, item) || !strings.Contains(b[1].Content, item) {
			t.Fatal("missing shared evidence", item)
		}
	}
}

func TestFilingNoteSurvivesAnEmptyPlan(t *testing.T) {
	p := Pile{Files: []Card{{"lead.txt", "Tentative reading lead."}}}
	c := completer(func(_ []model.Message, grammar string) (model.Result, error) {
		if !strings.Contains(grammar, `"Filing note: " note "\n" rows`) {
			t.Fatal(grammar)
		}
		return model.Result{Content: "Filing note: I would wait for the source details.\nlead.txt: leave here"}, nil
	})
	proposal, _, err := Preview(context.Background(), c, p, "batch-note")
	if err != nil || !proposal.Leave || proposal.Reason != "I would wait for the source details." {
		t.Fatal(proposal, err)
	}
}

func TestPreviewRejectsIncompleteOrUnsupportedOutput(t *testing.T) {
	p := Pile{Files: []Card{{"a", "Aster Creek"}, {"b", "At the bridge"}}, Folders: []Card{{"Creek", "Stream survey"}}}
	for _, tc := range []struct{ version, raw string }{
		{"v1", "reason Match\nreuse 1\nfile 1 | At the bridge"},
		{"v2", "reason Match\nnew Survey\nfile 1 | Aster Creek"},
		{"v3", "reason Match\nreuse 2\nfiles 1"},
		{"v3", "reason Match\nreuse 1\nfiles 1 1"},
		{"batch", "a: folder Creek"},
		{"batch", "a: folder Elsewhere\nb: leave here"},
	} {
		c := completer(func([]model.Message, string) (model.Result, error) { return model.Result{Content: tc.raw}, nil })
		if _, _, err := Preview(context.Background(), c, p, tc.version); err == nil {
			t.Errorf("%s accepted %q", tc.version, tc.raw)
		}
	}
	errStopped := errors.New("server offline")
	c := completer(func([]model.Message, string) (model.Result, error) { return model.Result{}, errStopped })
	if _, _, err := Preview(context.Background(), c, p, "single"); !errors.Is(err, errStopped) {
		t.Fatal(err)
	}
}

func TestOneCardWithoutSeedsCanStayLoose(t *testing.T) {
	p := Pile{Files: []Card{{"a.txt", "Aster Creek"}}}
	_, g := destinationRequest(p, p.Files, "single")
	if strings.Contains(g, `"new "`) || strings.Contains(g, `"folder `) || selectGrammar(1, 0) != "root ::= \"leave\"\n" {
		t.Fatalf("single card with no seeds has an unavailable destination: %s", g)
	}
}

func TestNamedFolderWithPunctuationAndInstallerFact(t *testing.T) {
	p := Pile{Files: []Card{{"setup.MSI", "Probe driver"}, {"notes.txt", "Grocery list"}}, Folders: []Card{{"Field (June)", "Probe experiment"}}}
	c := completer(func(m []model.Message, grammar string) (model.Result, error) {
		if !strings.Contains(m[1].Content, "Windows Installer package. Probe driver") || strings.Contains(grammar, "Installers") {
			t.Fatal("installer fact missing or destination imposed")
		}
		return model.Result{Content: "setup.MSI: \"Field (June)\"\nnotes.txt: leave here"}, nil
	})
	proposal, _, err := Preview(context.Background(), c, p, "batch-v2")
	if err != nil || len(proposal.Groups) != 1 || proposal.Groups[0].Folder != "Field (June)" || !proposal.Groups[0].Existing {
		t.Fatal(proposal, err)
	}
}
