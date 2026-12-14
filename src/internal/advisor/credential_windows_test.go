//go:build windows

package advisor

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestUserSecret(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if Ready() {
		t.Fatal("unexpected key")
	}
	fake := []byte("sk-or-" + "dummy-example")
	in := windows.DataBlob{Size: uint32(len(fake)), Data: &fake[0]}
	var blob windows.DataBlob
	if err := windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &blob); err != nil {
		t.Fatal(err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(blob.Data)))
	if err := os.MkdirAll(filepath.Dir(secretPath()), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secretPath(), unsafe.Slice(blob.Data, blob.Size), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := credential()
	if err != nil || !bytes.Equal(got, fake) {
		t.Fatal("DPAPI round trip failed")
	}
	if err = os.WriteFile(secretPath(), fake, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = credential(); err == nil {
		t.Fatal("accepted plaintext")
	}
}
