package plan

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

const valid = `task: demo
goal: Show the plan lifecycle
status: draft
nodes:
  - id: a
    task: Create a file
    depends_on: []
    expected_output: a.txt exists
    verification: touch a.txt
    status: pending
  - id: b
    task: Check the file
    depends_on: [a]
    expected_output: the file exists
    verification: test -f a.txt
    status: pending
  - id: c
    task: Read the file
    depends_on: [b]
    expected_output: it reads well
    verification: "human review: the text reads well"
    status: pending
`

func init() { now = func() time.Time { return time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC) } }

func mustParse(t *testing.T, src string) *Plan {
	t.Helper()
	p, fs := Parse("p.yaml", []byte(src))
	if len(fs) > 0 {
		t.Fatalf("parse: %v", fs)
	}
	return p
}

func expect(t *testing.T, fs []cli.Finding, want ...string) {
	t.Helper()
	if len(fs) != len(want) {
		t.Fatalf("want %d findings %q, got %v", len(want), want, fs)
	}
	for i, w := range want {
		if !strings.Contains(fs[i].String(), w) {
			t.Errorf("finding %d: want %q, got %q", i, w, fs[i])
		}
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	_, fs := Parse("p.yaml", []byte(strings.Replace(valid, "status: pending", "state: pending", 1)))
	if len(fs) != 1 || fs[0].Line != 10 || !strings.Contains(fs[0].Problem, "field state not found") {
		t.Errorf("got %v", fs)
	}
}

func TestParseRecordsNodeLines(t *testing.T) {
	p := mustParse(t, valid)
	if p.line("a") != 5 || p.line("c") != 17 || p.line("") != 4 {
		t.Errorf("lines: %v", p.lines)
	}
}

func TestCheckStructure(t *testing.T) {
	cases := []struct{ name, old, new, want string }{
		{"valid", "", "", ""},
		{"duplicate id", "id: b", "id: a", "listed twice"},
		{"unknown dependency", "[a]", "[z]", "unknown node z"},
		{"self dependency", "depends_on: [a]", "depends_on: [b]", "depends on itself"},
		{"cycle", "depends_on: []", "depends_on: [c]", "dependency cycle a → c → b → a"},
		{"missing expected output", "expected_output: it reads well", "expected_output: \"\"", "no expected_output"},
		{"empty human review", "human review: the text reads well", "human review: ", "human review of nothing"},
		{"bad id", "id: a\n", "id: A\n", "not kebab-case"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := mustParse(t, strings.Replace(valid, c.old, c.new, 1))
			fs := CheckStructure(p)
			if c.want == "" {
				expect(t, fs)
				return
			}
			found := false
			for _, f := range fs {
				found = found || strings.Contains(f.String(), c.want)
			}
			if !found {
				t.Errorf("want a finding with %q, got %v", c.want, fs)
			}
		})
	}
}

func TestCheckStates(t *testing.T) {
	p := mustParse(t, strings.Replace(valid, "status: pending", "status: running", 1))
	expect(t, Check(p), "is running but the plan has neither approval nor touches")

	p = mustParse(t, valid)
	expect(t, Approve(p, "ana"))
	p.Nodes[0].Status = Completed
	expect(t, Check(p), "completed without passing evidence")

	p.Nodes[0].Status = Blocked
	expect(t, Check(p), "blocked without notes")

	p.Nodes[0].Status = Pending
	p.Nodes[1].Status = Running
	expect(t, Check(p), "before its dependency a completed")

	p.Nodes[1].Status = Pending
	p.Nodes[2].Task = "Something else"
	expect(t, Check(p), "plan changed after approval")
}

func TestApproveNeedsNameAndValidStructure(t *testing.T) {
	p := mustParse(t, valid)
	expect(t, Approve(p, " "), "no approver")
	p.Nodes[1].DependsOn = []string{"z"}
	expect(t, Approve(p, "ana"), "unknown node z")
	if p.Approval != nil {
		t.Error("approval recorded despite findings")
	}
}

