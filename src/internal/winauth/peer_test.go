//go:build windows

package winauth

import (
	"net"
	"os"
	"testing"
)

// A real loopback connection, both ends in this process: the peer must be
// found, must be this process, and must be this user.
func TestPeerIsThisUser(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			done <- c
		}
	}()
	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	server := <-done
	defer server.Close()

	sid, pid, err := PeerSID(server.LocalAddr(), server.RemoteAddr())
	if err != nil {
		t.Fatal(err)
	}
	if int(pid) != os.Getpid() {
		t.Errorf("peer pid %d, want this process %d", pid, os.Getpid())
	}
	self, err := SelfSID()
	if err != nil {
		t.Fatal(err)
	}
	if sid != self {
		t.Errorf("peer sid %s, want %s", sid, self)
	}
}

// A connection that is not in the table must be refused, not guessed at.
func TestUnknownConnectionIsRefused(t *testing.T) {
	l := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 1}
	r := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 2}
	if _, _, err := PeerSID(l, r); err == nil {
		t.Fatal("an invented connection was attributed to someone")
	}
	lan := &net.TCPAddr{IP: net.IPv4(192, 168, 1, 5), Port: 443}
	if _, _, err := PeerSID(l, lan); err == nil {
		t.Fatal("a non-loopback peer was not refused")
	}
}
