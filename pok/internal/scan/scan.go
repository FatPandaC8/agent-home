// Package scan implements `pok scan`: deterministic reconnaissance of a
// repository. It replaces the dozen ls/cat/grep commands an agent would
// otherwise compose (and re-reason about) at the start of every session.
package scan

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/knowledge"
	"github.com/FatPandaC8/agent-home/pok/internal/progress"
	"github.com/FatPandaC8/agent-home/pok/internal/source"
)

// Language is a detected language and its file count.
type Language struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
}

// Tool is a detected tool, with the file that revealed it.
type Tool struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Evidence string `json:"evidence"`
}

// AgentFile is an agent instruction file.
type AgentFile struct {
	Path  string `json:"path"`
	Lines int    `json:"lines"`
	Note  string `json:"note,omitempty"`
}

// Knowledge describes how much of the engineering template is present.
type Knowledge struct {
	Present []string `json:"present"`
	Missing []string `json:"missing"`
}

// Result is everything scan detects.
type Result struct {
	Root       string      `json:"root"`
	Languages  []Language  `json:"languages"`
	Manifests  []string    `json:"manifests"`
	Tools      []Tool      `json:"tools"`
	Commands   []string    `json:"commands"`
	CI         []string    `json:"ci"`
	AgentFiles []AgentFile `json:"agent_files"`
	Knowledge  Knowledge   `json:"knowledge"`
}

// KnowledgeFiles are the template files that mark an adopted project, with
// the graphs looked up in knowledgeDir ("" means the template default).
func KnowledgeFiles(knowledgeDir string) []string {
	if knowledgeDir == "" {
		knowledgeDir = knowledge.DefaultKnowledgeDir
	}
	knowledgeDir = strings.TrimSuffix(filepath.ToSlash(knowledgeDir), "/")
	return []string{
		knowledge.EntryPoint,
		"verify",
		knowledgeDir + "/feature-graph.md",
		knowledgeDir + "/architecture-graph.md",
		knowledge.DefaultProgressDir + "/" + progress.FileName,
	}
}

// Scan walks root and returns what it finds, assuming the default
// knowledge location.
func Scan(root string) (*Result, error) { return ScanWith(root, "") }

