// Package paths fails a repository that imports a retired or unknown
// go.ralva.dev module path.
//
// The modules were consolidated: a retired path such as
// go.ralva.dev/restkit still resolves from the module cache, so the build
// succeeds while two copies of the same code link at once and errors.As
// stops matching across the boundary. A gate is the only way to notice.
package paths

import (
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Host is the prefix every house module path starts with.
const Host = "go.ralva.dev/"

var (
	// ErrViolations is returned by [Check] when the scan found at least one
	// retired or unknown path. The violations are in the [Result].
	ErrViolations = errors.New("retired or unknown go.ralva.dev paths")
	// DefaultAllowed are the module trees that stay outside the lib workspace
	// and may therefore be imported by a consumer. A path matches when it
	// equals an entry or continues it after a slash.
	DefaultAllowed = []string{
		"go.ralva.dev/lib",
		"go.ralva.dev/identity",
		"go.ralva.dev/finance",
		"go.ralva.dev/contracts",
		"go.ralva.dev/fx",
		"go.ralva.dev/notifier",
		"go.ralva.dev/ralvapass",
		"go.ralva.dev/ralvasend",
		"go.ralva.dev/ralvadocket",
		"go.ralva.dev/ralvaledger",
		"go.ralva.dev/ralvarates",
		"go.ralva.dev/ralvamedia",
		"go.ralva.dev/ralvacommerce",
		"go.ralva.dev/ports",
		"go.ralva.dev/repokit",
		"go.ralva.dev/stylekit",
	}
	// skipDirs are never scanned: VCS data, vendor trees, build output and test
	// fixtures, which hold retired paths on purpose.
	skipDirs = map[string]bool{
		".git":         true,
		".codegraph":   true,
		".task":        true,
		"node_modules": true,
		"vendor":       true,
		"testdata":     true,
		"dist":         true,
	}
	// modPath matches one module path in a go.mod file.
	modPath = regexp.MustCompile(regexp.QuoteMeta(Host) + `[A-Za-z0-9._/-]+`)
	// moduleLine matches the module directive of a go.mod file.
	moduleLine = regexp.MustCompile(`(?m)^\s*module\s+(\S+)`)
)

// Config is one scan.
type Config struct {
	// Root is the module or repository directory. Empty means the working
	// directory.
	Root string
	// Allowed replaces [DefaultAllowed] when it is not empty.
	Allowed []string
}

// Violation is one import or require line naming a path that is not allowed.
type Violation struct {
	// Import is the offending module path.
	Import string
	// Path is the file, relative to Root.
	Path string
	// Line is the 1-based line in Path.
	Line int
}

// Result is the outcome of a scan. Violations are ordered by path and line.
type Result struct {
	Violations []Violation
}

// scanner carries the walk state.
type scanner struct {
	root       string
	fset       *token.FileSet
	allowed    []string
	violations []Violation
}

// String renders the violation as `path:line: import`.
func (v Violation) String() string {
	return fmt.Sprintf("%s:%d: %s", v.Path, v.Line, v.Import)
}

// OK reports whether the scan found nothing.
func (r Result) OK() bool {
	return len(r.Violations) == 0
}

// Check scans Root's *.go files and go.mod files. It returns [ErrViolations]
// with the filled Result when at least one path is not allowed, and any I/O or
// parse error otherwise.
func Check(cfg Config) (Result, error) {
	root := cfg.Root
	if root == "" {
		root = "."
	}
	allowed := cfg.Allowed
	if len(allowed) == 0 {
		allowed = DefaultAllowed
	}
	// A repository imports its own module paths in every internal package, so
	// they are always allowed.
	modules, err := collectModules(root)
	if err != nil {
		return Result{}, err
	}
	allowed = append(allowed, modules...)
	scan := &scanner{root: root, allowed: allowed, fset: token.NewFileSet()}
	if err := filepath.WalkDir(root, scan.walk); err != nil {
		return Result{}, fmt.Errorf("walk %s: %w", root, err)
	}
	result := Result{Violations: scan.violations}
	sort.Slice(result.Violations, func(i, j int) bool {
		if result.Violations[i].Path != result.Violations[j].Path {
			return result.Violations[i].Path < result.Violations[j].Path
		}
		return result.Violations[i].Line < result.Violations[j].Line
	})
	if !result.OK() {
		return result, ErrViolations
	}
	return result, nil
}

// walk visits one entry of the tree.
func (s *scanner) walk(path string, entry fs.DirEntry, err error) error {
	if err != nil {
		return err
	}
	if entry.IsDir() {
		if path != s.root && skipDirs[entry.Name()] {
			return fs.SkipDir
		}
		return nil
	}
	switch {
	case entry.Name() == "go.mod":
		return s.scanMod(path)
	case strings.HasSuffix(entry.Name(), ".go"):
		return s.scanGo(path)
	default:
		return nil
	}
}

// scanGo reads the imports of one Go file.
func (s *scanner) scanGo(path string) error {
	file, err := parser.ParseFile(s.fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	rel := s.rel(path)
	for _, spec := range file.Imports {
		importPath := strings.Trim(spec.Path.Value, `"`)
		if !s.offends(importPath) {
			continue
		}
		s.add(rel, s.fset.Position(spec.Pos()).Line, importPath)
	}
	return nil
}

// scanMod reads the module paths of one go.mod file.
func (s *scanner) scanMod(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	rel := s.rel(path)
	for i, line := range strings.Split(string(data), "\n") {
		for _, importPath := range modPath.FindAllString(line, -1) {
			if s.offends(importPath) {
				s.add(rel, i+1, importPath)
			}
		}
	}
	return nil
}

// offends reports whether importPath is a go.ralva.dev path outside the
// allowed trees.
func (s *scanner) offends(importPath string) bool {
	if !strings.HasPrefix(importPath, Host) {
		return false
	}
	for _, prefix := range s.allowed {
		if importPath == prefix || strings.HasPrefix(importPath, prefix+"/") {
			return false
		}
	}
	return true
}

// add records a violation, once per file and line.
func (s *scanner) add(path string, line int, importPath string) {
	for _, v := range s.violations {
		if v.Path == path && v.Line == line && v.Import == importPath {
			return
		}
	}
	s.violations = append(s.violations, Violation{Import: importPath, Path: path, Line: line})
}

// rel renders path relative to the root for a stable report.
func (s *scanner) rel(path string) string {
	relative, err := filepath.Rel(s.root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

// collectModules returns the module paths declared by the go.mod files under
// root, so a repository may import its own packages.
func collectModules(root string) ([]string, error) {
	fsRoot, err := os.OpenRoot(root)
	if err != nil {
		return nil, fmt.Errorf("open root %s: %w", root, err)
	}
	defer func() { _ = fsRoot.Close() }()

	var modules []string
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && skipDirs[entry.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Name() != "go.mod" {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return fmt.Errorf("rel %s: %w", path, relErr)
		}
		data, readErr := fsRoot.ReadFile(rel)
		if readErr != nil {
			return fmt.Errorf("read %s: %w", path, readErr)
		}
		if match := moduleLine.FindSubmatch(data); match != nil {
			modules = append(modules, string(match[1]))
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return modules, nil
}
