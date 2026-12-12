package markdown

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sample = `---
name: demo
description: "A demo file"
---
# Title

See [guide](guide.md#setup) and ` + "`[not](a-link.md)`" + `.

## Setup

## Setup

| Feature | Code | Tests |
|---|:--|---|
| Login | ` + "`src/a|b`" + ` | ` + "`t/login`" + ` |
| Escaped \| pipe | x | [doc](missing.md) |

` + "```mermaid" + `
flowchart LR
  a["label (with) brackets"] --> b[B]
` + "```" + `
`

func TestParse(t *testing.T) {
	d := Parse("doc.md", []byte(sample))

	if d.Frontmatter["name"] != "demo" || d.Frontmatter["description"] != "A demo file" {
		t.Errorf("frontmatter = %v", d.Frontmatter)
	}
	var anchors []string
	for _, h := range d.Headings {
		anchors = append(anchors, h.Anchor)
	}
	if want := []string{"title", "setup", "setup-1"}; !reflect.DeepEqual(anchors, want) {
		t.Errorf("anchors = %v, want %v", anchors, want)
	}
	if d.Headings[0].Line != 5 {
		t.Errorf("heading line = %d, want 5", d.Headings[0].Line)
	}

	var targets []string
	for _, l := range d.Links {
		targets = append(targets, l.Target)
	}
	if want := []string{"guide.md#setup", "missing.md"}; !reflect.DeepEqual(targets, want) {
		t.Errorf("links = %v, want %v", targets, want)
	}

	tb := d.FindTable("feature", "TESTS")
	if tb == nil || len(tb.Rows) != 2 {
		t.Fatalf("table not parsed: %+v", d.Tables)
	}
	if got := CodeSpans(tb.Rows[0].Cell(tb.Col("code"))); !reflect.DeepEqual(got, []string{"src/a|b"}) {
		t.Errorf("code spans = %v", got)
	}
	if got := tb.Rows[1].Cell(0); got != "Escaped | pipe" {
		t.Errorf("escaped cell = %q", got)
	}
	if len(d.Fences) != 1 || d.Fences[0].Info != "mermaid" {
		t.Fatalf("fences = %+v", d.Fences)
	}
	if fs := CheckFences(d); len(fs) != 0 {
		t.Errorf("unexpected fence findings: %v", fs)
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Hello World":         "hello-world",
		"`pok check` command": "pok-check-command",
		"What's new? (v2)":    "whats-new-v2",
		"[Link](x.md) title":  "link-title",
		"snake_case & co":     "snake_case--co",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckFences(t *testing.T) {
	cases := map[string]string{
		"```mermaid\nflowchart LR\n  a --> b\n```\n":       "",
		"```mermaid\nnotadiagram\n```\n":                   "unknown mermaid diagram type",
		"```mermaid\nflowchart sideways\n  a --> b\n```\n": "invalid flowchart direction",
		"```mermaid\nflowchart TD\n  a[open --> b\n```\n":  "unbalanced",
		"```mermaid\n\n```\n":                              "empty mermaid block",
		"```go\nfunc main() {}\n":                          "never closed",
		"```text\nfine\n```\n\n```text\nalso fine\n```\n":  "",
	}
	for in, want := range cases {
		fs := CheckFences(Parse("x.md", []byte(in)))
		if want == "" {
			if len(fs) != 0 {
				t.Errorf("%q: unexpected %v", in, fs)
			}
			continue
		}
		if len(fs) != 1 || !strings.Contains(fs[0].Problem, want) {
			t.Errorf("%q: got %v, want one finding containing %q", in, fs, want)
		}
	}
}

func TestCheckLinks(t *testing.T) {
	root := t.TempDir()
	write := func(rel, s string) {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/guide.md", "# Guide\n\n## Set up\n")
	write("docs/index.md", strings.Join([]string{
		"# Index",
		"[ok](guide.md#set-up)",
		"[ok dir](../docs/)",
		"[ok self](#index)",
		"[ok web](https://example.com/x)",
		"[bad file](nope.md)",
		"[bad anchor](guide.md#nope)",
		"[escape](../../etc/passwd)",
		"[bad self](#missing)",
	}, "\n"))

	r := NewResolver(root)
	d, err := r.Load("docs/index.md")
	if err != nil {
		t.Fatal(err)
	}
	fs := r.CheckLinks(d)
	var lines []int
	for _, f := range fs {
		lines = append(lines, f.Line)
	}
	if want := []int{6, 7, 8, 9}; !reflect.DeepEqual(lines, want) {
		t.Errorf("finding lines = %v, want %v (%v)", lines, want, fs)
	}
}
