package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/matthewdeanmartin/ghost/internal/diskuse"
)

// cmdSpace is the operator's own "where did the space go?", the job WinDirStat
// does: the same bounded scan the disk_usage sensor runs, printed. It stores
// nothing and compares with nothing.
func cmdSpace(ctx context.Context) int {
	fs := flag.NewFlagSet("space", flag.ExitOnError)
	limit := fs.Duration("time", 3*time.Minute, "stop after this long; totals are then lower bounds")
	depth := fs.Int("depth", 6, "folder levels to report")
	fs.Parse(os.Args[2:])
	root := `C:\`
	if fs.NArg() > 0 {
		root = fs.Arg(0)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "space:", err)
		return exitConfig
	}
	home, _ := os.UserHomeDir()
	r := diskuse.Scan(ctx, abs, diskuse.Options{MaxTime: *limit, ShowDepth: *depth,
		Skip: diskuse.Offlimits(filepath.VolumeName(abs)+`\`, home)})
	fmt.Print(diskuse.Report(r, nil))
	return exitOK
}
