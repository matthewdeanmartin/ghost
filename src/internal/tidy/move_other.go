//go:build !windows

package tidy

import (
	"errors"
	"os"
)

func moveFile(string, string) error { return errors.New("tidy runs on Windows only") }
func pinDirectory(path string) (func(), error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !fi.IsDir() {
		return nil, errors.New(link)
	}
	return func() {}, nil
}
