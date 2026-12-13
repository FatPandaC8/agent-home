package knowledge

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validFixture = "../../../testdata/knowledge/valid"

// copyFixture copies the valid fixture into a temp dir so a test can break it.
func copyFixture(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(validFixture, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(validFixture, p)
		target := filepath.Join(dst, rel)
		if e.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func replace(file, old, new string) func(t *testing.T, root string) {
	return func(t *testing.T, root string) {
		t.Helper()
		p := filepath.Join(root, file)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), old) {
			t.Fatalf("fixture %s does not contain %q", file, old)
		}
		if err := os.WriteFile(p, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func write(file, content string) func(t *testing.T, root string) {
	return func(t *testing.T, root string) {
		t.Helper()
		full := filepath.Join(root, file)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	fg = "project-knowledge/feature-graph.md"
	ag = "project-knowledge/architecture-graph.md"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, root string)
		dir    string
		want   []string // one finding per entry, matched by substring
	}{
		{name: "valid"},
		{name: "missing feature path",
			mutate: replace(fg, "`src/auth/login.py`", "`src/auth/signin.py`"),
			want:   []string{"feature Login: path `src/auth/signin.py` does not exist"}},
		{name: "feature without tests",
			mutate: replace(fg, "`tests/test_login.py`", ""),
			want:   []string{"feature Login has no tests"}},
		{name: "untested without reason",
			mutate: replace(fg, "untested: verified by the ops dashboard alert", "untested:"),
			want:   []string{"marked untested without a reason"}},
		{name: "glob matches nothing",
			mutate: replace(fg, "`tests/test_*.py`", "`tests/it_*.py`"),
			want:   []string{"`tests/it_*.py` does not exist"}},
		{name: "path outside project",
			mutate: replace(fg, "`src/audit.py`", "`../secrets`"),
			want:   []string{"outside the project"}},
		{name: "duplicate feature",
			mutate: replace(fg, "| Audit log |", "| Login |"),
			want:   []string{"feature Login is listed twice"}},
		{name: "no feature table",
			mutate: write(fg, "# Feature graph\n\nThis graph maps features to code.\n\n## Overview\n\nNone yet.\n\n## Features\n\nNone yet.\n"),
			want:   []string{"no table with columns Feature"}},
		{name: "undeclared dependency",
			mutate: replace(ag, "billing, audit", "billing, payments"),
			want:   []string{"depends on undeclared module payments"}},
		{name: "cycle and layer violation",
			mutate: replace(ag, "| domain | none |", "| domain | auth |"),
			want:   []string{"dependency cycle auth → billing → auth", "billing (domain) depends on auth (service), a higher layer"}},
		{name: "unknown layer",
			mutate: replace(ag, "| `src/auth/` | service |", "| `src/auth/` | web |"),
			want:   []string{"layer web is not in the layer table"}},
		{name: "missing architecture graph",
			mutate: func(t *testing.T, root string) { os.Remove(filepath.Join(root, ag)) },
			want:   []string{"architecture-graph.md: missing", "broken link architecture-graph.md"}},
		{name: "invalid task",
			mutate: replace("progress/tasks.yaml", "status: done", "status: finished"),
			want:   []string{`login: invalid status "finished"`}},
		{name: "entry point too long",
			mutate: replace("AGENTS.md", "Run `./verify`.", "Run `./verify`."+strings.Repeat("\n\nThe tool runs.", 30)),
			want:   []string{"lines, limit is 60"}},
		{name: "broken anchor in entry point",
			mutate: replace("AGENTS.md", "#features", "#nope"),
			want:   []string{"anchor #nope not found"}},
		{name: "diverging agent-specific file",
			mutate: write("CLAUDE.md", "Always use tabs.\n"),
			want:   []string{"agent-specific instructions diverge from AGENTS.md"}},
		{name: "pointer agent-specific file is fine",
			mutate: write("CLAUDE.md", "Read AGENTS.md.\n")},
		{name: "unfilled template marker",
			mutate: replace(fg, "## Features", "## Features\n\n<!-- fill: rows -->"),
			want:   []string{"unfilled template section"}},
		{name: "broken mermaid",
			mutate: replace(fg, "flowchart LR", "flowchart sideways"),
			want:   []string{"invalid flowchart direction"}},
		{name: "plan for unknown task",
			mutate: replace("progress/plans/export-csv.yaml", "task: export-csv", "task: export-pdf"),
			want:   []string{`plan for task "export-pdf" is in export-csv.yaml`, "task export-pdf is not in tasks.yaml"}},
		{name: "plan node completed without approval",
			mutate: replace("progress/plans/export-csv.yaml", "status: pending", "status: completed"),
			want:   []string{"is completed but the plan has neither approval nor touches", "completed without passing evidence"}},
		{name: "in-progress task with its plan is fine",
			mutate: replace("progress/tasks.yaml", "status: todo", "status: in-progress")},
		{name: "in-progress task without a plan",
			mutate: func(t *testing.T, root string) {
				replace("progress/tasks.yaml", "status: todo", "status: in-progress")(t, root)
				if err := os.Remove(filepath.Join(root, "progress/plans/export-csv.yaml")); err != nil {
					t.Fatal(err)
				}
			},
			want: []string{"task export-csv is in-progress without a plan"}},
		{name: "source file in no module",
			mutate: write("src/payments/pay.py", "pass\n"),
			want:   []string{"src/payments/ has 1 source file(s) in no module, such as pay.py"}},
		{name: "test files need no module",
			mutate: write("tests/test_pay.py", "pass\n")},
		{name: "architecture stage skipped with declared modules",
			mutate: write("verify", "#!/bin/sh\nstage_architecture() {\n  skip \"not configured\"\n}\n"),
			want:   []string{"verify:3: the architecture stage is skipped, but the architecture graph declares 3 modules"}},
		{name: "architecture stage configured",
			mutate: write("verify", "#!/bin/sh\nstage_architecture() {\n  import-linter\n}\nstage_lint() {\n  skip \"later\"\n}\n")},
		{name: "leftover tasks.json",
			mutate: write("progress/tasks.json", `{"tasks": []}`),
			want:   []string{"tasks.json is no longer read"}},
		{name: "custom knowledge dir",
			dir: "docs",
			mutate: func(t *testing.T, root string) {
				if err := os.Rename(filepath.Join(root, "project-knowledge"), filepath.Join(root, "docs")); err != nil {
					t.Fatal(err)
				}
				replace("AGENTS.md", "project-knowledge/", "docs/")(t, root)
			}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := copyFixture(t)
			if c.mutate != nil {
				c.mutate(t, root)
			}
			got := Check(Options{Root: root, KnowledgeDir: c.dir})
			if len(got) != len(c.want) {
				t.Fatalf("want %d findings, got %d:\n%v", len(c.want), len(got), got)
			}
			for _, w := range c.want {
				found := false
				for _, f := range got {
					if strings.Contains(f.String(), w) {
						found = true
					}
				}
				if !found {
					t.Errorf("no finding contains %q:\n%v", w, got)
				}
			}
		})
	}
}

// TestTemplateFreshCopyFails pins the template's adoption behaviour: a fresh
// copy fails knowledge with an actionable checklist, never silently passes.
func TestTemplateFreshCopyFails(t *testing.T) {
	got := Check(Options{Root: "../../../templates/engineering"})
	var empty, fill, decisions int
	for _, f := range got {
		switch {
		case strings.Contains(f.Problem, "table is empty"):
			empty++
		case f.Problem == "unfilled template section":
			fill++
		case strings.Contains(f.Problem, "no decision records"):
			decisions++
		default:
			t.Errorf("unexpected finding on fresh template: %v", f)
		}
	}
	if empty != 2 || fill == 0 || decisions != 1 {
		t.Errorf("want 2 empty-table findings, some fill markers and 1 missing-decisions finding, got %d, %d and %d", empty, fill, decisions)
	}
}
