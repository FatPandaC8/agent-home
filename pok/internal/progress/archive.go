package progress

import (
	"errors"
	"os"
	"path"
	"path/filepath"

	"github.com/FatPandaC8/agent-home/pok/internal/cli"
)

// ArchiveDir holds finished work, relative to the progress directory. It
// keeps tasks.yaml and plans/ short; the archived proofs still run.
const ArchiveDir = "archive"

// ArchivePath is the archived task list under progressDir.
func ArchivePath(progressDir string) string { return path.Join(progressDir, ArchiveDir, FileName) }

// LoadArchive reads the archived task list. A missing archive is empty.
// Every archived task must be done.
func LoadArchive(root, progressDir string) (*File, []cli.Finding) {
	rel := ArchivePath(progressDir)
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); errors.Is(err, os.ErrNotExist) {
		return &File{path: rel, lines: map[string]int{}, archive: true}, nil
	}
	f, fs := Load(root, rel)
	if f == nil {
		return nil, fs
	}
	f.archive = true
	for _, t := range f.Tasks {
		if t.Status != Done {
			fs = append(fs, cli.Finding{File: rel, Line: f.lines[t.ID], Problem: t.ID + ": archived but " + t.Status,
				Fix: "move it back to " + FileName + "; only done tasks are archived"})
		}
	}
	return f, fs
}

// TakeDone removes the done tasks from f and returns them in order.
func (f *File) TakeDone() []Task {
	var done, rest []Task
	for _, t := range f.Tasks {
		if t.Status == Done {
			done = append(done, t)
		} else {
			rest = append(rest, t)
		}
	}
	f.Tasks = rest
	if f.Tasks == nil {
		f.Tasks = []Task{}
	}
	return done
}
