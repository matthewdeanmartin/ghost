package tidy

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"testing"
)

func TestShortParentAlias(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "Temporary parent with spaces")
	root := filepath.Join(parent, "Downloads")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	ptr, e := windows.UTF16PtrFromString(parent)
	if e != nil {
		t.Fatal(e)
	}
	buf := make([]uint16, 32768)
	n, e := windows.GetShortPathName(ptr, &buf[0], uint32(len(buf)))
	if e != nil {
		t.Fatal(e)
	}
	alias := filepath.Join(windows.UTF16ToString(buf[:n]), "Downloads")
	if alias == root {
		t.Skip("short names disabled")
	}
	if got, e := areaRoot(alias, "Downloads"); e != nil || got != alias {
		t.Fatal(got, e)
	}
}
