// Package private keeps what Signalbox has on disk to the user who runs it: it
// creates private files, and it says why a file or a directory is refused.
//
// Section 2.3 of tasks/store-schema-v1/spec.md has the rule and section 3.4 the
// messages.
package private

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

const (
	// DirMode is the mode of every directory of Signalbox.
	DirMode fs.FileMode = 0o700
	// FileMode is the mode of every file of Signalbox.
	FileMode fs.FileMode = 0o600

	// NotUsed ends the message about something that only a person can put right.
	NotUsed = "; signalbox does not use it"
	// Elsewhere says how a person chooses another place.
	Elsewhere = "with --data-dir or SIGNALBOX_HOME"
)

// A RefusedError says why Signalbox does not use a path.
type RefusedError struct {
	Path   string
	Reason string
}

func (e *RefusedError) Error() string { return e.Path + " " + e.Reason }

// NotKept is the refusal of something new at path that is not private although
// it was made so. FAT, for example, ignores a chmod, so the command in the
// message of CheckDir and CheckFile would not help.
func NotKept(path string) error {
	return &RefusedError{Path: path, Reason: "cannot be private, because the file system there does not " +
		"keep permissions; choose a place on another file system " + Elsewhere}
}

// CheckDir returns a *RefusedError unless path is a directory of the user uid
// with mode 0700. info comes from os.Lstat.
func CheckDir(path string, info fs.FileInfo, uid int) error {
	return check(path, info, uid, fs.ModeDir|DirMode, "a directory")
}

// CheckFile returns a *RefusedError unless path is a regular file of the user
// uid with mode 0600. info comes from os.Lstat.
func CheckFile(path string, info fs.FileInfo, uid int) error {
	return check(path, info, uid, FileMode, "a regular file")
}

func check(path string, info fs.FileInfo, uid int, want fs.FileMode, typeName string) error {
	reason := ""
	switch owner, known := info.Sys().(*syscall.Stat_t); {
	case info.Mode().Type() == fs.ModeSymlink:
		reason = "is a symbolic link" + NotUsed
	case info.Mode().Type() != want.Type():
		reason = "is not " + typeName + NotUsed
	case !known || int(owner.Uid) != uid:
		reason = "belongs to another user" + NotUsed
	case info.Mode().Perm() != want.Perm():
		// Without a bit of the owner the daemon could not work with it.
		reason = fmt.Sprintf("has mode %04o, but it must be %04o; run: chmod %o %s",
			info.Mode().Perm(), want.Perm(), want.Perm(), shellWord(path))
	default:
		return nil
	}
	return &RefusedError{Path: path, Reason: reason}
}

// shellWord returns path in a form that a shell reads as one word. A path of
// plain characters stays as it is.
func shellWord(path string) string {
	const plain = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._-+,:@%="
	if strings.Trim(path, plain) == "" {
		return path
	}
	return "'" + strings.ReplaceAll(path, "'", `'\''`) + "'"
}

// CreateFile makes an empty file that only the user uid can read and write. The
// error is an fs.ErrExist if path exists, also as a symbolic link. It is a
// *RefusedError if the new file is not private. The file then stays.
func CreateFile(path string, uid int) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, FileMode)
	if err != nil {
		return err
	}
	// The umask can have taken bits away. Whether this works is checked below.
	_ = file.Chmod(FileMode)
	if err := file.Close(); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if CheckFile(path, info, uid) != nil {
		return NotKept(path)
	}
	return nil
}
