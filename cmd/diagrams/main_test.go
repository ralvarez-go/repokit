package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSplitRoots(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		list string
		want []string
	}{
		{name: "single root", list: "README.md", want: []string{"README.md"}},
		{name: "several roots", list: "README.md,docs", want: []string{"README.md", "docs"}},
		{name: "spaces are trimmed", list: " README.md , docs ", want: []string{"README.md", "docs"}},
		{name: "empty entries are dropped", list: "README.md,,docs,", want: []string{"README.md", "docs"}},
		{name: "empty list", list: "", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := splitRoots(tt.list); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("splitRoots(%q) = %#v, want %#v", tt.list, got, tt.want)
			}
		})
	}
}

func TestRootCmdSyncAndCheck(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	srcDir := filepath.Join("docs", "diagrams")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "flow.mmd"), []byte("flowchart LR\n  A --> B\n"), 0o600); err != nil {
		t.Fatalf("write mmd: %v", err)
	}
	docPath := "README.md"
	doc := "# Title\n\n<!-- diagram: docs/diagrams/flow.mmd -->\n```mermaid\nold\n```\n<!-- /diagram -->\n"
	if err := os.WriteFile(docPath, []byte(doc), 0o600); err != nil {
		t.Fatalf("write md: %v", err)
	}

	checkCmd := newRootCmd()
	checkCmd.SetArgs([]string{"--sources", srcDir, "--roots", docPath, "--check"})
	if err := checkCmd.Execute(); err == nil {
		t.Fatalf("expected stale check to fail")
	}

	var out bytes.Buffer
	syncCmd := newRootCmd()
	syncCmd.SetOut(&out)
	syncCmd.SetArgs([]string{"sync", "--sources", srcDir, "--roots", docPath})
	if err := syncCmd.Execute(); err != nil {
		t.Fatalf("sync: %v", err)
	}
	if !strings.Contains(out.String(), "updated:") {
		t.Errorf("sync output = %q, want updated: prefix", out.String())
	}

	afterCheck := newRootCmd()
	afterCheck.SetArgs([]string{"check", "--sources", srcDir, "--roots", docPath})
	if err := afterCheck.Execute(); err != nil {
		t.Fatalf("check after sync: %v", err)
	}
}

func TestRootCmdBake(t *testing.T) {
	t.Parallel()

	svgPath := filepath.Join(t.TempDir(), "d.svg")
	if err := os.WriteFile(svgPath, []byte(`<svg viewBox="0 0 10 10"><text>hi</text></svg>`), 0o600); err != nil {
		t.Fatalf("write svg: %v", err)
	}

	cmd := newRootCmd()
	cmd.SetArgs([]string{"bake", svgPath})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("bake: %v", err)
	}

	missing := filepath.Join(t.TempDir(), "missing.svg")
	bad := newRootCmd()
	bad.SetArgs([]string{"bake", missing})
	if err := bad.Execute(); err == nil {
		t.Fatalf("expected bake on missing file to fail")
	}
}
