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
	o := Options{Template: agenthome.EngineeringTemplate(), Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir, Languages: []string{"Python", "JavaScript"}}
	acts, err := Adopt(o)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range files(t, dir) {
		got[f] = true
	}
	for _, want := range []string{
		"AGENTS.md", "verify", "enforcement/README.md",
		"enforcement/adapters/python.md", "enforcement/adapters/typescript.md",
		"project-knowledge/feature-graph.md", "project-knowledge/architecture-graph.md",
		"project-knowledge/decisions/0000-template.md", "progress/tasks.yaml", ".github/workflows/verify.yml", "workflows/README.md",
		"skills/how/SKILL.md", "skills/how/LICENSE", "skills/how/PROVENANCE.md", "skills/architect/SKILL.md",
		"skills/task-execution/SKILL.md", "skills/initialization/SKILL.md", "skills/continuity/SKILL.md", "progress/plans/README.md",
	} {
		if !got[want] {
			t.Errorf("missing %s in %v", want, got)
		}
	}
	for _, unwanted := range []string{"README.md", "skills/README.md", "enforcement/adapters/go.md", "enforcement/adapters/rust.md", "enforcement/adapters/shell.md"} {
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
	o := Options{Template: agenthome.EngineeringTemplate(), Target: dir, Languages: []string{"Go"}, DryRun: true}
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
	if !strings.Contains(buf.String(), "would create  enforcement/adapters/go.md") ||
		!strings.Contains(buf.String(), "dry run, nothing written") {
		t.Errorf("bad dry-run report:\n%s", buf.String())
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
