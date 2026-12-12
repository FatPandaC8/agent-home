// Package docrules enforces the documentation rules shared by agent-home
// and every project adopted from its template:
//
//   - size: at most MaxContentLines non-blank lines, so a document stays
//     readable in one sitting by a person and in one read by an agent;
//   - scaffold: one H1 first, a plain-prose purpose line under it, and no
//     skipped heading levels, so every document opens the same way;
//   - typed scaffolds: known documents carry their required sections in a
//     fixed order;
//   - decision records: numbered, complete, and stating their reasons;
//   - writing style: at least 80% of sentences follow the checkable
//     ASD-STE100 rules (see ste.go).
package docrules

import (
	"fmt"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// MaxContentLines bounds a document's non-blank lines, frontmatter excluded.
const MaxContentLines = 300

// Scaffolds lists the required H2 sections, in order, for each typed
// document, keyed by file name. Other H2 sections may appear anywhere.
var Scaffolds = map[string][]string{
	"overview.md":           {"Purpose", "Scope", "Stack", "Commands", "Glossary"},
	"architecture.md":       {"Context", "Layers", "Invariants", "Data flow", "External dependencies"},
	"feature-graph.md":      {"Overview", "Features"},
	"architecture-graph.md": {"Overview", "Modules"},
	"handoff.md":            {"State", "This session", "Learned", "Next step", "Open questions and risks"},
}

// ContentLines counts non-blank lines outside the frontmatter.
func ContentLines(d *markdown.Doc) int {
	start := 0
	if d.Frontmatter != nil {
		for i := 1; i < len(d.Lines); i++ {
			if d.Lines[i] == "---" {
				start = i + 1
				break
			}
		}
	}
	n := 0
	for _, l := range d.Lines[start:] {
		if strings.TrimSpace(l) != "" {
			n++
		}
	}
	return n
}

// CheckSize enforces MaxContentLines.
func CheckSize(d *markdown.Doc) []cli.Finding {
	if n := ContentLines(d); n > MaxContentLines {
		return []cli.Finding{{File: d.Path,
			Problem: fmt.Sprintf("%d content lines, limit is %d", n, MaxContentLines),
			Fix:     "split it by topic into linked documents, or cut what a reader does not need"}}
	}
	return nil
}

// CheckScaffold enforces the opening every document shares: the first
// heading is the only H1, a prose purpose line follows it, and heading levels
// increase one step at a time.
func CheckScaffold(d *markdown.Doc) []cli.Finding {
	var out []cli.Finding
	add := func(line int, problem, fix string) {
		out = append(out, cli.Finding{File: d.Path, Line: line, Problem: problem, Fix: fix})
	}
	if len(d.Headings) == 0 || d.Headings[0].Level != 1 {
		add(1, "document does not start with an H1 title", "make the first heading `# <Title>`")
		return out
	}
	for _, h := range d.Headings[1:] {
		if h.Level == 1 {
			add(h.Line, "second H1 "+h.Text, "use one H1 per document; make this an H2")
		}
	}
	for i := 1; i < len(d.Headings); i++ {
		if d.Headings[i].Level > d.Headings[i-1].Level+1 {
			add(d.Headings[i].Line, fmt.Sprintf("heading level jumps from H%d to H%d", d.Headings[i-1].Level, d.Headings[i].Level),
				"do not skip heading levels")
		}
	}
	if !hasPurposeLine(d) {
		add(d.Headings[0].Line, "no purpose statement under the title",
			"start with one or two plain sentences saying what this document is for and who reads it")
	}
	return out
}

// hasPurposeLine reports whether the first non-blank line after the H1 is
// prose, not a heading, list, table, fence, quote or comment.
func hasPurposeLine(d *markdown.Doc) bool {
	for _, l := range d.Lines[d.Headings[0].Line:] {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		for _, p := range []string{"#", "|", "```", "~~~", "- ", "* ", "> ", "<!--", "1. "} {
			if strings.HasPrefix(t, p) {
				return false
			}
		}
		return true
	}
	return false
}

// CheckSections enforces that the required H2 sections exist in order.
func CheckSections(d *markdown.Doc, required []string) []cli.Finding {
	var h2 []markdown.Heading
	for _, h := range d.Headings {
		if h.Level == 2 {
			h2 = append(h2, h)
		}
	}
	var out []cli.Finding
	next := 0 // index into h2 after the last matched section
	for _, want := range required {
		found := -1
		for i := next; i < len(h2); i++ {
			if strings.EqualFold(h2[i].Text, want) {
				found = i
				break
			}
		}
		if found < 0 {
			out = append(out, cli.Finding{File: d.Path,
				Problem: "missing section ## " + want,
				Fix:     "required sections, in order: " + strings.Join(required, ", ")})
			continue
		}
		next = found + 1
	}
	return out
}

// CheckDoc applies every documentation rule: size, scaffold, writing style,
// and the typed scaffold when the file name has one.
func CheckDoc(d *markdown.Doc) []cli.Finding {
	out := CheckSize(d)
	out = append(out, CheckScaffold(d)...)
	out = append(out, CheckSTE(d)...)
	name := d.Path[strings.LastIndex(d.Path, "/")+1:]
	if req, ok := Scaffolds[name]; ok {
		out = append(out, CheckSections(d, req)...)
	}
	return out
}
