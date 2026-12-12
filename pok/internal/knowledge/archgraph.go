package knowledge

import (
	"sort"
	"strconv"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// Architecture graph tables.
var (
	moduleCols = []string{"Module", "Path", "Layer", "May depend on"}
	layerCols  = []string{"Layer", "Level"}
)

// Module is one row of the architecture graph.
type Module struct {
	Name  string
	Paths []string
	Layer string
	Deps  []string
	Line  int
}

// Graph is the parsed architecture graph.
type Graph struct {
	Modules []Module
	Levels  map[string]int // layer → level; nil when no layer table exists
}

// ParseArchitectureGraph reads the module and layer tables. It returns
// findings for structural problems it cannot recover from.
func ParseArchitectureGraph(d *markdown.Doc) (*Graph, []cli.Finding) {
	t := d.FindTable(moduleCols...)
	if t == nil {
		return nil, []cli.Finding{{File: d.Path, Problem: "no table with columns Module | Path | Layer | May depend on",
			Fix: "add the module table (see templates/engineering/project-knowledge/architecture-graph.md)"}}
	}
	if len(t.Rows) == 0 {
		return nil, []cli.Finding{{File: d.Path, Line: t.Line, Problem: "module table is empty",
			Fix: "add one row per module or top-level component"}}
	}
	g := &Graph{}
	mc, pc, lc, dc := t.Col("Module"), t.Col("Path"), t.Col("Layer"), t.Col("May depend on")
	for _, row := range t.Rows {
		g.Modules = append(g.Modules, Module{
			Name:  unquote(row.Cell(mc)),
			Paths: markdown.CodeSpans(row.Cell(pc)),
			Layer: unquote(row.Cell(lc)),
			Deps:  splitDeps(row.Cell(dc)),
			Line:  row.Line,
		})
	}

	var out []cli.Finding
	if lt := d.FindTable(layerCols...); lt != nil && !lt.Has("Module") && len(lt.Rows) > 0 {
		g.Levels = map[string]int{}
		for _, row := range lt.Rows {
			name := unquote(row.Cell(lt.Col("Layer")))
			lvl, err := strconv.Atoi(strings.TrimSpace(row.Cell(lt.Col("Level"))))
			if err != nil {
				out = append(out, cli.Finding{File: d.Path, Line: row.Line,
					Problem: "layer " + name + " has a non-numeric level",
					Fix:     "use an integer; 0 is the most foundational layer"})
				continue
			}
			g.Levels[name] = lvl
		}
	}
	return g, out
}

// CheckArchitectureGraph validates the architecture graph: module paths
// exist, dependencies name declared modules, there are no cycles, and when a
// layer table exists, no module depends on a higher layer.
func CheckArchitectureGraph(r *markdown.Resolver, rel string) []cli.Finding {
	d, out := loadDoc(r, rel)
	if d == nil {
		return out
	}
	g, out := ParseArchitectureGraph(d)
	if g == nil {
		return out
	}

	byName := map[string]*Module{}
	for i := range g.Modules {
		m := &g.Modules[i]
		owner := "module " + m.Name
		switch {
		case m.Name == "":
			out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: "row without a module name", Fix: "name the module"})
			continue
		case byName[m.Name] != nil:
			out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: owner + " is listed twice", Fix: "merge the rows"})
			continue
		}
		byName[m.Name] = m
		if len(m.Paths) == 0 {
			out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: owner + " lists no path", Fix: "add the module's `path`"})
		}
		for _, p := range m.Paths {
			out = append(out, checkPaths(r, rel, m.Line, owner, "`"+p+"`")...)
		}
		if m.Layer == "" {
			out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: owner + " has no layer", Fix: "assign it a layer"})
		} else if g.Levels != nil {
			if _, ok := g.Levels[m.Layer]; !ok {
				out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: owner + ": layer " + m.Layer + " is not in the layer table",
					Fix: "add the layer to the Layer | Level table or fix the name"})
			}
		}
	}

	for i := range g.Modules {
		m := &g.Modules[i]
		if byName[m.Name] != m {
			continue // unnamed or duplicate row, already reported
		}
		for _, dep := range m.Deps {
			target := byName[dep]
			switch {
			case dep == m.Name:
				out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: "module " + m.Name + " depends on itself", Fix: "remove the self-dependency"})
			case target == nil:
				out = append(out, cli.Finding{File: rel, Line: m.Line, Problem: "module " + m.Name + " depends on undeclared module " + dep,
					Fix: "declare " + dep + " as a module or fix the name"})
			case g.Levels != nil:
				from, ok1 := g.Levels[m.Layer]
				to, ok2 := g.Levels[target.Layer]
				if ok1 && ok2 && to > from {
					out = append(out, cli.Finding{File: rel, Line: m.Line,
						Problem: "module " + m.Name + " (" + m.Layer + ") depends on " + dep + " (" + target.Layer + "), a higher layer",
						Fix:     "invert the dependency (interface in the lower layer) or move the module"})
				}
			}
		}
	}

	for _, c := range cycles(g.Modules, byName) {
		out = append(out, cli.Finding{File: rel, Line: byName[c[0]].Line,
			Problem: "dependency cycle " + strings.Join(c, " → "),
			Fix:     "break the cycle by extracting the shared part or inverting one edge"})
	}
	return out
}

// cycles returns each elementary cycle once, rotated to start at its
// alphabetically smallest module.
func cycles(mods []Module, byName map[string]*Module) [][]string {
	const (
		white = iota
		grey
		black
	)
	color := map[string]int{}
	var stack []string
	seen := map[string]bool{}
	var out [][]string

	var visit func(n string)
	visit = func(n string) {
		color[n] = grey
		stack = append(stack, n)
		for _, dep := range byName[n].Deps {
			if byName[dep] == nil || dep == n {
				continue
			}
			switch color[dep] {
			case white:
				visit(dep)
			case grey:
				i := len(stack) - 1
				for stack[i] != dep {
					i--
				}
				c := canonical(stack[i:])
				key := strings.Join(c, "\x00")
				if !seen[key] {
					seen[key] = true
					out = append(out, append(c, c[0]))
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[n] = black
	}

	names := make([]string, 0, len(byName))
	for n := range byName {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if color[n] == white {
			visit(n)
		}
	}
	return out
}

func canonical(c []string) []string {
	min := 0
	for i := range c {
		if c[i] < c[min] {
			min = i
		}
	}
	return append(append([]string{}, c[min:]...), c[:min]...)
}

func splitDeps(cell string) []string {
	var out []string
	for _, p := range strings.Split(cell, ",") {
		p = unquote(p)
		switch strings.ToLower(p) {
		case "", "-", "—", "none":
			continue
		}
		out = append(out, p)
	}
	return out
}

func unquote(s string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(s), "`"))
}
