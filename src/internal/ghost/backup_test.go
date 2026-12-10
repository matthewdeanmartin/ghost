package ghost

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/marker"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func gitTest(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", args[0], err, out)
	}
	return strings.TrimSpace(string(out))
}
func writeBackupFixture(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func backupGhost(t *testing.T) *Ghost {
	t.Helper()
	c := config.Default()
	c.Realm = config.RealmProd
	c.StateDir = t.TempDir()
	c.Backup.Dir = t.TempDir()
	c.Backup.Enabled = true
	gitTest(t, c.Backup.Dir, "init", "--quiet")
	for _, n := range []string{"days.md", "buddha_nature.md", "digest.md", "digests.md", "config.local.json", "days.md.bak"} {
		writeBackupFixture(t, filepath.Join(c.StateDir, n), "test "+n+"\n")
	}
	for _, d := range []string{"mail", "tls", "run"} {
		dir := filepath.Join(c.StateDir, d)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		writeBackupFixture(t, filepath.Join(dir, "private"), "excluded")
	}
	st, err := store.Open(c.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.StartRun(context.Background(), "test-run", "manual"); err != nil {
		t.Fatal(err)
	}
	return &Ghost{Cfg: c, Store: st, currentRun: "test-run", Log: t.Logf}
}
func TestPrivateBackupLocalCommit(t *testing.T) {
	ctx := context.Background()
	g := backupGhost(t)
	d := g.Cfg.Backup.Dir
	writeBackupFixture(t, filepath.Join(d, "unrelated.txt"), "operator file")
	if part, err := g.backupSelf(ctx, "test-model"); part != "" || err != nil {
		t.Fatal(part, err)
	}
	files := gitTest(t, d, "ls-tree", "--name-only", "HEAD")
	if files != "buddha_nature.md\ndays.md\ndigest.md\ndigests.md\nghost.db" {
		t.Fatal(files)
	}
	for _, n := range []string{"mail", "tls", "run", "config.local.json", "days.md.bak"} {
		if _, err := os.Stat(filepath.Join(d, n)); !os.IsNotExist(err) {
			t.Fatal(n, err)
		}
	}
	for _, n := range []string{"buddha_nature.md", "days.md", "digest.md", "digests.md"} {
		if got := gitTest(t, d, "show", "HEAD:"+n); got != "test "+n {
			t.Fatal(n, got)
		}
	}
	log := gitTest(t, d, "log", "-1", "--format=%an|%cn|%ae|%ce%n%B")
	if log != "test-model|test-model|ghost@localhost.invalid|ghost@localhost.invalid\ntest-run: 5 file(s) changed\n\nDiary by test-model." {
		t.Fatal(log)
	}
	snap := filepath.Join(d, "ghost.db")
	snapshotCount := func() int {
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(snap)+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var n int
		if err := db.QueryRow("SELECT count(*) FROM run").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if snapshotCount() != 1 {
		t.Fatal("incomplete snapshot")
	}
	if err := g.Store.StartRun(ctx, "second", "manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := g.backupSelf(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if snapshotCount() != 1 || gitTest(t, d, "rev-list", "--count", "HEAD") != "1" {
		t.Fatal("early snapshot or empty commit")
	}
	path := filepath.Join(g.Cfg.RunDir(), "backup.json")
	var clock backupTimes
	if err := marker.Read(path, &clock); err != nil {
		t.Fatal(err)
	}
	clock.Snapshot = time.Now().Add(-25 * time.Hour)
	if err := marker.Write(path, clock); err != nil {
		t.Fatal(err)
	}
	if _, err := g.backupSelf(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if snapshotCount() != 2 || gitTest(t, d, "log", "-1", "--format=%an") != "go" {
		t.Fatal("daily snapshot or Go byline missing")
	}
}
func TestWakeBacksUpTheDiaryItWrote(t *testing.T) {
	for _, reflection := range []bool{true, false} {
		var asked []string
		g, _ := noteGhost(t, "note: The readings are in.\ndiary: I kept today's measurements.", &asked)
		g.Cfg.Realm = config.RealmProd
		g.Cfg.Backup.Enabled = true
		g.Cfg.Backup.Dir = t.TempDir()
		g.Cfg.Reflection.Enabled = reflection
		gitTest(t, g.Cfg.Backup.Dir, "init", "--quiet")
		if _, err := g.Run(context.Background(), "manual"); err != nil {
			t.Fatal(err)
		}
		want := "go"
		if reflection {
			want = "fake-weights"
		}
		if author := gitTest(t, g.Cfg.Backup.Dir, "log", "-1", "--format=%an"); author != want {
			t.Fatalf("diary author %q, want %q", author, want)
		}
		diary, err := os.ReadFile(g.Cfg.DiaryPath())
		if err != nil {
			t.Fatal(err)
		}
		copy, err := os.ReadFile(filepath.Join(g.Cfg.Backup.Dir, "days.md"))
		if err != nil || !bytes.Equal(diary, copy) {
			t.Fatal("backup missed today's diary", err)
		}
	}
}
func TestBackupOversize(t *testing.T) {
	g := backupGhost(t)
	db, err := sql.Open("sqlite", g.Cfg.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("CREATE TABLE padding(b BLOB); INSERT INTO padding VALUES(zeroblob(62914560))"); err != nil {
		t.Fatal(err)
	}
	var logs []string
	g.Log = func(f string, a ...any) { logs = append(logs, fmt.Sprintf(f, a...)) }
	if _, err := g.backupSelf(context.Background(), "go"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(g.Cfg.Backup.Dir, "ghost.db")); !os.IsNotExist(err) || !strings.Contains(strings.Join(logs, "\n"), "over 50 MB; not copied") {
		t.Fatal(err, logs)
	}
}
func TestBackupSkipsRealms(t *testing.T) {
	for _, tc := range []string{"canary", "replay", "disabled"} {
		t.Run(tc, func(t *testing.T) {
			g := backupGhost(t)
			switch tc {
			case "canary":
				g.Cfg.Realm = config.RealmCanary
			case "replay":
				g.Simulated.Name = "test"
			case "disabled":
				g.Cfg.Backup.Enabled = false
			}
			g.Git = func(context.Context, string, string, []string, ...string) (string, error) {
				t.Fatal("git called")
				return "", nil
			}
			g.backup(context.Background(), "test")
			if _, err := os.Stat(filepath.Join(g.Cfg.Backup.Dir, "days.md")); !os.IsNotExist(err) {
				t.Fatal(err)
			}
		})
	}
}
func TestBackupDirectoryBoundaries(t *testing.T) {
	g := backupGhost(t)
	ctx := context.Background()
	dir := t.TempDir()
	g.Cfg.Backup.Dir = dir
	_, err := g.backupSelf(ctx, "go")
	if err == nil || !strings.Contains(err.Error(), "is not a git repository; run 'git init' there first") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "days.md")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, d := range []string{g.Cfg.StateDir, filepath.Join(g.Cfg.StateDir, "nested")} {
		os.MkdirAll(d, 0700)
		g.Cfg.Backup.Dir = d
		if _, err := g.backupSelf(ctx, "go"); err == nil || !strings.Contains(err.Error(), "overlaps") {
			t.Fatal(d, err)
		}
	}
	repo := t.TempDir()
	if err := os.Mkdir(filepath.Join(repo, "src"), 0700); err != nil {
		t.Fatal(err)
	}
	writeBackupFixture(t, filepath.Join(repo, "src", "go.mod"), "module github.com/matthewdeanmartin/ghost\r\n")
	g.Cfg.Backup.Dir = repo
	if _, err := g.backupSelf(ctx, "go"); err == nil || !strings.Contains(err.Error(), "overlaps") {
		t.Fatal(err)
	}
}
func TestBackupRefusesRedirectedWorkTreeAndStagedFiles(t *testing.T) {
	ctx := context.Background()
	g := backupGhost(t)
	dir := g.Cfg.Backup.Dir
	writeBackupFixture(t, filepath.Join(dir, "operator.txt"), "unrelated staging")
	gitTest(t, dir, "add", "operator.txt")
	if _, err := g.backupSelf(ctx, "go"); err == nil || !strings.Contains(err.Error(), "unrelated staged") {
		t.Fatal(err)
	}
	gitTest(t, dir, "rm", "--cached", "operator.txt")
	gitTest(t, dir, "config", "core.worktree", t.TempDir())
	if _, err := g.backupSelf(ctx, "go"); err == nil || !strings.Contains(err.Error(), "working copy differs") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "days.md")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
func TestBackupVisibility(t *testing.T) {
	const remote = "https://github.com/example/diary.git"
	const private = `{"full_name":"example/diary","private":true,"visibility":"private"}`
	for _, tc := range []struct {
		name, dest, reply string
		status            int
		push, letter      bool
	}{
		{"private", remote, private, 200, true, false},
		{"ssh", "git@github.com:example/diary.git", private, 200, true, false},
		{"malformed", remote, "[", 200, false, false},
		{"public", remote, `{"full_name":"example/diary","private":false,"visibility":"public"}`, 200, false, true},
		{"404", remote, "", 404, false, false},
		{"server error", remote, "", 500, false, false},
		{"wrong repo", remote, strings.ReplaceAll(private, "diary", "other"), 200, false, false},
		{"internal", remote, strings.Replace(private, `"visibility":"private"`, `"visibility":"internal"`, 1), 200, false, false},
		{"missing flag", remote, `{"full_name":"example/diary","visibility":"private"}`, 200, false, false},
		{"redirect", remote, private, 302, false, false},
		{"other host", "https://example.invalid/group/repo.git", private, 200, false, false},
		{"multiple", remote + "\n" + remote, private, 200, false, false},
		{"timeout", remote, "", 200, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := &Ghost{Cfg: config.Default()}
			g.Cfg.Backup.Dir = t.TempDir()
			ctx := context.Background()
			t.Setenv("GHOST_BACKUP_GITHUB_TOKEN", "test-token")
			requests := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.URL.Path != "/repos/example/diary" || r.UserAgent() != "ghost" || r.Header.Get("Accept") != "application/vnd.github+json" || r.Header.Get("Authorization") != "Bearer test-token" || len(r.Header) != 3 {
					t.Error("unexpected request or headers")
				}
				if tc.name == "timeout" {
					<-r.Context().Done()
					return
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.reply)
			}))
			defer srv.Close()
			g.GitHubBaseURL = srv.URL
			pushes := 0
			g.Git = func(ctx context.Context, d, input string, env []string, args ...string) (string, error) {
				switch {
				case args[len(args)-1] == "origin":
					return tc.dest, nil
				case args[len(args)-1] == "-v":
					if !strings.Contains(strings.Join(env, "\n"), "GIT_CONFIG_VALUE_1="+tc.dest+"\n") {
						t.Fatal("destination not pinned")
					}
					return "ghost-confirmed-backup\t" + tc.dest + " (push)\n", nil
				case args[len(args)-1] == "HEAD":
					pushes++
					return "", nil
				}
				t.Fatalf("unexpected git: %v", args)
				return "", nil
			}
			if tc.name == "timeout" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 250*time.Millisecond)
				defer cancel()
			}
			part, _ := g.pushBackup(ctx, g.Cfg.Backup.Dir)
			if (part == publicBackup) != tc.letter || (pushes == 1) != tc.push {
				t.Fatal(part, pushes)
			}
			if (requests == 0) != (tc.name == "multiple" || tc.name == "other host") {
				t.Fatal(requests)
			}
		})
	}
}
func TestBackupActualPushDestinationAndDailyLimit(t *testing.T) {
	g := backupGhost(t)
	d := g.Cfg.Backup.Dir
	g.Cfg.Backup.Push = true
	gitTest(t, d, "remote", "add", "origin", "https://github.com/example/fetch.git")
	gitTest(t, d, "remote", "set-url", "--push", "origin", "https://github.com/example/push.git")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/example/push" {
			t.Error("checked fetch URL")
		}
		fmt.Fprint(w, `{"full_name":"example/push","private":true,"visibility":"private"}`)
	}))
	defer srv.Close()
	g.GitHubBaseURL = srv.URL
	pushes := 0
	// All local git operations are real, including resolving the pinned remote.
	// The final push is captured before a subprocess can contact any remote.
	g.Git = func(ctx context.Context, dir, input string, env []string, args ...string) (string, error) {
		for _, arg := range args {
			if arg == "push" {
				pushes++
				return "", nil
			}
		}
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = dir
		cmd.Env = env
		cmd.Stdin = strings.NewReader(input)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("%w: %s", err, stderr.String())
		}
		return string(out), nil
	}
	for range 2 {
		if part, err := g.backupSelf(context.Background(), "test"); err != nil || part != "" {
			t.Fatal(part, err)
		}
	}
	if pushes != 1 {
		t.Fatal(pushes)
	}
	// A checkout with an extra push URL for our temporary remote must also
	// keep the commit local. Git returns both destinations here.
	gitTest(t, d, "remote", "add", "ghost-confirmed-backup", "https://github.com/example/other.git")
	gitTest(t, d, "remote", "set-url", "--push", "ghost-confirmed-backup", "https://github.com/example/other.git")
	if _, err := g.pushBackup(context.Background(), d); err == nil || pushes != 1 {
		t.Fatal("extra destination was accepted", err, pushes)
	}
}
