package harness

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

const GoalDir = "progress/goals"

type GoalBudget struct {
	Minutes  int     `yaml:"minutes,omitempty" json:"minutes"`
	Attempts int     `yaml:"attempts,omitempty" json:"attempts"`
	Cost     float64 `yaml:"cost,omitempty" json:"cost"`
}

type GoalTask struct {
	ID           string     `yaml:"id"`
	Type         string     `yaml:"type"`
	Goal         string     `yaml:"goal"`
	Acceptance   []string   `yaml:"acceptance,omitempty"`
	Proof        string     `yaml:"proof,omitempty"`
	Scenario     string     `yaml:"scenario,omitempty"`
	Scope        []string   `yaml:"scope,omitempty"`
	Protected    []string   `yaml:"protected,omitempty"`
	Dependencies []string   `yaml:"dependencies,omitempty"`
	Budget       GoalBudget `yaml:"budget"`
	Status       string     `yaml:"status,omitempty"`
	Attempts     int        `yaml:"attempts,omitempty"`
	ElapsedMS    int64      `yaml:"elapsed_ms,omitempty"`
	Cost         float64    `yaml:"cost,omitempty"`
	Failure      string     `yaml:"failure,omitempty"`
	EvidenceHash string     `yaml:"evidence_hash,omitempty"`
}

type GoalApproval struct {
	By       string `yaml:"by"`
	At       string `yaml:"at"`
	Hash     string `yaml:"hash"`
	Snapshot string `yaml:"snapshot"`
}

type GoalContract struct {
	ID        string        `yaml:"id"`
	Goal      string        `yaml:"goal"`
	Status    string        `yaml:"status"`
	Tasks     []GoalTask    `yaml:"tasks"`
	Approval  *GoalApproval `yaml:"approval,omitempty"`
	Handoff   string        `yaml:"handoff,omitempty"`
	Scenarios []Scenario    `yaml:"scenarios,omitempty"`
	CreatedAt string        `yaml:"created_at"`
	UpdatedAt string        `yaml:"updated_at"`
}

type Scenario struct {
	ID     string `yaml:"id"`
	Kind   string `yaml:"kind"`
	Steps  string `yaml:"steps"`
	Script string `yaml:"script"`
	Hash   string `yaml:"hash,omitempty"`
}

var goalIDRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func GoalResolve(root, id string) (string, error) {
	base := filepath.Join(root, filepath.FromSlash(GoalDir))
	if strings.TrimSpace(id) != "" {
		p := filepath.Join(base, id)
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("goal %q is not found", id)
		}
		return p, nil
	}
	entries, err := os.ReadDir(base)
	if err != nil || len(entries) == 0 {
		return "", fmt.Errorf("no goals found")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() > entries[j].Name() })
	for _, e := range entries {
		if e.IsDir() {
			return filepath.Join(base, e.Name()), nil
		}
	}
	return "", fmt.Errorf("no goals found")
}

func GoalCreate(root, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("goal text is empty")
	}
	id := slug(text)
	if id == "" {
		id = "goal"
	}
	base := filepath.Join(root, filepath.FromSlash(GoalDir))
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	dir := filepath.Join(base, id)
	for n := 2; ; n++ {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			break
		}
		dir = filepath.Join(base, fmt.Sprintf("%s-%d", id, n))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	id = filepath.Base(dir)
	now := time.Now().UTC().Format(time.RFC3339)
	g := GoalContract{ID: id, Goal: text, Status: "draft", Tasks: []GoalTask{}, CreatedAt: now, UpdatedAt: now}
	if err := saveGoal(dir, &g); err != nil {
		return "", err
	}
	goalMD := "# Goal\n\n" + text + "\n\n## Sub-task list\n\nDraft sub-tasks in `goal.yaml`, then run `pok goal check " + id + "`.\n"
	return id, os.WriteFile(filepath.Join(dir, "goal.md"), []byte(goalMD), 0o644)
}

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
			lastDash = false
		} else if b.Len() > 0 && !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 48 {
		out = strings.Trim(out[:48], "-")
	}
	return out
}

