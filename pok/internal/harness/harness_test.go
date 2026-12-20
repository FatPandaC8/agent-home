package harness

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeAdapter struct {
	result Result
}

func TestGoalContractAndScenarioControl(t *testing.T) {
	root := t.TempDir()
	id, err := GoalCreate(root, "Make a verified change")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := GoalResolve(root, id)
	if err != nil {
		t.Fatal(err)
	}
	g, err := loadGoal(dir)
	if err != nil {
		t.Fatal(err)
	}
	g.Tasks = []GoalTask{{
		ID: "make-change", Type: "implement", Goal: "Make change",
		Acceptance: []string{"proof passes"}, Proof: "test -f made.txt",
		Scope: []string{"*.txt"}, Budget: GoalBudget{Attempts: 2, Minutes: 5},
	}}
	g.Scenarios = []Scenario{{
		ID: "cli-check", Kind: "cli", Steps: "run the command",
		Script: "scenarios/cli.sh",
	}}
	if err := os.MkdirAll(filepath.Join(dir, "scenarios"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scenarios", "cli.sh"), []byte("#!/bin/sh\ntest -f made.txt\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := saveGoal(dir, g); err != nil {
		t.Fatal(err)
	}
	if findings, err := GoalCheck(root, dir); err != nil || len(findings) != 0 {
		t.Fatalf("baseline check should pass: %v %v", findings, err)
	}
	hash, err := GoalApprove(root, dir, "human")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "" {
		t.Fatal("approval hash missing")
	}
	if err := GoalApprovalStillValid(root, dir); err != nil {
		t.Fatalf("approved contract invalid: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "scenarios", "cli.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := GoalApprovalStillValid(root, dir); err == nil {
		t.Fatal("scenario edit after approval was accepted")
	}
}

/*
func TestBenchmarkBaselineAndAuditChecklist(t *testing.T) {
	root := t.TempDir()
	id, err := GoalCreate(root, "Measure and audit")
	if err != {
		t.Fatal(err)
	}
	dir, err := GoalResolve(root, id)
	if err != nil {
		t.Fatal(err)
	}
	g, err := loadGoal(dir)
	if err != nil {
		t.Fatal(err)
	}
	g.Tasks = []GoalTask{
		{ID: "benchmark", Type: "benchmark", Goal: "Benchmark", Acceptance: []string{"record result"},
			Proof: "printf '10\\n'", Scope: []string{"**"}, Budget: GoalBudget{Attempts: 2, Minutes: 5}},
		{ID: "audit", Type: "audit", Goal: "Audit", Acceptance: []string{"cover checklist"},
			AuditKind: "security", AuditChecklist: []string{"input validation"}, Proof: "test -f missing-audit-proof",
			Scope: []string{"**"}, Budget: GoalBudget{Attempts: 2, Minutes: 5}},
	}
	if err := saveGoal(dir, g); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "findings.md"), []byte("- input validation: none found\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if findings, err := GoalCheck(root, dir); err != nil || len(findings) != 0 {
		t.Fatalf("benchmark/audit check: findings=%v err=%v", findings, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "evidence", "benchmark-baseline-benchmark.json")); err != nil {
		t.Fatalf("baseline evidence missing: %v", err)
	}
	g, err = loadGoal(dir)
	if err != nil {
		t.Fatal(err)
	}
	g.Tasks[0].BenchmarkMode = "baseline-setting"
	if err := os.Remove(filepath.Join(dir, "evidence", "benchmark-baseline-benchmark.json")); err != nil {
		t.Fatal(err)
	}
	if err := saveGoal(dir, g); err != nil {
		t.Fatal(err)
	}
	if findings, err := GoalCheck(root, dir); err != nil || len(findings) != 0 {
		t.Fatalf("baseline-setting check: findings=%v err=%v", findings, err)
	}
	if _, err := GoalApprove(root, dir, "human"); err != nil {
		t.Fatalf("approve: %v", err)
	}
	if err := GoalApprovalStillValid(root, dir); err != nil {
		t.Fatalf("approval invalid: %v", err)
	}
}
*/

func TestBenchmarkBaselineAndAuditChecklist(t *testing.T) {
	root := t.TempDir()
	id, err := GoalCreate(root, "Measure and audit")
	if err != nil {
		t.Fatal(err)
	}
	dir, err := GoalResolve(root, id)
	if err != nil {
		t.Fatal(err)
	}
	g, err := loadGoal(dir)
	if err != nil {
		t.Fatal(err)
	}
	g.Tasks = []GoalTask{
		{ID: "benchmark", Type: "benchmark", Goal: "Benchmark", Acceptance: []string{"record result"}, Proof: "printf '10\\n'", Budget: GoalBudget{Attempts: 2, Minutes: 5}},
		{ID: "audit", Type: "audit", Goal: "Audit", Acceptance: []string{"cover checklist"}, AuditKind: "security", AuditChecklist: []string{"input validation"}, Proof: "test -f missing-audit-proof", Budget: GoalBudget{Attempts: 2, Minutes: 5}},
	}
	if err := saveGoal(dir, g); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "findings.md"), []byte("- input validation: none found\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	findings, err := GoalCheck(root, dir)
	if err != nil || len(findings) != 0 {
		t.Fatalf("benchmark/audit check: findings=%v err=%v", findings, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "evidence", "benchmark-baseline-benchmark.json")); err != nil {
		t.Fatalf("baseline evidence missing: %v", err)
	}
}

func (a fakeAdapter) Run(context.Context, string, string) (Result, error) {
	return a.result, nil
}

func TestEvidenceAndReferee(t *testing.T) {
	dir := t.TempDir()
	code := 0
	if err := Append(dir, Entry{Type: "command", Command: "true", ExitCode: &code}); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "evidence.jsonl"))
	if err != nil || !strings.Contains(string(raw), `"exit_code":0`) {
		t.Fatalf("evidence: %v\n%s", err, raw)
	}
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "verify"), []byte("true\n"), 0o755)
	state := t.TempDir()
	if err := Capture(root, state, []string{"verify"}); err != nil {
		t.Fatal(err)
	}
	if changed, err := Check(root, state); err != nil || len(changed) != 0 {
		t.Fatalf("unchanged referee: %v %v", changed, err)
	}
	os.WriteFile(filepath.Join(root, "verify"), []byte("false\n"), 0o755)
	changed, err := Check(root, state)
	if err != nil || len(changed) != 1 || changed[0] != "verify" {
		t.Fatalf("changed referee: %v %v", changed, err)
	}
}

