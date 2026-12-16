package adopt

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	agenthome "github.com/FatPandaC8/agent-home"
)

func files(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(root, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}

func TestAdoptEmptyProject(t *testing.T) {
	dir := t.TempDir()
	o := Options{Template: agenthome.EngineeringTemplate(), Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir}
	acts, err := Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range files(t, dir) {
		got[f] = true
	}
	for _, want := range []string{
		"AGENTS.md", "verify", ".agents/enforcement/README.md",
		"project-knowledge/feature-graph.md", "project-knowledge/architecture-graph.md",
		"project-knowledge/decisions/0000-template.md", "progress/tasks.yaml", ".github/workflows/verify.yml", "workflows/README.md",
		".agents/skills/how/SKILL.md", ".agents/skills/how/LICENSE", ".agents/skills/how/PROVENANCE.md", ".agents/skills/architect/SKILL.md",
		".agents/skills/task-execution/SKILL.md", ".agents/skills/initialization/SKILL.md", ".agents/skills/continuity/SKILL.md", "progress/plans/README.md",
	} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	for _, unwanted := range []string{"README.md", ".agents/skills/README.md"} {
		if got[unwanted] {
			t.Errorf("should not copy %s", unwanted)
		}
	}
	st, err := os.Stat(filepath.Join(dir, "verify"))
	if err != nil || st.Mode()&0o111 == 0 {
		t.Errorf("verify is not executable: %v %v", st, err)
	}
	for _, a := range acts {
		if !a.Created {
			t.Errorf("unexpected skip in empty project: %+v", a)
		}
	}
}

func TestAdoptNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	mine := []byte("# My own agent instructions\n")
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), mine, 0o644); err != nil {
		t.Fatal(err)
	}
	o := Options{Template: agenthome.EngineeringTemplate(), Target: dir}
	acts, err := Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "AGENTS.md")); !bytes.Equal(b, mine) {
		t.Fatal("AGENTS.md was overwritten")
	}
	skipped := 0
	for _, a := range acts {
		if !a.Created {
			skipped++
		}
	}
	if skipped != 1 {
		t.Errorf("want 1 skip, got %d", skipped)
	}

	// Second run: everything exists, nothing is created.
	acts, err = Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range acts {
		if a.Created {
			t.Errorf("second run created %s", a.Path)
		}
	}
}

func TestAdoptDryRunWritesNothing(t *testing.T) {
	dir := t.TempDir()
	o := Options{Template: agenthome.EngineeringTemplate(), Target: dir, DryRun: true}
	acts, err := Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	if len(acts) == 0 {
		t.Fatal("dry run reported no actions")
	}
	if fs := files(t, dir); len(fs) != 0 {
		t.Fatalf("dry run wrote %v", fs)
	}
	var buf bytes.Buffer
	Report(&buf, o, acts)
	if !strings.Contains(buf.String(), "would create  .agents/enforcement/README.md") ||
		!strings.Contains(buf.String(), "dry run, nothing written") {
		t.Errorf("bad dry-run report:\n%s", buf.String())
	}
}

// Report counts a .gitignore update as updated, not created.
func TestReportCountsUpdatedSeparately(t *testing.T) {
	acts := []Action{
		{Path: "AGENTS.md", Created: true},
		{Path: GitignoreFile, Reason: Updated},
		{Path: ".agents/skills/how/SKILL.md", Reason: Updated + ": --force replaced the local edit"},
		{Path: "verify", Reason: "exists"},
	}
	var buf bytes.Buffer
	Report(&buf, Options{}, acts)
	for _, want := range []string{
		"created       AGENTS.md",
		"updated       .gitignore",
		"adopt: 1 created, 2 updated, 1 skipped\n",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("report misses %q:\n%s", want, buf.String())
		}
	}
	buf.Reset()
	Report(&buf, Options{DryRun: true}, acts)
	for _, want := range []string{
		"would create  AGENTS.md",
		"would update  .gitignore",
		"adopt: 1 would be created, 2 would be updated, 1 skipped (dry run, nothing written)",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("dry-run report misses %q:\n%s", want, buf.String())
		}
	}
}

func TestAdoptMissingTarget(t *testing.T) {
	_, err := Adopt(Options{Template: agenthome.EngineeringTemplate(), Target: filepath.Join(t.TempDir(), "nope")})
	if err == nil || !strings.Contains(err.Error(), "create it first") {
		t.Fatalf("want actionable error, got %v", err)
	}
}

// TestWorkflowNamesDoNotShadowSkills guards the shared skills/ directory:
// a workflow named like a skill would be skipped as "exists" on adoption.
func TestWorkflowNamesDoNotShadowSkills(t *testing.T) {
	skills, _ := fs.ReadDir(agenthome.Skills(), ".")
	names := map[string]bool{}
	for _, e := range skills {
		names[e.Name()] = true
	}
	wfs, _ := fs.ReadDir(agenthome.Workflows(), ".")
	if len(wfs) == 0 {
		t.Fatal("no workflows embedded")
	}
	for _, e := range wfs {
		if names[e.Name()] {
			t.Errorf("workflow %s has the same name as a skill", e.Name())
		}
	}
}

func TestLockRecordsCreatedFiles(t *testing.T) {
	_, dir := adopted(t)
	lock, err := ReadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files(t, dir) {
		if f == LockFile || f == GitignoreFile {
			continue
		}
		if !strings.HasPrefix(lock[f], "sha256:") || len(lock[f]) != len("sha256:")+64 {
			t.Errorf("lock entry for %s: %q", f, lock[f])
		}
	}
	if got := lock["AGENTS.md"]; got != digest("AGENTS.md", []byte(read(t, dir, "AGENTS.md"))) {
		t.Errorf("AGENTS.md hash %s does not match the file", got)
	}
	// verify is hashed from the engine marker on, so its stages may change.
	v := read(t, dir, "verify")
	if lock["verify"] != digest("verify", []byte("# project stages changed\n"+v[strings.Index(v, EngineMarker):])) {
		t.Error("verify hash covers more than the engine")
	}
	if !strings.Contains(read(t, dir, LockFile), "\n  .agents/skills/how/SKILL.md: sha256:") {
		t.Errorf("lock format changed:\n%s", read(t, dir, LockFile))
	}
}

func TestLockKeepsEntriesOnRerun(t *testing.T) {
	o, dir := adopted(t)
	lock, _ := ReadLock(dir)
	lock["old/path.md"] = "sha256:00"
	if err := lock.write(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := Adopt(o); err != nil {
		t.Fatal(err)
	}
	again, _ := ReadLock(dir)
	if again["old/path.md"] != "sha256:00" || again["AGENTS.md"] != lock["AGENTS.md"] {
		t.Errorf("rerun lost entries: %v", again)
	}
}

func TestLockDryRunWritesNoLock(t *testing.T) {
	dir := t.TempDir()
	if _, err := Adopt(Options{Template: agenthome.EngineeringTemplate(), Target: dir, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, LockFile)); err == nil {
		t.Error("dry run wrote the lock")
	}
}
