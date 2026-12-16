package adopt

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// GitignoreFile is the project file whose managed block pok maintains.
const GitignoreFile = ".gitignore"

const (
	gitignoreBegin = "# >>> pok adopt: managed block; pok regenerates it. Edit outside the markers."
	gitignoreEnd   = "# <<< pok adopt"
)

// gitignoreEntries lists what pok installed under .agents/: one line per
// skill or workflow directory, plus the enforcement directory. A project
// adds its own skills under .agents/skills/; those names are not in the
// lock, so they are not listed and stay committable. Created actions count
// too, because a dry run records no lock entries.
func gitignoreEntries(lock Lock, acts []Action) []string {
	set := map[string]bool{}
	rels := make([]string, 0, len(lock)+len(acts))
	for rel := range lock {
		rels = append(rels, rel)
	}
	for _, a := range acts {
		if a.Created {
			rels = append(rels, a.Path)
		}
	}
	for _, rel := range rels {
		switch {
		case strings.HasPrefix(rel, SkillsDir+"/"):
			name, _, _ := strings.Cut(strings.TrimPrefix(rel, SkillsDir+"/"), "/")
			if name != "" {
				set["/"+path.Join(SkillsDir, name)+"/"] = true
			}
		case rel == AgentsEnforcementDir+"/README.md" || strings.HasPrefix(rel, AgentsEnforcementDir+"/"):
			set["/"+AgentsEnforcementDir+"/"] = true
		}
	}
	out := make([]string, 0, len(set))
	for e := range set {
		out = append(out, e)
	}
	sort.Strings(out)
	return out
}

// renderGitignore returns existing with the managed block replaced by
// entries. Every line outside the markers is preserved byte for byte. With
// no entries the block is removed.
func renderGitignore(existing string, entries []string) string {
	var block string
	if len(entries) > 0 {
		block = gitignoreBegin + "\n" + strings.Join(entries, "\n") + "\n" + gitignoreEnd + "\n"
	}
	bi := strings.Index(existing, gitignoreBegin)
	ei := strings.Index(existing, gitignoreEnd)
	if bi >= 0 && ei > bi {
		end := ei + len(gitignoreEnd)
		if end < len(existing) && existing[end] == '\n' {
			end++
		}
		return existing[:bi] + block + existing[end:]
	}
	if block == "" {
		return existing
	}
	out := existing
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	if out != "" && !strings.HasSuffix(out, "\n\n") {
		out += "\n"
	}
	return out + block
}

// syncGitignore rewrites the managed block of Target/.gitignore from lock.
// It returns the Action to report, or changed=false when the file already
// matches. A dry run reports without writing.
func syncGitignore(o Options, lock Lock, acts []Action) (Action, bool, error) {
	dst := filepath.Join(o.Target, GitignoreFile)
	b, err := os.ReadFile(dst)
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Action{}, false, err
	}
	entries := gitignoreEntries(lock, acts)
	if !exists && len(entries) == 0 {
		return Action{}, false, nil
	}
	want := renderGitignore(string(b), entries)
	if exists && want == string(b) {
		return Action{}, false, nil
	}
	act := Action{Path: GitignoreFile, Created: !exists}
	if exists {
		act.Reason = Updated
	}
	if o.DryRun {
		return act, true, nil
	}
	if err := os.WriteFile(dst, []byte(want), 0o644); err != nil {
		return Action{}, false, err
	}
	return act, true, nil
}
