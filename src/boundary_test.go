// Package main_test holds the repository's standing safety audits.
//
// These are not unit tests of behaviour. They are the automated form of the
// non-negotiable rules in CONTRIBUTING.md, so that breaking one fails CI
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
		// Read-only Windows power transitions and existence of a System event on a
		// missed date. The date bounds come from Go's calendar, supplied as data.
		"internal/ghost/diary_backfill.go": {
			`exec.CommandContext(ctx, "wevtutil.exe", "qe", "System", "/q:*[System[Provider[@Name='Microsoft-Windows-Kernel-General'] and (EventID=12 or EventID=13)]]", "/f:xml", "/e:Events", "/uni:false")`,
			`exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", query)`,
		},
		// internal/sensor/docker.go holds runLiteral, the ONE helper every
		// sensor subprocess goes through. Its own exec.CommandContext takes a
		// caller-supplied name and args; callers pass only literals, which is
		// what TestSensorCommandsAreLiteral verifies.
		"internal/sensor/docker.go": {
			"exec.CommandContext(cctx, name, args...)",
		},
		// Production recovery asks Windows for an existing task by its literal name.
		// Neither the destination nor the command accepts model or config text.
		"internal/resident/recovery.go": {
			`exec.CommandContext(ctx, "schtasks.exe", "/Run", "/TN", "Ghost model server")`,
			`exec.CommandContext(ctx, "schtasks.exe", "/Run", "/TN", "Ghost")`,
		},
		// Only a laptop user's typed chat model selection reaches this fixed script.
		// The enum is passed as data in the environment and validated on both sides.
		"internal/chat/resident.go": {`exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-File", "scripts/chat-model.ps1")`},
		// Resolve only the installed managed project. Arguments are fixed, and
		// the collector retains only the project, service names and replica counts.
		"internal/sensor/compose_inventory.go": {
			`exec.CommandContext(ctx, "docker", "compose", "config", "--format", "json")`,
			`exec.CommandContext(ctx, "docker", "compose", "--profile", "*", "config", "--services")`,
			`exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "config", "--format", "json")`,
			`exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "--profile", "*", "config", "--services")`,
		},
		// JUSTIFICATION: registering, querying and removing the ghost's own
		// four tasks. t.name is one of four compile-time constants
		// (sensor.TaskRun/TaskSite/TaskModel/TaskCanarySite, see buildTasks); the /XML file is
		// one this program just wrote from a literal template.
		"cmd/ghost/schedule.go": {
			`exec.Command("schtasks", "/create", "/TN", t.name, "/XML", tmp.Name(), "/F")`,
			`exec.Command("schtasks", "/query", "/TN", t.name, "/FO", "LIST", "/V")`,
			`exec.Command("schtasks", "/query", "/TN", t.name, "/XML")`,
			`exec.Command("schtasks", "/delete", "/TN", t.name, "/F")`,
		},
		// JUSTIFICATION (S26): starts Docker Desktop, on the operator's
		// approval only. dockerDesktop is a const path literal and there are
		// no arguments; nothing derives from model output or input.
		"internal/ghost/docker.go": {
			`exec.Command(dockerDesktop)`,
		},
		// JUSTIFICATION (2026-12-10): restarts a hung Docker Desktop, on the
		// operator's approval only. Every argument is a literal: its own
		// three processes, and its own WSL distro and no other.
		"internal/ghost/dockerdesktop.go": {
			`exec.Command("taskkill", "/IM", "Docker Desktop.exe", "/F")`,
			`exec.Command("taskkill", "/IM", "com.docker.backend.exe", "/F")`,
			`exec.Command("taskkill", "/IM", "com.docker.build.exe", "/F")`,
			`exec.Command("wsl", "--terminate", "docker-desktop")`,
		},
		// JUSTIFICATION (S27): brings Immich's compose stack up, on the operator's approval only. Every argument is a literal; the working folder comes from config and is checked to be inside lab_dir and to hold docker-compose.yml.
		"internal/ghost/immich.go": {`exec.CommandContext(ctx, "docker", "compose", "up", "-d")`},
		// One installed Compose service, with literal arguments, its fixed local directory and no pull.
		"internal/ghost/calibre.go": {`exec.CommandContext(ctx, "docker", "compose", "-f", "compose.yaml", "up", "-d", "--pull", "never", "--force-recreate", "--no-deps", "calibre-web")`},
		// JUSTIFICATION (S32): backs up the ghost's own files to the operator's private repository. Every argument is a literal; the working folder comes from config; the commit message goes in on stdin; the author is set by environment.
		"internal/ghost/backup_git.go": {
			`exec.CommandContext(ctx, "git", "status", "--porcelain", "-z", "--untracked-files=all")`,
			`exec.CommandContext(ctx, "git", "rev-parse", "--path-format=absolute", "--git-common-dir", "--show-toplevel")`,
			`exec.CommandContext(ctx, "git", "--literal-pathspecs", "add", "--force", "--pathspec-from-file=-", "--pathspec-file-nul")`,
			`exec.CommandContext(ctx, "git", "commit", "-F", "-")`,
			`exec.CommandContext(ctx, "git", "remote", "get-url", "--push", "--all", "origin")`,
			`exec.CommandContext(ctx, "git", "remote", "-v")`,
			`exec.CommandContext(ctx, "git", "-c", "http.followRedirects=false", "push", "--recurse-submodules=no", "ghost-confirmed-backup", "HEAD")`,
		},
		// JUSTIFICATION (S32, 2026-12-10): the operator's gh login, for the
		// backup's privacy check. Literal arguments; the token is only sent
		// to api.github.com in the Authorization header of that check.
		"internal/ghost/backup_push.go": {`exec.CommandContext(ctx, "gh", "auth", "token")`},
		// JUSTIFICATION: the process list, read via Get-Process piped to
		// ConvertTo-Json. Every argument is a compile-time literal with no
		// interpolation of configuration, operator input or model output. It
		// is read-only: Get-Process cannot modify anything, and the pipeline
		// contains no Stop-Process, no Invoke-Expression and no -Command
		// taking a variable.
		//
		// PowerShell rather than tasklist because ConvertTo-Json returns
		// structured output, so nothing is parsed out of a formatted table --
		// and a parser over a localised table is a bug waiting for a machine
		// with different regional settings.
		"internal/sensor/process.go": {
			`exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive",`,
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
		// S32's fixed Git identity and GitHub's SSH service login.
		"ghost@localhost.invalid": true, "git@github.com": true,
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
// argument would be the exact failure CONTRIBUTING.md safety rule #1 forbids, and it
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
		// THE ONE EXCEPTION, and it is listed here so that it is visible
		// rather than implied by the rule's absence.
		//
		// browser.go reads Firefox's places.sqlite, which is file CONTENTS by
		// any definition. The operator authorised it explicitly and gave the
		// reason: the model is local, in VRAM, with no network, so nothing
		// leaves the machine -- and a model fed only its own weights "will
		// never say anything new or interesting".
		//
		// The exception is narrow by construction. It names ONE file, under a
		// config flag that defaults to off, and the rule continues to hold for
		// every other sensor -- which is the point of listing the exception
		// instead of deleting the test. What still binds absolutely is that
		// this repository is public: see TestHistoryNeverReachesACommit.
		if path == "internal/sensor/browser.go" {
			continue
		}
		// THE SECOND EXCEPTION (2026-12-10). dockerdesktop.go reads the tail
		// of Docker Desktop's own backend log -- the application's log, not a
		// lab stack's files -- because that is where the cause was the day
		// Docker Desktop hung, and the operator asked for that diagnosis to
		// be taught to the ghost. Bounded (512 KB of the newest two files),
		// and only error lines and known signatures are kept.
		if path == "internal/sensor/dockerdesktop.go" {
			continue
		}
		// The Linux sampler reads bounded kernel counters in procfs and sysfs.
		// Keep all other opens under the same audit.
		if path == "internal/sensor/host_linux.go" {
			src = strings.Replace(src, "f, e := os.Open(path)", "", 1)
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

// HISTORY MUST NEVER REACH A COMMIT.
//
// This is the one constraint that survived the operator's decision to let the
// ghost read everything, and it is not a privacy preference -- it is a fact
// about the repository: /e/github/ghost is PUBLIC on GitHub. Browsing history
// may reach the local database, the local model and the local Maildir, and
// must not reach a file that gets pushed.
//
// So: no tracked file may contain a hostname harvested from history, and no
// fixture may carry a browser payload. The check is shape-based rather than a
// list of forbidden domains, because a list would have to be written down in
// the public repo to work, which defeats it.
func TestHistoryNeverReachesACommit(t *testing.T) {
	// The test runs in src/; the repo is its parent. Walking the whole repo
	// matters: a leak is as likely in docs/ or a fixture as in Go code.
	root := ".."
	var offenders []string
	err := filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			if fi != nil && fi.IsDir() {
				base := filepath.Base(p)
				if base == ".git" || base == "node_modules" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if fi.Size() > 4<<20 {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(p))
		if ext != ".json" && ext != ".md" && ext != ".html" && ext != ".go" {
			return nil
		}
		raw, rerr := os.ReadFile(p)
		if rerr != nil {
			return nil
		}
		// The signature of leaked history is the SENSOR PAYLOAD SHAPE, not any
		// particular domain: a new_hosts or top_hosts array carrying host
		// entries. Catching the shape catches every domain at once, including
		// the ones nobody thought to forbid.
		txt := string(raw)
		// THE NEEDLES ARE ASSEMBLED, NOT WRITTEN.
		//
		// Spelled literally, this test matched ITSELF -- the file containing
		// the pattern contains the pattern. That is the third variant of the
		// same mistake today (a wildcard-bind test caught its own comment, a
		// trigger-string test caught its own explanation, and now a payload
		// guard caught its own needle). A text-scanning test is a program that
		// reads source code, and its own source is source code.
		//
		// Concatenation keeps the literal out of the file while leaving every
		// file -- tests and fixtures included -- inside the scan.
		arrKeys := []string{`"new` + `_hosts"`, `"top` + `_hosts"`}
		hostKey := `"ho` + `st"`
		visitKey := `"vis` + `its"`
		hasArr := false
		for _, k := range arrKeys {
			if strings.Contains(txt, k) {
				hasArr = true
			}
		}
		if hasArr {
			if strings.Contains(txt, hostKey) && strings.Contains(txt, visitKey) {
				rel, _ := filepath.Rel(root, p)
				slash := filepath.ToSlash(rel)
				// browser.go legitimately DEFINES the payload shape.
				if slash != "src/internal/sensor/browser.go" {
					offenders = append(offenders, slash)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range offenders {
		t.Errorf("%s contains a browser-history payload; this repository is PUBLIC "+
			"and history must stay in the local database", o)
	}
}

// Pictures never leave the computer. The code that calls hosted models must not
// know how to attach one, and the code that handles them must not call out.
func TestPicturesStayHome(t *testing.T) {
	for dir, bad := range map[string]string{"internal/advisor": "image_url", "internal/caretaker": "image_url", "internal/photos": "internal/advisor"} {
		files, err := filepath.Glob(filepath.Join(filepath.FromSlash(dir), "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatal(dir, err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(b), bad) {
				t.Errorf("%s contains %s", f, bad)
			}
		}
	}
}
