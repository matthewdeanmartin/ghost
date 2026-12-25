package main

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
)

// The name the admin site lives at. Certificates also cover ghost.localhost,
// which browsers resolve to loopback by themselves, and 127.0.0.1.
const siteHost = "ghost.local"

var localLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// The avatar can supply a label, never a destination outside loopback.
// Preserve existing installations with an explicit hosts mapping.
func tlsHost(cfg *config.Config, enabled bool) string {
	if !enabled {
		return ""
	}
	cert, _ := tlsFiles(cfg)
	raw, err := os.ReadFile(cert)
	if err != nil {
		return siteHost
	}
	c, err := parseCert(raw)
	if err != nil {
		return siteHost
	}
	return localSiteName(c, strings.ToLower(cfg.ShortName()), hostsHas)
}

func localSiteName(c *x509.Certificate, label string, mapped func(string) bool) string {
	if !localLabel.MatchString(label) {
		label = "ghost"
	}
	for _, name := range []string{label + ".local", siteHost, label + ".localhost", "ghost.localhost", "127.0.0.1"} {
		if strings.HasSuffix(name, ".local") && !mapped(name) {
			continue
		}
		if c.VerifyHostname(name) == nil {
			return name
		}
	}
	return siteHost
}

// cmdTLS reports on the admin site's certificate and prints how to make one.
//
// It does not install anything. Trusting a new root CA and editing the hosts
// file are the operator's decisions (safety rules #2 and #4): the first adds
// a certificate authority to their Windows trust store, the second needs an
// elevated editor. The ghost explains; the human does.
func cmdTLS(cfg *config.Config) int {
	cert, key := tlsFiles(cfg)
	fmt.Println("admin site certificate")
	fmt.Println("  cert:", cert)
	fmt.Println("  key: ", key)

	b, err := os.ReadFile(cert)
	switch {
	case err != nil:
		fmt.Println("  status: none yet")
	default:
		if c, err := parseCert(b); err != nil {
			fmt.Println("  status: unreadable:", err)
		} else {
			fmt.Println("  site:", defaultSiteURL(cfg.IsCanary(), tlsHost(cfg, true)))
			left := time.Until(c.NotAfter).Hours() / 24
			fmt.Printf("  names:  %s\n", strings.Join(append(c.DNSNames, ipStrings(c)...), ", "))
			fmt.Printf("  issuer: %s\n", c.Issuer.CommonName)
			fmt.Printf("  valid until %s (%.0f days)\n", c.NotAfter.Format("2006-01-02"), left)
		}
	}
	label := strings.ToLower(cfg.ShortName())
	if !localLabel.MatchString(label) {
		label = "ghost"
	}
	names := "ghost.local ghost.localhost 127.0.0.1"
	if label != "ghost" {
		names = label + ".localhost " + label + ".local " + names
	}
	fmt.Printf("  hosts entry for %s.local: %s\n", label, yesNo(hostsHas(label+".local")))

	fmt.Printf(`
to make one (once, as yourself, NOT elevated, except step 3):

  1. winget install FiloSottile.mkcert
  2. mkcert -install
       adds mkcert's own root CA to YOUR user's trust store. Windows asks
       to confirm. The CA key stays in %%LOCALAPPDATA%%\mkcert: never copy it
       anywhere, it can sign a certificate for any site.
  3. hosts entry, in an ELEVATED editor, add to
     C:\Windows\System32\drivers\etc\hosts:
       127.0.0.1  %s.local
     (skip it and use https://%s.localhost/ instead: browsers resolve
     *.localhost to loopback by themselves. No mDNS: it would announce the
     name on whatever network the laptop is on, hotel Wi-Fi included.)
  4. mkcert -cert-file "%s" -key-file "%s" %s
  5. restart the site: schtasks /End /TN "Ghost admin site" then /Run, or log out and in.

then: https://%s.localhost/
`, label, label, cert, key, names, label)
	return exitOK
}

func parseCert(b []byte) (*x509.Certificate, error) {
	blk, _ := pem.Decode(b)
	if blk == nil {
		return nil, fmt.Errorf("not PEM")
	}
	return x509.ParseCertificate(blk.Bytes)
}

func ipStrings(c *x509.Certificate) []string {
	var out []string
	for _, ip := range c.IPAddresses {
		out = append(out, ip.String())
	}
	return out
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// hostsHas reads the hosts file. Read-only; the ghost never writes it.
func hostsHas(name string) bool {
	b, err := os.ReadFile(`C:\Windows\System32\drivers\etc\hosts`)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "127.0.0.1" {
			continue
		}
		for _, h := range f[1:] {
			if strings.EqualFold(h, name) {
				return true
			}
		}
	}
	return false
}
