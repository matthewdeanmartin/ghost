package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/matthewdeanmartin/ghost/internal/config"
	"github.com/matthewdeanmartin/ghost/internal/store"
	"github.com/matthewdeanmartin/ghost/internal/web"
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
	port := fs.Int("port", 8787, "port on 127.0.0.1")
	fs.Parse(os.Args[2:])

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
	fmt.Printf("ghost admin site: http://%s\n", web.Addr(*port))
	fmt.Println("  loopback only. ctrl-c to stop.")
	if err := srv.Listen(ctx, *port); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return exitFailed
	}
	return exitOK
}
