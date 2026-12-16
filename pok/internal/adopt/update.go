package adopt

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// EngineMarker separates a verify script's project stages (above) from the
// shared engine (below).
const EngineMarker = "# ===== engine"

// shared are the template paths that agent-home owns. pok adopt update
// replaces them; a project should not edit them. A path ending in / covers
// everything below it.
var shared = []string{
	SkillsDir + "/",
	AgentsEnforcementDir + "/",
	"progress/README.md",
	"progress/plans/README.md",
	"project-knowledge/decisions/0000-template.md",
	"workflows/README.md",
}

// Shared reports whether rel, a project path, is owned by agent-home.
func Shared(rel string) bool {
	for _, s := range shared {
		if rel == s || strings.HasSuffix(s, "/") && strings.HasPrefix(rel, s) {
			return true
		}
	}
	return false
}

// owned reports whether agent-home owns rel: a shared file, or verify for
// its engine. The project owns every other template file.
func owned(rel string) bool { return rel == "verify" || Shared(rel) }

// deletedHere reports whether rel, a template path missing from the project,
// was deleted by the project: pok installed it, and the project owns it. A
// missing file that agent-home owns is restored instead, because a fresh
// clone lacks the gitignored .agents/ copies.
func deletedHere(lock Lock, rel string) bool {
	_, tracked := lock[rel]
	return tracked && !owned(rel)
}

// keptDeleted is the Reason for a file that stays deleted.
const keptDeleted = Kept + ": deleted here; to restore it, remove its line from " + LockFile + " and run pok adopt"

// Update outcomes, as Action.Reason values. A reason may continue with
// ": " and a detail.
const (
	Updated   = "updated"
	Unchanged = "unchanged"
	Kept      = "kept"
	Deleted   = "deleted"
	Conflict  = "conflict"
	Merge     = "merge by hand"
)

// Update brings an adopted project to the latest template, using LockFile
// to tell a local edit from an old template version:
//   - a file untouched since pok installed it takes the template's version;
//   - a shared file or verify engine edited here is a conflict: it is kept,
//     and replaced only with Force;
//   - a project-owned file edited here is never overwritten; when the
//     template changed too, it is reported once as Merge;
//   - a file the template no longer has is deleted if untouched, and is a
//     conflict if edited (Force deletes it);
//   - a missing template file is created, unless the project owns it and
//     deleted it after pok installed it.
//
// verify keeps its stages above EngineMarker. Files that pok did not
// install are never read or written.
func Update(o Options) ([]Action, error) {
	st, err := os.Stat(o.Target)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%s is not a directory: create it first", o.Target)
	}
	lock, err := ReadLock(o.Target)
	if err != nil {
		return nil, err
	}
	inTemplate := map[string]bool{}
	var acts []Action
	for _, src := range sources(o) {
		err := fs.WalkDir(src.fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !src.keep(p) {
				return err
			}
			rel := path.Join(src.prefix, p)
			inTemplate[rel] = true
			want, err := fs.ReadFile(src.fsys, p)
			if err != nil {
				return err
			}
			a, err := updateFile(o, lock, rel, want)
			if err == nil {
				acts = append(acts, a)
			}
			return err
		})
		if err != nil {
			return acts, err
		}
	}
	removed, err := removeStale(o, lock, inTemplate)
	acts = append(acts, removed...)
	if err != nil {
		return acts, err
	}
	// The lock now names exactly what pok has installed, so the managed
	// .gitignore block follows deletions as well as additions.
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

func updateFile(o Options, lock Lock, rel string, want []byte) (Action, error) {
	dst := filepath.Join(o.Target, filepath.FromSlash(rel))
	tpl := digest(rel, want)
	have, err := os.ReadFile(dst)
	if errors.Is(err, fs.ErrNotExist) {
		if deletedHere(lock, rel) {
			return Action{Path: rel, Reason: keptDeleted}, nil
		}
		lock[rel] = tpl
		return Action{Path: rel, Created: true}, write(o, dst, rel, want)
	} else if err != nil {
		return Action{}, err
	}
	if rel == "verify" {
		next, ok := withEngine(have, want)
		if !ok {
			return Action{Path: rel, Reason: Kept + ": no engine marker, so the engine cannot be replaced"}, nil
		}
		want = next
	}
	cur := digest(rel, have)
	if cur == tpl {
		lock[rel] = tpl
		return Action{Path: rel, Reason: Unchanged}, nil
	}
	base, tracked := lock[rel]
	switch {
	case tracked && cur == base:
		lock[rel] = tpl
		return Action{Path: rel, Reason: Updated}, write(o, dst, rel, want)
	case owned(rel) && o.Force:
		lock[rel] = tpl
		return Action{Path: rel, Reason: Updated + ": --force replaced the local edit"}, write(o, dst, rel, want)
	case owned(rel):
		// The lock keeps the old hash, so the conflict is reported until resolved.
		return Action{Path: rel, Reason: Conflict + ": agent-home owns this file but it was edited here"}, nil
	case tracked && base != tpl:
		lock[rel] = tpl // report once
		return Action{Path: rel, Reason: Merge + ": edited here and changed in the template; compare with agent-home"}, nil
	}
	return Action{Path: rel, Reason: Kept}, nil
}

