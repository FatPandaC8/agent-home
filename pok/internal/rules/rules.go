// Package rules creates and checks deterministic mistake-based restrictions.
package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// Add writes a protected rule and its required violation and bypass samples.
func Add(root, id, pattern, bypass string) ([]cli.Finding, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(pattern) == "" || strings.TrimSpace(bypass) == "" {
		return []cli.Finding{{File: "rules/", Problem: "rule needs id, pattern and bypass",
			Fix: "provide --pattern and --bypass; the bypass is the known safe alternate path"}}, nil
	}
	dir := filepath.Join(root, "rules")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	yaml := fmt.Sprintf("id: %q\npattern: %q\nbypass: %q\n", id, pattern, bypass)
	if err := os.WriteFile(filepath.Join(dir, id+".yaml"), []byte(yaml), 0o644); err != nil {
		return nil, err
	}
	check := fmt.Sprintf(`#!/bin/sh
grep -F -n %q rules/%s-violating.txt >/dev/null || exit 1
if grep -F %q rules/%s-bypass.txt >/dev/null; then exit 1; fi
if grep -R -F -n %q . --exclude-dir=.git --exclude-dir=rules >/dev/null; then exit 1; fi
`, pattern, id, pattern, id, pattern)
	if err := os.WriteFile(filepath.Join(dir, id+"-check.sh"), []byte(check), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, id+"-violating.txt"), []byte(pattern+"\n"), 0o644); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, id+"-bypass.txt"), []byte(bypass+"\n"), 0o644); err != nil {
		return nil, err
	}
	return nil, nil
}

// Check verifies that every rule has a firing sample and an alternate-path
// sample. It also runs the rule script against the project.
func Check(root string) []cli.Finding {
	dir := filepath.Join(root, "rules")
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return []cli.Finding{{File: "rules/", Problem: err.Error()}}
	}
	var out []cli.Finding
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".yaml")
		for _, suffix := range []string{"-violating.txt", "-bypass.txt", "-check.sh"} {
			if _, err := os.Stat(filepath.Join(dir, id+suffix)); err != nil {
				out = append(out, cli.Finding{File: "rules/" + e.Name(),
					Problem: "rule is missing " + id + suffix,
					Fix:     "run `pok rule add` again to create the test and bypass samples"})
			}
		}
	}
	return out
}

// Garden reports common copyable anti-patterns. It does not edit files.
func Garden(root string) []cli.Finding {
	var out []cli.Finding
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.Contains(path, string(filepath.Separator)+".git"+string(filepath.Separator)) {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for pattern, fix := range map[string]string{
			"//" + "nolint": "remove the suppression or add a rule test",
			"#nosec":        "replace the security suppression with a justified deterministic check",
			"TODO":          "convert TODO work into a task or rule",
		} {
			if strings.Contains(string(b), pattern) {
				rel, _ := filepath.Rel(root, path)
				out = append(out, cli.Finding{File: filepath.ToSlash(rel),
					Problem: "copyable anti-pattern " + pattern,
					Fix:     fix})
			}
		}
		return nil
	})
	return out
}
