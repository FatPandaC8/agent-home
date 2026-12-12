package docrules

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// DecisionTemplate is the copyable scaffold kept in every decisions folder.
const DecisionTemplate = "0000-template.md"

// DecisionSections are a decision record's required sections, in order.
// Reasons is separate from Decision so a record cannot state a choice
// without justifying it, and Options considered shows what was rejected.
var DecisionSections = []string{"Context", "Options considered", "Decision", "Reasons", "Consequences", "Enforced by"}

var (
	decisionFileRe = regexp.MustCompile(`^(\d{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)
	statusRe       = regexp.MustCompile(`^(proposed|accepted|rejected|superseded by \d{4})$`)
	dateRe         = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// CheckDecisions validates every record in dir (relative to r.Root) and
// requires at least one: decisions that shaped the project must be written
// down with their reasons.
func CheckDecisions(r *markdown.Resolver, dir string) []cli.Finding {
	entries, err := os.ReadDir(filepath.Join(r.Root, filepath.FromSlash(dir)))
	if err != nil {
		return []cli.Finding{{File: dir, Problem: "missing decisions folder",
			Fix: "create it with " + DecisionTemplate + " (pok adopt does this)"}}
	}
	var out []cli.Finding
	seen := map[string]string{}
	records := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || name == DecisionTemplate || !strings.HasSuffix(name, ".md") {
			continue
		}
		rel := path.Join(dir, name)
		m := decisionFileRe.FindStringSubmatch(name)
		if m == nil {
			out = append(out, cli.Finding{File: rel, Problem: "decision file name is not NNNN-kebab-title.md",
				Fix: "rename it with the next free four-digit number"})
			continue
		}
		records++
		if prev, dup := seen[m[1]]; dup {
			out = append(out, cli.Finding{File: rel, Problem: "decision number " + m[1] + " is also used by " + prev,
				Fix: "give each decision its own number; never reuse one"})
		}
		seen[m[1]] = name
		d, err := r.Load(rel)
		if err != nil {
			continue
		}
		out = append(out, CheckDecision(d, m[1])...)
	}
	if records == 0 {
		out = append(out, cli.Finding{File: dir, Problem: "no decision records",
			Fix: "record each decision that shaped the project, with its reasons, by copying " + DecisionTemplate})
	}
	return out
}

// CheckDecision validates one record numbered num.
func CheckDecision(d *markdown.Doc, num string) []cli.Finding {
	var out []cli.Finding
	add := func(line int, problem, fix string) {
		out = append(out, cli.Finding{File: d.Path, Line: line, Problem: problem, Fix: fix})
	}
	out = append(out, CheckDoc(d)...)
	if len(d.Headings) > 0 && d.Headings[0].Level == 1 && !strings.HasPrefix(d.Headings[0].Text, num+": ") {
		add(d.Headings[0].Line, "title does not start with \""+num+": \"", "title it \""+num+": <decision in a few words>\"")
	}
	fields := map[string]*regexp.Regexp{"Status": statusRe, "Date": dateRe}
	for _, f := range []string{"Status", "Date"} {
		prefix := "- **" + f + ":**"
		line, val := 0, ""
		for i, l := range d.Lines {
			if strings.HasPrefix(l, prefix) {
				line, val = i+1, strings.TrimSpace(strings.TrimPrefix(l, prefix))
				break
			}
		}
		switch {
		case line == 0:
			add(0, "no "+f+" field", "add \""+prefix+" …\" under the title")
		case !fields[f].MatchString(val):
			want := map[string]string{"Status": "proposed, accepted, rejected or superseded by NNNN", "Date": "YYYY-MM-DD"}[f]
			add(line, f+" is \""+val+"\"", "use "+want)
		}
	}
	out = append(out, CheckSections(d, DecisionSections)...)
	out = append(out, emptySections(d)...)
	return out
}

// emptySections reports required decision sections with no content.
func emptySections(d *markdown.Doc) []cli.Finding {
	var out []cli.Finding
	for i, h := range d.Headings {
		if h.Level != 2 || !isDecisionSection(h.Text) {
			continue
		}
		end := len(d.Lines)
		if i+1 < len(d.Headings) {
			end = d.Headings[i+1].Line - 1
		}
		empty := true
		for _, l := range d.Lines[h.Line:end] {
			if t := strings.TrimSpace(l); t != "" && !strings.HasPrefix(t, "<!--") {
				empty = false
				break
			}
		}
		if empty {
			out = append(out, cli.Finding{File: d.Path, Line: h.Line, Problem: "section ## " + h.Text + " is empty",
				Fix: "write it; a decision without " + strings.ToLower(h.Text) + " cannot be reviewed or revisited"})
		}
	}
	return out
}

func isDecisionSection(s string) bool {
	for _, x := range DecisionSections {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
