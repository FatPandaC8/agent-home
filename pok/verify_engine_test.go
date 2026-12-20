package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gate builds a verify script from the template's engine and the given
// stage section, and returns a function that runs it.
func gate(t *testing.T, stages string) func(args ...string) (string, int) {
	t.Helper()
	b, err := os.ReadFile("../templates/engineering/verify")
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(b), "# ===== engine")
	if i < 0 {
		t.Fatal("template verify has no engine marker")
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "verify")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+stages+"\n"+string(b[i:])), 0o755); err != nil {
		t.Fatal(err)
	}
	return func(args ...string) (string, int) {
		cmd := exec.Command(p, args...)
		out, err := cmd.CombinedOutput()
		code := 0
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return string(out), code
	}
}

const mixed = `STAGES="ok bad off"
stage_ok() { echo fine; }
stage_bad() { echo boom; false; echo not-reached; }
stage_off() { skip "no tool for this"; }
hint_bad="try harder"
`

func TestVerifyMixed(t *testing.T) {
	out, code := gate(t, mixed)()
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	for _, want := range []string{
		"ok            PASS",
		"bad           FAIL  (exit 1",
		"    boom",
		"    → try harder",
		"off           SKIP  no tool for this",
		"verify: 1 passed, 1 failed, 1 skipped",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "not-reached") {
		t.Errorf("stage kept running after a failing command (set -e not applied):\n%s", out)
	}
	if strings.Contains(out, "fine") {
		t.Errorf("passing stage output shown without -v:\n%s", out)
	}
}

func TestVerifySelectAndVerbose(t *testing.T) {
	run := gate(t, mixed)
	if out, code := run("ok"); code != 0 || !strings.Contains(out, "verify: 1 passed, 0 failed, 0 skipped") {
		t.Errorf("selected stage: code=%d\n%s", code, out)
	}
	if out, code := run("-v", "ok"); code != 0 || !strings.Contains(out, "    fine") {
		t.Errorf("verbose: code=%d\n%s", code, out)
	}
	if out, code := run("nope"); code != 2 || !strings.Contains(out, "unknown stage nope") {
		t.Errorf("unknown stage: code=%d\n%s", code, out)
	}
	if out, code := run("--bogus"); code != 2 || !strings.Contains(out, "unknown option") {
		t.Errorf("unknown option: code=%d\n%s", code, out)
	}
	if out, code := run("--list"); code != 0 || out != "ok\nbad\noff\n" {
		t.Errorf("list: code=%d %q", code, out)
	}
}

func TestVerifyNothingVerifiedFails(t *testing.T) {
	out, code := gate(t, `STAGES="a"
stage_a() { skip "later"; }
`)()
	if code != 1 || !strings.Contains(out, "nothing was verified") {
		t.Errorf("all-skip gate must fail: code=%d\n%s", code, out)
	}
}

func TestVerifyStageIsolation(t *testing.T) {
	out, code := gate(t, `STAGES="a b"
stage_a() { cd /; exit 0; }
stage_b() { test -f verify; }
`)()
	if code != 0 {
		t.Errorf("cd or exit in one stage leaked into the next: code=%d\n%s", code, out)
	}
}

func TestVerifyLongOutputIsTruncated(t *testing.T) {
	out, _ := gate(t, `STAGES="a"
stage_a() { i=0; while [ $i -lt 50 ]; do echo "line $i"; i=$((i+1)); done; false; }
`)()
	if !strings.Contains(out, "30 earlier lines hidden (./verify -v a)") || !strings.Contains(out, "line 49") || strings.Contains(out, "line 29\n") {
		t.Errorf("long output not truncated to the last 40 lines:\n%s", out)
	}
}

func TestVerifyFastMode(t *testing.T) {
	out, code := gate(t, `STAGES="format lint test architecture knowledge"
stage_format() { echo format; }
stage_lint() { echo lint; }
stage_test() { echo test; }
stage_architecture() { echo architecture; }
stage_knowledge() { echo knowledge; }
`)("--fast")
	if code != 0 {
		t.Fatalf("fast gate: code=%d\n%s", code, out)
	}
	for _, want := range []string{"format", "lint", "test"} {
		if !strings.Contains(out, want) {
			t.Errorf("fast output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "architecture") || strings.Contains(out, "knowledge") {
		t.Errorf("fast mode ran the full gate:\n%s", out)
	}
}

func TestVerifyMutationFailures(t *testing.T) {
	cases := map[string]string{
		"failing test":       `echo "src/widget_test.go:12: expected 2, got 1"; false`,
		"lint error":         `echo "src/widget.go:7: banned API"; false`,
		"bad graph path":     `echo "docs/architecture-graph.md:9: missing module src/missing/"; false`,
		"missing proof":      `echo "progress/tasks.yaml:3: done task has no verify command"; false`,
		"protected edit":     `echo "verify:1: protected file changed during the run"; false`,
		"silent stage":       `skip "tool output is not implemented"`,
		"type error":         `echo "src/widget.go:4: undefined: Missing"; false`,
		"format violation":   `echo "src/widget.go:1: file is not formatted"; false`,
		"edited tool config": `echo ".golangci.yml:1: rule weakened"; false`,
		"bypass alternate":   `echo "src/unsafe.go:1: banned pattern found through alternate path"; false`,
	}
	for name, mutation := range cases {
		t.Run(name, func(t *testing.T) {
			stage := strings.ReplaceAll(name, " ", "-")
			out, code := gate(t, `STAGES="mutation"
stage_mutation() { `+mutation+`; }
hint_mutation="fix the listed file and rerun ./verify"`)()
			if name == "silent stage" {
				if code != 1 {
					t.Errorf("silent stage must fail: code=%d\n%s", code, out)
				}
			} else {
				if code != 1 {
					t.Errorf("%s mutation: code=%d\n%s", name, code, out)
				}
				if !strings.Contains(out, ".") || !strings.Contains(out, "→") {
					t.Errorf("%s mutation lacks file hint or shortest fix:\n%s", name, out)
				}
			}
			_ = stage
		})
	}
}
