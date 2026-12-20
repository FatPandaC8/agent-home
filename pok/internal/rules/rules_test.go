package rules

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddAndCheck(t *testing.T) {
	root := t.TempDir()
	findings, err := Add(root, "no-unsafe-api", "unsafe_api(", "safe_api(")
	if err != nil || len(findings) != 0 {
		t.Fatalf("add: %v %v", findings, err)
	}
	if findings := Check(root); len(findings) != 0 {
		t.Fatalf("check: %v", findings)
	}
	violation := filepath.Join(root, "rules", "no-unsafe-api-violating.txt")
	if b, err := os.ReadFile(violation); err != nil || len(b) == 0 {
		t.Fatalf("violating sample: %v %v", err, b)
	}
}

func TestGardenFindsCopyablePattern(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "main.go"), []byte("// TODO fix\n//"+"nolint\n"), 0o644)
	if findings := Garden(root); len(findings) < 2 {
		t.Fatalf("garden findings: %v", findings)
	}
}
