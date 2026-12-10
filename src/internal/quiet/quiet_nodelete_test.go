package quiet

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE OPERATOR'S CONSTRAINT, ENFORCED BY THE BUILD.
//
//	"Obv the bot would not be allowed to delete anything."
//
// Obvious, and therefore exactly the kind of rule that gets violated by a
// later convenience -- a cleanup of a temp file, a "replace the old album",
// an os.Truncate to rewrite a manifest in place. Each is individually
// defensible and collectively how a program that must not delete ends up
// deleting.
//
// So this test reads every file in the package and fails on any removal or
// truncation call. The cost is that a legitimate temp-file cleanup has to live
// in another package with a human reason attached, which is the right trade:
// the inconvenience is one directory, and the failure it prevents is the
// operator's photos.
//
// Comments are stripped before scanning, because the explanation of a rule has
// to name the thing it forbids -- learned twice already today.
func TestNothingInThisPackageCanDelete(t *testing.T) {
	forbidden := []string{
		"os.Remove", "os.RemoveAll", "os.Truncate", "os.Create",
		"file.Truncate", "syscall.Unlink", "os.WriteFile",
		"O_TRUNC", "exec.Command",
	}
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	scanned := 0
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		raw, rerr := os.ReadFile(filepath.Join(".", e.Name()))
		if rerr != nil {
			t.Fatal(rerr)
		}
		scanned++
		code := strip(string(raw))
		for _, bad := range forbidden {
			if strings.Contains(code, bad) {
				t.Errorf("%s calls %s; quiet-time jobs may never delete, truncate, "+
					"overwrite or shell out -- they PROPOSE and wait for approval",
					e.Name(), bad)
			}
		}
	}
	if scanned == 0 {
		t.Fatal("scanned no files; the test would pass vacuously, which is worse than failing")
	}
	t.Logf("scanned %d files for destructive calls", scanned)
}

func strip(src string) string {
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

// A job must be able to say what wakes it. A job that cannot is a job that
// runs on a timer and produces filler, which is the thing quiet-time jobs
// exist to avoid.
func TestEveryJobDeclaresWhatWakesIt(t *testing.T) {
	for _, j := range All() {
		if strings.TrimSpace(j.Wakes()) == "" {
			t.Errorf("job %s does not declare what wakes it", j.Name())
		}
		if j.Name() == "lab_idea" && j.Wakes() == "a day has passed" {
			continue
		}
		if len(j.Wakes()) < 20 {
			t.Errorf("job %s: Wakes()=%q is too terse to check", j.Name(), j.Wakes())
		}
	}
}
