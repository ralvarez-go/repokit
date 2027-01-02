package diagrams_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.ralva.dev/repokit/diagrams"
)

func TestBakeSVG(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	svgPath := filepath.Join(dir, "flow.svg")
	input := `<svg viewBox="0 0 120 80"><text><tspan> hello</tspan></text></svg>`
	if err := os.WriteFile(svgPath, []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := diagrams.BakeSVG(svgPath)
	if err != nil {
		t.Fatalf("BakeSVG: %v", err)
	}
	if !changed {
		t.Fatal("expected BakeSVG to modify SVG on first run")
	}

	outBytes, err := os.ReadFile(svgPath)
	if err != nil {
		t.Fatal(err)
	}
	out := string(outBytes)
	if !strings.Contains(out, `xml:space="preserve"`) {
		t.Errorf("missing xml:space=preserve in %s", out)
	}
	if !strings.Contains(out, `<rect x="0" y="0" width="120" height="80" fill="#ffffff"/>`) {
		t.Errorf("missing white background rect in %s", out)
	}

	changed, err = diagrams.BakeSVG(svgPath)
	if err != nil {
		t.Fatalf("second BakeSVG: %v", err)
	}
	if changed {
		t.Fatal("expected BakeSVG to be idempotent on second run")
	}
}

func TestBakeSVGSkipsWithoutViewBox(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	svgPath := filepath.Join(dir, "novb.svg")
	if err := os.WriteFile(svgPath, []byte(`<svg width="10" height="10"></svg>`), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := diagrams.BakeSVG(svgPath)
	if err != nil {
		t.Fatalf("BakeSVG: %v", err)
	}
	if changed {
		t.Fatal("expected SVG without viewBox to be skipped")
	}
}
