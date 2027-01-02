// Package diagrams keeps Mermaid sources and the markdown blocks that show them in sync: the
// source is the only copy, and every block
//
//	<!-- diagram: docs/diagrams/<name>.mmd -->
//	```mermaid
//	...
//	```
//	<!-- /diagram -->
//
// is rewritten from it. The marker names the source path, relative to the directory the command
// runs in, so a reader of the markdown knows where the diagram lives. A marker inside a fenced code
// block is an example, not a block, and is left alone.
package diagrams

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.ralva.dev/lib/fileio"
)

const (
	// DefaultSources is the directory scanned for .mmd files when Config.Sources is empty.
	DefaultSources = "docs/diagrams"
	// openPrefix, closeMarker and suffix delimit a block.
	openPrefix  = "<!-- diagram: "
	closeMarker = "<!-- /diagram -->"
	suffix      = " -->"
	// fileMode is the permission of a markdown file Sync writes.
	fileMode = 0o644
)

var (
	// ErrMalformedBlock is returned for an opening comment without its closing one, or the reverse.
	ErrMalformedBlock = errors.New("diagrams: malformed block")
	// ErrMissingSource is returned for a block that names a file that does not exist.
	ErrMissingSource = errors.New("diagrams: missing source")
	// ErrOrphan is returned for a source no block references.
	ErrOrphan = errors.New("diagrams: orphan source")
	// ErrStale is returned by Check for a block that does not match its source.
	ErrStale = errors.New("diagrams: stale block")

	// sourceRe matches the name of a source file.
	sourceRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*\.mmd$`)
)

// Config is what Sync and Check need.
type Config struct {
	// Sources is the directory with the .mmd files; DefaultSources when empty.
	Sources string
	// Roots are the files and directories scanned for blocks; README.md and docs when empty.
	Roots []string
}

// Result reports what a run found.
type Result struct {
	// Updated are the markdown files Sync wrote.
	Updated []string
	// Stale are the markdown files Check found out of date.
	Stale []string
	// Orphans are the sources no block references.
	Orphans []string
}

// block is one marker span: lines[start] opens it and lines[end-1] closes it.
type block struct {
	source string
	start  int
	end    int
}

// Sync writes every source into the blocks that reference it and reports the files it wrote. It
// returns ErrOrphan when a source is not referenced by any block, after writing the rest.
func Sync(cfg Config) (Result, error) {
	cfg = cfg.withDefaults()
	var result Result
	referenced, err := syncRoots(cfg.Roots, &result)
	if err != nil {
		return result, err
	}
	if err := checkOrphans(cfg.Sources, referenced, &result); err != nil {
		return result, err
	}

	return result, nil
}

// Check reports the blocks that do not match their source and the sources no block references,
// without writing. It returns ErrStale and ErrOrphan, joined, when it finds any.
func Check(cfg Config) (Result, error) {
	cfg = cfg.withDefaults()
	var result Result
	referenced, err := checkRoots(cfg.Roots, &result)
	if err != nil {
		return result, err
	}
	var errs []error
	if len(result.Stale) > 0 {
		errs = append(errs, fmt.Errorf("%w: %s", ErrStale, strings.Join(result.Stale, ", ")))
	}
	if err := checkOrphans(cfg.Sources, referenced, &result); err != nil {
		errs = append(errs, err)
	}
	if len(errs) == 0 {
		return result, nil
	}

	return result, fmt.Errorf("diagrams: %w", errors.Join(errs...))
}

// withDefaults fills the directories a caller left out.
func (c Config) withDefaults() Config {
	if c.Sources == "" {
		c.Sources = DefaultSources
	}
	if len(c.Roots) == 0 {
		c.Roots = []string{"README.md", "docs"}
	}

	return c
}

// syncRoots syncs every markdown file under roots and returns the sources they reference.
func syncRoots(roots []string, result *Result) (map[string]bool, error) {
	files, err := markdownFiles(roots)
	if err != nil {
		return nil, err
	}
	referenced := make(map[string]bool)
	for _, file := range files {
		changed, err := syncFile(file, referenced)
		if err != nil {
			return nil, err
		}
		if changed {
			result.Updated = append(result.Updated, file)
		}
	}

	return referenced, nil
}

// checkRoots checks every markdown file under roots and returns the sources they reference.
func checkRoots(roots []string, result *Result) (map[string]bool, error) {
	files, err := markdownFiles(roots)
	if err != nil {
		return nil, err
	}
	referenced := make(map[string]bool)
	for _, file := range files {
		stale, err := checkFile(file, referenced)
		if err != nil {
			return nil, err
		}
		if stale {
			result.Stale = append(result.Stale, file)
		}
	}

	return referenced, nil
}

// markdownFiles returns the files under roots: a file is taken as is, a directory is walked for
// .md files.
func markdownFiles(roots []string) ([]string, error) {
	var files []string
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", root, err)
		}
		if !info.IsDir() {
			files = append(files, root)

			continue
		}
		err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !entry.IsDir() && strings.HasSuffix(path, ".md") {
				files = append(files, path)
			}

			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("walk %s: %w", root, err)
		}
	}

	return files, nil
}

// syncFile rewrites the blocks of path and reports whether it wrote the file.
func syncFile(path string, referenced map[string]bool) (bool, error) {
	out, changed, err := transform(path, referenced)
	if err != nil || !changed {
		return false, err
	}
	if err = fileio.WriteFileFunc(path, func(w io.Writer) error {
		_, writeErr := io.WriteString(w, out)
		if writeErr != nil {
			return fmt.Errorf("write %s: %w", path, writeErr)
		}

		return nil
	}, fileio.Options{Perm: fileMode, PreserveExisting: true}); err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}

	return true, nil
}

// checkFile reports whether the blocks of path are out of date.
func checkFile(path string, referenced map[string]bool) (bool, error) {
	_, changed, err := transform(path, referenced)

	return changed, err
}

// transform returns path with every block rewritten from its source, and whether anything changed.
func transform(path string, referenced map[string]bool) (rewritten string, changed bool, err error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", false, fmt.Errorf("read %s: %w", path, err)
	}
	text := string(src)
	lines := strings.SplitAfter(text, "\n")
	blocks, err := blocksOf(lines)
	if err != nil {
		return "", false, fmt.Errorf("%w: %s", err, path)
	}
	if len(blocks) == 0 {
		return text, false, nil
	}

	var b strings.Builder
	last := 0
	for _, blk := range blocks {
		for _, line := range lines[last:blk.start] {
			b.WriteString(line)
		}
		referenced[filepath.Clean(blk.source)] = true
		body, err := os.ReadFile(blk.source)
		if err != nil {
			return "", false, fmt.Errorf("%w: %s (referenced from %s)", ErrMissingSource, blk.source, path)
		}
		b.WriteString(render(blk.source, string(body)))
		last = blk.end
	}
	for _, line := range lines[last:] {
		b.WriteString(line)
	}
	rewritten = b.String()

	return rewritten, rewritten != text, nil
}

// blocksOf returns the blocks of a document, ignoring the markers inside a fenced code block.
func blocksOf(lines []string) ([]block, error) {
	var blocks []block
	fence := ""
	for i := 0; i < len(lines); i++ {
		if open, ok := fenceOf(lines[i]); ok {
			fence = nextFence(fence, open)

			continue
		}
		if fence != "" {
			continue
		}
		source, ok := marker(lines[i])
		if !ok {
			continue
		}
		end, err := blockEnd(lines, i+1)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, block{source: source, start: i, end: end})
		i = end - 1
	}

	return blocks, nil
}

// blockEnd returns the index after the closing marker of the block that opens at from, or
// ErrMalformedBlock when it is not closed.
func blockEnd(lines []string, from int) (int, error) {
	fence := ""
	for i := from; i < len(lines); i++ {
		if open, ok := fenceOf(lines[i]); ok {
			fence = nextFence(fence, open)

			continue
		}
		if fence == "" && strings.TrimRight(lines[i], "\r\n") == closeMarker {
			return i + 1, nil
		}
	}

	return 0, ErrMalformedBlock
}

// fenceOf returns the backtick run of a fenced code block line, when the line is one.
func fenceOf(line string) (string, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "```") {
		return "", false
	}
	run := 0
	for run < len(trimmed) && trimmed[run] == '`' {
		run++
	}

	return trimmed[:run], true
}

