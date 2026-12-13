package progress

import (
	"fmt"
	"strings"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// The edits below are the only status changes pok makes. Each one checks
// what the new status requires, so the list never holds a state that
// Check would reject. The caller saves the file.

func (f *File) fail(id, problem, fix string) []cli.Finding {
	return []cli.Finding{{File: f.path, Line: f.lines[id], Problem: problem, Fix: fix}}
}

// Add appends a to-do. acceptance and verify may be empty.
func (f *File) Add(id, goal string, acceptance []string, verify string) []cli.Finding {
	t := Task{ID: id, Goal: goal, Status: Todo, Acceptance: acceptance, Verify: verify}
	if f.Task(id) != nil {
		return f.fail(id, "task "+id+" already exists", "choose another id; never reuse one")
	}
	f.Tasks = append(f.Tasks, t)
	if fs := Check(&File{path: f.path, Tasks: []Task{t}}); len(fs) > 0 {
		f.Tasks = f.Tasks[:len(f.Tasks)-1]
		return fs
	}
	return nil
}

// Start moves a task to in-progress and records base, the commit it starts
// from (empty outside git). It needs acceptance criteria and a plan, and
// only one task may be in progress at a time.
func (f *File) Start(id string, hasPlan bool, planPath, base string) []cli.Finding {
	t := f.Task(id)
	if t == nil {
		return f.fail("", "no task "+id, "run `pok tasks` to see the ids")
	}
	for _, o := range f.Tasks {
		if o.Status == InProgress && o.ID != id {
			return f.fail(id, "task "+o.ID+" is already in progress", "finish or block "+o.ID+" first")
		}
	}
	if len(t.Acceptance) == 0 {
		return f.fail(id, "task "+id+" has no acceptance criteria", "add them under acceptance in "+f.path)
	}
	if !hasPlan {
		return f.fail(id, "task "+id+" has no plan", "write "+planPath+" first (task-execution workflow, step 1)")
	}
	t.Status, t.Base = InProgress, base
	return nil
}

// Block marks a task blocked and records why.
func (f *File) Block(id, reason string) []cli.Finding {
	t := f.Task(id)
	if t == nil {
		return f.fail("", "no task "+id, "run `pok tasks` to see the ids")
	}
	if strings.TrimSpace(reason) == "" {
		return f.fail(id, "no reason given", "say what blocks the task and what it needs")
	}
	if len(t.Acceptance) == 0 {
		return f.fail(id, "task "+id+" has no acceptance criteria", "add them under acceptance in "+f.path)
	}
	t.Status, t.Notes = Blocked, reason
	return nil
}

// Finish marks a task done after its proof passes now. openNodes lists the
// plan nodes that are not completed; any of them stops the change.
func (f *File) Finish(root, id string, openNodes []string, timeout time.Duration) (string, []cli.Finding) {
	t := f.Task(id)
	if t == nil {
		return "", f.fail("", "no task "+id, "run `pok tasks` to see the ids")
	}
	if len(openNodes) > 0 {
		return "", f.fail(id, "task "+id+" has plan nodes that are not completed: "+strings.Join(openNodes, ", "),
			"verify them with `pok plan verify`, or block the task")
	}
	if len(t.Acceptance) == 0 || strings.TrimSpace(t.Verify) == "" {
		return "", f.fail(id, "task "+id+" needs acceptance criteria and a verify command",
			"add them in "+f.path+"; verify must exit 0 only when the goal is met")
	}
	out, err := Exec(root, t.Verify, timeout)
	if err != nil {
		return out, f.fail(id, fmt.Sprintf("the proof of %s fails (%v)", id, err), "fix the work, then run `pok tasks done "+id+"` again")
	}
	t.Status = Done
	return out, nil
}

// Head returns the commit that HEAD names in root, or "" when root is not
// a git repository with a commit.
func Head(root string) string {
	out, err := Exec(root, "git rev-parse --verify --quiet HEAD", 10*time.Second)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
