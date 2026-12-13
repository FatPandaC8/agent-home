package plan

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
)

// ArchivedDir is where archived plans live under progressDir.
func ArchivedDir(progressDir string) string {
	return path.Join(progressDir, progress.ArchiveDir, Dir)
}

// Archive moves every done task from tasks.yaml to the end of the archived
// list, and its plan, if any, to the archived plans. A done task whose plan
// is not completed stops the whole move, so nothing changes. It returns
// the ids it moved.
func Archive(root, progressDir string) ([]string, []cli.Finding) {
	f, fs := progress.Load(root, path.Join(progressDir, progress.FileName))
	if len(fs) > 0 {
		return nil, fs
	}
	arch, fs := progress.LoadArchive(root, progressDir)
	if len(fs) > 0 {
		return nil, fs
	}
	done := f.TakeDone()
	var plans []*Plan
	var out []cli.Finding
	for _, t := range done {
		rel := path.Join(progressDir, Dir, t.ID+".yaml")
		if _, err := os.Stat(filepath.Join(root, rel)); errors.Is(err, os.ErrNotExist) {
			continue
		}
		p, pf := Load(root, rel)
		if len(pf) > 0 {
			out = append(out, pf...)
			continue
		}
		if d := p.Derive(); d != PlanCompleted {
			out = append(out, cli.Finding{File: rel, Problem: "task " + t.ID + " is done but its plan is " + d,
				Fix: "complete the plan, or set the task back to in-progress"})
			continue
		}
		plans = append(plans, p)
	}
	if len(out) > 0 {
		return nil, out
	}
	for _, p := range plans {
		old := p.path
		p.path = path.Join(ArchivedDir(progressDir), path.Base(old))
		if err := os.MkdirAll(filepath.Join(root, ArchivedDir(progressDir)), 0o755); err != nil {
			return nil, []cli.Finding{{File: p.path, Problem: err.Error()}}
		}
		if err := p.Save(root); err != nil {
			return nil, []cli.Finding{{File: p.path, Problem: err.Error()}}
		}
		if err := os.Remove(filepath.Join(root, old)); err != nil {
			return nil, []cli.Finding{{File: old, Problem: err.Error()}}
		}
	}
	arch.Tasks = append(arch.Tasks, done...)
	for _, file := range []*progress.File{arch, f} {
		if err := file.Save(root); err != nil {
			return nil, []cli.Finding{{File: file.Path(), Problem: err.Error()}}
		}
	}
	var ids []string
	for _, t := range done {
		ids = append(ids, t.ID)
	}
	return ids, nil
}

// CheckArchive checks the archived tasks and plans: each archived task is
// done, its id is not also active, and each archived plan is valid,
// completed and belongs to an archived task. active holds the ids in
// tasks.yaml.
func CheckArchive(root, progressDir string, active map[string]string) []cli.Finding {
	arch, out := progress.LoadArchive(root, progressDir)
	if arch == nil {
		return out
	}
	archived := map[string]bool{}
	for _, t := range arch.Tasks {
		archived[t.ID] = true
		if _, ok := active[t.ID]; ok {
			out = append(out, cli.Finding{File: arch.Path(), Problem: "task " + t.ID + " is both active and archived",
				Fix: "keep one; never reuse an archived id"})
		}
	}
	matches, _ := filepath.Glob(filepath.Join(root, ArchivedDir(progressDir), "*.yaml"))
	for _, m := range matches {
		rel, _ := filepath.Rel(root, m)
		rel = filepath.ToSlash(rel)
		p, fs := Load(root, rel)
		if len(fs) > 0 {
			out = append(out, fs...)
			continue
		}
		out = append(out, Check(p)...)
		switch {
		case p.Task != strings.TrimSuffix(path.Base(rel), ".yaml"):
			out = append(out, cli.Finding{File: rel, Problem: fmt.Sprintf("plan for task %q is in %s", p.Task, path.Base(rel)),
				Fix: "name the file <task>.yaml"})
		case !archived[p.Task]:
			out = append(out, cli.Finding{File: rel, Problem: "archived plan for task " + p.Task + ", which is not archived",
				Fix: "run `pok tasks archive`, or move the plan back to " + path.Join(progressDir, Dir)})
		case p.Derive() != PlanCompleted:
			out = append(out, cli.Finding{File: rel, Problem: "archived plan is " + p.Derive(),
				Fix: "move it back to " + path.Join(progressDir, Dir) + " and finish it"})
		}
	}
	return out
}
