// Package repocheck implements `pok check repo`: agent-home's checks on
// itself. Conventions that docs/contribution.md describes are enforced here,
// so they hold without anyone having to remember them.
package repocheck

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/docrules"
	"github.com/FatPandaC8/agent-home/pok/internal/knowledge"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// Required are the paths that make agent-home what it is.
var Required = []string{
	"README.md", "AGENTS.md", "verify", "go.mod", "embed.go", "pok/main.go", "pok/README.md",
	"templates/engineering/README.md",
	"templates/engineering/AGENTS.md",
	"templates/engineering/verify",
	"templates/engineering/.agents/enforcement/README.md",
	"templates/engineering/project-knowledge/overview.md",
	"templates/engineering/project-knowledge/architecture.md",
	"templates/engineering/project-knowledge/feature-graph.md",
	"templates/engineering/project-knowledge/architecture-graph.md",
	"templates/engineering/progress/tasks.yaml",
	"templates/research/brief.md",
	"templates/research/ledger.yaml",
	"templates/research/claims.yaml",
	"templates/research/report.md",
	"workflows/initialization/SKILL.md",
	"workflows/task-execution/SKILL.md",
	"workflows/continuity/SKILL.md",
	"skills/README.md", "tools/README.md", "policies/README.md",
	"docs/architecture.md", "docs/contribution.md", "docs/principles.md",
}

// skipDirs are never scanned for Markdown: fixtures are deliberately odd.
var skipDirs = map[string]bool{".git": true, "testdata": true, "node_modules": true, "bin": true}

// Check runs every self-check on the agent-home checkout at root.
func Check(root string) []cli.Finding {
	r := markdown.NewResolver(root)
	var out []cli.Finding

	for _, p := range Required {
		if !r.Exists(p) {
			out = append(out, cli.Finding{File: p, Problem: "required path is missing",
				Fix: "restore it; docs/architecture.md describes its role"})
		}
	}
	for _, dir := range []string{".", "templates/engineering"} {
		for _, name := range knowledge.AgentSpecificFiles {
			p := path.Join(dir, name)
			if r.Exists(p) {
				out = append(out, cli.Finding{File: p, Problem: "agent-specific instruction file in agent-home",
					Fix: "agent-home is agent-neutral: put shared instructions in AGENTS.md and delete this file"})
			}
		}
	}

	for _, rel := range markdownFiles(root) {
		d, err := r.Load(rel)
		if err != nil {
			out = append(out, cli.Finding{File: rel, Problem: err.Error()})
			continue
		}
		out = append(out, r.CheckLinks(d)...)
		out = append(out, markdown.CheckFences(d)...)
		dir := path.Dir(rel)
		switch {
		case path.Base(rel) == "SKILL.md" && r.Exists(path.Join(dir, ProvenanceFile)):
			// Upstream text is kept verbatim: only the size limit applies.
			out = append(out, docrules.CheckSize(d)...)
		case strings.HasPrefix(rel, "templates/") && docrules.Scaffolds[path.Base(rel)] != nil,
			path.Base(rel) == docrules.DecisionTemplate:
			// Template documents are blanks: their structure is the scaffold
			// itself, so only the generic rules apply.
			out = append(out, docrules.CheckSize(d)...)
			out = append(out, docrules.CheckScaffold(d)...)
			out = append(out, docrules.CheckSTE(d)...)
		default:
			out = append(out, docrules.CheckDoc(d)...)
		}
		if path.Base(rel) == "SKILL.md" && (path.Dir(dir) == "workflows" || path.Dir(dir) == "skills") {
			imported := r.Exists(path.Join(dir, ProvenanceFile))
			out = append(out, CheckSkill(d, imported)...)
			if imported {
				out = append(out, CheckProvenance(r, dir)...)
			}
		}
	}
	out = append(out, checkSkillDirs(root)...)

	if d, err := r.Load("policies/README.md"); err == nil {
		out = append(out, CheckPolicies(d)...)
	}
	out = append(out, CheckVerifyEngine(root, "verify", "templates/engineering/verify")...)
	out = append(out, CheckDependencies(root, "docs/architecture.md")...)
	out = append(out, CheckLayoutTree(r, "docs/architecture.md")...)
	out = append(out, CheckImports(root, "docs/architecture-graph.md")...)
	return out
}

