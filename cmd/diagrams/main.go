// Command diagrams writes the Mermaid sources into the markdown blocks that reference them.
//
//	go tool diagrams              # write
//	go tool diagrams -check       # fail when a block is out of date
//	go tool diagrams -roots README.md,docs -sources docs/diagrams
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ralvarezdev/repokit/diagrams"
)

func main() {
	check := flag.Bool("check", false, "report stale blocks and unreferenced sources instead of writing")
	sources := flag.String("sources", diagrams.DefaultSources, "directory with the .mmd sources")
	roots := flag.String("roots", "README.md,docs", "comma-separated files and directories to scan")
	flag.Parse()

	cfg := diagrams.Config{Sources: *sources, Roots: splitRoots(*roots)}
	var (
		result diagrams.Result
		err    error
	)
	if *check {
		result, err = diagrams.Check(cfg)
	} else {
		result, err = diagrams.Sync(cfg)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if !*check && len(result.Updated) > 0 {
		fmt.Println("updated: " + strings.Join(result.Updated, ", "))
	}
}

// splitRoots returns the roots of a comma-separated list, without empty entries.
func splitRoots(list string) []string {
	var roots []string
	for root := range strings.SplitSeq(list, ",") {
		if root = strings.TrimSpace(root); root != "" {
			roots = append(roots, root)
		}
	}

	return roots
}
