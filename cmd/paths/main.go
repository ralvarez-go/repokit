// Command paths fails a repository that imports a retired or unknown
// go.ralva.dev module path.
//
//	go tool paths                 # scan the working directory
//	go tool paths -root .         # scan an explicit root
//	go tool paths -allow go.ralva.dev/extra
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"go.ralva.dev/repokit/paths"
)

func main() {
	root := flag.String("root", ".", "directory to scan")
	allow := flag.String("allow", "", "comma-separated module trees that are allowed besides the defaults")
	flag.Parse()

	cfg := paths.Config{Root: *root}
	if *allow != "" {
		cfg.Allowed = append(cfg.Allowed, paths.DefaultAllowed...)
		for prefix := range strings.SplitSeq(*allow, ",") {
			if prefix = strings.TrimSpace(prefix); prefix != "" {
				cfg.Allowed = append(cfg.Allowed, prefix)
			}
		}
	}

	result, err := paths.Check(cfg)
	if err != nil && !errors.Is(err, paths.ErrViolations) {
		fmt.Fprintln(os.Stderr, "paths:", err)
		os.Exit(1)
	}
	if len(result.Violations) > 0 {
		for _, v := range result.Violations {
			fmt.Fprintln(os.Stderr, v)
		}
		fmt.Fprintf(os.Stderr, "paths: %d retired or unknown import(s)\n", len(result.Violations))
		os.Exit(1)
	}
}
