// Package datadir finds, creates and locks the directory that holds everything
// Signalbox keeps on disk, and tells other commands where its daemon listens.
//
// The daemon holds the directory for as long as it runs:
//
//	path, err := datadir.Resolve(flagValue)
//	// ...
//	dir, err := datadir.Open(path, clock.System())
//	// ...
//	defer dir.Close()
//
// Every other command calls Resolve and ReadRuntime, which create nothing.
//
// Section 2 of tasks/store-schema-v1/spec.md fixes the names, the modes and the
// order of the sources, and section 3.4 the messages of a refusal.
package datadir

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

const (
	// HomeVariable is the environment variable with the path of the data
	// directory. It names the directory itself, not its parent.
	HomeVariable = "SIGNALBOX_HOME"

	defaultName = ".signalbox"
	lockName    = "signalbox.lock"

	dirMode  fs.FileMode = 0o700
	fileMode fs.FileMode = 0o600
	// othersMode has the permission bits of everybody but the owner.
	othersMode fs.FileMode = 0o077
)

// Resolve returns the absolute path of the data directory: flagValue, else
// SIGNALBOX_HOME, else .signalbox in the home directory. An empty value counts
// as not given. Resolve creates nothing.
func Resolve(flagValue string) (string, error) {
	path := cmp.Or(flagValue, os.Getenv(HomeVariable))
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the data directory without %s: %w", HomeVariable, err)
		}
		path = filepath.Join(home, defaultName)
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("find the data directory: %w", err)
	}
	if err := checkGuard(path); err != nil {
		return "", err
	}
	return path, nil
}

// Dir is a data directory that this process holds. The lock lasts until Close
// or the end of the process, so keep the Dir reachable while the daemon runs.
// Its methods are for one goroutine at a time.
type Dir struct {
	path      string
	lock      *os.File
	startedAt time.Time
}

// A RefusedError says why Open does not use a path. Nothing on disk has changed.
type RefusedError struct {
	Path   string
	Reason string
}

func (e *RefusedError) Error() string { return e.Path + " " + e.Reason }

// A LockHeldError says that another daemon has the directory open.
type LockHeldError struct {
	Dir string
}

func (e *LockHeldError) Error() string { return "another signalbox daemon is using " + e.Dir }

// Open creates the directory with mode 0700 if it is missing, takes its lock and
// removes the runtime file that a crash left. path is absolute, as Resolve
// returns it, and its parent exists. The time of the call is the start time that
// WriteRuntime stores.
//
// The error is a *RefusedError for a symbolic link, something that is not a
// directory, a directory of another user, or one that is open to others. Open
// never changes the mode of a directory that exists. The error is a
// *LockHeldError while another Dir has the lock, in this process or in another.
func Open(path string, clk clock.Clock) (*Dir, error) {
	return open(path, clk, os.Geteuid())
}

// open is Open for the user with the id uid.
func open(path string, clk clock.Clock, uid int) (*Dir, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("the data directory %q is not an absolute path", path)
	}
	// With a slash at the end, Lstat follows a symbolic link.
	path = filepath.Clean(path)
	if err := checkGuard(path); err != nil {
		return nil, err
	}
	if err := createOrCheck(path, uid); err != nil {
		return nil, err
	}
	lock, err := takeLock(path)
	if err != nil {
		return nil, err
	}
	dir := &Dir{path: path, lock: lock, startedAt: clk.Now()}
	if err := dir.RemoveRuntime(); err != nil {
		return nil, errors.Join(err, dir.Close())
	}
	return dir, nil
}

// Path returns the absolute path of the directory.
func (d *Dir) Path() string { return d.path }

// Close releases the lock. It leaves the runtime file alone: call RemoveRuntime
// first.
func (d *Dir) Close() error { return d.lock.Close() }

// createOrCheck makes sure that path is a private directory of the user uid.
func createOrCheck(path string, uid int) error {
	createErr := os.Mkdir(path, dirMode)
	if createErr == nil {
		// The umask can have taken bits away.
		return os.Chmod(path, dirMode)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("create the data directory: %w", createErr)
	}
	if reason := refusal(path, info, uid); reason != "" {
		return &RefusedError{Path: path, Reason: reason}
	}
	return nil
}

// refusal says why the daemon of the user uid does not use an existing path. It
// returns "" for a path that is in order.
func refusal(path string, info fs.FileInfo, uid int) string {
	const notUsed = "; signalbox does not use it"
	switch owner, known := info.Sys().(*syscall.Stat_t); {
	case info.Mode().Type() == fs.ModeSymlink:
		return "is a symbolic link" + notUsed
	case !info.IsDir():
		return "is not a directory" + notUsed
	case !known || int(owner.Uid) != uid:
		return "belongs to another user" + notUsed
	case info.Mode()&othersMode != 0:
		return fmt.Sprintf("has mode %04o, but it must be %04o; run: chmod %o %s",
			info.Mode().Perm(), dirMode, dirMode, path)
	}
	return ""
}

// takeLock opens the lock file in dir and locks it. The kernel releases the lock
// when the file is closed, also by the death of the process, so nothing has to
// be cleaned up after a crash and no pid is needed to detect one.
func takeLock(dir string) (*os.File, error) {
	name := filepath.Join(dir, lockName)
	lock, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, fileMode)
	if err != nil {
		return nil, fmt.Errorf("open the lock file: %w", err)
	}
	err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if err == nil {
		return lock, nil
	}
	_ = lock.Close()
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, &LockHeldError{Dir: dir}
	}
	return nil, fmt.Errorf("lock %s: %w", name, err)
}

// pathGuard is set in tests only.
var pathGuard atomic.Pointer[func(path string) error]

// SetPathGuard makes Resolve and Open fail with the error that check returns for
// a path, until restore is called. Only tests may call it, and they do so through
// internal/testutil/homeguard.
func SetPathGuard(check func(path string) error) (restore func()) {
	before := pathGuard.Swap(&check)
	return func() { pathGuard.Store(before) }
}

func checkGuard(path string) error {
	if check := pathGuard.Load(); check != nil {
		return (*check)(path)
	}
	return nil
}
