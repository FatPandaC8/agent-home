// Command pok makes projects legible and checkable for coding agents.
// Every subcommand prints terse, actionable output and uses the exit codes
// in internal/cli: 0 ok, 1 findings, 2 usage error.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	agenthome "github.com/FatPandaC8/agent-home"
	"github.com/FatPandaC8/agent-home/pok/internal/adopt"
	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/diffcheck"
	"github.com/FatPandaC8/agent-home/pok/internal/docrules"
	"github.com/FatPandaC8/agent-home/pok/internal/harness"
	"github.com/FatPandaC8/agent-home/pok/internal/knowledge"
	"github.com/FatPandaC8/agent-home/pok/internal/plan"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
	"github.com/FatPandaC8/agent-home/pok/internal/repocheck"
	"github.com/FatPandaC8/agent-home/pok/internal/research"
	"github.com/FatPandaC8/agent-home/pok/internal/rules"
	"github.com/FatPandaC8/agent-home/pok/internal/scan"
)

const usage = `pok: tools that make projects legible and checkable for coding agents.

Usage:
  pok scan [--json] [--knowledge-dir D] [dir]
                               detect languages, tools, commands, CI, agent files, adoption state
  pok adopt [--dry-run] [dir]  install the engineering template and skills; never overwrites
  pok adopt research [--dry-run] [dir]
                               install the research template; never overwrites
  pok adopt update [--dry-run] [--force] [dir]
                               bring template files to the latest version; report conflicts, exit 1 on any
  pok check knowledge [--knowledge-dir D] [--progress-dir D] [dir]
                               verify graphs, tasks, AGENTS.md and links match the project
  pok check diff [--base REF] [--knowledge-dir D] [--progress-dir D] [dir]
                               fail weakened checks and structural changes that no decision record names
  pok check repo [dir]         agent-home self-checks: structure, links, skills, policies, imports
  pok tasks [--run] [--timeout T] [--progress-dir D] [dir]
                               list the to-do list; --run re-runs each task's verify command
  pok tasks add [--acceptance A]... [--verify CMD] [--protected P]... [--contract-approved-by NAME] ID GOAL
                               add a to-do at the end of the list
  pok tasks start ID           move a task to in-progress; needs acceptance and a plan
  pok tasks block ID REASON    mark a task blocked, with the reason
  pok tasks done [--timeout T] ID
                               run the task's proof; mark it done if the proof and its plan pass
  pok tasks archive            move done tasks and their plans to progress/archive/
  pok run [--acceptance A]... [--verify CMD] [--protected P]... [--contract-approved-by NAME] TASK
                               launch an OpenCode run with a fixed contract and harness-owned verification
  pok guard install [dir]      install chained pre-commit and pre-push guards
  pok guard check [dir]        run the protected-file check and full gate
  pok protect [--update] [dir]  check or explicitly update the human-owned protection manifest
  pok done [--timeout T] ID     harness-owned task completion
  pok doctor [dir]             test guard controls and report advisory controls
  pok style check [--changed] [--base REF] [--baseline FILE] [paths]
                               check Markdown and HTML with the project style rules
  pok approve-tools --tool T [--tool T] [dir]
                               record a human-approved tool set
  pok catalog                 show the short vetted tool catalog
  pok rule add --pattern TEXT --bypass TEXT ID
                               create a protected deterministic rule with tests
  pok rule check [dir]        verify rule firing and bypass tests exist
  pok garden [dir]            report copyable anti-patterns
  pok source add [--reliability NOTE] URL [dir]
                               fetch a research source and update ledger.yaml
  pok research check [dir]    verify research traceability and uncertainty
  pok report [--json] [dir]    summarize harness evidence
  pok goal "<text>"            create a goal contract
  pok goal check [goal]        reject unprovable or already-passing contracts
  pok goal approve --by NAME [goal]
                               human-lock a goal contract and snapshot
  pok next [goal]              print the next ready sub-task
  pok status [--json] [goal]   report harness-owned goal state
  pok handoff [goal] NOTE      append a resumable advisory handoff
  pok review [goal]            generate a harness-evidence review pack
  pok improve --report [goal]  cluster evidence patterns without editing
  pok note TEXT                record a manual intervention
  pok safe-run [goal]          check unattended-run isolation and budgets
  pok detect [dir]             alias for repository detection
  pok plan check [--progress-dir D] [dir]
                               check every plan in progress/plans: structure, approval, node states
  pok plan approve --by NAME FILE
                               record that NAME confirmed the plan's correctness and scope
  pok plan next FILE           list ready, running, waiting and blocked nodes; refresh waiting_on
  pok plan verify [--timeout T] [--confirmed TEXT] FILE NODE
                               run NODE's verification and record the evidence
  pok version                  print the version

Flags go before dir. dir defaults to the current directory.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return cli.ExitUsage
	}
	switch args[0] {
	case "check":
		if len(args) < 2 {
			fmt.Fprint(stderr, usage)
			return cli.ExitUsage
		}
		switch args[1] {
		case "knowledge":
			return checkKnowledge(args[2:], stdout, stderr)
		case "repo":
			return checkRepo(args[2:], stdout, stderr)
		case "diff":
			return checkDiff(args[2:], stdout, stderr)
		}
	case "scan":
		return scanCmd(args[1:], stdout, stderr)
	case "detect":
		return scanCmd(args[1:], stdout, stderr)
	case "goal":
		return goalCmd(args[1:], stdout, stderr)
	case "next":
		return nextCmd(args[1:], stdout, stderr)
	case "status":
		return goalStatusCmd(args[1:], stdout, stderr)
	case "handoff":
		return handoffCmd(args[1:], stdout, stderr)
	case "review":
		return reviewCmd(args[1:], stdout, stderr)
	case "improve":
		return improveCmd(args[1:], stdout, stderr)
	case "note":
		return noteCmd(args[1:], stdout, stderr)
	case "safe-run":
		return safeRunCmd(args[1:], stdout, stderr)
	case "adopt":
		return adoptCmd(args[1:], stdout, stderr)
	case "tasks":
		return tasks(args[1:], stdout, stderr)
	case "plan":
		return planCmd(args[1:], stdout, stderr)
	case "run":
		return runCmd(args[1:], stdout, stderr)
	case "guard":
		return guardCmd(args[1:], stdout, stderr)
	case "protect":
		return protectCmd(args[1:], stdout, stderr)
	case "done":
		return doneCmd(args[1:], stdout, stderr)
	case "doctor":
		return doctorCmd(args[1:], stdout, stderr)
	case "style":
		return styleCmd(args[1:], stdout, stderr)
	case "report":
		return reportCmd(args[1:], stdout, stderr)
	case "approve-tools":
		return approveToolsCmd(args[1:], stdout, stderr)
	case "catalog":
		adopt.CatalogText(stdout)
		return cli.ExitOK
	case "rule":
		return ruleCmd(args[1:], stdout, stderr)
	case "garden":
		return gardenCmd(args[1:], stdout, stderr)
	case "source":
		return sourceCmd(args[1:], stdout, stderr)
	case "research":
		return researchCmd(args[1:], stdout, stderr)
	case "version":
		fmt.Fprintln(stdout, version())
		return cli.ExitOK
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return cli.ExitOK
	}
	fmt.Fprintf(stderr, "pok: unknown command %q\n\n%s", strings.Join(args[:min(2, len(args))], " "), usage)
	return cli.ExitUsage
}

// parse parses flags and returns the single optional directory argument.
func parse(fs *flag.FlagSet, args []string, stderr io.Writer) (string, bool) {
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return "", false
	}
	switch fs.NArg() {
	case 0:
		return ".", true
	case 1:
		dir := fs.Arg(0)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			fmt.Fprintf(stderr, "pok: %s is not a directory\n", dir)
			return "", false
		}
		return dir, true
	}
	fmt.Fprintf(stderr, "pok: expected at most one directory, got %v (flags go before dir)\n", fs.Args())
	return "", false
}

func checkKnowledge(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok check knowledge", flag.ContinueOnError)
	kd := fs.String("knowledge-dir", knowledge.DefaultKnowledgeDir, "directory holding the feature and architecture graphs")
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	return cli.Report(stdout, "knowledge", knowledge.Check(knowledge.Options{Root: dir, KnowledgeDir: *kd, ProgressDir: *pd}))
}

func tasks(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "add", "start", "block", "done":
			return taskEdit(args[0], args[1:], stdout, stderr)
		case "archive":
			return tasksArchive(args[1:], stdout, stderr)
		}
	}
	fs := flag.NewFlagSet("pok tasks", flag.ContinueOnError)
	runProofs := fs.Bool("run", false, "run every task's verify command; exit 1 if a done task regressed")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-command timeout for --run")
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	f, findings := progress.Load(dir, *pd+"/"+progress.FileName)
	arch, af := progress.LoadArchive(dir, *pd)
	if findings = append(findings, af...); len(findings) > 0 {
		return cli.Report(stdout, "tasks", findings)
	}
	if !*runProofs {
		progress.Summary(stdout, f)
		if n := len(arch.Tasks); n > 0 {
			fmt.Fprintf(stdout, "%d archived in %s\n", n, arch.Path())
		}
		return cli.ExitOK
	}
	// Archived proofs still run: they guard against regressions.
	all := &progress.File{Tasks: append(append([]progress.Task{}, arch.Tasks...), f.Tasks...)}
	return progress.ReportRun(stdout, progress.Run(dir, all, *timeout))
}

func guardCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "pok guard: use install or check")
		return cli.ExitUsage
	}
	sub, rest := args[0], args[1:]
	fs := flag.NewFlagSet("pok guard "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.String("hook", "", "lifecycle label: pre-commit or pre-push")
	if err := fs.Parse(rest); err != nil {
		return cli.ExitUsage
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	} else if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pok guard: expected at most one directory")
		return cli.ExitUsage
	}
	switch sub {
	case "install":
		hooks, err := harness.GuardInstall(root)
		if err != nil {
			fmt.Fprintf(stderr, "pok guard install: %v\n", err)
			return cli.ExitFail
		}
		for _, hook := range hooks {
			fmt.Fprintf(stdout, "installed  %s\n", hook)
		}
		if len(hooks) == 0 {
			fmt.Fprintln(stdout, "guard: hooks already installed")
		}
		fmt.Fprintln(stdout, "guard: install complete")
		return cli.ExitOK
	case "check":
		out, code := harness.GuardCheck(root)
		fmt.Fprint(stdout, out)
		if code == 0 {
			return cli.ExitOK
		}
		return cli.ExitFail
	default:
		fmt.Fprintln(stderr, "pok guard: use install or check")
		return cli.ExitUsage
	}
}

func goalCmd(args []string, stdout, stderr io.Writer) int {
	root := "."
	if len(args) == 0 {
		fmt.Fprintln(stderr, "pok goal: expected text, check or approve")
		return cli.ExitUsage
	}
	if args[0] == "check" {
		id := ""
		if len(args) > 1 {
			id = args[1]
		}
		dir, err := harness.GoalResolve(root, id)
		if err != nil {
			fmt.Fprintf(stderr, "pok goal check: %v\n", err)
			return cli.ExitFail
		}
		findings, err := harness.GoalCheck(root, dir)
		if err != nil {
			fmt.Fprintf(stderr, "pok goal check: %v\n", err)
			return cli.ExitFail
		}
		if len(findings) > 0 {
			for _, f := range findings {
				fmt.Fprintf(stdout, "%s: %s\n", filepath.Join(dir, "goal.yaml"), f)
			}
			fmt.Fprintf(stdout, "goal check: %d problems\n", len(findings))
			return cli.ExitFail
		}
		fmt.Fprintln(stdout, "goal check: ok")
		return cli.ExitOK
	}
	if args[0] == "approve" {
		fs := flag.NewFlagSet("pok goal approve", flag.ContinueOnError)
		fs.SetOutput(stderr)
		by := fs.String("by", "", "human approver name")
		if err := fs.Parse(args[1:]); err != nil {
			return cli.ExitUsage
		}
		id := ""
		if fs.NArg() == 1 {
			id = fs.Arg(0)
		} else if fs.NArg() > 1 {
			fmt.Fprintln(stderr, "pok goal approve: expected at most one goal id")
			return cli.ExitUsage
		}
		dir, err := harness.GoalResolve(root, id)
		if err != nil {
			fmt.Fprintf(stderr, "pok goal approve: %v\n", err)
			return cli.ExitFail
		}
		hash, err := harness.GoalApprove(root, dir, *by)
		if err != nil {
			fmt.Fprintf(stderr, "pok goal approve: %v\n", err)
			return cli.ExitFail
		}
		fmt.Fprintf(stdout, "goal approved: %s\n", hash)
		return cli.ExitOK
	}
	id, err := harness.GoalCreate(root, strings.Join(args, " "))
	if err != nil {
		fmt.Fprintf(stderr, "pok goal: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintf(stdout, "goal created: %s\n", id)
	return cli.ExitOK
}

func nextCmd(args []string, stdout, stderr io.Writer) int {
	id := ""
	if len(args) == 1 {
		id = args[0]
	} else if len(args) > 1 {
		fmt.Fprintln(stderr, "pok next: expected at most one goal id")
		return cli.ExitUsage
	}
	dir, err := harness.GoalResolve(".", id)
	if err != nil {
		fmt.Fprintln(stdout, "goal complete")
		return cli.ExitOK
	}
	out, err := harness.GoalNext(".", dir)
	if err != nil {
		fmt.Fprintf(stdout, "blocked: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, out)
	if strings.HasPrefix(out, "blocked") {
		return cli.ExitFail
	}
	return cli.ExitOK
}

func goalStatusCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print structured goal status")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	id := ""
	if fs.NArg() == 1 {
		id = fs.Arg(0)
	} else if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pok status: expected at most one goal id")
		return cli.ExitUsage
	}
	dir, err := harness.GoalResolve(".", id)
	if err != nil {
		fmt.Fprintf(stdout, "goal: none\n")
		return cli.ExitFail
	}
	status, err := harness.GoalStatus(".", dir)
	if err != nil {
		fmt.Fprintf(stderr, "pok status: %v\n", err)
		return cli.ExitFail
	}
	if *asJSON {
		raw, _ := json.MarshalIndent(status, "", "  ")
		fmt.Fprintln(stdout, string(raw))
		return cli.ExitOK
	}
	tasks, _ := status["tasks"].([]map[string]any)
	fmt.Fprintf(stdout, "goal: %s\n", status["goal"])
	fmt.Fprintf(stdout, "state: %v\n", status["state"])
	for _, t := range tasks {
		fmt.Fprintf(stdout, "%s: state=%v attempts=%v evidence=%v\n", t["id"], t["state"], t["attempts"], t["evidence"])
	}
	return cli.ExitOK
}

func handoffCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "pok handoff: expected a note")
		return cli.ExitUsage
	}
	id, note := "", strings.Join(args, " ")
	if len(args) > 1 {
		if _, err := os.Stat(filepath.Join(harness.GoalDir, args[0])); err == nil {
			id, note = args[0], strings.Join(args[1:], " ")
		}
	}
	dir, err := harness.GoalResolve(".", id)
	if err != nil {
		fmt.Fprintf(stderr, "pok handoff: %v\n", err)
		return cli.ExitFail
	}
	if err := harness.GoalHandoff(".", dir, note); err != nil {
		fmt.Fprintf(stderr, "pok handoff: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, "handoff: recorded")
	return cli.ExitOK
}

func reviewCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, "pok review: expected at most one goal id")
		return cli.ExitUsage
	}
	id := ""
	if len(args) == 1 {
		id = args[0]
	}
	dir, err := harness.GoalResolve(".", id)
	if err != nil {
		fmt.Fprintf(stderr, "pok review: %v\n", err)
		return cli.ExitFail
	}
	out, err := harness.GoalReview(".", dir)
	if err != nil {
		fmt.Fprintf(stderr, "pok review: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, out)
	return cli.ExitOK
}

func improveCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok improve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	report := fs.Bool("report", false, "print evidence-based improvement suggestions")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	if !*report {
		fmt.Fprintln(stderr, "pok improve: use --report")
		return cli.ExitUsage
	}
	id := ""
	if fs.NArg() == 1 {
		id = fs.Arg(0)
	} else if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pok improve: expected at most one goal id")
		return cli.ExitUsage
	}
	dir, err := harness.GoalResolve(".", id)
	if err != nil {
		fmt.Fprintf(stderr, "pok improve: %v\n", err)
		return cli.ExitFail
	}
	suggestions, err := harness.GoalImprove(".", dir)
	if err != nil {
		fmt.Fprintf(stderr, "pok improve: %v\n", err)
		return cli.ExitFail
	}
	for _, s := range suggestions {
		fmt.Fprintf(stdout, "- %s\n", s)
	}
	return cli.ExitOK
}

func noteCmd(args []string, stdout, stderr io.Writer) int {
	text := strings.Join(args, " ")
	if strings.TrimSpace(text) == "" {
		fmt.Fprintln(stderr, "pok note: expected intervention text")
		return cli.ExitUsage
	}
	dir, err := harness.GoalResolve(".", "")
	if err != nil {
		fmt.Fprintf(stderr, "pok note: %v\n", err)
		return cli.ExitFail
	}
	if err := harness.GoalNote(".", dir, text); err != nil {
		fmt.Fprintf(stderr, "pok note: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, "manual intervention: recorded")
	return cli.ExitOK
}

func safeRunCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(stderr, "pok safe-run: expected at most one goal id")
		return cli.ExitUsage
	}
	id := ""
	if len(args) == 1 {
		id = args[0]
	}
	dir, err := harness.GoalResolve(".", id)
	if err != nil {
		fmt.Fprintf(stderr, "pok safe-run: %v\n", err)
		return cli.ExitFail
	}
	out, err := harness.GoalSafeRun(".", dir)
	if err != nil {
		fmt.Fprintf(stderr, "pok safe-run: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, out)
	if strings.HasPrefix(out, "REFUSE") {
		return cli.ExitFail
	}
	return cli.ExitOK
}

func styleCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprintln(stderr, "pok style: use `pok style check [paths]`")
		return cli.ExitUsage
	}
	fs := flag.NewFlagSet("pok style check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	changed := fs.Bool("changed", false, "check documentation changed from the base")
	base := fs.String("base", "HEAD", "git base for --changed")
	if err := fs.Parse(args[1:]); err != nil {
		return cli.ExitUsage
	}
	root := "."
	paths := []string{"."}
	if fs.NArg() == 0 {
		paths = []string{"."}
	} else {
		paths = fs.Args()
	}
	if *changed {
		cmd := exec.Command("git", "-C", root, "diff", "--name-only", *base)
		raw, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Fprintf(stderr, "pok style check: %v\n", strings.TrimSpace(string(raw)))
			return cli.ExitFail
		}
		paths = []string{}
		for _, p := range strings.Fields(string(raw)) {
			if ext := strings.ToLower(filepath.Ext(p)); ext == ".md" || ext == ".html" || ext == ".htm" {
				paths = append(paths, p)
			}
		}
		cmd = exec.Command("git", "-C", root, "ls-files", "--others", "--exclude-standard")
		raw, err = cmd.CombinedOutput()
		if err == nil {
			for _, p := range strings.Fields(string(raw)) {
				if ext := strings.ToLower(filepath.Ext(p)); ext == ".md" || ext == ".html" || ext == ".htm" {
					paths = append(paths, p)
				}
			}
		}
		if len(paths) == 0 {
			fmt.Fprintln(stdout, "style: ok")
			return cli.ExitOK
		}
	}
	findings, err := docrules.CheckStyle(root, paths)
	if err != nil {
		fmt.Fprintf(stderr, "pok style check: %v\n", err)
		return cli.ExitFail
	}
	hasFail := false
	for _, f := range findings {
		fmt.Fprintln(stdout, f.String())
		if strings.Contains(f.Problem, "[FAIL]") {
			hasFail = true
		}
	}
	if len(findings) == 0 {
		fmt.Fprintln(stdout, "style: ok")
		return cli.ExitOK
	}
	fmt.Fprintf(stdout, "style: %d findings\n", len(findings))
	if hasFail {
		return cli.ExitFail
	}
	return cli.ExitOK
}

func protectCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok protect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	update := fs.Bool("update", false, "human-only explicit update of the protection manifest")
	reason := fs.String("reason", "", "human reason for a protection update")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	} else if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pok protect: expected at most one directory")
		return cli.ExitUsage
	}
	if *update {
		if strings.TrimSpace(*reason) == "" {
			fmt.Fprintln(stderr, "pok protect --update: a human --reason is required")
			return cli.ExitFail
		}
		paths, err := harness.ProtectUpdate(root, *reason)
		if err != nil {
			fmt.Fprintf(stderr, "pok protect --update: %v\n", err)
			return cli.ExitFail
		}
		if _, err := os.Stat(filepath.Join(root, "style", "ste.yaml")); err == nil {
			if err := docrules.UpdateStyleBaseline(root); err != nil {
				fmt.Fprintf(stderr, "pok protect --update: style baseline: %v\n", err)
				return cli.ExitFail
			}
		}
		fmt.Fprintf(stdout, "protection manifest updated: %s\n", strings.Join(paths, ", "))
		return cli.ExitOK
	}
	changed, err := harness.ProtectCheck(root)
	if err != nil {
		fmt.Fprintf(stdout, "protect: FAIL: %v\n", err)
		return cli.ExitFail
	}
	if len(changed) > 0 {
		fmt.Fprintf(stdout, "protect: FAIL: %s\nhint: restore the protected files\n", strings.Join(changed, ", "))
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, "protect: PASS")
	return cli.ExitOK
}

func doneCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok done", flag.ContinueOnError)
	fs.SetOutput(stderr)
	timeout := fs.Duration("timeout", 10*time.Minute, "gate and proof timeout")
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	goalDone := fs.Bool("goal", false, "run all sub-task proofs and the goal-level gate")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	if *goalDone {
		id := ""
		if fs.NArg() == 1 {
			id = fs.Arg(0)
		} else if fs.NArg() > 1 {
			fmt.Fprintln(stderr, "pok done --goal: expected at most one goal id")
			return cli.ExitUsage
		}
		dir, err := harness.GoalResolve(".", id)
		if err != nil {
			fmt.Fprintf(stderr, "pok done --goal: %v\n", err)
			return cli.ExitFail
		}
		ok, out, err := harness.GoalDone(".", dir, *timeout)
		if err != nil {
			fmt.Fprintf(stderr, "pok done --goal: %v\n", err)
			return cli.ExitFail
		}
		if !ok {
			fmt.Fprintf(stdout, "goal: NOT VERIFIED\n%s\n", harness.Tail(out, 20))
			return cli.ExitFail
		}
		fmt.Fprintln(stdout, "goal: VERIFIED")
		return cli.ExitOK
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "pok done: expected one task id")
		return cli.ExitUsage
	}
	root := "."
	id := fs.Arg(0)
	ok, out, goalErr := harness.GoalDoneTaskByID(root, id, *timeout)
	if goalErr == nil {
		if ok {
			fmt.Fprintf(stdout, "done: PASS  %s\n", id)
			return cli.ExitOK
		}
		fmt.Fprintf(stdout, "done: FAIL  %s\n%s\n", id, harness.Tail(out, 20))
		return cli.ExitFail
	}
	f, findings := progress.Load(root, *pd+"/"+progress.FileName)
	if len(findings) > 0 {
		return cli.Report(stdout, "done", findings)
	}
	t := f.Task(id)
	if t == nil {
		return cli.Report(stdout, "done", []cli.Finding{{File: *pd + "/" + progress.FileName,
			Problem: "no task " + id, Fix: "run `pok tasks` to see task ids"}})
	}
	if len(t.Acceptance) == 0 || strings.TrimSpace(t.Verify) == "" {
		return cli.Report(stdout, "done", []cli.Finding{{File: *pd + "/" + progress.FileName,
			Problem: "task contract is incomplete", Fix: "fix acceptance and verify before work starts"}})
	}
	hash, err := progress.ContractHash(*t)
	if err != nil {
		fmt.Fprintf(stderr, "pok done: %v\n", err)
		return cli.ExitFail
	}
	if t.ContractHash == "" || t.ContractAt == "" {
		return cli.Report(stdout, "done", []cli.Finding{{File: *pd + "/" + progress.FileName,
			Problem: "task contract was not recorded before work", Fix: "recreate the task and start from a fixed contract"}})
	}
	if hash != t.ContractHash {
		return cli.Report(stdout, "done", []cli.Finding{{File: *pd + "/" + progress.FileName,
			Problem: "task contract changed after work began", Fix: "reopen the task and create a new fixed contract"}})
	}
	changed, err := harness.ProtectCheck(root)
	if err != nil {
		fmt.Fprintf(stdout, "done: FAIL: %v\n", err)
		return cli.ExitFail
	}
	if len(changed) > 0 {
		fmt.Fprintf(stdout, "done: FAIL: protected files changed: %s\nhint: restore them or run `pok protect --update` with human approval\n", strings.Join(changed, ", "))
		return cli.ExitFail
	}
	originalStatuses := map[string]string{}
	for i := range f.Tasks {
		originalStatuses[f.Tasks[i].ID] = f.Tasks[i].Status
		if f.Tasks[i].Status == progress.Done {
			f.Tasks[i].Status = progress.InProgress
		}
	}
	t.Status = progress.InProgress
	if err := f.Save(root); err != nil {
		fmt.Fprintf(stderr, "pok done: cannot prepare in-progress state: %v\n", err)
		return cli.ExitFail
	}
	gateOut, gateErr := progress.Exec(root, "./verify", *timeout)
	if gateErr != nil {
		fmt.Fprintf(stdout, "done: FAIL: full gate\n%s\n", harness.Tail(gateOut, 20))
		fmt.Fprintln(stdout, "hint: fix the shortest failing check, then run `pok done "+id+"`")
	}
	proofOut, proofErr := progress.Exec(root, t.Verify, *timeout)
	proofCode := 0
	if proofErr != nil {
		proofCode = 1
	}
	stateDir, err := harness.StateDir(root, id)
	if err != nil {
		fmt.Fprintf(stderr, "pok done: %v\n", err)
		return cli.ExitFail
	}
	if gateErr != nil || proofErr != nil {
		for i := range f.Tasks {
			f.Tasks[i].Status = originalStatuses[f.Tasks[i].ID]
		}
		_ = f.Save(root)
		_ = harness.Append(stateDir, harness.Entry{Type: "done", Task: id, Status: "failed",
			Command: t.Verify, ExitCode: &proofCode, Output: harness.Tail(proofOut, 20)})
		if proofErr != nil {
			fmt.Fprintf(stdout, "done: FAIL: proof\n%s\nhint: fix the work and rerun `pok done %s`\n", harness.Tail(proofOut, 20), id)
		}
		return cli.ExitFail
	}
	code := 0
	_ = harness.Append(stateDir, harness.Entry{Type: "done", Task: id, Status: "done",
		Command: t.Verify, ExitCode: &code, Output: harness.Tail(gateOut, 5)})
	latest, err := harness.LatestHash(stateDir + "/evidence.jsonl")
	if err != nil {
		fmt.Fprintf(stderr, "pok done: evidence hash: %v\n", err)
		return cli.ExitFail
	}
	t.Status = progress.Done
	t.EvidenceHash = latest
	for i := range f.Tasks {
		if f.Tasks[i].ID != id && originalStatuses[f.Tasks[i].ID] == progress.Done {
			f.Tasks[i].Status = progress.Done
		}
	}
	if err := f.Save(root); err != nil {
		fmt.Fprintf(stderr, "pok done: evidence exists but tasks save failed: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintf(stdout, "done: PASS  %s\nevidence: %s\n", id, latest)
	return cli.ExitOK
}

func doctorCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok doctor", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	} else if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pok doctor: expected at most one directory")
		return cli.ExitUsage
	}
	results, err := harness.Doctor(root)
	if err != nil {
		fmt.Fprintf(stderr, "pok doctor: %v\n", err)
		return cli.ExitFail
	}
	failed := false
	for _, r := range results {
		fmt.Fprintf(stdout, "%-28s %-8s %s\n", r.Control, r.Status, r.Detail)
		if r.Status == "FAIL" {
			failed = true
		}
	}
	if failed {
		fmt.Fprintln(stdout, "doctor: FAIL")
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, "doctor: PASS")
	return cli.ExitOK
}

func reportCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok report", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print a JSON summary")
	ci := fs.Bool("ci", false, "print the latest evidence hash for CI")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	root := "."
	if fs.NArg() == 1 {
		root = fs.Arg(0)
	} else if fs.NArg() > 1 {
		fmt.Fprintln(stderr, "pok report: expected at most one directory")
		return cli.ExitUsage
	}
	report, err := harness.ReportRoot(root)
	if err != nil {
		fmt.Fprintf(stderr, "pok report: %v\n", err)
		return cli.ExitFail
	}
	if *ci {
		fmt.Fprintln(stdout, report.LatestHash)
		return cli.ExitOK
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return cli.ExitFail
		}
		return cli.ExitOK
	}
	fmt.Fprintf(stdout, "runs=%d verified=%d failed=%d attempts=%d elapsed_ms=%d latest=%s\n",
		report.Runs, report.Verified, report.Failed, report.Attempts, report.ElapsedMS, report.LatestHash)
	return cli.ExitOK
}

func approveToolsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok approve-tools", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var tools list
	fs.Var(&tools, "tool", "approved stage=tool entry (repeat)")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	findings, err := adopt.WriteApproval(dir, tools)
	if err != nil {
		fmt.Fprintf(stderr, "pok approve-tools: %v\n", err)
		return cli.ExitFail
	}
	if len(findings) > 0 {
		return cli.Report(stdout, "approve-tools", findings)
	}
	fmt.Fprintf(stdout, "approved: %s\n", strings.Join(tools, ", "))
	return cli.ExitOK
}

func ruleCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "pok rule: use add or check")
		return cli.ExitUsage
	}
	switch args[0] {
	case "check":
		fs := flag.NewFlagSet("pok rule check", flag.ContinueOnError)
		dir, ok := parse(fs, args[1:], stderr)
		if !ok {
			return cli.ExitUsage
		}
		return cli.Report(stdout, "rules", rules.Check(dir))
	case "add":
		fs := flag.NewFlagSet("pok rule add", flag.ContinueOnError)
		fs.SetOutput(stderr)
		pattern := fs.String("pattern", "", "banned pattern")
		bypass := fs.String("bypass", "", "known safe alternate-path sample")
		if err := fs.Parse(args[1:]); err != nil {
			return cli.ExitUsage
		}
		if fs.NArg() != 1 {
			fmt.Fprintln(stderr, "pok rule add: expected one rule id")
			return cli.ExitUsage
		}
		findings, err := rules.Add(".", fs.Arg(0), *pattern, *bypass)
		if err != nil {
			fmt.Fprintf(stderr, "pok rule add: %v\n", err)
			return cli.ExitFail
		}
		if len(findings) > 0 {
			return cli.Report(stdout, "rules", findings)
		}
		fmt.Fprintf(stdout, "rule: added %s with violation and bypass tests\n", fs.Arg(0))
		return cli.ExitOK
	default:
		fmt.Fprintf(stderr, "pok: unknown command \"rule %s\"\n", args[0])
		return cli.ExitUsage
	}
}

func gardenCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok garden", flag.ContinueOnError)
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	findings := rules.Garden(dir)
	if len(findings) == 0 {
		fmt.Fprintln(stdout, "garden: no copyable anti-patterns found")
		return cli.ExitOK
	}
	for _, f := range findings {
		fmt.Fprintf(stdout, "%s:%d: %s -> %s\n", f.File, f.Line, f.Problem, f.Fix)
	}
	fmt.Fprintf(stdout, "garden: %d cleanup items\n", len(findings))
	return cli.ExitOK
}

func sourceCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "add" {
		fmt.Fprintln(stderr, "pok source: use add")
		return cli.ExitUsage
	}
	fs := flag.NewFlagSet("pok source add", flag.ContinueOnError)
	fs.SetOutput(stderr)
	reliability := fs.String("reliability", "unassessed", "short reliability note")
	if err := fs.Parse(args[1:]); err != nil {
		return cli.ExitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "pok source add: expected one URL")
		return cli.ExitUsage
	}
	findings, err := research.AddSource(".", fs.Arg(0), *reliability)
	if err != nil {
		fmt.Fprintf(stderr, "pok source add: %v\n", err)
		return cli.ExitFail
	}
	if len(findings) > 0 {
		return cli.Report(stdout, "source", findings)
	}
	fmt.Fprintln(stdout, "source: snapshot saved and ledger updated")
	return cli.ExitOK
}

func researchCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "check" {
		fmt.Fprintln(stderr, "pok research: use check")
		return cli.ExitUsage
	}
	fs := flag.NewFlagSet("pok research check", flag.ContinueOnError)
	dir, ok := parse(fs, args[1:], stderr)
	if !ok {
		return cli.ExitUsage
	}
	return cli.Report(stdout, "research", research.Check(dir))
}

// runCmd creates or reads a fixed task contract and launches the configured
// agent adapter. pok owns retries, the final gate and the evidence log.
func runCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var acceptance list
	fs.Var(&acceptance, "acceptance", "observable acceptance criterion (repeat)")
	verify := fs.String("verify", "", "task proof command")
	var protected list
	fs.Var(&protected, "protected", "additional protected path or glob (repeat)")
	approvedBy := fs.String("contract-approved-by", "", "human who approved the fixed contract")
	attempts := fs.Int("attempts", 3, "maximum agent attempts")
	timeout := fs.Duration("timeout", 10*time.Minute, "per-attempt and proof timeout")
	timeLimit := fs.Duration("time-limit", 30*time.Minute, "whole-run time budget")
	costLimit := fs.Float64("cost-limit", 0, "whole-run cost budget; 0 disables")
	resume := fs.Bool("resume", false, "resume this task from its harness state")
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "pok run: expected one task goal or task id")
		return cli.ExitUsage
	}
	root := "."
	taskArg := fs.Arg(0)
	f, findings := progress.Load(root, *pd+"/"+progress.FileName)
	if len(findings) > 0 {
		return cli.Report(stdout, "run", findings)
	}
	t := f.Task(taskArg)
	if t == nil {
		if len(acceptance) == 0 || strings.TrimSpace(*verify) == "" {
			fmt.Fprintln(stderr, "pok run: new tasks require --acceptance and --verify")
			return cli.ExitUsage
		}
		findings = f.Add(taskArg, taskArg, acceptance, *verify)
		if len(findings) > 0 {
			return cli.Report(stdout, "run", findings)
		}
		t = f.Task(taskArg)
		t.Protected = append([]string(nil), protected...)
		t.ApprovedBy = *approvedBy
		if err := f.Save(root); err != nil {
			fmt.Fprintf(stderr, "pok run: %v\n", err)
			return cli.ExitFail
		}
	}
	if len(t.Protected) > 0 && strings.TrimSpace(t.ApprovedBy) == "" {
		return cli.Report(stdout, "run", []cli.Finding{{File: *pd + "/" + progress.FileName,
			Problem: "task contract protects paths but has no human approval",
			Fix:     "ask the human to approve the contract and set contract_approved_by"}})
	}
	if len(t.Acceptance) == 0 {
		return cli.Report(stdout, "run", []cli.Finding{{File: *pd + "/" + progress.FileName,
			Problem: "task " + t.ID + " has no acceptance criteria",
			Fix:     "run `pok tasks add --acceptance` or add acceptance: to the contract"}})
	}
	if strings.TrimSpace(t.Verify) == "" {
		t.Verify = "./verify"
	}

	state, err := harness.Run(harness.Options{
		Root: root, Task: t.ID, Goal: t.Goal, Acceptance: t.Acceptance, Verify: t.Verify,
		Protected: t.Protected, ApprovedBy: t.ApprovedBy, Attempts: *attempts,
		AttemptTimeout: *timeout, TimeLimit: *timeLimit, CostLimit: *costLimit,
		Resume: *resume, ProgressDir: *pd,
	})
	if err != nil {
		fmt.Fprintf(stderr, "pok run: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintln(stdout, harness.Summary(state))
	switch state.Status {
	case "verified":
		return cli.ExitOK
	case "budget-exhausted", "escalated", "unverified":
		return cli.ExitFail
	default:
		return cli.ExitFail
	}
}

// tasksArchive serves the continuity workflow: at the end of a session,
// done tasks and their completed plans move to the archive, so the active
// list holds only open work.
func tasksArchive(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok tasks archive", flag.ContinueOnError)
	fs.SetOutput(stderr)
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		fmt.Fprintln(stderr, "pok tasks archive: takes no arguments; run it from the project root")
		return cli.ExitUsage
	}
	ids, findings := plan.Archive(".", *pd)
	if len(findings) > 0 {
		return cli.Report(stdout, "archive", findings)
	}
	for _, id := range ids {
		fmt.Fprintf(stdout, "archived  %s\n", id)
	}
	fmt.Fprintf(stdout, "archive: %d tasks moved to %s\n", len(ids), *pd+"/"+progress.ArchiveDir)
	return cli.ExitOK
}

func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return "pok " + bi.Main.Version
	}
	return "pok (devel)"
}

func scanCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok scan", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON instead of text")
	kd := fs.String("knowledge-dir", knowledge.DefaultKnowledgeDir, "directory holding the feature and architecture graphs")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	r, err := scan.ScanWith(dir, *kd)
	if err != nil {
		fmt.Fprintf(stderr, "pok scan: %v\n", err)
		return cli.ExitUsage
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(r); err != nil {
			fmt.Fprintf(stderr, "pok scan: %v\n", err)
			return cli.ExitUsage
		}
		return cli.ExitOK
	}
	scan.WriteText(stdout, r)
	return cli.ExitOK
}

func adoptCmd(args []string, stdout, stderr io.Writer) int {
	researchTemplate := len(args) > 0 && args[0] == "research"
	if researchTemplate {
		args = args[1:]
	}
	update := len(args) > 0 && args[0] == "update"
	if update {
		args = args[1:]
	}
	fs := flag.NewFlagSet("pok adopt", flag.ContinueOnError)
	dry := fs.Bool("dry-run", false, "report what would change without writing")
	var force *bool
	if update {
		force = fs.Bool("force", false, "take the template's version of every conflicting file")
	}
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	templateFS := agenthome.EngineeringTemplate()
	if researchTemplate {
		templateFS = agenthome.ResearchTemplate()
	}
	o := adopt.Options{Template: templateFS, Skills: agenthome.Skills(), Workflows: agenthome.Workflows(), Target: dir, DryRun: *dry}
	if update {
		o.Force = *force
		acts, err := adopt.Update(o)
		if err != nil {
			fmt.Fprintf(stderr, "pok adopt update: %v\n", err)
			return cli.ExitFail
		}
		adopt.ReportUpdate(stdout, o, acts)
		if adopt.Conflicts(acts) > 0 {
			return cli.ExitFail
		}
		return cli.ExitOK
	}
	acts, err := adopt.Adopt(o)
	if err != nil {
		fmt.Fprintf(stderr, "pok adopt: %v\n", err)
		return cli.ExitFail
	}
	adopt.Report(stdout, o, acts)
	return cli.ExitOK
}

func checkRepo(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok check repo", flag.ContinueOnError)
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	return cli.Report(stdout, "repo", repocheck.Check(dir))
}

// planCmd serves the task-execution workflow: check and approve a plan,
// then find the next nodes and record each node's evidence.
func planCmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return cli.ExitUsage
	}
	sub, args := args[0], args[1:]
	fs := flag.NewFlagSet("pok plan "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	switch sub {
	case "check":
		pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding plans/")
		dir, ok := parse(fs, args, stderr)
		if !ok {
			return cli.ExitUsage
		}
		f, _ := progress.Load(dir, *pd+"/"+progress.FileName)
		var tasks map[string]string
		if f != nil {
			tasks = map[string]string{}
			for _, t := range f.Tasks {
				tasks[t.ID] = t.Status
			}
		}
		code := cli.Report(stdout, "plans", plan.CheckDir(dir, *pd, tasks))
		if code == cli.ExitOK {
			fmt.Fprintln(stdout, "pok checks completeness, executability and verifiability only: the human confirms correctness and scope")
		}
		return code
	case "approve", "next", "verify":
	default:
		fmt.Fprintf(stderr, "pok: unknown command \"plan %s\"\n\n%s", sub, usage)
		return cli.ExitUsage
	}
	by := fs.String("by", "", "approve: the human who confirmed correctness and scope")
	confirmed := fs.String("confirmed", "", "verify: what the human confirmed, for a `human review:` node")
	timeout := fs.Duration("timeout", 10*time.Minute, "verify: timeout for the command")
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	want := map[string]int{"approve": 1, "next": 1, "verify": 2}[sub]
	if fs.NArg() != want {
		fmt.Fprintf(stderr, "pok plan %s: expected %d argument(s), got %v (flags go first)\n", sub, want, fs.Args())
		return cli.ExitUsage
	}
	p, findings := plan.Load(".", fs.Arg(0))
	if len(findings) > 0 {
		return cli.Report(stdout, "plan", findings)
	}
	switch sub {
	case "approve":
		if findings = plan.Approve(p, *by); len(findings) > 0 {
			return cli.Report(stdout, "plan", findings)
		}
		fmt.Fprintf(stdout, "plan %s approved by %s (%s)\n", p.Task, p.Approval.By, p.Approval.Hash)
	case "next":
		if findings = plan.Next(stdout, ".", p); len(findings) > 0 {
			return cli.Report(stdout, "plan", findings)
		}
	case "verify":
		id := fs.Arg(1)
		passed, output, findings := plan.Verify(".", p, id, *confirmed, *timeout)
		if len(findings) > 0 {
			return cli.Report(stdout, "plan", findings)
		}
		if err := p.Save("."); err != nil {
			fmt.Fprintf(stderr, "pok: %v\n", err)
			return cli.ExitFail
		}
		if !passed {
			fmt.Fprintf(stdout, "FAIL  %s (exit %d)\n%s\n", id, *p.Node(id).Evidence.Exit, plan.Tail(output, 10))
			fmt.Fprintln(stdout, "fix it and verify again; if you cannot, set status: blocked with notes, then run `pok plan next`")
			return cli.ExitFail
		}
		fmt.Fprintf(stdout, "PASS  %s → completed\n", id)
		return cli.ExitOK
	}
	if err := p.Save("."); err != nil {
		fmt.Fprintf(stderr, "pok: %v\n", err)
		return cli.ExitFail
	}
	return cli.ExitOK
}

// list collects repeated flag values, such as --acceptance.
type list []string

func (l *list) String() string     { return strings.Join(*l, "; ") }
func (l *list) Set(v string) error { *l = append(*l, v); return nil }

// taskEdit serves the task-execution workflow: an agent adds what it finds
// to do, starts a task once its plan exists, blocks it with a reason, and
// marks it done only when the proof passes. Paths are relative to the
// working directory, which is the project root.
func taskEdit(sub string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok tasks "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	var acceptance list
	var protected list
	verify := new(string)
	approvedBy := new(string)
	planRequired := fs.String("plan", "", "plan requirement: none or required")
	timeout := new(time.Duration)
	switch sub {
	case "add":
		fs.Var(&acceptance, "acceptance", "an observable condition that means done (repeat for more)")
		fs.Var(&protected, "protected", "additional protected path or glob (repeat)")
		verify = fs.String("verify", "", "the command that proves the task, run from the project root")
		approvedBy = fs.String("contract-approved-by", "", "human who approved the fixed contract")
	case "done":
		timeout = fs.Duration("timeout", 10*time.Minute, "timeout for the proof")
	}
	if err := fs.Parse(args); err != nil {
		return cli.ExitUsage
	}
	want := map[string]int{"add": 2, "start": 1, "block": 2, "done": 1}[sub]
	if fs.NArg() != want {
		fmt.Fprintf(stderr, "pok tasks %s: expected %d argument(s), got %v (flags go first)\n", sub, want, fs.Args())
		return cli.ExitUsage
	}
	f, findings := progress.Load(".", *pd+"/"+progress.FileName)
	if len(findings) > 0 {
		return cli.Report(stdout, "tasks", findings)
	}
	id := fs.Arg(0)
	planPath := *pd + "/" + plan.Dir + "/" + id + ".yaml"
	var output string
	switch sub {
	case "add":
		if arch, af := progress.LoadArchive(".", *pd); len(af) > 0 {
			return cli.Report(stdout, "tasks", af)
		} else if arch.Task(id) != nil {
			return cli.Report(stdout, "tasks", []cli.Finding{{File: arch.Path(), Problem: "task " + id + " is archived",
				Fix: "choose another id; never reuse one"}})
		}
		findings = f.Add(id, fs.Arg(1), acceptance, *verify)
		if len(findings) == 0 {
			t := f.Task(id)
			t.Protected = append([]string(nil), protected...)
			t.ApprovedBy = *approvedBy
			t.Plan = *planRequired
			if h, err := progress.ContractHash(*t); err == nil {
				t.ContractHash = h
				t.ContractAt = time.Now().UTC().Format(time.RFC3339Nano)
			}
		}
	case "start":
		_, err := os.Stat(planPath)
		findings = f.Start(id, err == nil, planPath, progress.Head("."))
	case "block":
		findings = f.Block(id, fs.Arg(1))
	case "done":
		var open []string
		if t := f.Task(id); t != nil && t.Plan == "required" {
			if _, err := os.Stat(planPath); err != nil {
				return cli.Report(stdout, "tasks", []cli.Finding{{File: planPath,
					Problem: "required plan is missing", Fix: "create progress/<plan>.yaml and ask the human to approve it"}})
			}
		}
		if p, pf := plan.Load(".", planPath); p != nil {
			if t := f.Task(id); t != nil && t.Plan == "required" {
				if p.Approval == nil {
					return cli.Report(stdout, "tasks", []cli.Finding{{File: planPath,
						Problem: "required plan is not approved", Fix: "ask the human to run `pok plan approve --by <name>`"}})
				}
				if fs := plan.Check(p); len(fs) > 0 {
					return cli.Report(stdout, "tasks", fs)
				}
			}
			for _, n := range p.Nodes {
				if n.Status != plan.Completed {
					open = append(open, n.ID)
				}
			}
			if t := f.Task(id); t != nil {
				if sf := scope(*pd, p, t.Base); len(sf) > 0 {
					return cli.Report(stdout, "tasks", sf)
				}
			}
		} else if _, err := os.Stat(planPath); err == nil {
			return cli.Report(stdout, "tasks", pf)
		}
		output, findings = f.Finish(".", id, open, *timeout)
	}
	if len(findings) > 0 {
		if output != "" {
			fmt.Fprintln(stdout, plan.Tail(output, 10))
		}
		return cli.Report(stdout, "tasks", findings)
	}
	if err := f.Save("."); err != nil {
		fmt.Fprintf(stderr, "pok: %v\n", err)
		return cli.ExitFail
	}
	fmt.Fprintf(stdout, "%s: %s\n", id, f.Task(id).Status)
	return cli.ExitOK
}

// scope checks the work of a task against its plan, from the commit the
// task started at: every changed file matches touches, and a plan
// without approval may change no protected file and weaken no check.
// Files under the progress directory belong to the workflow and are not
// checked, except the protected list itself.
func scope(progressDir string, p *plan.Plan, base string) []cli.Finding {
	approved := p.Approval != nil
	if approved && p.Approval.Snapshot != "" && strings.HasPrefix(p.Approval.Snapshot, "git:") && base != "" {
		snapshot := strings.TrimPrefix(p.Approval.Snapshot, "git:")
		if err := exec.Command("git", "merge-base", "--is-ancestor", snapshot, base).Run(); err != nil {
			return []cli.Finding{{File: p.Path(), Problem: "work may have begun before plan approval",
				Fix: "reopen the task, run `pok plan approve` again, and start the task from the approval snapshot"}}
		}
	}
	if approved && len(p.Touches) == 0 {
		return nil // an approval without touches covers the scope, as before
	}
	if base == "" {
		if approved {
			return nil
		}
		return []cli.Finding{{File: p.Path(), Problem: "the task has no base commit, so pok cannot check its scope",
			Fix: "ask the human to approve the plan, or start the task again in a git repository"}}
	}
	files, err := diffcheck.Files(".", base)
	if err != nil {
		return []cli.Finding{{File: p.Path(), Problem: err.Error()}}
	}
	protected, out := plan.Protected(".", progressDir)
	own := progressDir + "/" + plan.ProtectedFile
	for _, f := range files {
		if strings.HasPrefix(f, progressDir+"/") && f != own {
			continue
		}
		if len(p.Touches) > 0 && !matchesAny(p.Touches, f) {
			fix := "add it to touches and ask the human to approve the changed plan, or undo the change"
			if !approved {
				fix = "add it to touches, or undo the change"
			}
			out = append(out, cli.Finding{File: f, Problem: "changed outside the plan's touches", Fix: fix})
		}
		if !approved && matchesAny(protected, f) {
			out = append(out, cli.Finding{File: f, Problem: "protected file changed under a plan that is not approved",
				Fix: "ask the human to read the plan and run `pok plan approve`"})
		}
	}
	if !approved {
		changes, _, err := diffcheck.Check(diffcheck.Options{Root: ".", Base: base, KnowledgeDir: knowledge.DefaultKnowledgeDir})
		if err != nil {
			return append(out, cli.Finding{File: p.Path(), Problem: err.Error()})
		}
		for _, c := range changes {
			if c.Weakens {
				out = append(out, cli.Finding{File: c.File, Line: c.Line, Problem: c.What + " under a plan that is not approved",
					Fix: "ask the human to read the plan and run `pok plan approve`, or undo the change"})
			}
		}
	}
	return out
}

func matchesAny(patterns []string, f string) bool {
	for _, pt := range patterns {
		if plan.Match(pt, f) {
			return true
		}
	}
	return false
}

// checkDiff serves step 4 of the task-execution workflow and CI: a change
// that weakens a check or alters the structure needs a decision record
// that names it, in the same change.
func checkDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok check diff", flag.ContinueOnError)
	base := fs.String("base", "HEAD", "the commit to compare with; its merge base with HEAD is used")
	kd := fs.String("knowledge-dir", knowledge.DefaultKnowledgeDir, "directory holding decisions/")
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.yaml")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	if strings.Trim(*base, "0") == "" {
		fmt.Fprintln(stdout, "diff: no base commit (a new branch); nothing to compare")
		return cli.ExitOK
	}
	changes, findings, err := diffcheck.Check(diffcheck.Options{Root: dir, Base: *base, KnowledgeDir: *kd})
	if err != nil {
		fmt.Fprintf(stderr, "pok: %v\n", err)
		return cli.ExitUsage
	}
	untracked, err := diffcheck.CheckTask(dir, *base, *pd)
	if err != nil {
		fmt.Fprintf(stderr, "pok: %v\n", err)
		return cli.ExitUsage
	}
	return diffcheck.Report(stdout, changes, append(findings, untracked...))
}
