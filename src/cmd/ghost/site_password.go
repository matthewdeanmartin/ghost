package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/web"
)

func siteHashPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(root) {
		return "", errors.New("no configuration folder for this account")
	}
	return filepath.Join(root, "ghost", "site.sha256"), nil
}

// siteProxy is the reverse proxy this installation answers, or nil. Anything
// missing stops the site: serving a home network without a password is worse
// than not serving it.
func siteProxy(c *config.Config) (*web.Proxy, error) {
	if c.Site.ProxyUser == "" {
		return nil, nil
	}
	u, err := url.Parse(c.Site.URL)
	if err != nil || u.Host == "" {
		return nil, errors.New("site.proxy_user needs site.url")
	}
	p := &web.Proxy{Host: u.Host}
	if p.Check, err = web.ProxyCheck(c.Site.ProxyUser); err != nil {
		return nil, err
	}
	path, err := siteHashPath()
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("no site password yet: run `ghost site password --prod`")
	}
	if n, err := hex.Decode(p.Hash[:], []byte(strings.TrimSpace(string(raw[:min(len(raw), 65)])))); err != nil || n != 32 {
		return nil, errors.New("the site password file is damaged: run `ghost site password --prod`")
	}
	return p, nil
}

// newSitePassword prints a new password once and keeps only its hash. 125
// random bits cannot be guessed, so the hash can be quick to check on a small
// computer.
func newSitePassword() error {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	text := strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(raw))[:25]
	password := strings.Join([]string{text[:5], text[5:10], text[10:15], text[15:20], text[20:]}, "-")
	path, err := siteHashPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(password))
	if err := os.WriteFile(path, []byte(hex.EncodeToString(sum[:])+"\n"), 0o600); err != nil {
		return err
	}
	fmt.Println(password)
	return nil
}
