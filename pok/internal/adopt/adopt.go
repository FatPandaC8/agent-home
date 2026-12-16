// Package adopt implements `pok adopt`: it installs the engineering template
// into a project. It never overwrites, never deletes, never brings back a
// project-owned file that the project deleted, and reports every
// decision, so running it twice is safe and its effect is reviewable. It
// records what it installed in LockFile, which `pok adopt update` uses.
package adopt

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// notCopied are template files that describe the template itself.
var notCopied = map[string]bool{"README.md": true}

// executable files keep their execute bit (embed.FS does not preserve modes).
var executable = map[string]bool{"verify": true}

// SkillsDir is where a project keeps its skills, relative to its root:
// the .agents/skills convention every agent discovers, not a root-level
// "skills/" that no agent looks in.
const SkillsDir = ".agents/skills"

// AgentsEnforcementDir is where pok installs the enforcement guide: under
// .agents/, gitignored like the skills, because pok owns and updates it.
const AgentsEnforcementDir = ".agents/enforcement"

// Options controls one adoption.
type Options struct {
	Template  fs.FS  // template root
	Skills    fs.FS  // optional: one subdirectory per skill, installed under SkillsDir
	Workflows fs.FS  // optional: one subdirectory per workflow, installed under SkillsDir too
	Target    string // project directory; must exist
	DryRun    bool
	Force     bool // update only: take the template's version on a conflict
}

// Action is what happened (or would happen) to one template file.
type Action struct {
	Path    string
	Created bool
	Reason  string // why it was skipped
}

// Adopt copies the template into Target and returns one Action per file.
func Adopt(o Options) ([]Action, error) {
	st, err := os.Stat(o.Target)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%s is not a directory: create it first", o.Target)
	}
	lock, err := ReadLock(o.Target)
	if err != nil {
		return nil, err
	}

	var acts []Action
	for _, src := range sources(o) {
		if err := install(o, src.fsys, src.prefix, &acts, src.keep, lock); err != nil {
			return acts, err
		}
	}
	if act, changed, err := syncGitignore(o, lock, acts); err != nil {
		return acts, err
	} else if changed {
		acts = append(acts, act)
	}
	if o.DryRun {
		return acts, nil
	}
	return acts, lock.write(o.Target)
}

// source is one tree that adoption copies from, with the files it keeps.
type source struct {
	fsys   fs.FS
	prefix string
	keep   func(string) bool
}

// sources lists what a project receives: the template, then the skill
// and workflow directories. Top-level files of skills/ and workflows/ stay
// in agent-home.
func sources(o Options) []source {
	dirsOnly := func(p string) bool { return strings.Contains(p, "/") }
	out := []source{{o.Template, "", func(p string) bool { return !notCopied[p] }}}
	if o.Skills != nil {
		out = append(out, source{o.Skills, SkillsDir, dirsOnly})
	}
	if o.Workflows != nil {
		// Workflows use the skill format, so agents load them the same way.
		out = append(out, source{o.Workflows, SkillsDir, dirsOnly})
	}
	return out
}

// install copies every file of src accepted by keep to Target/prefix,
// appending one Action per file and recording each created file in lock.
func install(o Options, src fs.FS, prefix string, acts *[]Action, keep func(string) bool, lock Lock) error {
	return fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !keep(p) {
			return err
		}
		rel := path.Join(prefix, p)
		dst := filepath.Join(o.Target, filepath.FromSlash(rel))
		if _, err := os.Lstat(dst); err == nil {
			*acts = append(*acts, Action{Path: rel, Reason: "exists"})
			return nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if deletedHere(lock, rel) {
			*acts = append(*acts, Action{Path: rel, Reason: keptDeleted})
			return nil
		}
		*acts = append(*acts, Action{Path: rel, Created: true})
		if o.DryRun {
			return nil
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		lock[rel] = digest(rel, b)
		mode := os.FileMode(0o644)
		if executable[rel] {
			mode = 0o755
		}
		// O_EXCL: never clobber a file that appeared since the check above.
		f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			return err
		}
		if _, err := f.Write(b); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	})
}

// Report prints the actions and the next steps.
func Report(w io.Writer, o Options, acts []Action) {
	verb := "created"
	if o.DryRun {
		verb = "would create"
	}
	created, updated, skipped := 0, 0, 0
	for _, a := range acts {
		if a.Created {
			created++
			fmt.Fprintf(w, "%-13s %s\n", verb, a.Path)
		} else if strings.HasPrefix(a.Reason, Updated) {
			updated++
			v := "updated"
			if o.DryRun {
				v = "would update"
			}
			fmt.Fprintf(w, "%-13s %s\n", v, a.Path)
		} else if a.Reason == keptDeleted {
			skipped++
			_, detail, _ := strings.Cut(a.Reason, ": ")
			fmt.Fprintf(w, "%-13s %s (%s)\n", "skipped", a.Path, detail)
		} else {
			skipped++
			fmt.Fprintf(w, "%-13s %s (%s: merge by hand if needed)\n", "skipped", a.Path, a.Reason)
		}
	}

	if o.DryRun {
		fmt.Fprintf(w, "adopt: %d would be created, %d would be updated, %d skipped (dry run, nothing written)\n", created, updated, skipped)
		return
	}
	fmt.Fprintf(w, "adopt: %d created, %d updated, %d skipped\n", created, updated, skipped)
	fmt.Fprint(w, `next:
  1. ./verify             its failures are the adoption checklist
  2. fill project-knowledge/ and AGENTS.md until "knowledge" passes
  3. write each verify stage for this project (.agents/enforcement/README.md); pok scan lists the tools it found
  4. ./verify passes → commit
`)
}
