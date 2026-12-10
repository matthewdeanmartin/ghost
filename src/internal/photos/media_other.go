//go:build !windows

package photos

import (
	"os"
	"time"
)

func openMedia(path string) (*os.File, error) { return os.Open(path) }
func creation(st os.FileInfo) time.Time       { return st.ModTime() }
