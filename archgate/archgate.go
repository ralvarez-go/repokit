// Package archgate enforces a repository's import-direction rules from a
// declarative table: every edge a rule forbids is a finding, and a baseline of
// accepted edges may only shrink.
//
// It reads each package's direct imports with go/build, so it needs no module
// resolution and runs as part of the unit tests.
package archgate

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	// ScopeAny reads production and test imports.
	ScopeAny Scope = iota
	// ScopeProd reads production imports only.
	ScopeProd
	// ScopeTest reads test imports only.
	ScopeTest
)

// ruleBaseline is the finding rule of a stale baseline entry.
const ruleBaseline = "baseline"

// Edge is one package-to-import dependency, relative to the module root. The
// module root package is ".". Test marks an import made from a _test.go file.
type Edge struct {
	From string
	To   string
	Test bool
}

// Package is one parsed package of the module.
type Package struct {
	// Path is the package directory relative to the module root; "." is the
	// root package.
	Path string
	// Name is the declared package name.
	Name string
	// Imports are the package's direct imports, production and test.
	Imports []Edge
}

// Scope says which imports a rule reads.
type Scope uint8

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
	// Ranks, when set, limits the rule to importing packages whose rank is in
	// the list. It is how a framework deny applies to the inward packages only,
	// while an adapter of the same context may still use the framework.
	Ranks []int
	// Scope limits the rule to production or test imports; the zero value
	// reads both.
	Scope Scope
}

// Layer is one rank in a layered architecture, lowest first. A package of a
// layer may import its own layer or a lower one, never a higher one.
type Layer struct {
	// Name is the layer's label, used in the generated rule.
	Name string
	// Patterns are the package path patterns of the layer, matched as in Rule.
	Patterns []string
}

// Config describes one module to gate.
type Config struct {
	// Exceptions is the baseline of accepted edges and why they exist. It may
	// only shrink: an entry that no longer matches is a finding too.
	Exceptions map[Edge]string
	// UnreachedExceptions is the baseline for Unreached, with the same
	// shrink-only rule.
	UnreachedExceptions map[string]string
	// PackageNameExceptions is the baseline for PackageNames, with the same
	// shrink-only rule.
	PackageNameExceptions map[string]string
	// Rank assigns a layer rank to a package path, lowest first. An import
	// from a lower rank to a higher one is a finding unless the baseline
	// accepts it; an unranked package is not read.
	Rank func(pkg string) (rank int, ok bool)
	// ModulePath is the module's import path.
	ModulePath string
	// Root is the module root, relative to the running package.
	Root string
	// Rules are the forbidden edges.
	Rules []Rule
	// IncludeTests applies the any-scope rules to test imports too. A
	// test-scoped rule always reads them.
	IncludeTests bool
}

// Finding is one violation: a forbidden edge, or a stale baseline entry.
type Finding struct {
	// Rule is the rule's name, or ruleBaseline for a stale entry.
	Rule string
	// Reason says why it is a finding.
	Reason string
	Edge
}

// SymbolRule reports a selector expression, in an interface or function type
// declaration, that names a symbol of a package the rule forbids. It is the
// AST-level rule an import gate cannot see: a port that names another
// context's model is coupled even when the import is declared elsewhere.
type SymbolRule struct {
	// Forbid decides whether importPath, named in the file at path, is a
	// violation.
	Forbid func(path, importPath string) bool
	// Name is the rule's short label, used in the finding.
	Name string
	// Files is a slash-separated glob, relative to the module root, of the
	// files to parse.
	Files string
	// Reason says why the symbol is forbidden.
	Reason string
	// IncludeTests also parses _test.go files.
	IncludeTests bool
}

