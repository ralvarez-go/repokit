package diagrams_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ralvarezdev/repokit/diagrams"
)

// writeTree writes files under the working directory.
func writeTree(t *testing.T, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(".", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

//nolint:paralleltest // it changes the working directory
func TestSync_writesTheBlockAndCheckPasses(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"docs/diagrams/a.mmd": "flowchart LR\n    a --> b\n",
		"README.md":           "# t\n\n<!-- diagram: docs/diagrams/a.mmd -->\n<!-- /diagram -->\n",
	})

	result, err := diagrams.Sync(diagrams.Config{})
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if len(result.Updated) != 1 || result.Updated[0] != "README.md" {
		t.Errorf("Updated = %v, want README.md", result.Updated)
	}
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "```mermaid\nflowchart LR\n    a --> b\n```") {
		t.Errorf("README was not synced:\n%s", readme)
	}
	if _, err = diagrams.Check(diagrams.Config{}); err != nil {
		t.Errorf("Check after Sync: %v", err)
	}
}

//nolint:paralleltest // it changes the working directory
func TestCheck_reportsAStaleBlock(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"docs/diagrams/a.mmd": "flowchart LR\n    a --> b\n",
		"README.md":           "<!-- diagram: docs/diagrams/a.mmd -->\n```mermaid\nold\n```\n<!-- /diagram -->\n",
	})

	_, err := diagrams.Check(diagrams.Config{})
	if !errors.Is(err, diagrams.ErrStale) {
		t.Errorf("Check = %v, want ErrStale", err)
	}
}

//nolint:paralleltest // it changes the working directory
func TestCheck_joinsStaleAndOrphan(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"docs/diagrams/a.mmd": "flowchart LR\n    a --> b\n",
		"docs/diagrams/b.mmd": "flowchart LR\n    b --> c\n",
		"README.md":           "<!-- diagram: docs/diagrams/a.mmd -->\n```mermaid\nold\n```\n<!-- /diagram -->\n",
	})

	_, err := diagrams.Check(diagrams.Config{})
	if !errors.Is(err, diagrams.ErrStale) || !errors.Is(err, diagrams.ErrOrphan) {
		t.Errorf("Check = %v, want ErrStale and ErrOrphan", err)
	}
}

//nolint:paralleltest // it changes the working directory
func TestCheck_ignoresAnExampleInsideAFence(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"docs/diagrams/a.mmd": "flowchart LR\n    a --> b\n",
		"README.md":           "# t\n\n```markdown\n<!-- diagram: docs/diagrams/a.mmd -->\n<!-- /diagram -->\n```\n",
	})

	_, err := diagrams.Check(diagrams.Config{})
	if errors.Is(err, diagrams.ErrMalformedBlock) || errors.Is(err, diagrams.ErrStale) {
		t.Errorf("the example inside the fence was taken as a block: %v", err)
	}
	if !errors.Is(err, diagrams.ErrOrphan) {
		t.Errorf("Check = %v, want the source to be an orphan", err)
	}
}

//nolint:paralleltest // it changes the working directory
func TestCheck_rejectsAMalformedBlock(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"docs/diagrams/a.mmd": "flowchart LR\n    a --> b\n",
		"README.md":           "<!-- diagram: docs/diagrams/a.mmd -->\n```mermaid\nx\n```\n",
	})

	if _, err := diagrams.Check(diagrams.Config{}); !errors.Is(err, diagrams.ErrMalformedBlock) {
		t.Errorf("Check = %v, want ErrMalformedBlock", err)
	}
}

//nolint:paralleltest // it changes the working directory
func TestCheck_rejectsAMissingSource(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"README.md":      "<!-- diagram: docs/diagrams/a.mmd -->\n<!-- /diagram -->\n",
		"docs/README.md": "# docs\n",
	})

	if _, err := diagrams.Check(diagrams.Config{}); !errors.Is(err, diagrams.ErrMissingSource) {
		t.Errorf("Check = %v, want ErrMissingSource", err)
	}
}

//nolint:paralleltest // it changes the working directory
func TestSync_reportsAnOrphan(t *testing.T) {
	t.Chdir(t.TempDir())
	writeTree(t, map[string]string{
		"docs/diagrams/a.mmd": "flowchart LR\n    a --> b\n",
		"README.md":           "# t\n",
	})

	if _, err := diagrams.Sync(diagrams.Config{}); !errors.Is(err, diagrams.ErrOrphan) {
		t.Errorf("Sync = %v, want ErrOrphan", err)
	}
}
