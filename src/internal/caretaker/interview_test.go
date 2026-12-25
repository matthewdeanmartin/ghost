package caretaker

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInterview(t *testing.T) {
	ctx, state := context.Background(), t.TempDir()
	c := &Case{}
	c.Add("Now", "Q: has 9 GB free.")
	if err := SaveCase(state, "r1", "Look after it.", c, []string{"start_docker"}); err != nil {
		t.Fatal(err)
	}
	got, err := Cases(state, 5)
	if err != nil || len(got) != 1 || got[0].Question().Case != c.String() || got[0].Area("No")[0] != "F1: Q: has 9 GB free." {
		t.Fatal(got, err)
	}
	reply := func(text string) Mind {
		return func(context.Context, Question) (Answer, error) { return Answer{"m", text}, nil }
	}
	good := Sit(ctx, got[0], "good", reply(`{"write":true,"letter":"Q: is down to 9 GB of 500.","claims":[{"says":"low","facts":["F1"]}],"offers":[],"notebook":"n","watch":[],"for_ghost":""}`))
	liar := Sit(ctx, got[0], "liar", reply(`{"write":true,"letter":"x","claims":[{"says":"low","facts":["F7"]}],"offers":[],"notebook":"n","watch":[],"for_ghost":""}`))
	away := Sit(ctx, got[0], "away", func(context.Context, Question) (Answer, error) { return Answer{}, errors.New("no answer") })
	if good.Reply == nil || good.Loose != 1 || liar.Reply == nil || len(liar.Reply.Dropped) != 1 || away.Problem != "no answer" {
		t.Fatalf("%+v %+v %+v", good, liar, away)
	}
	for _, s := range []Sitting{good, liar, away} {
		if err := AddSitting(state, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := AddVote(state, Vote{Case: got[0].ID, Shown: []string{"good"}, Winner: "good"}); err != nil {
		t.Fatal(err)
	}
	sat, err := Sittings(state)
	votes, err2 := Votes(state)
	table := Score(sat, votes)
	if err != nil || err2 != nil || !strings.Contains(table, "1 of 1") || !strings.Contains(table, "away, 1 time(s): no answer") {
		t.Fatal(err, err2, table)
	}
	for i := range keptCases + 3 {
		if err := SaveCase(state, fmt.Sprintf("x%02d", i), "s", c, nil); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ := Cases(state, 100); len(got) != keptCases {
		t.Fatal(len(got))
	}
}

func TestLocalCandidate(t *testing.T) {
	for _, bad := range []string{"http://192.0.2.7:8080", "https://example.com", "http://127.0.0.1.example.com", ""} {
		if _, err := Local(bad); err == nil {
			t.Errorf("a case file could leave the computer through %q", bad)
		}
	}
	room, asked := 100, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/tokenize":
			fmt.Fprint(w, `{"tokens":[1,2,3]}`)
		case "/slots":
			fmt.Fprintf(w, `[{"n_ctx":%d}]`, room)
		default:
			asked++
			fmt.Fprint(w, `{"model":"tiny","choices":[{"finish_reason":"stop","message":{"content":"{}"}}]}`)
		}
	}))
	defer srv.Close()
	mind, err := Local(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mind(context.Background(), Question{}); err == nil || !strings.Contains(err.Error(), "does not fit") || asked != 0 {
		t.Fatal(err, asked)
	}
	room = 32768
	if a, err := mind(context.Background(), Question{}); err != nil || a.Text != "{}" || a.Model != "tiny" {
		t.Fatal(a, err)
	}
}
