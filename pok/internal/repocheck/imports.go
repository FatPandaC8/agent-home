package repocheck

import (
	"bufio"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/knowledge"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// CheckImports is agent-home's own `architecture` enforcement: every import
// between agent-home's Go packages must be allowed by the "May depend on"
// column of the architecture graph at graphRel. Test files are exempt, since
// tests may wire packages together.
func CheckImports(root, graphRel string) []cli.Finding {
	modPath := goModulePath(root)
	if modPath == "" {
		return []cli.Finding{{File: "go.mod", Problem: "no module line", Fix: "restore go.mod"}}
	}
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(graphRel)))
	if err != nil {
		return nil // reported by the knowledge check
	}
	g, fs := knowledge.ParseArchitectureGraph(markdown.Parse(graphRel, b))
	if g == nil {
		return fs
	}

	// Map each Go package directory to the module that owns it.
	owner := map[string]knowledge.Module{}
	for _, m := range g.Modules {
		for _, p := range m.Paths {
			p = path.Clean(strings.TrimSuffix(p, "/"))
			dir := p
			if strings.HasSuffix(p, ".go") {
				dir = path.Dir(p)
			}
			if hasGoFiles(root, dir) {
				owner[dir] = m
			}
		}
	}

	var out []cli.Finding
	dirs := goPackageDirs(root)
	for _, dir := range dirs {
		m, ok := owner[dir]
		if !ok {
			out = append(out, cli.Finding{File: graphRel, Problem: "Go package " + dir + " is not in the architecture graph",
				Fix: "add a module row whose Path is `" + dir + "/`"})
			continue
		}
		allowed := map[string]bool{m.Name: true}
		for _, d := range m.Deps {
			allowed[d] = true
		}
		for _, imp := range packageImports(root, dir) {
			if imp.path != modPath && !strings.HasPrefix(imp.path, modPath+"/") {
				continue
			}
			target := strings.TrimPrefix(strings.TrimPrefix(imp.path, modPath), "/")
			if target == "" {
				target = "."
			}
			tm, ok := owner[target]
			if !ok {
				continue // reported above as a package missing from the graph
			}
			if !allowed[tm.Name] {
				out = append(out, cli.Finding{File: imp.file, Line: imp.line,
					Problem: "module " + m.Name + " imports " + tm.Name + ", which its May depend on column does not allow",
					Fix:     "remove the import, or add " + tm.Name + " to " + m.Name + "'s row in " + graphRel + " if the design changed"})
			}
		}
	}
	return out
}

type goImport struct {
	path string
	file string
	line int
}

func goModulePath(root string) string {
	f, err := os.Open(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "module "); ok {
			return strings.TrimSpace(rest)
		}
	}
	return ""
}

func hasGoFiles(root, dir string) bool {
	entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") && !strings.HasSuffix(e.Name(), "_test.go") {
			return true
		}
	}
	return false
}

// goPackageDirs lists directories with non-test Go files, skipping testdata
// and hidden directories as the go tool does.
func goPackageDirs(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, e os.DirEntry, err error) error {
		if err != nil || !e.IsDir() {
			return nil
		}
		n := e.Name()
		if p != root && (n == "testdata" || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || skipDirs[n]) {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if hasGoFiles(root, rel) {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func packageImports(root, dir string) []goImport {
	var out []goImport
	entries, _ := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		rel := path.Join(dir, name)
		f, err := parser.ParseFile(fset, filepath.Join(root, filepath.FromSlash(rel)), nil, parser.ImportsOnly)
		if err != nil {
			continue // the types stage reports syntax errors
		}
		for _, s := range f.Imports {
			p, _ := strconv.Unquote(s.Path.Value)
			out = append(out, goImport{path: p, file: rel, line: fset.Position(s.Pos()).Line})
		}
	}
	return out
}
