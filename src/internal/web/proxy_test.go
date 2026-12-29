package web

import (
	"context"
	"crypto/sha256"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProxyNeedsThePassword(t *testing.T) {
	s, _ := newTestServer(t)
	s.samePeer = func(net.Addr, net.Addr) error { return errors.New("somebody else") }
	s.proxy = &Proxy{Hash: sha256.Sum256([]byte("long-generated-password")), Host: "house.local"}
	ask := func(v peerVerdict, host, password string) int {
		r := httptest.NewRequest("GET", "/api/v1/capabilities", nil).WithContext(context.WithValue(context.Background(), peerKey{}, v))
		r.RemoteAddr, r.Host = "127.0.0.1:50000", host
		if password != "" {
			r.SetBasicAuth("anyone", password)
		}
		w := httptest.NewRecorder()
		s.secure(s.Handler()).ServeHTTP(w, r)
		return w.Code
	}
	proxied, stranger := peerVerdict{proxied: true}, peerVerdict{err: errors.New("no")}
	for _, c := range []struct {
		v              peerVerdict
		host, password string
		want           int
	}{
		{proxied, "house.local", "long-generated-password", http.StatusOK},
		{proxied, "house.local", "", http.StatusUnauthorized},
		{proxied, "house.local", "wrong", http.StatusUnauthorized},
		{proxied, "evil.example", "long-generated-password", http.StatusUnauthorized},
		{stranger, "house.local", "long-generated-password", http.StatusForbidden},
		{peerVerdict{}, "127.0.0.1:8787", "", http.StatusOK}, // the ghost's own user, over a tunnel
	} {
		if got := ask(c.v, c.host, c.password); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
	if s.Listen(context.Background(), Options{SameUser: true, Proxy: &Proxy{Host: "house.local", Check: s.samePeer}}) == nil {
		t.Fatal("served a proxy without a password")
	}
}
