package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"

	"testing"
	"time"
)

func TestAppendOnly(t *testing.T) {
	d := Volume{ID: "usb", root: t.TempDir(), serial: 111}
	v := Vault{state: t.TempDir(), list: func() []Volume { return []Volume{d} }}
	write := func(path, s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(v.local(names[0]), "secret charter")
	write(v.local(names[1]), "secret diary")
	same := Vault{state: d.root, list: v.list}
	if same.Enroll(d.ID, true) == nil {
		t.Fatal("key and backup share a drive")
	}
	if v.Enroll("../drive", true) == nil {
		t.Fatal("accepted arbitrary device")
	}
	if err := v.Enroll(d.ID, true); err != nil {
		t.Fatal(err)
	}
	if v.Enroll(d.ID, true) == nil {
		t.Fatal("replaced key")
	}
	run := func(want string) {
		t.Helper()
		got, err := v.Run()
		if got != want || (err != nil) != (want == "failed") {
			t.Fatalf("want %s got %s %v", want, got, err)
		}
	}
	run("created")
	s := v.Status()
	last, e := time.Parse(time.RFC3339, s.LastCheck)
	if e != nil || v.Due(last) || !v.Due(last.AddDate(0, 0, 3)) {
		t.Fatal("daily cadence")
	}
	if len(s.History) != 1 || !s.Connected {
		t.Fatal(s)
	}
	dir := filepath.Join(d.root, "GhostBackup", s.Repository)
	inspect := func() map[string]string {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		data := map[string]string{}
		for _, entry := range entries {
			b, e := os.ReadFile(filepath.Join(dir, entry.Name()))
			if e != nil || bytes.Contains(b, []byte("secret")) {
				t.Fatal("plaintext or unreadable")
			}
			data[entry.Name()] = string(b)
		}
		return data
	}
	orig := inspect()
	run("unchanged")
	if len(inspect()) != len(orig) {
		t.Fatal("unchanged wrote data")
	}
	time.Sleep(2 * time.Millisecond)
	write(v.local(names[1]), "new diary")
	run("created")
	after := inspect()
	for name, b := range orig {
		if after[name] != b {
			t.Fatal("overwrote history")
		}
	}
	if len(after) != len(orig)+2 || v.Status().History[0].Changed != 1 {
		t.Fatal("expected one new object and one manifest")
	}
	write(filepath.Join(dir, "partial.snapshot.pending"), "interrupted write")
	run("unchanged")
	saved := d.root
	d.root = t.TempDir()
	run("failed")
	d.root = saved
	if v.Status().LastCheck == "" || v.Status().Result != "failed" {
		t.Fatal("lost receipt")
	}
	d.serial++
	run("failed")
	if !v.Due(last) {
		t.Fatal("failure blocked retry")
	}
	d.serial--
	if err := os.Remove(v.local(names[1])); err != nil {
		t.Fatal(err)
	}
	run("failed")
	out := filepath.Join(t.TempDir(), "recovered")
	recoverOld := func() error { return Recover(dir, v.local(keyFile), s.History[0].ID, out) }
	if e := recoverOld(); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(filepath.Join(out, names[1])); string(b) != "secret diary" || recoverOld() == nil {
		t.Fatal("unsafe restore")
	}
	write(v.local(names[1]), "new diary")
	run("unchanged")
	k, _ := loadKey(v.local(keyFile))
	m, _ := k.manifest(dir, s.History[0].ID)
	write(filepath.Join(dir, m.Objects[names[0]]+".data"), "corrupt")
	run("failed")
	if Recover(dir, v.local(keyFile), m.ID, out+"2") == nil {
		t.Fatal("restored corruption")
	}
}

func TestSecureSpellingAndNesting(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "MixedCase")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if !secure(path) || secure(filepath.Join(root, "mixedcase")) != (runtime.GOOS == "windows") {
		t.Fatal("unexpected case behaviour")
	}
	nested := Vault{state: path}
	if nested.independent(Volume{root: root}) || nested.independent(Volume{root: path}) {
		t.Fatal("accepted overlapping locations")
	}
}

func TestSecureRejectsLinkedParent(t *testing.T) {
	root := t.TempDir()
	path := t.TempDir()
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(path, alias); err != nil {
		t.Skip(err)
	}
	if err := os.Mkdir(filepath.Join(path, "child"), 0700); err != nil {
		t.Fatal(err)
	}
	if secure(alias) || secure(filepath.Join(alias, "child")) {
		t.Fatal("accepted link")
	}
}
