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
