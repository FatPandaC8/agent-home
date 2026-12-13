package diffcheck

import (
	"encoding/json"
	"path"
	"regexp"
	"strings"
)

// manifests maps a dependency manifest's file name to the function that
// lists the dependency names it declares.
var manifests = map[string]func(string) []string{
	"go.mod":         goModDeps,
	"package.json":   packageJSONDeps,
	"Cargo.toml":     cargoDeps,
	"pyproject.toml": pyprojectDeps,
}

func depsParser(p string) func(string) []string {
	base := path.Base(p)
	if f, ok := manifests[base]; ok {
		return f
	}
	if strings.HasPrefix(base, "requirements") && strings.HasSuffix(base, ".txt") {
		return requirementsDeps
	}
	return nil
}

// goModDeps lists the direct requirements of a go.mod.
func goModDeps(s string) []string {
	var out []string
	block := false
	for _, l := range strings.Split(s, "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) == 0:
		case block && f[0] == ")":
			block = false
		case f[0] == "require" && len(f) > 1 && f[1] == "(":
			block = true
		case block && !strings.Contains(l, "// indirect"):
			out = append(out, f[0])
		case f[0] == "require" && len(f) > 1 && !strings.Contains(l, "// indirect"):
			out = append(out, f[1])
		}
	}
	return out
}

func packageJSONDeps(s string) []string {
	var p map[string]json.RawMessage
	if json.Unmarshal([]byte(s), &p) != nil {
		return nil
	}
	var out []string
	for _, k := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"} {
		var m map[string]string
		if json.Unmarshal(p[k], &m) == nil {
			for name := range m {
				out = append(out, name)
			}
		}
	}
	return out
}

var pyNameRe = regexp.MustCompile(`^\s*["']?([A-Za-z0-9][A-Za-z0-9._-]*)`)

func requirementsDeps(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(strings.SplitN(l, "#", 2)[0])
		if l == "" || strings.HasPrefix(l, "-") {
			continue
		}
		if m := pyNameRe.FindStringSubmatch(l); m != nil {
			out = append(out, strings.ToLower(m[1]))
		}
	}
	return out
}

var (
	tomlSectionRe = regexp.MustCompile(`^\s*\[+([^\]]+)\]+\s*$`)
	tomlKeyRe     = regexp.MustCompile(`^\s*([A-Za-z0-9_.-]+)\s*=`)
	quotedRe      = regexp.MustCompile(`["']([A-Za-z0-9][A-Za-z0-9._-]*)`)
)

// cargoDeps lists the keys of every [*dependencies] table, and the names in
// [dependencies.<name>] headers.
func cargoDeps(s string) []string {
	var out []string
	section := ""
	for _, l := range strings.Split(s, "\n") {
		if m := tomlSectionRe.FindStringSubmatch(l); m != nil {
			section = m[1]
			if i := strings.LastIndex(section, "dependencies."); i >= 0 {
				out = append(out, section[i+len("dependencies."):])
			}
			continue
		}
		if strings.HasSuffix(section, "dependencies") {
			if m := tomlKeyRe.FindStringSubmatch(l); m != nil {
				out = append(out, m[1])
			}
		}
	}
	return out
}

// pyprojectDeps lists PEP 621 dependencies (the project.dependencies array
// and optional-dependencies) and Poetry dependency tables.
func pyprojectDeps(s string) []string {
	var out []string
	section, inArray := "", false
	for _, l := range strings.Split(s, "\n") {
		if m := tomlSectionRe.FindStringSubmatch(l); m != nil && !inArray {
			section = m[1]
			continue
		}
		switch {
		case inArray:
			for _, m := range quotedRe.FindAllStringSubmatch(l, -1) {
				out = append(out, strings.ToLower(m[1]))
			}
			if strings.Contains(l, "]") {
				inArray = false
			}
		case section == "project" && strings.HasPrefix(strings.TrimSpace(l), "dependencies"),
			section == "project.optional-dependencies" && strings.Contains(l, "["):
			rest := l[strings.Index(l, "=")+1:]
			for _, m := range quotedRe.FindAllStringSubmatch(rest, -1) {
				out = append(out, strings.ToLower(m[1]))
			}
			inArray = strings.Contains(rest, "[") && !strings.Contains(rest, "]")
		case strings.HasSuffix(section, "dependencies") && strings.HasPrefix(section, "tool."):
			if m := tomlKeyRe.FindStringSubmatch(l); m != nil && m[1] != "python" {
				out = append(out, strings.ToLower(m[1]))
			}
		}
	}
	return out
}
