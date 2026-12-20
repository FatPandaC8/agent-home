// Package progress reads, validates and updates progress/tasks.yaml: the
// project's to-do list for agents. A task starts as a one-line to-do and
// gains detail as it moves on: acceptance criteria and a plan when work
// starts, notes when it is blocked, and a proof command when it is done.
// The order of the list is the priority.
package progress

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// FileName is the task list's name inside the progress directory.
const FileName = "tasks.yaml"

// Status values, in the order a reader should look at them.
const (
	InProgress = "in-progress"
	Blocked    = "blocked"
	Todo       = "todo"
	Done       = "done"
)

var statusOrder = []string{InProgress, Blocked, Todo, Done}

// Task is one to-do item.
type Task struct {
	ID           string   `yaml:"id"`
	Goal         string   `yaml:"goal"`
	Status       string   `yaml:"status"`
	Acceptance   []string `yaml:"acceptance,omitempty"`
	Verify       string   `yaml:"verify,omitempty"`
	Protected    []string `yaml:"protected,omitempty,flow"`
	ApprovedBy   string   `yaml:"contract_approved_by,omitempty"`
	ContractHash string   `yaml:"contract_hash,omitempty"`
	ContractAt   string   `yaml:"contract_at,omitempty"`
	EvidenceHash string   `yaml:"evidence_hash,omitempty"`
	Notes        string   `yaml:"notes,omitempty"`
	Base         string   `yaml:"base,omitempty"` // the commit the task started from, written by Start
	Plan         string   `yaml:"plan,omitempty"` // none or required
}

// File is the whole tasks.yaml document.
type File struct {
	Tasks []Task `yaml:"tasks"`

	path    string
	lines   map[string]int // task id → line of its list item
	archive bool           // the archived list, which has its own header
}

// Path is the file the list was loaded from, relative to the root.
func (f *File) Path() string { return f.path }

// Task returns the task with id, or nil.
func (f *File) Task(id string) *Task {
	for i := range f.Tasks {
		if f.Tasks[i].ID == id {
			return &f.Tasks[i]
		}
	}
	return nil
}

// ContractHash returns a stable hash of the fixed task outcome fields.
func ContractHash(t Task) (string, error) {
	value := struct {
		Goal       string
		Acceptance []string
		Verify     string
		Protected  []string
		ApprovedBy string
		Plan       string
	}{
		Goal: t.Goal, Acceptance: t.Acceptance, Verify: t.Verify,
		Protected: t.Protected, ApprovedBy: t.ApprovedBy, Plan: t.Plan,
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err

	}
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

var (
	idRe   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	lineRe = regexp.MustCompile(`line (\d+)`)
)

const schemaHint = "follow the format in progress/README.md"

// Parse decodes and validates raw tasks.yaml content. rel is used in
// findings. Unknown fields are rejected so typos cannot silently drop data.
func Parse(rel string, raw []byte) (*File, []cli.Finding) {
	f := &File{path: rel, lines: map[string]int{}}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil || len(doc.Content) == 0 {
		msg := "empty document"
		if err != nil {
			msg = err.Error()
		}
		return nil, []cli.Finding{{File: rel, Line: errLine(msg), Problem: "invalid tasks file: " + msg, Fix: schemaHint}}
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(f); err != nil {
		var out []cli.Finding
		for _, msg := range strings.Split(err.Error(), "\n") {
			msg = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(msg), "yaml: unmarshal errors:"))
			if msg != "" {
				out = append(out, cli.Finding{File: rel, Line: errLine(msg), Problem: "invalid tasks file: " + msg, Fix: schemaHint})
			}
		}
		return nil, out
	}
	if f.Tasks == nil && !hasKey(doc.Content[0], "tasks") {
		return nil, []cli.Finding{{File: rel, Problem: "missing tasks list", Fix: "use `tasks: []` for an empty list"}}
	}
	if m := doc.Content[0]; m.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(m.Content); i += 2 {
			if m.Content[i].Value == "tasks" {
				for _, item := range m.Content[i+1].Content {
					for j := 0; j+1 < len(item.Content); j += 2 {
						if item.Content[j].Value == "id" {
							f.lines[item.Content[j+1].Value] = item.Line
						}
					}
				}
			}
		}
	}
	return f, Check(f)
}

