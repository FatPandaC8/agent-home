package adopt

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// Catalog names a short vetted default for each engineering stage.
var Catalog = map[string]map[string]string{
	"Go": {
		"format": "gofmt",
		"lint":   "go vet",
		"types":  "go build",
		"test":   "go test",
	},
	"JavaScript": {
		"format": "prettier",
		"lint":   "eslint",
		"types":  "tsc",
		"test":   "the project's test runner",
	},
	"Python": {
		"format": "ruff format",
		"lint":   "ruff check",
		"types":  "mypy",
		"test":   "pytest",
	},
}

// WriteApproval records a human-approved tool set. The verify config stays
// protected and normal agent flow can only propose tools.
func WriteApproval(root string, tools []string) ([]cli.Finding, error) {
	if len(tools) == 0 {
		return []cli.Finding{{File: ".agents/tool-approval.yaml", Problem: "no tool set supplied",
			Fix: "pass --tool format=gofmt and repeat for each chosen stage"}}, nil
	}
	dir := filepath.Join(root, ".agents")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("# Human-approved tool set. Normal agent flow cannot change this file.\n")
	b.WriteString("tools:\n")
	for _, tool := range tools {
		fmt.Fprintf(&b, "  - %q\n", strings.TrimSpace(tool))
	}
	path := filepath.Join(dir, "tool-approval.yaml")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return nil, err
	}
	return nil, nil
}

// CatalogText prints one compact catalog entry.
func CatalogText(w io.Writer) {
	for _, language := range []string{"Go", "JavaScript", "Python"} {
		fmt.Fprintf(w, "%s:", language)
		for _, stage := range []string{"format", "lint", "types", "test"} {
			fmt.Fprintf(w, " %s=%s;", stage, Catalog[language][stage])
		}
		fmt.Fprintln(w)
	}
}
