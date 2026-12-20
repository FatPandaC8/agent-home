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
	"progress/tasks.yaml",
	"progress/protected.yaml",
	"policies/",
	".github/workflows/verify.yml",
	"AGENTS.md",
}

type snapshot struct {
	Hashes map[string]string `json:"hashes"`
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
	ordered := snapshot{Hashes: map[string]string{}}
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
	keys := make([]string, 0, len(s.Hashes))
	for k := range s.Hashes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var changed []string
	for _, rel := range keys {
		full := filepath.Join(root, filepath.FromSlash(rel))
		h, err := hashFile(full)
		if os.IsNotExist(err) || err != nil || h != s.Hashes[rel] {
			changed = append(changed, rel)
		}
	}
	return changed, nil
}
