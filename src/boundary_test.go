// Package main_test holds the repository's standing safety audits.
//
// These are not unit tests of behaviour. They are the automated form of the
// non-negotiable constraints in AGENTS.md, so that breaking one fails CI
// instead of being noticed in review, or not at all.
package main_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
		// internal/sensor/docker.go holds runLiteral, the ONE helper every
		// sensor subprocess goes through. Its own exec.CommandContext takes a
		// caller-supplied name and args; callers pass only literals, which is
		// what TestSensorCommandsAreLiteral verifies.
		"internal/sensor/docker.go": {
			"exec.CommandContext(cctx, name, args...)",
		},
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
// TestNoWildcardBind checks STRING LITERALS, parsed, not raw file text.
//
// The first version grepped the source and duly failed on internal/web, whose
// package comment explains that it must never bind 0.0.0.0. A constraint test
// that fires on the documentation OF the constraint is worse than no test: it
// trains whoever hits it to delete the explanation to get green.
//
// So this walks the AST and inspects only basic string literals. A comment
// cannot trip it, and a bind address cannot hide from it -- net.Listen needs a
// string, and if that string is ever built at runtime instead, the separate
// "no dynamic bind" check below catches it.
func TestNoWildcardBind(t *testing.T) {
	bad := []string{"0.0.0.0", ":8787", "[::]"}
	for path, src := range goFiles(t) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		// Parse from the text already read, so there is no path resolution to
		// get wrong and the test works from any working directory.
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			v, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			for _, b := range bad {
				// Exact match or a host:port prefix -- not a substring search,
				// which is what made a prose mention look like a bind.
				if v == b || strings.HasPrefix(v, b+":") {
					t.Errorf("%s has the literal %q; the bind address must be 127.0.0.1",
						path, v)
				}
			}
			return true
		})
	}
}

// A bind address assembled at runtime could evade the literal check above.
// net.JoinHostPort with web.Loopback is the one blessed form.
func TestBindAddressIsNotAssembledFromConfig(t *testing.T) {
	for path, src := range goFiles(t) {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		if !strings.Contains(src, "net.Listen") {
			continue
		}
		if !strings.Contains(src, "Loopback") {
			t.Errorf("%s calls net.Listen without referencing web.Loopback; "+
				"the host must be the compiled-in constant, never config or a flag", path)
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

// Every call into runLiteral must pass only string literals.
//
// runLiteral is the single funnel for sensor subprocesses, so this is the one
// place to check. A sensor that interpolated a model-produced string into an
// argument would be the exact failure AGENTS.md constraint #1 forbids, and it
// would be invisible in a diff without this test.
func TestSensorCommandsAreLiteral(t *testing.T) {
	reCall := regexp.MustCompile(`runLiteral\(ctx,\s*(.*)`)
	reStr := regexp.MustCompile(`"[^"]*"`)
	for path, src := range goFiles(t) {
		if !strings.HasPrefix(path, "internal/sensor/") || strings.HasSuffix(path, "_test.go") {
			continue
		}
		for i, line := range strings.Split(src, "\n") {
			m := reCall.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			args := m[1]
			// Permitted: double-quoted literals, the `script` const, commas,
			// whitespace. Anything else -- a variable, a +, a Sprintf -- fails.
			residue := reStr.ReplaceAllString(args, "")
			residue = strings.NewReplacer(",", "", " ", "", ")", "",
				"script", "", "\t", "").Replace(residue)
			if residue != "" {
				t.Errorf("%s:%d: runLiteral argument is not a literal: %q (residue %q)",
					path, i+1, strings.TrimSpace(args), residue)
			}
		}
	}
}

// No sensor may read the CONTENTS of a lab file. Counting whether a stack runs,
// and reading its mtime, is the entire permitted interaction with the
// deliberately-vulnerable stacks.
func TestSensorsDoNotReadFileContents(t *testing.T) {
	for path, src := range goFiles(t) {
		if !strings.HasPrefix(path, "internal/sensor/") || strings.HasSuffix(path, "_test.go") {
			continue
		}
		for _, bad := range []string{"os.ReadFile", "ioutil.ReadFile", "os.Open("} {
			if strings.Contains(src, bad) {
				t.Errorf("%s calls %s: sensors read metadata, never stack contents", path, bad)
			}
		}
	}
}

// An SSID must never reach a letter subject. It is simultaneously an operator
// trace and attacker-controlled text.
func TestSubjectCarriesSensorNamesNotValues(t *testing.T) {
	src, ok := goFiles(t)["internal/ghost/letter.go"]
	if !ok {
		t.Skip("letter.go not found")
	}
	i := strings.Index(src, "subject := ")
	if i < 0 {
		t.Fatal("no subject construction found")
	}
	line := src[i:]
	if j := strings.Index(line, "\n"); j > 0 {
		line = line[:j]
	}
	// The subject may interpolate severity and the joined sensor NAME list.
	// Any other variable is suspect.
	for _, banned := range []string{"ssid", "SSID", "Profiles", "payload", "Payload", "Body"} {
		if strings.Contains(line, banned) {
			t.Errorf("subject line interpolates %q: %s", banned, line)
		}
	}
}

// THE BUG THIS PINS. tierDue used to read `if trigger == "manual"`, so
// replaying a fixture -- which sets trigger to "sim" for the audit record --
// lost the bypass and served 4 of 16 recorded sensors while reporting success.
//
// One string was doing two jobs: labelling the run AND selecting policy. This
// test keeps them apart, because the failure was silent and a simulated run
// that quietly tests a quarter of its fixture is worse than no simulation.
func TestTierPolicyIsNotDerivedFromTheTriggerString(t *testing.T) {
	src, ok := goFiles(t)["internal/ghost/run.go"]
	if !ok {
		t.Fatal("internal/ghost/run.go not found")
	}
	i := strings.Index(src, "func (g *Ghost) tierDue")
	if i < 0 {
		t.Fatal("tierDue not found")
	}
	body := src[i:]
	if j := strings.Index(body[1:], "\nfunc "); j > 0 {
		body = body[:j]
	}
	// STRIP COMMENTS FIRST. The second time this bit me in one sitting: the
	// explanation of why tierDue must not branch on the trigger string
	// necessarily quotes that string, so a raw text scan flags the
	// documentation of a rule as a violation of it. Code only.
	body = stripLineComments(body)
	for _, bad := range []string{`trigger == "manual"`, `trigger == "sim"`, `trigger != "schedule"`} {
		if strings.Contains(body, bad) {
			t.Errorf("tierDue branches on %s; the trigger is an audit LABEL, not a policy input -- use g.AllTiers", bad)
		}
	}
	if !strings.Contains(body, "g.AllTiers") {
		t.Error("tierDue should consult g.AllTiers")
	}
}

// stripLineComments removes // comments so a constraint test cannot be
// tripped by prose that merely mentions the thing it forbids.
func stripLineComments(src string) string {
	var b strings.Builder
	for _, line := range strings.Split(src, "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}
