package vault

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/store"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestDestinations(t *testing.T) {
	a := Volume{ID: "a", Drive: "A:", serial: 10, capacity: 8000000000, FreeMiB: 128, root: t.TempDir()}
	b := Volume{ID: "b", Drive: "B:", serial: 11, capacity: 9000000000, FreeMiB: 128, root: t.TempDir()}
	devices := []Volume{a, b}
	root := Vault{state: t.TempDir(), list: func() []Volume { return devices }}
	must(t, create(root.local("backup-destinations.pending.json"), []byte(`{"version":1,"destinations":[{"name":"Travel","volumeSerial":"0000000A","volumeBytes":8000000000,"protection":"password","priority":"high","fit":"skip-oversize","reserveMiB":16,"automatic":false}]}`)))
	s, e := root.Dashboard("", false)
	must(t, e)
	if len(s.Volumes) != 2 || s.Volumes[0].Suggestion != "Travel" {
		t.Fatal(s)
	}
	if root.Register("a", "", "readable", "high", "", 16, false, false) == nil {
		t.Fatal("downgraded policy")
	}
	const pass = "a fictional password"
	must(t, root.Register("a", "", "password", "high", pass, 16, false, false))
	must(t, root.Register("b", "Desk", "readable", "all", "", 16, false, false))
	if _, e = root.Select(""); e == nil {
		t.Fatal("ambiguous destination")
	}
	s, e = root.Dashboard("", false)
	must(t, e)
	if len(s.Destinations) != 2 || !s.Password || !s.HighOnly || s.Automatic || !s.Connected {
		t.Fatal(s)
	}
	v, e := root.Select(s.Repository)
	must(t, e)
	for _, n := range names[:2] {
		must(t, create(root.local(n), []byte("private fixture")))
	}
	if _, e = v.Run(); e == nil {
		t.Fatal("missing password")
	}
	if _, e = v.Unlock("wrong"); e == nil {
		t.Fatal("wrong password")
	}
	v, e = v.Unlock(pass)
	must(t, e)
	db, e := store.Open(root.local("ghost.db"))
	must(t, e)
	must(t, db.Close())
	for _, want := range []string{"created", "unchanged"} {
		got, e := v.Run()
		must(t, e)
		if got != want {
			t.Fatal(got)
		}
	}
	roots := []sourceRoot{{"Desktop", t.TempDir()}}
	file := filepath.Join(roots[0].path, "original.docx")
	must(t, create(file, []byte("personal document")))
	run := func(copy bool) { t.Helper(); must(t, v.household(context.Background(), copy, false, nil, roots)) }
	run(false)
	reviewed := v.Coverage().Revision
	must(t, v.Choose(reviewed, "approve-list"))
	if v.Choose(reviewed, "approve-list") == nil {
		t.Fatal("accepted a stale proposal")
	}
	must(t, create(filepath.Join(roots[0].path, "later.docx"), []byte("not approved")))
	must(t, create(filepath.Join(roots[0].path, "training.docx"), []byte("replaceable")))
	run(true)
	if v.Coverage().Groups[0].Saved != 1 {
		t.Fatal(v.Coverage())
	}
	dir := filepath.Join(a.root, "GhostBackup", s.Repository)
	if _, e = os.Stat(filepath.Join(dir, "Files")); !os.IsNotExist(e) {
		t.Fatal("plaintext files")
	}
	old, e := Preview(dir, pass, "latest")
	must(t, e)
	if old.Incomplete || len(old.Files) != 1 {
		t.Fatal("bad preview")
	}
	must(t, os.WriteFile(file, []byte("new revision"), 0600))
	run(true)
	current, e := Preview(dir, pass, "latest")
	must(t, e)
	for _, plan := range []RestorePlan{old, current} {
		out := filepath.Join(t.TempDir(), "fresh")
		must(t, plan.Extract(out, "all"))
		data, e := os.ReadFile(filepath.Join(out, "Desktop", "original.docx"))
		must(t, e)
		if plan.Files[0] != "Desktop/original.docx" || len(plan.batches) == 2 && string(data) != "personal document" || len(plan.batches) == 3 && string(data) != "new revision" {
			t.Fatal("wrong revision")
		}
		if plan.Extract(out, "all") == nil {
			t.Fatal("overwrote restore")
		}
		if _, e = os.Stat(filepath.Join(out, "Identity", "ghost.db")); e != nil {
			t.Fatal(e)
		}
		if _, e = os.Stat(filepath.Join(out, "Identity", names[1])); e != nil {
			t.Fatal(e)
		}
	}
	onDisk, e := root.Dashboard(v.profile.Repo, false)
	must(t, e)
	if onDisk.Contents.Files != 1 || onDisk.Contents.Versions != 2 || onDisk.Contents.Bytes <= 0 || onDisk.Contents.LastFiles == "" || onDisk.Contents.Partial {
		t.Fatal(onDisk.Contents)
	}
	desk := s.Destinations[1].ID
	s, e = root.Dashboard(desk, false)
	must(t, e)
	if len(s.Coverage.Groups) != 0 || s.LastCheck != "" {
		t.Fatal("shared ledger")
	}
	devices[0].Drive, devices[1].Drive = "B:", "A:"
	if v.Status().Drive != "B:" {
		t.Fatal("used stale letter")
	}
	devices = append(devices, a)
	if v.Status().Connected {
		t.Fatal("duplicate serial")
	}
	devices = devices[:2]
	if runtime.GOOS == "windows" {
		must(t, root.Configure(v.profile.Repo, "enable", pass, false))
		must(t, root.Configure(desk, "enable", "", true))
		first, e := root.Next(time.Now().Add(48 * time.Hour))
		must(t, e)
		second, e := root.Next(time.Now().Add(48 * time.Hour))
		must(t, e)
		if first.profile.Repo == second.profile.Repo || first.password != pass {
			t.Fatal("rotation or DPAPI")
		}
		must(t, root.Configure(v.profile.Repo, "disable", "", true))
	}
	const replacement = "another fictional password"
	must(t, root.ChangePassword(v.profile.Repo, pass, replacement))
	if _, e = v.Run(); e == nil {
		t.Fatal("stale credential still active")
	}
	v, e = root.Select(v.profile.Repo)
	must(t, e)
	if _, e = v.Unlock(pass); e == nil {
		t.Fatal("old password unlocked new writes")
	}
	v, e = v.Unlock(replacement)
	must(t, e)
	got, e := v.Run()
	must(t, e)
	if got != "created" {
		t.Fatal(got)
	}
	run(true)
	rotated, e := Preview(dir, replacement, "latest")
	must(t, e)
	if len(rotated.Files) != 1 || rotated.Identity == "" || !rotated.Incomplete {
		t.Fatal("rotation failed")
	}
	must(t, rotated.Extract(filepath.Join(t.TempDir(), "selected"), rotated.Files[0]))
	must(t, os.Remove(old.batches[1].File))
	broken, e := Preview(dir, pass, "latest")
	must(t, e)
	if !broken.Incomplete || v.Status().Problem == "" {
		t.Fatal("gap hidden")
	}
}
func TestFitAndExclusions(t *testing.T) {
	v, d := readable(t)
	d.FreeMiB = 26
	v.list = func() []Volume { return []Volume{d} }
	roots := []sourceRoot{{"Documents", t.TempDir()}}
	for _, name := range []string{"worktree", "project", "node_modules", "bare.git", "venv"} {
		folder := filepath.Join(roots[0].path, name)
		must(t, os.Mkdir(folder, 0700))
		if name == "worktree" {
			must(t, create(filepath.Join(folder, ".git"), []byte("gitdir: elsewhere")))
		}
		if name == "project" {
			must(t, os.Mkdir(filepath.Join(folder, ".git"), 0700))
		}
		must(t, create(filepath.Join(folder, "original.docx"), []byte("excluded")))
	}
	for i, n := range []int{12, 6, 3, 1} {
		must(t, create(filepath.Join(roots[0].path, string(rune('a'+i))+".docx"), make([]byte, n<<20)))
	}
	run := func(copy bool) { must(t, v.household(context.Background(), copy, false, nil, roots)) }
	run(false)
	g := v.Coverage().Groups[0]
	if g.Count != 4 {
		t.Fatal(g)
	}
	must(t, v.Choose(g.ID, "include"))
	must(t, v.Choose(g.ID, "high"))
	for _, item := range g.Items {
		if item.Name == "d.docx" {
			must(t, v.Choose(item.ID, "normal"))
		}
	}
	run(true)
	c := v.Coverage()
	if c.Groups[0].Saved != 2 || c.Skipped != 2 || c.SkippedBytes != 13<<20 {
		t.Fatal(c)
	}
	for _, item := range c.Groups[0].Items {
		if item.Saved != (item.Name == "b.docx" || item.Name == "c.docx") {
			t.Fatal(item)
		}
	}
}
func TestLegacyAndUnsafePaths(t *testing.T) {
	v, d := readable(t)
	old := v.Status().Repository
	d.serial++
	d.ID = "another"
	d.root = t.TempDir()
	list := v.list
	v.list = func() []Volume { return append(list(), d) }
	must(t, v.Register(d.ID, "Next", "readable", "all", "", 16, false, false))
	for range []int{1, 2} {
		s, e := v.Dashboard(old, true)
		must(t, e)
		if !s.Connected || s.Repository != old || len(s.Destinations) != 2 {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"../a", "Documents/../a", "Desktop/x:y", "Desktop/x.", "Desktop/a\\b", "/abs", "other/a", "Documents/a//b"} {
		if validEntry("Files", s) {
			t.Fatal(s)
		}
	}
}

func TestBackUpNow(t *testing.T) {
	d := Volume{ID: "usb", serial: 34, capacity: 8000000000, FreeMiB: 128, root: t.TempDir()}
	root := Vault{state: t.TempDir(), list: func() []Volume { return []Volume{d} }}
	for _, name := range names[:2] {
		must(t, create(root.local(name), []byte("fixture")))
	}
	remember := runtime.GOOS == "windows"
	const pass = "fictional password"
	must(t, root.Register(d.ID, "Test", "password", "high", pass, 16, false, remember))
	v, e := root.Select("")
	must(t, e)
	id := v.profile.Repo
	if remember {
		if !v.Status().Remembered || v.Status().Automatic {
			t.Fatal("password coupled to schedule")
		}
		must(t, root.Configure(id, "enable", "", false))
		must(t, root.Configure(id, "disable", "", true))
		v, e = root.Select(id)
		must(t, e)
		v, e = v.Unlock("")
	} else {
		v, e = v.Unlock(pass)
	}
	must(t, e)
	roots := []sourceRoot{{"Desktop", t.TempDir()}}
	for i := 0; i < 53; i++ {
		must(t, create(filepath.Join(roots[0].path, fmt.Sprintf("file-%d.docx", i)), []byte("test")))
	}
	must(t, v.household(context.Background(), false, false, nil, roots))
	must(t, v.Choose(v.Coverage().Revision, "approve-list"))
	var progress []int
	result := v.manual(context.Background(), roots, func(s ManualStatus) {
		progress = append(progress, s.Copied)
		if _, e := v.Run(); e == nil {
			t.Fatal("duplicate writer allowed")
		}
	})
	if result.Failed || result.Copied != 53 || result.Remaining != 0 || fmt.Sprint(progress) != "[0 24 48]" {
		t.Fatal(result, progress)
	}
	result = v.manual(context.Background(), roots, func(ManualStatus) {})
	if result.Failed || result.Copied != 0 || result.Remaining != 0 {
		t.Fatal(result)
	}
	if remember {
		must(t, root.Configure(id, "forget", "", false))
		v, e = root.Select(id)
		must(t, e)
		if _, e = v.Unlock(""); e == nil || v.Status().Remembered {
			t.Fatal("credential still usable")
		}
	}
}

func TestOutboundBackupSecrets(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("DPAPI")
	}
	a := Volume{ID: "a", Drive: "A:", serial: 10, capacity: 8000000000, FreeMiB: 128, root: t.TempDir()}
	root := Vault{state: t.TempDir(), list: func() []Volume { return []Volume{a} }}
	pass := `a "fictional" <backup> phrase`
	must(t, root.Register("a", "test", "password", "high", pass, 16, false, true))
	root.list = nil // Preflight must work with the drive unplugged.
	prompt, err := json.Marshal("chat: " + pass + " here")
	must(t, err)
	if root.AllowsOutbound(prompt) || root.AllowsOutbound([]byte(pass)) || !root.AllowsOutbound([]byte("ordinary text")) {
		t.Fatal("password preflight")
	}
	must(t, os.WriteFile(root.local(registryFile), []byte("{"), 0600))
	if root.AllowsOutbound([]byte("ordinary text")) {
		t.Fatal("failed open")
	}
}
