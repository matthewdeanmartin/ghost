//go:build !linux

package web

import (
	"errors"
	"net"
)

// ProxyCheck needs Linux. On a laptop the site answers its own user only.
func ProxyCheck(string) (func(local, remote net.Addr) error, error) {
	return nil, errors.New("a reverse proxy is supported on Linux only")
}
