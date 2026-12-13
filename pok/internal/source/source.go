// Package source knows which files in a project are source code: the
// language of each extension, the directories that never hold the
// project's own code, and how test files are named.
package source

import (
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Languages maps file extensions to language names.
var Languages = map[string]string{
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

// SkipDirs are never descended into: dependencies, build output, caches, VCS,
// and test fixtures (testdata/ holds sample projects, not the project itself).
var SkipDirs = map[string]bool{
	"testdata": true,
	".git":     true, ".hg": true, ".svn": true, "node_modules": true, "vendor": true,
	"target": true, "dist": true, "build": true, "out": true, ".venv": true, "venv": true,
	"__pycache__": true, ".mypy_cache": true, ".pytest_cache": true, ".ruff_cache": true,
	".tox": true, ".next": true, ".nuxt": true, ".turbo": true, ".gradle": true,
	".idea": true, ".vscode": true, "bin": true, "obj": true, "coverage": true,
	".terraform": true, "Pods": true, ".dart_tool": true, "_build": true, "deps": true,
}

// testRe matches test files and files in test directories, across languages.
var testRe = regexp.MustCompile(`(^|/)(tests?|__tests__|spec)/|_test\.(go|py)$|(^|/)test_[^/]*\.py$|\.(test|spec)\.[cm]?[jt]sx?$|_spec\.rb$|Tests?\.(java|cs|kt)$`)

// IsTest reports whether rel, a slash-separated path, is a test file.
func IsTest(rel string) bool { return testRe.MatchString(rel) }

// Language returns the language of rel, or "".
func Language(rel string) string { return Languages[strings.ToLower(path.Ext(rel))] }

// Files lists the non-test source files under root, as slash-separated
// paths relative to root. It skips SkipDirs and hidden directories.
func Files(root string) []string {
	var out []string
	_ = filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			if p != root && (SkipDirs[e.Name()] || strings.HasPrefix(e.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if Language(rel) != "" && !IsTest(rel) {
			out = append(out, rel)
		}
		return nil
	})
	return out
}