// ScanWith is Scan with the project's knowledge directory, for projects that
// keep their graphs outside project-knowledge/.
func ScanWith(root, knowledgeDir string) (*Result, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	r := &Result{Root: abs}
	langs := map[string]int{}
	tools := map[string]Tool{} // key: category/name; first evidence wins

	addUses := func(uses []use, evidence string) {
		for _, u := range uses {
			k := u.cat + "/" + u.tool
			if _, ok := tools[k]; !ok {
				tools[k] = Tool{Name: u.tool, Category: u.cat, Evidence: evidence}
			}
		}
	}

	var files []string
	err = filepath.WalkDir(abs, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable entries are skipped, not fatal
		}
		if e.IsDir() {
			if p != abs && source.SkipDirs[e.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(abs, p)
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	for _, rel := range files {
		base := path.Base(rel)
		if lang, ok := source.Languages[strings.ToLower(path.Ext(base))]; ok {
			langs[lang]++
		}
		if uses, ok := manifests[base]; ok {
			r.Manifests = append(r.Manifests, rel)
			addUses(uses, rel)
			addUses(contentUses(abs, rel, base), rel)
		}
		if strings.HasSuffix(base, ".csproj") || strings.HasSuffix(base, ".sln") {
			r.Manifests = append(r.Manifests, rel)
			addUses([]use{{"dotnet build", Build}, {"dotnet test", Test}}, rel)
		}
		addUses(configs[base], rel)
		for _, cp := range configPrefixes {
			if strings.HasPrefix(base, cp.prefix) {
				addUses(cp.uses, rel)
			}
		}
		if isCI(rel) {
			r.CI = append(r.CI, rel)
		}
	}

	r.Commands = commands(abs)
	r.AgentFiles = agentFiles(abs)
	for _, k := range KnowledgeFiles(knowledgeDir) {
		if _, err := os.Stat(filepath.Join(abs, k)); err == nil {
			r.Knowledge.Present = append(r.Knowledge.Present, k)
		} else {
			r.Knowledge.Missing = append(r.Knowledge.Missing, k)
		}
	}

	for name, n := range langs {
		r.Languages = append(r.Languages, Language{name, n})
	}
	sort.Slice(r.Languages, func(i, j int) bool {
		if r.Languages[i].Files != r.Languages[j].Files {
			return r.Languages[i].Files > r.Languages[j].Files
		}
		return r.Languages[i].Name < r.Languages[j].Name
	})
	for _, t := range tools {
		r.Tools = append(r.Tools, t)
	}
	sort.Slice(r.Tools, func(i, j int) bool {
		if r.Tools[i].Category != r.Tools[j].Category {
			return r.Tools[i].Category < r.Tools[j].Category
		}
		return r.Tools[i].Name < r.Tools[j].Name
	})
	return r, nil
}

// HasLanguage reports whether name was detected.
func (r *Result) HasLanguage(name string) bool {
	for _, l := range r.Languages {
		if l.Name == name {
			return true
		}
	}
	return false
}

func contentUses(root, rel, base string) []use {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil
	}
	var out []use
	switch base {
	case "pyproject.toml":
		for _, s := range pyprojectSections {
			if bytes.Contains(b, []byte(s.section)) {
				out = append(out, s.uses...)
			}
		}
		out = append(out, requirementUses(b)...)
	case "requirements.txt", "setup.cfg", "Pipfile":
		out = append(out, requirementUses(b)...)
	case "package.json":
		var pkg struct {
			Deps    map[string]string `json:"dependencies"`
			DevDeps map[string]string `json:"devDependencies"`
		}
		if json.Unmarshal(b, &pkg) == nil {
			for _, deps := range []map[string]string{pkg.Deps, pkg.DevDeps} {
				for name := range deps {
					out = append(out, nodePackages[name]...)
				}
			}
		}
	}
	return out
}

var reqNameRe = regexp.MustCompile(`(?m)^\s*"?([A-Za-z0-9][A-Za-z0-9._-]*)`)

func requirementUses(b []byte) []use {
	var out []use
	for _, m := range reqNameRe.FindAllSubmatch(b, -1) {
		out = append(out, pythonRequirements[strings.ToLower(string(m[1]))]...)
	}
	return out
}

var makeTargetRe = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9_.-]*)\s*:([^=]|$)`)

// commands lists project entry-point commands from root-level package.json
// scripts and Makefile targets.
func commands(root string) []string {
	var out []string
	if b, err := os.ReadFile(filepath.Join(root, "package.json")); err == nil {
		var pkg struct {
			Scripts map[string]string `json:"scripts"`
		}
		runner := "npm run"
		for _, l := range []struct{ lock, runner string }{
			{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"bun.lock", "bun run"}, {"bun.lockb", "bun run"},
		} {
			if _, err := os.Stat(filepath.Join(root, l.lock)); err == nil {
				runner = l.runner
				break
			}
		}
		if json.Unmarshal(b, &pkg) == nil {
			for name := range pkg.Scripts {
				if nodeScripts[name] {
					out = append(out, runner+" "+name)
				}
			}
		}
	}
	for _, mf := range []string{"Makefile", "GNUmakefile"} {
		f, err := os.Open(filepath.Join(root, mf))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		seen := map[string]bool{}
		for sc.Scan() {
			if m := makeTargetRe.FindStringSubmatch(sc.Text()); m != nil && makeTargets[m[1]] && !seen[m[1]] {
				seen[m[1]] = true
				out = append(out, "make "+m[1])
			}
		}
		f.Close()
	}
	if st, err := os.Stat(filepath.Join(root, "verify")); err == nil && st.Mode()&0o111 != 0 {
		out = append(out, "./verify")
	}
	sort.Strings(out)
	return out
}

func agentFiles(root string) []AgentFile {
	var out []AgentFile
	names := append([]string{knowledge.EntryPoint}, knowledge.AgentSpecificFiles...)
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		n := bytes.Count(bytes.TrimRight(b, "\n"), []byte("\n")) + 1
		af := AgentFile{Path: name, Lines: n}
		switch {
		case name == knowledge.EntryPoint && n > knowledge.EntryPointMaxLines:
			af.Note = fmt.Sprintf("over %d lines: move detail into project knowledge", knowledge.EntryPointMaxLines)
		case name != knowledge.EntryPoint && !bytes.Contains(b, []byte(knowledge.EntryPoint)):
			af.Note = "agent-specific: move shared instructions into AGENTS.md"
		}
		out = append(out, af)
	}
	if st, err := os.Stat(filepath.Join(root, ".cursor", "rules")); err == nil && st.IsDir() {
		out = append(out, AgentFile{Path: ".cursor/rules/", Note: "agent-specific: move shared instructions into AGENTS.md"})
	}
	return out
}

// WriteText prints r in the aligned, one-fact-per-line form agents read best.
func WriteText(w io.Writer, r *Result) {
	line := func(k, v string) { fmt.Fprintf(w, "%-13s %s\n", k, v) }
	list := func(items []string) string {
		if len(items) == 0 {
			return "—"
		}
		const max = 8
		if len(items) > max {
			return strings.Join(items[:max], ", ") + fmt.Sprintf(", +%d more", len(items)-max)
		}
		return strings.Join(items, ", ")
	}

	line("root", r.Root)
	var langs []string
	for _, l := range r.Languages {
		langs = append(langs, fmt.Sprintf("%s (%d)", l.Name, l.Files))
	}
	line("languages", list(langs))
	line("manifests", list(r.Manifests))
	for _, c := range Categories {
		var ts []string
		for _, t := range r.Tools {
			if t.Category == c {
				ts = append(ts, fmt.Sprintf("%s (%s)", t.Name, t.Evidence))
			}
		}
		line(c, list(ts))
	}
	line("commands", list(r.Commands))
	line("ci", list(r.CI))
	var afs []string
	for _, a := range r.AgentFiles {
		s := a.Path
		if a.Lines > 0 {
			s += fmt.Sprintf(" (%d lines)", a.Lines)
		}
		if a.Note != "" {
			s += ": " + a.Note
		}
		afs = append(afs, s)
	}
	if len(afs) == 0 {
		line("agent files", "—")
	} else {
		line("agent files", strings.Join(afs, "; "))
	}
	switch {
	case len(r.Knowledge.Missing) == 0:
		line("knowledge", "adopted → run `./verify`")
	case len(r.Knowledge.Present) == 0:
		line("knowledge", "none → run `pok adopt "+r.Root+"`")
	default:
		line("knowledge", "partial, missing "+strings.Join(r.Knowledge.Missing, ", ")+" → run `pok adopt` (never overwrites)")
	}
}
