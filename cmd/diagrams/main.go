// Command diagrams writes Mermaid sources into the markdown blocks that reference them,
// and bakes viewer-safe white backgrounds + xml:space="preserve" into rendered SVGs.
//
//	go tool diagrams                       # write markdown blocks (alias: sync)
//	go tool diagrams check                 # fail when a block is out of date
//	go tool diagrams bake a.svg b.svg      # bake background rect + xml:space="preserve"
//	go tool diagrams --roots README.md,docs --sources docs/diagrams
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"go.ralva.dev/repokit/diagrams"
)

type options struct {
	sources string
	roots   string
	check   bool
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	opts := &options{}
	root := &cobra.Command{
		Use:          "diagrams",
		Short:        "Sync, check, and bake Mermaid diagrams",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.check {
				return runCheck(opts)
			}

			return runSync(cmd, opts)
		},
	}

	flags := root.PersistentFlags()
	flags.StringVar(&opts.sources, "sources", diagrams.DefaultSources, "directory with the .mmd sources")
	flags.StringVar(&opts.roots, "roots", "README.md,docs", "comma-separated files and directories to scan")
	root.Flags().BoolVar(&opts.check, "check", false, "report stale blocks and unreferenced sources instead of writing")

	root.AddCommand(
		&cobra.Command{
			Use:   "sync",
			Short: "Write Mermaid sources into referencing markdown blocks",
			RunE: func(cmd *cobra.Command, _ []string) error {
				return runSync(cmd, opts)
			},
		},
		&cobra.Command{
			Use:   "check",
			Short: "Report stale markdown blocks and unreferenced sources",
			RunE: func(_ *cobra.Command, _ []string) error {
				return runCheck(opts)
			},
		},
		&cobra.Command{
			Use:   "bake <file.svg>...",
			Short: "Bake white background and xml:space=preserve into SVG files",
			Args:  cobra.MinimumNArgs(1),
			RunE: func(_ *cobra.Command, args []string) error {
				return runBake(args)
			},
		},
	)

	return root
}

func runSync(cmd *cobra.Command, opts *options) error {
	result, err := diagrams.Sync(diagrams.Config{
		Sources: opts.sources,
		Roots:   splitRoots(opts.roots),
	})
	if err != nil {
		return fmt.Errorf("diagrams sync: %w", err)
	}
	if len(result.Updated) > 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "updated: "+strings.Join(result.Updated, ", "))
	}

	return nil
}

func runCheck(opts *options) error {
	if _, err := diagrams.Check(diagrams.Config{
		Sources: opts.sources,
		Roots:   splitRoots(opts.roots),
	}); err != nil {
		return fmt.Errorf("diagrams check: %w", err)
	}

	return nil
}

func runBake(paths []string) error {
	for _, path := range paths {
		if _, err := diagrams.BakeSVG(path); err != nil {
			return fmt.Errorf("bake %s: %w", path, err)
		}
	}

	return nil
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
