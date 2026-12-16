package adopt

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	agenthome "github.com/FatPandaC8/agent-home"
)

func adopted(t *testing.T) (Options, string) {
	t.Helper()
	dir := t.TempDir()
	o := Options{Template: agenthome.EngineeringTemplate(), Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir}
	if _, err := Adopt(o); err != nil {
		t.Fatal(err)
	}
	return o, dir
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func put(t *testing.T, dir, rel, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755)
	if err := os.WriteFile(filepath.Join(dir, rel), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func outcome(acts []Action, rel string) string {
	for _, a := range acts {
		if a.Path == rel {
			if a.Created {
				return "created"
			}
			return a.Reason
		}
	}
	return "absent"
}

func TestUpdateFreshAdoptionChangesNothing(t *testing.T) {
	o, _ := adopted(t)
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range acts {
		if a.Created || a.Reason == Updated {
			t.Errorf("fresh adoption changed: %+v", a)
		}
	}
}

// tpl builds a small template version: AGENTS.md is project-owned,
// .agents/enforcement/README.md and the skills are shared.
func tpl(v string, extra map[string]string) (fs.FS, fs.FS) {
	t := fstest.MapFS{
		"AGENTS.md":                     {Data: []byte("agents " + v + "\n")},
		".agents/enforcement/README.md": {Data: []byte("enforcement " + v + "\n")},
		"verify":                        {Data: []byte("#!/bin/sh\nstages\n" + EngineMarker + "\nengine " + v + "\n")},
	}
	s := fstest.MapFS{"keep/SKILL.md": {Data: []byte("keep " + v + "\n")}}
	for k, c := range extra {
		s[k] = &fstest.MapFile{Data: []byte(c)}
	}
	return t, s
}

func versions(t *testing.T) (Options, string) {
	t.Helper()
	dir := t.TempDir()
	o := Options{Target: dir}
	o.Template, o.Skills = tpl("v1", map[string]string{"gone/SKILL.md": "gone\n", "edited-gone/SKILL.md": "edited gone\n"})
	if _, err := Adopt(o); err != nil {
		t.Fatal(err)
	}
	o.Template, o.Skills = tpl("v2", nil)
	return o, dir
}

func TestUpdateUntouchedFilesTakeTheTemplate(t *testing.T) {
	o, dir := versions(t)
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]string{
		"AGENTS.md": Updated, ".agents/enforcement/README.md": Updated, ".agents/skills/keep/SKILL.md": Updated, "verify": Updated,
	} {
		if got := outcome(acts, rel); got != want {
			t.Errorf("%s: %s, want %s", rel, got, want)
		}
	}
	if read(t, dir, "AGENTS.md") != "agents v2\n" || !strings.HasSuffix(read(t, dir, "verify"), "engine v2\n") {
		t.Error("untouched files were not updated")
	}
	lock, _ := ReadLock(dir)
	if lock["AGENTS.md"] != digest("AGENTS.md", []byte("agents v2\n")) {
		t.Error("lock not updated")
	}
}

func TestUpdateSharedEditIsAConflict(t *testing.T) {
	o, dir := versions(t)
	put(t, dir, ".agents/skills/keep/SKILL.md", "keep v1\nlocal edit\n")
	put(t, dir, "verify", "#!/bin/sh\nmy stages\n"+EngineMarker+"\npatched engine\n")
	acts, _ := Update(o)
	for _, rel := range []string{".agents/skills/keep/SKILL.md", "verify"} {
		if got := outcome(acts, rel); !strings.HasPrefix(got, Conflict) {
			t.Errorf("%s: %s, want a conflict", rel, got)
		}
	}
	if !strings.Contains(read(t, dir, ".agents/skills/keep/SKILL.md"), "local edit") || Conflicts(acts) != 2 {
		t.Error("a conflicting file was replaced")
	}
	// The conflict stays until resolved.
	if acts, _ := Update(o); Conflicts(acts) != 2 {
		t.Error("conflict reported only once")
	}
	o.Force = true
	acts, _ = Update(o)
	if Conflicts(acts) != 0 || read(t, dir, ".agents/skills/keep/SKILL.md") != "keep v2\n" {
		t.Error("--force did not replace the edited skill")
	}
	if v := read(t, dir, "verify"); !strings.Contains(v, "my stages") || !strings.HasSuffix(v, "engine v2\n") {
		t.Errorf("--force verify:\n%s", v)
	}
}

func TestUpdateProjectEditIsNeverOverwritten(t *testing.T) {
	o, dir := versions(t)
	put(t, dir, "AGENTS.md", "our agents\n")
	acts, _ := Update(o)
	if got := outcome(acts, "AGENTS.md"); !strings.HasPrefix(got, Merge) {
		t.Errorf("AGENTS.md: %s, want merge by hand", got)
	}
	if Conflicts(acts) != 0 {
		t.Error("merge by hand counted as a conflict")
	}
	o.Force = true
	acts, _ = Update(o) // reported once, and --force does not touch it
	if got := outcome(acts, "AGENTS.md"); got != Kept || read(t, dir, "AGENTS.md") != "our agents\n" {
		t.Errorf("second run: %s, %q", got, read(t, dir, "AGENTS.md"))
	}
}

func TestUpdateDeletesRemovedFiles(t *testing.T) {
	o, dir := versions(t)
	put(t, dir, ".agents/skills/edited-gone/SKILL.md", "edited gone\nmine\n")
	acts, _ := Update(o)
	if outcome(acts, ".agents/skills/gone/SKILL.md") != Deleted || !strings.HasPrefix(outcome(acts, ".agents/skills/edited-gone/SKILL.md"), Conflict) {
		t.Errorf("gone: %s, edited-gone: %s", outcome(acts, ".agents/skills/gone/SKILL.md"), outcome(acts, ".agents/skills/edited-gone/SKILL.md"))
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/skills/gone")); err == nil {
		t.Error(".agents/skills/gone was not removed")
	}
	if read(t, dir, ".agents/skills/edited-gone/SKILL.md") != "edited gone\nmine\n" {
		t.Error("an edited removed file was deleted")
	}
	o.Force = true
	if acts, _ := Update(o); outcome(acts, ".agents/skills/edited-gone/SKILL.md") != Deleted {
		t.Error("--force did not delete the edited removed file")
	}
	lock, _ := ReadLock(dir)
	if _, ok := lock[".agents/skills/gone/SKILL.md"]; ok {
		t.Error("lock keeps a deleted file")
	}
}

// TestUpdateMigratesOldLayout covers an adoption made before installs moved
// under .agents/: root skills/ and enforcement/ copies become stale, so
// untouched ones are deleted, an edited one is a conflict, and .gitignore
// moves from the old entries to the .agents/ ones.
func TestUpdateMigratesOldLayout(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "skills/keep/SKILL.md", "keep v1\n")
	put(t, dir, "skills/edited/SKILL.md", "edited v1\nmine\n")
	put(t, dir, "enforcement/README.md", "enforcement v1\n")
	put(t, dir, GitignoreFile, "mine\n\n"+gitignoreBegin+"\n/skills/keep/\n/enforcement/\n"+gitignoreEnd+"\n")
	lock := Lock{
		"skills/keep/SKILL.md":   digest("skills/keep/SKILL.md", []byte("keep v1\n")),
		"skills/edited/SKILL.md": digest("skills/edited/SKILL.md", []byte("edited v1\n")),
		"enforcement/README.md":  digest("enforcement/README.md", []byte("enforcement v1\n")),
	}
	if err := lock.write(dir); err != nil {
		t.Fatal(err)
	}
	o := Options{Target: dir}
	o.Template, o.Skills = tpl("v2", map[string]string{"edited/SKILL.md": "edited v2\n"})
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".agents/skills/keep/SKILL.md", ".agents/skills/edited/SKILL.md", ".agents/enforcement/README.md", "AGENTS.md", "verify"} {
		if got := outcome(acts, rel); got != "created" {
			t.Errorf("%s: %s, want created", rel, got)
		}
	}
	if read(t, dir, ".agents/skills/edited/SKILL.md") != "edited v2\n" || read(t, dir, ".agents/enforcement/README.md") != "enforcement v2\n" {
		t.Error("new .agents/ copies were not installed")
	}
	for _, rel := range []string{"skills/keep/SKILL.md", "enforcement/README.md"} {
		if got := outcome(acts, rel); got != Deleted {
			t.Errorf("%s: %s, want deleted", rel, got)
		}
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Errorf("untouched old copy %s still exists", rel)
		}
	}
	if got := outcome(acts, "skills/edited/SKILL.md"); !strings.HasPrefix(got, Conflict) {
		t.Errorf("skills/edited/SKILL.md: %s, want a conflict", got)
	}
	if Conflicts(acts) != 1 {
		t.Errorf("conflicts: %d, want 1 (%+v)", Conflicts(acts), acts)
	}
	if read(t, dir, "skills/edited/SKILL.md") != "edited v1\nmine\n" {
		t.Error("an edited old copy was deleted")
	}
	after, err := ReadLock(dir)
	if err != nil {
		t.Fatal(err)
	}
	for rel := range after {
		if rel == "skills/keep/SKILL.md" || rel == "enforcement/README.md" {
			t.Errorf("lock keeps migrated-away %s", rel)
		}
	}
	for _, rel := range []string{".agents/skills/keep/SKILL.md", ".agents/skills/edited/SKILL.md", ".agents/enforcement/README.md", "skills/edited/SKILL.md"} {
		if after[rel] == "" {
			t.Errorf("lock misses %s", rel)
		}
	}
	if got := outcome(acts, GitignoreFile); got != Updated {
		t.Errorf(".gitignore: %s, want updated", got)
	}
	got := read(t, dir, GitignoreFile)
	if !strings.HasPrefix(got, "mine\n\n"+gitignoreBegin) {
		t.Errorf(".gitignore user lines changed:\n%s", got)
	}
	for _, want := range []string{"/.agents/skills/keep/", "/.agents/skills/edited/", "/.agents/enforcement/"} {
		if !strings.Contains(got, want) {
			t.Errorf(".gitignore misses %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"\n/skills/", "\n/enforcement/"} {
		if strings.Contains(got, unwanted) {
			t.Errorf(".gitignore still lists an old-layout entry:\n%s", got)
		}
	}
}

func TestUpdateWithoutLock(t *testing.T) {
	o, dir := versions(t)
	os.Remove(filepath.Join(dir, LockFile))
	put(t, dir, "notes.txt", "mine\n")
	acts, _ := Update(o)
	for rel, want := range map[string]string{
		".agents/enforcement/README.md": Conflict, "AGENTS.md": Kept, ".agents/skills/gone/SKILL.md": "absent", "notes.txt": "absent",
	} {
		if got := outcome(acts, rel); !strings.HasPrefix(got, want) {
			t.Errorf("%s: %s, want %s", rel, got, want)
		}
	}
	if read(t, dir, "AGENTS.md") != "agents v1\n" || read(t, dir, "notes.txt") != "mine\n" {
		t.Error("an untracked file changed")
	}
}

func TestUpdateDryRunWritesNothing(t *testing.T) {
	o, dir := versions(t)
	before := read(t, dir, LockFile)
	o.DryRun = true
	acts, _ := Update(o)
	if outcome(acts, ".agents/skills/gone/SKILL.md") != Deleted || outcome(acts, "AGENTS.md") != Updated {
		t.Errorf("dry run outcomes: %+v", acts)
	}
	if read(t, dir, "AGENTS.md") != "agents v1\n" || read(t, dir, LockFile) != before || read(t, dir, ".agents/skills/gone/SKILL.md") != "gone\n" {
		t.Error("dry run wrote")
	}
	var buf bytes.Buffer
	ReportUpdate(&buf, o, acts)
	if !strings.Contains(buf.String(), "would delete  .agents/skills/gone/SKILL.md") || !strings.Contains(buf.String(), "dry run, nothing written") {
		t.Errorf("report:\n%s", buf.String())
	}
}

func TestUpdateCreatesMissingAndSkipsOthers(t *testing.T) {
	o, dir := adopted(t)
	put(t, dir, "notes.txt", "mine\n")
	put(t, dir, ".agents/skills/ours/SKILL.md", "our own skill\n")
	os.Remove(filepath.Join(dir, "progress/plans/README.md"))
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	if outcome(acts, "progress/plans/README.md") != "created" || outcome(acts, "notes.txt") != "absent" || outcome(acts, ".agents/skills/ours/SKILL.md") != "absent" {
		t.Errorf("outcomes: %+v", acts)
	}
	if read(t, dir, ".agents/skills/ours/SKILL.md") != "our own skill\n" {
		t.Error("a project skill changed")
	}
	if st, _ := os.Stat(filepath.Join(dir, "verify")); st.Mode()&0o111 == 0 {
		t.Error("verify lost its execute bit")
	}
}

func TestUpdateReport(t *testing.T) {
	o, dir := versions(t)
	put(t, dir, ".agents/skills/keep/SKILL.md", "edited\n")
	acts, _ := Update(o)
	var buf bytes.Buffer
	ReportUpdate(&buf, o, acts)
	for _, want := range []string{"conflict      .agents/skills/keep/SKILL.md (agent-home owns", "deleted       .agents/skills/gone/SKILL.md", "1 conflicts", "--force"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("report misses %q:\n%s", want, buf.String())
		}
	}
}

