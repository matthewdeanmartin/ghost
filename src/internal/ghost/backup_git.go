package ghost

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/caretaker"
)

// gitOperation enumerates the complete subprocess surface. The test seam receives
// the very same literal argument vectors as the production executable.
type gitOperation int

const (
	backupStatus gitOperation = iota
	backupLayout
	backupAdd
	backupCommit
	backupRemote
	backupPush
	backupPinned
)

func (g *Ghost) backupGit(ctx context.Context, op gitOperation, dir, input string, env []string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	switch op {
	case backupStatus:
		cmd = exec.CommandContext(ctx, "git", "status", "--porcelain", "-z", "--untracked-files=all")
	case backupLayout:
		cmd = exec.CommandContext(ctx, "git", "rev-parse", "--path-format=absolute", "--git-common-dir", "--show-toplevel")
	case backupAdd:
		cmd = exec.CommandContext(ctx, "git", "--literal-pathspecs", "add", "--force", "--pathspec-from-file=-", "--pathspec-file-nul")
	case backupCommit:
		cmd = exec.CommandContext(ctx, "git", "commit", "-F", "-")
	case backupRemote:
		cmd = exec.CommandContext(ctx, "git", "remote", "get-url", "--push", "--all", "origin")
	case backupPinned:
		cmd = exec.CommandContext(ctx, "git", "remote", "-v")
	case backupPush:
		cmd = exec.CommandContext(ctx, "git", "-c", "http.followRedirects=false", "push", "--recurse-submodules=no", "ghost-confirmed-backup", "HEAD")
	default:
		return "", errors.New("unknown backup operation")
	}
	cmd.Dir = dir
	// A caller's GIT_DIR, work tree, index, or command-line config must never
	// redirect this operation into a different repository.
	for _, item := range os.Environ() {
		key, _, _ := strings.Cut(item, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") && !strings.EqualFold(key, "GHOST_BACKUP_GITHUB_TOKEN") {
			cmd.Env = append(cmd.Env, item)
		}
	}
	cmd.Env = append(cmd.Env,
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=core.hooksPath",
		"GIT_CONFIG_VALUE_0="+os.DevNull,
		"GIT_CONFIG_KEY_1=commit.gpgSign",
		"GIT_CONFIG_VALUE_1=false",
		"GIT_TERMINAL_PROMPT=0",
		"GCM_INTERACTIVE=never",
		"GIT_SSH_COMMAND=ssh -o BatchMode=yes",
	)
	cmd.Env = append(cmd.Env, env...)
	if g.Git != nil {
		return g.Git(ctx, dir, input, cmd.Env, cmd.Args[1:]...)
	}
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if exit, ok := err.(*exec.ExitError); ok {
		msg := strings.TrimSpace(string(exit.Stderr))
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return "", fmt.Errorf("%w: %s", err, msg)
	}
	return string(out), err
}

// backupFiles is the self: the charter, the diary and the digests. Not
// ghost.db: the operator (2026-12-10) judged a database in git "the moral
// equivalent of backing up the $TMP folder" -- mostly readings that are
// worthless a week later, rewritten in place, so every commit is a new blob.
func backupFiles() []string {
	return []string{"buddha_nature.md", "days.md", "digest.md", "digests.md", caretaker.CharterFile}
}
func backupName(name string) bool {
	for _, file := range backupFiles() {
		if name == file {
			return true
		}
	}
	return false
}

// An existing staged edit belongs to the operator. Never bundle it into a
// diary commit. The NUL format keeps unusual filenames from becoming records.
func stagedBackupCount(status string) (int, error) {
	n := 0
	for status != "" {
		line, rest, ok := strings.Cut(status, "\x00")
		if !ok || len(line) < 4 {
			return 0, errors.New("invalid git status")
		}
		status = rest
		if strings.ContainsAny(line[:2], "RC") {
			return 0, errors.New("backup working copy has a pending rename or copy")
		}
		if line[0] == ' ' || line[0] == '?' || line[0] == '!' {
			continue
		}
		if !backupName(line[3:]) || line[0] == 'U' || line[1] == 'U' {
			return 0, errors.New("backup working copy has unrelated staged changes")
		}
		n++
	}
	return n, nil
}
