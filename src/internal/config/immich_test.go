package config

import "testing"

func TestImmichLoopback(t *testing.T) {
	for _, url := range []string{"http://192.0.2.1:2283", "http://localhost:123@example.invalid:2283", "http://127.0.0.1.example.invalid:2283"} {
		c := Default()
		c.Immich.URL = url
		if c.validate() == nil {
			t.Fatal(url)
		}
	}
}
