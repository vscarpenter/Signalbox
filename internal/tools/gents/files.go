package main

import (
	"errors"
	"os"
	"path/filepath"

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
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name()) // after the rename there is nothing to remove
	_, err = temp.Write(content)
	// CreateTemp makes a file that only its owner can read.
	if err := errors.Join(err, temp.Chmod(0o644), temp.Close()); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}

// driftError is a stub.
type driftError struct{ line int }

func (e *driftError) Error() string { return "" }

// check is a stub.
func check(path string, registry domain.WireRegistry) error { return nil }

// compare is a stub.
func compare(path string, committed, generated []byte) error { return nil }
