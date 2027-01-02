package archgate_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.ralva.dev/repokit/archgate"
)

// newModule writes a module with the given packages; each value is the body of
// one non-test file.
func newModule(t *testing.T, files map[string]string) string {
	t.Helper()

	root := t.TempDir()
	write(t, root, "go.mod", "module example.com/x\n\ngo 1.27.3\n")
	for name, body := range files {
		write(t, root, name, body)
	}

	return root
}

func write(t *testing.T, root, name, body string) {
	t.Helper()

	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", name, err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func baseConfig(root string) archgate.Config {
	return archgate.Config{ModulePath: "example.com/x", Root: root}
}

func TestCheckFindsForbiddenEdges(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go": "package a\n\nimport _ \"example.com/x/b\"\n",
		"b/b.go": "package b\n\nimport _ \"net/http\"\n",
		"c/c.go": "package c\n",
	})
	cfg := baseConfig(root)
	cfg.Rules = []archgate.Rule{
		{Name: "a-not-b", From: "a", To: "b", Reason: "a must not import b"},
		{Name: "no-net-http", From: "b", To: "net/http", Reason: "b stays transport-free"},
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %v, want 2", findings)
	}
	if findings[0].Rule != "a-not-b" || findings[1].Rule != "no-net-http" {
		t.Errorf("rules = %s, %s", findings[0].Rule, findings[1].Rule)
	}
}

func TestBaselineAcceptsAndMayOnlyShrink(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go": "package a\n\nimport _ \"example.com/x/b\"\n",
		"b/b.go": "package b\n",
	})
	cfg := baseConfig(root)
	cfg.Rules = []archgate.Rule{{Name: "a-not-b", From: "a", To: "b", Reason: "no"}}
	cfg.Exceptions = map[archgate.Edge]string{
		{From: "a", To: "b"}: "accepted for now",
		{From: "b", To: "a"}: "stale",
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "baseline" || findings[0].To != "a" {
		t.Fatalf("findings = %v, want the stale baseline entry only", findings)
	}
}

func TestPrefixAndTestImports(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go":      "package a\n\nimport _ \"example.com/x/b/deep\"\n",
		"a/a_test.go": "package a\n\nimport _ \"example.com/x/c\"\n",
		"b/deep/d.go": "package deep\n",
		"c/c.go":      "package c\n",
	})
	cfg := baseConfig(root)
	cfg.Rules = []archgate.Rule{
		{Name: "prefix", From: "a", To: "b/**", Reason: "no b"},
		{Name: "tests", From: "a", To: "c", Reason: "no c in tests"},
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "prefix" {
		t.Fatalf("findings = %v, want only the non-test edge", findings)
	}

	cfg.IncludeTests = true
	findings, err = archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %v, want both", findings)
	}
}

func TestNestedModuleIsSkipped(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go":        "package a\n",
		"nested/go.mod": "module example.com/nested\n",
		"nested/n.go":   "package n\n\nimport _ \"example.com/x/a\"\n",
	})
	cfg := baseConfig(root)
	cfg.Rules = []archgate.Rule{{Name: "none", From: "nested", To: "a", Reason: "no"}}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("findings = %v, want none (nested module)", findings)
	}
}

func TestMatch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern string
		p       string
		want    bool
	}{
		{pattern: "a", p: "a", want: true},
		{pattern: "a", p: "a/b", want: false},
		{pattern: "a/**", p: "a/b/c", want: true},
		{pattern: "a/**", p: "a", want: true},
		{pattern: "auth/*", p: "auth/jwt", want: true},
		{pattern: "auth/*", p: "auth/jwt/keys", want: false},
		{pattern: "net/http", p: "net/http", want: true},
		{pattern: "**", p: "auth/jwt/keys", want: true},
		{pattern: "*/mcp/**", p: "movement/mcp/tools", want: true},
		{pattern: "*/mcp/**", p: "movement/rest", want: false},
		{pattern: "**/postgres/**", p: "auth/postgres/db", want: true},
		{pattern: "a/**/c", p: "a/b/d/c", want: true},
	}
	for _, tt := range tests {
		if got := archgate.Match(tt.pattern, tt.p); got != tt.want {
			t.Errorf("Match(%q, %q) = %t, want %t", tt.pattern, tt.p, got, tt.want)
		}
	}
}

