package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/matthewdeanmartin/ghost/internal/vault"
)

func recoverSelf(args []string) int {
	fs := flag.NewFlagSet("recover-self", flag.ContinueOnError)
	dir := fs.String("repository", "", "snapshot directory")
	key := fs.String("key", "", "recovery key file (encrypted repositories only)")
	id := fs.String("snapshot", "", "snapshot ID or latest")
	out := fs.String("out", "", "new directory")
	if fs.Parse(args) != nil || fs.NArg() != 0 || *dir == "" || *id == "" || *out == "" {
		fs.Usage()
		return exitConfig
	}
	if err := vault.Recover(*dir, *key, *id, *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
