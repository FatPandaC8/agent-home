// Package knowledge implements `pok check knowledge`: it verifies that a
// project's agent-facing knowledge still matches the repository. Documents
// are only trusted as far as these checks can confirm them; when the code
// and a document disagree, the document is what gets fixed.
package knowledge

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/docrules"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
	"github.com/FatPandaC8/agent-home/pok/internal/plan"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
)

// Default locations, matching templates/engineering.
const (
	DefaultKnowledgeDir = "project-knowledge"
	DefaultProgressDir  = "progress"
	EntryPoint          = "AGENTS.md"
	EntryPointMaxLines  = 60
)

// Options locates the knowledge files inside a project.
type Options struct {
	Root         string // project root
	KnowledgeDir string // relative to Root; holds the two graphs
	ProgressDir  string // relative to Root; holds tasks.yaml
}

func (o *Options) defaults() {
	if o.KnowledgeDir == "" {
		o.KnowledgeDir = DefaultKnowledgeDir
	}
	if o.ProgressDir == "" {
		o.ProgressDir = DefaultProgressDir
	}
	o.KnowledgeDir = path.Clean(filepath.ToSlash(o.KnowledgeDir))
	o.ProgressDir = path.Clean(filepath.ToSlash(o.ProgressDir))
}

// Check runs every knowledge check and returns all findings.
func Check(o Options) []cli.Finding {
	o.defaults()
	r := markdown.NewResolver(o.Root)
	var out []cli.Finding

	out = append(out, CheckEntryPoint(r)...)
	out = append(out, CheckFeatureGraph(r, path.Join(o.KnowledgeDir, "feature-graph.md"))...)
	archRel := path.Join(o.KnowledgeDir, "architecture-graph.md")
	out = append(out, CheckArchitectureGraph(r, archRel)...)
	if d, err := r.Load(archRel); err == nil {
		if g, fs := ParseArchitectureGraph(d); len(fs) == 0 {
			out = append(out, CheckCoverage(o.Root, archRel, g)...)
			out = append(out, CheckArchitectureStage(o.Root, g)...)
		}
	}
	tf, pf := progress.Load(o.Root, path.Join(o.ProgressDir, progress.FileName))
	out = append(out, pf...)
	if old := path.Join(o.ProgressDir, "tasks.json"); r.Exists(old) {
		out = append(out, cli.Finding{File: old, Problem: "tasks.json is no longer read",
			Fix: "move its tasks into " + path.Join(o.ProgressDir, progress.FileName) + " and delete it"})
	}
	var tasks map[string]string
	if tf != nil {
		tasks = map[string]string{}
		for _, t := range tf.Tasks {
			tasks[t.ID] = t.Status
		}
	}
	out = append(out, plan.CheckDir(o.Root, o.ProgressDir, tasks)...)
	if tasks != nil {
		out = append(out, plan.CheckArchive(o.Root, o.ProgressDir, tasks)...)
	}

	// The typed documents must exist; their scaffolds are checked below.
	for _, rel := range []string{
		path.Join(o.KnowledgeDir, "overview.md"),
		path.Join(o.KnowledgeDir, "architecture.md"),
		path.Join(o.ProgressDir, "handoff.md"),
	} {
		if !r.Exists(rel) {
			out = append(out, cli.Finding{File: rel, Problem: "missing",
				Fix: "run `pok adopt` or copy it from templates/engineering"})
		}
	}
	out = append(out, docrules.CheckDecisions(r, path.Join(o.KnowledgeDir, "decisions"))...)

	// Every Markdown file in the knowledge set must have working links,
	// sane diagrams and follow the docs rules; adopted knowledge must have no
	// unfilled template markers. Decision records are checked above.
	if d, err := r.Load(EntryPoint); err == nil {
		out = append(out, CheckFillMarkers(d)...)
		out = append(out, docrules.CheckDoc(d)...)
	}
	for _, dir := range []string{o.KnowledgeDir, o.ProgressDir} {
		for _, rel := range markdownFiles(o.Root, dir) {
			d, err := r.Load(rel)
			if err != nil {
				continue
			}
			out = append(out, r.CheckLinks(d)...)
			out = append(out, markdown.CheckFences(d)...)
			if !isDecisionRecord(rel, o.KnowledgeDir) {
				out = append(out, docrules.CheckDoc(d)...)
			}
			if dir == o.KnowledgeDir {
				out = append(out, CheckFillMarkers(d)...)
			}
		}
	}
	return out
}

// isDecisionRecord reports files checked by docrules.CheckDecisions.
func isDecisionRecord(rel, knowledgeDir string) bool {
	return path.Dir(rel) == path.Join(knowledgeDir, "decisions") && path.Base(rel) != docrules.DecisionTemplate
}

// FillMarker starts an HTML comment that marks a template section still to
// be written. It is invisible when rendered, so only a check can catch it.
const FillMarker = "<!-- fill:"

// CheckFillMarkers reports every unfilled template section in d.
func CheckFillMarkers(d *markdown.Doc) []cli.Finding {
	var out []cli.Finding
	for i, l := range d.Lines {
		if strings.Contains(l, FillMarker) {
			out = append(out, cli.Finding{File: d.Path, Line: i + 1,
				Problem: "unfilled template section",
				Fix:     "replace it with facts about this project, then delete the marker"})
		}
	}
	return out
}

func markdownFiles(root, dir string) []string {
	var out []string
	_ = filepath.WalkDir(filepath.Join(root, filepath.FromSlash(dir)), func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !e.IsDir() && strings.HasSuffix(p, ".md") {
			rel, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

// pathExists checks a path or glob from a graph cell relative to root.
func pathExists(root, p string) bool {
	full := filepath.Join(root, filepath.FromSlash(p))
	if strings.ContainsAny(p, "*?[") {
		m, err := filepath.Glob(full)
		return err == nil && len(m) > 0
	}
	_, err := os.Stat(full)
	return err == nil
}

// checkPaths reports every code span in cell that does not exist under root.
func checkPaths(r *markdown.Resolver, file string, line int, owner, cell string) []cli.Finding {
	var out []cli.Finding
	for _, p := range markdown.CodeSpans(cell) {
		clean := path.Clean(p)
		if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
			out = append(out, cli.Finding{File: file, Line: line,
				Problem: owner + ": path `" + p + "` is outside the project",
				Fix:     "use a path relative to the project root"})
			continue
		}
		if !pathExists(r.Root, clean) {
			out = append(out, cli.Finding{File: file, Line: line,
				Problem: owner + ": path `" + p + "` does not exist",
				Fix:     "update the graph to match the code, or remove the row if the feature is gone"})
		}
	}
	return out
}

func loadDoc(r *markdown.Resolver, rel string) (*markdown.Doc, []cli.Finding) {
	d, err := r.Load(rel)
	if err != nil {
		return nil, []cli.Finding{{File: rel, Problem: "missing",
			Fix: "run `pok adopt` or copy it from templates/engineering"}}
	}
	return d, nil
}
