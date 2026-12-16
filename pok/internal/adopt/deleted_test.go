package adopt

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ciFile = ".github/workflows/verify.yml"

// deletedProject is an adopted project that deleted its CI file, and whose
// clone lacks a gitignored skill and the verify script.
func deletedProject(t *testing.T) (Options, string) {
	t.Helper()
	o, dir := adopted(t)
	for _, rel := range []string{ciFile, ".agents/skills/how/SKILL.md", "verify"} {
		if err := os.Remove(filepath.Join(dir, rel)); err != nil {
			t.Fatal(err)
		}
	}
	return o, dir
}

func exists(dir, rel string) bool {
	_, err := os.Stat(filepath.Join(dir, rel))
	return err == nil
}

// checkKeepsDeleted runs one command through a deletion: dry run, two real
// runs, then a restore.
func checkKeepsDeleted(t *testing.T, run func(Options) ([]Action, error)) {
	t.Helper()
	o, dir := deletedProject(t)
	before, err := ReadLock(dir)
	if err != nil {
		t.Fatal(err)
	}

	do := func(o Options) []Action {
		t.Helper()
		acts, err := run(o)
		if err != nil {
			t.Fatal(err)
		}
		return acts
	}

	dry := o
	dry.DryRun = true
	acts := do(dry)
	if got := outcome(acts, ciFile); got != keptDeleted {
		t.Errorf("dry run: %s: %s, want %s", ciFile, got, keptDeleted)
	}
	if got := outcome(acts, "verify"); got != "created" || exists(dir, "verify") {
		t.Errorf("dry run: verify: %s, on disk: %v", got, exists(dir, "verify"))
	}

	// The first run restores the owned files; the second finds them.
	acts = do(o)
	for _, rel := range []string{".agents/skills/how/SKILL.md", "verify"} {
		if got := outcome(acts, rel); got != "created" || !exists(dir, rel) {
			t.Errorf("%s: %s, want it restored", rel, got)
		}
	}
	for i, acts := range [][]Action{acts, do(o)} {
		if got := outcome(acts, ciFile); got != keptDeleted || exists(dir, ciFile) {
			t.Errorf("run %d: %s: %s, want it to stay deleted", i+1, ciFile, got)
		}
	}
	after, err := ReadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if after[ciFile] == "" || after[ciFile] != before[ciFile] {
		t.Errorf("lock entry changed: %q, want %q", after[ciFile], before[ciFile])
	}

	// Removing the lock line restores the file.
	delete(after, ciFile)
	if err := after.write(dir); err != nil {
		t.Fatal(err)
	}
	if got := outcome(do(o), ciFile); got != "created" || !exists(dir, ciFile) {
		t.Errorf("without a lock line: %s, want created", got)
	}
}

func TestAdoptKeepsDeletedProjectFile(t *testing.T) { checkKeepsDeleted(t, Adopt) }

func TestUpdateKeepsDeletedProjectFile(t *testing.T) {
	checkKeepsDeleted(t, Update)

	// --force settles conflicts; a deletion is not one.
	o, dir := deletedProject(t)
	o.Force = true
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	if exists(dir, ciFile) || Conflicts(acts) != 0 {
		t.Errorf("--force: %s: %s, conflicts: %d", ciFile, outcome(acts, ciFile), Conflicts(acts))
	}
}

func TestReportNamesDeletedFile(t *testing.T) {
	acts := []Action{{Path: ciFile, Reason: keptDeleted}}
	var adopt, update bytes.Buffer
	Report(&adopt, Options{}, acts)
	ReportUpdate(&update, Options{}, acts)
	detail := ciFile + " (deleted here; to restore it, remove its line from progress/template.lock and run pok adopt)\n"
	if got := adopt.String(); !strings.Contains(got, "skipped       "+detail) || !strings.Contains(got, "1 skipped") || strings.Contains(got, "merge by hand") {
		t.Errorf("adopt report:\n%s", got)
	}
	if got := update.String(); !strings.Contains(got, "kept          "+detail) {
		t.Errorf("update report:\n%s", got)
	}
}
