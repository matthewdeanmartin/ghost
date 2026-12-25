package main

import (
	"crypto/x509"
	"testing"
)

func TestLocalSiteName(t *testing.T) {
	c := &x509.Certificate{DNSNames: []string{"desk.localhost", "desk.local", "ghost.localhost", "ghost.local"}}
	for _, tc := range []struct{ label, mapped, want string }{
		{"desk", "", "desk.localhost"},
		{"desk", "desk.local", "desk.local"},
		{"desk", "ghost.local", "ghost.local"},
		{"other", "", "ghost.localhost"},
		{"bad/name", "", "ghost.localhost"},
	} {
		got := localSiteName(c, tc.label, func(s string) bool { return s == tc.mapped })
		if got != tc.want {
			t.Errorf("%+v got %q", tc, got)
		}
	}
	if defaultSiteURL(true, "desk.localhost") != "https://desk.localhost:8443/" || defaultSiteURL(false, "") != "http://127.0.0.1:8787/" {
		t.Fatal("wrong realm or protocol")
	}
}