func TestVerifyLifecycle(t *testing.T) {
	root := t.TempDir()
	p := mustParse(t, valid)
	if _, _, fs := Verify(root, p, "a", "", time.Minute); len(fs) != 1 || !strings.Contains(fs[0].Problem, "neither approval nor touches") {
		t.Fatalf("unapproved verify: %v", fs)
	}
	expect(t, Approve(p, "ana"))
	if _, _, fs := Verify(root, p, "b", "", time.Minute); len(fs) != 1 || !strings.Contains(fs[0].Problem, "a, which is not completed") {
		t.Fatalf("verify before dependency: %v", fs)
	}

	// b fails until a ran, then passes.
	p.Nodes[1].Verification = "test -f a.txt"
	ok, _, fs := Verify(root, p, "a", "", time.Minute)
	if !ok || len(fs) > 0 || p.Nodes[0].Status != Completed || *p.Nodes[0].Evidence.Exit != 0 {
		t.Fatalf("a: ok=%v %v %+v", ok, fs, p.Nodes[0])
	}
	os.Remove(filepath.Join(root, "a.txt"))
	ok, _, _ = Verify(root, p, "b", "", time.Minute)
	if ok || p.Nodes[1].Status != Running || *p.Nodes[1].Evidence.Exit != 1 {
		t.Fatalf("b should fail and run: %+v", p.Nodes[1])
	}

	// Blocking b makes c wait.
	p.Nodes[1].Status, p.Nodes[1].Notes = Blocked, "needs a.txt"
	var out bytes.Buffer
	expect(t, Next(&out, root, p))
	if got := p.Nodes[2].WaitingOn; len(got) != 1 || got[0] != "b" {
		t.Errorf("waiting_on: %v", got)
	}
	if !strings.Contains(out.String(), "WAITING  c: on blocked b") || !strings.Contains(out.String(), "nothing can run") {
		t.Errorf("next output:\n%s", out.String())
	}

	// After a fix, b passes and c needs the human.
	os.WriteFile(filepath.Join(root, "a.txt"), nil, 0o644)
	if ok, _, _ := Verify(root, p, "b", "", time.Minute); !ok || p.Nodes[2].WaitingOn != nil {
		t.Fatalf("b after fix: %+v / %+v", p.Nodes[1], p.Nodes[2])
	}
	if _, _, fs := Verify(root, p, "c", "", time.Minute); len(fs) != 1 || !strings.Contains(fs[0].Fix, "--confirmed") {
		t.Fatalf("human node without confirmation: %v", fs)
	}
	if ok, _, _ := Verify(root, p, "c", "ana read it", time.Minute); !ok || p.Nodes[2].Evidence.Human != "ana read it" {
		t.Fatalf("human node: %+v", p.Nodes[2])
	}
	out.Reset()
	expect(t, Next(&out, root, p))
	if !strings.Contains(out.String(), "3 of 3 nodes completed") || !strings.Contains(out.String(), "check the whole result against the goal") {
		t.Errorf("final next:\n%s", out.String())
	}
	expect(t, Check(p))
}

func TestVerifyTimeout(t *testing.T) {
	p := mustParse(t, strings.Replace(valid, "touch a.txt", "sleep 5", 1))
	expect(t, Approve(p, "ana"))
	ok, out, _ := Verify(t.TempDir(), p, "a", "", 100*time.Millisecond)
	if ok || *p.Nodes[0].Evidence.Exit != -1 || !strings.Contains(out, "timed out") {
		t.Errorf("ok=%v exit=%v out=%q", ok, *p.Nodes[0].Evidence.Exit, out)
	}
}

func TestSaveRoundTrip(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "progress", Dir), 0o755)
	rel := "progress/plans/demo.yaml"
	os.WriteFile(filepath.Join(root, rel), []byte(valid), 0o644)
	p, fs := Load(root, rel)
	expect(t, fs)
	expect(t, Approve(p, "ana"))
	if err := p.Save(root); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, rel))
	if !strings.HasPrefix(string(b), "# Plan for task demo.") || !strings.Contains(string(b), "depends_on: [a]") {
		t.Errorf("saved file:\n%s", b)
	}
	q, fs := Load(root, rel)
	expect(t, fs)
	expect(t, Check(q))
	if q.Approval.Hash != p.Hash() {
		t.Error("hash changed on round trip")
	}
}

func TestCheckDir(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "progress", Dir), 0o755)
	os.WriteFile(filepath.Join(root, "progress/plans/other.yaml"), []byte(valid), 0o644)
	expect(t, CheckDir(root, "progress", map[string]string{"x": "todo"}),
		`plan for task "demo" is in other.yaml`, "task demo is not in tasks.yaml")
	expect(t, CheckDir(root, "progress", nil), `plan for task "demo" is in other.yaml`)

	os.Rename(filepath.Join(root, "progress/plans/other.yaml"), filepath.Join(root, "progress/plans/demo.yaml"))
	expect(t, CheckDir(root, "progress", map[string]string{"demo": "in-progress", "solo": "in-progress"}),
		"task solo is in-progress without a plan")
	expect(t, CheckDir(root, "progress", map[string]string{"demo": "done"}),
		"task demo is done but node a is pending", "node b is pending", "node c is pending")
}

