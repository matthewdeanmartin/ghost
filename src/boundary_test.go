// Package main_test holds the repository's standing safety audits.
//
// These are not unit tests of behaviour. They are the automated form of the
// non-negotiable constraints in AGENTS.md, so that breaking one fails CI
// instead of being noticed in review, or not at all.
package main_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func goFiles(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(".", func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		b, rerr := os.ReadFile(p)
		if rerr != nil {
			return rerr
		}
		out[filepath.ToSlash(p)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// CONSTRAINT #1: no model output ever reaches a shell.
//
// A GBNF grammar is NOT a substitute -- models/FINDINGS.md section 7 documents
// a constrained model emitting a complete PowerShell pipeline inside a text
// field. The boundary is that nothing downstream executes a finding, and this
// test is how that stays true.
func TestNoShellExecutionOfDynamicArguments(t *testing.T) {
	// Every argument of every exec.Command call must be a string literal, a
	// local const, or a path this program itself produced. The allowlist is
	// explicit so a new call site has to be justified here.
	allowed := map[string][]string{
		"cmd/ghost/schedule.go": {
			`exec.Command("schtasks", "/create", "/TN", taskName,`,
			`exec.Command("schtasks", "/query", "/TN", taskName,`,
			`exec.Command("schtasks", "/delete", "/TN", taskName, "/F")`,
		},
	}
	reExec := regexp.MustCompile(`exec\.Command(?:Context)?\(`)
	for path, src := range goFiles(t) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		for _, line := range strings.Split(src, "\n") {
			if !reExec.MatchString(line) {
				continue
			}
			trimmed := strings.TrimSpace(line)
			ok := false
			for _, prefix := range allowed[path] {
				if strings.HasPrefix(trimmed, "out, err := "+prefix) ||
					strings.Contains(trimmed, prefix) {
					ok = true
				}
			}
			if !ok {
				t.Errorf("%s: unapproved exec.Command: %s\n"+
					"  Every argument must be a literal. If this is legitimate, add it to\n"+
					"  the allowlist in this test WITH a justification.", path, trimmed)
			}
		}
	}
}

// No eval-equivalent dynamic execution anywhere.
func TestNoDynamicEvaluation(t *testing.T) {
	banned := []string{"os/exec.LookPath", "syscall.Exec", "exec.CommandContext(ctx, cmd"}
	for path, src := range goFiles(t) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		for _, b := range banned {
			if strings.Contains(src, b) {
				t.Errorf("%s contains %q", path, b)
			}
		}
	}
}

// CONSTRAINT #3: local HTTP binds loopback only. The operator uses hotel
// Wi-Fi; a 0.0.0.0 bind serves the laptop to the room.
func TestNoWildcardBind(t *testing.T) {
	for path, src := range goFiles(t) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		for _, bad := range []string{`"0.0.0.0`, `":8787"`, `"[::]`} {
			if strings.Contains(src, bad) {
				t.Errorf("%s binds %s; must be 127.0.0.1", path, bad)
			}
		}
	}
}

// CONSTRAINT #6: this repository is public. The operator's mail address is a
// trace and must only ever arrive from gitignored config or the environment.
func TestNoHardcodedOwnerAddress(t *testing.T) {
	reMail := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	allowed := map[string]bool{
		"ghost@localhost": true, "example.invalid": true, "ghost.localhost": true,
		"attacker@example.invalid": true, "someone@example.invalid": true,
		"you@example.invalid": true, "a@g": true, "b@g": true, "m@g": true,
		"abc@ghost.localhost": true, "x@ghost.localhost": true,
		"y@ghost.localhost": true, "m1@ghost.localhost": true,
		"same@ghost.localhost": true,
	}
	for path, src := range goFiles(t) {
		for _, m := range reMail.FindAllString(src, -1) {
			if allowed[m] || strings.HasSuffix(m, "example.invalid") ||
				strings.HasSuffix(m, "ghost.localhost") ||
				strings.HasSuffix(m, "@mozilla.org") {
				continue
			}
			t.Errorf("%s contains a mail address %q -- it belongs in "+
				"config.local.json, which is gitignored", path, m)
		}
	}
}

// The Maildir filename must not carry the real hostname.
func TestNoHostnameInCommittedCode(t *testing.T) {
	for path, src := range goFiles(t) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		if strings.Contains(src, "os.Hostname()") {
			t.Errorf("%s calls os.Hostname(); a hostname is an operator trace "+
				"and this repo is public", path)
		}
	}
}
