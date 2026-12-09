//go:build windows

package diskuse

import (
	"os"
	"path/filepath"
	"testing"
)

// Every Windows profile has "Application Data", a junction back into AppData:
// a scan that followed it would walk in a loop. Junctions can be made without
// the symlink privilege only through the shell, which tests do not run, so
// this checks the real one.
func TestRealJunctionIsAReparsePoint(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	fi, err := os.Lstat(filepath.Join(home, "Application Data"))
	if err != nil {
		t.Skipf("no Application Data junction here: %v", err)
	}
	if !reparse(fi) {
		t.Errorf("the Application Data junction is not seen as a reparse point (mode %v)", fi.Mode())
	}
	if fi, err := os.Lstat(home); err == nil && reparse(fi) {
		t.Error("the profile folder itself is seen as a reparse point")
	}
}
