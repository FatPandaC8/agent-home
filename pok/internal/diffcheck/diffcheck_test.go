package diffcheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Patterns are assembled from pieces so that this file does not match the
// rules it tests.
var (
	nolint  = "// no" + "lint"
	skipped = "t." + "Skip(\"flaky\")"
	drop    = "DROP " + "TABLE users;"
)

const graph = `# Architecture graph

Modules.

## Modules

| Module | Path | Layer | May depend on |
| --- | --- | --- | --- |
| core | ` + "`src/core/`" + ` | domain | none |
| api | ` + "`src/api/`" + ` | domain | core |
`

func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, files)
	for _, args := range [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "base"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, c := range files {
		full := filepath.Join(root, p)
		os.MkdirAll(filepath.Dir(full), 0o755)
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func base() map[string]string {
	return map[string]string{
		"go.mod":           "module m\n\ngo 1.26\n\nrequire example.com/old v1.0.0\n",
		"src/core/core.go": "package core\n",
		"tests/test_a.py":  "def test_a(): pass\n",
		"verify":           "stage_test() {\n  go test ./...\n}\n",
		".golangci.yml":    "linters: {}\n",
		"project-knowledge/architecture-graph.md":   graph,
		"project-knowledge/decisions/0001-start.md": "# 0001: Start\n",
	}
}

func run(t *testing.T, root string) ([]Change, []string) {
	t.Helper()
	cs, fs, err := Check(Options{Root: root, Base: "HEAD", KnowledgeDir: "project-knowledge"})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range fs {
		out = append(out, f.String())
	}
	return cs, out
}

func TestCheckFindsChanges(t *testing.T) {
	cases := []struct {
		name   string
		change func(t *testing.T, root string)
		want   string // substring of the one finding; "" for none
	}{
		{"nothing changed", func(*testing.T, string) {}, ""},
		{"test deleted", func(t *testing.T, root string) { os.Remove(filepath.Join(root, "tests/test_a.py")) }, "tests/test_a.py: test file deleted"},
		{"test renamed", func(t *testing.T, root string) {
			os.Rename(filepath.Join(root, "tests/test_a.py"), filepath.Join(root, "tests/test_b.py"))
			exec.Command("git", "-C", root, "add", "-A").Run()
		}, ""},
		{"suppression", func(t *testing.T, root string) {
			write(t, root, map[string]string{"src/core/core.go": "package core\n\nvar x = 1 " + nolint + "\n"})
		}, "src/core/core.go:3: check suppressed or test skipped"},
		{"skipped test in a new file", func(t *testing.T, root string) {
			write(t, root, map[string]string{"src/core/core_test.go": "package core\n\nfunc TestX(t *testing.T) { " + skipped + " }\n"})
		}, "src/core/core_test.go:3: check suppressed"},
		{"suppression text in docs", func(t *testing.T, root string) {
			write(t, root, map[string]string{"README.md": "Never write " + nolint + ".\n"})
		}, ""},
		{"lint config changed", func(t *testing.T, root string) {
			write(t, root, map[string]string{".golangci.yml": "linters: {disable-all: true}\n"})
		}, ".golangci.yml: lint or type configuration changed"},
		{"verify stage skipped", func(t *testing.T, root string) {
			write(t, root, map[string]string{"verify": "stage_test() {\n  skip \"later\"\n}\n"})
		}, "verify:2: verify stage set to skip"},
		{"new dependency", func(t *testing.T, root string) {
			write(t, root, map[string]string{"go.mod": "module m\n\ngo 1.26\n\nrequire (\n\texample.com/old v1.0.0\n\texample.com/new v0.1.0\n)\n"})
		}, "go.mod:7: new dependency example.com/new"},
		{"version bump", func(t *testing.T, root string) {
			write(t, root, map[string]string{"go.mod": "module m\n\ngo 1.26\n\nrequire example.com/old v1.2.0\n"})
		}, ""},
		{"new module edge", func(t *testing.T, root string) {
			write(t, root, map[string]string{"project-knowledge/architecture-graph.md": strings.Replace(graph, "| domain | none |", "| domain | api |", 1)})
		}, "new dependency core → api"},
		{"new top-level directory", func(t *testing.T, root string) {
			write(t, root, map[string]string{"scripts/run.sh": "echo hi\n"})
		}, "new top-level directory scripts/"},
		{"destructive SQL", func(t *testing.T, root string) {
			write(t, root, map[string]string{"src/core/m.sql": drop + "\n"})
		}, "src/core/m.sql:1: destructive data change"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := gitRepo(t, base())
			c.change(t, root)
			_, fs := run(t, root)
			if c.want == "" {
				if len(fs) > 0 {
					t.Errorf("unexpected findings: %v", fs)
				}
				return
			}
			if len(fs) != 1 || !strings.Contains(fs[0], c.want) {
				t.Errorf("want one finding with %q, got %v", c.want, fs)
			}
		})
	}
}

func TestRecordMustNameTheChange(t *testing.T) {
	root := gitRepo(t, base())
	write(t, root, map[string]string{"go.mod": "module m\n\ngo 1.26\n\nrequire (\n\texample.com/old v1.0.0\n\texample.com/new v0.1.0\n)\n"})

	// Naming it in prose is not enough.
	write(t, root, map[string]string{"project-knowledge/decisions/0002-dep.md": "# 0002: Add example.com/new\n"})
	if _, fs := run(t, root); len(fs) != 1 || !strings.Contains(fs[0], "names `example.com/new` in backticks") {
		t.Fatalf("prose mention accepted: %v", fs)
	}

	// The record template is not a record.
	write(t, root, map[string]string{"project-knowledge/decisions/0000-template.md": "`example.com/new`\n"})
	os.Remove(filepath.Join(root, "project-knowledge/decisions/0002-dep.md"))
	if _, fs := run(t, root); len(fs) != 1 {
		t.Fatalf("the record template was accepted as a record: %v", fs)
	}

	write(t, root, map[string]string{"project-knowledge/decisions/0002-dep.md": "# 0002: Add `example.com/new`\n"})
	cs, fs := run(t, root)
	if len(fs) != 0 {
		t.Fatalf("named record not accepted: %v", fs)
	}
	if !slices.ContainsFunc(cs, func(c Change) bool { return c.Record == "project-knowledge/decisions/0002-dep.md" }) {
		t.Errorf("change not linked to its record: %+v", cs)
	}

	// An edited old record counts too, if it names the change.
	os.Remove(filepath.Join(root, "project-knowledge/decisions/0002-dep.md"))
	write(t, root, map[string]string{"project-knowledge/decisions/0001-start.md": "# 0001: Start\n\nWe added `example.com/new`.\n"})
	if _, fs := run(t, root); len(fs) != 0 {
		t.Errorf("updated record not accepted: %v", fs)
	}
}

func TestModuleEdgeNeedsBothNames(t *testing.T) {
	if containsAll("we use `core`", []string{"core", "api"}) {
		t.Error("one name accepted for an edge")
	}
	if !containsAll("`pok/internal/core/` now imports `api`", []string{"core", "api"}) {
		t.Error("path span not accepted")
	}
	if containsAll("`corelib`", []string{"core"}) {
		t.Error("partial token accepted")
	}
}

func TestDependencyParsers(t *testing.T) {
	cases := []struct {
		name, file, src string
		want            []string
	}{
		{"go.mod", "go.mod", "module m\nrequire a.com/x v1\nrequire (\n\tb.com/y v1\n\tc.com/z v1 // indirect\n)\n", []string{"a.com/x", "b.com/y"}},
		{"package.json", "package.json", `{"dependencies":{"left-pad":"1"},"devDependencies":{"vitest":"1"},"scripts":{"t":"x"}}`, []string{"left-pad", "vitest"}},
		{"requirements", "requirements-dev.txt", "# c\nRequests==2.0\n-r base.txt\nruff>=0.1 # lint\n", []string{"requests", "ruff"}},
		{"cargo", "Cargo.toml", "[package]\nname = \"x\"\n[dependencies]\nserde = \"1\"\n[dev-dependencies]\ninsta = \"1\"\n[dependencies.tokio]\nversion = \"1\"\n", []string{"serde", "insta", "tokio"}},
		{"pyproject", "pyproject.toml", "[project]\nname = \"x\"\ndependencies = [\n  \"httpx>=0.2\",\n  'rich',\n]\n[project.optional-dependencies]\ndev = [\"pytest\"]\n[tool.poetry.dependencies]\npython = \"^3.12\"\nflask = \"*\"\n", []string{"httpx", "rich", "pytest", "flask"}},
	}
	for _, c := range cases {
		got := depsParser(c.file)(c.src)
		slices.Sort(got)
		want := slices.Clone(c.want)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", c.name, got, want)
		}
	}
	if depsParser("README.md") != nil {
		t.Error("README.md treated as a manifest")
	}
}

