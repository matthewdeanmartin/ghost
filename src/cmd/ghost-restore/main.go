// Command ghost-restore requires no Ghost installation, network or local state.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/matthewdeanmartin/ghost/internal/vault"
	"golang.org/x/term"
)

func main() {
	repo := flag.String("repository", "", "folder containing identity.v1")
	out := flag.String("out", "", "new private output directory")
	day := flag.String("date", "latest", "latest or UTC YYYY-MM-DD")
	choice := flag.String("select", "all", "all, identity or exact relative path")
	flag.Parse()
	reader := bufio.NewReader(os.Stdin)
	ask := func(prompt string) string {
		fmt.Print(prompt)
		s, _ := reader.ReadString('\n')
		return strings.Trim(strings.TrimSpace(s), "\"")
	}
	if *repo == "" {
		*repo = ask("Repository folder > ")
		*day = ask("UTC date (Enter for latest) > ")
	}
	fmt.Print("Archive passphrase > ")
	pass, e := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if e != nil {
		fmt.Fprintln(os.Stderr, "Use an interactive terminal.")
		os.Exit(1)
	}
	plan, e := vault.Preview(*repo, string(pass), *day)
	clear(pass)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Printf("%d files, identity available %t, %d bytes before selection\n", len(plan.Files), plan.Identity != "", plan.Bytes)
	for _, name := range plan.Files {
		fmt.Printf("  %q\n", name)
	}
	if plan.Incomplete {
		fmt.Println("WARNING Missing, unfinished or unreadable batches. Only available versions are shown.")
	}
	if *out == "" {
		*choice = ask("Choose all, identity or one listed path > ")
		*out = ask("New private folder > ")
	}
	if *out == "" || ask("Extract and verify into this new folder? Type yes > ") != "yes" {
		return
	}
	if e = plan.Extract(*out, *choice); e != nil {
		fmt.Fprintln(os.Stderr, "Restore failed. Treat any output as incomplete.", e)
		os.Exit(1)
	}
	fmt.Println("Selected files verified. Nothing was activated.")
}
