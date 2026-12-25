package store

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestYearlyBudgetIsHard(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.StartRun(ctx, "r", "manual"); err != nil {
		t.Fatal(err)
	}
	if e, err := s.Expenses(ctx, time.Now()); err != nil || e.Cap != DefaultYearlyUSD {
		t.Fatal(e, err)
	}
	if err := s.SetCaretakerPolicy(ctx, CaretakerPolicy{Hired: true, Mind: "luna", YearlyUSD: 0.10}); err != nil {
		t.Fatal(err)
	}
	// Ten at once for a budget that holds four.
	var wg sync.WaitGroup
	var mu sync.Mutex
	var ids []int64
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := s.StartCloud(ctx, "m", "test", 0.025)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				ids = append(ids, id)
			} else if !errors.Is(err, ErrBudget) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(ids) != 4 {
		t.Fatal(len(ids), "calls started")
	}
	// Both routes to a hosted model share it.
	if id, err := s.ReserveHelp(ctx, "r", "2030-01-01", "x"); id != 0 || err != nil {
		t.Fatal("help ignored the budget", id, err)
	}
	// A reported cost releases the rest. A missing one never does.
	real := 0.001
	if err := s.EndCloud(ctx, ids[0], "complete", 1, 1, &real); err != nil {
		t.Fatal(err)
	}
	if err := s.EndCloud(ctx, ids[1], "failed", 0, 0, nil); err != nil {
		t.Fatal(err)
	}
	if e, err := s.Expenses(ctx, time.Now()); err != nil || e.Year < 0.0759 || e.Year > 0.0761 {
		t.Fatal(e, err)
	}
	if id, err := s.ReserveHelp(ctx, "r", "2030-01-01", "x"); id == 0 || err != nil {
		t.Fatal(id, err)
	}
	// Last year's money is spent, and this year's is not.
	if _, err := s.db.Exec(`UPDATE cloud_call SET started_at='2001-01-01T00:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.StartCloud(ctx, "m", "test", 0.08); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []float64{-1, MaxYearlyUSD + 1} {
		if s.SetCaretakerPolicy(ctx, CaretakerPolicy{Mind: "luna", YearlyUSD: bad}) == nil {
			t.Fatal("accepted", bad)
		}
	}
}
