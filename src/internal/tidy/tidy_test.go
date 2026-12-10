package tidy

import (
	"errors"
	"github.com/matthewdeanmartin/ghost/internal/quiet"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func downloads(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Downloads")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	return dir
}
func put(t *testing.T, file, body string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
func body(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func TestTidyBounds(t *testing.T) {
	root := downloads(t)
	from := filepath.Join(root, "a.pdf")
	put(t, from, "abc")
	now := time.Now().Add(48 * time.Hour)
	calls := 0
	fake := func(a, b string) error { calls++; return nil }
	apply := func(src, dst, want string) {
		t.Helper()
		before := calls
		o := Apply(root, []quiet.Move{{From: src, To: dst}}, now, 24*time.Hour, 1, fake)[0]
		if o.Why != want || (calls > before) != (want == "") {
			t.Fatalf("%s → %s: %+v, want %q", src, dst, o, want)
		}
	}
	dest := filepath.Join(root, "one", "a.pdf")
	apply(from, dest, "")
	apply(from, filepath.Join(root, "one", "two", "x"), "")
	apply(from, filepath.Join(root, "one", "two", "three", "x"), "")
	apply(from, filepath.Join(root, "a", "b", "c", "d", "x"), depth)
	apply(from, filepath.Join(root, "x"), "would leave the file where it is")
	apply(from, "../x", escape)
	apply(from, filepath.Join(t.TempDir(), "x"), escape)
	apply(from, root+string(os.PathSeparator)+".."+string(os.PathSeparator)+"outside/x", escape)
	apply(dest, dest, indirect)
	apply(filepath.Dir(dest), dest, irregular)
	for _, n := range []string{".hidden", "~$file", "a.crdownload", "a.PART", "a.partial", "a.download", "a.tmp", "desktop.ini", "Thumbs.db"} {
		src := filepath.Join(root, n)
		put(t, src, "file")
		apply(src, dest, "a partial download or a system file")
	}
	now = time.Now().Add(time.Hour)
	apply(from, dest, "changed too recently")
	now = now.Add(48 * time.Hour)
	put(t, dest, "unmodified")
	apply(from, dest, occupied)
	if body(t, dest) != "unmodified" {
		t.Fatal("overwritten")
	}
}

// Junction creation works without the symbolic-link privilege on Windows.
func TestTidyJunction(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("NTFS junction")
	}
	root := downloads(t)
	outside := filepath.Join(filepath.Dir(root), "outside")
	if err := os.Mkdir(outside, 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", "link", "..\\outside")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	src := filepath.Join(root, "a")
	put(t, src, "file")
	put(t, filepath.Join(outside, "existing"), "outside")
	for _, name := range []string{"existing", "new"} {
		m := quiet.Move{From: src, To: filepath.Join(root, "link", name)}
		o := Apply(root, []quiet.Move{m}, time.Now(), 0, 1, nil)
		if o[0].Why != link {
			t.Fatal(o)
		}
	}
	if body(t, filepath.Join(outside, "existing")) != "outside" || !absent(filepath.Join(outside, "new")) {
		t.Fatal("escaped")
	}
}
func TestTidyLinks(t *testing.T) {
	root := downloads(t)
	src := filepath.Join(root, "a")
	put(t, src, "file")
	outside := t.TempDir()
	alias := filepath.Join(root, "link")
	if err := os.Symlink(outside, alias); err != nil {
		t.Skip(err)
	}
	o := Apply(root, []quiet.Move{{From: src, To: filepath.Join(alias, "x")}, {From: alias, To: filepath.Join(root, "d", "x")}}, time.Now(), 0, 3, nil)
	if o[0].Why != link || o[1].Why != irregular || !absent(filepath.Join(outside, "x")) {
		t.Fatal(o)
	}
}
func TestTidyMoveUndoAndLimit(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("MoveFileW")
	}
	root := downloads(t)
	var moves []quiet.Move
	for _, n := range []string{"a", "b", "c"} {
		src := filepath.Join(root, n)
		put(t, src, n)
		moves = append(moves, quiet.Move{From: src, To: filepath.Join(root, "papers", n)})
	}
	o := Apply(root, moves, time.Now(), 0, 2, nil)
	if !o[0].Done || !o[1].Done || o[2].Why != "today's limit reached" {
		t.Fatal(o)
	}
	put(t, moves[0].From, "replacement")
	if err := moveFile(moves[0].To, moves[0].From); err == nil || body(t, moves[0].From) != "replacement" || body(t, moves[0].To) != "a" {
		t.Fatal("real move overwrote")
	}
	if got := Undo(root, moves[0].From, moves[0].To, nil); got != "something is already at "+moves[0].From {
		t.Fatal(got)
	}
	if err := os.Remove(moves[0].From); err != nil {
		t.Fatal(err)
	}
	for _, m := range moves[:2] {
		count := 0
		if why := Undo(root, m.From, m.To, func(a, b string) error {
			count++
			if a != m.To || b != m.From {
				t.Fatal(a, b)
			}
			return nil
		}); why != "" || count != 1 || body(t, m.From) != filepath.Base(m.From) {
			t.Fatal(why, count)
		}
	}
}
func TestRecordFailureRollsBackAndStops(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("MoveFileW")
	}
	root := downloads(t)
	m := quiet.Move{From: filepath.Join(root, "a"), To: filepath.Join(root, "topic", "a")}
	put(t, m.From, "one")
	o := Recorded(root, []quiet.Move{m, m}, time.Now(), 0, 2, nil, func(string, string) error { return errors.New("disk full") })
	if len(o) != 1 || !strings.Contains(o[0].Why, "disk full") || o[0].Done || !absent(m.To) || body(t, m.From) != "one" {
		t.Fatal(o)
	}
}
