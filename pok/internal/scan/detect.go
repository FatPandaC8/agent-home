package scan

import (
	"path"
	"strings"
)

// Categories of tooling, aligned with the verify stages plus build.
const (
	Build        = "build"
	Test         = "test"
	Format       = "format"
	Lint         = "lint"
	Types        = "types"
	Architecture = "architecture"
)

// Categories in display order.
var Categories = []string{Build, Test, Format, Lint, Types, Architecture}

type use struct{ tool, cat string }

// languages maps file extensions to language names.
var languages = map[string]string{
	".go": "Go", ".py": "Python", ".ts": "TypeScript", ".tsx": "TypeScript",
	".js": "JavaScript", ".jsx": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".rs": "Rust", ".java": "Java", ".kt": "Kotlin", ".kts": "Kotlin", ".scala": "Scala",
	".rb": "Ruby", ".php": "PHP", ".cs": "C#", ".fs": "F#", ".c": "C", ".h": "C",
	".cc": "C++", ".cpp": "C++", ".cxx": "C++", ".hpp": "C++", ".swift": "Swift",
	".m": "Objective-C", ".sh": "Shell", ".bash": "Shell", ".zsh": "Shell",
	".ex": "Elixir", ".exs": "Elixir", ".erl": "Erlang", ".dart": "Dart", ".lua": "Lua",
	".zig": "Zig", ".hs": "Haskell", ".ml": "OCaml", ".clj": "Clojure", ".r": "R",
	".jl": "Julia", ".sql": "SQL", ".tf": "Terraform", ".vue": "Vue", ".svelte": "Svelte",
}

// manifests are files that define a package or build.
var manifests = map[string][]use{
	"go.mod":           {{"go build", Build}, {"go test", Test}, {"gofmt", Format}, {"go vet", Lint}, {"go build", Types}},
	"pyproject.toml":   nil, // content rules below
	"setup.py":         {{"setuptools", Build}},
	"setup.cfg":        nil,
	"requirements.txt": nil,
	"Pipfile":          {{"pipenv", Build}},
	"package.json":     nil, // content rules below
	"deno.json":        {{"deno", Build}, {"deno test", Test}, {"deno fmt", Format}, {"deno lint", Lint}},
	"deno.jsonc":       {{"deno", Build}, {"deno test", Test}, {"deno fmt", Format}, {"deno lint", Lint}},
	"Cargo.toml":       {{"cargo", Build}, {"cargo test", Test}, {"rustfmt", Format}, {"clippy", Lint}, {"cargo check", Types}},
	"pom.xml":          {{"maven", Build}, {"maven surefire", Test}},
	"build.gradle":     {{"gradle", Build}, {"gradle test", Test}},
	"build.gradle.kts": {{"gradle", Build}, {"gradle test", Test}},
	"Gemfile":          {{"bundler", Build}},
	"composer.json":    {{"composer", Build}},
	"mix.exs":          {{"mix", Build}, {"mix test", Test}, {"mix format", Format}},
	"pubspec.yaml":     {{"dart pub", Build}, {"dart test", Test}, {"dart format", Format}, {"dart analyze", Lint}},
	"CMakeLists.txt":   {{"cmake", Build}},
	"Makefile":         {{"make", Build}},
	"GNUmakefile":      {{"make", Build}},
	"justfile":         {{"just", Build}},
	"Taskfile.yml":     {{"task", Build}},
}

// configs are tool configuration files, matched by base name.
var configs = map[string][]use{
	".golangci.yml": {{"golangci-lint", Lint}}, ".golangci.yaml": {{"golangci-lint", Lint}},
	".golangci.toml": {{"golangci-lint", Lint}}, "staticcheck.conf": {{"staticcheck", Lint}},
	".go-arch-lint.yml": {{"go-arch-lint", Architecture}},
	"uv.lock":           {{"uv", Build}}, "poetry.lock": {{"poetry", Build}},
	"ruff.toml": {{"ruff", Lint}, {"ruff", Format}}, ".ruff.toml": {{"ruff", Lint}, {"ruff", Format}},
	"mypy.ini": {{"mypy", Types}}, ".mypy.ini": {{"mypy", Types}}, "pyrightconfig.json": {{"pyright", Types}},
	"pytest.ini": {{"pytest", Test}}, "conftest.py": {{"pytest", Test}}, "tox.ini": {{"tox", Test}},
	".importlinter": {{"import-linter", Architecture}},
	"tsconfig.json": {{"tsc", Types}},
	"biome.json":    {{"biome", Lint}, {"biome", Format}}, "biome.jsonc": {{"biome", Lint}, {"biome", Format}},
	".eslintrc": {{"eslint", Lint}}, ".eslintrc.json": {{"eslint", Lint}}, ".eslintrc.js": {{"eslint", Lint}},
	".eslintrc.cjs": {{"eslint", Lint}}, ".eslintrc.yml": {{"eslint", Lint}}, ".eslintrc.yaml": {{"eslint", Lint}},
	".prettierrc": {{"prettier", Format}}, ".prettierrc.json": {{"prettier", Format}},
	".prettierrc.js": {{"prettier", Format}}, ".prettierrc.yml": {{"prettier", Format}},
	".prettierrc.yaml": {{"prettier", Format}}, ".prettierrc.cjs": {{"prettier", Format}},
	".dependency-cruiser.js": {{"dependency-cruiser", Architecture}}, ".dependency-cruiser.cjs": {{"dependency-cruiser", Architecture}},
	".dependency-cruiser.json": {{"dependency-cruiser", Architecture}},
	"pnpm-lock.yaml":           {{"pnpm", Build}}, "yarn.lock": {{"yarn", Build}}, "package-lock.json": {{"npm", Build}},
	"bun.lock": {{"bun", Build}}, "bun.lockb": {{"bun", Build}},
	"rustfmt.toml": {{"rustfmt", Format}}, ".rustfmt.toml": {{"rustfmt", Format}}, "clippy.toml": {{"clippy", Lint}},
	".rubocop.yml": {{"rubocop", Lint}}, ".rspec": {{"rspec", Test}},
	"phpunit.xml": {{"phpunit", Test}}, "phpunit.xml.dist": {{"phpunit", Test}}, "phpstan.neon": {{"phpstan", Types}},
	".shellcheckrc":           {{"shellcheck", Lint}},
	".pre-commit-config.yaml": {{"pre-commit", Lint}},
	".editorconfig":           {{"editorconfig", Format}},
	".swiftlint.yml":          {{"swiftlint", Lint}},
	".clang-format":           {{"clang-format", Format}}, ".clang-tidy": {{"clang-tidy", Lint}},
}

