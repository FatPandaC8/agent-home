// Package harness owns run budgets, evidence, protected-file checks and
// agent adapter dispatch. The agent prompt is not the source of truth.
package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Entry is one append-only harness record.
type Entry struct {
	At         string   `json:"at"`
	Type       string   `json:"type"`
	Task       string   `json:"task,omitempty"`
	Attempt    int      `json:"attempt,omitempty"`
	Command    string   `json:"command,omitempty"`
	ExitCode   *int     `json:"exit_code,omitempty"`
	DurationMS int64    `json:"duration_ms,omitempty"`
	Files      []string `json:"files,omitempty"`
	Tokens     int      `json:"tokens,omitempty"`
	Cost       float64  `json:"cost,omitempty"`
	Status     string   `json:"status,omitempty"`
	Output     string   `json:"output,omitempty"`
}

// StateDir returns a cache location outside the project and its agent context.
func StateDir(root, task string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rootSum := sha256.Sum256([]byte(abs))
	runID := strings.TrimSpace(task)
	if runID == "" {
		runID = "run"
	}
	safe := strings.NewReplacer("/", "-", "\\", "-", " ", "-").Replace(runID)
	dir := filepath.Join(cache, "agent-home", "runs", hex.EncodeToString(rootSum[:8]), safe)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// Append writes one JSONL entry. It never rewrites earlier entries.
func Append(dir string, entry Entry) error {
	if entry.At == "" {
		entry.At = time.Now().UTC().Format(time.RFC3339Nano)
	}
	b, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "evidence.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, string(b))
	return err
}
