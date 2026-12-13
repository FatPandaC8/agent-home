package adopt

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	agenthome "github.com/FatPandaC8/agent-home"
)

func adopted(t *testing.T) (Options, string) {
	t.Helper()
	dir := t.TempDir()
	o := Options{Template: agenthome.EngineeringTemplate(), Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir, Languages: []string{"Go"}}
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

func TestUpdate(t *testing.T) {
	o, dir := adopted(t)
	original := read(t, dir, "skills/how/SKILL.md")
	template := read(t, dir, "verify")

	put(t, dir, "skills/how/SKILL.md", original+"local edit\n")    // shared: replaced
	put(t, dir, "enforcement/README.md", "stale\n")                // shared: replaced
	put(t, dir, "AGENTS.md", "# AGENTS.md\n\nOur project.\n")      // project-owned: kept
	put(t, dir, "notes.txt", "mine\n")                             // not in the template: untouched
	put(t, dir, "skills/ours/SKILL.md", "our own skill\n")         // not in the template: untouched
	os.Remove(filepath.Join(dir, "progress/plans/README.md"))      // missing: created
	os.Remove(filepath.Join(dir, "project-knowledge/overview.md")) // missing project-owned: created
	stages := strings.Replace(template, `skip "not configured (enforcement/README.md#test)"`, "go test ./...", 1)
	i := strings.Index(stages, EngineMarker)
	put(t, dir, "verify", stages[:i]+EngineMarker+"\nold engine\n") // verify: stages kept, engine replaced

	// A dry run reports but writes nothing.
	o.DryRun = true
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	if got := outcome(acts, "skills/how/SKILL.md"); got != Updated {
		t.Errorf("dry run: skills/how/SKILL.md %s", got)
	}
	if !strings.Contains(read(t, dir, "skills/how/SKILL.md"), "local edit") {
		t.Error("dry run wrote a file")
	}
	if _, err := os.Stat(filepath.Join(dir, "progress/plans/README.md")); err == nil {
		t.Error("dry run created a file")
	}

	o.DryRun = false
	acts, err = Update(o)
	if err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]string{
		"skills/how/SKILL.md":            Updated,
		"enforcement/README.md":          Updated,
		"verify":                         Updated,
		"AGENTS.md":                      Kept,
		"progress/plans/README.md":       "created",
		"project-knowledge/overview.md":  "created",
		"skills/task-execution/SKILL.md": Unchanged,
		"notes.txt":                      "absent",
		"skills/ours/SKILL.md":           "absent",
	} {
		if got := outcome(acts, rel); got != want {
			t.Errorf("%s: %s, want %s", rel, got, want)
		}
	}
	if read(t, dir, "skills/how/SKILL.md") != original {
		t.Error("shared skill not restored")
	}
	if read(t, dir, "AGENTS.md") != "# AGENTS.md\n\nOur project.\n" || read(t, dir, "notes.txt") != "mine\n" || read(t, dir, "skills/ours/SKILL.md") != "our own skill\n" {
		t.Error("a project file changed")
	}
	v := read(t, dir, "verify")
	if !strings.Contains(v, "go test ./...") || strings.Contains(v, "old engine") || !strings.HasSuffix(v, template[strings.Index(template, EngineMarker):]) {
		t.Errorf("verify: stages or engine wrong:\n%s", v)
	}
	if st, _ := os.Stat(filepath.Join(dir, "verify")); st.Mode()&0o111 == 0 {
		t.Error("verify lost its execute bit")
	}

	var buf bytes.Buffer
	ReportUpdate(&buf, o, acts)
	if !strings.Contains(buf.String(), "updated       skills/how/SKILL.md") || !strings.Contains(buf.String(), "update: 3 updated, 2 created") {
		t.Errorf("report:\n%s", buf.String())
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

func TestUpdateAdapters(t *testing.T) {
	o, dir := adopted(t)
	put(t, dir, "enforcement/adapters/rust.md", "old rust\n") // an adapter the project chose: kept up to date
	acts, err := Update(o)
	if err != nil {
		t.Fatal(err)
	}
	if outcome(acts, "enforcement/adapters/rust.md") != Updated || outcome(acts, "enforcement/adapters/python.md") != "absent" {
		t.Errorf("adapters: rust %s, python %s", outcome(acts, "enforcement/adapters/rust.md"), outcome(acts, "enforcement/adapters/python.md"))
	}
}

func TestShared(t *testing.T) {
	for rel, want := range map[string]bool{
		"skills/how/SKILL.md": true, "enforcement/adapters/go.md": true, "progress/README.md": true,
		"AGENTS.md": false, "progress/tasks.yaml": false, "project-knowledge/overview.md": false,
		"skillsx/a.md": false, "verify": false,
	} {
		if got := Shared(rel); got != want {
			t.Errorf("Shared(%q) = %v, want %v", rel, got, want)
		}
	}
}
