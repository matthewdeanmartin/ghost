//go:build windows

package web

import (
	"fmt"
	"net"

	"github.com/matthewdeanmartin/ghost/internal/winauth"
)

// sameUserCheck returns a per-connection check: the client process must run
// as the same Windows user as this server. See internal/winauth.
func sameUserCheck() (func(local, remote net.Addr) error, error) {
	self, err := winauth.SelfSID()
	if err != nil {
		return nil, err
	}
	return func(local, remote net.Addr) error {
		sid, pid, err := winauth.PeerSID(local, remote)
		if err != nil {
			return err
		}
		if sid != self {
			return fmt.Errorf("client process %d runs as another user", pid)
		}
		return nil
	}, nil
}
