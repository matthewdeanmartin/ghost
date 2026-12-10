package config

import "testing"

func TestBackupRequiresAbsoluteDir(t *testing.T) {
	for _, dir := range []string{"", "relative"} {
		c := Default()
		c.Backup.Enabled = true
		c.Backup.Dir = dir
		if err := c.validate(); err == nil {
			t.Fatal(dir)
		}
	}
}
