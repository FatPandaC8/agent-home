package knowledge

import (
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// Feature graph table columns. Docs is optional.
var featureCols = []string{"Feature", "Code", "Tests"}

// untestedPrefix marks a deliberate, explained absence of tests. It keeps the
// exception visible and greppable instead of silently empty.
const untestedPrefix = "untested:"

// CheckFeatureGraph validates the feature table: each feature names existing
// code, has existing tests (or an explicit "untested: reason"), and every
// referenced path exists.
func CheckFeatureGraph(r *markdown.Resolver, rel string) []cli.Finding {
	d, out := loadDoc(r, rel)
	if d == nil {
		return out
	}
	t := d.FindTable(featureCols...)
	if t == nil {
		return []cli.Finding{{File: rel, Problem: "no table with columns Feature | Code | Tests | Docs",
			Fix: "add the feature table (see templates/engineering/project-knowledge/feature-graph.md)"}}
	}
	if len(t.Rows) == 0 {
		return []cli.Finding{{File: rel, Line: t.Line, Problem: "feature table is empty",
			Fix: "add one row per user-visible feature, with its code and tests"}}
	}

	fc, cc, tc, dc := t.Col("Feature"), t.Col("Code"), t.Col("Tests"), t.Col("Docs")
	seen := map[string]bool{}
	for _, row := range t.Rows {
		name := strings.TrimSpace(row.Cell(fc))
		owner := "feature " + name
		switch {
		case name == "":
			out = append(out, cli.Finding{File: rel, Line: row.Line, Problem: "row without a feature name", Fix: "name the feature"})
			owner = "unnamed feature"
		case seen[name]:
			out = append(out, cli.Finding{File: rel, Line: row.Line, Problem: owner + " is listed twice", Fix: "merge the rows"})
		}
		seen[name] = true

		code := row.Cell(cc)
		if len(markdown.CodeSpans(code)) == 0 {
			out = append(out, cli.Finding{File: rel, Line: row.Line, Problem: owner + " lists no code paths",
				Fix: "add the `path` of the code that implements it"})
		}
		out = append(out, checkPaths(r, rel, row.Line, owner, code)...)

		tests := row.Cell(tc)
		untested := strings.HasPrefix(strings.ToLower(strings.TrimSpace(tests)), untestedPrefix)
		if untested && strings.TrimSpace(strings.TrimSpace(tests)[len(untestedPrefix):]) == "" {
			out = append(out, cli.Finding{File: rel, Line: row.Line, Problem: owner + " is marked untested without a reason",
				Fix: "write `untested: <why>` or add tests"})
		}
		if !untested && len(markdown.CodeSpans(tests)) == 0 {
			out = append(out, cli.Finding{File: rel, Line: row.Line, Problem: owner + " has no tests",
				Fix: "add the `path` of its tests, or `untested: <why>` if tests are impossible"})
		}
		if !untested {
			out = append(out, checkPaths(r, rel, row.Line, owner, tests)...)
		}
		if dc >= 0 {
			out = append(out, checkPaths(r, rel, row.Line, owner, row.Cell(dc))...)
		}
	}
	return out
}
