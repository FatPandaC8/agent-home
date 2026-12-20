package plan

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
)

var idRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// CheckStructure checks the three criteria a machine can decide:
// completeness (every field filled), executability (ids unique, every
// dependency exists, no cycle) and verifiability (every node has a command
// or names what a human reviews). Correctness and scope need the human.
func CheckStructure(p *Plan) []cli.Finding {
	var out []cli.Finding
	add := func(id, problem, fix string) {
		out = append(out, cli.Finding{File: p.path, Line: p.line(id), Problem: problem, Fix: fix})
	}
	if !idRe.MatchString(p.Task) {
		add("", fmt.Sprintf("task %q is not a kebab-case task id", p.Task), "use the id of the task in progress/tasks.yaml")
	}
	if strings.TrimSpace(p.Goal) == "" {
		add("", "plan has no goal", "state the outcome the whole plan must reach")
	}
	if len(p.Nodes) == 0 {
		add("", "plan has no nodes", "add at least one node; a small task can have one")
	}
	for _, criterion := range p.Acceptance {
		covered := false
		for _, n := range p.Nodes {
			if slices.Contains(n.Acceptance, criterion) {
				covered = true
				break
			}
		}
		if !covered {
			add("", fmt.Sprintf("acceptance criterion %q is not covered by a step", criterion),
				"add its ID to at least one node's acceptance list")
		}
	}
	for _, t := range p.Touches {
		if _, err := path.Match(t, ""); err != nil || strings.TrimSpace(t) == "" {
			add("", fmt.Sprintf("touches pattern %q is not valid", t), "use a path, a directory ending in /, or a glob")
		}
	}
	seen := map[string]bool{}
	for _, n := range p.Nodes {
		switch {
		case !idRe.MatchString(n.ID):
			add(n.ID, fmt.Sprintf("node id %q is not kebab-case", n.ID), "use lowercase words joined by hyphens")
		case seen[n.ID]:
			add(n.ID, "node "+n.ID+" is listed twice", "give each node a unique id")
		}
		seen[n.ID] = true
		for field, v := range map[string]string{"task": n.Task, "expected_output": n.ExpectedOutput, "verification": n.Verification} {
			if strings.TrimSpace(v) == "" {
				add(n.ID, "node "+n.ID+" has no "+field, "fill in "+field)
			}
		}
		if r, ok := strings.CutPrefix(n.Verification, HumanReview); ok && strings.TrimSpace(r) == "" {
			add(n.ID, "node "+n.ID+" asks for human review of nothing",
				"write what the human checks after `human review:`, or use a command")
		}
	}
	for _, n := range p.Nodes {
		for _, d := range n.DependsOn {
			switch {
			case d == n.ID:
				add(n.ID, "node "+n.ID+" depends on itself", "remove it from depends_on")
			case !seen[d]:
				add(n.ID, "node "+n.ID+" depends on unknown node "+d, "add node "+d+" or fix the id")
			}
		}
	}
	if c := cycle(p); c != nil {
		add(c[0], "dependency cycle "+strings.Join(c, " → "), "remove one dependency so the plan is a DAG")
	}
	return out
}

