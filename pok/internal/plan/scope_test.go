package plan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatch(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"go.mod", "go.mod", true},
		{"go.mod", "sub/go.mod", false},
		{".github/", ".github/workflows/ci.yml", true},
		{".github/", ".githubx", false},
		{"docs/*.md", "docs/a.md", true},
		{"docs/*.md", "docs/sub/a.md", false},
		{"verify", "verify_test.sh", false},
	} {
		if got := Match(c.pattern, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v", c.pattern, c.path, got)
		}
	}
}

func TestOverlaps(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"go.mod", "go.mod", true},
		{"pok/", "pok/main.go", true},
		{"pok/main.go", "pok/", true},
		{"templates/engineering/", "templates/engineering/verify", true},
		{"docs/*.md", "docs/decisions/", true}, // errs toward approval
		{"*.md", "AGENTS.md", true},
		{"verify", "verify_test.sh", false},
		{"docs/decisions-notes.md", "docs/decisions/", false},
		{"pok/internal/adopt/", "go.mod", false},
	} {
		if got := Overlaps(c.a, c.b); got != c.want {
			t.Errorf("Overlaps(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestProtected(t *testing.T) {
	root := t.TempDir()
	got, fs := Protected(root, "progress")
	if len(fs) > 0 || strings.Join(got, ",") != "progress/protected.yaml" {
		t.Errorf("missing file: %v %v", got, fs)
	}
	os.MkdirAll(filepath.Join(root, "progress"), 0o755)
	os.WriteFile(filepath.Join(root, "progress/protected.yaml"), []byte("paths:\n  - go.mod\n  - .github/\n"), 0o644)
	got, fs = Protected(root, "progress")
	if len(fs) > 0 || strings.Join(got, ",") != "progress/protected.yaml,go.mod,.github/" {
		t.Errorf("file: %v %v", got, fs)
	}
	os.WriteFile(filepath.Join(root, "progress/protected.yaml"), []byte("path:\n  - go.mod\n"), 0o644)
	if _, fs = Protected(root, "progress"); len(fs) != 1 {
		t.Errorf("typo not reported: %v", fs)
	}
}