// nextFence is the fence state after a fence line: it opens one when none is open, and closes the
// open one when the run is at least as long as it.
func nextFence(current, run string) string {
	switch {
	case current == "":
		return run
	case len(run) >= len(current):
		return ""
	default:
		return current
	}
}

// marker returns the source a line names, when the line is an opening marker.
func marker(line string) (string, bool) {
	trimmed := strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(trimmed, openPrefix) || !strings.HasSuffix(trimmed, suffix) {
		return "", false
	}
	source := strings.TrimSuffix(strings.TrimPrefix(trimmed, openPrefix), suffix)
	if source == "" {
		return "", false
	}

	return source, true
}

// render is the canonical block for a source.
func render(source, body string) string {
	return openPrefix + source + suffix + "\n" +
		"```mermaid\n" +
		strings.TrimRight(body, "\n") + "\n```\n" + closeMarker + "\n"
}

// checkOrphans fills result.Orphans and returns ErrOrphan when a source is not referenced.
func checkOrphans(sources string, referenced map[string]bool, result *Result) error {
	entries, err := os.ReadDir(sources)
	if err != nil {
		return fmt.Errorf("read %s: %w", sources, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !sourceRe.MatchString(entry.Name()) {
			continue
		}
		if !referenced[filepath.Clean(filepath.Join(sources, entry.Name()))] {
			result.Orphans = append(result.Orphans, entry.Name())
		}
	}
	slices.Sort(result.Orphans)
	if len(result.Orphans) > 0 {
		return fmt.Errorf("%w: %s", ErrOrphan, strings.Join(result.Orphans, ", "))
	}

	return nil
}