func TestUpdateKeepsVerifyWithoutMarker(t *testing.T) {
	o, dir := adopted(t)
	put(t, dir, "verify", "#!/bin/sh\nmake check\n")
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	if got := outcome(acts, "verify"); !strings.HasPrefix(got, Kept+": no engine marker") {
		t.Errorf("verify: %s", got)
	}
	if read(t, dir, "verify") != "#!/bin/sh\nmake check\n" {
		t.Error("verify without a marker was changed")
	}
}

func TestUpdateLeavesProjectFilesInSharedFolders(t *testing.T) {
	o, dir := adopted(t)
	put(t, dir, ".agents/enforcement/ours.md", "our stage notes\n") // written by the project, not in the lock
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	if outcome(acts, ".agents/enforcement/ours.md") != "absent" || read(t, dir, ".agents/enforcement/ours.md") != "our stage notes\n" {
		t.Error("update touched a project file in a shared folder")
	}
}

func TestShared(t *testing.T) {
	for rel, want := range map[string]bool{
		".agents/skills/how/SKILL.md": true, ".agents/enforcement/stages.md": true, "progress/README.md": true,
		"AGENTS.md": false, "progress/tasks.yaml": false, "project-knowledge/overview.md": false,
		"skillsx/a.md": false, "verify": false,
	} {
		if got := Shared(rel); got != want {
			t.Errorf("Shared(%q) = %v, want %v", rel, got, want)
		}
	}
}
