package advisor

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

// The operator decides, on every system. Realm and profile are the only limits.
func TestPolicyIsTheOperatorsChoice(t *testing.T) {
	ctx := context.Background()
	s, err := store.Open(filepath.Join(t.TempDir(), "ghost.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := config.Default()
	c.Machine.Profile, c.Realm = "local", config.RealmProd
	mode := func() string {
		p, err := Policy(ctx, c, s)
		if err != nil {
			t.Fatal(err)
		}
		return p.Mode
	}
	if mode() != "local" {
		t.Fatal("hosted without being turned on")
	}
	if err := s.SetCloudPolicy(ctx, "cloud", "luna"); err != nil {
		t.Fatal(err)
	}
	if mode() != "cloud" {
		t.Fatal("the operator's choice was ignored")
	}
	c.Realm = config.RealmCanary
	if mode() != "local" {
		t.Fatal("canary reached a hosted model")
	}
	c.Realm, c.Machine.Profile = config.RealmProd, "go-only"
	if mode() != "local" {
		t.Fatal("go-only reached a hosted model")
	}
}
