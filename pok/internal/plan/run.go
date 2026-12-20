package plan

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
)

// now is replaced in tests.
var now = func() time.Time { return time.Now().UTC() }

// EvidenceLines is how much command output a node keeps as evidence.
const EvidenceLines = 20

// Approve records that by confirmed the plan's correctness and scope. The
// structure must pass CheckStructure first. Approving again after a change
// replaces the old approval.
func Approve(p *Plan, by string) []cli.Finding {
	if strings.TrimSpace(by) == "" {
		return []cli.Finding{{File: p.path, Problem: "no approver given", Fix: "pass --by <name of the human who approved>"}}
	}
	if fs := CheckStructure(p); len(fs) > 0 {
		return fs
	}
	snapshot := ""
	if b, err := exec.Command("git", "rev-parse", "HEAD").CombinedOutput(); err == nil {
		snapshot = "git:" + strings.TrimSpace(string(b))
	} else {
		// No git repository: snapshot the project file set and hashes.
		sum := sha256.New()
		_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() && !strings.Contains(path, string(filepath.Separator)+".git"+string(filepath.Separator)) {
				if b, e := os.ReadFile(path); e == nil {
					fmt.Fprintf(sum, "%s\x00", filepath.ToSlash(path))
					sum.Write(b)
				}
			}
			return nil
		})
		snapshot = "files:" + fmt.Sprintf("%x", sum.Sum(nil))
	}
	p.Approval = &Approval{By: by, At: now().Format(time.RFC3339), Hash: p.Hash(), Snapshot: snapshot}
	return nil
}

// refreshWaiting sets waiting_on on every pending node to the blocked nodes
// it depends on, directly or through other nodes, and clears it elsewhere.
func refreshWaiting(p *Plan) {
	var blockers func(id string, seen map[string]bool) []string
	blockers = func(id string, seen map[string]bool) []string {
		var out []string
		n := p.Node(id)
		if n == nil {
			return nil
		}
		for _, d := range n.DependsOn {
			if seen[d] {
				continue
			}
			seen[d] = true
			if dn := p.Node(d); dn != nil && dn.Status == Blocked {
				out = append(out, d)
			}
			out = append(out, blockers(d, seen)...)
		}
		return out
	}
	for i := range p.Nodes {
		n := &p.Nodes[i]
		n.WaitingOn = nil
		if n.Status == Pending {
			w := blockers(n.ID, map[string]bool{})
			slices.Sort(w)
			n.WaitingOn = slices.Compact(w)
		}
	}
}

// Ready lists the pending nodes whose dependencies are all completed. They
// may run in parallel when they do not touch the same files.
func Ready(p *Plan) []*Node {
	var out []*Node
	for i := range p.Nodes {
		n := &p.Nodes[i]
		if n.Status != Pending {
			continue
		}
		ok := true
		for _, d := range n.DependsOn {
			if dn := p.Node(d); dn == nil || dn.Status != Completed {
				ok = false
			}
		}
		if ok {
			out = append(out, n)
		}
	}
	return out
}

// Next refreshes waiting_on and prints what can run now, what runs, what
// waits and what is blocked. The plan must be approved and valid.
func Next(w io.Writer, root string, p *Plan) []cli.Finding {
	if fs := mustRun(root, p); len(fs) > 0 {
		return fs
	}
	refreshWaiting(p)
	ready := Ready(p)
	done := 0
	for _, n := range p.Nodes {
		if n.Status == Completed {
			done++
		}
	}
	fmt.Fprintf(w, "plan %s: %d of %d nodes completed\n", p.Task, done, len(p.Nodes))
	for _, n := range ready {
		fmt.Fprintf(w, "READY    %s: %s\n", n.ID, n.Task)
	}
	for _, n := range p.Nodes {
		switch {
		case n.Status == Running:
			fmt.Fprintf(w, "RUNNING  %s: %s\n", n.ID, n.Task)
		case n.Status == Blocked:
			fmt.Fprintf(w, "BLOCKED  %s: %s\n", n.ID, oneLine(n.Notes))
		case len(n.WaitingOn) > 0:
			fmt.Fprintf(w, "WAITING  %s: on blocked %s\n", n.ID, strings.Join(n.WaitingOn, ", "))
		}
	}
	switch {
	case done == len(p.Nodes):
		fmt.Fprintln(w, "all nodes completed → check the whole result against the goal, then report")
	case len(ready) == 0 && !slices.ContainsFunc(p.Nodes, func(n Node) bool { return n.Status == Running }):
		fmt.Fprintln(w, "nothing can run → report the blocked nodes and ask the human whether to re-plan")
	}
	return nil
}

// Verify records evidence for node id. A command runs from root with sh -c;
// a `human review:` node needs what the human confirmed. It returns whether
// the node passed, and the command output.
func Verify(root string, p *Plan, id, confirmed string, timeout time.Duration) (bool, string, []cli.Finding) {
	if fs := mustRun(root, p); len(fs) > 0 {
		return false, "", fs
	}
	n := p.Node(id)
	if n == nil {
		return false, "", []cli.Finding{{File: p.path, Problem: "no node " + id, Fix: "use an id from the plan"}}
	}
	for _, d := range n.DependsOn {
		if p.Node(d).Status != Completed {
			return false, "", []cli.Finding{{File: p.path, Line: p.line(id),
				Problem: "node " + id + " depends on " + d + ", which is not completed", Fix: "complete " + d + " first"}}
		}
	}
	ev := &Evidence{At: now().Format(time.RFC3339)}
	var output string
	if what, ok := strings.CutPrefix(n.Verification, HumanReview); ok {
		if strings.TrimSpace(confirmed) == "" {
			return false, "", []cli.Finding{{File: p.path, Line: p.line(id),
				Problem: "node " + id + " needs human review:" + what,
				Fix:     "ask the human, then pass what they confirmed with --confirmed"}}
		}
		ev.Human = confirmed
	} else {
		var err error
		output, err = progress.Exec(root, n.Verification, timeout)
		code := 0
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			code = ee.ExitCode()
		case err != nil:
			code = -1
			output += "\n" + err.Error()
		}
		ev.Exit = &code
		ev.Output = Tail(output, EvidenceLines)
	}
	n.Evidence = ev
	ok := passed(ev)
	switch {
	case ok:
		n.Status = Completed
	case n.Status == Pending:
		n.Status = Running
	}
	refreshWaiting(p)
	return ok, output, nil
}

// mustRun reports why the plan may not run yet: it is invalid, or it has
// no approval and Gate stops it. It first brings the plan status up to
// date, which the caller saves.
func mustRun(root string, p *Plan) []cli.Finding {
	p.Status = p.Derive()
	if fs := Check(p); len(fs) > 0 {
		return fs
	}
	protected, fs := Protected(root, p.progressDir)
	if len(fs) > 0 {
		return fs
	}
	return Gate(p, protected, true)
}

// Tail returns the last n lines of s.
func Tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func oneLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i] + " …"
	}
	return s
}
