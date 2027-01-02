package diagrams

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"go.ralva.dev/lib/fileio"
)

const (
	svgPreserveSpace = `xml:space="preserve"`
	expectedVBFields = 4
)

var (
	svgOpenRe  = regexp.MustCompile(`(?s)<svg\b[^>]*>`)
	viewBoxRe  = regexp.MustCompile(`viewBox\s*=\s*"([^"]+)"`)
	bakedBgRe  = regexp.MustCompile(`^\s*<rect\b[^>]*fill="#f{6}"`)
	spaceSplit = strings.NewReplacer(",", " ")
)

type viewBox struct {
	x float64
	y float64
	w float64
	h float64
}

// BakeSVG inserts an opaque white background rect sized from the SVG viewBox
// and sets xml:space="preserve" on the root <svg> element so non-browser viewers
// (such as librsvg) preserve leading spaces in Mermaid text-mode tspans.
//
// It is idempotent: a file that already carries both, or lacks a parseable
// viewBox, is left untouched and returns (false, nil).
func BakeSVG(path string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("diagrams: read %s: %w", path, err)
	}
	doc := string(raw)
	loc := svgOpenRe.FindStringIndex(doc)
	if loc == nil {
		return false, nil
	}
	openTag := doc[loc[0]:loc[1]]
	vbMatch := viewBoxRe.FindStringSubmatch(openTag)
	if vbMatch == nil {
		return false, nil
	}
	vb, ok := parseViewBox(vbMatch[1])
	if !ok {
		return false, nil
	}

	changed := false
	if !strings.Contains(openTag, svgPreserveSpace) {
		at := loc[0] + len("<svg")
		doc = doc[:at] + " " + svgPreserveSpace + doc[at:]
		loc = svgOpenRe.FindStringIndex(doc)
		changed = true
	}
	if !bakedBgRe.MatchString(doc[loc[1]:]) {
		rect := fmt.Sprintf(`<rect x="%g" y="%g" width="%g" height="%g" fill="#ffffff"/>`, vb.x, vb.y, vb.w, vb.h)
		doc = doc[:loc[1]] + rect + doc[loc[1]:]
		changed = true
	}
	if !changed {
		return false, nil
	}
	if err := fileio.WriteFileFunc(path, func(w io.Writer) error {
		_, writeErr := io.WriteString(w, doc)
		if writeErr != nil {
			return fmt.Errorf("write %s: %w", path, writeErr)
		}

		return nil
	}, fileio.Options{Perm: fileMode, PreserveExisting: true}); err != nil {
		return false, fmt.Errorf("diagrams: write %s: %w", path, err)
	}

	return true, nil
}

func parseViewBox(raw string) (viewBox, bool) {
	fields := strings.Fields(spaceSplit.Replace(raw))
	if len(fields) != expectedVBFields {
		return viewBox{}, false
	}
	vals := make([]float64, expectedVBFields)
	for i, field := range fields {
		v, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return viewBox{}, false
		}
		vals[i] = v
	}

	return viewBox{x: vals[0], y: vals[1], w: vals[2], h: vals[3]}, true
}
