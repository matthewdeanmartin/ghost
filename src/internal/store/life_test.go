package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/life"
)

func TestLifeBeginsAgain(t *testing.T) {
	ctx := context.Background()
	st, err := Open(filepath.Join(t.TempDir(), "g.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if born, err := st.Born(ctx); err != nil || !born.IsZero() {
		t.Fatal(born, err)
	}
	water := life.Moment{Day: "2031-03-03", Kind: life.Water, About: "poppy", Text: "you watered the poppy"}
	hope := life.Moment{Day: "2031-03-03", Kind: life.Hope, About: "bloom:poppy", Text: "see the poppy bloom"}
	if err := st.AddMoments(ctx, water, hope); err != nil {
		t.Fatal(err)
	}
	past, fresh, err := st.Moments(ctx)
	if err != nil || len(past) != 1 || len(fresh) != 1 || fresh[0].About != "poppy" {
		t.Fatal("a hope is never news", past, fresh, err)
	}
	if err := st.ToldMoments(ctx, fresh[0].ID); err != nil {
		t.Fatal(err)
	}
	if past, fresh, err = st.Moments(ctx); err != nil || len(past) != 2 || len(fresh) != 0 {
		t.Fatal(past, fresh, err)
	}
	if err := st.BeginLife(ctx, "test"); err != nil {
		t.Fatal(err)
	}
	past, fresh, err = st.Moments(ctx)
	born, berr := st.Born(ctx)
	if err != nil || berr != nil || len(past)+len(fresh) != 0 || born.IsZero() {
		t.Fatal("the new ghost remembers the old one's life", past, fresh, born, err, berr)
	}
	var kept int
	if err := st.db.QueryRow("SELECT COUNT(*) FROM moment").Scan(&kept); err != nil || kept != 2 {
		t.Fatal("the old ghost's moments were deleted", kept, err)
	}
}