// Check validates every task. Requirements grow with the status: a to-do
// needs an id and a goal; work in progress also needs acceptance criteria;
// a blocked task needs notes; a done task needs a proof command.
func Check(f *File) []cli.Finding {
	var out []cli.Finding
	seen := map[string]bool{}
	for i, t := range f.Tasks {
		name := t.ID
		if name == "" {
			name = fmt.Sprintf("tasks[%d]", i)
		}
		add := func(problem, fix string) {
			out = append(out, cli.Finding{File: f.path, Line: f.lines[t.ID], Problem: name + ": " + problem, Fix: fix})
		}
		switch {
		case t.ID == "":
			add("missing id", "add a short kebab-case id")
		case !idRe.MatchString(t.ID):
			add("id must be kebab-case", "use lowercase letters, digits and hyphens")
		case seen[t.ID]:
			add("duplicate id", "give each task a unique id")
		}
		seen[t.ID] = true
		if strings.TrimSpace(t.Goal) == "" {
			add("missing goal", "state the outcome in one sentence")
		}
		switch t.Status {
		case Todo:
		case InProgress, Blocked, Done:
			if len(t.Acceptance) == 0 {
				add(t.Status+" without acceptance criteria", "list observable conditions that mean the task is done")
			}
		default:
			add(fmt.Sprintf("invalid status %q", t.Status), "use todo, in-progress, blocked or done")
		}
		if t.Status == Blocked && strings.TrimSpace(t.Notes) == "" {
			add("blocked without notes", "say what blocks it in notes")
		}
		if t.Plan != "" && t.Plan != "none" && t.Plan != "required" {
			add("invalid plan setting", "use plan: none or plan: required")
		}
		if t.Status == Done && strings.TrimSpace(t.Verify) == "" {
			add("done without a verify command", "add the command that proves it, or reopen the task")
		} else if t.Status == Done && !strings.Contains(f.path, "/archive/") {
			if strings.TrimSpace(t.ContractHash) == "" || strings.TrimSpace(t.ContractAt) == "" {
				add("done without a fixed contract", "reopen the task and run `pok tasks start` before work")
			}
			if strings.TrimSpace(t.EvidenceHash) == "" {
				add("done without harness evidence", "run `pok done <task>`; never edit tasks.yaml to mark work done")
			}
		}
		if len(t.Protected) > 0 && strings.TrimSpace(t.ApprovedBy) == "" {
			add("protected contract without approval", "ask the human to approve the contract and set contract_approved_by")
		}
	}
	return out
}

func hasKey(m *yaml.Node, key string) bool {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return true
		}
	}
	return false
}

func errLine(msg string) int {
	if m := lineRe.FindStringSubmatch(msg); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

// Load reads and validates the tasks file at rel under root.
func Load(root, rel string) (*File, []cli.Finding) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, []cli.Finding{{File: rel, Problem: "missing tasks file",
			Fix: "create it with `tasks: []` (pok adopt does this)"}}
	}
	if err != nil {
		return nil, []cli.Finding{{File: rel, Problem: err.Error()}}
	}
	return Parse(rel, raw)
}

// Save writes the list back. Comments are not kept, so the header says
// where notes belong.
func (f *File) Save(root string) error {
	var b bytes.Buffer
	if f.archive {
		b.WriteString("# Done tasks moved here by `pok tasks archive`. `pok tasks --run` still runs each proof.\n")
	} else {
		b.WriteString("# To-do list for agents. Order is priority. pok rewrites this file: put notes in `notes`.\n")
	}
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(f); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	dst := filepath.Join(root, filepath.FromSlash(f.path))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, b.Bytes(), 0o644)
}

// Summary prints tasks grouped by status, most actionable first.
func Summary(w io.Writer, f *File) {
	counts := map[string]int{}
	width := 0
	for _, t := range f.Tasks {
		width = max(width, len(t.ID))
	}
	for _, s := range statusOrder {
		for _, t := range f.Tasks {
			if t.Status == s {
				fmt.Fprintf(w, "%-12s %-*s  %s\n", t.Status, width, t.ID, t.Goal)
				counts[s]++
			}
		}
	}
	fmt.Fprintf(w, "%d tasks: %d in-progress, %d blocked, %d todo, %d done\n",
		len(f.Tasks), counts[InProgress], counts[Blocked], counts[Todo], counts[Done])
}

// Result is the outcome of running one task's verify command.
type Result struct {
	Task   Task
	Err    error
	Output string
}

// Regressed reports a done task whose proof no longer passes.
func (r Result) Regressed() bool { return r.Task.Status == Done && r.Err != nil }

// Run executes the verify command of every task that has one, from root,
// with sh -c. Commands come from the project's own tasks file.
func Run(root string, f *File, timeout time.Duration) []Result {
	var out []Result
	for _, t := range f.Tasks {
		if strings.TrimSpace(t.Verify) == "" {
			continue
		}
		output, err := Exec(root, t.Verify, timeout)
		out = append(out, Result{Task: t, Err: err, Output: output})
	}
	return out
}

// Exec runs command with sh -c from root and returns its combined output.
// A timeout kills the whole process group and returns a "timed out" error.
func Exec(root, command string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = root
	killGroup(cmd)
	cmd.WaitDelay = time.Second
	b, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		err = fmt.Errorf("timed out after %s", timeout)
	}
	return string(b), err
}

// ReportRun prints one line per result plus the tail of failing output and
// returns the exit code: failure only when a done task regressed.
func ReportRun(w io.Writer, rs []Result) int {
	regressions := 0
	for _, r := range rs {
		switch {
		case r.Err == nil && r.Task.Status == Done:
			fmt.Fprintf(w, "PASS  %s\n", r.Task.ID)
		case r.Err == nil:
			fmt.Fprintf(w, "PASS  %s (status %s: proof passes, confirm acceptance and mark done)\n", r.Task.ID, r.Task.Status)
		case r.Regressed():
			regressions++
			fmt.Fprintf(w, "FAIL  %s (%v) → marked done but its proof fails: fix it or set status to in-progress\n", r.Task.ID, r.Err)
			writeTail(w, r.Output, 10)
		default:
			fmt.Fprintf(w, "OPEN  %s (status %s: proof not passing yet: %v)\n", r.Task.ID, r.Task.Status, r.Err)
		}
	}
	fmt.Fprintf(w, "%d proofs run, %d regressions\n", len(rs), regressions)
	if regressions > 0 {
		return cli.ExitFail
	}
	return cli.ExitOK
}

func writeTail(w io.Writer, s string, n int) {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for _, l := range lines {
		if l != "" {
			fmt.Fprintf(w, "      %s\n", l)
		}
	}
}
