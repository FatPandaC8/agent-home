// Package plan reads, checks and updates task plans: static DAGs stored as
// YAML in progress/plans/<task-id>.yaml. See the task-execution workflow.
//
// The structure of a plan (goal, node ids, tasks, dependencies, expected
// outputs and verifications) is fixed once a human approves it; the approval
// stores a hash of that structure. Status, notes and evidence change while
// the plan runs. pok only reads and writes the file: it never runs nodes on
// its own.
package plan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// Dir is where plans live, relative to the progress directory.
const Dir = "plans"

// Status is the state of one node.
type Status string

const (
	Pending   Status = "pending"
	Running   Status = "running"
	Completed Status = "completed"
	Blocked   Status = "blocked"
)

// Plan statuses. pok derives them from the approval and the nodes, and
// writes them each time it saves a plan.
const (
	Draft         = "draft"     // not approved, and no node started
	Approved      = "approved"  // approved, every node pending
	PlanRunning   = "running"   // work has started
	PlanBlocked   = "blocked"   // a node is blocked
	PlanCompleted = "completed" // every node completed
)

// HumanReview prefixes a verification that only a human can perform.
const HumanReview = "human review:"

// Evidence is what pok recorded when it verified a node. Exactly one of
// Exit (a command ran) or Human (a human confirmed) is set.
type Evidence struct {
	At     string `yaml:"at"`
	Exit   *int   `yaml:"exit,omitempty"`
	Human  string `yaml:"human,omitempty"`
	Output string `yaml:"output,omitempty"`
}

// Node is one step of the plan.
type Node struct {
	ID             string    `yaml:"id"`
	Task           string    `yaml:"task"`
	DependsOn      []string  `yaml:"depends_on,flow"`
	Acceptance     []string  `yaml:"acceptance,omitempty,flow"`
	ExpectedOutput string    `yaml:"expected_output"`
	Verification   string    `yaml:"verification"`
	Status         Status    `yaml:"status"`
	WaitingOn      []string  `yaml:"waiting_on,omitempty,flow"`
	Notes          string    `yaml:"notes,omitempty"`
	Evidence       *Evidence `yaml:"evidence,omitempty"`
}

// Approval records that a human confirmed the plan's correctness and scope.
type Approval struct {
	By       string `yaml:"by"`
	At       string `yaml:"at"`
	Hash     string `yaml:"hash"`
	Snapshot string `yaml:"snapshot,omitempty"`
}

// Plan is one task's DAG.
type Plan struct {
	Task       string    `yaml:"task"`
	Goal       string    `yaml:"goal"`
	Status     string    `yaml:"status"`
	Touches    []string  `yaml:"touches,omitempty,flow"` // path patterns the work may change
	Acceptance []string  `yaml:"acceptance,omitempty,flow"`
	Approval   *Approval `yaml:"approval,omitempty"`
	Nodes      []Node    `yaml:"nodes"`

	path        string         // as given to Load, for findings
	progressDir string         // the directory that holds plans/ for this plan
	lines       map[string]int // node id → line of its list item; "" → line of nodes:
}

// Path is the file the plan was loaded from.
func (p *Plan) Path() string { return p.path }

// Node returns the node with id, or nil.
func (p *Plan) Node(id string) *Node {
	for i := range p.Nodes {
		if p.Nodes[i].ID == id {
			return &p.Nodes[i]
		}
	}
	return nil
}

func (p *Plan) line(id string) int { return p.lines[id] }

var lineRe = regexp.MustCompile(`line (\d+)`)

