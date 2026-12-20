package progress

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

func TestParseValid(t *testing.T) {
	raw := `tasks:
  - id: a
    goal: g
    status: done
    acceptance: [x]
    verify: "true"
    contract_hash: "sha256:test"
    contract_at: "2026-12-20T00:00:00Z"
    evidence_hash: "sha256:evidence"
  - id: b
    goal: g
    status: blocked
    acceptance: [x]
    notes: waiting on API key
  - id: idea
    goal: a rough to-do needs only an id and a goal
    status: todo
`
	f, fs := Parse("tasks.yaml", []byte(raw))
	if len(fs) != 0 || f == nil || len(f.Tasks) != 3 {
		t.Fatalf("unexpected: %v %v", f, fs)
	}
}

func TestParseInvalid(t *testing.T) {
	task := func(fields string) string { return "tasks:\n  - id: a\n    goal: g\n" + fields }
	cases := map[string]string{
		"tasks: [":   "invalid tasks file",
		"other: 1\n": "field other not found",
		"{}\n":       "missing tasks list",
		task("    status: todo\n    owner: me\n"):                                 "field owner not found",
		"tasks:\n  - id: Bad_ID\n    goal: g\n    status: todo\n":                 "kebab-case",
		"tasks:\n  - id: a\n    goal: \"\"\n    status: todo\n":                   "missing goal",
		task("    status: in-progress\n"):                                         "in-progress without acceptance",
		task("    status: finished\n"):                                            "invalid status",
		task("    status: done\n    acceptance: [x]\n"):                           "done without a verify",
		task("    status: blocked\n    acceptance: [x]\n"):                        "blocked without notes",
		task("    status: todo\n") + "  - id: a\n    goal: g\n    status: todo\n": "duplicate id",
	}
	for raw, want := range cases {
		_, fs := Parse("tasks.yaml", []byte(raw))
		if len(fs) != 1 || !strings.Contains(fs[0].Problem, want) {
			t.Errorf("%q: got %v, want one finding containing %q", raw, fs, want)
		}
	}
}

func TestFindingLine(t *testing.T) {
	raw := "tasks:\n  - id: ok\n    goal: g\n    status: todo\n  - id: bad\n    goal: g\n    status: nope\n"
	_, fs := Parse("tasks.yaml", []byte(raw))
	if len(fs) != 1 || fs[0].Line != 5 {
		t.Fatalf("want one finding on line 5, got %v", fs)
	}
}

func TestEdits(t *testing.T) {
	root := t.TempDir()
	f, fs := Parse("tasks.yaml", []byte("tasks: []\n"))
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	one := func(fs []cli.Finding, want string) {
		t.Helper()
		if want == "" && len(fs) > 0 || want != "" && (len(fs) != 1 || !strings.Contains(fs[0].String(), want)) {
			t.Fatalf("want %q, got %v", want, fs)
		}
	}
	one(f.Add("export", "Invoices export as CSV", nil, ""), "")
	one(f.Add("export", "again", nil, ""), "already exists")
	one(f.Add("Bad", "g", nil, ""), "kebab-case")
	one(f.Add("other", "Another to-do", []string{"x"}, "true"), "")
	if len(f.Tasks) != 2 {
		t.Fatalf("tasks: %+v", f.Tasks)
	}

	one(f.Start("nope", true, "p", ""), "no task nope")
	one(f.Start("export", true, "p", ""), "no acceptance criteria")
	f.Task("export").Acceptance = []string{"one row per invoice"}
	one(f.Start("export", false, "progress/plans/export.yaml", ""), "write progress/plans/export.yaml first")
	one(f.Start("export", true, "p", "abc123"), "")
	if f.Task("export").Base != "abc123" {
		t.Error("Start did not record the base")
	}
	one(f.Start("other", true, "p", ""), "export is already in progress")

	one(f.Block("export", " "), "no reason given")
	one(f.Block("export", "needs the invoice API"), "")
	if f.Task("export").Status != Blocked {
		t.Error("not blocked")
	}

	_, fs = f.Finish(root, "export", []string{"writer"}, time.Second)
	one(fs, "use harness-owned completion")
	f.Task("export").Verify = "test -f done.txt"
	os.WriteFile(filepath.Join(root, "done.txt"), nil, 0o644)
	f.Task("export").Status = Done
	f.Task("export").ContractHash = "sha256:test"
	f.Task("export").ContractAt = "2026-12-20T00:00:00Z"
	f.Task("export").EvidenceHash = "sha256:evidence"
	if f.Task("export").Status != Done {
		t.Error("not done")
	}
	one(Check(f), "")

	if err := f.Save(root); err != nil {
		t.Fatal(err)
	}
	g, fs := Load(root, "tasks.yaml")
	one(fs, "")
	if len(g.Tasks) != 2 || g.Task("export").Status != Done || g.Task("export").Notes != "needs the invoice API" {
		t.Errorf("round trip: %+v", g.Tasks)
	}
}

