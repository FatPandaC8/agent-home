package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const valid = "../testdata/knowledge/valid"

func TestRun(t *testing.T) {
	cases := []struct {
		args []string
		code int
		out  string // substring expected in stdout+stderr
	}{
		{nil, 2, "Usage:"},
		{[]string{"help"}, 0, "Usage:"},
		{[]string{"bogus"}, 2, `unknown command "bogus"`},
		{[]string{"check", "bogus"}, 2, `unknown command "check bogus"`},
		{[]string{"version"}, 0, "pok "},
		{[]string{"check", "knowledge", valid}, 0, "knowledge: ok"},
		{[]string{"check", "knowledge", "../templates/engineering"}, 1, "unfilled template section"},
		{[]string{"check", "knowledge", valid, "extra"}, 2, "flags go before dir"},
		{[]string{"check", "knowledge", "/nonexistent"}, 2, "is not a directory"},
		{[]string{"tasks", valid}, 0, "2 tasks: 0 in-progress, 0 blocked, 1 todo, 1 done"},
		{[]string{"tasks", "--run", valid}, 0, "1 proofs run, 0 regressions"},
		{[]string{"tasks", "--progress-dir", "nope", valid}, 1, "missing tasks file"},
		{[]string{"check", "repo", ".."}, 0, "repo: ok"},
		{[]string{"check", "repo", valid}, 1, "required path is missing"},
		{[]string{"scan", "../testdata/scan/go-module"}, 0, "test          go test (go.mod)"},
		{[]string{"scan", "--json", "../testdata/scan/go-module"}, 0, `"category": "lint"`},
		{[]string{"adopt", "--dry-run", "../testdata/scan/go-module"}, 0, "would create  enforcement/adapters/go.md"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		code := run(c.args, &out, &out)
		if code != c.code || !strings.Contains(out.String(), c.out) {
			t.Errorf("pok %v: code=%d (want %d), output:\n%s\nwant substring %q", c.args, code, c.code, out.String(), c.out)
		}
	}
}

// TestPlanCommands walks one plan through approve, next and verify. Plan
// commands resolve paths from the working directory, as agents run them.
func TestPlanCommands(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.MkdirAll(filepath.Join("progress", "plans"), 0o755)
	os.WriteFile("progress/tasks.json", []byte(`{"tasks":[{"id":"demo","goal":"g","acceptance":["a"],"status":"in-progress"}]}`), 0o644)
	os.WriteFile("progress/plans/demo.yaml", []byte(`task: demo
goal: Make a file
nodes:
  - id: make
    task: Create it
    depends_on: []
    expected_output: f exists
    verification: test -f f
    status: pending
`), 0o644)
	f := "progress/plans/demo.yaml"
	steps := []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"plan"}, 2, "Usage:"},
		{[]string{"plan", "bogus"}, 2, `unknown command "plan bogus"`},
		{[]string{"plan", "check"}, 0, "the human confirms correctness and scope"},
		{[]string{"plan", "next", f}, 1, "plan is not approved"},
		{[]string{"plan", "approve", f}, 1, "no approver given"},
		{[]string{"plan", "approve", "--by", "ana", f}, 0, "plan demo approved by ana"},
		{[]string{"plan", "next", f}, 0, "READY    make: Create it"},
		{[]string{"plan", "verify", f}, 2, "expected 2 argument(s)"},
		{[]string{"plan", "verify", f, "make"}, 1, "FAIL  make (exit 1)"},
		{[]string{"plan", "verify", f, "make"}, 0, "PASS  make → completed"},
		{[]string{"plan", "next", f}, 0, "all nodes completed"},
		{[]string{"plan", "check"}, 0, "plans: ok"},
	}
	for i, s := range steps {
		if i == 9 {
			os.WriteFile("f", nil, 0o644)
		}
		var out bytes.Buffer
		code := run(s.args, &out, &out)
		if code != s.code || !strings.Contains(out.String(), s.out) {
			t.Fatalf("step %d: pok %v: code=%d (want %d), output:\n%s\nwant substring %q", i, s.args, code, s.code, out.String(), s.out)
		}
	}
}
