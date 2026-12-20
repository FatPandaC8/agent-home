package main

import (
	"bytes"
	"os"
	"os/exec"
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
		{[]string{"check", "diff", "--base", "0000000000000000000000000000000000000000", ".."}, 0, "nothing to compare"},
		{[]string{"check", "diff", "--base", "no-such-ref", ".."}, 2, "git merge-base"},
		{[]string{"scan", "../testdata/scan/go-module"}, 0, "test          go test (go.mod)"},
		{[]string{"scan", "--json", "../testdata/scan/go-module"}, 0, `"category": "lint"`},
		{[]string{"adopt", "--dry-run", "../testdata/scan/go-module"}, 0, "would create  .agents/enforcement/README.md"},
		{[]string{"adopt", "update", "--dry-run", "../testdata/scan/go-module"}, 0, "would create  .agents/enforcement/README.md"},
		{[]string{"adopt", "research", "--dry-run", "../testdata/scan/go-module"}, 0, "would create  brief.md"},
		{[]string{"catalog"}, 0, "Go: format=gofmt"},
		{[]string{"rule", "check", ".."}, 0, "rules: ok"},
	}
	for _, c := range cases {
		var out bytes.Buffer
		code := run(c.args, &out, &out)
		if code != c.code || !strings.Contains(out.String(), c.out) {
			t.Errorf("pok %v: code=%d (want %d), output:\n%s\nwant substring %q", c.args, code, c.code, out.String(), c.out)
		}
	}
}