func TestRunAndReport(t *testing.T) {
	f := &File{Tasks: []Task{
		{ID: "ok", Status: Done, Verify: "true"},
		{ID: "regressed", Status: Done, Verify: "echo boom; false"},
		{ID: "wip", Status: InProgress, Verify: "false"},
		{ID: "ready", Status: InProgress, Verify: "true"},
		{ID: "slow", Status: Todo, Verify: "sleep 5"},
		{ID: "unproven", Status: Todo},
	}}
	rs := Run(t.TempDir(), f, 200*time.Millisecond)
	if len(rs) != 5 {
		t.Fatalf("want 5 results, got %d", len(rs))
	}
	var buf bytes.Buffer
	if code := ReportRun(&buf, rs); code != 1 {
		t.Errorf("want exit 1, got %d", code)
	}
	out := buf.String()
	for _, want := range []string{"PASS  ok\n", "FAIL  regressed", "      boom", "OPEN  wip", "confirm acceptance and mark done", "timed out", "5 proofs run, 1 regressions"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestProtectedContractRequiresApproval(t *testing.T) {
	raw := `tasks:
  - id: contract
    goal: Change a protected file
    status: todo
    acceptance: [change is complete]
    verify: "./verify"
    protected: [verify]
`
	f, fs := Parse("tasks.yaml", []byte(raw))
	if len(fs) != 1 || f == nil || !strings.Contains(fs[0].Problem, "without approval") {
		t.Fatalf("unexpected: %v %v", f, fs)
	}
	f.Task("contract").Status = InProgress
	fs = Check(f)
	if len(fs) != 1 || !strings.Contains(fs[0].Problem, "without approval") {
		t.Fatalf("protected contract approval: %v", fs)
	}
	f.Task("contract").ApprovedBy = "ana"
	if fs = Check(f); len(fs) != 0 {
		t.Fatalf("approved contract: %v", fs)
	}
}

func TestSummary(t *testing.T) {
	var buf bytes.Buffer
	Summary(&buf, &File{Tasks: []Task{
		{ID: "d", Status: Done, Goal: "done thing"},
		{ID: "w", Status: InProgress, Goal: "current thing"},
	}})
	out := buf.String()
	if strings.Index(out, "current thing") > strings.Index(out, "done thing") {
		t.Errorf("in-progress should be listed first:\n%s", out)
	}
	if !strings.Contains(out, "2 tasks: 1 in-progress, 0 blocked, 0 todo, 1 done") {
		t.Errorf("bad summary:\n%s", out)
	}
}

func TestHead(t *testing.T) {
	dir := t.TempDir()
	if Head(dir) != "" {
		t.Error("Head outside git")
	}
	if _, err := Exec(dir, "git init -q && git -c user.name=t -c user.email=t@t commit -q --allow-empty -m x", 10*time.Second); err != nil {
		t.Fatalf("git: %v", err)
	}
	if h := Head(dir); len(h) != 40 {
		t.Errorf("Head = %q", h)
	}
}
