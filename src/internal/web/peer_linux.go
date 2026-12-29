package web

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"os/user"
	"strconv"

	"golang.org/x/sys/unix"
)

// SOCK_DIAG_BY_FAMILY, inet_diag_req_v2 and inet_diag_msg from linux/inet_diag.h.
// Request one established client socket, never a dump of unrelated connections.
const sockDiag = 20

var errPeer = errors.New("cannot verify loopback client ownership")

func sameUserCheck() (func(net.Addr, net.Addr) error, error) { return userCheck(uint32(os.Geteuid())) }

// ProxyCheck recognizes connections from the proxy's own account. Root and the
// ghost's account are refused: the point is to tell the proxy from both.
func ProxyCheck(name string) (func(local, remote net.Addr) error, error) {
	u, e := user.Lookup(name)
	if e != nil {
		return nil, e
	}
	uid, e := strconv.ParseUint(u.Uid, 10, 32)
	if e != nil || uid == 0 || int(uid) == os.Geteuid() {
		return nil, errors.New("the proxy needs an account of its own")
	}
	return userCheck(uint32(uid))
}

func userCheck(uid uint32) (func(net.Addr, net.Addr) error, error) {
	fd, e := diagSocket()
	if e != nil {
		return nil, e
	}
	unix.Close(fd)
	return func(local, remote net.Addr) error {
		l, lok := local.(*net.TCPAddr)
		r, rok := remote.(*net.TCPAddr)
		if !lok || !rok || !l.IP.Equal(net.IPv4(127, 0, 0, 1)) || !r.IP.Equal(l.IP) || r.Port <= 0 || l.Port <= 0 || r.Port > 65535 || l.Port > 65535 {
			return errPeer
		}
		return checkClient(r, l, uid)
	}, nil
}
func diagSocket() (int, error) {
	return unix.Socket(unix.AF_NETLINK, unix.SOCK_RAW|unix.SOCK_CLOEXEC, unix.NETLINK_SOCK_DIAG)
}
func checkClient(client, server *net.TCPAddr, uid uint32) error {
	fd, e := diagSocket()
	if e != nil {
		return e
	}
	defer unix.Close(fd)
	if e = unix.SetsockoptTimeval(fd, unix.SOL_SOCKET, unix.SO_RCVTIMEO, &unix.Timeval{Usec: 250000}); e != nil {
		return e
	}
	var req [72]byte
	native := binary.NativeEndian
	native.PutUint32(req[:], 72)
	native.PutUint16(req[4:], sockDiag)
	native.PutUint16(req[6:], unix.NLM_F_REQUEST)
	native.PutUint32(req[8:], 1)
	req[16], req[17] = unix.AF_INET, unix.IPPROTO_TCP
	native.PutUint32(req[20:], 1<<1)
	binary.BigEndian.PutUint16(req[24:], uint16(client.Port))
	binary.BigEndian.PutUint16(req[26:], uint16(server.Port))
	copy(req[28:], client.IP.To4())
	copy(req[44:], server.IP.To4())
	native.PutUint64(req[64:], ^uint64(0))
	if e = unix.Sendto(fd, req[:], 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); e != nil {
		return e
	}
	var buf [4096]byte
	n, _, flags, from, e := unix.Recvmsg(fd, buf[:], nil, 0)
	sender, ok := from.(*unix.SockaddrNetlink)
	if e != nil || !ok || sender.Pid != 0 || flags&unix.MSG_TRUNC != 0 {
		return errPeer
	}
	return verifyDiag(buf[:n], req[24:60], uid)
}
func verifyDiag(msg, tuple []byte, uid uint32) error {
	native := binary.NativeEndian
	if len(msg) < 88 || int(native.Uint32(msg)) != len(msg) || native.Uint16(msg[4:]) != sockDiag ||
		native.Uint16(msg[6:])&unix.NLM_F_MULTI != 0 || native.Uint32(msg[8:]) != 1 ||
		msg[16] != unix.AF_INET || msg[17] != 1 || !bytes.Equal(msg[20:56], tuple) ||
		native.Uint32(msg[80:]) != uid || native.Uint32(msg[84:]) == 0 {
		return errPeer
	}
	return nil
}