func TestFiles(t *testing.T) {
	root := gitRepo(t, base())
	head, _ := repo{root}.git("rev-parse", "HEAD")
	head = strings.TrimSpace(head)
	write(t, root, map[string]string{"src/core/core.go": "package core\n\nvar X = 1\n", "new/n.txt": "n\n"})
	cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "-am", "edit")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	os.Rename(filepath.Join(root, "tests/test_a.py"), filepath.Join(root, "tests/test_b.py"))
	got, err := Files(root, head)
	if err != nil {
		t.Fatal(err)
	}
	want := "new/n.txt src/core/core.go tests/test_a.py tests/test_b.py"
	if strings.Join(got, " ") != want {
		t.Errorf("Files = %v, want %s", got, want)
	}
}

func TestCheckTask(t *testing.T) {
	for _, c := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"code without a task", map[string]string{"src/core/core.go": "package core\n\nvar X = 1\n"}, "source code changed without a task (1 files)"},
		{"code with a task", map[string]string{"src/core/core.go": "package core\n\nvar X = 1\n", "progress/tasks.yaml": "tasks: []\n"}, ""},
		{"docs only", map[string]string{"README.md": "# R\n"}, ""},
		{"fixture code", map[string]string{"testdata/p/main.go": "package main\n"}, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := gitRepo(t, base())
			write(t, root, c.files)
			fs, err := CheckTask(root, "HEAD", "progress")
			if err != nil {
				t.Fatal(err)
			}
			if c.want == "" && len(fs) > 0 || c.want != "" && (len(fs) != 1 || !strings.Contains(fs[0].String(), c.want)) {
				t.Errorf("findings %v, want %q", fs, c.want)
			}
		})
	}
}
