// Command paths fails a repository that imports a retired or unknown
// go.ralva.dev module path.
//
//	go tool paths                 # scan the working directory
//	go tool paths --root .        # scan an explicit root
//	go tool paths --allow go.ralva.dev/extra
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"go.ralva.dev/repokit/paths"
)

type options struct {
	root  string
	allow string
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	opts := &options{}
	cmd := &cobra.Command{
		Use:          "paths",
		Short:        "Fail on retired or unknown go.ralva.dev module imports",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runCheck(cmd, opts)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&opts.root, "root", ".", "directory to scan")
	flags.StringVar(&opts.allow, "allow", "", "comma-separated module trees that are allowed besides the defaults")

	return cmd
}

func runCheck(cmd *cobra.Command, opts *options) error {
	cfg := paths.Config{Root: opts.root}
	if opts.allow != "" {
		cfg.Allowed = append(cfg.Allowed, paths.DefaultAllowed...)
		for prefix := range strings.SplitSeq(opts.allow, ",") {
			if prefix = strings.TrimSpace(prefix); prefix != "" {
				cfg.Allowed = append(cfg.Allowed, prefix)
			}
		}
	}

	result, err := paths.Check(cfg)
	if err != nil && !errors.Is(err, paths.ErrViolations) {
		return fmt.Errorf("paths: %w", err)
	}
	if len(result.Violations) > 0 {
		out := cmd.ErrOrStderr()
		for _, v := range result.Violations {
			fmt.Fprintln(out, v)
		}

		return fmt.Errorf("paths: %d retired or unknown import(s)", len(result.Violations))
	}

	return nil
}
