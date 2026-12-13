package repocheck

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// The real repository is the primary fixture: it must pass its own checks.
func TestRepositoryPasses(t *testing.T) {
	if fs := Check("../../.."); len(fs) != 0 {
		for _, f := range fs {
			t.Error(f)
		}
	}
}

func TestCheckSkill(t *testing.T) {
	good := "---\nname: demo\ndescription: Does a thing. Use when a thing is needed.\n---\n# Demo\n\n## Steps\n\n1. x\n\n## Done when\n\n- y\n"
	cases := map[string]string{
		good:                 "",
		"# no frontmatter\n": "no frontmatter",
		strings.Replace(good, "name: demo", "name: other", 1):                "does not match directory",
		strings.Replace(good, "Use when a thing is needed.", "", 1):          "does not say when",
		strings.Replace(good, "description: Does", "summary: Does", 1):       "no description",
		strings.Replace(good, "## Done when", "## Finally", 1):               "missing section ## Done when",
		strings.Replace(good, "## Steps\n\n1. x\n", "Just do it well.\n", 1): "missing section ## Steps",
	}
	for in, want := range cases {
		fs := CheckSkill(markdown.Parse("skills/demo/SKILL.md", []byte(in)), false)
		if want == "" {
			if len(fs) != 0 {
				t.Errorf("unexpected findings: %v", fs)
			}
			continue
		}
		if len(fs) != 1 || !strings.Contains(fs[0].Problem, want) {
			t.Errorf("want one finding containing %q, got %v\ninput:\n%s", want, fs, in)
		}
	}
}

func TestCheckPolicies(t *testing.T) {
	doc := strings.Join([]string{
		"# Policies",
		"## About",
		"### Not a policy",
		"## Policies",
		"### Code-enforced",
		"**Enforced by:** [x](../internal/x/x.go)",
		"### Reviewed",
		"**Enforced by:** human review: needs judgement",
		"### Prose only",
		"**Enforced by:** [guide](guide.md)",
		"### Missing",
		"Some text.",
		"## After",
		"### Also not a policy",
	}, "\n")
	fs := CheckPolicies(markdown.Parse("policies/README.md", []byte(doc)))
	var lines []int
	for _, f := range fs {
		lines = append(lines, f.Line)
	}
	if want := []int{10, 11}; !reflect.DeepEqual(lines, want) {
		t.Errorf("finding lines = %v, want %v: %v", lines, want, fs)
	}
}

func TestParseTree(t *testing.T) {
	body := strings.Split(`repo/
├── a.md            # comment
├── src/
│   ├── x/          # nested
│   │   └── y.go
│   └── z.go
└── docs/`, "\n")
	var got []string
	for _, e := range ParseTree(body, 10) {
		s := e.Path
		if e.Dir {
			s += "/"
		}
		got = append(got, s)
	}
	want := []string{"a.md", "src/", "src/x/", "src/x/y.go", "src/z.go", "docs/"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCheckLayoutTree(t *testing.T) {
	root := t.TempDir()
	mk := func(rel, content string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(content), 0o644)
	}
	mk("src/main.go", "package main\n")
	mk("extra.txt", "")
	mk("docs/architecture.md", "# A\n\n## Layout\n\n```text\nrepo/\n├── src/\n│   └── gone.go\n├── docs/\n└── src.md\n```\n")
	fs := CheckLayoutTree(markdown.NewResolver(root), "docs/architecture.md")
	var problems []string
	for _, f := range fs {
		problems = append(problems, f.Problem)
	}
	got := strings.Join(problems, "|")
	for _, want := range []string{"src/gone.go, which does not exist", "src.md, which does not exist", "top-level extra.txt is not in the layout tree"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %v", want, problems)
		}
	}
	if len(fs) != 3 {
		t.Errorf("want 3 findings, got %v", fs)
	}
}

func TestCheckVerifyEngine(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "tmpl"), []byte("stages\n# ===== engine\nA\nB\n"), 0o644)
	os.WriteFile(filepath.Join(root, "same"), []byte("other stages\nmore\n# ===== engine\nA\nB\n"), 0o644)
	os.WriteFile(filepath.Join(root, "diff"), []byte("x\n# ===== engine\nA\nC\n"), 0o644)
	if fs := CheckVerifyEngine(root, "same", "tmpl"); len(fs) != 0 {
		t.Errorf("identical engines flagged: %v", fs)
	}
	fs := CheckVerifyEngine(root, "diff", "tmpl")
	if len(fs) != 1 || fs[0].Line != 4 {
		t.Errorf("want one finding at line 4, got %v", fs)
	}
}