func loadGoal(dir string) (*GoalContract, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "goal.yaml"))
	if err != nil {
		return nil, err
	}
	var g GoalContract
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&g); err != nil {
		return nil, err
	}
	return &g, nil
}

func saveGoal(dir string, g *GoalContract) error {
	g.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	b, err := yaml.Marshal(g)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "goal.yaml"), b, 0o644)
}

func GoalHash(g *GoalContract) (string, error) {
	copy := *g
	copy.Status = ""
	copy.Approval = nil
	copy.Handoff = ""
	copy.UpdatedAt = ""
	copy.Tasks = append([]GoalTask(nil), g.Tasks...)
	for i := range copy.Tasks {
		copy.Tasks[i].Status = ""
		copy.Tasks[i].Attempts = 0
		copy.Tasks[i].ElapsedMS = 0
		copy.Tasks[i].Cost = 0
		copy.Tasks[i].Failure = ""
		copy.Tasks[i].EvidenceHash = ""
	}
	copy.Scenarios = append([]Scenario(nil), g.Scenarios...)
	for i := range copy.Scenarios {
		copy.Scenarios[i].Hash = ""
	}
	raw, err := yaml.Marshal(&copy)
	if err != nil {
		return "", err
	}
	return hashBytes(raw), nil
}

func hashBytes(raw []byte) string {
	sum := [32]byte{}
	sum = sha256.Sum256(raw)
	return fmt.Sprintf("sha256:%x", sum[:])
}

func GoalCheck(root, dir string) ([]string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return nil, err
	}
	var findings []string
	if !goalIDRe.MatchString(g.ID) {
		findings = append(findings, "goal id must be kebab-case")
	}
	if strings.TrimSpace(g.Goal) == "" {
		findings = append(findings, "goal text is missing")
	}
	if len(g.Tasks) == 0 {
		findings = append(findings, "goal has no sub-tasks")
	}
	seen := map[string]bool{}
	for i, t := range g.Tasks {
		name := t.ID
		if name == "" {
			name = fmt.Sprintf("tasks[%d]", i)
		}
		if !goalIDRe.MatchString(t.ID) {
			findings = append(findings, name+": id must be kebab-case")
		}
		if seen[t.ID] {
			findings = append(findings, name+": duplicate sub-task id")
		}
		seen[t.ID] = true
		if t.Type != "implement" && t.Type != "fix" && t.Type != "audit" && t.Type != "benchmark" {
			findings = append(findings, name+": type must be implement, fix, audit or benchmark")
		}
		if len(t.Acceptance) == 0 {
			findings = append(findings, name+": acceptance criteria are required")
		}
		if strings.TrimSpace(t.Proof) == "" && strings.TrimSpace(t.Scenario) == "" {
			findings = append(findings, name+": proof or acceptance scenario is required")
		}
		if t.Proof != "" {
			out, err := runShell(root, t.Proof, 10*time.Minute)
			code := 0
			if err != nil {
				code = 1
			}
			stateDir, _ := StateDir(root, g.ID)
			_ = Append(stateDir, Entry{Type: "goal_proof_baseline", Task: t.ID, Command: t.Proof,
				ExitCode: &code, Output: Tail(out, 20)})
			if err == nil {
				findings = append(findings, name+": proof already passes on the untouched project; add a failing proof")
			}
		}
		for _, p := range t.Protected {
			for _, scope := range t.Scope {
				if scopeOverlap(scope, p) {
					findings = append(findings, name+": scope overlaps protected path "+p)
				}
			}
		}
		if t.Budget.Attempts < 1 || t.Budget.Minutes < 1 {
			findings = append(findings, name+": time and attempt budgets are required")
		}
		for _, dep := range t.Dependencies {
			if !seen[dep] && !goalTaskExists(g.Tasks, dep) {
				findings = append(findings, name+": dependency "+dep+" is not a sub-task")
			}
		}
		if t.Type == "audit" {
			findings = append(findings, checkAuditContract(root, dir, &t)...)
		}
	}
	for _, s := range g.Scenarios {
		if s.Kind != "cli" && s.Kind != "http" && s.Kind != "web" {
			findings = append(findings, "scenario "+s.ID+": kind must be cli, http or web")
		}
		if s.Kind == "web" {
			if !hasBrowser() {
				findings = append(findings, "scenario "+s.ID+": web scenarios unavailable")
			}
		}
		script := filepath.Join(dir, filepath.FromSlash(s.Script))
		if _, err := os.Stat(script); err != nil {
			findings = append(findings, "scenario "+s.ID+": script is missing: "+s.Script)
			continue
		}
		out, err := runScenario(root, script)
		stateDir, _ := StateDir(root, g.ID)
		code := 0
		if err != nil {
			code = 1
		}
		_ = Append(stateDir, Entry{Type: "goal_scenario_baseline", Task: s.ID, Command: script,
			ExitCode: &code, Output: Tail(out, 20)})
		if err == nil {
			findings = append(findings, "scenario "+s.ID+": already passes on the untouched project")
		}
	}
	return findings, nil
}

