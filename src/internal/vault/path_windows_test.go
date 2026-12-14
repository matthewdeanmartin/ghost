package vault

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsShortPath(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	long := filepath.Join(parent, "Directory with a long spelling")
	child := filepath.Join(long, "nested")
	if err = os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	ptr, err := windows.UTF16PtrFromString(long)
	if err != nil {
		t.Fatal(err)
	}
	var buf [32768]uint16
	n, err := windows.GetShortPathName(ptr, &buf[0], uint32(len(buf)))
	if err != nil || int(n) >= len(buf) {
		t.Fatal(n, err)
	}
	short := windows.UTF16ToString(buf[:n])
	if short == long {
		t.Skip("short names disabled on this volume")
	}
	if !secure(short) || !secure(filepath.Join(short, "nested")) {
		t.Fatal("rejected real short name")
	}
	if (Vault{state: child}).independent(Volume{root: short}) || (Vault{state: short}).independent(Volume{root: child}) {
		t.Fatal("alias concealed overlap")
	}
}
