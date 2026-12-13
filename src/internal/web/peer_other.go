//go:build !windows && !linux

package web

import (
	"errors"
	"net"
)

// The ghost runs on Windows. Elsewhere the check is unavailable, and Listen
// refuses to serve rather than serve without it.
func sameUserCheck() (func(local, remote net.Addr) error, error) {
	return nil, errors.New("same-user check is implemented for Windows only")
}
