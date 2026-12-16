package knowledge

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/source"
)

// CheckCoverage reports source files that no module of the architecture
// graph covers, one finding per directory. Without it, new code can sit
// outside every boundary. Test files are not required to belong to a
// module. A graph with no modules is reported elsewhere.
func CheckCoverage(root, graphRel string, g *Graph) []cli.Finding {
	if g == nil || len(g.Modules) == 0 {
		return nil
	}
	var paths []string
	for _, m := range g.Modules {
		paths = append(paths, m.Paths...)
	}
	byDir := map[string][]string{}
	for _, f := range source.Files(root) {
		if !covered(f, paths) {
			byDir[path.Dir(f)] = append(byDir[path.Dir(f)], f)
		}
	}
	var out []cli.Finding
	for _, dir := range slices.Sorted(maps.Keys(byDir)) {
		files := byDir[dir]
		out = append(out, cli.Finding{File: graphRel,
			Problem: fmt.Sprintf("%s/ has %d source file(s) in no module, such as %s", dir, len(files), path.Base(files[0])),
			Fix:     "add the path to a module's Path, or add a module row for it"})
	}
	return out
}

// covered reports whether file is inside one of the module paths: equal to
// a file path, under a directory path, or matched by a glob, directly or
// through one of its directories.
func covered(file string, paths []string) bool {
	for _, p := range paths {
		clean := path.Clean(p)
		if file == clean || strings.HasPrefix(file, clean+"/") || clean == "." {
			return true
		}
		for f := file; f != "."; f = path.Dir(f) {
			if ok, _ := path.Match(clean, f); ok {
				return true
			}
		}
	}
	return false
}

var (
	archStageRe = regexp.MustCompile(`^stage_architecture\(\)\s*\{`)
	skipLineRe  = regexp.MustCompile(`^\s*skip(\s|$)`)
)

// CheckArchitectureStage fails a gate that skips the architecture stage
// while the graph declares boundaries: two or more modules. The graph is
// then a claim that nothing checks.
func CheckArchitectureStage(root string, g *Graph) []cli.Finding {
	if g == nil || len(g.Modules) < 2 {
		return nil
	}
	b, err := os.ReadFile(filepath.Join(root, "verify"))
	if err != nil {
		return nil // a project without the gate has bigger problems, reported by the gate itself
	}
	in := false
	for i, l := range strings.Split(string(b), "\n") {
		switch {
		case archStageRe.MatchString(l):
			in = true
		case in && strings.HasPrefix(l, "}"):
			return nil
		case in && skipLineRe.MatchString(l):
			return []cli.Finding{{File: "verify", Line: i + 1,
				Problem: fmt.Sprintf("the architecture stage is skipped, but the architecture graph declares %d modules", len(g.Modules)),
				Fix:     "configure an import-boundary tool that enforces the graph (.agents/enforcement/README.md#architecture)"}}
		}
	}
	return nil
}
