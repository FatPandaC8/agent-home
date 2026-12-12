package knowledge

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
	"github.com/FatPandaC8/agent-home/pok/internal/markdown"
)

// AgentSpecificFiles are instruction files read by one particular agent.
// A project keeps one agent-neutral entry point (AGENTS.md); these may exist
// only as short pointers to it, so instructions never fork per agent.
var AgentSpecificFiles = []string{
	"CLAUDE.md",
	"GEMINI.md",
	".cursorrules",
	".windsurfrules",
	".clinerules",
	".github/copilot-instructions.md",
}

// pointerMaxLines bounds an agent-specific file that only redirects to AGENTS.md.
const pointerMaxLines = 10

// CheckEntryPoint validates AGENTS.md (exists, short, working links) and
// that agent-specific instruction files are mere pointers to it.
func CheckEntryPoint(r *markdown.Resolver) []cli.Finding {
	d, err := r.Load(EntryPoint)
	if err != nil {
		return []cli.Finding{{File: EntryPoint, Problem: "missing agent entry point",
			Fix: "run `pok adopt` or copy templates/engineering/AGENTS.md"}}
	}
	var out []cli.Finding
	if n := len(d.Lines); n > EntryPointMaxLines {
		out = append(out, cli.Finding{File: EntryPoint, Line: EntryPointMaxLines + 1,
			Problem: fmt.Sprintf("%d lines, limit is %d", n, EntryPointMaxLines),
			Fix:     "keep AGENTS.md a map: move detail into project-knowledge/ and link to it"})
	}
	out = append(out, r.CheckLinks(d)...)
	out = append(out, markdown.CheckFences(d)...)

	for _, name := range AgentSpecificFiles {
		b, err := os.ReadFile(filepath.Join(r.Root, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		lines := bytes.Count(bytes.TrimRight(b, "\n"), []byte("\n")) + 1
		if lines > pointerMaxLines || !bytes.Contains(b, []byte(EntryPoint)) {
			out = append(out, cli.Finding{File: name,
				Problem: "agent-specific instructions diverge from " + EntryPoint,
				Fix:     fmt.Sprintf("move the content into %s and leave at most %d lines pointing to it", EntryPoint, pointerMaxLines)})
		}
	}
	return out
}
