package vault

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func TestOfflineContinuity(t *testing.T) {
	drill(t, t.TempDir())
}

// Only fictional content. Also used for a manual rehearsal on fresh media.
func drill(t *testing.T, root string) {
	ctx := context.Background()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	d := Volume{ID: "test", root: root, serial: 111}
	v := Vault{state: t.TempDir(), list: func() []Volume { return []Volume{d} }}
	check(os.WriteFile(v.local(names[0]), []byte("test charter"), 0600))
	check(os.WriteFile(v.local(names[1]), []byte("I planted a poppy."), 0600))
	check(v.Enroll(d.ID, true))
	path := v.local("ghost.db")
	db, err := store.Open(path)
	check(err)
	defer db.Close()
	g, err := db.Garden(ctx)
	check(err)
	check(g.Apply("2026-01-01", "read"))
	g.Slips[0].Text = "A previous edition of this card."
	check(db.SaveGarden(ctx, g))
	check(g.Apply("2026-01-02", "water poppy"))
	check(db.SaveGarden(ctx, g))
	_, err = db.AddNoteToSelf(ctx, store.NoteToSelf{Job: "garden", Body: "Did it bloom?", WrittenAt: "2026-01-02T12:00:00Z"})
	check(err)
	_, err = db.AddNoteToSelf(ctx, store.NoteToSelf{Body: "Look again tomorrow."})
	check(err)
	before, err := db.NotesToSelf(ctx, true, 0)
	check(err)
	raw, err := sql.Open("sqlite", path)
	check(err)
	defer raw.Close()
	_, err = raw.Exec(`INSERT INTO note_to_self(written_by,body,written_at,deleted_at) VALUES('go','retired','then','now');
 INSERT INTO diary_presence(day) VALUES('2026-01-01');
 INSERT INTO proposal(id,run_id,kind,action,params,rationale,created_at) VALUES(1,'test','operator_action','test','{}','test','then');
 INSERT INTO approval(proposal_id,decision,decided_at) VALUES(1,'approved','then');`)
	check(err)
	check(raw.Close())

	run := func(want string) {
		t.Helper()
		result, err := v.Run()
		check(err)
		if result != want {
			t.Fatal(result)
		}
	}
	run("created")
	run("unchanged")
	check(g.Apply("2026-01-03", "read"))
	check(db.SaveGarden(ctx, g))
	run("created")
	s := v.Status()
	if len(s.History) != 2 || !s.History[0].Memory || s.History[0].Changed != 1 {
		t.Fatal("memory change must create just one new object")
	}
	check(db.Close())
	dir := filepath.Join(root, "GhostBackup", s.Repository)
	key := filepath.Join(t.TempDir(), keyFile)
	data, err := os.ReadFile(v.local(keyFile))
	check(err)
	check(os.WriteFile(key, data, 0600))
	// Remove only this fixture's local files. Recovery gets no state directory.
	check(os.Remove(v.local(keyFile)))
	check(os.Remove(path))
	check(os.Remove(v.local(names[1])))
	out := filepath.Join(t.TempDir(), "isolated")
	id := s.History[0].ID
	if Recover(dir, v.local(keyFile), id, out) == nil {
		t.Fatal("missing key")
	}
	k, err := loadKey(key)
	check(err)
	k.Key = randomID() + randomID()
	wrong := key + ".wrong"
	b, err := json.Marshal(k)
	check(err)
	check(os.WriteFile(wrong, b, 0600))
	if Recover(dir, wrong, id, out) == nil {
		t.Fatal("wrong key")
	}
	check(Recover(dir, key, "latest", out))
	diary, err := os.ReadFile(filepath.Join(out, names[1]))
	check(err)
	if string(diary) != "I planted a poppy." {
		t.Fatal("lost diary")
	}
	restored := filepath.Join(out, "ghost.db")
	copyDB, err := store.Open(restored)
	check(err)
	defer copyDB.Close()
	day, err := copyDB.FirstDiaryDay(ctx)
	check(err)
	if day != "2026-01-01" {
		t.Fatal("missing diary day")
	}
	got, err := copyDB.Garden(ctx)
	check(err)
	notes, err := copyDB.NotesToSelf(ctx, true, 0)
	check(err)
	if !reflect.DeepEqual(g, got) || len(notes) != 2 || !reflect.DeepEqual(before, notes) {
		t.Fatal("changed memories")
	}
	verify, err := sql.Open("sqlite", restored)
	check(err)
	defer verify.Close()
	var count int
	check(verify.QueryRow("SELECT (SELECT count(*) FROM approval)+(SELECT count(*) FROM proposal)+(SELECT count(*) FROM outbox)+(SELECT count(*) FROM run)+(SELECT count(*) FROM feature_flag)").Scan(&count))
	if count != 0 {
		t.Fatal("restored authority")
	}
	check(Recover(dir, key, s.History[1].ID, out+"-older"))
}
