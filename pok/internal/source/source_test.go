package source

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestIsTest(t *testing.T) {
	for p, want := range map[string]bool{
		"pkg/a_test.go": true, "tests/x.py": true, "test_a.py": true, "src/a.test.ts": true,
		"web/a.spec.jsx": true, "spec/a_spec.rb": true, "src/FooTest.java": true,
		"src/a.go": false, "src/contest.py": false, "latest/a.py": false,
	} {
		if got := IsTest(p); got != want {
			t.Errorf("IsTest(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestFiles(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"main.go", "a_test.go", "web/app.TS", "README.md", "node_modules/x/i.js", ".hidden/h.py", "testdata/t.go", "tests/t.py"} {
		os.MkdirAll(filepath.Join(root, filepath.Dir(f)), 0o755)
		os.WriteFile(filepath.Join(root, f), nil, 0o644)
	}
	got := Files(root)
	slices.Sort(got)
	if want := []string{"main.go", "web/app.TS"}; !slices.Equal(got, want) {
		t.Errorf("Files = %v, want %v", got, want)
	}
}
