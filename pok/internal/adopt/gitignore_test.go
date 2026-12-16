package adopt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	agenthome "github.com/FatPandaC8/agent-home"
)

func TestGitignoreBlockOnAdopt(t *testing.T) {
	_, dir := adopted(t)
	got := read(t, dir, GitignoreFile)
	for _, want := range []string{
		gitignoreBegin,
		"/.agents/enforcement/",
		"/.agents/skills/how/",
		"/.agents/skills/task-execution/",
		gitignoreEnd,
	} {
		if !strings.Contains(got, want) {
			t.Errorf(".gitignore misses %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "/.agents/skills/README") {
		t.Errorf(".gitignore ignores a path pok did not install:\n%s", got)
	}
}

func TestGitignorePreservesUserLines(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, GitignoreFile), []byte("mine\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	o := Options{Template: agenthome.EngineeringTemplate(), Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir}
	if _, err := Adopt(o); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, GitignoreFile)
	if !strings.HasPrefix(got, "mine\n*.log\n\n"+gitignoreBegin) {
		t.Errorf("user lines changed:\n%s", got)
	}
	// A second adopt and an update leave the file byte-identical: the
	// block is replaced in place, never duplicated.
	acts, err := Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range acts {
		if a.Path == GitignoreFile {
			t.Errorf("second adopt touched .gitignore: %+v", a)
		}
	}
	if _, err := Update(o); err != nil {
		t.Fatal(err)
	}
	if again := read(t, dir, GitignoreFile); again != got || strings.Count(again, gitignoreBegin) != 1 {
		t.Errorf(".gitignore not idempotent:\n%s", again)
	}
}

func TestGitignoreProjectSkillStaysCommittable(t *testing.T) {
	o, dir := adopted(t)
	put(t, dir, ".agents/skills/ours/SKILL.md", "our own skill\n")
	if _, err := Update(o); err != nil {
		t.Fatal(err)
	}
	if got := read(t, dir, GitignoreFile); strings.Contains(got, "ours") {
		t.Errorf(".gitignore ignores a project skill:\n%s", got)
	}
	if read(t, dir, ".agents/skills/ours/SKILL.md") != "our own skill\n" {
		t.Error("update touched a project skill")
	}
}

func TestGitignoreRemovedSkillLosesItsLine(t *testing.T) {
	o, dir := versions(t)
	if _, err := Update(o); err != nil {
		t.Fatal(err)
	}
	got := read(t, dir, GitignoreFile)
	if strings.Contains(got, "/gone/") || strings.Contains(got, "edited-gone") {
		t.Errorf(".gitignore still lists a removed skill:\n%s", got)
	}
	if !strings.Contains(got, "/.agents/skills/keep/") || !strings.Contains(got, "/.agents/enforcement/") {
		t.Errorf(".gitignore lost a kept entry:\n%s", got)
	}
}

func TestGitignoreDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	o := Options{Template: agenthome.EngineeringTemplate(), Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir, DryRun: true}
	acts, err := Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, GitignoreFile)); err == nil {
		t.Error("dry run wrote .gitignore")
	}
	found := false
	for _, a := range acts {
		if a.Path == GitignoreFile && a.Created {
			found = true
		}
	}
	if !found {
		t.Errorf("dry run did not report .gitignore: %+v", acts)
	}
}

func TestGitignoreEmptyEntriesCreatesNoFile(t *testing.T) {
	dir := t.TempDir()
	o := Options{Target: dir}
	if _, changed, err := syncGitignore(o, Lock{}, nil); err != nil || changed {
		t.Fatalf("empty sync: changed=%v err=%v", changed, err)
	}
	o.DryRun = true
	if _, changed, err := syncGitignore(o, Lock{}, nil); err != nil || changed {
		t.Fatalf("empty dry run: changed=%v err=%v", changed, err)
	}
	if _, err := os.Stat(filepath.Join(dir, GitignoreFile)); !os.IsNotExist(err) {
		t.Errorf("no entries created a .gitignore: %v", err)
	}
	// An existing file without a managed block is left alone.
	put(t, dir, GitignoreFile, "mine\n")
	o.DryRun = false
	if _, changed, err := syncGitignore(o, Lock{}, nil); err != nil || changed {
		t.Fatalf("existing file: changed=%v err=%v", changed, err)
	}
	if read(t, dir, GitignoreFile) != "mine\n" {
		t.Error("empty sync changed an existing .gitignore")
	}
	// End to end: a template with nothing under .agents/ creates no file.
	dir2 := t.TempDir()
	minimal := fstest.MapFS{"AGENTS.md": {Data: []byte("# Mine\n")}}
	if _, err := Adopt(Options{Template: minimal, Target: dir2}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir2, GitignoreFile)); !os.IsNotExist(err) {
		t.Errorf("adopt with no .agents/ entries created a .gitignore: %v", err)
	}
}

func TestRenderGitignore(t *testing.T) {
	// No entries: an existing block is removed, other lines stay.
	in := "a\n" + gitignoreBegin + "\n/x/\n" + gitignoreEnd + "\nb\n"
	if got := renderGitignore(in, nil); got != "a\nb\n" {
		t.Errorf("block removal: %q", got)
	}
	// Append to a file without a trailing newline.
	if got := renderGitignore("a", []string{"/x/"}); got != "a\n\n"+gitignoreBegin+"\n/x/\n"+gitignoreEnd+"\n" {
		t.Errorf("append: %q", got)
	}
	// Replace in place, preserving what follows the block.
	in = "a\n" + gitignoreBegin + "\n/x/\n" + gitignoreEnd + "\nb\n"
	want := "a\n" + gitignoreBegin + "\n/y/\n" + gitignoreEnd + "\nb\n"
	if got := renderGitignore(in, []string{"/y/"}); got != want {
		t.Errorf("replace: %q", got)
	}
}
