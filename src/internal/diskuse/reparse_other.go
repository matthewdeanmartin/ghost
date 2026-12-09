//go:build !windows

package diskuse

import "io/fs"

func reparse(fi fs.FileInfo) bool { return fi.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0 }
