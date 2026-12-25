package ghost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/marker"
)

const publicBackup = "The backup repository is public, so I did not push to it: my diary describes this machine. Make it private, or turn off backup.push."

type backupTimes struct {
	Dir  string    `json:"dir"`
	Push time.Time `json:"push"`
}

func (g *Ghost) backup(ctx context.Context, author string) string {
	if !g.Cfg.Backup.Enabled || g.Cfg.Realm != config.RealmProd || g.IsSimulated() {
		return ""
	}
	part, err := g.backupSelf(ctx, author)
	if err != nil {
		g.decision(ctx, "backup", "failed", "backup incomplete")
		g.logf("backup: %v", err)
		g.recordActivity(ctx, "backup", "backup incomplete")
	} else {
		g.decision(ctx, "backup", "done", "local backup checked")
	}
	return part
}
func (g *Ghost) backupSelf(ctx context.Context, author string) (string, error) {
	dir, err := filepath.EvalSymlinks(g.Cfg.Backup.Dir)
	if err != nil || !filepath.IsAbs(dir) {
		return "", fmt.Errorf("%s is not a git repository; run 'git init' there first", g.Cfg.Backup.Dir)
	}
	state, err := filepath.EvalSymlinks(g.Cfg.StateDir)
	if err != nil {
		return "", err
	}
	if inside(dir, state) || inside(state, dir) || inSourceTree(dir) {
		return "", errors.New("backup working copy overlaps the state or source folder")
	}
	// Git status alone would accept any directory beneath a repository.
	if _, err := os.Lstat(filepath.Join(dir, ".git")); err != nil {
		return "", fmt.Errorf("%s is not a git repository; run 'git init' there first", dir)
	}
	status, err := g.backupGit(ctx, backupStatus, dir, "", nil)
	if ctx.Err() != nil {
		// This used to be reported as "not a git repository", which sent the
		// reader to fix a repository that was fine.
		return "", fmt.Errorf("the backup ran out of time before git answered: %w", ctx.Err())
	}
	if err != nil {
		return "", fmt.Errorf("git could not read %s: %w", dir, err)
	}
	if _, err := stagedBackupCount(status); err != nil {
		return "", err
	}
	// Linked worktrees can share the source repository's object database even
	// when the folder itself is elsewhere.
	layout, err := g.backupGit(ctx, backupLayout, dir, "", nil)
	if err != nil {
		return "", err
	}
	commonPath, workTree, ok := strings.Cut(strings.TrimSpace(layout), "\n")
	if !ok {
		return "", errors.New("git did not identify its working copy")
	}
	workRoot, err := filepath.EvalSymlinks(strings.TrimSpace(workTree))
	rel, relErr := filepath.Rel(dir, workRoot)
	if err != nil || relErr != nil || rel != "." {
		return "", errors.New("git working copy differs from backup.dir")
	}
	common, err := filepath.EvalSymlinks(strings.TrimSpace(commonPath))
	if err != nil {
		return "", err
	}
	if inSourceTree(common) || inside(state, common) {
		return "", errors.New("backup git directory overlaps the state or source folder")
	}
	if author == "" {
		author = "go"
	}
	if strings.ContainsAny(author, "\x00\r\n<>") {
		return "", errors.New("invalid diary byline")
	}
	clockPath := filepath.Join(g.Cfg.RunDir(), "backup.json")
	var last backupTimes
	if err := marker.Read(clockPath, &last); err != nil && !os.IsNotExist(err) {
		return "", err
	}
	if last.Dir != dir {
		last = backupTimes{Dir: dir}
	}
	var manifest []string
	for _, name := range backupFiles() {
		src := filepath.Join(state, name)
		if err := copySelfFile(src, filepath.Join(dir, name)); err != nil {
			if os.IsNotExist(err) && (name == "digest.md" || name == "digests.md" || name == caretaker.CharterFile) {
				continue
			}
			return "", err
		}
		manifest = append(manifest, name)
	}
	// Only these Go-selected filenames enter the index, even in a checkout
	// containing unrelated untracked files or a global ignore rule for *.db.
	if _, err := g.backupGit(ctx, backupAdd, dir, strings.Join(manifest, "\x00")+"\x00", nil); err != nil {
		return "", err
	}
	status, err = g.backupGit(ctx, backupStatus, dir, "", nil)
	if err != nil {
		return "", err
	}
	changed, err := stagedBackupCount(status)
	if err != nil {
		return "", err
	}
	if changed > 0 {
		env := []string{
			"GIT_AUTHOR_NAME=" + author,
			"GIT_COMMITTER_NAME=" + author,
			"GIT_AUTHOR_EMAIL=ghost@localhost.invalid",
			"GIT_COMMITTER_EMAIL=ghost@localhost.invalid",
		}
		msg := fmt.Sprintf("%s: %d file(s) changed\n\nDiary by %s.\n", g.currentRun, changed, author)
		if _, err := g.backupGit(ctx, backupCommit, dir, msg, env); err != nil {
			return "", err
		}
		g.recordActivity(ctx, "backup", "local backups")
	}
	if !g.Cfg.Backup.Push || !g.paced(last.Push, 24*time.Hour) {
		return "", nil
	}
	last.Push = time.Now().UTC()
	if err := marker.Write(clockPath, last); err != nil {
		return "", err
	}
	return g.pushBackup(ctx, dir)
}
func inside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

// Identify the source by its module, even when the scheduled executable lives elsewhere.
func inSourceTree(dir string) bool {
	for {
		b, err := os.ReadFile(filepath.Join(dir, "src", "go.mod"))
		first, _, _ := strings.Cut(string(b), "\n")
		if err == nil && strings.TrimSpace(first) == "module github.com/matthewdeanmartin/ghost" {
			return true
		}
		parent := filepath.Dir(dir)
		if dir == parent {
			return false
		}
		dir = parent
	}
}

func copySelfFile(src, dst string) error {
	fi, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s is not a plain file", filepath.Base(src))
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".ghost-copy-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, in)
	if err == nil {
		err = tmp.Sync()
	}
	cerr := tmp.Close()
	if err != nil {
		return err
	}
	if cerr != nil {
		return cerr
	}
	return os.Rename(tmp.Name(), dst)
}
