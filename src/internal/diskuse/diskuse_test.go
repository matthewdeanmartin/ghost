package diskuse

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func write(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A small volume: a user profile with a fat temp folder, a system folder that
// must not be entered, someone else's profile, and a pagefile at the root.
func tree(t *testing.T) (root, home string) {
	root = t.TempDir()
	home = filepath.Join(root, "Users", "me")
	write(t, filepath.Join(home, "AppData", "Local", "Temp", "big.bin"), 3<<20)
	write(t, filepath.Join(home, "AppData", "Local", "Temp", "small.bin"), 1<<20)
	write(t, filepath.Join(home, "Downloads", "iso.bin"), 2<<20)
	write(t, filepath.Join(root, "Windows", "System32", "huge.bin"), 9<<20)
	write(t, filepath.Join(root, "Users", "someone", "secret.bin"), 9<<20)
	write(t, filepath.Join(root, "Users", "Public", "shared.bin"), 1<<20)
	write(t, filepath.Join(root, "pagefile.sys"), 5<<20)
	return root, home
}

func find(ds []Dir, base string) *Dir {
	for i := range ds {
		if filepath.Base(ds[i].Path) == base {
			return &ds[i]
		}
		if d := find(ds[i].Children, base); d != nil {
			return d
		}
	}
	return nil
}

func TestScanAddsUpAndStaysOutOfOfflimits(t *testing.T) {
	root, home := tree(t)
	r := Scan(context.Background(), root, Options{Skip: Offlimits(root, home)})
	if r.Stopped != "" {
		t.Fatalf("stopped: %s", r.Stopped)
	}
	// me (6 MB) + Public (1 MB) + pagefile (5 MB). Not Windows, not someone.
	if want := int64(12 << 20); r.Bytes != want {
		t.Errorf("total %d, want %d", r.Bytes, want)
	}
	if find(r.Top, "Windows") != nil || find(r.Top, "someone") != nil {
		t.Error("an off-limits folder was measured")
	}
	if len(r.Skipped) != 2 {
		t.Errorf("skipped %v, want Windows and someone", r.Skipped)
	}
	if tmp := find(r.Top, "Temp"); tmp == nil || tmp.Bytes != 4<<20 || tmp.Files != 2 {
		t.Errorf("Temp: %+v", tmp)
	}
	if len(r.System) != 1 || r.System[0].Name != "pagefile.sys" {
		t.Errorf("system files: %+v", r.System)
	}
}

func TestBudgetsStopTheScanAndSaySo(t *testing.T) {
	root, home := tree(t)
	r := Scan(context.Background(), root, Options{MaxEntries: 3, Skip: Offlimits(root, home)})
	if r.Stopped != "entries" || r.Entries > 3 {
		t.Errorf("entry budget: stopped %q after %d", r.Stopped, r.Entries)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r := Scan(ctx, root, Options{}); r.Stopped != "cancelled" {
		t.Errorf("cancelled scan: stopped %q", r.Stopped)
	}
	now = func() time.Time { return time.Now().Add(time.Hour) }
	r = Scan(context.Background(), root, Options{MaxTime: time.Minute})
	now = time.Now
	if r.Stopped != "time" {
		t.Errorf("time budget: stopped %q", r.Stopped)
	}
	r = Scan(context.Background(), root, Options{MaxDepth: 1})
	if r.TooDeep == 0 || find(r.Top, "AppData") != nil {
		t.Errorf("depth budget: too deep %d", r.TooDeep)
	}
	if !strings.Contains(Report(r, nil), "past the depth limit") {
		t.Error("the report hides that the depth limit was hit")
	}
}

// A junction or symlink is never followed: a loop must not be walked, and a
// link to another drive must not be counted as this one.
func TestLinksAreNotFollowed(t *testing.T) {
	root, home := tree(t)
	link := filepath.Join(home, "loop")
	if err := os.Symlink(root, link); err != nil {
		t.Skipf("cannot make a symlink here: %v", err)
	}
	r := Scan(context.Background(), root, Options{Skip: Offlimits(root, home)})
	if r.Bytes != 12<<20 || r.Stopped != "" {
		t.Errorf("followed the link: %d bytes, stopped %q", r.Bytes, r.Stopped)
	}
}

func TestGrewNamesTheFolderNotItsAncestors(t *testing.T) {
	root, home := tree(t)
	o := Options{Skip: Offlimits(root, home), ShowDepth: 5}
	prev := Scan(context.Background(), root, o)
	write(t, filepath.Join(home, "AppData", "Local", "Temp", "grown.bin"), minChange+1<<20)
	cur := Scan(context.Background(), root, o)
	cs := Grew(prev, cur)
	if len(cs) != 1 || filepath.Base(cs[0].Path) != "Temp" {
		t.Fatalf("changes: %+v", cs)
	}
	rep := Report(cur, &prev)
	if !strings.Contains(rep, "Changed since the last scan") || !strings.Contains(rep, "Temp") {
		t.Errorf("report:\n%s", rep)
	}
	// The pagefile did not change, and was reported before: not again.
	if strings.Contains(rep, "pagefile.sys") {
		t.Errorf("unchanged pagefile relitigated:\n%s", rep)
	}
	if !strings.Contains(Report(cur, nil), "pagefile.sys 5 MB") {
		t.Error("first scan does not say what the pagefile weighs")
	}
}

func TestOfflimits(t *testing.T) {
	skip := Offlimits(`C:\`, `C:\Users\me`)
	for p, want := range map[string]bool{
		`C:\Windows`: true, `C:\windows`: true, `C:\Program Files (x86)`: true, `C:\ProgramData\Microsoft`: true,
		`C:\$Recycle.Bin`: true, `C:\Users\someone`: true, `C:\Users\Default`: true,
		`C:\Users\me`: false, `C:\Users\Public`: false, `C:\ProgramData`: false, `C:\ProgramData\Docker`: false,
		`C:\Users\me\Windows`: false, `C:\tools`: false,
	} {
		if skip(p) != want {
			t.Errorf("%s: skip=%t, want %t", p, !want, want)
		}
	}
}
