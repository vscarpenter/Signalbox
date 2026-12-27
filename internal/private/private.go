// Package private keeps what Signalbox has on disk to the user who runs it.
package private

import "io/fs"

const (
	// DirMode is the mode of every directory of Signalbox.
	DirMode fs.FileMode = 0o700
	// FileMode is the mode of every file of Signalbox.
	FileMode fs.FileMode = 0o600
)

// A RefusedError says why Signalbox does not use a path.
type RefusedError struct {
	Path   string
	Reason string
}

func (e *RefusedError) Error() string { return e.Path + " " + e.Reason }

// CheckFile is a stub.
func CheckFile(path string, info fs.FileInfo, uid int) error { return nil }

// CreateFile is a stub.
func CreateFile(path string, uid int) error { return nil }
