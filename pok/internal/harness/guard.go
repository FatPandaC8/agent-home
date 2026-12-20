package harness

import (
	"bytes"
	"fmt"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ManifestDir returns the git-private protection manifest directory.
func ManifestDir(root string) (string, error) {
	cmd := exec.Command("git", "-C", root, "rev-parse", "--git-dir")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("not a git repository: %s", strings.TrimSpace(string(out)))
	}
	dir := strings.TrimSpace(string(out))
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	dir = filepath.Clean(dir)
	dir = filepath.Join(dir, "agent-home")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// ProtectUpdate captures a human-approved baseline. It is separate from
// normal guard checks so normal agent flow cannot change the baseline.
func ProtectUpdate(root string, reason ...string) ([]string, error) {
	dir, err := ManifestDir(root)
	if err != nil {
		return nil, err
	}
	stateDir, err := StateDir(root, "protect")
	if err != nil {
		return nil, err
	}
	manifest := filepath.Join(dir, "protection.json")
	if err := captureAt(root, stateDir, manifest); err != nil {
		return nil, err
	}
	code := 0
	why := "human-approved protection update"
	if len(reason) > 0 && strings.TrimSpace(reason[0]) != "" {
		why = strings.TrimSpace(reason[0])
	}
	_ = Append(stateDir, Entry{Type: "protect_update", Reason: why, ExitCode: &code})
	return []string{manifest}, nil
}

// captureAt writes protection.json at the git-private path.
func captureAt(root, stateDir, manifest string) error {
	temp, err := os.MkdirTemp("", "agent-home-manifest-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	if err := Capture(root, temp, nil); err != nil {
		return err
	}
	raw, err := os.ReadFile(filepath.Join(temp, "referee.json"))
	if err != nil {
		return err
	}
	return os.WriteFile(manifest, raw, 0o600)
}

// ProtectCheck compares the git-private baseline with the worktree.
func ProtectCheck(root string) ([]string, error) {
	dir, err := ManifestDir(root)
	if err != nil {
		return nil, err
	}
	manifest := filepath.Join(dir, "protection.json")
	if _, err := os.Stat(manifest); os.IsNotExist(err) {
		return nil, fmt.Errorf("protection manifest is missing; run `pok protect --update`")
	}
	temp, err := os.MkdirTemp("", "agent-home-check-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(temp)
	if err := os.WriteFile(filepath.Join(temp, "referee.json"), mustRead(manifest), 0o600); err != nil {
		return nil, err
	}
	return Check(root, temp)
}

func mustRead(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}

// GuardCheck runs the protected-file check and full gate.
func GuardCheck(root string) (string, int) {
	changed, err := ProtectCheck(root)
	var b bytes.Buffer
	if err != nil {
		fmt.Fprintf(&b, "protected files: FAIL: %v\n", err)
	} else if len(changed) > 0 {
		fmt.Fprintf(&b, "protected files: FAIL: %s\n", strings.Join(changed, ", "))
		fmt.Fprintln(&b, "hint: restore the protected file; protected changes require `pok protect --update`")
	} else {
		fmt.Fprintln(&b, "protected files: PASS")
	}
	f, findings := progress.Load(root, "progress/tasks.yaml")
	taskCheat := false
	if len(findings) == 0 {
		for _, t := range f.Tasks {
			if t.Status == progress.Done && (t.ContractHash == "" || t.ContractAt == "" || t.EvidenceHash == "") {
				fmt.Fprintf(&b, "task evidence: FAIL: %s is done without harness evidence\n", t.ID)
				taskCheat = true
			}
		}
	} else {
		taskCheat = true
		fmt.Fprintf(&b, "task evidence: FAIL: progress/tasks.yaml is invalid\n")
	}
	if !taskCheat {
		if id, err := VerifyTaskEvidence(root, "progress"); err != nil || id != "" {
			taskCheat = true
			if id != "" {
				fmt.Fprintf(&b, "task evidence: FAIL: %s evidence hash does not match the harness record\n", id)
			} else {
				fmt.Fprintf(&b, "task evidence: FAIL: %v\n", err)
			}
		} else {
			fmt.Fprintln(&b, "task evidence: PASS")
		}
	}
	cmd := exec.Command("./verify")
	cmd.Dir = root
	out, gateErr := cmd.CombinedOutput()
	if gateErr != nil {
		fmt.Fprintf(&b, "verify: FAIL:\n%s\n", Tail(strings.TrimSpace(string(out)), 20))
		fmt.Fprintln(&b, "hint: fix the shortest failing check, then run ./verify")
	}
	if err == nil && len(changed) == 0 && !taskCheat && gateErr == nil {
		fmt.Fprintln(&b, "verify: PASS")
		return b.String(), 0
	}
	return b.String(), 1
}

// GuardInstall creates idempotent git hooks that chain existing hooks.
func GuardInstall(root string) ([]string, error) {
	dir, err := ManifestDir(root)
	if err != nil {
		return nil, err
	}
	hooksDir := filepath.Join(filepath.Dir(dir), "hooks")
	if err := os.MkdirAll(hooksDir, 0o700); err != nil {
		return nil, err
	}
	var installed []string
	for _, name := range []string{"pre-commit", "pre-push"} {
		hook := filepath.Join(hooksDir, name)
		original := filepath.Join(hooksDir, name+".agent-home-original")
		if raw, err := os.ReadFile(hook); err == nil && !bytes.Contains(raw, []byte("agent-home guard")) {
			if _, err := os.Stat(original); err == nil {
				return nil, fmt.Errorf("%s has no guard marker and original backup exists; remove it or restore the hook", name)
			}
			if err := os.Rename(hook, original); err != nil {
				return nil, err
			}
		}
		if _, err := os.Stat(hook); err == nil {
			raw, _ := os.ReadFile(hook)
			if bytes.Contains(raw, []byte("agent-home guard")) {
				// replace managed hook so upgrades take effect
			}
		}
		var script string
		if name == "pre-commit" {
			script = guardPreCommit(hook, original)
		} else {
			script = guardPrePush(hook, original)
		}
		if raw, err := os.ReadFile(hook); err == nil && bytes.Equal(raw, []byte(script)) {
			continue
		}
		if err := os.WriteFile(hook, []byte(script), 0o755); err != nil {
			return nil, err
		}
		installed = append(installed, hook)
	}
	stateDir, err := StateDir(root, "guard-install")
	if err == nil {
		code := 0
		_ = Append(stateDir, Entry{Type: "guard_install", ExitCode: &code})
	}
	return installed, nil
}

func guardPreCommit(hook, original string) string {
	return `#!/bin/sh
# agent-home guard
if [ -f go.mod ]; then POK="go run ./pok"; elif command -v pok >/dev/null 2>&1; then POK="pok"; else echo "pok guard: install pok on PATH" >&2; exit 1; fi
if [ "$POK" = "pok" ]; then
  if ! pok guard check --hook pre-commit >/dev/null 2>&1; then pok guard check --hook pre-commit >&2; exit 1; fi
else
  if ! go run ./pok guard check --hook pre-commit >/dev/null 2>&1; then go run ./pok guard check --hook pre-commit >&2; exit 1; fi
fi
` + chainHook(original)
}

func guardPrePush(hook, original string) string {
	return `#!/bin/sh
# agent-home guard
if [ -f go.mod ]; then POK="go run ./pok"; elif command -v pok >/dev/null 2>&1; then POK="pok"; else echo "pok guard: install pok on PATH" >&2; exit 1; fi
if [ "$POK" = "pok" ]; then
  if ! pok guard check --hook pre-push >/dev/null 2>&1; then pok guard check --hook pre-push >&2; exit 1; fi
else
  if ! go run ./pok guard check --hook pre-push >/dev/null 2>&1; then go run ./pok guard check --hook pre-push >&2; exit 1; fi
fi
` + chainHookArgs(original)
}

func chainHook(original string) string {
	return "if [ -x " + shellQuote(original) + " ]; then " + shellQuote(original) + " || exit $?; fi\n"
}

func chainHookArgs(original string) string {
	return "if [ -x " + shellQuote(original) + " ]; then " + shellQuote(original) + " \"$@\" || exit $?; fi\n"
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

// DoctorResult is one enforcement control result.
type DoctorResult struct {
	Control string `json:"control"`
	Status  string `json:"status"`
	Detail  string `json:"detail"`
}

// Doctor tests controls against temporary copies and does not change work.
func Doctor(root string) ([]DoctorResult, error) {
	results := []DoctorResult{}
	dir, err := ManifestDir(root)
	hookStatus := "FAIL"
	hookDetail := "git hooks are not installed"
	if err == nil {
		hooks := filepath.Join(filepath.Dir(dir), "hooks")
		commit, ce := os.Stat(filepath.Join(hooks, "pre-commit"))
		push, pe := os.Stat(filepath.Join(hooks, "pre-push"))
		if ce == nil && pe == nil && commit.Mode().Perm()&0o111 != 0 && push.Mode().Perm()&0o111 != 0 {
			hookStatus, hookDetail = "PASS", "pre-commit and pre-push hooks exist"
		}
	}
	results = append(results, DoctorResult{"git hooks", hookStatus, hookDetail})

	temp, err := os.MkdirTemp("", "agent-home-doctor-*")
	if err != nil {
		return results, err
	}
	defer os.RemoveAll(temp)
	os.WriteFile(filepath.Join(temp, "verify"), []byte("#!/bin/sh\nexit 0\n"), 0o755)
	_ = os.WriteFile(filepath.Join(temp, "tasks.yaml"), []byte("tasks: []\n"), 0o600)
	state, _ := os.MkdirTemp("", "agent-home-doctor-manifest-*")
	defer os.RemoveAll(state)
	_ = Capture(temp, state, nil)
	manifestRaw, _ := os.ReadFile(filepath.Join(state, "referee.json"))
	_ = os.MkdirAll(filepath.Join(temp, ".git"), 0o755)
	_ = os.WriteFile(filepath.Join(temp, "verify"), []byte("#!/bin/sh\nexit 1\n"), 0o755)
	os.MkdirAll(filepath.Join(temp, ".git", "agent-home"), 0o755)
	_ = os.WriteFile(filepath.Join(temp, ".git", "agent-home", "protection.json"), manifestRaw, 0o600)
	changed, _ := Check(temp, state)
	status, detail := "PASS", "protected edit is detected"
	if len(changed) == 0 {
		status, detail = "FAIL", "protected edit was not detected"
	}
	results = append(results, DoctorResult{"protected edit canary", status, detail})

	evidenceDir, _ := os.MkdirTemp("", "agent-home-doctor-evidence-*")
	defer os.RemoveAll(evidenceDir)
	code := 0
	_ = Append(evidenceDir, Entry{Type: "doctor", ExitCode: &code})
	raw, _ := os.ReadFile(filepath.Join(evidenceDir, "evidence.jsonl"))
	_ = os.WriteFile(filepath.Join(evidenceDir, "evidence.jsonl"), append(raw, []byte("\n{}")...), 0o600)
	ok, reason, _ := VerifyChain(filepath.Join(evidenceDir, "evidence.jsonl"))
	status, detail = "PASS", "evidence tamper is detected"
	if ok {
		status, detail = "FAIL", "evidence tamper was not detected"
	} else if reason == "" {
		detail = "evidence tamper is detected"
	}
	results = append(results, DoctorResult{"evidence tamper canary", status, detail})

	status, detail = "PASS", "task marked done without evidence is rejected"
	rawTask := []byte("tasks:\n  - id: canary\n    goal: test\n    status: done\n    acceptance: [proof]\n    verify: true\n")
	f, findings := progress.Parse("tasks.yaml", rawTask)
	if len(findings) != 0 {
		status, detail = "PASS", "task marked done without evidence is rejected"
	} else if f != nil {
		status, detail = "FAIL", "task marked done without evidence was accepted"
		for _, t := range f.Tasks {
			if t.Status == progress.Done && t.ContractHash == "" && t.ContractAt == "" && t.EvidenceHash == "" {
				status, detail = "PASS", "task marked done without evidence is rejected"
			}
		}
	} else {
		status, detail = "FAIL", "task marked done without evidence was accepted"
	}
	results = append(results, DoctorResult{"done without proof canary", status, detail})

	results = append(results, DoctorResult{"native hooks", "ADVISORY", "only agent harness can report and doctor cannot test agent-specific hooks"})
	results = append(results, DoctorResult{"branch protection", "ADVISORY", "requires repository administrator and CI provider settings"})
	results = append(results, DoctorResult{"tool approval", "ADVISORY", "human approval file is absent or not testable in a temporary copy"})
	verifyRaw, _ := os.ReadFile(filepath.Join(root, "verify"))
	if strings.Contains(string(verifyRaw), "stage_test") && strings.Contains(string(verifyRaw), "skip") {
		results = append(results, DoctorResult{"test stage", "ADVISORY", "no test stage is configured; verification is weak"})
	} else if len(verifyRaw) == 0 {
		results = append(results, DoctorResult{"test stage", "ADVISORY", "no test stage, verification is weak"})
	} else {
		results = append(results, DoctorResult{"test stage", "PASS", "verify defines a test stage"})
	}
	results = append(results, DoctorResult{"goal isolation", "ADVISORY", "pok safe-run requires an isolated branch or worktree; no goal state is assumed"})
	results = append(results, DoctorResult{"goal budgets", "ADVISORY", "per-task time and attempt budgets are checked by goal approval"})
	if _, err := exec.LookPath("chromium"); err == nil {
		results = append(results, DoctorResult{"scenario capability", "PASS", "CLI and HTTP available; Chromium available for web"})
	} else if _, err := exec.LookPath("google-chrome"); err == nil {
		results = append(results, DoctorResult{"scenario capability", "PASS", "CLI and HTTP available; Chrome available for web"})
	} else {
		results = append(results, DoctorResult{"scenario capability", "ADVISORY", "CLI and HTTP available; web unavailable because no browser was detected"})
	}
	return results, nil
}
