package quiet

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestIdeaResponses(t *testing.T) {
	const good = "**IDEA:** Share reading lists\nWHY: Fits the library.\nCOST: An hour."
	for _, tc := range []struct {
		name, text string
		declined   bool
		want       string
	}{
		{"good", good, false, ""}, {"missing", "IDEA: abc\nCOST: low", false, "missing label"}, {"long title", strings.Replace(good, "Share reading lists", strings.Repeat("é", 81), 1), false, "too long"},
		{"long details", strings.Replace(good, "An hour.", strings.Repeat("z", 401), 1), false, "too long"}, {"copy", strings.Replace(good, "Share reading lists", "editor, news.example", 1), false, "echoed inputs"}, {"declined", good, true, "declined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j := IdeaJob{ReplayTitleCheck: tc.name == "copy", Seen: map[string]int{"editor": 2}, NewHosts: []string{"news.example"}, Declined: func(context.Context, string) (bool, error) { return tc.declined, nil }, Ask: func(ctx context.Context, system, user string, accept func(string) error) (string, string, error) {
				if !strings.Contains(user, "\neditor\n") || !strings.Contains(user, "\nnews.example\n") || system != ideaSystem {
					t.Fatal(user)
				}
				return "test", "test, t=0.00", accept(tc.text)
			}}
			res, err := j.Run(context.Background())
			if tc.want != "" {
				if err == nil || err.Error() != tc.want {
					t.Fatal(err)
				}
				return
			}
			if err != nil || res.Idea.Note() != "An idea of my own: Share reading lists. Fits the library. Cost: An hour." || res.Model != "test" {
				t.Fatal(res, err)
			}
		})
	}
}
func TestIdeaMayStayQuiet(t *testing.T) {
	j := IdeaJob{Ask: func(_ context.Context, _, _ string, accept func(string) error) (string, string, error) {
		return "test", "test", accept("null")
	}}
	out, err := j.Run(context.Background())
	if err != nil || out.Idea != nil {
		t.Fatal(out, err)
	}
}

func TestIdeaCanReuseAProgramNamedInEvidence(t *testing.T) {
	j := IdeaJob{Seen: map[string]int{"ebook-reader": 1}, Ask: func(_ context.Context, _, _ string, accept func(string) error) (string, string, error) {
		return "test", "test", accept(`{"title":"ebook-reader","why":"Save chapter notes for the reading group.","cost":"A few minutes after reading."}`)
	}}
	out, err := j.Run(context.Background())
	if err != nil || out.Idea == nil || out.Idea.Title != "ebook-reader" {
		t.Fatal(out, err)
	}
}

func TestCatalogueCooldownAndDecline(t *testing.T) {
	s := Suggest{Enabled: true, Catalogue: []Candidate{{ID: "a"}, {ID: "b"}}, Cooldown: 30 * 24 * time.Hour, AlreadySuggested: map[string]time.Time{}, Declined: map[string]bool{}}
	check := func(want string) {
		t.Helper()
		r, err := s.Run(context.Background())
		if err != nil || r.CandidateID != want || len(r.Notes) > 1 {
			t.Fatal(r, err)
		}
	}
	check("a")
	s.AlreadySuggested["a"] = time.Now().Add(-29 * 24 * time.Hour)
	check("b")
	s.AlreadySuggested["a"] = time.Now().Add(-31 * 24 * time.Hour)
	check("a")
	s.Declined["a"] = true
	check("b")
}
