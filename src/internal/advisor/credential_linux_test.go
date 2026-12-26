package advisor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxSecret(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if Ready() {
		t.Fatal("unexpected key")
	}
	if err := os.MkdirAll(filepath.Dir(secretPath()), 0700); err != nil {
		t.Fatal(err)
	}
	fake := "sk-or-" + "dummy-example"
	if err := os.WriteFile(secretPath(), []byte(fake+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := credential(); err != nil || string(got) != fake {
		t.Fatal("private key file refused")
	}
	if err := os.Chmod(secretPath(), 0640); err != nil {
		t.Fatal(err)
	}
	if Ready() {
		t.Fatal("accepted a key others can read")
	}
	if err := os.Rename(secretPath(), secretPath()+".real"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(secretPath()+".real", 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secretPath()+".real", secretPath()); err != nil {
		t.Fatal(err)
	}
	if Ready() {
		t.Fatal("followed a link")
	}
}
