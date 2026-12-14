//go:build windows

package advisor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func secretPath() string {
	root := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(root) || strings.HasPrefix(filepath.ToSlash(root), "//") {
		return ""
	}
	return filepath.Join(root, "Ghost", "secrets", "advisor.dpapi")
}

func Ready() bool {
	info, err := os.Lstat(secretPath())
	return err == nil && info.Mode().IsRegular() && info.Size() > 0 && info.Size() <= 8192
}
func credential() ([]byte, error) {
	if !Ready() {
		return nil, unavailable
	}
	encrypted, err := os.ReadFile(secretPath())
	if err != nil || len(encrypted) == 0 || len(encrypted) > 8192 {
		return nil, unavailable
	}
	in := windows.DataBlob{Size: uint32(len(encrypted)), Data: &encrypted[0]}
	var out windows.DataBlob
	if windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out) != nil {
		return nil, unavailable
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	plain := unsafe.Slice(out.Data, out.Size)
	defer clear(plain)
	if !bytes.HasPrefix(plain, []byte("sk-or-")) || len(plain) > 512 || len(plain) < 16 || bytes.ContainsAny(plain, " \n\r\t") {
		return nil, unavailable
	}
	return bytes.Clone(plain), nil
}
