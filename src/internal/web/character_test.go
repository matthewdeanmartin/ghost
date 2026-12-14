package web

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestChatCharacter(t *testing.T) {
	ctx := context.Background()
	c := config.Default()
	c.Realm = config.RealmProd
	c.StateDir = t.TempDir()
	c.Machine.Avatar = "Pip"
	if err := os.WriteFile(c.BuddhaPath(), []byte("# Character card\r\nA warm voice for {{AVATAR}}.\r\n\r\nPrivate text"), 0600); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(filepath.Join(c.StateDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := Server{Cfg: c, Store: db}
	if err = db.SetFeatureEnabled(ctx, "garden", true); err != nil {
		t.Fatal(err)
	}
	g, err := db.Garden(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for i, day := range []string{"01", "02", "03"} {
		if err = g.Apply(day, "read"); err != nil {
			t.Fatal(i, err)
		}
		if err = db.SaveGarden(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	got := s.chatCharacter(ctx, "/facts Wind", 0)
	if strings.Contains(got, "Private text") || !strings.Contains(got, "A warm voice for Pip.") || !strings.Contains(got, "visited your garden 3 times") || !strings.Contains(got, "Slip ID: leaf-1") || strings.Contains(got, "leaf-2") {
		t.Fatal(got)
	}
	if err = db.SetFeatureEnabled(ctx, "garden", false); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(s.chatCharacter(ctx, "/facts wind", 1), "Slip ID") {
		t.Fatal("disabled garden leaked")
	}
}