func TestLayerRules(t *testing.T) {
	t.Parallel()

	rules := archgate.LayerRules([]archgate.Layer{
		{Name: "domain", Patterns: []string{"domain/**"}},
		{Name: "adapter", Patterns: []string{"adapter/**"}},
		{Name: "cmd", Patterns: []string{"cmd/**"}},
	})
	if len(rules) != 3 {
		t.Fatalf("rules = %d, want 3 (domain->adapter, domain->cmd, adapter->cmd)", len(rules))
	}
	cfg := archgate.Config{
		ModulePath: "example.com/x",
		Root: newModule(t, map[string]string{
			"domain/d.go":  "package domain\n\nimport _ \"example.com/x/adapter\"\n",
			"adapter/a.go": "package adapter\n",
			"cmd/main.go":  "package main\n\nimport _ \"example.com/x/adapter\"\n",
		}),
		Rules: rules,
	}
	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "layer:domain->adapter" {
		t.Fatalf("findings = %v, want only domain -> adapter", findings)
	}
}

func TestScope(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go":      "package a\n\nimport _ \"example.com/x/b\"\n",
		"a/a_test.go": "package a\n\nimport _ \"example.com/x/c\"\n",
		"b/b.go":      "package b\n",
		"c/c.go":      "package c\n",
	})
	cfg := baseConfig(root)
	cfg.Rules = []archgate.Rule{
		{Name: "prod-only", From: "a", To: "b", Reason: "no b", Scope: archgate.ScopeProd},
		{Name: "test-only", From: "a", To: "c", Reason: "no c", Scope: archgate.ScopeTest},
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %v, want the prod edge and the test edge", findings)
	}

	cfg.Rules[1].To = "b" // make the test-only rule target a production import
	findings, err = archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "prod-only" {
		t.Fatalf("findings = %v, want only the production rule", findings)
	}
}

func TestScopeString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		want  string
		scope archgate.Scope
	}{
		{"any", archgate.ScopeAny},
		{"prod", archgate.ScopeProd},
		{"test", archgate.ScopeTest},
		{"Scope(200)", archgate.Scope(200)},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()

			if got := tt.scope.String(); got != tt.want {
				t.Fatalf("Scope.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnreached(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go":      "package a\n\nimport _ \"example.com/x/b\"\n",
		"a/a_test.go": "package a\n\nimport _ \"example.com/x/c\"\n",
		"b/b.go":      "package b\n",
		"c/c.go":      "package c\n",
		"d/d.go":      "package d\n",
		"m/main.go":   "package main\n\nimport _ \"example.com/x/a\"\n\nfunc main() {}\n",
	})
	cfg := baseConfig(root)
	cfg.UnreachedExceptions = map[string]string{"d": "reached by a task, not an import"}

	findings, err := archgate.Unreached(cfg)
	if err != nil {
		t.Fatalf("Unreached: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("findings = %v, want none (d is excepted, c is reached by a test)", findings)
	}

	cfg.UnreachedExceptions = map[string]string{"b": "stale"}
	findings, err = archgate.Unreached(cfg)
	if err != nil {
		t.Fatalf("Unreached: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %v, want d unreached and b stale", findings)
	}
}

func TestPackageNames(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go":     "package wrong\n",
		"ok/ok.go":   "package ok\n",
		"m/main.go":  "package main\n\nfunc main() {}\n",
		"gen/g.go":   "package anything\n",
		"bad/bad.go": "package other\n",
	})
	cfg := baseConfig(root)
	cfg.PackageNameExceptions = map[string]string{"bad": "generated by a tool"}

	findings, err := archgate.PackageNames(cfg)
	if err != nil {
		t.Fatalf("PackageNames: %v", err)
	}
	if len(findings) != 1 || findings[0].From != "a" {
		t.Fatalf("findings = %v, want only a", findings)
	}

	cfg.PackageNameExceptions = map[string]string{"ok": "stale"}
	findings, err = archgate.PackageNames(cfg)
	if err != nil {
		t.Fatalf("PackageNames: %v", err)
	}
	if len(findings) != 3 {
		t.Fatalf("findings = %v, want a, bad and the stale ok", findings)
	}
}