// cycle returns one dependency cycle as a closed path, or nil.
func cycle(p *Plan) []string {
	const (
		unseen = iota
		open
		done
	)
	state := map[string]int{}
	var stack []string
	var visit func(id string) []string
	visit = func(id string) []string {
		state[id] = open
		stack = append(stack, id)
		if n := p.Node(id); n != nil {
			for _, d := range n.DependsOn {
				switch state[d] {
				case open:
					i := slices.Index(stack, d)
					return append(slices.Clone(stack[i:]), d)
				case unseen:
					if p.Node(d) != nil && d != id {
						if c := visit(d); c != nil {
							return c
						}
					}
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = done
		return nil
	}
	for _, n := range p.Nodes {
		if state[n.ID] == unseen {
			if c := visit(n.ID); c != nil {
				return c
			}
		}
	}
	return nil
}

// Check checks the structure, the approval and every node's state. A plan
// that is not approved may only hold pending nodes.
func Check(p *Plan) []cli.Finding {
	out := CheckStructure(p)
	add := func(id, problem, fix string) {
		out = append(out, cli.Finding{File: p.path, Line: p.line(id), Problem: problem, Fix: fix})
	}
	switch p.Status {
	case "":
		add("", "plan has no status", "add `status: draft`; pok keeps it up to date")
	case Draft, Approved, PlanRunning, PlanBlocked:
	case PlanCompleted:
		if d := p.Derive(); d != PlanCompleted {
			add("", "plan says completed but is "+d, "run `pok plan next <plan>` to correct the status")
		}
	default:
		add("", fmt.Sprintf("plan has invalid status %q", p.Status),
			"use draft, approved, running, blocked or completed, or run `pok plan next <plan>`")
	}
	if a := p.Approval; a != nil {
		if strings.TrimSpace(a.By) == "" {
			add("", "approval names no human", "run `pok plan approve --by <name>` after the human agrees")
		}
		if !validTime(a.At) {
			add("", fmt.Sprintf("approval time %q is not RFC 3339", a.At), "run `pok plan approve` again")
		}
		if a.Hash != p.Hash() && a.Hash != p.LegacyHash() {
			add("", "plan changed after approval",
				"stop the affected nodes, show the new plan to the human, and run `pok plan approve` again")
		}
	}
	for _, n := range p.Nodes {
		switch n.Status {
		case Pending:
		case Running, Completed, Blocked:
			if p.Approval == nil && len(p.Touches) == 0 {
				add(n.ID, "node "+n.ID+" is "+string(n.Status)+" but the plan has neither approval nor touches",
					"declare the paths the work changes in touches, or ask the human to approve the plan")
			}
		default:
			add(n.ID, fmt.Sprintf("node %s has invalid status %q", n.ID, n.Status),
				"use pending, running, completed or blocked")
		}
		if n.Status == Running || n.Status == Completed {
			for _, d := range n.DependsOn {
				if dn := p.Node(d); dn != nil && dn.Status != Completed {
					add(n.ID, "node "+n.ID+" is "+string(n.Status)+" before its dependency "+d+" completed",
						"set it back to pending until "+d+" is completed")
				}
			}
		}
		if n.Status == Completed && !passed(n.Evidence) {
			add(n.ID, "node "+n.ID+" is completed without passing evidence",
				"run `pok plan verify <plan> "+n.ID+"`; only pok records evidence")
		}
		if n.Status == Blocked && strings.TrimSpace(n.Notes) == "" {
			add(n.ID, "node "+n.ID+" is blocked without notes", "write in notes why it is blocked and what it needs")
		}
		if len(n.WaitingOn) > 0 && n.Status != Pending {
			add(n.ID, "node "+n.ID+" is "+string(n.Status)+" but waits on "+strings.Join(n.WaitingOn, ", "),
				"run `pok plan next <plan>` to refresh waiting_on")
		}
		if e := n.Evidence; e != nil {
			if !validTime(e.At) || (e.Exit == nil) == (e.Human == "") {
				add(n.ID, "node "+n.ID+" has malformed evidence", "run `pok plan verify` again; do not edit evidence by hand")
			}
		}
	}
	return out
}

func passed(e *Evidence) bool {
	return e != nil && ((e.Exit != nil && *e.Exit == 0) || strings.TrimSpace(e.Human) != "")
}

func validTime(s string) bool {
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
}

// CheckDir checks every plan in root/progressDir/plans. Each file is named
// after its task. When tasks (id → status from tasks.yaml) is given, every
// plan's task must exist, every in-progress task must have a plan, and a
// done task's plan must have every node completed.
func CheckDir(root, progressDir string, tasks map[string]string) []cli.Finding {
	var out []cli.Finding
	planned := map[string]bool{}
	for _, rel := range Files(root, progressDir) {
		p, fs := Load(root, rel)
		if len(fs) > 0 {
			out = append(out, fs...)
			continue
		}
		out = append(out, Check(p)...)
		protected, pf := Protected(root, progressDir)
		out = append(out, pf...)
		out = append(out, Gate(p, protected, false)...)
		if want := strings.TrimSuffix(path.Base(rel), ".yaml"); p.Task != want {
			out = append(out, cli.Finding{File: rel, Problem: fmt.Sprintf("plan for task %q is in %s", p.Task, path.Base(rel)),
				Fix: "name the file <task>.yaml"})
		}
		planned[p.Task] = true
		status, known := tasks[p.Task]
		switch {
		case tasks != nil && !known:
			out = append(out, cli.Finding{File: rel, Problem: "task " + p.Task + " is not in tasks.yaml",
				Fix: "add it with `pok tasks add`, or fix the task id"})
		case status == "done":
			for _, n := range p.Nodes {
				if n.Status != Completed {
					out = append(out, cli.Finding{File: rel, Line: p.line(n.ID),
						Problem: "task " + p.Task + " is done but node " + n.ID + " is " + string(n.Status),
						Fix:     "complete the node, or set the task back to in-progress or blocked"})
				}
			}
		}
	}
	tasksFile := path.Join(progressDir, progress.FileName)
	for id, status := range tasks {
		if status == "in-progress" && !planned[id] {
			out = append(out, cli.Finding{File: tasksFile, Problem: "task " + id + " is in-progress without a plan",
				Fix: "write " + path.Join(progressDir, Dir, id+".yaml") + " and get it approved (task-execution workflow, step 1)"})
		}
	}
	return out
}

// Gate lists the findings that stop a plan without approval: it needs
// touches, and no touches pattern may overlap a protected path. With
// started false, only a plan that has started is reported, so that a plan
// can wait for approval and still pass pok plan check.
func Gate(p *Plan, protected []string, started bool) []cli.Finding {
	if p.Approval != nil {
		return nil
	}
	running := started
	for _, n := range p.Nodes {
		running = running || n.Status != Pending
	}
	if !running {
		return nil
	}
	if len(p.Touches) == 0 {
		if !started {
			return nil // Check reports each node that runs without approval or touches
		}
		return []cli.Finding{{File: p.path, Problem: "plan has neither approval nor touches",
			Fix: "declare the paths the work changes in touches, or ask the human to approve the plan"}}
	}
	var out []cli.Finding
	for _, t := range p.Touches {
		for _, pr := range protected {
			if Overlaps(t, pr) {
				out = append(out, cli.Finding{File: p.path, Problem: fmt.Sprintf("touches %q includes protected path %q, and the plan is not approved", t, pr),
					Fix: "stop and ask the human to read the plan and run `pok plan approve`"})
			}
		}
	}
	return out
}
