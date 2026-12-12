package markdown

import (
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// Resolver loads Markdown files under Root (cached) and validates internal
// links and Mermaid blocks.
type Resolver struct {
	Root  string
	cache map[string]*Doc
}

func NewResolver(root string) *Resolver {
	return &Resolver{Root: root, cache: map[string]*Doc{}}
}

// Load parses the file at rel (slash-separated, relative to Root).
func (r *Resolver) Load(rel string) (*Doc, error) {
	if d, ok := r.cache[rel]; ok {
		return d, nil
	}
	b, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	d := Parse(rel, b)
	r.cache[rel] = d
	return d, nil
}

// Exists reports whether rel exists under Root.
func (r *Resolver) Exists(rel string) bool {
	_, err := os.Stat(filepath.Join(r.Root, filepath.FromSlash(rel)))
	return err == nil
}

// CheckLinks validates every relative link in d: the target must exist inside
// Root, and a #fragment pointing into a Markdown file must match a heading.
// External links (any URL scheme) are not fetched.
func (r *Resolver) CheckLinks(d *Doc) []cli.Finding {
	var out []cli.Finding
	for _, l := range d.Links {
		if u, err := url.Parse(l.Target); err == nil && u.Scheme != "" {
			continue
		}
		target, frag, _ := strings.Cut(l.Target, "#")
		target, _, _ = strings.Cut(target, "?")
		if dec, err := url.PathUnescape(target); err == nil {
			target = dec
		}

		rel := d.Path
		if target != "" {
			if strings.HasPrefix(target, "/") {
				rel = path.Clean(strings.TrimPrefix(target, "/"))
			} else {
				rel = path.Clean(path.Join(path.Dir(d.Path), target))
			}
			if rel == ".." || strings.HasPrefix(rel, "../") {
				out = append(out, cli.Finding{File: d.Path, Line: l.Line,
					Problem: "link " + l.Target + " leaves the repository",
					Fix:     "link to a file inside the repository or use a full URL"})
				continue
			}
			if !r.Exists(rel) {
				out = append(out, cli.Finding{File: d.Path, Line: l.Line,
					Problem: "broken link " + l.Target,
					Fix:     "point it at an existing file or remove it"})
				continue
			}
		}
		if frag == "" || !strings.HasSuffix(rel, ".md") {
			continue
		}
		td, err := r.Load(rel)
		if err != nil {
			continue // directories named *.md and similar oddities: existence already checked
		}
		if !td.HasAnchor(frag) {
			out = append(out, cli.Finding{File: d.Path, Line: l.Line,
				Problem: "anchor #" + frag + " not found in " + rel,
				Fix:     "use an existing heading's anchor (lowercase, spaces → hyphens)"})
		}
	}
	return out
}

var mermaidTypes = map[string]bool{
	"graph": true, "flowchart": true, "sequenceDiagram": true, "classDiagram": true,
	"stateDiagram": true, "stateDiagram-v2": true, "erDiagram": true, "journey": true,
	"gantt": true, "pie": true, "mindmap": true, "timeline": true, "gitGraph": true,
	"quadrantChart": true, "requirementDiagram": true, "C4Context": true,
	"block-beta": true, "sankey-beta": true, "xychart-beta": true,
	"architecture-beta": true, "kanban": true, "packet-beta": true,
}

var flowDirections = map[string]bool{"TD": true, "TB": true, "BT": true, "RL": true, "LR": true}

// CheckFences reports unterminated code fences and Mermaid blocks that are
// clearly malformed: unknown diagram type, bad flowchart direction, or
// unbalanced brackets outside quoted labels. It is a sanity check, not a
// Mermaid parser.
func CheckFences(d *Doc) []cli.Finding {
	var out []cli.Finding
	for i, f := range d.Fences {
		last := i == len(d.Fences)-1
		if last && fenceUnterminated(d, f) {
			out = append(out, cli.Finding{File: d.Path, Line: f.Line,
				Problem: "code fence is never closed", Fix: "add a closing fence"})
		}
		if f.Info != "mermaid" {
			continue
		}
		var first []string
		for _, l := range f.Body {
			t := strings.TrimSpace(l)
			if t != "" && !strings.HasPrefix(t, "%%") {
				first = strings.Fields(t)
				break
			}
		}
		if len(first) == 0 {
			out = append(out, cli.Finding{File: d.Path, Line: f.Line,
				Problem: "empty mermaid block", Fix: "add a diagram or remove the block"})
			continue
		}
		if !mermaidTypes[first[0]] {
			out = append(out, cli.Finding{File: d.Path, Line: f.Line,
				Problem: "unknown mermaid diagram type " + first[0],
				Fix:     "start the block with a diagram type such as flowchart LR"})
			continue
		}
		if (first[0] == "graph" || first[0] == "flowchart") && len(first) > 1 && !flowDirections[first[1]] {
			out = append(out, cli.Finding{File: d.Path, Line: f.Line,
				Problem: "invalid flowchart direction " + first[1],
				Fix:     "use one of TD, TB, BT, RL, LR"})
		}
		if bad := unbalanced(f.Body); bad != "" {
			out = append(out, cli.Finding{File: d.Path, Line: f.Line,
				Problem: "mermaid block has unbalanced " + bad,
				Fix:     "close every bracket; quote labels that contain brackets"})
		}
	}
	return out
}

func fenceUnterminated(d *Doc, f Fence) bool {
	// Parse appends an unterminated fence whose body runs to end of file; a
	// terminated one is followed by its closing line.
	closing := f.Line + len(f.Body) // 0-based index of the closing line
	if closing >= len(d.Lines) {
		return true
	}
	return fenceOpen(strings.TrimSpace(d.Lines[closing])) == ""
}

func unbalanced(body []string) string {
	pairs := map[rune]rune{')': '(', ']': '[', '}': '{'}
	var stack []rune
	for _, l := range body {
		if strings.HasPrefix(strings.TrimSpace(l), "%%") {
			continue
		}
		inQuote := false
		for _, c := range l {
			switch {
			case c == '"':
				inQuote = !inQuote
			case inQuote:
			case c == '(' || c == '[' || c == '{':
				stack = append(stack, c)
			case c == ')' || c == ']' || c == '}':
				if len(stack) == 0 || stack[len(stack)-1] != pairs[c] {
					return string(c)
				}
				stack = stack[:len(stack)-1]
			}
		}
	}
	if len(stack) > 0 {
		return string(stack[len(stack)-1])
	}
	return ""
}