// removeStale deletes files that pok installed, that the template no longer
// has, and that nobody edited since.
func removeStale(o Options, lock Lock, inTemplate map[string]bool) ([]Action, error) {
	var stale []string
	for rel := range lock {
		if !inTemplate[rel] {
			stale = append(stale, rel)
		}
	}
	sort.Strings(stale)
	var acts []Action
	for _, rel := range stale {
		dst := filepath.Join(o.Target, filepath.FromSlash(rel))
		have, err := os.ReadFile(dst)
		if errors.Is(err, fs.ErrNotExist) {
			delete(lock, rel)
			continue
		} else if err != nil {
			return acts, err
		}
		if digest(rel, have) != lock[rel] && !o.Force {
			acts = append(acts, Action{Path: rel, Reason: Conflict + ": removed from the template but edited here"})
			continue
		}
		delete(lock, rel)
		acts = append(acts, Action{Path: rel, Reason: Deleted})
		if o.DryRun {
			continue
		}
		if err := os.Remove(dst); err != nil {
			return acts, err
		}
		// Remove directories the deletion left empty; os.Remove fails on the first non-empty one.
		for d := filepath.Dir(dst); d != filepath.Clean(o.Target) && os.Remove(d) == nil; d = filepath.Dir(d) {
		}
	}
	return acts, nil
}

// Conflicts counts the conflicts in acts.
func Conflicts(acts []Action) int {
	n := 0
	for _, a := range acts {
		if strings.HasPrefix(a.Reason, Conflict) {
			n++
		}
	}
	return n
}

// withEngine returns the project's verify with the template's engine.
func withEngine(project, template []byte) ([]byte, bool) {
	pi := bytes.Index(project, []byte(EngineMarker))
	ti := bytes.Index(template, []byte(EngineMarker))
	if pi < 0 || ti < 0 {
		return nil, false
	}
	return append(append([]byte{}, project[:pi]...), template[ti:]...), true
}

func write(o Options, dst, rel string, b []byte) error {
	if o.DryRun {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if executable[rel] {
		mode = 0o755
	}
	if err := os.WriteFile(dst, b, mode); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}

// ReportUpdate prints what changed, every conflict and what to do next.
func ReportUpdate(w io.Writer, o Options, acts []Action) {
	counts := map[string]int{}
	for _, a := range acts {
		verb := a.Reason
		if a.Created {
			verb = "created"
		}
		key, detail, _ := strings.Cut(verb, ": ")
		counts[key]++
		if o.DryRun && (key == "created" || key == Updated || key == Deleted) {
			key = "would " + strings.TrimSuffix(key, "d")
		}
		if key == Unchanged || verb == Kept {
			continue
		}
		if detail != "" {
			detail = " (" + detail + ")"
		}
		fmt.Fprintf(w, "%-13s %s%s\n", key, a.Path, detail)
	}
	fmt.Fprintf(w, "update: %d updated, %d created, %d deleted, %d conflicts, %d to merge by hand, %d unchanged",
		counts[Updated], counts["created"], counts[Deleted], counts[Conflict], counts[Merge], counts[Unchanged])
	if o.DryRun {
		fmt.Fprint(w, " (dry run, nothing written)")
	}
	fmt.Fprintln(w)
	if counts[Conflict] > 0 {
		fmt.Fprintln(w, "next          for each conflict, move your change into a file of your own, then run `pok adopt update --force`")
	}
	if !o.DryRun && counts[Updated]+counts["created"]+counts[Deleted] > 0 {
		fmt.Fprintln(w, "next          review the changes with `git diff`, then run ./verify")
	}
}