func goalTaskExists(tasks []GoalTask, id string) bool {
	for _, t := range tasks {
		if t.ID == id {
			return true
		}
	}
	return false
}

func scopeOverlap(scope, protected string) bool {
	scope = filepath.ToSlash(scope)
	protected = filepath.ToSlash(protected)
	if scope == protected {
		return true
	}
	if strings.HasSuffix(scope, "/") {
		return strings.HasPrefix(protected, scope)
	}
	if strings.HasSuffix(protected, "/") {
		return strings.HasPrefix(scope, protected)
	}
	matched, _ := filepath.Match(scope, protected)
	if matched {
		return true
	}
	matched, _ = filepath.Match(protected, scope)
	return matched
}

func checkAuditContract(root, dir string, t *GoalTask) []string {
	path := filepath.Join(dir, "findings.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		return []string{t.ID + ": audit findings file is missing"}
	}
	var findings []string
	re := regexp.MustCompile(`([^\s` + "`" + `]+):([0-9]+)`)
	for _, match := range re.FindAllStringSubmatch(string(raw), -1) {
		line, _ := fmt.Sscanf(match[2], "%d")
		_ = line
		n := 0
		fmt.Sscanf(match[2], "%d", &n)
		p := filepath.Join(root, filepath.FromSlash(match[1]))
		b, err := os.ReadFile(p)
		if err != nil || n < 1 {
			findings = append(findings, t.ID+": audit finding cites missing file or line "+match[1]+":"+match[2])
			continue
		}
		lines := strings.Split(string(b), "\n")
		if n > len(lines) {
			findings = append(findings, t.ID+": audit finding cites missing line "+match[1]+":"+match[2])
		}
	}
	return findings
}

func runShell(root, command string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return Tail(string(out), 20), fmt.Errorf("command timed out")
	}
	return string(out), err
}

func runScenario(root, script string) (string, error) {
	return runShell(root, script, 10*time.Minute)
}

func hasBrowser() bool {
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "playwright"} {
		if _, err := exec.LookPath(name); err == nil {
			return true
		}
	}
	return false
}

func GoalApprove(root, dir, by string) (string, error) {
	if strings.TrimSpace(by) == "" {
		return "", fmt.Errorf("human approver is required")
	}
	g, err := loadGoal(dir)
	if err != nil {
		return "", err
	}
	if findings, err := GoalCheck(root, dir); err != nil || len(findings) > 0 {
		if err != nil {
			return "", err
		}
		return "", fmt.Errorf("goal check has %d problem(s): %s", len(findings), strings.Join(findings, "; "))
	}
	hash, err := GoalHash(g)
	if err != nil {
		return "", err
	}
	snapshot, err := projectSnapshot(root)
	if err != nil {
		return "", err
	}
	for i := range g.Scenarios {
		script := filepath.Join(dir, filepath.FromSlash(g.Scenarios[i].Script))
		raw, err := os.ReadFile(script)
		if err != nil {
			return "", err
		}
		g.Scenarios[i].Hash = hashBytes(raw)
	}
	g.Status = "approved"
	g.Approval = &GoalApproval{
		By: by, At: time.Now().UTC().Format(time.RFC3339),
		Hash: hash, Snapshot: snapshot,
	}
	if err := saveGoal(dir, g); err != nil {
		return "", err
	}
	stateDir, _ := StateDir(root, g.ID)
	code := 0
	_ = Append(stateDir, Entry{Type: "goal_approve", Task: g.ID, Status: "approved",
		Reason: "approved by " + by, ExitCode: &code})
	return hash, nil
}

