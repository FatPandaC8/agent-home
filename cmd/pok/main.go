// Command pok makes projects legible and checkable for coding agents.
// Every subcommand prints terse, actionable output and uses the exit codes
// in internal/cli: 0 ok, 1 findings, 2 usage error.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/FatPandaC8/agent-home/internal/cli"
	"github.com/FatPandaC8/agent-home/internal/knowledge"
	"github.com/FatPandaC8/agent-home/internal/progress"
)

const usage = `pok: tools that make projects legible and checkable for coding agents.

Usage:
  pok check knowledge [--knowledge-dir D] [--progress-dir D] [dir]
                               verify graphs, tasks, AGENTS.md and links match the project
  pok tasks [--run] [--timeout T] [--progress-dir D] [dir]
                               list tasks; --run re-runs each task's verify command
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
		}
	case "tasks":
		return tasks(args[1:], stdout, stderr)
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
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.json")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	return cli.Report(stdout, "knowledge", knowledge.Check(knowledge.Options{Root: dir, KnowledgeDir: *kd, ProgressDir: *pd}))
}

func tasks(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pok tasks", flag.ContinueOnError)
	runProofs := fs.Bool("run", false, "run every task's verify command; exit 1 if a done task regressed")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-command timeout for --run")
	pd := fs.String("progress-dir", knowledge.DefaultProgressDir, "directory holding tasks.json")
	dir, ok := parse(fs, args, stderr)
	if !ok {
		return cli.ExitUsage
	}
	f, findings := progress.Load(dir, *pd+"/tasks.json")
	if len(findings) > 0 {
		return cli.Report(stdout, "tasks", findings)
	}
	if !*runProofs {
		progress.Summary(stdout, f)
		return cli.ExitOK
	}
	return progress.ReportRun(stdout, progress.Run(dir, f, *timeout))
}

func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return "pok " + bi.Main.Version
	}
	return "pok (devel)"
}
