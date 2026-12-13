package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/model"
	"github.com/matthewdeanmartin/ghost/internal/voice"
)

func TestV2Questions(t *testing.T) {
	seen := map[string]question{}
	first := map[string]question{}
	var r round
	for _, q := range questions(v2) {
		if _, ok := seen[q.variant]; ok {
			t.Fatal("duplicate", q.variant)
		}
		seen[q.variant] = q
		if voice.SentienceTrope(q.prompt) != "" {
			t.Fatal(q.prompt)
		}
		for _, marker := range voice.BossyMarkers {
			if strings.Contains(q.prompt, marker) {
				t.Fatal(q.prompt)
			}
		}
		if q.skill == "draft" {
			if q.target != "" || len(q.options) > 0 {
				t.Fatal(q)
			}
			r.add(trial{Skill: "draft", Status: "review"})
			continue
		}
		if !slices.Contains(q.options, q.target) || len(q.options) < 2 {
			t.Fatal(q)
		}
		if a, ok := first[q.pair]; ok {
			if a.target == q.target || !slices.Equal(a.options, q.options) || a.skill != q.skill {
				t.Fatal(q)
			}
		} else {
			first[q.pair] = q
		}
		if strings.HasSuffix(q.variant, "-reverse") {
			a := seen[strings.TrimSuffix(q.variant, "-reverse")]
			if a.target != q.target || a.options[0] != q.options[1] || a.options[1] != q.options[0] {
				t.Fatal(q)
			}
		}
		if _, err := q.ask(context.Background(), answer("yes and a note")); err == nil {
			t.Fatal("accepted prose", q)
		}
		r.add(trial{Skill: q.skill, Pair: q.pair, Status: "match"})
	}
	if len(seen) != 36 || len(first) != 16 || r.score != (score{32, 32, 16, 16}) || len(r.Skills) != 5 {
		t.Fatal(r.score)
	}
}

type replay struct {
	t   *testing.T
	old trial
}

func (p replay) Complete(_ context.Context, msgs []model.Message, gr string) (model.Result, error) {
	if len(msgs) != 2 || msgs[0].Content+"\n\n"+msgs[1].Content != p.old.Prompt || gr != p.old.Grammar {
		p.t.Fatal("prompt or grammar drift", p.old.Variant)
	}
	return model.Result{Content: p.old.Raw}, nil
}

// Replay without a server. Pin prompts, parsers and both sets of scores.
func TestArchive(t *testing.T) {
	for _, suite := range []string{version, v2, specialist} {
		dir := "../../../models/beebench/results"
		if suite == v2 {
			dir += "/v2"
		} else if suite == specialist {
			dir += "/summary"
		}
		files, err := filepath.Glob(dir + "/*.json")
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: missing results: %v", dir, err)
		}
		for _, path := range files {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var rep report
			if err = json.Unmarshal(data, &rep); err != nil || rep.Version != suite || len(rep.Rounds) == 0 {
				t.Fatal(path, err)
			}
			for i, old := range rep.Rounds {
				qs := questions(suite)
				if i%2 == 1 {
					slices.Reverse(qs)
				}
				if len(old.Trials) != len(qs) && rep.Stopped == "" {
					t.Fatal(path, i)
				}
				var r round
				for j, tr := range old.Trials {
					q := qs[j]
					if tr.Baseline != q.baseline {
						t.Fatal(path, i, j, "template drift")
					}
					got, err := q.ask(context.Background(), replay{t, tr})
					if q.variant != tr.Variant || q.target != tr.Target || q.skill != tr.Skill || q.pair != tr.Pair || got != tr.Choice || tr.grade(err) != tr.Status {
						t.Fatal(path, i, j, tr.Variant)
					}
					r.add(tr)
				}
				if r.score != old.score || len(r.Skills) != len(old.Skills) {
					t.Fatal(path, i, r.score, old.score)
				}
				for k, s := range r.Skills {
					if old.Skills[k] != s {
						t.Fatal(path, i, k)
					}
				}
			}
		}
	}
}
