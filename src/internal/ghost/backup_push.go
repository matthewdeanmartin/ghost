package ghost

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var backupHTTPTransport = &http.Transport{DisableCompression: true}

var githubRemote = regexp.MustCompile(`^(?:https://github\.com/|git@github\.com:)([A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9_.-]+)\.git$`)

func (g *Ghost) pushBackup(ctx context.Context, dir string) (string, error) {
	dest, err := g.backupGit(ctx, backupRemote, dir, "", nil)
	if err != nil {
		return "", err
	}
	dest = strings.TrimSpace(dest)
	// Anchored over the complete output: multiple push destinations fail closed.
	m := githubRemote.FindStringSubmatch(dest)
	if m == nil || strings.HasSuffix(m[1], "/.") || strings.HasSuffix(m[1], "/..") {
		return "", errors.New("not pushed: only github.com remotes can be checked for privacy")
	}
	base := g.GitHubBaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/repos/"+m[1], nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "ghost")
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := os.Getenv("GHOST_BACKUP_GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	client := http.Client{Transport: backupHTTPTransport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	unknown := errors.New("not pushed: GitHub did not say whether the repository is private")
	resp, err := client.Do(req)
	if err != nil {
		return "", unknown
	}
	defer resp.Body.Close()
	var repo struct {
		FullName   string `json:"full_name"`
		Private    *bool  `json:"private"`
		Visibility string `json:"visibility"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&repo) != nil || !strings.EqualFold(repo.FullName, m[1]) || repo.Private == nil {
		return "", unknown
	}
	if !*repo.Private && repo.Visibility == "public" {
		return publicBackup, errors.New("not pushed: the backup repository is public")
	}
	if !*repo.Private || repo.Visibility != "private" {
		return "", unknown
	}
	// Pin the verified URL for this subprocess; rereading origin here would
	// allow an edit to its pushurl during the visibility check to redirect it.
	// Supply an ephemeral remote via process-local Git config, then resolve
	// it with Git itself. Pre-existing pushurls and URL rewrites must agree.
	env := []string{
		"GIT_CONFIG_COUNT=3",
		"GIT_CONFIG_KEY_0=remote.ghost-confirmed-backup.url",
		"GIT_CONFIG_VALUE_0=" + dest,
		"GIT_CONFIG_KEY_1=remote.ghost-confirmed-backup.pushurl",
		"GIT_CONFIG_VALUE_1=" + dest,
		"GIT_CONFIG_KEY_2=core.hooksPath",
		"GIT_CONFIG_VALUE_2=" + os.DevNull,
		"GIT_ALLOW_PROTOCOL=https:ssh",
	}
	pinned, err := g.backupGit(ctx, backupPinned, dir, "", env)
	var targets []string
	for _, line := range strings.Split(pinned, "\n") {
		name, url, found := strings.Cut(strings.TrimSpace(line), "\t")
		if found && name == "ghost-confirmed-backup" && strings.HasSuffix(url, " (push)") {
			targets = append(targets, strings.TrimSuffix(url, " (push)"))
		}
	}
	if err != nil || len(targets) != 1 || targets[0] != dest {
		return "", unknown
	}
	if _, err := g.backupGit(ctx, backupPush, dir, "", env); err != nil {
		return "", fmt.Errorf("not pushed: %w", err)
	}
	return "", nil
}