// Check walks every package of the module and returns the findings, sorted.
func Check(cfg Config) ([]Finding, error) {
	pkgs, err := scan(cfg)
	if err != nil {
		return nil, err
	}

	matched := make(map[Edge]bool, len(cfg.Exceptions))
	var findings []Finding

	for _, p := range pkgs {
		for _, e := range p.Imports {
			name, reason, ok := cfg.violation(e)
			if !ok {
				continue
			}
			if _, accepted := cfg.Exceptions[e]; accepted {
				matched[e] = true

				continue
			}

			findings = append(findings, finding(e, name, reason))
		}
	}

	for _, e := range sortedEdges(cfg.Exceptions) {
		if !matched[e] {
			findings = append(findings, finding(e, ruleBaseline, "exception no longer needed, delete it"))
		}
	}

	return sortFindings(findings), nil
}

// Unreached reports every package of the module that no other package imports,
// and every exception that no longer matches. The root package and main
// packages are entries, so they are never reported.
func Unreached(cfg Config) ([]Finding, error) {
	pkgs, err := scan(cfg)
	if err != nil {
		return nil, err
	}

	reached := make(map[string]bool, len(pkgs))
	for _, p := range pkgs {
		if p.Path == "." || p.Name == "main" {
			reached[p.Path] = true
		}
		for _, e := range p.Imports {
			if e.To == p.Path {
				continue
			}
			reached[e.To] = true
		}
	}

	var findings []Finding
	for _, p := range pkgs {
		if reached[p.Path] {
			continue
		}
		if _, accepted := cfg.UnreachedExceptions[p.Path]; accepted {
			continue
		}
		findings = append(findings, finding(Edge{From: ".", To: p.Path}, "unreached", "no package imports it"))
	}
	for p, reason := range cfg.UnreachedExceptions {
		if reached[p] {
			findings = append(findings, finding(
				Edge{From: ".", To: p}, ruleBaseline,
				"unreached exception no longer needed ("+reason+"), delete it",
			))
		}
	}

	return sortFindings(findings), nil
}

// PackageNames reports every package whose declared name differs from its
// directory, and every exception that no longer matches. main packages and
// directories named gen are skipped: the process and the generated contract
// name themselves.
func PackageNames(cfg Config) ([]Finding, error) {
	pkgs, err := scan(cfg)
	if err != nil {
		return nil, err
	}

	matched := make(map[string]bool, len(cfg.PackageNameExceptions))
	var findings []Finding
	for _, p := range pkgs {
		if p.Path == "." || p.Name == "main" || filepath.Base(p.Path) == "gen" {
			continue
		}
		want := filepath.Base(p.Path)
		if p.Name == want {
			continue
		}
		if _, accepted := cfg.PackageNameExceptions[p.Path]; accepted {
			matched[p.Path] = true

			continue
		}
		findings = append(findings, finding(
			Edge{From: p.Path, To: want}, "package-name",
			fmt.Sprintf("declares package %s; the directory says %s", p.Name, want),
		))
	}
	for p, reason := range cfg.PackageNameExceptions {
		if !matched[p] {
			findings = append(findings, finding(
				Edge{From: p}, ruleBaseline,
				"package-name exception no longer needed ("+reason+"), delete it",
			))
		}
	}

	return sortFindings(findings), nil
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

// finding builds a Finding.
func finding(e Edge, rule, reason string) Finding {

	return Finding{Edge: e, Rule: rule, Reason: reason}
}

// Match reports whether pattern matches p. A pattern is a slash-separated
// sequence of segments: a literal or shell pattern per segment (path.Match), and
// "**" which matches zero or more segments. So "auth/**" is auth and everything
// below it, "*/mcp/**" is every context's MCP tree, and "**/postgres/**" is any
// Postgres adapter.
func Match(pattern, p string) bool {
	return matchSegments(strings.Split(pattern, "/"), strings.Split(p, "/"))
}

// matchSegments matches the remaining pattern segments against the remaining
// path segments.
func matchSegments(pattern, segments []string) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}
	if pattern[0] == "**" {
		if len(pattern) == 1 {
			return true
		}
		for i := range len(segments) + 1 {
			if matchSegments(pattern[1:], segments[i:]) {
				return true
			}
		}

		return false
	}
	if len(segments) == 0 {
		return false
	}
	ok, err := path.Match(pattern[0], segments[0])

	return err == nil && ok && matchSegments(pattern[1:], segments[1:])
}

