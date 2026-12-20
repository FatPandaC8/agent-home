package plan

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FatPandaC8/agent-home/pok/internal/progress"
)

const archiveTasks = `tasks:
  - id: a
    goal: A
    status: done
    acceptance: [a]
    verify: "true"
    contract_hash: "sha256:test"
    contract_at: "2026-12-20T00:00:00Z"
    evidence_hash: "sha256:evidence"
  - id: b
    goal: B
    status: todo
  - id: c
    goal: C
    status: done
    acceptance: [c]
    verify: "true"
    contract_hash: "sha256:test"
    contract_at: "2026-12-20T00:00:00Z"
    evidence_hash: "sha256:evidence"
`

func archiveRoot(t *testing.T, planStatus Status) string {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "progress", "plans"), 0o755)
	os.WriteFile(filepath.Join(root, "progress", "tasks.yaml"), []byte(archiveTasks), 0o644)
	p := mustParse(t, strings.ReplaceAll(strings.Replace(valid, "task: demo", "task: a", 1), "status: pending", "status: "+string(planStatus)))
	Approve(p, "ana")
	p.path = "progress/plans/a.yaml"
	if err := p.Save(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestArchive(t *testing.T) {
	root := archiveRoot(t, Completed)
	ids, fs := Archive(root, "progress")
	if len(fs) > 0 || strings.Join(ids, ",") != "a,c" {
		t.Fatalf("ids %v, findings %v", ids, fs)
	}
	active, _ := progress.Load(root, "progress/tasks.yaml")
	if len(active.Tasks) != 1 || active.Tasks[0].ID != "b" {
		t.Errorf("active: %+v", active.Tasks)
	}
	arch, _ := progress.LoadArchive(root, "progress")
	if len(arch.Tasks) != 2 {
		t.Errorf("archive: %+v", arch.Tasks)
	}
	if _, err := os.Stat(filepath.Join(root, "progress/plans/a.yaml")); err == nil {
		t.Error("plan left in plans/")
	}
	b, err := os.ReadFile(filepath.Join(root, "progress/archive/plans/a.yaml"))
	if err != nil || !strings.Contains(string(b), "\nstatus: completed\n") {
		t.Errorf("archived plan: %v\n%s", err, b)
	}
	if !strings.HasPrefix(mustRead(t, root, "progress/archive/tasks.yaml"), "# Done tasks moved here") {
		t.Error("archive header")
	}
	// Running it again moves nothing and keeps the archive.
	if ids, fs := Archive(root, "progress"); len(ids) != 0 || len(fs) != 0 {
		t.Errorf("second run: %v %v", ids, fs)
	}
	if arch, _ := progress.LoadArchive(root, "progress"); len(arch.Tasks) != 2 {
		t.Error("second run changed the archive")
	}
}

func TestArchiveRefusesUnfinishedPlan(t *testing.T) {
	root := archiveRoot(t, Running)
	before := mustRead(t, root, "progress/tasks.yaml")
	ids, fs := Archive(root, "progress")
	expect(t, fs, "task a is done but its plan is running")
	if len(ids) != 0 || mustRead(t, root, "progress/tasks.yaml") != before {
		t.Error("a refused archive changed files")
	}
	if _, err := os.Stat(filepath.Join(root, "progress/archive")); err == nil {
		t.Error("a refused archive created the archive")
	}
}

func TestCheckArchive(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "progress/archive/plans"), 0o755)
	os.WriteFile(filepath.Join(root, "progress/archive/tasks.yaml"), []byte(`tasks:
  - id: a
    goal: A
    status: todo
  - id: x
    goal: X
    status: done
    acceptance: [x]
    verify: "true"
    contract_hash: "sha256:test"
    contract_at: "2026-12-20T00:00:00Z"
    evidence_hash: "sha256:evidence"
`), 0o644)
	os.WriteFile(filepath.Join(root, "progress/archive/plans/x.yaml"), []byte(strings.Replace(valid, "task: demo", "task: x", 1)), 0o644)
	os.WriteFile(filepath.Join(root, "progress/archive/plans/y.yaml"), []byte(strings.Replace(valid, "task: demo", "task: y", 1)), 0o644)
	fs := CheckArchive(root, "progress", map[string]string{"x": "todo"})
	expect(t, fs, "a: archived but todo", "task x is both active and archived", "archived plan is draft", "archived plan for task y, which is not archived")
}

func mustRead(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
