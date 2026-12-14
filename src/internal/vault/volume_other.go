//go:build !windows

package vault

import "os"

// Only disposable fixture volumes are writable on non-Windows hosts.
func publish(pending, path string) error { return os.Rename(pending, path) }
func volumes() []Volume                  { return []Volume{} }