func projectSnapshot(root string) (string, error) {
	h := sha256.New()
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if info.IsDir() {
			if rel == ".git" || strings.HasPrefix(rel, ".git/") ||
				strings.HasPrefix(rel, filepath.ToSlash(os.TempDir())) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(rel, "progress/goals/") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if len(raw) > 5<<20 {
			return nil
		}
		fmt.Fprintf(h, "%s\x00%d\x00", rel, len(raw))
		h.Write(raw)
		return nil
	})
	if err != nil {
		return "", err
	}
	return "sha256:" + fmt.Sprintf("%x", h.Sum(nil)), nil
}

func GoalNext(root, dir string) (string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return "", err
	}
	if g.Approval == nil {
		return "blocked: goal is not approved", nil
	}
	if err := GoalApprovalStillValid(root, dir); err != nil {
		return "", err
	}
	for _, t := range g.Tasks {
		if t.Status == "verified" || t.Status == "done" {
			continue
		}
		ready := true
		for _, dep := range t.Dependencies {
			dt := goalTaskPtr(g.Tasks, dep)
			if dt == nil || dt.Status != "done" {
				ready = false
				break
			}
		}
		if !ready {
			continue
		}
		if t.Status == "stuck" || t.Status == "blocked" || t.Status == "budget-exhausted" {
			return "blocked: " + t.ID + ": " + goalFailure(t), nil
		}
		scope := "any project file"
		if len(t.Scope) > 0 {
			scope = strings.Join(t.Scope, ", ")
		}
		proof := t.Proof
		if proof == "" {
			proof = "scenario " + t.Scenario
		}
		return fmt.Sprintf("NEXT %s (%s)\ngoal: %s\nacceptance: %s\nscope: %s\nproof: %s\nfailure: %s",
			t.ID, t.Type, t.Goal, strings.Join(t.Acceptance, "; "), scope, proof, goalFailure(t)), nil
	}
	return "goal complete", nil
}

func goalTaskPtr(tasks []GoalTask, id string) *GoalTask {
	for i := range tasks {
		if tasks[i].ID == id {
			return &tasks[i]
		}
	}
	return nil
}

func goalFailure(t GoalTask) string {
	if strings.TrimSpace(t.Failure) != "" {
		return t.Failure
	}
	if t.Status == "" {
		return "none"
	}
	return t.Status
}

func GoalApprovalStillValid(root, dir string) error {
	g, err := loadGoal(dir)
	if err != nil {
		return err
	}
	if g.Approval == nil {
		return fmt.Errorf("goal is not approved")
	}
	hash, err := GoalHash(g)
	if err != nil {
		return err
	}
	if hash != g.AppApprovalHash() {
		return fmt.Errorf("goal contract changed after approval")
	}
	for _, s := range g.Scenarios {
		if s.Hash == "" {
			return fmt.Errorf("scenario %s has no approval hash", s.ID)
		}
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(s.Script)))
		if err != nil {
			return err
		}
		if hashBytes(raw) != s.Hash {
			return fmt.Errorf("scenario %s changed after approval", s.ID)
		}
	}
	return nil
}

func (g *GoalContract) AppApprovalHash() string {
	if g.Approval == nil {
		return ""
	}
	return g.Approval.Hash
}

func GoalHandoff(root, dir, note string) error {
	g, err := loadGoal(dir)
	if err != nil {
		return err
	}
	note = strings.TrimSpace(note)
	if note == "" {
		return fmt.Errorf("handoff note is empty")
	}
	entry := time.Now().UTC().Format(time.RFC3339) + " " + note
	if strings.TrimSpace(g.Handoff) != "" {
		g.Handoff += "\n" + entry
	} else {
		g.Handoff = entry
	}
	if err := saveGoal(dir, g); err != nil {
		return err
	}
	stateDir, _ := StateDir(root, g.ID)
	return Append(stateDir, Entry{Type: "handoff", Task: g.ID, Output: note})
}

