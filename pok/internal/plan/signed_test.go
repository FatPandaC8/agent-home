package plan

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// signer is a test human with an SSH signing key.
type signer struct{ name, key, pub string }

func newSigner(t *testing.T, name string) signer {
	t.Helper()
	key := filepath.Join(t.TempDir(), name)
	if out, err := exec.Command("ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", key).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen: %v %s", err, out)
	}
	pub, _ := os.ReadFile(key + ".pub")
	return signer{name, key, strings.TrimSpace(string(pub))}
}

func (s signer) line() string { return s.name + ` namespaces="git" ` + s.pub + "\n" }

type sigRepo struct {
	t    *testing.T
	root string
}

func (r sigRepo) write(rel, content string) {
	full := filepath.Join(r.root, rel)
	os.MkdirAll(filepath.Dir(full), 0o755)
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// commit commits everything, signed by s when s has a key.
func (r sigRepo) commit(s *signer) {
	r.t.Helper()
	args := []string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}
	if s != nil {
		args = append(args, "-c", "gpg.format=ssh", "-c", "user.signingkey="+s.key)
	}
	for _, a := range [][]string{{"add", "-A"}, append(args, "commit", "-q", "--allow-empty", "-m", "c")} {
		if s != nil && a[0] != "add" {
			a = append(a, "-S")
		}
		cmd := exec.Command("git", a...)
		cmd.Dir = r.root
		if out, err := cmd.CombinedOutput(); err != nil {
			r.t.Fatalf("git %v: %v %s", a, err, out)
		}
	}
}

func (r sigRepo) approve(by string) {
	r.t.Helper()
	p, fs := Load(r.root, "progress/plans/demo.yaml")
	if len(fs) > 0 {
		r.t.Fatal(fs)
	}
	if fs := Approve(p, by); len(fs) > 0 {
		r.t.Fatal(fs)
	}
	if err := p.Save(r.root); err != nil {
		r.t.Fatal(err)
	}
}

func (r sigRepo) check(want string) {
	r.t.Helper()
	fs := CheckSigned(r.root, "progress")
	if want == "" {
		if len(fs) > 0 {
			r.t.Errorf("unexpected findings: %v", fs)
		}
		return
	}
	if len(fs) != 1 || !strings.Contains(fs[0].String(), want) {
		r.t.Errorf("want one finding with %q, got %v", want, fs)
	}
}

func TestCheckSigned(t *testing.T) {
	if _, err := exec.LookPath("ssh-keygen"); err != nil {
		t.Skip("ssh-keygen not installed")
	}
	ana, bob, agent := newSigner(t, "ana"), newSigner(t, "bob"), newSigner(t, "agent")
	r := sigRepo{t, t.TempDir()}
	if out, err := exec.Command("git", "-C", r.root, "init", "-q", "-b", "main").CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	r.write("progress/plans/demo.yaml", valid)
	r.commit(nil)
	r.check("") // nothing approved yet

	r.approve("ana")
	r.check("no approvers file is committed")

	r.write("progress/approvers", ana.line()+bob.line())
	r.commit(nil) // the first version is trusted on first use
	r.check("the approval commit")
	r.check("has no valid signature")

	r.approve("bob")
	r.check("the approval is not committed")
	r.commit(&ana)
	r.check("is signed by ana, but the plan names bob")

	r.approve("ana")
	r.commit(&ana)
	r.check("")

	// Status changes after approval keep the signed approval valid.
	p, _ := Load(r.root, "progress/plans/demo.yaml")
	p.Nodes[0].Status, p.Nodes[0].Notes = Blocked, "waiting"
	p.Save(r.root)
	r.commit(nil)
	r.check("")

	// An agent adds its own key, signs with it, and approves as itself.
	r.write("progress/approvers", ana.line()+bob.line()+agent.line())
	r.commit(&agent)
	r.approve("agent")
	r.commit(&agent)
	fs := CheckSigned(r.root, "progress")
	if len(fs) != 1 || !strings.Contains(fs[0].Problem, "changes approvers without a signature from a previous approver") {
		t.Errorf("agent key accepted: %v", fs)
	}

	// The forged history stays reported; an uncommitted edit is reported too.
	r.write("progress/approvers", ana.line())
	fs = CheckSigned(r.root, "progress")
	if len(fs) != 2 || !strings.Contains(fs[0].Problem, "approvers has uncommitted changes") {
		t.Errorf("uncommitted approvers: %v", fs)
	}
}
