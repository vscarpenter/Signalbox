package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// generate writes the TypeScript types of a registry to path. When it fails,
// the file at path is what it was.
func generate(path string, registry domain.WireRegistry) error {
	content, err := typeScript(registry)
	if err != nil {
		return err
	}
	return replaceFile(path, content)
}

// replaceFile puts content at path by a rename, so that a reader finds the old
// file or the whole new one.
func replaceFile(path string, content []byte) error {
	// A kill can leave this file behind, so .gitignore has a pattern for its name.
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	return fillAndRename(temp, content, path)
}

// fillAndRename writes content to the open file temp and renames it to path. When
// it fails, temp is removed and the file at path is what it was.
func fillAndRename(temp *os.File, content []byte, path string) error {
	defer os.Remove(temp.Name()) // after the rename there is nothing to remove
	_, err := temp.Write(content)
	// CreateTemp makes a file that only its owner can read.
	if err := errors.Join(err, temp.Chmod(0o644), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

// check compares the file at path with what generate writes now, and returns a
// driftError when they differ. It does not change the file.
func check(path string, registry domain.WireRegistry) error {
	dir, err := os.MkdirTemp("", "gents-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	fresh := filepath.Join(dir, filepath.Base(path))
	if err := generate(fresh, registry); err != nil {
		return err
	}
	generated, err := os.ReadFile(fresh)
	if err != nil {
		return err
	}
	committed, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return compare(path, committed, generated)
}

// driftError says where a committed file is not what the Go types give.
type driftError struct {
	path                 string
	line                 int    // the first one that differs, counted from 1
	committed, generated string // that line on each side, as lineAt shows it
}

func (e *driftError) Error() string {
	return fmt.Sprintf(`%s differs from the Go types at line %d: the file has %s, the Go types give %s; run "make gen" and commit the file`,
		e.path, e.line, e.committed, e.generated)
}

func compare(path string, committed, generated []byte) error {
	if bytes.Equal(committed, generated) {
		return nil
	}
	have, want := strings.Split(string(committed), "\n"), strings.Split(string(generated), "\n")
	// The texts differ, so this stops before both ends are reached.
	i := 0
	for i < len(have) && i < len(want) && have[i] == want[i] {
		i++
	}
	return &driftError{path: path, line: i + 1, committed: lineAt(have, i), generated: lineAt(want, i)}
}

// lineAt returns a line in quotes, which show a space or a "\r" at its end.
func lineAt(lines []string, i int) string {
	if i >= len(lines) {
		return "no such line"
	}
	return strconv.Quote(lines[i])
}
