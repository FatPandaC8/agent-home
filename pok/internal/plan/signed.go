package plan

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// ApproversFile lists the humans who may approve plans, in the format of
// git's allowed signers file: "<name> namespaces="git" <ssh key>" per line.
// It lives in the progress directory.
const ApproversFile = "approvers"

// CheckSigned proves that each approval came from a listed human: the
// commit that wrote the approval's hash must carry a valid SSH signature
// whose signer is the approval's `by`. Agents do not hold those keys.
//
// The approvers file is trusted on first use. Every later change to it
// must be signed by a key that the previous version lists, so an agent
// cannot add its own key. It reads committed history, so CI runs it.
func CheckSigned(root, progressDir string) []cli.Finding {
	g := gitIn(root)
	approvers := path.Join(progressDir, ApproversFile)
	var out []cli.Finding
	var approved []*Plan
	for _, rel := range Files(root, progressDir) {
		if p, fs := Load(root, rel); len(fs) == 0 && p.Approval != nil {
			approved = append(approved, p)
		}
	}
	if len(approved) == 0 {
		return nil
	}
	head, err := g("show", "HEAD:"+approvers)
	if err != nil {
		return []cli.Finding{{File: approvers, Problem: "approved plans exist but no approvers file is committed",
			Fix: "list each approver's SSH key: `<name> namespaces=\"git\" <public key>`, and commit it"}}
	}
	if b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(approvers))); string(b) != head {
		out = append(out, cli.Finding{File: approvers, Problem: "approvers has uncommitted changes",
			Fix: "commit it with a signature from a current approver, or restore it"})
	}
	out = append(out, checkApproversChain(g, approvers)...)

	signers, cleanup, err := tempFile(head)
	if err != nil {
		return append(out, cli.Finding{File: approvers, Problem: err.Error()})
	}
	defer cleanup()
	names := principals(head)
	for _, p := range approved {
		a := p.Approval
		fail := func(problem, fix string) {
			out = append(out, cli.Finding{File: p.path, Line: p.line(""), Problem: problem, Fix: fix})
		}
		if !slices.Contains(names, a.By) {
			fail("approver "+a.By+" is not in "+approvers, "approve as a listed human, or have an approver add "+a.By)
			continue
		}
		sha := approvalCommit(g, p.path, *a)
		if sha == "" {
			fail("the approval is not committed", "the approver commits the plan file with `git commit -S`")
			continue
		}
		status, signer := signature(g, signers, sha)
		switch {
		case status != "G":
			fail(fmt.Sprintf("the approval commit %.12s has no valid signature (git status %q)", sha, status),
				"the approver signs the commit that adds the approval: `git commit -S`")
		case signer != a.By:
			fail(fmt.Sprintf("the approval commit %.12s is signed by %s, but the plan names %s", sha, signer, a.By),
				"approve again as the human who signs the commit")
		}
	}
	return out
}

// approvalCommit returns the newest commit that set the plan's approval
// to a, or "" when HEAD does not hold a. Re-approving an unchanged plan
// keeps the hash but changes who or when, so the whole block is compared.
func approvalCommit(g func(...string) (string, error), rel string, a Approval) string {
	at := func(rev string) *Approval {
		src, err := g("show", rev+":"+rel)
		if err != nil {
			return nil
		}
		p, fs := Parse(rel, []byte(src))
		if len(fs) > 0 {
			return nil
		}
		return p.Approval
	}
	same := func(b *Approval) bool { return b != nil && *b == a }
	if !same(at("HEAD")) {
		return ""
	}
	log, _ := g("log", "--format=%H", "--", rel)
	for _, c := range strings.Fields(log) {
		if same(at(c)) && !same(at(c+"^")) {
			return c
		}
	}
	return ""
}

// checkApproversChain verifies each change to the approvers file with the
// version before it.
func checkApproversChain(g func(...string) (string, error), approvers string) []cli.Finding {
	log, _ := g("log", "--reverse", "--format=%H", "--", approvers)
	commits := strings.Fields(log)
	var out []cli.Finding
	for i := 1; i < len(commits); i++ {
		prev, err := g("show", commits[i-1]+":"+approvers)
		if err != nil {
			continue // the file was deleted and added again; the new version starts a new chain
		}
		signers, cleanup, err := tempFile(prev)
		if err != nil {
			return append(out, cli.Finding{File: approvers, Problem: err.Error()})
		}
		status, signer := signature(g, signers, commits[i])
		cleanup()
		if status != "G" || !slices.Contains(principals(prev), signer) {
			out = append(out, cli.Finding{File: approvers,
				Problem: fmt.Sprintf("commit %.12s changes approvers without a signature from a previous approver", commits[i]),
				Fix:     "a listed approver re-commits the change with `git commit -S`"})
		}
	}
	return out
}

// signature returns git's signature status letter and the signer's name.
func signature(g func(...string) (string, error), signers, sha string) (string, string) {
	s, err := g("-c", "gpg.ssh.allowedSignersFile="+signers, "log", "-1", "--format=%G?%x09%GS", sha)
	if err != nil {
		return "E", ""
	}
	status, signer, _ := strings.Cut(strings.TrimSpace(s), "\t")
	return status, signer
}

// principals lists the names in an allowed signers file.
func principals(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		out = append(out, strings.Split(f[0], ",")...)
	}
	return out
}

func gitIn(root string) func(...string) (string, error) {
	return func(args ...string) (string, error) {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		var o, e bytes.Buffer
		cmd.Stdout, cmd.Stderr = &o, &e
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(e.String()))
		}
		return o.String(), nil
	}
}

func tempFile(content string) (string, func(), error) {
	f, err := os.CreateTemp("", "pok-approvers-*")
	if err != nil {
		return "", nil, err
	}
	_, err = f.WriteString(content)
	f.Close()
	return f.Name(), func() { os.Remove(f.Name()) }, err
}
