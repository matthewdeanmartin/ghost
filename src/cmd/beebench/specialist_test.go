package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/model"
)

var rendered string

func BenchmarkTemplate(b *testing.B) {
	i := incident{"backup-a", "The backup stopped because the disk filled up", "Three folders have no backup"}
	for n := 0; n < b.N; n++ {
		rendered = i.template()
	}
}

func TestSpecialist(t *testing.T) {
	qs := questions(specialist)
	if len(qs) != 20 {
		t.Fatal(len(qs))
	}
	seen := map[string]bool{}
	for i, q := range qs {
		if seen[q.variant] || q.skill != "draft" || q.target != "" || q.baseline == "" || strings.Contains(q.prompt, q.baseline) {
			t.Fatal(q)
		}
		seen[q.variant] = true
		if i%2 == 1 {
			a := qs[i-1]
			if strings.TrimSuffix(a.variant, "-a") != strings.TrimSuffix(q.variant, "-b") || a.baseline == q.baseline {
				t.Fatal(q)
			}
		}
	}
}

func TestMeteredDraft(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"content":"Example."},"finish_reason":"stop"}]}`)
	}))
	defer s.Close()
	var n uint64
	tr := trial{client: model.New(s.URL, "tiny", budget, 0, time.Second), meter: func() (serverCost, error) {
		n++
		return serverCost{Cycles: n * 123, PeakWorkingSetBytes: 900}, nil
	}}
	_, err := questions(specialist)[0].ask(context.Background(), &tr)
	if err != nil || tr.Cost == nil || tr.Cost.Cycles != 123 || tr.Cost.PeakWorkingSetBytes != 900 {
		t.Fatal(tr.Cost, err)
	}
}