// violation returns the first rule or rank that forbids e.
func (c Config) violation(e Edge) (name, reason string, ok bool) {
	fromRank, fromOK := 0, false
	if c.Rank != nil {
		fromRank, fromOK = c.Rank(e.From)
	}
	if r, ok := c.match(e, fromRank, fromOK); ok {
		return r.Name, r.Reason, true
	}
	if c.Rank == nil || (e.Test && !c.IncludeTests) {
		return "", "", false
	}
	toRank, toOK := c.Rank(e.To)
	if !fromOK || !toOK || toRank <= fromRank {
		return "", "", false
	}

	return "rank", fmt.Sprintf("%s (rank %d) imports %s (rank %d)", e.From, fromRank, e.To, toRank), true
}

// match returns the first rule that forbids e, given the rank of its source.
func (c Config) match(e Edge, fromRank int, fromRanked bool) (Rule, bool) {
	for _, r := range c.Rules {
		if e.Test && !c.IncludeTests && r.Scope != ScopeTest {
			continue
		}
		if !r.Scope.allows(e.Test) {
			continue
		}
		if len(r.Ranks) > 0 && (!fromRanked || !slices.Contains(r.Ranks, fromRank)) {
			continue
		}
		if Match(r.From, e.From) && Match(r.To, e.To) {
			return r, true
		}
	}

	return Rule{}, false
}

// allows reports whether the scope reads a test or production import.
func (s Scope) allows(test bool) bool {
	switch s {
	case ScopeProd:
		return !test
	case ScopeTest:
		return test
	case ScopeAny:
		return true
	default:
		return false
	}
}

// String renders the scope as "any", "prod" or "test"; an unknown value renders
// as Scope(n), so a message never shows an empty or misleading name.
func (s Scope) String() string {
	switch s {
	case ScopeAny:
		return "any"
	case ScopeProd:
		return "prod"
	case ScopeTest:
		return "test"
	default:
		return "Scope(" + strconv.Itoa(int(s)) + ")"
	}
}

// scan parses the module's packages and their imports.
func scan(cfg Config) ([]Package, error) {
	if cfg.ModulePath == "" || cfg.Root == "" {
		return nil, errors.New("archgate: module path and root are required")
	}

	var pkgs []Package
	err := filepath.WalkDir(cfg.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("archgate: walk %s: %w", p, err)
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

		pkg := Package{Path: rel, Name: info.Name}
		for _, imp := range info.Imports {
			pkg.Imports = append(pkg.Imports, Edge{From: rel, To: cfg.relative(imp)})
		}
		seenTest := make(map[string]bool, len(info.TestImports)+len(info.XTestImports))
		for _, imp := range info.TestImports {
			if seenTest[imp] {
				continue
			}
			seenTest[imp] = true
			pkg.Imports = append(pkg.Imports, Edge{From: rel, To: cfg.relative(imp), Test: true})
		}
		for _, imp := range info.XTestImports {
			if seenTest[imp] {
				continue
			}
			seenTest[imp] = true
			pkg.Imports = append(pkg.Imports, Edge{From: rel, To: cfg.relative(imp), Test: true})
		}
		pkgs = append(pkgs, pkg)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("archgate: walk %s: %w", cfg.Root, err)
	}

	return pkgs, nil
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

// shouldSkipDir reports whether a subdirectory should be skipped because it
// is a nested Go module or an ignored directory.
func shouldSkipDir(root, p, name string) bool {
	if p == root {
		return false
	}
	if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
		return true
	}

	return skipDir(name)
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

// compareBool orders false before true.
func compareBool(a, b bool) int {
	if a == b {
		return 0
	}
	if !a {
		return -1
	}

	return 1
}

// sortFindings orders findings by package, import, rule and test flag.
func sortFindings(findings []Finding) []Finding {
	slices.SortFunc(findings, func(a, b Finding) int {
		return cmp.Or(
			cmp.Compare(a.From, b.From),
			cmp.Compare(a.To, b.To),
			cmp.Compare(a.Rule, b.Rule),
			compareBool(a.Test, b.Test),
		)
	})

	return findings
}

// sortedEdges returns the baseline's edges in a stable order.
func sortedEdges(exceptions map[Edge]string) []Edge {
	out := make([]Edge, 0, len(exceptions))
	for e := range exceptions {
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b Edge) int {
		return cmp.Or(
			cmp.Compare(a.From, b.From),
			cmp.Compare(a.To, b.To),
			compareBool(a.Test, b.Test),
		)
	})

	return out
}

