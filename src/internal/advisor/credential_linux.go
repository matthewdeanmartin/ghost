package advisor

import (
	"bytes"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// A headless Linux user has no desktop keyring to unlock, so the key is a file
// only that user can read. It stays outside the state folder, which backups copy.
func secretPath() string {
	root, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(root) {
		return ""
	}
	return filepath.Join(root, "ghost", "openrouter.key")
}

func Ready() bool {
	b, err := credential()
	clear(b)
	return err == nil
}

func credential() ([]byte, error) {
	path := secretPath()
	if path == "" {
		return nil, unavailable
	}
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, unavailable
	}
	defer f.Close()
	// Check the open file, so it cannot be swapped after the check.
	var st unix.Stat_t
	if unix.Fstat(int(f.Fd()), &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFREG || st.Mode&0077 != 0 || int(st.Uid) != os.Geteuid() {
		return nil, unavailable
	}
	raw, err := io.ReadAll(io.LimitReader(f, 1024))
	defer clear(raw)
	key := bytes.TrimSpace(raw)
	if err != nil || !validKey(key) {
		return nil, unavailable
	}
	return bytes.Clone(key), nil
}

// SaveKey replaces the file in one step, readable by this user only.
func SaveKey(key []byte) error {
	path := secretPath()
	key = bytes.TrimSpace(key)
	if path == "" || !validKey(key) || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return unavailable
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".key-*") // 0600
	if err != nil {
		return unavailable
	}
	defer os.Remove(f.Name())
	_, err = f.Write(key)
	if cerr := f.Close(); err != nil || cerr != nil || os.Rename(f.Name(), path) != nil {
		return unavailable
	}
	return nil
}
