package knowledge

import "testing"

func TestCovered(t *testing.T) {
	paths := []string{"src/billing/", "src/audit.py", "lib/*/core", "cmd/*.go"}
	for file, want := range map[string]bool{
		"src/billing/export.py": true,
		"src/billing":           true,
		"src/billingx/a.py":     false,
		"src/audit.py":          true,
		"src/audit.pyc":         false,
		"lib/x/core/a.rs":       true,
		"lib/x/other/a.rs":      false,
		"cmd/main.go":           true,
		"cmd/sub/main.go":       false,
	} {
		if got := covered(file, paths); got != want {
			t.Errorf("covered(%q) = %v, want %v", file, got, want)
		}
	}
	if !covered("anything.go", []string{"./"}) {
		t.Error("a module at the root covers everything")
	}
}
