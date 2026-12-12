package scan

import (
	"bytes"
	"strings"
	"testing"
)

func scanFixture(t *testing.T, name string) *Result {
	t.Helper()
	r, err := Scan("../../../testdata/scan/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func hasTool(r *Result, cat, name, evidence string) bool {
	for _, tl := range r.Tools {
		if tl.Category == cat && tl.Name == name && (evidence == "" || tl.Evidence == evidence) {
			return true
		}
	}
	return false
}

func TestPython(t *testing.T) {
	r := scanFixture(t, "python-pytest")
	if len(r.Languages) != 1 || r.Languages[0] != (Language{"Python", 3}) {
		t.Errorf("languages = %v", r.Languages)
	}
	for _, w := range []struct{ cat, name, ev string }{
		{Build, "uv", "uv.lock"},
		{Test, "pytest", "pyproject.toml"}, // from dev dependency group, found before conftest.py
		{Types, "mypy", "pyproject.toml"},
		{Lint, "ruff", "pyproject.toml"},
		{Format, "ruff", "pyproject.toml"},
	} {
		if !hasTool(r, w.cat, w.name, w.ev) {
			t.Errorf("missing %s %s (%s); tools = %v", w.cat, w.name, w.ev, r.Tools)
		}
	}
	if len(r.Knowledge.Present) != 0 {
		t.Errorf("knowledge present = %v", r.Knowledge.Present)
	}
}

func TestNode(t *testing.T) {
	r := scanFixture(t, "node-vitest")
	if !r.HasLanguage("TypeScript") || r.HasLanguage("JavaScript") && r.Languages[0].Name != "TypeScript" {
		t.Errorf("languages = %v", r.Languages)
	}
	for _, l := range r.Languages {
		if l.Name == "JavaScript" && l.Files != 1 { // eslint.config.js only; node_modules skipped
			t.Errorf("node_modules was not skipped: %v", r.Languages)
		}
	}
	for _, w := range []struct{ cat, name string }{
		{Build, "pnpm"}, {Test, "vitest"}, {Lint, "eslint"}, {Format, "prettier"}, {Types, "tsc"},
	} {
		if !hasTool(r, w.cat, w.name, "") {
			t.Errorf("missing %s %s; tools = %v", w.cat, w.name, r.Tools)
		}
	}
	want := "pnpm lint, pnpm test, pnpm typecheck"
	if got := strings.Join(r.Commands, ", "); got != want {
		t.Errorf("commands = %q, want %q", got, want)
	}
}

func TestGo(t *testing.T) {
	r := scanFixture(t, "go-module")
	for _, w := range []struct{ cat, name string }{
		{Build, "go build"}, {Types, "go build"}, {Test, "go test"}, {Format, "gofmt"}, {Lint, "go vet"}, {Lint, "golangci-lint"}, {Build, "make"},
	} {
		if !hasTool(r, w.cat, w.name, "") {
			t.Errorf("missing %s %s; tools = %v", w.cat, w.name, r.Tools)
		}
	}
	if got := strings.Join(r.Commands, ", "); got != "make lint, make test" {
		t.Errorf("commands = %q", got)
	}
}

func TestPolyglot(t *testing.T) {
	r := scanFixture(t, "polyglot-with-ci")
	for _, l := range []string{"Rust", "TypeScript", "Shell"} {
		if !r.HasLanguage(l) {
			t.Errorf("missing language %s: %v", l, r.Languages)
		}
	}
	if strings.Join(r.Manifests, ",") != "api/Cargo.toml,web/package.json" {
		t.Errorf("manifests = %v", r.Manifests)
	}
	if !hasTool(r, Test, "jest", "web/package.json") || !hasTool(r, Lint, "clippy", "api/Cargo.toml") {
		t.Errorf("nested manifests not inspected: %v", r.Tools)
	}
	if len(r.CI) != 1 || r.CI[0] != ".github/workflows/ci.yml" {
		t.Errorf("ci = %v", r.CI)
	}
	if len(r.AgentFiles) != 2 {
		t.Fatalf("agent files = %v", r.AgentFiles)
	}
	for _, a := range r.AgentFiles {
		if a.Note == "" {
			t.Errorf("%s should be flagged: %+v", a.Path, a)
		}
	}
	if len(r.Knowledge.Present) != 1 || r.Knowledge.Present[0] != "AGENTS.md" {
		t.Errorf("knowledge = %+v", r.Knowledge)
	}
}

func TestWriteText(t *testing.T) {
	var buf bytes.Buffer
	WriteText(&buf, scanFixture(t, "polyglot-with-ci"))
	out := buf.String()
	for _, want := range []string{
		"languages     ",
		"test          cargo test (api/Cargo.toml), jest (web/package.json)",
		"architecture  —",
		"ci            .github/workflows/ci.yml",
		"over 60 lines: move detail into project knowledge; CLAUDE.md (81 lines): agent-specific",
		"AGENTS.md (71 lines): over 60 lines",
		"knowledge     partial, missing verify,",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

// The repository's own scan must ignore testdata/ fixtures and honour a
// custom knowledge directory.
func TestSkipsFixturesAndCustomKnowledgeDir(t *testing.T) {
	r, err := ScanWith("../../..", "docs")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Languages) != 1 || r.Languages[0].Name != "Go" {
		t.Errorf("fixture languages leaked into the scan: %v", r.Languages)
	}
	for _, m := range r.Manifests {
		if strings.HasPrefix(m, "testdata/") {
			t.Errorf("fixture manifest leaked: %s", m)
		}
	}
	if len(r.Knowledge.Missing) != 0 {
		t.Errorf("knowledge missing = %v", r.Knowledge.Missing)
	}
}
