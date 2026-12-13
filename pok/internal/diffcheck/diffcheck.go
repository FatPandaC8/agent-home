// Package diffcheck finds changes that need a decision record and checks
// that the same change adds or updates one that names them. Two kinds of
// change count: changes that weaken a check (policy 10) and structural
// changes such as a new dependency (policy 11).
//
// The patterns below are written so that this file does not match them,
// for example `eslint[-]disable`, so editing it does not trip the check.
package diffcheck

import (
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/docrules"
	"github.com/FatPandaC8/agent-home/pok/internal/knowledge"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
	"github.com/FatPandaC8/agent-home/pok/internal/source"
)

// Change is one change that needs a decision record.
type Change struct {
	File     string
	Line     int
	What     string   // the change, stated as a fact
	Subjects []string // what the record must name
	Weakens  bool     // a weakened check, which also needs human approval
	Record   string   // the decision record that names it, if any
}

var (
	suppressionRe = regexp.MustCompile(strings.Join([]string{
		`//\s*no[l]int`, `#\s*no[q]a`, `#\s*type:\s*ig[n]ore`, `py[l]int:\s*disable`,
		`@ts-(ig[n]ore|expect-[e]rror|no[c]heck)`, `eslint[-]disable`, `#!?\[ig[n]ore\]`, `#!?\[al[l]ow\(`,
		`\bt\.Ski[p](Now|f)?\(`, `pytest\.mark\.(ski[p]|xfa[i]l)`, `\bpytest\.ski[p]\(`, `@unittest\.ski[p]`,
		`\b(it|test|describe)\.(ski[p]|onl[y])\(`, `\bx(it|describe|test)\(`, `shellcheck\s+di[s]able`,
		`@Suppress[W]arnings`, `@Disab[l]ed`, `@Ig[n]ore\b`, `rubocop:di[s]able`, `deno-lint-ig[n]ore`,
	}, "|"))

	destructiveRe = regexp.MustCompile(`(?i)\b(DROP\s+(TABLE|COLUMN|DATABASE|SCHEMA|INDEX)|TRUNCATE\s+TABLE)\b`)

	verifySkipRe = regexp.MustCompile(`^\s*skip\s`)

	lintConfigRe = regexp.MustCompile(`^(\.eslintrc.*|eslint\.config\..*|\.golangci\..*|\.?ruff\.toml|\.flake8|setup\.cfg|\.?mypy\.ini|pyrightconfig\.json|tsconfig.*\.json|biome\.jsonc?|\.?clippy\.toml|\.rubocop\.yml|\.markdownlint.*|\.shellcheckrc|\.stylelintrc.*|pytest\.ini|\.coveragerc|(jest|vitest)\.config\..*)$`)

	recordRe = regexp.MustCompile(`^\d{4}-[a-z0-9-]+\.md$`)
)

// Options says what to compare.
type Options struct {
	Root         string
	Base         string // a commit; the merge base with HEAD is used
	KnowledgeDir string
}

// Check compares the working tree with the merge base of o.Base and HEAD.
// It returns every change that needs a record, with the record that names
// it, and one finding per change that has none.
func Check(o Options) ([]Change, []cli.Finding, error) {
	r := repo{o.Root}
	mb, err := r.git("merge-base", o.Base, "HEAD")
	if err != nil {
		return nil, nil, err
	}
	mb = strings.TrimSpace(mb)
	cs, err := r.changes(mb)
	if err != nil {
		return nil, nil, err
	}
	decisions := path.Join(o.KnowledgeDir, "decisions")
	records := map[string]string{} // changed record → its text
	for _, c := range cs {
		if b := path.Base(c.Path); c.Status != "D" && path.Dir(c.Path) == decisions && recordRe.MatchString(b) && b != docrules.DecisionTemplate {
			records[c.Path] = r.read(c.Path)
		}
	}
	top, _ := r.git("ls-tree", "--name-only", mb)
	atBase := map[string]bool{}
	for _, t := range strings.Split(top, "\n") {
		atBase[t] = true
	}

	var found []Change
	newDirs := map[string]bool{}
	for _, c := range cs {
		found = append(found, weakening(c)...)
		found = append(found, structural(r, mb, c, o.KnowledgeDir)...)
		if first, _, ok := strings.Cut(c.Path, "/"); ok && c.Status != "D" && !atBase[first] && !newDirs[first] {
			newDirs[first] = true
			found = append(found, Change{File: c.Path, What: "new top-level directory " + first + "/", Subjects: []string{first}})
		}
	}

	recs := mapsKeys(records)
	slices.Sort(recs)
	var findings []cli.Finding
	for i := range found {
		c := &found[i]
		for _, rec := range recs {
			if containsAll(records[rec], c.Subjects) {
				c.Record = rec
				break
			}
		}
		if c.Record != "" {
			continue
		}
		fix := "add or update a record in " + decisions + "/ that names " + quoteAll(c.Subjects) + " in backticks and says why"
		if c.Weakens {
			fix += "; weakening a check also needs the human's approval"
		}
		findings = append(findings, cli.Finding{File: c.File, Line: c.Line, Problem: c.What + " without a decision record", Fix: fix})
	}
	return found, findings, nil
}

