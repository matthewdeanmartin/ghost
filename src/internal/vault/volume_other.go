//go:build !windows

package vault

import "os"

func samePath(a, b string) bool { return a == b }

// Only disposable fixture volumes are writable on non-Windows hosts.
func publish(pending, path string) error { return os.Rename(pending, path) }
func volumes() []Volume                  { return []Volume{} }

func householdRoots() []sourceRoot  { return nil }
func available(st os.FileInfo) bool { return st.Mode()&os.ModeSymlink == 0 }

func protect([]byte) ([]byte, error)   { return nil, os.ErrPermission }
func unprotect([]byte) ([]byte, error) { return nil, os.ErrPermission }
