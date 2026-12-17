// Package archgate enforces a repository's import-direction rules from a
// declarative table: every edge a rule forbids is a finding, and a baseline of
// accepted edges may only shrink.
//
// It reads each package's direct imports with go/build, so it needs no module
// resolution and runs as part of the unit tests.
package archgate

import (
	"errors"
	"fmt"
	"go/build"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Edge is one package-to-import dependency, relative to the module root. The
// module root package is ".".
type Edge struct {
	From string
	To   string
}

// Rule forbids an import: when From matches the importing package and To
// matches the imported path, the edge is a finding unless the baseline accepts
// it. Both patterns are module-relative; a To that leaves the module is the
// full import path.
//
// A pattern is exact, or a prefix when it ends in "/**", or a shell pattern
// per path segment when it holds a "*" (path.Match).
type Rule struct {
	// Name is the rule's short label, used in the finding.
	Name string
	// From matches the importing package.
	From string
	// To matches the imported package or external path.
	To string
	// Reason says why the import is forbidden.
	Reason string
}

// Config describes one module to gate.
type Config struct {
	// Exceptions is the baseline of accepted edges and why they exist. It may
	// only shrink: an entry that no longer matches is a finding too.
	Exceptions map[Edge]string
	// ModulePath is the module's import path.
	ModulePath string
	// Root is the module root, relative to the running package.
	Root string
	// Rules are the forbidden edges.
	Rules []Rule
	// IncludeTests also reads test imports.
	IncludeTests bool
}

// Layer is one rank in a layered architecture, lowest first. A package of a
// layer may import its own layer or a lower one, never a higher one.
type Layer struct {
	// Name is the layer's label, used in the generated rule.
	Name string
	// Patterns are the package path patterns of the layer, matched as in Rule.
	Patterns []string
}

// Finding is one violation: a forbidden edge, or a stale baseline entry.
type Finding struct {
	Edge
	// Rule is the rule's name, or "baseline" for a stale entry.
	Rule string
	// Reason says why it is a finding.
	Reason string
}

// Check walks every package of the module and returns the findings, sorted.
func Check(cfg Config) ([]Finding, error) {
	if cfg.ModulePath == "" || cfg.Root == "" {
		return nil, errors.New("archgate: module path and root are required")
	}

	edges, err := scan(cfg)
	if err != nil {
		return nil, err
	}

	matched := make(map[Edge]bool, len(cfg.Exceptions))
	var findings []Finding

	for _, e := range edges {
		rule, ok := cfg.match(e)
		if !ok {
			continue
		}
		if _, accepted := cfg.Exceptions[e]; accepted {
			matched[e] = true

			continue
		}

		findings = append(findings, Finding{
			Edge: e, Rule: rule.Name, Reason: rule.Reason,
		})
	}

	for _, e := range sortedEdges(cfg.Exceptions) {
		if !matched[e] {
			findings = append(findings, Finding{
				Edge: e, Rule: "baseline", Reason: "exception no longer needed, delete it",
			})
		}
	}

	sort.Slice(findings, func(i, j int) bool {
		if findings[i].From != findings[j].From {
			return findings[i].From < findings[j].From
		}

		return findings[i].To < findings[j].To
	})

	return findings, nil
}

// match returns the first rule that forbids e.
func (c Config) match(e Edge) (Rule, bool) {
	for _, r := range c.Rules {
		if Match(r.From, e.From) && Match(r.To, e.To) {
			return r, true
		}
	}

	return Rule{}, false
}

// Match reports whether pattern matches p: exact, a prefix ending in "/**", or
// a per-segment shell pattern.
func Match(pattern, p string) bool {
	switch {
	case pattern == p:
		return true
	case strings.HasSuffix(pattern, "/**"):
		prefix := strings.TrimSuffix(pattern, "/**")

		return p == prefix || strings.HasPrefix(p, prefix+"/")
	case strings.Contains(pattern, "*"):
		ok, err := path.Match(pattern, p)

		return err == nil && ok
	default:
		return false
	}
}

// scan lists the module's packages and their imports as module-relative edges.
func scan(cfg Config) ([]Edge, error) {
	var edges []Edge
	err := filepath.WalkDir(cfg.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(cfg.Root, p)
		if err != nil {
			return fmt.Errorf("archgate: rel %s: %w", p, err)
		}
		rel = filepath.ToSlash(rel)
		if rel != "." {
			if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			if skipDir(d.Name()) {
				return filepath.SkipDir
			}
		}

		info, err := build.ImportDir(p, 0)
		if err != nil {
			if _, ok := errors.AsType[*build.NoGoError](err); ok {
				return nil
			}

			return fmt.Errorf("archgate: import %s: %w", rel, err)
		}

		imports := info.Imports
		if cfg.IncludeTests {
			imports = append(imports, info.TestImports...)
		}
		for _, imp := range imports {
			edges = append(edges, Edge{From: rel, To: cfg.relative(imp)})
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("archgate: walk %s: %w", cfg.Root, err)
	}

	return edges, nil
}

// relative maps an import path to the module-relative form, or keeps it whole
// when it leaves the module.
func (c Config) relative(imp string) string {
	to, ok := strings.CutPrefix(imp, c.ModulePath)
	if !ok {
		return imp
	}
	to = strings.TrimPrefix(to, "/")
	if to == "" {
		return "."
	}

	return to
}

// skipDir reports whether a directory is never scanned.
func skipDir(name string) bool {
	switch name {
	case ".git", ".codegraph", ".task", "node_modules", "vendor", "testdata", "dist":
		return true
	default:
		return false
	}
}

// sortedEdges returns the baseline's edges in a stable order.
func sortedEdges(exceptions map[Edge]string) []Edge {
	out := make([]Edge, 0, len(exceptions))
	for e := range exceptions {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}

		return out[i].To < out[j].To
	})

	return out
}

// String renders the edge as "from -> to".
func (e Edge) String() string {
	return e.From + " -> " + e.To
}

// LayerRules returns one deny rule for every ordered pair where a lower layer
// imports a higher one, so a repo declares its ranks instead of writing each
// pair by hand.
func LayerRules(layers []Layer) []Rule {
	var rules []Rule
	for i, from := range layers {
		for j, to := range layers {
			if j <= i {
				continue
			}
			for _, fromPattern := range from.Patterns {
				for _, toPattern := range to.Patterns {
					rules = append(rules, Rule{
						Name:   "layer:" + from.Name + "->" + to.Name,
						From:   fromPattern,
						To:     toPattern,
						Reason: from.Name + " must not import " + to.Name + " (a higher layer)",
					})
				}
			}
		}
	}

	return rules
}