func GoalStatus(root, dir string) (map[string]any, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return nil, err
	}
	tasks := make([]map[string]any, 0, len(g.Tasks))
	for _, t := range g.Tasks {
		stuckReason := ""
		if t.Attempts > 0 && t.Status != "done" {
			if t.Attempts >= t.Budget.Attempts {
				stuckReason = "attempt budget exhausted"
			} else if strings.TrimSpace(t.Failure) != "" {
				stuckReason = "stuck: repeated failure or no progress"
			}
		}
		tasks = append(tasks, map[string]any{
			"id": t.ID, "state": displayGoalTaskState(t), "attempts": t.Attempts,
			"elapsed_ms": t.ElapsedMS, "cost": t.Cost, "last_failure": t.Failure,
			"evidence": t.EvidenceHash, "scope": t.Scope, "protected": t.Protected,
			"stuck": stuckReason,
		})
	}
	return map[string]any{"goal": g.Goal, "id": g.ID, "state": g.Status,
		"approval": g.Approval, "handoff": g.Handoff, "tasks": tasks}, nil
}

func displayGoalTaskState(t GoalTask) string {
	if t.Status == "" {
		return "todo"
	}
	return t.Status
}

func GoalDoneTask(root, dir, taskID string, timeout time.Duration) (bool, string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return false, "", err
	}
	if err := GoalApprovalStillValid(root, dir); err != nil {
		return false, "", err
	}
	t := goalTaskPtr(g.Tasks, taskID)
	if t == nil {
		return false, "", fmt.Errorf("sub-task %q is not found", taskID)
	}
	for _, dep := range t.Dependencies {
		d := goalTaskPtr(g.Tasks, dep)
		if d == nil || d.Status != "done" {
			return false, "", fmt.Errorf("dependency %s is not verified", dep)
		}
	}
	t.Attempts++
	t.StartTimeSafe(root)
	var out string
	var errRun error
	if t.Proof != "" {
		out, errRun = runShell(root, t.Proof, timeout)
	} else if t.Scenario != "" {
		scriptRel := t.Scenario
		for _, s := range g.Scenarios {
			if s.ID == t.Scenario {
				scriptRel = s.Script
				break
			}
		}
		script := filepath.Join(dir, filepath.FromSlash(scriptRel))
		out, errRun = runScenario(root, script)
		capturePath := filepath.Join(dir, "evidence", "scenario-"+t.ID+".log")
		_ = os.MkdirAll(filepath.Dir(capturePath), 0o755)
		_ = os.WriteFile(capturePath, []byte(out), 0o600)
		_ = AppendGoalEvidence(root, g.ID, t.ID, out, errRun)
	} else {
		errRun = fmt.Errorf("no proof or scenario")
	}
	if t.Type == "audit" && errRun == nil {
		if audit := checkAuditContract(root, dir, t); len(audit) > 0 {
			errRun = fmt.Errorf("%s", strings.Join(audit, "; "))
		}
	}
	if t.Type == "benchmark" && errRun == nil {
		if errRun = benchmarkCheck(root, dir, t, timeout); errRun != nil {
			out = errRun.Error()
		}
	}
	if errRun != nil {
		t.Failure = Tail(out, 20)
		if t.Attempts >= t.Budget.Attempts {
			t.Status = "budget-exhausted"
		} else {
			t.Status = "stuck"
		}
		saveGoal(dir, g)
		return false, t.Failure, nil
	}
	stateDir, _ := StateDir(root, g.ID)
	code := 0
	_ = Append(stateDir, Entry{Type: "goal_task_done", Task: t.ID, Status: "done", ExitCode: &code,
		Output: Tail(out, 20)})
	latest, _ := LatestHash(filepath.Join(stateDir, "evidence.jsonl"))
	t.Status = "done"
	t.Failure = ""
	t.EvidenceHash = latest
	if err := saveGoal(dir, g); err != nil {
		return false, "", err
	}
	return true, out, nil
}