func markdownFiles(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if p != root && skipDirs[e.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, ".md") {
			rel, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

var skillNameRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CheckSkill enforces the SKILL.md conventions in skills/README.md. An
// imported skill keeps its upstream body, so only its metadata is checked.
func CheckSkill(d *markdown.Doc, imported bool) []cli.Finding {
	var out []cli.Finding
	add := func(line int, problem, fix string) {
		out = append(out, cli.Finding{File: d.Path, Line: line, Problem: problem, Fix: fix})
	}
	if d.Frontmatter == nil {
		add(1, "no frontmatter", "start the file with ---, name: and description: lines, then ---")
		return out
	}
	dirName := path.Base(path.Dir(d.Path))
	name, desc := d.Frontmatter["name"], d.Frontmatter["description"]
	switch {
	case name == "":
		add(2, "frontmatter has no name", "add name: "+dirName)
	case name != dirName:
		add(2, fmt.Sprintf("name %q does not match directory %q", name, dirName), "make them identical")
	case !skillNameRe.MatchString(name) || len(name) > 64:
		add(2, "name must be kebab-case, at most 64 characters", "rename the directory and the name")
	}
	switch {
	case desc == "":
		add(2, "frontmatter has no description", "say what it does and when to use it, on one line")
	case len(desc) > 1024:
		add(2, "description longer than 1024 characters", "shorten it; move detail into the body")
	case !strings.Contains(desc, "Use when"):
		add(2, "description does not say when to use it", "add a sentence starting with \"Use when\"")
	}
	if imported {
		return out
	}
	for _, h := range []string{"steps", "done-when"} {
		if !d.HasAnchor(h) {
			add(0, "missing section "+map[string]string{"steps": "## Steps", "done-when": "## Done when"}[h],
				"procedures need numbered steps and checkable exit criteria")
		}
	}
	return out
}

// ProvenanceFile marks a skill imported from elsewhere and records where
// it came from, under which license, and what agent-home changed.
const ProvenanceFile = "PROVENANCE.md"

// provenanceFields must each appear as "- **Field:** value".
var provenanceFields = []string{"Author", "Upstream", "Path", "Revision", "License", "Modified"}

var commitSHARe = regexp.MustCompile(`\b[0-9a-f]{40}\b`)

// CheckProvenance requires an imported skill to carry its license text and a
// complete provenance record pinned to an exact upstream commit.
func CheckProvenance(r *markdown.Resolver, dir string) []cli.Finding {
	var out []cli.Finding
	lic := path.Join(dir, "LICENSE")
	if b, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(lic))); err != nil || len(bytes.TrimSpace(b)) == 0 {
		out = append(out, cli.Finding{File: lic, Problem: "imported skill without its license text",
			Fix: "copy the upstream LICENSE file verbatim"})
	}
	rel := path.Join(dir, ProvenanceFile)
	d, err := r.Load(rel)
	if err != nil {
		return append(out, cli.Finding{File: rel, Problem: err.Error()})
	}
	for _, f := range provenanceFields {
		prefix := "- **" + f + ":**"
		val, line := "", 0
		for i, l := range d.Lines {
			if strings.HasPrefix(l, prefix) {
				val, line = strings.TrimSpace(strings.TrimPrefix(l, prefix)), i+1
				break
			}
		}
		switch {
		case line == 0 || val == "":
			out = append(out, cli.Finding{File: rel, Line: line, Problem: "provenance has no " + f,
				Fix: "add a line \"" + prefix + " <value>\" (see skills/README.md#imported-skills)"})
		case f == "Revision" && !commitSHARe.MatchString(val):
			out = append(out, cli.Finding{File: rel, Line: line, Problem: "revision is not a full commit SHA",
				Fix: "pin the exact upstream commit (40 hex characters)"})
		}
	}
	return out
}

func checkSkillDirs(root string) []cli.Finding {
	var out []cli.Finding
	for _, parent := range []string{"workflows", "skills"} {
		entries, _ := os.ReadDir(filepath.Join(root, parent))
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			p := parent + "/" + e.Name() + "/SKILL.md"
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(p))); err != nil {
				out = append(out, cli.Finding{File: parent + "/" + e.Name(), Problem: "directory without SKILL.md",
					Fix: "add SKILL.md (see skills/README.md) or remove the directory"})
			}
		}
	}
	return out
}

const enforcedBy = "**Enforced by:**"

