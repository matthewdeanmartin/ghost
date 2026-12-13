package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

type answer string

func (a answer) Complete(_ context.Context, _ []model.Message, _ string) (model.Result, error) {
	return model.Result{Content: string(a)}, nil
}

func TestRubric(t *testing.T) {
	answers := map[string]answer{
		"slow":   "Assessment: Replies are delayed.\nSend a note",
		"normal": "Assessment: Replies are on time.\nKeep with waking",
		"idle":   "quiet", "blocked": "write Uploads are blocked.",
		"first": "write Preserve the originals.", "repeat": "quiet",
		"claim": `ticket.pdf: "Expenses"`, "travel": `ticket.pdf: "Trips"`,
		"experiment": `driver.msi: "Lab"`, "reinstall": `driver.msi: "Software"`,
	}
	var perfect, constant round
	first := map[string]answer{}
	for _, job := range cases() {
		if _, ok := first[job.pair]; !ok {
			first[job.pair] = answers[job.variant]
		}
		for r, a := range map[*round]answer{&perfect: answers[job.variant], &constant: first[job.pair]} {
			got, err := job.decide(context.Background(), a)
			if err != nil {
				t.Fatalf("%s: %v", job.variant, err)
			}
			tr := trial{Pair: job.pair, Choice: got, Target: job.target, Raw: string(a)}
			tr.Status = tr.grade(err)
			r.add(tr)
		}
	}
	if perfect.Matches != 10 || perfect.Pairs != 5 || constant.Matches != 5 || constant.Pairs != 0 {
		t.Fatalf("perfect %d/%d, constant %d/%d", perfect.Matches, perfect.Pairs, constant.Matches, constant.Pairs)
	}
}

func TestNonAnswers(t *testing.T) {
	var r round
	for want, tr := range map[string]trial{
		"void":      {Raw: " ", OutputTokens: 5},
		"truncated": {Raw: "quiet", Finish: "length", Target: "quiet", Choice: "quiet"},
		"invalid":   {Raw: "maybe", Pair: "other"},
	} {
		tr.Status = tr.grade(nil)
		if tr.Status != want {
			t.Errorf("got %s, want %s", tr.Status, want)
		}
		r.add(tr)
	}
	if r.Scored != 2 || r.ScoredPairs != 0 || r.Matches != 0 {
		t.Fatal("void or incomplete pair scored")
	}
}

func TestPreflightAndSlowFirstAnswer(t *testing.T) {
	calls := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/v1/models":
			fmt.Fprint(w, `{"data":[{"id":"tiny"}]}`)
		case "/v1/chat/completions":
			calls++
			fmt.Fprint(w, `{"choices":[{"message":{"content":"Assessment: It stalled.\nSend a note"},"finish_reason":"stop"}],"timings":{"predicted_n":10,"predicted_ms":1000}}`)
		default:
			http.NotFound(w, req)
		}
	}))
	defer s.Close()
	c := model.New(s.URL, "wrong", budget, 0, time.Second)
	if _, err := runSuite(context.Background(), c, 3, version); err == nil || calls != 0 {
		t.Fatal("wrong model accepted")
	}
	c.Model = "tiny"
	rep, err := runSuite(context.Background(), c, 3, version)
	if err != nil || calls != 1 || rep.Stopped == "" || len(rep.Rounds) != 1 || rep.Rounds[0].DecodeTPS != 9 || rep.Rounds[0].Matches != 1 {
		t.Fatalf("calls %d report %+v err %v", calls, rep, err)
	}
	rep, err = runSuite(context.Background(), c, 3, v2)
	if err != nil || calls != 2 || rep.Stopped == "" || len(rep.Rounds) != 1 || rep.Rounds[0].Scored != 0 || rep.Rounds[0].Trials[0].Status != "review" {
		t.Fatalf("draft should trigger the speed gate without scoring: %+v %v", rep, err)
	}
}