func GoalDoneTaskByID(root, taskID string, timeout time.Duration) (bool, string, error) {
	dir, err := GoalResolve(root, "")
	if err != nil {
		return false, "", err
	}
	g, err := loadGoal(dir)
	if err != nil {
		return false, "", err
	}
	if goalTaskPtr(g.Tasks, taskID) == nil {
		return false, "", fmt.Errorf("not a goal sub-task")
	}
	return GoalDoneTask(root, dir, taskID, timeout)
}

func (t *GoalTask) StartTimeSafe(root string) {
	// Runtime fields are updated by this harness; a wall-clock value is not an agent claim.
	t.ElapsedMS = time.Now().UnixMilli()
}

func AppendGoalEvidence(root, goal, task, out string, err error) error {
	stateDir, errDir := StateDir(root, goal)
	if errDir != nil {
		return errDir
	}
	code := 0
	status := "passed"
	if err != nil {
		code = 1
		status = "failed"
	}
	return Append(stateDir, Entry{Type: "goal_scenario", Task: task, Status: status,
		ExitCode: &code, Output: Tail(out, 20)})
}

func benchmarkCheck(root, dir string, t *GoalTask, timeout time.Duration) error {
	if t.Proof == "" {
		return fmt.Errorf("benchmark has no harness proof command")
	}
	rawDir := filepath.Join(dir, "evidence")
	if err := os.MkdirAll(rawDir, 0o755); err != nil {
		return err
	}
	runs := 5
	var raw []string
	for i := 0; i < runs; i++ {
		out, err := runShell(root, t.Proof, timeout)
		raw = append(raw, strings.TrimSpace(out))
		if err != nil {
			return fmt.Errorf("benchmark run %d failed: %s", i+1, Tail(out, 20))
		}
	}
	if err := os.WriteFile(filepath.Join(rawDir, "benchmark-"+t.ID+".txt"), []byte(strings.Join(raw, "\n---\n")+"\n"), 0o600); err != nil {
		return err
	}
	return nil
}

func GoalDone(root, dir string, timeout time.Duration) (bool, string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return false, "", err
	}
	gateOut, gateErr := runShell(root, "./verify", timeout)
	if gateErr != nil {
		return false, Tail(gateOut, 20), nil
	}
	for i := range g.Tasks {
		t := &g.Tasks[i]
		if t.Status != "done" {
			ok, out, err := GoalDoneTask(root, dir, t.ID, timeout)
			if err != nil {
				return false, "", err
			}
			if !ok {
				return false, out, nil
			}
		}
	}
	g.Status = "verified"
	if err := saveGoal(dir, g); err != nil {
		return false, "", err
	}
	stateDir, _ := StateDir(root, g.ID)
	code := 0
	_ = Append(stateDir, Entry{Type: "goal_done", Task: g.ID, Status: "verified",
		Command: "./verify", ExitCode: &code, Output: Tail(gateOut, 20)})
	return true, gateOut, nil
}

func GoalReview(root, dir string) (string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Goal review\n\n## Goal\n\n%s\n\n## Sub-tasks\n\n", g.Goal)
	for _, t := range g.Tasks {
		marker := "NOT VERIFIED"
		if t.Status == "done" {
			marker = "HARNESS-VERIFIED"
		} else if t.Status != "" {
			marker = "AGENT-CLAIMED"
		}
		fmt.Fprintf(&b, "- [%s] **%s**: %s\n", marker, t.ID, t.Goal)
		fmt.Fprintf(&b, "  - evidence: %s\n", displayEvidence(t.EvidenceHash))
		fmt.Fprintf(&b, "  - scope: %s\n", strings.Join(t.Scope, ", "))
		fmt.Fprintf(&b, "  - attempts: %d\n", t.Attempts)
	}
	fmt.Fprintln(&b, "\n## Gate and reproduce")
	fmt.Fprintln(&b, "- Gate: `./verify`")
	for _, t := range g.Tasks {
		if t.Proof != "" {
			fmt.Fprintf(&b, "- `%s`: `%s`\n", t.ID, t.Proof)
		} else if t.Scenario != "" {
			fmt.Fprintf(&b, "- `%s`: `pok goal scenario %s %s`\n", t.ID, g.ID, t.Scenario)
		}
	}
	fmt.Fprintln(&b, "\n## Weak spots")
	weak := weakSpots(g)
	if len(weak) == 0 {
		fmt.Fprintln(&b, "- No automatic weak spots found.")
	} else {
		for _, w := range weak {
			fmt.Fprintf(&b, "- %s\n", w)
		}
	}
	out := b.String()
	path := filepath.Join(dir, "review.md")
	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		return "", err
	}
	return out, nil
}