func TestRank(t *testing.T) {
	t.Parallel()

	ranks := map[string]int{"domain": 0, "adapter": 1, "cmd": 2}
	cfg := baseConfig(newModule(t, map[string]string{
		"domain/d.go":  "package domain\n\nimport _ \"example.com/x/adapter\"\n",
		"adapter/a.go": "package adapter\n\nimport _ \"example.com/x/domain\"\n",
	}))
	cfg.Rank = func(pkg string) (int, bool) {
		r, ok := ranks[pkg]

		return r, ok
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || findings[0].Rule != "rank" {
		t.Fatalf("findings = %v, want only domain -> adapter", findings)
	}
}

func TestRankScopedRule(t *testing.T) {
	t.Parallel()

	ranks := map[string]int{"inward": 1, "adapter": 2}
	cfg := baseConfig(newModule(t, map[string]string{
		"inward/i.go":  "package inward\n\nimport _ \"net/http\"\n",
		"adapter/a.go": "package adapter\n\nimport _ \"net/http\"\n",
	}))
	cfg.Rank = func(pkg string) (int, bool) {
		r, ok := ranks[pkg]

		return r, ok
	}
	cfg.Rules = []archgate.Rule{{
		Name: "inward-no-framework", From: "**", To: "net/http", Ranks: []int{1},
		Reason: "inward packages stay framework-free",
	}}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || findings[0].From != "inward" {
		t.Fatalf("findings = %v, want only the inward import", findings)
	}
}

func TestCheckSymbols(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/port.go":      "package a\n\nimport b \"example.com/x/b\"\n\ntype Port interface {\n\tGet() b.Model\n}\n\ntype Fine interface {\n\tGet() string\n}\n",
		"a/port_test.go": "package a\n\nimport b \"example.com/x/b\"\n\ntype testPort interface {\n\tGet() b.Model\n}\n",
		"b/b.go":         "package b\n\ntype Model struct{}\n",
	})
	cfg := baseConfig(root)
	rules := []archgate.SymbolRule{{
		Name: "port-foreign", Files: "*/*.go",
		Forbid: func(_, imp string) bool { return imp == "example.com/x/b" },
		Reason: "a port names no other context",
	}}

	findings, err := archgate.CheckSymbols(cfg, rules)
	if err != nil {
		t.Fatalf("CheckSymbols: %v", err)
	}
	if len(findings) != 1 || findings[0].From != "a/port.go" {
		t.Fatalf("findings = %v, want only a/port.go", findings)
	}

	rules[0].IncludeTests = true
	findings, err = archgate.CheckSymbols(cfg, rules)
	if err != nil {
		t.Fatalf("CheckSymbols: %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %v, want the test file too", findings)
	}
}

func TestEdgeString(t *testing.T) {
	t.Parallel()

	prod := archgate.Edge{From: "a", To: "b"}
	if got := prod.String(); got != "a -> b" {
		t.Errorf("prod.String() = %q, want %q", got, "a -> b")
	}

	testEdge := archgate.Edge{From: "a", To: "b", Test: true}
	if got := testEdge.String(); got != "a -> b (test)" {
		t.Errorf("testEdge.String() = %q, want %q", got, "a -> b (test)")
	}
}