// weakening finds removed tests, new suppressions, changed lint or type
// configuration, and new skips in verify.
func weakening(c *change) []Change {
	var out []Change
	switch {
	case c.Status == "D" && source.IsTest(c.Path):
		out = append(out, Change{File: c.Path, What: "test file deleted", Subjects: []string{c.Path}, Weakens: true})
	case c.Status != "A" && lintConfigRe.MatchString(path.Base(c.Path)):
		out = append(out, Change{File: c.Path, What: "lint or type configuration changed", Subjects: []string{c.Path}, Weakens: true})
	}
	if strings.HasSuffix(c.Path, ".md") {
		return out
	}
	for _, l := range c.Added {
		switch {
		case suppressionRe.MatchString(l.Text):
			out = append(out, Change{File: c.Path, Line: l.N, What: "check suppressed or test skipped", Subjects: []string{c.Path}, Weakens: true})
		case path.Base(c.Path) == "verify" && verifySkipRe.MatchString(l.Text):
			out = append(out, Change{File: c.Path, Line: l.N, What: "verify stage set to skip", Subjects: []string{c.Path}, Weakens: true})
		case destructiveRe.MatchString(l.Text):
			out = append(out, Change{File: c.Path, Line: l.N, What: "destructive data change", Subjects: []string{c.Path}})
		}
	}
	return out
}

// structural finds new dependencies and new modules or module edges.
func structural(r repo, base string, c *change, knowledgeDir string) []Change {
	if c.Status == "D" {
		return nil
	}
	var out []Change
	if parse := depsParser(c.Path); parse != nil {
		old := map[string]bool{}
		for _, d := range parse(r.show(base, c.Path)) {
			old[d] = true
		}
		now := r.read(c.Path)
		for _, d := range parse(now) {
			if !old[d] {
				out = append(out, Change{File: c.Path, Line: lineOf(now, d), What: "new dependency " + d, Subjects: []string{d}})
			}
		}
	}
	if c.Path == path.Join(knowledgeDir, "architecture-graph.md") {
		before := modules(c.Path, r.show(base, c.Path))
		now := r.read(c.Path)
		for _, m := range modulesList(c.Path, now) {
			prev, existed := before[m.Name]
			if !existed {
				out = append(out, Change{File: c.Path, Line: m.Line, What: "new module " + m.Name, Subjects: []string{m.Name}})
				continue
			}
			for _, d := range m.Deps {
				if !slices.Contains(prev.Deps, d) {
					out = append(out, Change{File: c.Path, Line: m.Line,
						What: "new dependency " + m.Name + " → " + d, Subjects: []string{m.Name, d}})
				}
			}
		}
	}
	return out
}

func modulesList(p, src string) []knowledge.Module {
	if src == "" {
		return nil
	}
	g, _ := knowledge.ParseArchitectureGraph(markdown.Parse(p, []byte(src)))
	if g == nil {
		return nil
	}
	return g.Modules
}

func modules(p, src string) map[string]knowledge.Module {
	out := map[string]knowledge.Module{}
	for _, m := range modulesList(p, src) {
		out[m.Name] = m
	}
	return out
}

func lineOf(s, needle string) int {
	for i, l := range strings.Split(s, "\n") {
		if strings.Contains(l, needle) {
			return i + 1
		}
	}
	return 0
}

var codeSpanRe = regexp.MustCompile("`[^`\n]+`")

// containsAll reports whether text names every subject inside a code span,
// as a whole token: `plan` and `pok/internal/plan/` name plan, but the word
// plan in prose does not.
func containsAll(text string, subjects []string) bool {
	spans := codeSpanRe.FindAllString(text, -1)
	for _, s := range subjects {
		tok := regexp.MustCompile(`(^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(s) + `($|[^A-Za-z0-9_-])`)
		if !slices.ContainsFunc(spans, func(sp string) bool { return tok.MatchString(strings.Trim(sp, "`")) }) {
			return false
		}
	}
	return true
}

func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = "`" + s + "`"
	}
	return strings.Join(q, " and ")
}

func mapsKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Report prints the changes that a record covers, then the findings.
func Report(w io.Writer, cs []Change, fs []cli.Finding) int {
	for _, c := range cs {
		if c.Record != "" {
			fmt.Fprintf(w, "covered  %s: %s (%s)\n", c.File, c.What, path.Base(c.Record))
		}
	}
	return cli.Report(w, "diff", fs)
}

// CheckTask reports source code that changed since the merge base of base
// and HEAD while nothing under progressDir changed: work that no task
// records. A decision record does not cover it.
func CheckTask(root, base, progressDir string) ([]cli.Finding, error) {
	r := repo{root}
	mb, err := r.git("merge-base", base, "HEAD")
	if err != nil {
		return nil, err
	}
	files, err := Files(root, strings.TrimSpace(mb))
	if err != nil {
		return nil, err
	}
	var code []string
	for _, f := range files {
		if strings.HasPrefix(f, progressDir+"/") {
			return nil, nil
		}
		if source.Language(f) != "" && !inSkipDir(f) {
			code = append(code, f)
		}
	}
	if len(code) == 0 {
		return nil, nil
	}
	return []cli.Finding{{File: code[0], Problem: fmt.Sprintf("source code changed without a task (%d files), and nothing in %s/ changed", len(code), progressDir),
		Fix: "do the work through a task: `pok tasks add`, `pok tasks start` and `pok tasks done` record it in " + progressDir + "/"}}, nil
}

// inSkipDir reports whether a path is inside a directory that source skips.
func inSkipDir(p string) bool {
	for _, seg := range strings.Split(path.Dir(p), "/") {
		if source.SkipDirs[seg] {
			return true
		}
	}
	return false
}
