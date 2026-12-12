// Package cli holds the output and exit-code conventions shared by every pok
// command. Agents parse this output, so it stays terse and uniform:
//
//	file:line: problem → fix
//
// Every finding carries a remediation hint, because an error an agent cannot
// act on just produces another round of guessing.
package cli

import (
	"fmt"
	"io"
	"sort"
)

// Exit codes shared by all commands.
const (
	ExitOK    = 0 // command succeeded, no findings
	ExitFail  = 1 // checks ran and found problems
	ExitUsage = 2 // bad invocation or unusable input
)

// Finding is one actionable problem.
type Finding struct {
	File    string // path relative to the checked root; empty for root-level problems
	Line    int    // 1-based; 0 when the problem has no single line
	Problem string // what is wrong, stated as a fact
	Fix     string // what to do about it
}

func (f Finding) String() string {
	loc := f.File
	if loc == "" {
		loc = "."
	}
	if f.Line > 0 {
		loc = fmt.Sprintf("%s:%d", loc, f.Line)
	}
	if f.Fix == "" {
		return fmt.Sprintf("%s: %s", loc, f.Problem)
	}
	return fmt.Sprintf("%s: %s → %s", loc, f.Problem, f.Fix)
}

// Sort orders findings by file, then line, so output is deterministic.
func Sort(fs []Finding) {
	sort.SliceStable(fs, func(i, j int) bool {
		if fs[i].File != fs[j].File {
			return fs[i].File < fs[j].File
		}
		return fs[i].Line < fs[j].Line
	})
}

// Report prints findings followed by a one-line summary and returns the exit
// code the command should use. label names what was checked, e.g. "knowledge".
func Report(w io.Writer, label string, fs []Finding) int {
	Sort(fs)
	for _, f := range fs {
		fmt.Fprintln(w, f.String())
	}
	if len(fs) == 0 {
		fmt.Fprintf(w, "%s: ok\n", label)
		return ExitOK
	}
	noun := "problems"
	if len(fs) == 1 {
		noun = "problem"
	}
	fmt.Fprintf(w, "%s: %d %s\n", label, len(fs), noun)
	return ExitFail
}