func TestCheckSymbolsFuncTypeAndErrors(t *testing.T) {
	t.Parallel()

	if _, err := archgate.CheckSymbols(archgate.Config{}, nil); err == nil {
		t.Fatalf("expected error for missing module path and root")
	}

	root := newModule(t, map[string]string{
		"a/fn.go":          "package a\n\nimport (\n\tb \"example.com/x/b\"\n\t_ \"example.com/x/ignored\"\n)\n\ntype Handler func(b.Model)\n",
		"vendor/v/skip.go": "package v\n\nimport b \"example.com/x/b\"\n\ntype Skip interface{ Get() b.Model }\n",
	})
	cfg := baseConfig(root)
	rules := []archgate.SymbolRule{{
		Name:   "no-b-in-sig",
		Files:  "*/*.go",
		Forbid: func(_, imp string) bool { return imp == "example.com/x/b" },
		Reason: "no cross-context type",
	}}
	findings, err := archgate.CheckSymbols(cfg, rules)
	if err != nil {
		t.Fatalf("CheckSymbols: %v", err)
	}
	if len(findings) != 1 || findings[0].From != "a/fn.go" {
		t.Fatalf("findings = %v, want only a/fn.go", findings)
	}

	badRules := []archgate.SymbolRule{{Name: "bad-glob", Files: "["}}
	if _, err := archgate.CheckSymbols(cfg, badRules); err == nil {
		t.Fatalf("expected error for invalid glob pattern")
	}
}

func TestXTestImportsAndSelfUnreached(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go":         "package a\n",
		"a/a_test.go":    "package a_test\n\nimport (\n\t_ \"example.com/x/a\"\n\t_ \"example.com/x/forbidden\"\n)\n",
		"a/i_test.go":    "package a\n\nimport _ \"example.com/x/forbidden\"\n",
		"forbidden/f.go": "package forbidden\n",
	})
	cfg := baseConfig(root)
	cfg.Rules = []archgate.Rule{
		{
			Name:   "no-forbidden-test",
			From:   "a",
			To:     "forbidden",
			Reason: "no forbidden in tests",
			Scope:  archgate.ScopeTest,
		},
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 1 || !findings[0].Test || findings[0].To != "forbidden" {
		t.Fatalf("findings = %v, want one deduplicated test finding for forbidden", findings)
	}

	unreached, err := archgate.Unreached(cfg)
	if err != nil {
		t.Fatalf("Unreached: %v", err)
	}
	if len(unreached) != 1 || unreached[0].To != "a" {
		t.Fatalf("unreached = %v, want only a (self-import in a_test does not reach a)", unreached)
	}
}

func TestCheckSymbolsSkipsNestedModule(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/port.go":        "package a\n\ntype Fine interface{ Get() string }\n",
		"nested/go.mod":    "module example.com/nested\n",
		"nested/p/port.go": "package p\n\nimport b \"example.com/x/b\"\n\ntype Bad interface{ Get() b.Model }\n",
	})
	cfg := baseConfig(root)
	rules := []archgate.SymbolRule{
		{
			Name:   "no-b",
			Files:  "*/*.go",
			Forbid: func(_, imp string) bool { return imp == "example.com/x/b" },
			Reason: "no b",
		},
		{
			Name:   "no-b-nested",
			Files:  "nested/*/*.go",
			Forbid: func(_, imp string) bool { return imp == "example.com/x/b" },
			Reason: "no b",
		},
	}

	findings, err := archgate.CheckSymbols(cfg, rules)
	if err != nil {
		t.Fatalf("CheckSymbols: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("findings = %v, want none (nested module skipped)", findings)
	}
}

func TestSortDeterministicWithTestFlag(t *testing.T) {
	t.Parallel()

	root := newModule(t, map[string]string{
		"a/a.go": "package a\n",
	})
	cfg := baseConfig(root)
	cfg.Exceptions = map[archgate.Edge]string{
		{From: "a", To: "b", Test: true}:  "stale test",
		{From: "a", To: "b", Test: false}: "stale prod",
	}

	findings, err := archgate.Check(cfg)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(findings) != 2 || findings[0].Test || !findings[1].Test {
		t.Fatalf("findings = %v, want prod edge before test edge", findings)
	}
}
