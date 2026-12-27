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
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/private"
)

const (
	// HomeVariable is the environment variable with the path of the data
	// directory. It names the directory itself, not its parent.
	HomeVariable = "SIGNALBOX_HOME"

	defaultName = ".signalbox"
	lockName    = "signalbox.lock"
)

// Resolve returns the absolute path of the data directory: flagValue, else
// SIGNALBOX_HOME, else .signalbox in the home directory. An empty value counts
// as not given. Resolve creates nothing.
//
// The error is a *RefusedError for a path that begins with "~". A shell does not
// expand it in --data-dir=~/x, and the path would be below the working directory.
func Resolve(flagValue string) (string, error) {
	path := cmp.Or(flagValue, os.Getenv(HomeVariable))
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the data directory without %s: %w", HomeVariable, err)
		}
		path = filepath.Join(home, defaultName)
	}
	if strings.HasPrefix(path, "~") {
		return "", &RefusedError{Path: path, Reason: `begins with "~", which signalbox does not expand; ` +
			"write the path in full, or put ./ before it for a directory with that name"}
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

// A RefusedError says why Resolve or Open does not use a path. Everything that
// was on disk is as before.
type RefusedError = private.RefusedError

// A LockHeldError says that another daemon has the directory open.
type LockHeldError struct {
	Dir string
}

func (e *LockHeldError) Error() string { return "another signalbox daemon is using " + e.Dir }

// Open creates the directory with mode 0700 if it is missing, takes its lock and
// removes the runtime file that a crash left. path is absolute, as Resolve
// returns it. The time of the call is the start time that WriteRuntime stores.
//
// errors.As finds a *RefusedError for a symbolic link, something that is not a
// directory, a directory of another user, one with another mode than 0700, one
// whose parent is missing, and a new one that does not keep its mode. Open never
// changes the mode of a directory that exists. The error is a *LockHeldError
// while another Dir has the lock, in this process or in another.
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
	createErr := os.Mkdir(path, private.DirMode)
	if createErr == nil {
		// The umask can have taken bits away. Whether this works is checked below.
		_ = os.Chmod(path, private.DirMode)
	}
	info, err := os.Lstat(path)
	switch {
	case err != nil && errors.Is(createErr, fs.ErrNotExist):
		return &RefusedError{Path: path, Reason: fmt.Sprintf("cannot be created, because %s does not exist; "+
			"create that directory first, or choose another one %s", filepath.Dir(path), private.Elsewhere)}
	case err != nil:
		return fmt.Errorf("create the data directory: %w", cmp.Or(createErr, err))
	}
	refused := private.CheckDir(path, info, uid)
	if createErr == nil && refused != nil {
		return errors.Join(private.NotKept(path), syscall.Rmdir(path))
	}
	return refused
}

// takeLock opens the lock file in dir and locks it. The kernel releases the lock
// when the file is closed, also by the death of the process, so nothing has to
// be cleaned up after a crash and no pid is needed to detect one.
func takeLock(dir string) (*os.File, error) {
	name := filepath.Join(dir, lockName)
	lock, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, private.FileMode)
	if errors.Is(err, syscall.ELOOP) {
		return nil, &RefusedError{Path: name, Reason: "is a symbolic link" + private.NotUsed}
	}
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
