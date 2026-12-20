package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Adapter is the small model-agnostic run interface.
type Adapter interface {
	Run(ctx context.Context, root, prompt string) (Result, error)
}

type Result struct {
	Output     string
	ExitCode   int
	Tokens     int
	Cost       float64
	ToolCalls  int
	DurationMS int64
}

// OpenCodeAdapter wraps opencode run in headless mode.
type OpenCodeAdapter struct {
	Binary string
}

// ScriptAdapter runs a tiny fake agent command. It is for tests and no model
// or harness-specific output parsing is required.
type ScriptAdapter struct {
	Command string
}

func (a ScriptAdapter) Run(ctx context.Context, root, prompt string) (Result, error) {
	start := time.Now()
	cmd := exec.CommandContext(ctx, "sh", "-c", a.Command)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 2
		}
	}
	return Result{Output: string(out), ExitCode: code, DurationMS: time.Since(start).Milliseconds()}, nil
}

func (a OpenCodeAdapter) Run(ctx context.Context, root, prompt string) (Result, error) {
	binary := a.Binary
	if binary == "" {
		binary = "opencode"
	}
	start := time.Now()
	cmd := exec.CommandContext(ctx, binary, "run", "--format", "json", prompt)
	cmd.Dir = root
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			code = 2
		}
	}
	text := strings.TrimSpace(out.String())
	r := Result{Output: text, ExitCode: code, DurationMS: time.Since(start).Milliseconds()}
	for _, line := range strings.Split(text, "\n") {
		var event map[string]any
		if json.Unmarshal([]byte(line), &event) != nil {
			continue
		}
		typ, _ := event["type"].(string)
		if strings.Contains(strings.ToLower(typ), "tool") {
			r.ToolCalls++
		}
		if n, ok := event["tokens"].(float64); ok {
			r.Tokens += int(n)
		}
		if n, ok := event["cost"].(float64); ok {
			r.Cost += n
		}
	}
	return r, nil
}

// WritePermissions creates native OpenCode edit and shell deny rules.
// Existing config is not overwritten. The harness may add these rules with
// the project config during setup.
func WritePermissions(root string, protected []string) (string, error) {
	dir := filepath.Join(root, ".opencode")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "opencode.jsonc")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	rules := []map[string]string{
		{"action": "shell", "resource": "*", "effect": "allow"},
		{"action": "shell", "resource": "rm -rf *", "effect": "deny"},
		{"action": "shell", "resource": "git reset --hard *", "effect": "deny"},
		{"action": "shell", "resource": "git clean *", "effect": "deny"},
		{"action": "shell", "resource": "git push *", "effect": "deny"},
	}
	for _, p := range protected {
		rules = append(rules, map[string]string{"action": "edit", "resource": p, "effect": "deny"})
	}
	b, _ := json.MarshalIndent(map[string]any{
		"$schema":     "https://opencode.ai/config.json",
		"permissions": rules,
	}, "", "  ")
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func Prompt(goal, acceptance, verify string, attempt int, failure string) string {
	lean := fmt.Sprintf("Complete this task: %s\nAcceptance: %s\nProof: %s\nChoose the process, tools and depth. Do not edit protected contract files.", goal, acceptance, verify)
	if attempt == 1 {
		return lean
	}
	if attempt == 2 {
		return lean + "\nThe first attempt failed.\nFailure:\n" + Tail(failure, 20) + "\nChecklist: identify the smallest cause, make one coherent fix, run the proof, and stop."
	}
	return lean + "\nRepeated attempts failed.\nFailure:\n" + Tail(failure, 20) + "\nEscalation: use the relevant workflow or split the task into isolated sub-tasks. Keep the contract unchanged."
}

// Tail returns the shortest useful tail, capped for prompts.
func Tail(s string, lines int) string {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "\n")
	if len(parts) > lines {
		parts = parts[len(parts)-lines:]
	}
	for i := range parts {
		if len(parts[i]) > 240 {
			parts[i] = parts[i][:240]
		}
	}
	return strings.Join(parts, "\n")
}
