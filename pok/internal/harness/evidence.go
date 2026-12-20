// Package harness owns run budgets, evidence, protected-file checks and
// agent adapter dispatch. The agent prompt is not the source of truth.
package harness

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Entry is one append-only harness record.
type Entry struct {
	At         string   `json:"at"`
	Type       string   `json:"type"`
	Task       string   `json:"task,omitempty"`
	Reason     string   `json:"reason,omitempty"`
	Attempt    int      `json:"attempt,omitempty"`
	Command    string   `json:"command,omitempty"`
	ExitCode   *int     `json:"exit_code,omitempty"`
	DurationMS int64    `json:"duration_ms,omitempty"`
	Files      []string `json:"files,omitempty"`
	Tokens     int      `json:"tokens,omitempty"`
	Cost       float64  `json:"cost,omitempty"`
	Status     string   `json:"status,omitempty"`
	Output     string   `json:"output,omitempty"`
	PrevHash   string   `json:"prev_hash,omitempty"`
	EntryHash  string   `json:"entry_hash,omitempty"`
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
	prev, err := LatestHash(filepath.Join(dir, "evidence.jsonl"))
	if err != nil {
		return err
	}
	entry.PrevHash = prev
	entry.EntryHash = ""
	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(raw)
	entry.EntryHash = "sha256:" + hex.EncodeToString(sum[:])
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

// LatestHash returns the final EntryHash in an evidence file.
func LatestHash(path string) (string, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer f.Close()
	last := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var entry Entry
		if json.Unmarshal(sc.Bytes(), &entry) == nil {
			last = entry.EntryHash
		}
	}
	return last, sc.Err()
}

// VerifyChain detects removed or rewritten JSONL entries.
func VerifyChain(path string) (bool, string, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return true, "", nil
	}
	if err != nil {
		return false, "", err
	}
	defer f.Close()
	prev := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var entry Entry
		if json.Unmarshal(sc.Bytes(), &entry) != nil {
			return false, "invalid JSONL entry", nil
		}
		if entry.PrevHash != prev {
			return false, "hash chain link does not match", nil
		}
		stored := entry.EntryHash
		entry.EntryHash = ""
		raw, err := json.Marshal(entry)
		if err != nil {
			return false, "", err
		}
		sum := sha256.Sum256(raw)
		want := "sha256:" + hex.EncodeToString(sum[:])
		if stored != want {
			return false, "entry hash mismatch", nil
		}
		prev = stored
	}
	return true, prev, sc.Err()
}

// VerifyTaskEvidence checks that a done task names an entry in its
// append-only evidence chain.
func VerifyTaskEvidence(root, progressDir string) (string, error) {
	f, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(progressDir), "tasks.yaml"))
	if err != nil {
		return "", err
	}
	var doc struct {
		Tasks []struct {
			ID           string `yaml:"id"`
			Status       string `yaml:"status"`
			EvidenceHash string `yaml:"evidence_hash"`
		} `yaml:"tasks"`
	}
	if err := yaml.Unmarshal(f, &doc); err != nil {
		return "", err
	}
	for _, t := range doc.Tasks {
		if t.Status != "done" {
			continue
		}
		stateDir, err := StateDir(root, t.ID)
		if err != nil {
			return t.ID, err
		}
		ok, head, err := VerifyChain(filepath.Join(stateDir, "evidence.jsonl"))
		if err != nil {
			return t.ID, err
		}
		if !ok || strings.TrimSpace(t.EvidenceHash) == "" || t.EvidenceHash != head {
			return t.ID, fmt.Errorf("evidence hash does not match the append-only record")
		}
	}
	return "", nil
}

// Rotate writes summary records and keeps evidence append-only.
// It does not delete the evidence file or any failed run entry.
func Rotate(dir string) error {
	path := filepath.Join(dir, "evidence.jsonl")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	count := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if sc.Text() != "" {
			count++
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if count < 1000 {
		return nil
	}
	summary := Entry{Type: "rotation_summary", Status: fmt.Sprintf("kept_entries=%d", count)}
	return Append(dir, summary)
}

type Report struct {
	Runs       int
	Attempts   int
	Verified   int
	Failed     int
	ElapsedMS  int64
	LatestHash string
}

// ReportRoot summarizes evidence below the per-project cache directory.
func ReportRoot(root string) (Report, error) {
	stateDir, err := StateDir(root, "report")
	if err != nil {
		return Report{}, err
	}
	base := filepath.Dir(stateDir)
	var out Report
	_ = filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Base(path) != "evidence.jsonl" {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var e Entry
			if json.Unmarshal(sc.Bytes(), &e) != nil {
				continue
			}
			if e.Type == "agent_attempt" {
				out.Attempts++
			}
			if e.Type == "run_status" || e.Type == "done" {
				out.Runs++
			}
			if e.Status == "verified" || e.Status == "done" {
				out.Verified++
			}
			if e.Status == "escalated" || e.Status == "budget-exhausted" || e.Status == "failed" {
				out.Failed++
			}
			out.ElapsedMS += e.DurationMS
			if e.EntryHash != "" {
				out.LatestHash = e.EntryHash
			}
		}
		return nil
	})
	return out, nil
}
