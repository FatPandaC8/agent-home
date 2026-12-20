package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
)

var DefaultManifest = []string{
	"verify",
	"templates/engineering/verify",
	"pok/verify_engine_test.go",
	"pok/internal/harness/",
	"pok/internal/progress/",
	"pok/main.go",
	"progress/protected.yaml",
	"progress/tasks.yaml",
	"policies/",
	".github/workflows/verify.yml",
	"AGENTS.md",
	"INSTALL.md",
	".agents/tool-approval.yaml",
	"rules/",
	"progress/plans/",
	".git/hooks/pre-commit",
	".git/hooks/pre-push",
}

type snapshot struct {
	Hashes   map[string]string `json:"hashes"`
	Prefixes []string          `json:"prefixes,omitempty"`
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Capture writes the protected-file hash manifest to stateDir.
func Capture(root, stateDir string, extra []string) error {
	paths := append([]string{}, DefaultManifest...)
	paths = append(paths, extra...)
	seen := map[string]bool{}
	s := snapshot{Hashes: map[string]string{}}
	prefixSeen := map[string]bool{}
	for _, rel := range paths {
		full := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Stat(full)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if info.IsDir() {
			prefixSeen[filepath.ToSlash(rel)] = true
			err = filepath.Walk(full, func(p string, i os.FileInfo, err error) error {
				if err != nil || i.IsDir() {
					return err
				}
				rel2, e := filepath.Rel(root, p)
				if e != nil {
					return e
				}
				rel2 = filepath.ToSlash(rel2)
				if seen[rel2] {
					return nil
				}
				h, e := hashFile(p)
				if e == nil {
					s.Hashes[rel2] = h
					seen[rel2] = true
				}
				return e
			})
		} else {
			prefixSeen[filepath.ToSlash(rel)] = true
			h, e := hashFile(full)
			if e == nil {
				s.Hashes[filepath.ToSlash(rel)] = h
				seen[rel] = true
			}
			err = e
		}
		if err != nil {
			return err
		}
	}
	keys := make([]string, 0, len(s.Hashes))
	for k := range s.Hashes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	prefixes := make([]string, 0, len(prefixSeen))
	for k := range prefixSeen {
		prefixes = append(prefixes, k)
	}
	sort.Strings(prefixes)
	ordered := snapshot{Hashes: map[string]string{}, Prefixes: prefixes}
	for _, k := range keys {
		ordered.Hashes[k] = s.Hashes[k]
	}
	b, err := json.MarshalIndent(ordered, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stateDir, "referee.json"), b, 0o600)
}

// Check compares current protected files with the captured manifest.
func Check(root, stateDir string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(stateDir, "referee.json"))
	if err != nil {
		return nil, err
	}
	var s snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	current := map[string]string{}
	for _, prefix := range s.Prefixes {
		full := filepath.Join(root, filepath.FromSlash(prefix))
		info, err := os.Stat(full)
		if err == nil && info.IsDir() {
			_ = filepath.Walk(full, func(p string, i os.FileInfo, err error) error {
				if err == nil && !i.IsDir() {
					if rel, e := filepath.Rel(root, p); e == nil {
						if h, e := hashFile(p); e == nil {
							current[filepath.ToSlash(rel)] = h
						}
					}
				}
				return err
			})
		} else if err == nil {
			if h, e := hashFile(full); e == nil {
				current[filepath.ToSlash(prefix)] = h
			}
		}
	}
	keys := make([]string, 0, len(s.Hashes)+len(current))
	seen := map[string]bool{}
	for k := range s.Hashes {
		keys = append(keys, k)
		seen[k] = true
	}
	for k := range current {
		if !seen[k] {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var changed []string
	for _, rel := range keys {
		if current[rel] != s.Hashes[rel] {
			changed = append(changed, rel)
		}
	}
	return changed, nil
}
