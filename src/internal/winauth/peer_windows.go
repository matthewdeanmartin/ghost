//go:build windows

// Package winauth decides whether an admin-site connection comes from the
// Windows user who runs the ghost -- with no prompt, no password and no
// browser configuration.
//
// HOW. The admin site only listens on 127.0.0.1, so both ends of every
// connection are on this machine, and Windows knows which process owns the
// client end of each loopback TCP connection (GetExtendedTcpTable). From the
// process, its token gives the user's SID. The server accepts a connection
// only when that SID is the SID the server itself runs as. It is the Windows
// counterpart of Unix SO_PEERCRED.
//
// WHY NOT HTTP NEGOTIATE/NTLM, which was tried first (2026-12-09) and
// REVERTED. On this laptop the operator signs in with a Microsoft account
// (CloudAP). A Hello/PIN sign-in leaves no NTLM credentials in the session, so
// the in-process handshake failed with SEC_E_NO_CREDENTIALS (0x8009030E) on
// the client's second leg -- and a browser would therefore have PROMPTED for
// the Microsoft account email and password, the opposite of what was asked.
//
// WHAT THIS PROTECTS AGAINST, precisely:
//
//   - other Windows accounts on this laptop (their browser runs as them);
//   - anything reaching 127.0.0.1 that is not a process of the operator's:
//     containers and WSL VMs (their traffic arrives owned by a system
//     process), services, and the deliberately vulnerable lab stacks
//     (CONTRIBUTING.md safety rule #6).
//
// WHAT IT DOES NOT: code already running as the operator is the operator, as
// far as Windows is concerned. Nothing at this layer can tell them apart.
//
// Fails CLOSED: any lookup that cannot be completed is a refusal.
package winauth

import (
	"errors"
	"fmt"
	"net"
	"syscall"
	"unsafe"
)

var (
	iphlpapi                = syscall.NewLazyDLL("iphlpapi.dll")
	procGetExtendedTcpTable = iphlpapi.NewProc("GetExtendedTcpTable")
)

const (
	afInet                  = 2
	tcpTableOwnerPidAll     = 5
	errInsufficientBuffer   = 122
	processQueryLimitedInfo = 0x1000
)

// SelfSID is the SID of the user running this process.
func SelfSID() (string, error) {
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return "", err
	}
	defer tok.Close()
	return tokenSID(tok)
}

// PeerSID returns the SID of the user owning the process at the OTHER end of
// a loopback TCP connection, as seen from the server: local is the server's
// address, remote the client's.
func PeerSID(local, remote net.Addr) (string, uint32, error) {
	l, ok1 := local.(*net.TCPAddr)
	r, ok2 := remote.(*net.TCPAddr)
	if !ok1 || !ok2 {
		return "", 0, errors.New("winauth: not a TCP connection")
	}
	if !l.IP.IsLoopback() || !r.IP.IsLoopback() || r.IP.To4() == nil {
		return "", 0, errors.New("winauth: not an IPv4 loopback connection")
	}
	pid, err := clientPID(r.IP.To4(), r.Port, l.IP.To4(), l.Port)
	if err != nil {
		return "", 0, err
	}
	sid, err := processSID(pid)
	return sid, pid, err
}

// clientPID finds the row whose LOCAL end is the client's address and whose
// REMOTE end is the server's: the client's half of the connection.
func clientPID(cIP net.IP, cPort int, sIP net.IP, sPort int) (uint32, error) {
	return tcpOwner(func(row *[6]uint32) bool {
		return ipEq(row[1], cIP) && port(row[2]) == cPort && ipEq(row[3], sIP) && port(row[4]) == sPort
	})
}

// ListenerPID looks up the local IPv4 listener serving the configured endpoint.
func ListenerPID(ip net.IP, localPort int) (uint32, error) {
	ip = ip.To4()
	if ip == nil || !ip.IsLoopback() {
		return 0, errors.New("expected IPv4 loopback")
	}
	return tcpOwner(func(row *[6]uint32) bool {
		return row[0] == 2 && (row[1] == 0 || ipEq(row[1], ip)) && port(row[2]) == localPort
	})
}

func tcpOwner(matches func(*[6]uint32) bool) (uint32, error) {
	var size uint32
	r, _, _ := procGetExtendedTcpTable.Call(0, uintptr(unsafe.Pointer(&size)), 0, afInet, tcpTableOwnerPidAll, 0)
	if r != errInsufficientBuffer && r != 0 {
		return 0, fmt.Errorf("winauth: GetExtendedTcpTable size: %d", r)
	}
	// The table can grow between the two calls; retry with headroom.
	for attempt := 0; attempt < 3; attempt++ {
		size += 4096
		buf := make([]byte, size)
		r, _, _ = procGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)), 0, afInet, tcpTableOwnerPidAll, 0)
		if r == errInsufficientBuffer {
			continue
		}
		if r != 0 {
			return 0, fmt.Errorf("winauth: GetExtendedTcpTable: %d", r)
		}
		n := *(*uint32)(unsafe.Pointer(&buf[0]))
		const rowSize = 6 * 4 // MIB_TCPROW_OWNER_PID
		for i := uint32(0); i < n; i++ {
			off := 4 + int(i)*rowSize
			if off+rowSize > len(buf) {
				break
			}
			row := (*[6]uint32)(unsafe.Pointer(&buf[off]))
			if matches(row) {
				return row[5], nil
			}
		}
		return 0, errors.New("winauth: no TCP table row for this connection")
	}
	return 0, errors.New("winauth: TCP table kept growing")
}

// Addresses are stored in network byte order: the uint32's bytes, in memory
// order, are a.b.c.d. Ports are network-order in the low 16 bits.
func ipEq(v uint32, ip net.IP) bool {
	return byte(v) == ip[0] && byte(v>>8) == ip[1] && byte(v>>16) == ip[2] && byte(v>>24) == ip[3]
}

func port(v uint32) int { return int(v&0xff)<<8 | int(v>>8&0xff) }

func processSID(pid uint32) (string, error) {
	// LIMITED information is enough to open the token of a process running as
	// the same user, and is all an unelevated server can get (safety rule #2).
	// A process of another user cannot be opened at all, which is a refusal.
	h, err := syscall.OpenProcess(processQueryLimitedInfo, false, pid)
	if err != nil {
		return "", fmt.Errorf("winauth: cannot open client process %d: %w", pid, err)
	}
	defer syscall.CloseHandle(h)
	var tok syscall.Token
	if err := syscall.OpenProcessToken(h, syscall.TOKEN_QUERY, &tok); err != nil {
		return "", fmt.Errorf("winauth: cannot read client token: %w", err)
	}
	defer tok.Close()
	return tokenSID(tok)
}

func tokenSID(tok syscall.Token) (string, error) {
	u, err := tok.GetTokenUser()
	if err != nil {
		return "", err
	}
	return u.User.Sid.String()
}