// configPrefixes match config files with variable extensions.
var configPrefixes = []struct {
	prefix string
	uses   []use
}{
	{"eslint.config.", []use{{"eslint", Lint}}},
	{"prettier.config.", []use{{"prettier", Format}}},
	{"vitest.config.", []use{{"vitest", Test}}},
	{"jest.config.", []use{{"jest", Test}}},
	{"playwright.config.", []use{{"playwright", Test}}},
}

// pyprojectSections map pyproject.toml tables to tools.
var pyprojectSections = []struct {
	section string
	uses    []use
}{
	{"[tool.ruff", []use{{"ruff", Lint}, {"ruff", Format}}},
	{"[tool.black", []use{{"black", Format}}},
	{"[tool.isort", []use{{"isort", Format}}},
	{"[tool.mypy", []use{{"mypy", Types}}},
	{"[tool.pyright", []use{{"pyright", Types}}},
	{"[tool.pytest", []use{{"pytest", Test}}},
	{"[tool.importlinter", []use{{"import-linter", Architecture}}},
	{"[tool.poetry", []use{{"poetry", Build}}},
	{"[tool.uv", []use{{"uv", Build}}},
	{"[tool.hatch", []use{{"hatch", Build}}},
}

// pythonRequirements map requirement names to tools.
var pythonRequirements = map[string][]use{
	"pytest": {{"pytest", Test}}, "ruff": {{"ruff", Lint}, {"ruff", Format}},
	"black": {{"black", Format}}, "mypy": {{"mypy", Types}}, "pyright": {{"pyright", Types}},
	"import-linter": {{"import-linter", Architecture}},
}

// nodePackages map npm dependency names to tools.
var nodePackages = map[string][]use{
	"vitest": {{"vitest", Test}}, "jest": {{"jest", Test}}, "mocha": {{"mocha", Test}},
	"@playwright/test": {{"playwright", Test}}, "cypress": {{"cypress", Test}},
	"eslint": {{"eslint", Lint}}, "prettier": {{"prettier", Format}},
	"typescript": {{"tsc", Types}}, "@biomejs/biome": {{"biome", Lint}, {"biome", Format}},
	"dependency-cruiser":       {{"dependency-cruiser", Architecture}},
	"eslint-plugin-boundaries": {{"eslint-plugin-boundaries", Architecture}},
}

// nodeScripts are package.json script names worth surfacing.
var nodeScripts = map[string]bool{
	"build": true, "test": true, "lint": true, "format": true, "fmt": true,
	"typecheck": true, "type-check": true, "check": true, "verify": true, "e2e": true,
}

// makeTargets are Makefile targets worth surfacing.
var makeTargets = nodeScripts

// isCI reports whether rel is a CI configuration file.
func isCI(rel string) bool {
	switch rel {
	case ".gitlab-ci.yml", ".circleci/config.yml", "Jenkinsfile", "azure-pipelines.yml",
		"bitbucket-pipelines.yml", ".travis.yml", ".drone.yml":
		return true
	}
	if strings.HasPrefix(rel, ".github/workflows/") || strings.HasPrefix(rel, ".buildkite/") {
		ext := path.Ext(rel)
		return ext == ".yml" || ext == ".yaml"
	}
	return false
}

// skipDirs are never descended into: dependencies, build output, caches, VCS,
// and test fixtures (testdata/ holds sample projects, not the project itself).
var skipDirs = map[string]bool{
	"testdata": true,
	".git":     true, ".hg": true, ".svn": true, "node_modules": true, "vendor": true,
	"target": true, "dist": true, "build": true, "out": true, ".venv": true, "venv": true,
	"__pycache__": true, ".mypy_cache": true, ".pytest_cache": true, ".ruff_cache": true,
	".tox": true, ".next": true, ".nuxt": true, ".turbo": true, ".gradle": true,
	".idea": true, ".vscode": true, "bin": true, "obj": true, "coverage": true,
	".terraform": true, "Pods": true, ".dart_tool": true, "_build": true, "deps": true,
}