func TestCheckImports(t *testing.T) {
	root := t.TempDir()
	mk := func(rel, content string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(content), 0o644)
	}
	mk("go.mod", "module example.com/m\n\ngo 1.26\n")
	mk("a/a.go", "package a\n\nimport _ \"example.com/m/b\"\n")
	mk("b/b.go", "package b\n\nimport (\n\t_ \"fmt\"\n\t_ \"example.com/m/c\"\n)\n")
	mk("b/b_test.go", "package b\n\nimport _ \"example.com/m/a\"\n") // tests are exempt
	mk("c/c.go", "package c\n")
	mk("orphan/o.go", "package orphan\n")
	mk("graph.md", "| Module | Path | Layer | May depend on |\n|---|---|---|---|\n| a | `a/` | l | b |\n| b | `b/` | l | none |\n| c | `c/` | l | none |\n")

	fs := CheckImports(root, "graph.md")
	var got []string
	for _, f := range fs {
		got = append(got, f.String())
	}
	if len(fs) != 2 ||
		!strings.Contains(got[0]+got[1], "b/b.go:5: module b imports c") ||
		!strings.Contains(got[0]+got[1], "Go package orphan is not in the architecture graph") {
		t.Errorf("unexpected findings:\n%s", strings.Join(got, "\n"))
	}
}

func TestImportedSkill(t *testing.T) {
	// An imported skill keeps its upstream body: no Steps/Done when required,
	// but metadata rules still apply.
	body := "---\nname: demo\ndescription: Does a thing. Use when invoked as /demo.\n---\n\nDo the thing.\n"
	if fs := CheckSkill(markdown.Parse("skills/demo/SKILL.md", []byte(body)), true); len(fs) != 0 {
		t.Errorf("imported skill held to local body rules: %v", fs)
	}
	noTrigger := strings.Replace(body, " Use when invoked as /demo.", "", 1)
	if fs := CheckSkill(markdown.Parse("skills/demo/SKILL.md", []byte(noTrigger)), true); len(fs) != 1 {
		t.Errorf("imported skill metadata not checked: %v", fs)
	}
}

func TestCheckProvenance(t *testing.T) {
	full := "# Provenance\n\n- **Author:** A\n- **Upstream:** https://example.com/r\n- **Path:** `s/SKILL.md`\n" +
		"- **Revision:** `c6a1d764ee9eb0308ee099e17c04e566c76128b9`\n- **License:** MIT\n- **Modified:** no\n"
	cases := []struct {
		name, prov, license string
		want                []string
	}{
		{"complete", full, "MIT License\n", nil},
		{"no license file", full, "", []string{"without its license text"}},
		{"missing author", strings.Replace(full, "- **Author:** A\n", "", 1), "MIT\n", []string{"provenance has no Author"}},
		{"short revision", strings.Replace(full, "c6a1d764ee9eb0308ee099e17c04e566c76128b9", "c6a1d76", 1), "MIT\n", []string{"not a full commit SHA"}},
	}
	for _, c := range cases {
		root := t.TempDir()
		dir := filepath.Join(root, "skills", "demo")
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, ProvenanceFile), []byte(c.prov), 0o644)
		if c.license != "" {
			os.WriteFile(filepath.Join(dir, "LICENSE"), []byte(c.license), 0o644)
		}
		fs := CheckProvenance(markdown.NewResolver(root), "skills/demo")
		if len(fs) != len(c.want) {
			t.Errorf("%s: want %v, got %v", c.name, c.want, fs)
			continue
		}
		for i, w := range c.want {
			if !strings.Contains(fs[i].Problem, w) {
				t.Errorf("%s: want %q, got %v", c.name, w, fs[i])
			}
		}
	}
}

func TestCheckDependencies(t *testing.T) {
	root := t.TempDir()
	doc := "docs/architecture.md"
	os.MkdirAll(filepath.Join(root, "docs"), 0o755)
	os.WriteFile(filepath.Join(root, doc), []byte("# A\n\n## External dependencies\n\n| `example.com/x` | used |\n\n## Other\n\n`example.com/z`\n"), 0o644)
	gomod := func(s string) { os.WriteFile(filepath.Join(root, "go.mod"), []byte("module m\n\ngo 1.26\n"+s), 0o644) }

	gomod("")
	if fs := CheckDependencies(root, doc); len(fs) != 0 {
		t.Errorf("no requires flagged: %v", fs)
	}
	gomod("\nrequire example.com/x v1.0.0\n")
	if fs := CheckDependencies(root, doc); len(fs) != 0 {
		t.Errorf("declared module flagged: %v", fs)
	}
	// example.com/z is named outside the section, so it is not declared.
	gomod("\nrequire (\n\texample.com/x v1.0.0\n\texample.com/z v1.0.0 // indirect\n)\n")
	if fs := CheckDependencies(root, doc); len(fs) != 1 || fs[0].Line != 7 || !strings.Contains(fs[0].Problem, "example.com/z") {
		t.Errorf("want one finding for example.com/z on line 7, got %v", fs)
	}
}
