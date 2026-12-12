package repocheck

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// TreeEntry is one line of a layout tree.
type TreeEntry struct {
	Path string // slash-separated, relative to the tree root
	Dir  bool
	Line int
}

// ParseTree reads a `tree`-style listing (├── / └── / │). The first line
// names the root and is skipped; "#" starts a comment.
func ParseTree(body []string, firstLine int) []TreeEntry {
	var out []TreeEntry
	var stack []string
	for i, l := range body {
		if i == 0 {
			continue
		}
		rs := []rune(l)
		depth, j := 0, 0
		for j+4 <= len(rs) && (string(rs[j:j+4]) == "│   " || string(rs[j:j+4]) == "    ") {
			depth++
			j += 4
		}
		if j+4 > len(rs) || (string(rs[j:j+4]) != "├── " && string(rs[j:j+4]) != "└── ") {
			continue // blank or continuation line
		}
		name := string(rs[j+4:])
		if k := strings.Index(name, "#"); k >= 0 {
			name = name[:k]
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if depth > len(stack) {
			depth = len(stack) // malformed indentation: attach to deepest known parent
		}
		stack = stack[:depth]
		dir := strings.HasSuffix(name, "/")
		name = strings.TrimSuffix(name, "/")
		p := path.Join(append(append([]string{}, stack...), name)...)
		out = append(out, TreeEntry{Path: p, Dir: dir, Line: firstLine + i})
		if dir {
			stack = append(stack, name)
		}
	}
	return out
}

// CheckLayoutTree verifies the first ```text block under "## Layout" in rel:
// every entry exists with the right kind, and every top-level entry of the
// repository is listed, so the documented layout cannot drift.
func CheckLayoutTree(r *markdown.Resolver, rel string) []cli.Finding {
	d, err := r.Load(rel)
	if err != nil {
		return nil // reported as a missing required path
	}
	layout := 0
	for _, h := range d.Headings {
		if h.Anchor == "layout" {
			layout = h.Line
		}
	}
	var fence *markdown.Fence
	for i := range d.Fences {
		if d.Fences[i].Line > layout && d.Fences[i].Info == "text" && layout > 0 {
			fence = &d.Fences[i]
			break
		}
	}
	if fence == nil {
		return []cli.Finding{{File: rel, Problem: "no ```text layout tree under ## Layout",
			Fix: "add the repository tree; it is checked against the filesystem"}}
	}

	var out []cli.Finding
	listed := map[string]bool{}
	for _, e := range ParseTree(fence.Body, fence.Line+1) {
		listed[e.Path] = true
		st, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(e.Path)))
		switch {
		case err != nil:
			out = append(out, cli.Finding{File: rel, Line: e.Line, Problem: "layout lists " + e.Path + ", which does not exist",
				Fix: "remove it from the tree or restore the path"})
		case e.Dir != st.IsDir():
			out = append(out, cli.Finding{File: rel, Line: e.Line, Problem: "layout entry " + e.Path + " has the wrong kind",
				Fix: "directories end with / and files do not"})
		}
	}
	entries, _ := os.ReadDir(r.Root)
	for _, e := range entries {
		if e.Name() == ".git" || skipDirs[e.Name()] && e.Name() != "testdata" {
			continue
		}
		if !listed[e.Name()] {
			out = append(out, cli.Finding{File: rel, Line: fence.Line, Problem: "top-level " + e.Name() + " is not in the layout tree",
				Fix: "add it with a one-line description"})
		}
	}
	return out
}