// String renders the edge as "from -> to", with " (test)" for a test import.
func (e Edge) String() string {
	if e.Test {
		return e.From + " -> " + e.To + " (test)"
	}

	return e.From + " -> " + e.To
}

// CheckSymbols runs the symbol rules over the module and returns the findings,
// sorted.
func CheckSymbols(cfg Config, rules []SymbolRule) ([]Finding, error) {
	if cfg.ModulePath == "" || cfg.Root == "" {
		return nil, errors.New("archgate: module path and root are required")
	}

	var findings []Finding
	for _, r := range rules {
		found, err := checkSymbolRule(cfg, r)
		if err != nil {
			return nil, err
		}
		findings = append(findings, found...)
	}

	return sortFindings(findings), nil
}

// checkSymbolRule runs one symbol rule.
func checkSymbolRule(cfg Config, r SymbolRule) ([]Finding, error) {
	var out []Finding
	err := filepath.WalkDir(cfg.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("archgate: walk %s: %w", p, err)
		}
		if d.IsDir() {
			if shouldSkipDir(cfg.Root, p, d.Name()) {
				return filepath.SkipDir
			}

			return nil
		}
		if !strings.HasSuffix(p, ".go") || (!r.IncludeTests && strings.HasSuffix(p, "_test.go")) {
			return nil
		}
		rel, err := filepath.Rel(cfg.Root, p)
		if err != nil {
			return fmt.Errorf("archgate: rel %s: %w", p, err)
		}
		rel = filepath.ToSlash(rel)
		ok, err := path.Match(r.Files, rel)
		if err != nil {
			return fmt.Errorf("archgate: pattern %q: %w", r.Files, err)
		}
		if !ok {
			return nil
		}

		parsed, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.SkipObjectResolution)
		if err != nil {
			return fmt.Errorf("archgate: parse %s: %w", rel, err)
		}
		out = append(out, symbolFindings(r, rel, parsed)...)

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("archgate: walk %s: %w", cfg.Root, err)
	}

	return out, nil
}

// symbolFindings returns one finding per selector in a type declaration that
// the rule forbids.
func symbolFindings(r SymbolRule, rel string, file *ast.File) []Finding {
	imports := importNames(file)
	var out []Finding
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			switch typeSpec.Type.(type) {
			case *ast.InterfaceType, *ast.FuncType:
			default:
				continue
			}
			ast.Inspect(typeSpec.Type, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				ident, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				imported := imports[ident.Name]
				if imported == "" || !r.Forbid(rel, imported) {
					return true
				}
				out = append(out, finding(
					Edge{From: rel, To: imported}, r.Name,
					fmt.Sprintf("%s names %s.%s: %s", typeSpec.Name.Name, ident.Name, sel.Sel.Name, r.Reason),
				))

				return true
			})
		}
	}

	return out
}

// importNames maps each import's local name in file to its package path.
// Blank and dot imports carry no local name and are skipped.
func importNames(file *ast.File) map[string]string {
	out := make(map[string]string, len(file.Imports))
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := filepath.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == "_" || name == "." {
			continue
		}
		out[name] = p
	}

	return out
}
