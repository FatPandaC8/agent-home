package harness

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/progress"
)

type Options struct {
	Root           string
	Task           string
	Goal           string
	Acceptance     []string
	Verify         string
	Protected      []string
	ApprovedBy     string
	Attempts       int
	AttemptTimeout time.Duration
	TimeLimit      time.Duration
	CostLimit      float64
	Resume         bool
	Adapter        Adapter
	ProgressDir    string
}

type RunState struct {
	Status    string  `json:"status"`
	Attempt   int     `json:"attempt"`
	Tokens    int     `json:"tokens"`
	Cost      float64 `json:"cost"`
	Elapsed   int64   `json:"elapsed_ms"`
	ToolCalls int     `json:"tool_calls"`
}

// Run owns retries and the final gate. The adapter only performs work.
func Run(opts Options) (RunState, error) {
	if opts.Attempts < 1 {
		opts.Attempts = 1
	}
	if opts.AttemptTimeout <= 0 {
		opts.AttemptTimeout = 10 * time.Minute
	}
	if opts.TimeLimit <= 0 {
		opts.TimeLimit = 30 * time.Minute
	}
	if opts.Adapter == nil {
		opts.Adapter = OpenCodeAdapter{}
	}
	stateDir, err := StateDir(opts.Root, opts.Task)
	if err != nil {
		return RunState{}, err
	}
	statePath := filepath.Join(stateDir, "state.json")
	state := RunState{Status: "unverified"}
	if opts.Resume {
		raw, readErr := os.ReadFile(statePath)
		if readErr == nil {
			_ = json.Unmarshal(raw, &state)
			state.Status = "unverified"
		}
	}

	extra := append([]string{}, opts.Protected...)
	extra = append(extra, filepath.ToSlash(filepath.Join(opts.ProgressDir, "tasks.yaml")))
	extra = append(extra, filepath.ToSlash(filepath.Join(opts.ProgressDir, "protected.yaml")))
	refereePath := filepath.Join(stateDir, "referee.json")
	if _, err := os.Stat(refereePath); err != nil || !opts.Resume {
		if err := Capture(opts.Root, stateDir, extra); err != nil {
			return state, err
		}
	}
	if _, err := WritePermissions(opts.Root, opts.Protected); err != nil {
		return state, err
	}

	start := time.Now()
	var failure string
	for attempt := state.Attempt + 1; attempt <= opts.Attempts; attempt++ {
		if time.Since(start) >= opts.TimeLimit {
			state.Status = "budget-exhausted"
			_ = saveState(statePath, state)
			_ = Append(stateDir, Entry{Type: "run_status", Task: opts.Task, Status: state.Status, DurationMS: time.Since(start).Milliseconds()})
			return state, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), opts.AttemptTimeout)
		prompt := Prompt(opts.Goal, strings.Join(opts.Acceptance, "; "), opts.Verify, attempt, failure)
		turnStart := time.Now()
		result, runErr := opts.Adapter.Run(ctx, opts.Root, prompt)
		cancel()
		state.Attempt = attempt
		state.Tokens += result.Tokens
		state.Cost += result.Cost
		state.ToolCalls += result.ToolCalls
		state.Elapsed = time.Since(start).Milliseconds()
		code := result.ExitCode
		_ = Append(stateDir, Entry{
			Type: "agent_attempt", Task: opts.Task, Attempt: attempt, Command: "opencode run",
			ExitCode: &code, DurationMS: time.Since(turnStart).Milliseconds(),
			Tokens: result.Tokens, Cost: result.Cost, Output: Tail(result.Output, 20),
		})
		if runErr != nil {
			failure = runErr.Error()
		} else {
			failure = Tail(result.Output, 20)
		}

		if opts.CostLimit > 0 && state.Cost >= opts.CostLimit {
			state.Status = "budget-exhausted"
			_ = saveState(statePath, state)
			_ = Append(stateDir, Entry{Type: "run_status", Task: opts.Task, Status: state.Status, Cost: state.Cost})
			return state, nil
		}

		gateStart := time.Now()
		gateOutput, gateErr := progress.Exec(opts.Root, "./verify", opts.AttemptTimeout)
		gateCode := 0
		if gateErr != nil {
			gateCode = 1
		}
		_ = Append(stateDir, Entry{
			Type: "verify", Task: opts.Task, Attempt: attempt, Command: "./verify",
			ExitCode: &gateCode, DurationMS: time.Since(gateStart).Milliseconds(),
			Output: Tail(gateOutput, 20),
		})
		changed, refereeErr := Check(opts.Root, stateDir)
		refereeCode := 0
		if refereeErr != nil || len(changed) > 0 {
			refereeCode = 1
		}
		_ = Append(stateDir, Entry{Type: "referee", Task: opts.Task, Attempt: attempt,
			ExitCode: &refereeCode, Files: changed, Output: strings.Join(changed, ", ")})
		proofPassed := gateErr == nil && refereeErr == nil && len(changed) == 0
		if proofPassed && opts.Verify != "" && opts.Verify != "./verify" {
			proofOutput, proofErr := progress.Exec(opts.Root, opts.Verify, opts.AttemptTimeout)
			proofCode := 0
			if proofErr != nil {
				proofCode = 1
				proofPassed = false
				failure = Tail(proofOutput, 20)
			}
			_ = Append(stateDir, Entry{Type: "task_proof", Task: opts.Task, Attempt: attempt,
				Command: opts.Verify, ExitCode: &proofCode, DurationMS: time.Since(gateStart).Milliseconds(),
				Output: Tail(proofOutput, 20)})
		}
		if proofPassed {
			state.Status = "verified"
			_ = saveState(statePath, state)
			_ = Append(stateDir, Entry{Type: "run_status", Task: opts.Task, Status: state.Status,
				Tokens: state.Tokens, Cost: state.Cost, DurationMS: time.Since(start).Milliseconds()})
			return state, nil
		}
		if len(changed) > 0 {
			failure = "protected files changed: " + strings.Join(changed, ", ")
		} else if gateErr != nil {
			failure = Tail(gateOutput, 20)
		} else if refereeErr != nil {
			failure = refereeErr.Error()
		}
	}
	state.Status = "escalated"
	if opts.Attempts >= 3 {
		state.Status = "escalated"
	}
	_ = saveState(statePath, state)
	_ = Append(stateDir, Entry{Type: "run_status", Task: opts.Task, Status: state.Status,
		Tokens: state.Tokens, Cost: state.Cost, DurationMS: time.Since(start).Milliseconds(),
		Output: Tail(failure, 20)})
	return state, nil
}

func saveState(path string, state RunState) error {
	b, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// Summary keeps end-of-run output short and re-checkable.
func Summary(state RunState) string {
	return fmt.Sprintf("%s: attempts=%d tokens=%d tool_calls=%d cost=%.4f elapsed_ms=%d",
		state.Status, state.Attempt, state.Tokens, state.ToolCalls, state.Cost, state.Elapsed)
}