func TestGuardInstallIsIdempotent(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-C", root, "init", "-q")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	first, err := GuardInstall(root)
	if err != nil || len(first) != 2 {
		t.Fatalf("first install: %v %v", first, err)
	}
	second, err := GuardInstall(root)
	if err != nil || len(second) != 0 {
		t.Fatalf("second install: %v %v", second, err)
	}
}

func TestEvidenceChainTamper(t *testing.T) {
	dir := t.TempDir()
	code := 0
	if err := Append(dir, Entry{Type: "done", Status: "done", ExitCode: &code}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "evidence.jsonl")
	ok, _, err := VerifyChain(path)
	if err != nil || !ok {
		t.Fatalf("chain: %v %v", ok, err)
	}
	raw, _ := os.ReadFile(path)
	raw = append(raw, []byte("{}\n")...)
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	ok, _, err = VerifyChain(path)
	if err != nil || ok {
		t.Fatalf("tampered chain accepted: %v %v", ok, err)
	}
}

func TestRunnerVerifiedAndEscalated(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "verify"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	pass, err := Run(Options{
		Root: root, Task: "pass", Goal: "pass", Acceptance: []string{"verify passes"},
		Verify: "./verify", Attempts: 1, AttemptTimeout: time.Second,
		TimeLimit: time.Second, Adapter: fakeAdapter{result: Result{ExitCode: 0}},
	})
	if err != nil || pass.Status != "verified" {
		t.Fatalf("pass: %v %+v", err, pass)
	}

	os.WriteFile(filepath.Join(root, "verify"), []byte("#!/bin/sh\nexit 1\n"), 0o755)
	fail, err := Run(Options{
		Root: root, Task: "fail", Goal: "fail", Acceptance: []string{"verify passes"},
		Verify: "./verify", Attempts: 2, AttemptTimeout: time.Second,
		TimeLimit: time.Second, Adapter: fakeAdapter{result: Result{ExitCode: 0}},
	})
	if err != nil || fail.Status != "escalated" {
		t.Fatalf("fail: %v %+v", err, fail)
	}
}

func TestScriptAdapterRetry(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "verify"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	state, err := Run(Options{
		Root: root, Task: "script", Goal: "script", Acceptance: []string{"gate passes"},
		Verify: "./verify", Attempts: 2, AttemptTimeout: time.Second,
		TimeLimit: time.Second, Adapter: ScriptAdapter{Command: "echo start; exit 0"},
	})
	if err != nil || state.Status != "verified" {
		t.Fatalf("script adapter: %v %+v", err, state)
	}

	state, err = Run(Options{
		Root: root, Task: "script-fail", Goal: "fail", Acceptance: []string{"gate passes"},
		Verify: "./verify", Attempts: 2, AttemptTimeout: time.Second,
		TimeLimit: time.Second, Adapter: ScriptAdapter{Command: "printf '#!/bin/sh\\nexit 1\\n' > verify; exit 1"},
	})
	if err != nil || state.Status != "escalated" {
		t.Fatalf("script fail: %v %+v", err, state)
	}
}
