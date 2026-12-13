package plan

import (
	"bytes"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// ProtectedFile lists, under the progress directory, the paths that only
// change through a plan the human approved. It protects itself.
const ProtectedFile = "protected.yaml"

// Protected reads the protected path patterns of a project. A missing file
// means that only the file itself is protected.
func Protected(root, progressDir string) ([]string, []cli.Finding) {
	rel := path.Join(progressDir, ProtectedFile)
	self := []string{rel}
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return self, nil
	}
	if err != nil {
		return self, []cli.Finding{{File: rel, Problem: err.Error()}}
	}
	var doc struct {
		Paths []string `yaml:"paths"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err != nil {
		return self, []cli.Finding{{File: rel, Problem: "invalid protected paths: " + err.Error(),
			Fix: "write `paths:` and a list of path patterns"}}
	}
	return append(self, doc.Paths...), nil
}

// Match reports whether pattern covers p. A pattern ending in / covers
// everything below it; any other pattern is a path.Match glob.
func Match(pattern, p string) bool {
	if strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(p, pattern)
	}
	ok, err := path.Match(pattern, p)
	return err == nil && ok
}

// literal returns the part of a pattern before its first wildcard, and
// whether the pattern can match more than that exact path.
func literal(pattern string) (string, bool) {
	if i := strings.IndexAny(pattern, "*?[\\"); i >= 0 {
		return pattern[:i], true
	}
	return pattern, strings.HasSuffix(pattern, "/")
}

// Overlaps reports whether patterns a and b can cover a common path. It
// compares only the literal parts, so it errs toward true: an overlap
// with a protected path asks for the human's approval.
func Overlaps(a, b string) bool {
	la, openA := literal(a)
	lb, openB := literal(b)
	return la == lb || openA && strings.HasPrefix(lb, la) || openB && strings.HasPrefix(la, lb)
}