func TestPlanStatus(t *testing.T) {
	p := mustParse(t, valid)
	if p.Derive() != Draft {
		t.Errorf("unapproved: %s", p.Derive())
	}
	Approve(p, "ana")
	if p.Derive() != Approved {
		t.Errorf("approved: %s", p.Derive())
	}
	p.Nodes[0].Status = Running
	if p.Derive() != PlanRunning {
		t.Errorf("running: %s", p.Derive())
	}
	p.Nodes[1].Status = Blocked
	if p.Derive() != PlanBlocked {
		t.Errorf("blocked: %s", p.Derive())
	}
	for i := range p.Nodes {
		p.Nodes[i].Status = Completed
	}
	if p.Derive() != PlanCompleted {
		t.Errorf("completed: %s", p.Derive())
	}

	dir := t.TempDir()
	q := mustParse(t, valid)
	q.path = "p.yaml"
	Approve(q, "ana")
	if err := q.Save(dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "p.yaml")); !strings.Contains(string(b), "\nstatus: approved\n") {
		t.Errorf("Save did not write the status:\n%s", b)
	}
}

func TestCheckPlanStatus(t *testing.T) {
	missing := mustParse(t, strings.Replace(valid, "status: draft\n", "", 1))
	expect(t, Check(missing), "plan has no status")
	bad := mustParse(t, strings.Replace(valid, "status: draft\n", "status: done\n", 1))
	expect(t, Check(bad), `invalid status "done"`)
	lie := mustParse(t, strings.Replace(valid, "status: draft\n", "status: completed\n", 1))
	expect(t, Check(lie), "plan says completed but is draft")

	// pok plan next corrects a missing or stale status instead of refusing.
	stale := mustParse(t, strings.Replace(valid, "status: draft\n", "", 1))
	Approve(stale, "ana")
	if fs := Next(&bytes.Buffer{}, t.TempDir(), stale); len(fs) > 0 || stale.Status != Approved {
		t.Errorf("next: %v, status %q", fs, stale.Status)
	}
}

func TestUnapprovedPlanWithTouches(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "progress", "plans"), 0o755)
	os.WriteFile(filepath.Join(root, "progress", "protected.yaml"), []byte("paths:\n  - go.mod\n  - .github/\n"), 0o644)
	src := strings.Replace(valid, "status: draft\n", "status: draft\ntouches: [a.txt]\n", 1)
	p, fs := Parse("progress/plans/demo.yaml", []byte(src))
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	// Outside every protected path: it runs without approval.
	if ok, _, fs := Verify(root, p, "a", "", time.Minute); !ok || len(fs) > 0 {
		t.Fatalf("unprotected plan: %v %v", ok, fs)
	}
	if p.Derive() != PlanRunning {
		t.Errorf("status %q, want running", p.Derive())
	}
	expect(t, Check(p))

	// A protected path stops it, in next and verify, until the human approves.
	p.Touches = []string{"a.txt", ".github/workflows/ci.yml"}
	expect(t, Next(&bytes.Buffer{}, root, p), `touches ".github/workflows/ci.yml" includes protected path ".github/"`)
	if _, _, fs := Verify(root, p, "b", "", time.Minute); len(fs) != 1 {
		t.Errorf("verify of a protected plan: %v", fs)
	}
	expect(t, Gate(p, []string{".github/"}, false), "includes protected path")
	expect(t, Approve(p, "ana"))
	expect(t, Next(&bytes.Buffer{}, root, p))

	// The protected file protects itself, even without a list.
	q := mustParse(t, strings.Replace(valid, "status: draft\n", "status: draft\ntouches: [progress/]\n", 1))
	expect(t, Gate(q, []string{"progress/protected.yaml"}, true), "protected.yaml")
	// A plan that waits for approval with every node pending passes plan check.
	expect(t, Gate(q, []string{"progress/protected.yaml"}, false))
}

func TestTouchesHash(t *testing.T) {
	p := mustParse(t, valid)
	before := p.Hash()
	p.Touches = []string{}
	if p.Hash() != before {
		t.Error("empty touches changed the hash")
	}
	p.Touches = []string{"a.txt"}
	if p.Hash() == before {
		t.Error("touches are not in the hash")
	}
	p.Touches = []string{"["}
	expect(t, CheckStructure(p), "not valid")
}
