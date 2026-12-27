// Package homeguard keeps a test away from the home directory and the data
// directory of the person who runs it. Only tests may import it.
package homeguard

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/datadir"
)

// New returns a new temporary directory and keeps the test in it. Until the test
// ends:
//
//   - HOME is the directory "home" in it, which exists and is empty.
//   - SIGNALBOX_HOME is "signalbox" in it, which does not exist. Set the
//     variable to "" to try the default below HOME.
//   - SIGNALBOX_ADDR is not set.
//   - datadir.Resolve and datadir.Open return an error for any path outside of
//     it, before they touch the disk, and the test fails.
//
// A program that the test starts inherits the three variables and not the check.
// A parallel test cannot call New, because the variables belong to the process.
func New(t testing.TB) string {
	t.Helper()
	root, err := filepath.Abs(t.TempDir())
	if err != nil {
		t.Fatalf("homeguard: %v", err)
	}
	// On macOS the temporary directory is behind a symbolic link.
	root = realPath(root)
	home := filepath.Join(root, "home")
	if err := os.Mkdir(home, 0o700); err != nil {
		t.Fatalf("homeguard: %v", err)
	}
	t.Setenv("HOME", home)
	t.Setenv(datadir.HomeVariable, filepath.Join(root, "signalbox"))
	t.Setenv(datadir.AddressVariable, "")
	t.Cleanup(datadir.SetPathGuard(func(path string) error {
		local, err := filepath.Rel(root, realPath(path))
		if err == nil && filepath.IsLocal(local) {
			return nil
		}
		err = fmt.Errorf("homeguard: %s is outside the temporary directory %s", path, root)
		t.Error(err)
		return err
	}))
	return root
}

// realPath returns path without symbolic links. The end of the path need not
// exist.
func realPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return filepath.Join(realPath(parent), filepath.Base(path))
}
