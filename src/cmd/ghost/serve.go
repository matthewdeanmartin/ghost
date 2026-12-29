package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/postoffice"
	"github.com/matthewdeanmartin/ghost/internal/resident"
	"github.com/matthewdeanmartin/ghost/internal/sensor"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/web"
)

// Ports. Production gets the real HTTPS port so the address is just
// https://ghost.local/. Binding 443 on 127.0.0.1 needs no elevation on Windows
// (there are no privileged ports), so safety rule #2 holds.
const (
	portProdTLS    = 443
	portProdHTTP   = 8787
	portCanaryTLS  = 8443
	portCanaryHTTP = 8788
)

// cmdServe runs the admin site.
//
// There is no --host flag and there will not be one. The bind address is
// 127.0.0.1, compiled in. The operator uses hotel Wi-Fi; a console listing this
// machine's disks, installed software and pending reboots, reachable from the
// hotel network, is a gift to whoever else is on it.
//
// If this ever needs to be reachable from another device, the answer is an SSH
// tunnel, which authenticates. Not a wider bind.
func cmdServe(ctx context.Context, cfg *config.Config) int {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	port := fs.Int("port", 0, "port on 127.0.0.1 (default: 443 with a certificate, else 8787; canary 8443/8788)")
	canary := fs.Bool("canary", false, "serve the canary ghost's record instead of production's")
	plain := fs.Bool("http", false, "plain HTTP even when a certificate is present")
	sameUser := fs.Bool("same-user", true, "answer only processes running as the user who runs the ghost")
	_ = fs.Bool("prod", true, "accepted for consistency: this is production unless --canary")
	fs.Parse(os.Args[2:])

	ctx = followHostedParent(ctx)

	if *canary && !cfg.IsCanary() {
		cfg.UseCanary()
	}
	cert, key := tlsFiles(cfg)
	useTLS := !*plain && fileExists(cert) && fileExists(key)
	if !useTLS {
		cert, key = "", ""
	}
	if *port == 0 {
		switch {
		case cfg.IsCanary() && useTLS:
			*port = portCanaryTLS
		case cfg.IsCanary():
			*port = portCanaryHTTP
		case useTLS:
			*port = portProdTLS
		default:
			*port = portProdHTTP
		}
	}

	st, err := store.Open(cfg.DBPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	defer st.Close()

	srv, err := web.New(st, cfg, func(f string, a ...any) {
		fmt.Printf(f+"\n", a...)
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	host := tlsHost(cfg, useTLS)
	srv.Serve = web.ServeInfo{URL: siteURL(host, *port), OtherURL: defaultSiteURL(!cfg.IsCanary(), host),
		TLS: useTLS, SameUser: *sameUser}
	if useTLS {
		if b, err := os.ReadFile(cert); err == nil {
			if c, err := parseCert(b); err == nil {
				srv.Serve.CertExpiry = c.NotAfter
				srv.Serve.CertNames = strings.Join(append(c.DNSNames, ipStrings(c)...), ", ")
			}
		}
	}
	proxy, err := siteProxy(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "home network:", err)
		return exitConfig
	}
	if proxy != nil {
		srv.Serve.URL = cfg.Site.URL
	}
	srv.Serve.PostOffice = startPostOffice(ctx, cfg, *sameUser)
	go watchHarness(ctx, cfg, st, srv)
	go watchHouse(ctx, cfg)

	fmt.Printf("ghost admin site (%s): %s\n", cfg.Realm, srv.Serve.URL)
	fmt.Println("  loopback only. ctrl-c to stop.")
	if !useTLS && !*plain {
		fmt.Println("  no certificate yet: see `ghost tls`")
	}
	err = srv.Listen(ctx, web.Options{Port: *port, CertFile: cert, KeyFile: key, SameUser: *sameUser, Proxy: proxy})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	return exitOK
}

// The post office's ports (S46): SMTP for Thunderbird to send, POP3 for it
// to fetch. Loopback only, like the site.
const (
	portProdSMTP   = 2525
	portProdPOP3   = 1110
	portCanarySMTP = 2526
	portCanaryPOP3 = 1111
)

// startPostOffice runs the post office beside the site and says where it
// listens. A failure is reported, not fatal: the site is still worth serving.
func startPostOffice(ctx context.Context, cfg *config.Config, sameUser bool) string {
	sp, pp := portProdSMTP, portProdPOP3
	if cfg.IsCanary() {
		sp, pp = portCanarySMTP, portCanaryPOP3
	}
	o := &postoffice.Office{Recipient: cfg.Recipient, RecipientBox: cfg.MaildirPath(), GhostBox: cfg.InboxPath(),
		Logf: func(f string, a ...any) { fmt.Printf(f+"\n", a...) }}
	if sameUser {
		chk, err := web.SameUserCheck()
		if err != nil {
			fmt.Fprintln(os.Stderr, "post office not started:", err)
			return "not running: " + err.Error()
		}
		o.Check = chk
	}
	if err := o.Start(ctx, sp, pp); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return "not running: " + err.Error()
	}
	where := fmt.Sprintf("SMTP 127.0.0.1:%d, POP3 127.0.0.1:%d", sp, pp)
	fmt.Println("  post office:", where)
	return where
}

// watchHarness re-reads the harness sensor for the tasks page: first shortly
// after start (so a port this site has only just bound reads as up), then
// every 5 minutes. Not stored -- the stored harness reading belongs to runs.
func watchHarness(ctx context.Context, cfg *config.Config, st *store.Store, srv *web.Server) {
	configureSensors(cfg, st)
	h, harness := sensor.Get("harness")
	t := time.NewTimer(3 * time.Second)
	defer t.Stop()
	overdue := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if !cfg.IsCanary() {
				eligible, _ := batteryGate(ctx, cfg)
				if eligible {
					resident.Watch(ctx, cfg)
				}
				if err := st.Pulse(ctx, time.Now(), eligible); err != nil {
					fmt.Println("availability:", err)
				}
				late, err := st.WakeOverdue(ctx, time.Now(), cfg.Schedule.EveryHours)
				if err != nil {
					fmt.Println("wake-up:", err)
				}
				if !harness {
					late = false // systemd catches up on a missed wake-up itself
				}
				var ask bool
				if overdue, ask = askForWake(overdue, eligible && late); ask {
					fmt.Println("wake-up overdue: asking Windows to start it")
					if err := resident.Wake(ctx); err != nil {
						fmt.Println("wake-up:", err)
					}
				}
			}
			if harness {
				srv.SetHarness(h.Read(ctx))
			}
			t.Reset(5 * time.Minute)
		}
	}
}

// askForWake waits for two late heartbeats in a row. After a boot or a night's
// sleep Windows starts the missed wake-up itself, and the model needs a minute. Then
// it leaves half an hour between requests.
func askForWake(beats int, late bool) (int, bool) {
	if !late {
		return min(beats, 0), false
	}
	if beats++; beats >= 2 {
		return -4, true
	}
	return beats, false
}

func defaultSiteURL(canary bool, host string) string {
	tls := host != ""
	switch {
	case !canary && tls:
		return siteURL(host, portProdTLS)
	case !canary:
		return siteURL("", portProdHTTP)
	case tls:
		return siteURL(host, portCanaryTLS)
	}
	return siteURL("", portCanaryHTTP)
}

func tlsFiles(cfg *config.Config) (cert, key string) {
	return filepath.Join(cfg.TLSDir(), "ghost.pem"), filepath.Join(cfg.TLSDir(), "ghost-key.pem")
}

func siteURL(host string, port int) string {
	switch {
	case host != "" && port == 443:
		return "https://" + host + "/"
	case host != "":
		return fmt.Sprintf("https://%s:%d/", host, port)
	}
	return fmt.Sprintf("http://127.0.0.1:%d/", port)
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
