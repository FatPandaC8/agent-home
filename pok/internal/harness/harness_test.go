package harness

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type fakeAdapter struct {
	result Result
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
