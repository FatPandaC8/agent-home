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
	"enforcement/",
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

// Update outcomes, as Action.Reason values.
const (
	Updated   = "updated"
	Unchanged = "unchanged"
	Kept      = "kept"
)

// Update brings an adopted project to the latest template. Shared files
// are replaced; verify gets the latest engine below EngineMarker and keeps
// its stages; other template files are created when missing and never
// overwritten. Files outside the template are never read or written.
func Update(o Options) ([]Action, error) {
	st, err := os.Stat(o.Target)
	if err != nil || !st.IsDir() {
		return nil, fmt.Errorf("%s is not a directory: create it first", o.Target)
	}
	has := func(rel string) bool {
		_, err := os.Lstat(filepath.Join(o.Target, filepath.FromSlash(rel)))
		return err == nil
	}
	var acts []Action
	for _, src := range sources(o, wantedAdapters(o.Languages), has) {
		err := fs.WalkDir(src.fsys, ".", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !src.keep(p) {
				return err
			}
			rel := path.Join(src.prefix, p)
			want, err := fs.ReadFile(src.fsys, p)
			if err != nil {
				return err
			}
			a, err := updateFile(o, rel, want)
			if err == nil {
				acts = append(acts, a)
			}
			return err
		})
		if err != nil {
			return acts, err
		}
	}
	return acts, nil
}

func updateFile(o Options, rel string, want []byte) (Action, error) {
	dst := filepath.Join(o.Target, filepath.FromSlash(rel))
	have, err := os.ReadFile(dst)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return Action{Path: rel, Created: true}, write(o, dst, rel, want)
	case err != nil:
		return Action{}, err
	case rel == "verify":
		next, ok := withEngine(have, want)
		if !ok {
			return Action{Path: rel, Reason: Kept + ": no engine marker, so the engine cannot be replaced"}, nil
		}
		want = next
	case !Shared(rel):
		return Action{Path: rel, Reason: Kept}, nil
	}
	if bytes.Equal(have, want) {
		return Action{Path: rel, Reason: Unchanged}, nil
	}
	return Action{Path: rel, Reason: Updated}, write(o, dst, rel, want)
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

// ReportUpdate prints what changed and what was kept.
func ReportUpdate(w io.Writer, o Options, acts []Action) {
	counts := map[string]int{}
	for _, a := range acts {
		verb := a.Reason
		if a.Created {
			verb = "created"
		}
		if o.DryRun && (verb == "created" || verb == Updated) {
			verb = "would " + strings.TrimSuffix(verb, "d")
		}
		key, _, _ := strings.Cut(verb, ":")
		counts[key]++
		if verb != Unchanged {
			fmt.Fprintf(w, "%-13s %s%s\n", key, a.Path, strings.TrimPrefix(verb, key))
		}
	}
	fmt.Fprintf(w, "update: %d updated, %d created, %d kept, %d unchanged\n",
		counts[Updated]+counts["would update"], counts["created"]+counts["would create"], counts[Kept], counts[Unchanged])
	if !o.DryRun && counts[Updated] > 0 {
		fmt.Fprintln(w, "next          review the changes with `git diff`, then run ./verify")
	}
}
