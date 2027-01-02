package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootCmdCleanViolationAndAllow(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	goMod := "module example.com/app\n\ngo 1.27\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	goSrc := "package app\n\nimport _ \"go.ralva.dev/custom\"\n"
	if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(goSrc), 0o600); err != nil {
		t.Fatalf("write a.go: %v", err)
	}

	var stderr bytes.Buffer
	failCmd := newRootCmd()
	failCmd.SetErr(&stderr)
	failCmd.SetArgs([]string{"--root", dir})
	if err := failCmd.Execute(); err == nil {
		t.Fatalf("expected violation error")
	}
	if !strings.Contains(stderr.String(), "go.ralva.dev/custom") {
		t.Errorf("stderr = %q, want offending import", stderr.String())
	}

	allowCmd := newRootCmd()
	allowCmd.SetArgs([]string{"--root", dir, "--allow", " go.ralva.dev/custom , "})
	if err := allowCmd.Execute(); err != nil {
		t.Fatalf("allow: %v", err)
	}
}

func TestRootCmdMissingRootErrors(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "nope")
	cmd := newRootCmd()
	cmd.SetArgs([]string{"--root", missing})
	if err := cmd.Execute(); err == nil {
		t.Fatalf("expected error on missing root")
	}
}