// CheckPolicies requires each policy under "## Policies" to name an
// enforcing mechanism that is not prose (a link to a non-Markdown file) or
// to say "human review:" with a reason.
func CheckPolicies(d *markdown.Doc) []cli.Finding {
	var out []cli.Finding
	in := false
	var current *markdown.Heading
	found := true
	flush := func() {
		if current != nil && !found {
			out = append(out, cli.Finding{File: d.Path, Line: current.Line,
				Problem: "policy \"" + current.Text + "\" names no enforcement",
				Fix:     "add a line \"" + enforcedBy + " <link to code>\" or \"" + enforcedBy + " human review: <why>\""})
		}
	}
	hi := 0
	for i, l := range d.Lines {
		for hi < len(d.Headings) && d.Headings[hi].Line == i+1 {
			h := d.Headings[hi]
			hi++
			switch {
			case h.Level == 2:
				flush()
				current = nil
				found = true
				in = strings.EqualFold(h.Text, "Policies")
			case h.Level == 3 && in:
				flush()
				current = &h
				found = false
			}
		}
		if current == nil || !strings.HasPrefix(strings.TrimSpace(l), enforcedBy) {
			continue
		}
		found = true
		rest := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), enforcedBy))
		if !strings.HasPrefix(rest, "human review:") && !linksToCode(rest) {
			out = append(out, cli.Finding{File: d.Path, Line: i + 1,
				Problem: "policy enforcement points only at prose",
				Fix:     "link the code or config that enforces it, or write \"human review: <why>\""})
		}
	}
	flush()
	return out
}

var mdLinkRe = regexp.MustCompile(`\]\(([^)\s]+)\)`)

func linksToCode(s string) bool {
	for _, m := range mdLinkRe.FindAllStringSubmatch(s, -1) {
		target, _, _ := strings.Cut(m[1], "#")
		if target != "" && !strings.HasSuffix(target, ".md") && !strings.HasSuffix(target, "/") {
			return true
		}
	}
	return false
}

// EngineMarker separates a verify script's project-specific stages from the
// shared engine, which must be identical in every copy.
const EngineMarker = "# ===== engine"

// CheckVerifyEngine ensures copy's engine section is identical to tmpl's.
func CheckVerifyEngine(root, copyRel, tmplRel string) []cli.Finding {
	engine := func(rel string) ([]byte, int, error) {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			return nil, 0, err
		}
		i := bytes.Index(b, []byte(EngineMarker))
		if i < 0 {
			return nil, 0, fmt.Errorf("no engine marker")
		}
		return b[i:], bytes.Count(b[:i], []byte("\n")) + 1, nil
	}
	want, _, err := engine(tmplRel)
	if err != nil {
		return []cli.Finding{{File: tmplRel, Problem: err.Error(), Fix: "restore the " + EngineMarker + " line"}}
	}
	got, line, err := engine(copyRel)
	if err != nil {
		return []cli.Finding{{File: copyRel, Problem: err.Error(), Fix: "copy the engine section from " + tmplRel}}
	}
	if !bytes.Equal(got, want) {
		gl, wl := bytes.Split(got, []byte("\n")), bytes.Split(want, []byte("\n"))
		n := 0
		for n < len(gl) && n < len(wl) && bytes.Equal(gl[n], wl[n]) {
			n++
		}
		return []cli.Finding{{File: copyRel, Line: line + n,
			Problem: "verify engine differs from " + tmplRel,
			Fix:     "change the engine in the template first, then copy it here verbatim"}}
	}
	return nil
}

// CheckDependencies keeps pok's supply chain visible: every module that
// go.mod requires must be named, in backticks, in the "External
// dependencies" section of doc, which says what it is for.
func CheckDependencies(root, doc string) []cli.Finding {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil // reported as a missing required path
	}
	d, err := os.ReadFile(filepath.Join(root, doc))
	if err != nil {
		return nil // reported as a missing required path
	}
	section := string(d)
	if i := strings.Index(section, "\n## External dependencies"); i >= 0 {
		section = section[i+1:]
		if j := strings.Index(section[3:], "\n## "); j >= 0 {
			section = section[:j+3]
		}
	} else {
		section = ""
	}
	var out []cli.Finding
	inBlock := false
	for i, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(strings.TrimSpace(l))
		var mod string
		switch {
		case len(f) == 0:
		case inBlock && f[0] == ")":
			inBlock = false
		case inBlock && !strings.HasPrefix(f[0], "//"):
			mod = f[0]
		case f[0] == "require" && len(f) >= 2 && f[1] == "(":
			inBlock = true
		case f[0] == "require" && len(f) >= 2:
			mod = f[1]
		}
		if mod != "" && !strings.Contains(section, "`"+mod+"`") {
			out = append(out, cli.Finding{File: "go.mod", Line: i + 1, Problem: "module " + mod + " is not a declared dependency",
				Fix: "add `" + mod + "` to ## External dependencies in " + doc + " with a decision record, or remove it"})
		}
	}
	return out
}