func displayEvidence(hash string) string {
	if strings.TrimSpace(hash) == "" {
		return "none"
	}
	return hash
}

func weakSpots(g *GoalContract) []string {
	var out []string
	scenarioCount := len(g.Scenarios)
	if scenarioCount == 0 {
		out = append(out, "No acceptance scenarios cover running the app.")
	}
	for _, t := range g.Tasks {
		if t.Proof == "" && t.Scenario == "" {
			out = append(out, t.ID+" has no harness proof.")
		}
	}
	return out
}

func GoalImprove(root, dir string) ([]string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return nil, err
	}
	stateDir, _ := StateDir(root, g.ID)
	path := filepath.Join(stateDir, "evidence.jsonl")
	raw, _ := os.ReadFile(path)
	failureStages := map[string]int{}
	sc := strings.Split(string(raw), "\n")
	for _, line := range sc {
		var e Entry
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		if e.Status == "failed" || (e.ExitCode != nil && *e.ExitCode != 0) {
			key := e.Type
			if e.Command != "" {
				key = e.Command
			}
			failureStages[key]++
		}
	}
	keys := make([]string, 0, len(failureStages))
	for k := range failureStages {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := []string{}
	for _, k := range keys {
		if failureStages[k] >= 2 {
			out = append(out, fmt.Sprintf("Repeated failure stage %q fired %d times; suggest splitting or adding a narrower hint.", k, failureStages[k]))
		}
	}
	for _, t := range g.Tasks {
		if t.Attempts >= 3 {
			out = append(out, fmt.Sprintf("Task %s has many retries; suggest re-briefing or splitting.", t.ID))
		}
	}
	if len(out) == 0 {
		out = append(out, "No repeated evidence pattern found.")
	}
	return out, nil
}

func GoalNote(root, dir, text string) error {
	g, err := loadGoal(dir)
	if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return fmt.Errorf("manual intervention note is empty")
	}
	stateDir, _ := StateDir(root, g.ID)
	code := 0
	return Append(stateDir, Entry{Type: "manual_intervention", Task: g.ID,
		Reason: text, ExitCode: &code})
}

func GoalSafeRun(root, dir string) (string, error) {
	g, err := loadGoal(dir)
	if err != nil {
		return "", err
	}
	branch, _ := exec.Command("git", "-C", root, "branch", "--show-current").Output()
	branchName := strings.TrimSpace(string(branch))
	isolated := branchName != "" && branchName != "main" && branchName != "master"
	if !isolated {
		isolated = hasWorktreeCopy(root)
	}
	for _, t := range g.Tasks {
		if t.Budget.Attempts < 1 || t.Budget.Minutes < 1 {
			return "REFUSE: per-task attempts and time budgets are required", nil
		}
	}
	if !isolated {
		return "REFUSE: goal is not on an isolated branch or worktree/copy", nil
	}
	return "SAFE: isolated=" + branchName + "; budgets configured; protected paths: main/master/deploy/push/delete/credential deny list is advisory", nil
}

func hasWorktreeCopy(root string) bool {
	top, err := exec.Command("git", "-C", root, "rev-parse", "--git-common-dir").Output()
	if err != nil {
		return false
	}
	gitDir, err := exec.Command("git", "-C", root, "rev-parse", "--git-dir").Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(top)) != strings.TrimSpace(string(gitDir))
}