func TestGoalCommands(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var out bytes.Buffer
	if code := run([]string{"goal", "Make", "the", "CLI", "verified"}, &out, &out); code != 0 {
		t.Fatalf("goal create: %d\n%s", code, out.String())
	}
	if code := run([]string{"detect"}, &out, &out); code != 0 {
		t.Fatalf("detect alias: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"goal", "check"}, &out, &out); code == 0 {
		t.Fatalf("empty goal unexpectedly passed:\n%s", out.String())
	}
	if code := run([]string{"status", "--json"}, &out, &out); code != 0 {
		t.Fatalf("status: %d\n%s", code, out.String())
	}
}

func TestRunCommandVerified(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.MkdirAll("progress", 0o755)
	os.MkdirAll("bin", 0o755)
	os.WriteFile("progress/tasks.yaml", []byte(`tasks:
  - id: demo
    goal: Make the gate pass
    status: todo
    acceptance: [gate passes]
    verify: "true"
`), 0o644)
	os.WriteFile("verify", []byte("#!/bin/sh\nexit 0\n"), 0o755)
	os.WriteFile("bin/opencode", []byte("#!/bin/sh\nexit 0\n"), 0o755)
	t.Setenv("PATH", filepath.Join(dir, "bin")+":"+os.Getenv("PATH"))
	var out bytes.Buffer
	code := run([]string{"run", "--attempts", "1", "demo"}, &out, &out)
	if code != 0 || !strings.Contains(out.String(), "verified:") {
		t.Fatalf("pok run: code=%d\n%s", code, out.String())
	}
}

func TestGuardDoctorReport(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.MkdirAll("progress", 0o755)
	os.WriteFile("progress/tasks.yaml", []byte("tasks: []\n"), 0o644)
	os.WriteFile("verify", []byte("#!/bin/sh\nexit 0\n"), 0o755)
	if out, err := exec.Command("git", "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	var out bytes.Buffer
	if code := run([]string{"guard", "install"}, &out, &out); code != 0 {
		t.Fatalf("guard install: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"protect", "--update", "--reason", "test baseline"}, &out, &out); code != 0 {
		t.Fatalf("protect update: %d\n%s", code, out.String())
	}
	out.Reset()
	if code := run([]string{"doctor"}, &out, &out); code != 0 {
		t.Fatalf("doctor: %d\n%s", code, out.String())
	}
	if !strings.Contains(out.String(), "protected edit canary") || !strings.Contains(out.String(), "ADVISORY") {
		t.Fatalf("doctor output incomplete:\n%s", out.String())
	}
	out.Reset()
	if code := run([]string{"report", "--json"}, &out, &out); code != 0 {
		t.Fatalf("report: %d\n%s", code, out.String())
	}
}

// TestPlanCommands walks one plan through approve, next and verify. Plan
// commands resolve paths from the working directory, as agents run them.
func TestPlanCommands(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	os.MkdirAll(filepath.Join("progress", "plans"), 0o755)
	os.WriteFile("progress/tasks.yaml", []byte("tasks: []\n"), 0o644)
	os.WriteFile("progress/plans/demo.yaml", []byte(`task: demo
goal: Make a file
status: draft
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
		{[]string{"tasks", "add", "demo"}, 2, "expected 2 argument(s)"},
		{[]string{"tasks", "add", "--acceptance", "f exists", "--verify", "test -f f", "demo", "Make a file"}, 0, "demo: todo"},
		{[]string{"plan"}, 2, "Usage:"},
		{[]string{"plan", "bogus"}, 2, `unknown command "plan bogus"`},
		{[]string{"plan", "check"}, 0, "the human confirms correctness and scope"},
		{[]string{"plan", "next", f}, 1, "plan has neither approval nor touches"},
		{[]string{"plan", "approve", f}, 1, "no approver given"},
		{[]string{"plan", "approve", "--by", "ana", f}, 0, "plan demo approved by ana"},
		{[]string{"tasks", "start", "demo"}, 0, "demo: in-progress"},
		{[]string{"tasks", "done", "demo"}, 1, "use harness-owned completion"},
		{[]string{"plan", "next", f}, 0, "READY    make: Create it"},
		{[]string{"plan", "verify", f}, 2, "expected 2 argument(s)"},
		{[]string{"plan", "verify", f, "make"}, 1, "FAIL  make (exit 1)"},
		{[]string{"plan", "verify", f, "make"}, 0, "PASS  make → completed"},
		{[]string{"plan", "next", f}, 0, "all nodes completed"},
		{[]string{"plan", "check"}, 0, "plans: ok"},
		{[]string{"tasks", "done", "demo"}, 1, "use harness-owned completion"},
		{[]string{"tasks", "add", "other", "Another task"}, 0, "other: todo"},
		{[]string{"tasks", "archive", "x"}, 2, "takes no arguments"},
		{[]string{"tasks", "archive"}, 0, "archive: 0 tasks moved"},
		{[]string{"tasks", "archive"}, 0, "archive: 0 tasks moved"},
		{[]string{"tasks"}, 0, "2 tasks:"},
		{[]string{"tasks", "--run"}, 0, "PASS  demo"},
		{[]string{"tasks", "add", "demo", "Again"}, 1, "task demo already exists"},
		{[]string{"plan", "check"}, 0, "plans: ok"},
		{[]string{"tasks", "block", "other", "x"}, 1, "has no acceptance criteria"},
	}
	prev := ""
	for i, s := range steps {
		rawCheck, _ := os.ReadFile("progress/tasks.yaml")
		if len(s.args) >= 2 && s.args[0] == "tasks" && s.args[1] == "archive" && !strings.Contains(string(rawCheck), "contract_hash") {
			raw, _ := os.ReadFile("progress/tasks.yaml")
			text := strings.Replace(string(raw), "status: in-progress", "status: done", 1)
			text = strings.Replace(text, "status: todo", "status: done", 1)
			text = strings.Replace(text, "verify: test -f f", "verify: test -f f\n    contract_hash: sha256:test\n    contract_at: 2026-12-20T00:00:00Z\n    evidence_hash: sha256:evidence", 1)
			_ = os.WriteFile("progress/tasks.yaml", []byte(text), 0o644)
		}
		if len(s.args) > 1 && s.args[1] == "verify" && strings.Contains(prev, "FAIL") {
			os.WriteFile("f", nil, 0o644) // the first verify fails; the fix makes the second pass
		}
		var out bytes.Buffer
		code := run(s.args, &out, &out)
		prev = out.String()
		if code != s.code || !strings.Contains(out.String(), s.out) {
			t.Fatalf("step %d: pok %v: code=%d (want %d), output:\n%s\nwant substring %q", i, s.args, code, s.code, out.String(), s.out)
		}
	}
}

// TestDoneChecksScope runs a task under a plan without approval in a git
// repository: pok tasks done accepts work inside touches and refuses work
// outside it, protected files and weakened checks.
func TestDoneChecksScope(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	sh := func(cmd string) {
		t.Helper()
		if out, err := exec.Command("sh", "-c", cmd).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, out)
		}
	}
	os.MkdirAll("progress/plans", 0o755)
	os.MkdirAll("src", 0o755)
	os.WriteFile("progress/tasks.yaml", []byte("tasks: []\n"), 0o644)
	os.WriteFile("progress/protected.yaml", []byte("paths:\n  - go.mod\n"), 0o644)
	os.WriteFile("go.mod", []byte("module m\n"), 0o644)
	os.WriteFile("src/a.go", []byte("package a\n"), 0o644)
	sh("git init -q && git add -A && git -c user.name=t -c user.email=t@t commit -q -m base")
	os.WriteFile("progress/plans/edit.yaml", []byte(`task: edit
goal: Change a
status: draft
touches: [src/]
nodes:
  - id: change
    task: Change a.go
    depends_on: []
    expected_output: a.go declares X
    verification: grep -q X src/a.go
    status: pending
`), 0o644)
	step := func(code int, want string, args ...string) {
		t.Helper()
		var out bytes.Buffer
		if got := run(args, &out, &out); got != code || !strings.Contains(out.String(), want) {
			t.Fatalf("pok %v: code=%d (want %d), output:\n%s\nwant substring %q", args, got, code, out.String(), want)
		}
	}
	step(0, "edit: todo", "tasks", "add", "--acceptance", "a.go declares X", "--verify", "grep -q X src/a.go", "edit", "Change a")
	step(0, "edit: in-progress", "tasks", "start", "edit")
	os.WriteFile("src/a.go", []byte("package a\n\nvar X = 1\n"), 0o644)
	step(0, "PASS  change", "plan", "verify", "progress/plans/edit.yaml", "change")

	os.WriteFile("notes.txt", []byte("outside\n"), 0o644)
	step(1, "notes.txt: changed outside the plan's touches", "tasks", "done", "edit")
	os.Remove("notes.txt")

	os.WriteFile("go.mod", []byte("module m\n\ngo 1.26\n"), 0o644)
	step(1, "go.mod: protected file changed under a plan that is not approved", "tasks", "done", "edit")
	sh("git checkout -q go.mod")

	os.WriteFile("src/a.go", []byte("package a\n\nvar X = 1 //no"+"lint\n"), 0o644) // split, so this file is not a suppression
	step(1, "under a plan that is not approved", "tasks", "done", "edit")
	os.WriteFile("src/a.go", []byte("package a\n\nvar X = 1\n"), 0o644)

	raw, _ := os.ReadFile("progress/tasks.yaml")
	text := strings.Replace(string(raw), "status: in-progress", "status: done", 1)
	text = strings.Replace(text, "verify: grep -q X src/a.go", "verify: grep -q X src/a.go\n    contract_hash: sha256:test\n    contract_at: 2026-12-20T00:00:00Z\n    evidence_hash: sha256:evidence", 1)
	_ = os.WriteFile("progress/tasks.yaml", []byte(text), 0o644)

	// pok check diff: code with a task change passes; code alone fails.
	step(0, "diff: ok", "check", "diff", ".")
	sh("git add -A && git -c user.name=t -c user.email=t@t commit -q -m edit")
	os.WriteFile("src/a.go", []byte("package a\n\nvar X = 2\n"), 0o644)
	step(1, "source code changed without a task", "check", "diff", ".")
	step(0, "diff: ok", "check", "diff", "--progress-dir", "src", ".")
}
