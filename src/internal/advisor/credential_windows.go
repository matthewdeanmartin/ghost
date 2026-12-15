//go:build windows

package advisor

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/danieljoos/wincred"
	"golang.org/x/sys/windows"
)

func secretPath() string {
	root := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(root) || strings.HasPrefix(filepath.ToSlash(root), "//") {
		return ""
	}
	return filepath.Join(root, "Ghost", "secrets", "advisor.dpapi")
}

const target = "Ghost/OpenRouter"

func SaveKey(key []byte) error {
	if !validKey(key) {
		return unavailable
	}
	c := wincred.NewGenericCredential(target)
	c.CredentialBlob = key
	if err := c.Write(); err != nil {
		return unavailable
	}
	return nil
}

func Ready() bool {
	b, err := credential()
	clear(b)
	return err == nil
}

func credential() ([]byte, error) {
	c, err := wincred.GetGenericCredential(target)
	if err == nil {
		if !validKey(c.CredentialBlob) {
			clear(c.CredentialBlob)
			return nil, unavailable
		}
		return c.CredentialBlob, nil
	}
	if !errors.Is(err, wincred.ErrElementNotFound) {
		return nil, unavailable
	}
	return legacy()
}

func legacyReady() bool {
	info, err := os.Lstat(secretPath())
	return err == nil && info.Mode().IsRegular() && info.Size() > 0 && info.Size() <= 8192
}
func legacy() ([]byte, error) {
	if !legacyReady() {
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
