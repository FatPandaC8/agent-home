// Package progress reads and validates progress/tasks.json, the structured
// task list that lets a new session resume work from evidence instead of
// from a narrative. Every task states its acceptance criteria, and a task
// cannot be "done" without a command that proves it.
package progress

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// Status values, in the order a reader should look at them.
const (
	InProgress = "in-progress"
	Blocked    = "blocked"
	Todo       = "todo"
	Done       = "done"
)

var statusOrder = []string{InProgress, Blocked, Todo, Done}

// Task is one unit of work small enough to finish and verify in one session.
type Task struct {
	ID         string   `json:"id"`
	Goal       string   `json:"goal"`
	Acceptance []string `json:"acceptance"`
	Verify     string   `json:"verify,omitempty"`
	Status     string   `json:"status"`
	Notes      string   `json:"notes,omitempty"`
}

// File is the whole tasks.json document.
type File struct {
	Tasks []Task `json:"tasks"`
}

var idRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Parse decodes and validates raw tasks.json content. rel is used in findings.
// Unknown fields are rejected so typos cannot silently drop data.
func Parse(rel string, raw []byte) (*File, []cli.Finding) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var f File
	if err := dec.Decode(&f); err != nil {
		return nil, []cli.Finding{{File: rel, Line: jsonErrLine(raw, err),
			Problem: "invalid tasks file: " + err.Error(),
			Fix:     `fix the JSON; schema: {"tasks":[{"id","goal","acceptance":[],"verify","status","notes"}]}`}}
	}
	if f.Tasks == nil {
		return nil, []cli.Finding{{File: rel, Problem: `missing "tasks" array`,
			Fix: `use {"tasks": []} for an empty list`}}
	}

	var out []cli.Finding
	seen := map[string]bool{}
	for i, t := range f.Tasks {
		line := taskLine(raw, t.ID)
		name := t.ID
		if name == "" {
			name = fmt.Sprintf("tasks[%d]", i)
		}
		add := func(problem, fix string) {
			out = append(out, cli.Finding{File: rel, Line: line, Problem: name + ": " + problem, Fix: fix})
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
		if len(t.Acceptance) == 0 {
			add("no acceptance criteria", "list observable conditions that mean the task is done")
		}
		switch t.Status {
		case Todo, InProgress, Done:
		case Blocked:
			if strings.TrimSpace(t.Notes) == "" {
				add("blocked without notes", "say what blocks it in notes")
			}
		default:
			add(fmt.Sprintf("invalid status %q", t.Status), "use todo, in-progress, blocked or done")
		}
		if t.Status == Done && strings.TrimSpace(t.Verify) == "" {
			add("done without a verify command", "add the command that proves it, or reopen the task")
		}
	}
	return &f, out
}

// Load reads and validates the tasks file at rel under root.
func Load(root, rel string) (*File, []cli.Finding) {
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, []cli.Finding{{File: rel, Problem: "missing tasks file",
			Fix: `create it with {"tasks": []} (pok adopt does this)`}}
	}
	if err != nil {
		return nil, []cli.Finding{{File: rel, Problem: err.Error()}}
	}
	return Parse(rel, raw)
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

func taskLine(raw []byte, id string) int {
	if id == "" {
		return 0
	}
	needle := regexp.MustCompile(`"id"\s*:\s*"` + regexp.QuoteMeta(id) + `"`)
	loc := needle.FindIndex(raw)
	if loc == nil {
		return 0
	}
	return bytes.Count(raw[:loc[0]], []byte("\n")) + 1
}

func jsonErrLine(raw []byte, err error) int {
	var se *json.SyntaxError
	var te *json.UnmarshalTypeError
	off := int64(-1)
	switch {
	case errors.As(err, &se):
		off = se.Offset
	case errors.As(err, &te):
		off = te.Offset
	}
	if off < 0 || off > int64(len(raw)) {
		return 0
	}
	return bytes.Count(raw[:off], []byte("\n")) + 1
}
