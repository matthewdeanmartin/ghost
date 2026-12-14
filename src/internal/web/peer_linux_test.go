package web

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestLinuxPeerTuple(t *testing.T) {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer ln.Close()
	check, e := sameUserCheck()
	if e != nil {
		t.Fatal(e)
	}
	for range 3 {
		client, e := net.Dial("tcp4", ln.Addr().String())
		if e != nil {
			t.Fatal(e)
		}
		defer client.Close()
		conn, e := ln.Accept()
		if e != nil {
			t.Fatal(e)
		}
		defer conn.Close()
		l, r := conn.LocalAddr().(*net.TCPAddr), conn.RemoteAddr().(*net.TCPAddr)
		if e = check(l, r); e != nil {
			t.Fatal(e)
		}
		if checkClient(r, l, uint32(os.Geteuid())+1) == nil {
			t.Fatal("accepted different UID")
		}
		if check(l, &net.TCPAddr{IP: net.IPv4(127, 0, 0, 2), Port: r.Port}) == nil {
			t.Fatal("wrong tuple")
		}
		client.Close()
		if check(l, r) == nil {
			t.Fatal("accepted closed connection")
		}
	}
}
func TestObservationRoutes(t *testing.T) {
	h := observationHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	for path, want := range map[string]int{"/api/v1/diary": 200, "/api/v1/self": 200, "/api/v1/memory": 200,
		"/api/v1/wakings": 200, "/api/v1/wakings/1": 200, "/api/v1/capabilities": 200,
		"/api/v1/harness/model": 200, "/api/v1/harness/storage": 200, "/api/v1/settings/set": 404,
		"/api/v1/mail": 404, "/api/v1/chat/notice": 404, "/api/v1/chat": 404, "/api/v1/runs": 200, "/api/v1/sensors/linux_disk": 200, "/api/v1/tasks": 404, "/api/v1/docker": 404} {
		for _, method := range []string{"GET", "POST"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
			if method == "POST" {
				want = 405
			}
			if w.Code != want {
				t.Fatal(method, path, w.Code)
			}
		}
	}
}
