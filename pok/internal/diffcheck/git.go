package diffcheck

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// change is one file that differs from the base.
type change struct {
	Status string // A, M, D or R
	Path   string // the path now; for D, the path at the base
	Old    string // for R, the path at the base
	Added  []line // lines added, with their line numbers in the new file
}

type line struct {
	N    int
	Text string
}

// repo runs git in one working tree.
type repo struct{ root string }

func (r repo) git(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.root
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// show returns a file's content at rev, or "" when it did not exist.
func (r repo) show(rev, path string) string {
	out, err := r.git("show", rev+":"+path)
	if err != nil {
		return ""
	}
	return out
}

// read returns a file's content in the working tree, or "".
func (r repo) read(path string) string {
	b, _ := os.ReadFile(filepath.Join(r.root, filepath.FromSlash(path)))
	return string(b)
}

var hunkRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// changes lists every file that differs between base and the working
// tree, tracked or not, with its added lines.
func (r repo) changes(base string) ([]*change, error) {
	ns, err := r.git("diff", "--name-status", "-M", "--no-color", base)
	if err != nil {
		return nil, err
	}
	var out []*change
	byPath := map[string]*change{}
	for _, l := range strings.Split(strings.TrimSpace(ns), "\n") {
		f := strings.Split(l, "\t")
		if len(f) < 2 {
			continue
		}
		c := &change{Status: f[0][:1], Path: f[1]}
		if c.Status == "R" && len(f) == 3 {
			c.Old, c.Path = f[1], f[2]
		}
		out = append(out, c)
		byPath[c.Path] = c
	}
	patch, err := r.git("diff", "-U0", "-M", "--no-color", "--no-ext-diff", base)
	if err != nil {
		return nil, err
	}
	var cur *change
	n := 0
	sc := bufio.NewScanner(strings.NewReader(patch))
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		t := sc.Text()
		switch {
		case strings.HasPrefix(t, "+++ "):
			cur = byPath[strings.TrimPrefix(strings.TrimPrefix(t, "+++ "), "b/")]
		case strings.HasPrefix(t, "@@"):
			if m := hunkRe.FindStringSubmatch(t); m != nil {
				n, _ = strconv.Atoi(m[1])
			}
		case strings.HasPrefix(t, "+") && cur != nil:
			cur.Added = append(cur.Added, line{n, t[1:]})
			n++
		}
	}
	untracked, err := r.git("ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	for _, p := range strings.Split(strings.TrimSpace(untracked), "\n") {
		if p == "" {
			continue
		}
		c := &change{Status: "A", Path: p}
		for i, t := range strings.Split(r.read(p), "\n") {
			c.Added = append(c.Added, line{i + 1, t})
		}
		out = append(out, c)
	}
	return out, nil
}

// Files lists the paths that differ between commit base and the working
// tree, untracked files included, sorted. A rename lists both paths.
func Files(root, base string) ([]string, error) {
	r := repo{root}
	changed, err := r.git("diff", "--name-only", "--no-renames", base, "--")
	if err != nil {
		return nil, err
	}
	untracked, err := r.git("ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, p := range strings.Split(changed+untracked, "\n") {
		if p = strings.TrimSpace(p); p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return out, nil
}
