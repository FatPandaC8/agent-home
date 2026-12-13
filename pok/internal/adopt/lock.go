package adopt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// LockFile records, for each template path that pok installed, a hash of
// the content it installed. pok adopt update compares it with the project
// file to tell a local edit from an old template version.
const LockFile = "progress/template.lock"

const lockHeader = "# Written by pok adopt and pok adopt update: the template content each path had\n" +
	"# when pok last installed it. Commit it. Remove a line to stop tracking that path.\n"

// Lock maps a project path to "sha256:<hex>" of its installed content.
type Lock map[string]string

type lockFile struct {
	Files Lock `yaml:"files"`
}

// ReadLock reads Target's lock. A missing lock is empty.
func ReadLock(target string) (Lock, error) {
	b, err := os.ReadFile(filepath.Join(target, filepath.FromSlash(LockFile)))
	if errors.Is(err, fs.ErrNotExist) {
		return Lock{}, nil
	}
	if err != nil {
		return nil, err
	}
	var lf lockFile
	if err := yaml.Unmarshal(b, &lf); err != nil {
		return nil, fmt.Errorf("%s: %v: fix it or delete it to start tracking again", LockFile, err)
	}
	if lf.Files == nil {
		lf.Files = Lock{}
	}
	return lf.Files, nil
}

// write saves the lock under target.
func (l Lock) write(target string) error {
	var buf bytes.Buffer
	buf.WriteString(lockHeader)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(lockFile{Files: l}); err != nil {
		return err
	}
	dst := filepath.Join(target, filepath.FromSlash(LockFile))
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, buf.Bytes(), 0o644)
}

// digest hashes the part of a file that pok owns: for verify, the engine
// from EngineMarker on; for other files, all of it.
func digest(rel string, b []byte) string {
	if rel == "verify" {
		if i := bytes.Index(b, []byte(EngineMarker)); i >= 0 {
			b = b[i:]
		}
	}
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}
