// Package markdown is a deliberately small Markdown reader: just enough
// structure (frontmatter, headings, links, tables, fenced blocks) for pok's
// checks. It is not a renderer and does not try to be CommonMark-complete.
package markdown

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Doc is a parsed Markdown file. All line numbers are 1-based and refer to
// the original file, frontmatter included.
type Doc struct {
	Path        string            // path relative to the checked root
	Lines       []string          // raw lines
	Frontmatter map[string]string // nil when the file has no frontmatter
	Headings    []Heading
	Links       []Link
	Tables      []Table
	Fences      []Fence
}

type Heading struct {
	Line   int
	Level  int
	Text   string
	Anchor string // GitHub-style anchor, de-duplicated with -1, -2 …
}

type Link struct {
	Line   int
	Target string
}

type Table struct {
	Line   int // line of the header row
	Header []string
	Rows   []Row
}

type Row struct {
	Line  int
	Cells []string
}

type Fence struct {
	Line int    // line of the opening fence
	Info string // language tag, e.g. "mermaid"
	Body []string
}

var (
	linkRe       = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)
	codeSpanRe   = regexp.MustCompile("`[^`]*`")
	backtickRe   = regexp.MustCompile("`([^`]+)`")
	inlineLinkRe = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	separatorRe  = regexp.MustCompile(`^:?-{1,}:?$`)
)

// Parse reads content into a Doc.
func Parse(path string, content []byte) *Doc {
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	d := &Doc{Path: path, Lines: strings.Split(text, "\n")}
	start := d.parseFrontmatter()
	anchors := map[string]int{}

	var fence *Fence
	var fenceMarker string
	for i := start; i < len(d.Lines); i++ {
		line := d.Lines[i]
		trimmed := strings.TrimSpace(line)
		n := i + 1

		if fence != nil {
			if strings.HasPrefix(trimmed, fenceMarker) && strings.Trim(trimmed, fenceMarker[:1]) == "" {
				d.Fences = append(d.Fences, *fence)
				fence = nil
				continue
			}
			fence.Body = append(fence.Body, line)
			continue
		}
		if m := fenceOpen(trimmed); m != "" {
			fenceMarker = m
			fence = &Fence{Line: n, Info: strings.TrimSpace(strings.TrimLeft(trimmed, m[:1]))}
			continue
		}

		if lvl, txt := heading(trimmed); lvl > 0 {
			a := Slug(txt)
			if c, seen := anchors[a]; seen {
				anchors[a] = c + 1
				a = a + "-" + strconv.Itoa(c+1)
			} else {
				anchors[a] = 0
			}
			d.Headings = append(d.Headings, Heading{Line: n, Level: lvl, Text: txt, Anchor: a})
		}

		for _, m := range linkRe.FindAllStringSubmatch(codeSpanRe.ReplaceAllString(line, ""), -1) {
			d.Links = append(d.Links, Link{Line: n, Target: m[1]})
		}

		if strings.HasPrefix(trimmed, "|") && i+1 < len(d.Lines) && isSeparator(d.Lines[i+1]) {
			t := Table{Line: n, Header: SplitRow(trimmed)}
			i += 2
			for ; i < len(d.Lines) && strings.HasPrefix(strings.TrimSpace(d.Lines[i]), "|"); i++ {
				t.Rows = append(t.Rows, Row{Line: i + 1, Cells: SplitRow(strings.TrimSpace(d.Lines[i]))})
				for _, m := range linkRe.FindAllStringSubmatch(codeSpanRe.ReplaceAllString(d.Lines[i], ""), -1) {
					d.Links = append(d.Links, Link{Line: i + 1, Target: m[1]})
				}
			}
			i-- // the outer loop increments past the last table row
			d.Tables = append(d.Tables, t)
		}
	}
	if fence != nil { // unterminated fence: keep it so callers can report it
		d.Fences = append(d.Fences, *fence)
	}
	return d
}

