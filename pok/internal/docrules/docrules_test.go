package docrules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

func one(t *testing.T, fs []string, want string) {
	t.Helper()
	if want == "" {
		if len(fs) != 0 {
			t.Errorf("unexpected findings: %v", fs)
		}
		return
	}
	if len(fs) != 1 || !strings.Contains(fs[0], want) {
		t.Errorf("want one finding containing %q, got %v", want, fs)
	}
}

func doc(path, src string) *markdown.Doc { return markdown.Parse(path, []byte(src)) }

func findings[T interface{ String() string }](fs []T) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.String())
	}
	return out
}

func TestCheckScaffold(t *testing.T) {
	cases := map[string]string{
		"# Title\n\nWhat this is for.\n\n## A\n\n### B\n":       "",
		"---\nname: x\n---\n# Title\n\nPurpose.\n":              "",
		"Intro first.\n\n# Title\n\nPurpose.\n":                 "",
		"## Not a title\n\nText.\n":                             "does not start with an H1",
		"# Title\n\nPurpose.\n\n# Again\n":                      "second H1",
		"# Title\n\nPurpose.\n\n### Skipped\n":                  "jumps from H1 to H3",
		"# Title\n\n## Straight to a section\n":                 "no purpose statement",
		"# Title\n\n- a list is not a purpose\n":                "no purpose statement",
		"# Title\n\n<!-- fill: purpose -->\n":                   "no purpose statement",
		"# Title\n\n```mermaid\nflowchart LR\n  a --> b\n```\n": "no purpose statement",
	}
	for src, want := range cases {
		one(t, findings(CheckScaffold(doc("x.md", src))), want)
	}
}

func TestCheckSize(t *testing.T) {
	ok := "# T\n\nP.\n" + strings.Repeat("line\n\n", MaxContentLines-2)
	one(t, findings(CheckSize(doc("x.md", ok))), "")
	one(t, findings(CheckSize(doc("x.md", ok+"one more\n"))), "301 content lines, limit is 300")
	fm := "---\nname: x\ndescription: y\n---\n" + ok
	one(t, findings(CheckSize(doc("x.md", fm))), "") // frontmatter does not count
}

func TestCheckSections(t *testing.T) {
	req := []string{"A", "B", "C"}
	one(t, findings(CheckSections(doc("x.md", "# T\n\nP.\n\n## A\n\n## Extra\n\n## B\n\n## C\n"), req)), "")
	one(t, findings(CheckSections(doc("x.md", "# T\n\nP.\n\n## A\n\n## C\n"), req)), "missing section ## B")
	one(t, findings(CheckSections(doc("x.md", "# T\n\nP.\n\n## B\n\n## A\n\n## C\n"), req)), "missing section ## B")
}

const goodDecision = `# 0001: Use tables as the graph source of truth

Records why graphs are tables.

- **Status:** accepted
- **Date:** 2026-12-13

## Context

Graphs drift.

## Options considered

Mermaid only; tables.

## Decision

Tables.

## Reasons

Checkable.

## Consequences

A checker exists.

## Enforced by

featuregraph.go
`

func TestCheckDecision(t *testing.T) {
	cases := map[string]string{
		goodDecision: "",
		strings.Replace(goodDecision, "# 0001:", "# 0002:", 1):                                     `title does not start with "0001: "`,
		strings.Replace(goodDecision, "accepted", "done", 1):                                       `Status is "done"`,
		strings.Replace(goodDecision, "superseded", "", 1):                                         "",
		strings.Replace(goodDecision, "accepted", "superseded by 0007", 1):                         "",
		strings.Replace(goodDecision, "2026-12-13", "13/12/2026", 1):                               `Date is "13/12/2026"`,
		strings.Replace(goodDecision, "- **Date:** 2026-12-13\n", "", 1):                           "no Date field",
		strings.Replace(goodDecision, "## Reasons\n\nCheckable.\n\n", "", 1):                       "missing section ## Reasons",
		strings.Replace(goodDecision, "Checkable.", "<!-- why? -->", 1):                            "section ## Reasons is empty",
		strings.Replace(goodDecision, "Mermaid only; tables.", "", 1):                              "section ## Options considered is empty",
		strings.Replace(goodDecision, "## Options considered\n\nMermaid only; tables.\n\n", "", 1): "missing section ## Options considered",
	}
	for src, want := range cases {
		one(t, findings(CheckDecision(doc("decisions/0001-x.md", src), "0001")), want)
	}
}

func TestCheckDecisions(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "decisions")
	os.MkdirAll(dir, 0o755)
	r := markdown.NewResolver(root)

	os.WriteFile(filepath.Join(dir, DecisionTemplate), []byte("# template\n"), 0o644)
	one(t, findings(CheckDecisions(r, "decisions")), "no decision records")

	os.WriteFile(filepath.Join(dir, "0001-tables.md"), []byte(goodDecision), 0o644)
	one(t, findings(CheckDecisions(markdown.NewResolver(root), "decisions")), "")

	os.WriteFile(filepath.Join(dir, "0001-again.md"), []byte(strings.Replace(goodDecision, "tables as", "again", 1)), 0o644)
	one(t, findings(CheckDecisions(markdown.NewResolver(root), "decisions")), "also used by")
	os.Remove(filepath.Join(dir, "0001-again.md"))

	os.WriteFile(filepath.Join(dir, "Bad Name.md"), []byte(goodDecision), 0o644)
	one(t, findings(CheckDecisions(markdown.NewResolver(root), "decisions")), "not NNNN-kebab-title.md")

	one(t, findings(CheckDecisions(r, "missing")), "missing decisions folder")
}