// Parse decodes raw strictly: unknown fields are errors, so a typo cannot
// silently drop data. rel names the file in findings.
func Parse(rel string, raw []byte) (*Plan, []cli.Finding) {
	p := &Plan{path: rel, progressDir: path.Dir(path.Dir(rel)), lines: map[string]int{}}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(p); err != nil {
		var out []cli.Finding
		for _, msg := range strings.Split(err.Error(), "\n") {
			msg = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(msg), "yaml: unmarshal errors:"))
			if msg == "" {
				continue
			}
			line := 0
			if m := lineRe.FindStringSubmatch(msg); m != nil {
				line, _ = strconv.Atoi(m[1])
			}
			out = append(out, cli.Finding{File: rel, Line: line, Problem: "invalid plan: " + msg,
				Fix: "follow the plan format in progress/plans/README.md"})
		}
		return nil, out
	}
	var doc yaml.Node
	if yaml.Unmarshal(raw, &doc) == nil && len(doc.Content) == 1 {
		m := doc.Content[0]
		for i := 0; i+1 < len(m.Content); i += 2 {
			if m.Content[i].Value != "nodes" {
				continue
			}
			p.lines[""] = m.Content[i].Line
			for _, item := range m.Content[i+1].Content {
				for j := 0; j+1 < len(item.Content); j += 2 {
					if item.Content[j].Value == "id" {
						p.lines[item.Content[j+1].Value] = item.Line
					}
				}
			}
		}
	}
	return p, nil
}

// Load reads and parses the plan at rel, relative to root.
func Load(root, rel string) (*Plan, []cli.Finding) {
	raw, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return nil, []cli.Finding{{File: rel, Problem: "cannot read plan: " + err.Error()}}
	}
	return Parse(rel, raw)
}

// Derive returns the plan status that the approval and the nodes imply.
func (p *Plan) Derive() string {
	pending, completed := 0, 0
	for _, n := range p.Nodes {
		switch n.Status {
		case Blocked:
			return PlanBlocked
		case Pending:
			pending++
		case Completed:
			completed++
		}
	}
	switch {
	case len(p.Nodes) > 0 && completed == len(p.Nodes):
		return PlanCompleted
	case pending == len(p.Nodes) && p.Approval == nil:
		return Draft
	case pending == len(p.Nodes):
		return Approved
	}
	return PlanRunning
}

// Save writes the plan back to root/path, with its status brought up to
// date. Comments in the file are not kept, so the header says where notes
// belong.
func (p *Plan) Save(root string) error {
	p.Status = p.Derive()
	var b bytes.Buffer
	fmt.Fprintf(&b, "# Plan for task %s. pok rewrites this file: put notes in `notes`, not in comments.\n", p.Task)
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(p); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, p.path), b.Bytes(), 0o644)
}

// Hash identifies the plan's structure: everything a human approves, and
// nothing that changes while the plan runs.
func (p *Plan) Hash() string {
	type shape struct {
		ID, Task, ExpectedOutput, Verification string
		Acceptance                             []string
		DependsOn                              []string
	}
	s := struct {
		Goal       string
		Acceptance []string `json:",omitempty"`
		Touches    []string `json:",omitempty"` // left out when empty, so older approvals stay valid
		Nodes      []shape
	}{Goal: p.Goal, Acceptance: p.Acceptance, Touches: p.Touches}
	for _, n := range p.Nodes {
		s.Nodes = append(s.Nodes, shape{n.ID, n.Task, n.ExpectedOutput, n.Verification, n.Acceptance, n.DependsOn})
	}
	b, _ := json.Marshal(s)
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:8])
}

// LegacyHash preserves approvals made before acceptance IDs were added.
func (p *Plan) LegacyHash() string {
	type shape struct {
		ID, Task, ExpectedOutput, Verification string
		DependsOn                              []string
	}
	s := struct {
		Goal    string
		Touches []string `json:",omitempty"`
		Nodes   []shape
	}{Goal: p.Goal, Touches: p.Touches}
	for _, n := range p.Nodes {
		s.Nodes = append(s.Nodes, shape{n.ID, n.Task, n.ExpectedOutput, n.Verification, n.DependsOn})
	}
	b, _ := json.Marshal(s)
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:8])
}

// Files lists the plans in root/progressDir/plans, sorted, as paths
// relative to root.
func Files(root, progressDir string) []string {
	matches, _ := filepath.Glob(filepath.Join(root, progressDir, Dir, "*.yaml"))
	var out []string
	for _, m := range matches {
		rel, _ := filepath.Rel(root, m)
		out = append(out, filepath.ToSlash(rel))
	}
	return out
}