func (d *Doc) parseFrontmatter() int {
	if len(d.Lines) == 0 || d.Lines[0] != "---" {
		return 0
	}
	for i := 1; i < len(d.Lines); i++ {
		if d.Lines[i] == "---" {
			d.Frontmatter = map[string]string{}
			for _, l := range d.Lines[1:i] {
				k, v, ok := strings.Cut(l, ":")
				if !ok || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "#") {
					continue
				}
				v = strings.TrimSpace(v)
				v = strings.Trim(v, `"'`)
				d.Frontmatter[strings.TrimSpace(k)] = v
			}
			return i + 1
		}
	}
	return 0
}

// HasAnchor reports whether a heading in d produces the given anchor.
func (d *Doc) HasAnchor(a string) bool {
	for _, h := range d.Headings {
		if h.Anchor == a {
			return true
		}
	}
	return false
}

// FindTable returns the first table whose header contains every named column
// (case-insensitive), or nil.
func (d *Doc) FindTable(cols ...string) *Table {
	for i := range d.Tables {
		if d.Tables[i].Has(cols...) {
			return &d.Tables[i]
		}
	}
	return nil
}

// Has reports whether the header contains every named column.
func (t *Table) Has(cols ...string) bool {
	for _, c := range cols {
		if t.Col(c) < 0 {
			return false
		}
	}
	return true
}

// Col returns the index of a column by case-insensitive name, or -1.
func (t *Table) Col(name string) int {
	for i, h := range t.Header {
		if strings.EqualFold(stripFormatting(h), name) {
			return i
		}
	}
	return -1
}

// Cell returns the cell at column index i, or "" when the row is short.
func (r Row) Cell(i int) string {
	if i < 0 || i >= len(r.Cells) {
		return ""
	}
	return r.Cells[i]
}

// CodeSpans returns the contents of every `backticked` span in s.
func CodeSpans(s string) []string {
	var out []string
	for _, m := range backtickRe.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

// SplitRow splits a table row into trimmed cells, honouring \| escapes and
// pipes inside code spans.
func SplitRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	if strings.HasSuffix(line, "|") && !strings.HasSuffix(line, `\|`) {
		line = line[:len(line)-1]
	}
	var cells []string
	var cur strings.Builder
	inCode := false
	for i := 0; i < len(line); i++ {
		c := line[i]
		switch {
		case c == '\\' && i+1 < len(line) && line[i+1] == '|':
			cur.WriteByte('|')
			i++
		case c == '`':
			inCode = !inCode
			cur.WriteByte(c)
		case c == '|' && !inCode:
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
		default:
			cur.WriteByte(c)
		}
	}
	return append(cells, strings.TrimSpace(cur.String()))
}

// Slug converts heading text to a GitHub-style anchor.
func Slug(text string) string {
	text = strings.ToLower(stripFormatting(text))
	var b strings.Builder
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	return b.String()
}

func stripFormatting(s string) string {
	s = inlineLinkRe.ReplaceAllString(s, "$1")
	return strings.TrimSpace(strings.NewReplacer("`", "", "*", "").Replace(s))
}

func heading(trimmed string) (int, string) {
	lvl := 0
	for lvl < len(trimmed) && trimmed[lvl] == '#' {
		lvl++
	}
	if lvl == 0 || lvl > 6 || (len(trimmed) > lvl && trimmed[lvl] != ' ') {
		return 0, ""
	}
	return lvl, strings.TrimSpace(strings.TrimRight(trimmed[lvl:], "#"))
}

func fenceOpen(trimmed string) string {
	for _, m := range []string{"```", "~~~"} {
		if strings.HasPrefix(trimmed, m) {
			n := len(trimmed) - len(strings.TrimLeft(trimmed, m[:1]))
			return strings.Repeat(m[:1], n)
		}
	}
	return ""
}

func isSeparator(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "|") {
		return false
	}
	for _, c := range SplitRow(t) {
		if !separatorRe.MatchString(c) {
			return false
		}
	}
	return true
}
