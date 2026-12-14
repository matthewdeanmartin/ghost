package vault

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func readable(t *testing.T) (Vault, Volume) {
	t.Helper()
	d := Volume{ID: "stick", root: t.TempDir(), FreeMiB: 512, serial: 12}
	v := Vault{state: t.TempDir(), list: func() []Volume { return []Volume{d} }}
	if err := v.Enroll(d.ID, false); err != nil {
		t.Fatal(err)
	}
	return v, d
}
func TestReadableIdentity(t *testing.T) {
	v, d := readable(t)
	if _, err := os.Stat(v.local(keyFile)); !os.IsNotExist(err) {
		t.Fatal("unexpected recovery key")
	}
	for _, name := range names[:2] {
		if err := os.WriteFile(v.local(name), []byte("original"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{"created", "unchanged"} {
		if got, err := v.Run(); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	s := v.Status()
	if s.Encrypted || len(s.History) != 1 {
		t.Fatal(s)
	}
	dir := filepath.Join(d.root, "GhostBackup", s.Repository)
	doc := filepath.Join(dir, "Identity", s.History[0].ID, names[1])
	if b, err := os.ReadFile(doc); err != nil || string(b) != "original" {
		t.Fatal("not directly readable")
	}
	if err := os.WriteFile(v.local(names[0]), []byte("updated"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Run(); err != nil || got != "created" {
		t.Fatal(got, err)
	}
	out := filepath.Join(t.TempDir(), "family")
	if err := Recover(dir, "", "latest", out); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(out, names[1])); err != nil || string(b) != "original" {
		t.Fatal("lost reused file")
	}
	if err := os.WriteFile(doc, []byte("damaged!"), 0600); err != nil {
		t.Fatal(err)
	}
	if Recover(dir, "", "latest", out+"2") == nil {
		t.Fatal("accepted corruption")
	}
}

func TestHousehold(t *testing.T) {
	v, d := readable(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	roots := []sourceRoot{{"Desktop", t.TempDir()}, {"Downloads", t.TempDir()}}
	path := filepath.Join(roots[0].path, "family.pdf")
	check(os.WriteFile(path, []byte("first"), 0600))
	check(os.WriteFile(filepath.Join(roots[1].path, "export.zip"), []byte("data"), 0600))
	for _, name := range []string{"user manual.pdf", "disk.ISO", "setup.exe", "package.MSI", "setup.zip", "driver-archive.zip", "program.7z", "private-key.txt", "archive.iso.gz", "passwords.csv"} {
		if category(name) != "" {
			t.Fatal(name)
		}
		check(os.WriteFile(filepath.Join(roots[1].path, name), []byte("ignore"), 0600))
	}
	calls := 0
	advise := func(_ context.Context, g FileGroup) string {
		calls++
		if len(g.Items) > 0 {
			t.Fatal("leaked names")
		}
		return "protect"
	}
	run := func() { t.Helper(); check(v.household(context.Background(), true, false, advise, roots)) }
	run()
	c := v.Coverage()
	if len(c.Groups) != 2 || calls != 1 || c.Groups[0].Saved != 0 || c.Groups[1].Count != 1 || c.Groups[1].Advice != "protect" {
		t.Fatalf("%+v", c)
	}
	check(v.household(context.Background(), true, true, advise, roots))
	if calls != 1 {
		t.Fatal("repeated scheduled review")
	}
	if v.Choose("../bad", "include") == nil || v.Choose(c.Groups[1].ID, "include") == nil {
		t.Fatal("accepted blind inclusion")
	}
	check(v.Choose(c.Groups[0].ID, "include"))
	check(v.Choose(c.Groups[1].Items[0].ID, "include"))
	run()
	base := filepath.Join(d.root, "GhostBackup", v.Status().Repository, "Files")
	copies := func() []string {
		matches, err := filepath.Glob(filepath.Join(base, "*", "Desktop", "family.pdf"))
		check(err)
		return matches
	}
	if len(copies()) != 1 || v.Coverage().Groups[1].Saved != 1 {
		t.Fatal(v.Coverage())
	}
	first := copies()[0]
	run()
	if len(copies()) != 1 {
		t.Fatal("rewrote unchanged source")
	}
	check(os.WriteFile(path, []byte("new version"), 0600))
	run()
	if len(copies()) != 2 {
		t.Fatal("lost a generation")
	}
	check(os.Remove(path))
	run()
	if b, err := os.ReadFile(first); err != nil || string(b) != "first" || len(copies()) != 2 {
		t.Fatal("propagated deletion")
	}
}

func TestEncryptedNeverWritesReadableFiles(t *testing.T) {
	d := Volume{ID: "stick", root: t.TempDir(), serial: 1, FreeMiB: 512}
	v := Vault{state: t.TempDir(), list: func() []Volume { return []Volume{d} }}
	if err := v.Enroll(d.ID, true); err != nil {
		t.Fatal(err)
	}
	if !v.Status().Encrypted || v.household(context.Background(), true, false, nil, nil) == nil {
		t.Fatal("unsafe fallback")
	}
}

func TestArchivePolicyOverridesSavedChoices(t *testing.T) {
	v, d := readable(t)
	roots := []sourceRoot{{"Desktop", t.TempDir()}}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"family.pdf", "AccountDataExport.CSV", "personal-backup.zip"} {
		check(os.WriteFile(filepath.Join(roots[0].path, name), []byte("fixture"), 0600))
	}
	run := func(copyFiles bool) { check(v.household(context.Background(), copyFiles, false, nil, roots)) }
	run(false)
	for _, g := range v.Coverage().Groups {
		for _, item := range g.Items {
			check(v.Choose(item.ID, "include"))
		}
	}
	check(v.Choose("archive-policy", "skip"))
	run(true)
	run(true)
	c := v.Coverage()
	if !c.ExcludeArchives || len(c.Groups) != 1 || c.Groups[0].Saved != 1 || !archivePath(filepath.Join("Takeout", "photos", "a.png")) {
		t.Fatal(c)
	}
	names, err := filepath.Glob(filepath.Join(d.root, "GhostBackup", "*", "Files", "*", "Desktop", "*"))
	check(err)
	if len(names) != 1 || filepath.Base(names[0]) != "family.pdf" {
		t.Fatal(names)
	}
	check(v.Choose("archive-policy", "review"))
	run(false)
	if len(v.Coverage().Groups) != 3 {
		t.Fatal("missing groups")
	}
}

func TestCategoryScopeAndExclusion(t *testing.T) {
	v, d := readable(t)
	roots := []sourceRoot{{"Desktop", t.TempDir()}, {"Documents", t.TempDir()}, {"Downloads", t.TempDir()}}
	for _, root := range roots {
		must(t, create(filepath.Join(root.path, "letter.docx"), []byte("v1")))
	}
	run := func(write bool) { t.Helper(); must(t, v.household(context.Background(), write, false, nil, roots)) }
	run(false)
	first := v.Coverage()
	if v.Category("Documents", "skip", "stale") == nil {
		t.Fatal("accepted stale revision")
	}
	must(t, v.Choose(first.Revision, "approve-list"))
	must(t, v.Category("Documents", "skip", v.Coverage().Revision))
	must(t, v.Choose(v.Coverage().Revision, "approve-list"))
	run(true)
	for _, g := range v.Coverage().Groups {
		if g.Saved != 0 || g.Policy != "skip" {
			t.Fatal("category exclusion failed", g)
		}
		if v.Choose(g.Items[0].ID, "include-high") == nil {
			t.Fatal("overrode exclusion")
		}
	}
	must(t, v.Category("Documents", "review", v.Coverage().Revision))
	run(true)
	for _, g := range v.Coverage().Groups {
		if (g.Saved == 1) != (g.Folder != "Downloads") {
			t.Fatal("lost previous rules", g)
		}
	}
	for _, root := range roots {
		must(t, create(filepath.Join(root.path, "later.docx"), []byte("v2")))
	}
	must(t, v.Category("Documents", "high", v.Coverage().Revision))
	run(true)
	for _, g := range v.Coverage().Groups {
		if g.Folder == "Downloads" && g.Saved != 0 || g.Folder != "Downloads" && g.Saved != 2 {
			t.Fatal("wrong category scope", g)
		}
	}
	must(t, v.Category("Documents", "skip", v.Coverage().Revision))
	must(t, os.WriteFile(filepath.Join(roots[0].path, "letter.docx"), []byte("changed"), 0600))
	run(true)
	copies, e := filepath.Glob(filepath.Join(d.root, "GhostBackup", "*", "Files", "*", "Desktop", "letter.docx"))
	must(t, e)
	if len(copies) != 1 {
		t.Fatal("expected exactly the earlier version")
	}
}
