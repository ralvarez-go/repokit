package paths_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"go.ralva.dev/repokit/paths"
)

// write creates a file under root, making its directories.
func write(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestCheckAllowed(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "main.go", `package main

import (
	"go.ralva.dev/lib/errkind"
	"go.ralva.dev/fx"
	"go.ralva.dev/identity/v3/auth"
	"go.ralva.dev/ralvapass/client"
	"go.ralva.dev/ralvarates/client"
)
`)
	write(t, root, "go.mod", `module example.com/app

go 1.27.3

require (
	go.ralva.dev/lib/errkind v0.7.1
	go.ralva.dev/contracts v1.3.0
)
`)
	result, err := paths.Check(paths.Config{Root: root})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !result.OK() {
		t.Fatalf("violations = %v, want none", result.Violations)
	}
}

func TestCheckRetired(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "main.go", `package main

import (
	"go.ralva.dev/lib/errkind"
	"go.ralva.dev/restkit"
)
`)
	write(t, root, "sub/x.go", `package sub

import "go.ralva.dev/corekit"
`)
	write(t, root, "go.mod", `module example.com/app

go 1.27.3

require go.ralva.dev/termkit v0.64.1
`)
	result, err := paths.Check(paths.Config{Root: root})
	if !errors.Is(err, paths.ErrViolations) {
		t.Fatalf("err = %v, want ErrViolations", err)
	}
	if len(result.Violations) != 3 {
		t.Fatalf("violations = %v, want 3", result.Violations)
	}
	want := map[string]bool{
		"main.go:5: go.ralva.dev/restkit":  true,
		"sub/x.go:3: go.ralva.dev/corekit": true,
		"go.mod:5: go.ralva.dev/termkit":   true,
	}
	for _, v := range result.Violations {
		if !want[v.String()] {
			t.Errorf("unexpected violation %q", v.String())
		}
	}
}

func TestCheckSkipsTestdataAndVendor(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "testdata/fixture/go.mod", "module example.com/fixture\n\nrequire go.ralva.dev/restkit v0.1.0\n")
	write(t, root, "vendor/example.com/x/x.go", "package x\n\nimport _ \"go.ralva.dev/corekit\"\n")
	result, err := paths.Check(paths.Config{Root: root})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !result.OK() {
		t.Fatalf("violations = %v, want none", result.Violations)
	}
}

func TestCheckAllowOverride(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "x.go", "package x\n\nimport _ \"go.ralva.dev/experimental/thing\"\n")
	result, err := paths.Check(paths.Config{
		Root:    root,
		Allowed: []string{"go.ralva.dev/experimental"},
	})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !result.OK() {
		t.Fatalf("violations = %v, want none", result.Violations)
	}
}

func TestCheckDoesNotMatchAPrefixWithoutASlash(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "x.go", "package x\n\nimport _ \"go.ralva.dev/library\"\n")
	if _, err := paths.Check(paths.Config{Root: root}); !errors.Is(err, paths.ErrViolations) {
		t.Fatalf("err = %v, want ErrViolations: library is not lib", err)
	}
}

func TestCheckAllowsTheRepositoriesOwnModules(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	write(t, root, "go.mod", "module go.ralva.dev/app\n\ngo 1.27.3\n")
	write(t, root, "internal/x/x.go", "package x\n\nimport _ \"go.ralva.dev/app/internal/y\"\n")
	write(t, root, "cmd/tool/go.mod", "module go.ralva.dev/app/cmd/tool\n")
	write(t, root, "cmd/tool/main.go", "package main\n\nimport _ \"go.ralva.dev/app/internal/x\"\n")
	result, err := paths.Check(paths.Config{Root: root})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !result.OK() {
		t.Fatalf("violations = %v, want none", result.Violations)
	}
}
