//go:build integration

package datadir_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/datadir"
	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

// startTime is 16:29:03.250 UTC, in another zone.
var startTime = time.Date(2026, 12, 26, 18, 29, 3, 250_987_654, time.FixedZone("", 2*60*60))

// openDir opens path and closes it at the end of the test.
func openDir(t *testing.T, path string) *datadir.Dir {
	t.Helper()
	dir, err := datadir.Open(path, clock.NewManual(startTime))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = dir.Close() })
	return dir
}

// setUmask changes the umask of the process until the test ends. Such a test
// cannot run beside others. homeguard.New makes sure of that.
func setUmask(t *testing.T, mask int) {
	t.Helper()
	before := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(before) })
}

func wantMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Errorf("mode of %s: %v", path, err)
	} else if got := info.Mode(); got != want {
		t.Errorf("mode of %s = %v, want %v", path, got, want)
	}
}

// wantNames checks which files a directory has. want is in the order of the
// alphabet.
func wantNames(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Errorf("read %s: %v", dir, err)
		return
	}
	var got []string
	for _, entry := range entries {
		got = append(got, entry.Name())
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s has the files %q, want %q", dir, got, want)
	}
}

// write creates a file that is there before the code under test runs.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// makeDir creates a directory with exactly this mode and one file in it.
func makeDir(t *testing.T, path string, mode fs.FileMode) {
	t.Helper()
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatal(err)
	}
	// Without its bits the owner could not remove the directory.
	t.Cleanup(func() { _ = os.Chmod(path, 0o700) })
	write(t, filepath.Join(path, "keep"), "content")
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

// snapshot describes everything below root: names, modes, times and content.
func snapshot(t *testing.T, root string) string {
	t.Helper()
	var all strings.Builder
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		var content []byte
		if info.Mode().IsRegular() {
			content, err = os.ReadFile(path)
		}
		fmt.Fprintf(&all, "%s %v %v %q\n", path, info.Mode(), info.ModTime(), content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all.String()
}

func TestOpenCreates(t *testing.T) {
	t.Run("should_create_directory_with_mode_0700_when_missing", func(t *testing.T) {
		// Under 0177 the directory lacks a bit of the owner until the chmod.
		for _, mask := range []int{0o022, 0o000, 0o177} {
			t.Run(fmt.Sprintf("umask_%04o", mask), func(t *testing.T) {
				path := filepath.Join(homeguard.New(t), "signalbox")
				setUmask(t, mask)
				if got := openDir(t, path).Path(); got != path {
					t.Errorf("Path = %q, want %q", got, path)
				}
				wantMode(t, path, fs.ModeDir|0o700)
				wantMode(t, filepath.Join(path, "signalbox.lock"), 0o600)
				wantNames(t, path, "signalbox.lock")
			})
		}
	})
}

// wantRefusal opens path as the user uid. It checks that the error names the
// path and the reason, and that nothing below root has changed.
func wantRefusal(t *testing.T, root, path string, uid int, reason string) {
	t.Helper()
	before := snapshot(t, root)
	_, err := datadir.OpenAs(path, clock.NewManual(startTime), uid)
	var refused *datadir.RefusedError
	if want := filepath.Clean(path) + " " + reason; !errors.As(err, &refused) || err.Error() != want {
		t.Errorf("error = %v, want a RefusedError: %s", err, want)
	}
	if after := snapshot(t, root); after != before {
		t.Errorf("the refusal changed the disk.\nbefore:\n%safter:\n%s", before, after)
	}
}

func TestOpenRefuses(t *testing.T) {
	t.Run("should_refuse_to_start_when_directory_is_group_or_world_accessible", func(t *testing.T) {
		// Each bit alone as well. 0500 is open to nobody else, but of no use.
		for _, mode := range []fs.FileMode{
			0o750, 0o705, 0o777, 0o701, 0o702, 0o704, 0o710, 0o720, 0o740, 0o500,
		} {
			t.Run(fmt.Sprintf("%04o", mode), func(t *testing.T) {
				root := homeguard.New(t)
				path := filepath.Join(root, "signalbox")
				makeDir(t, path, mode)
				wantRefusal(t, root, path, os.Geteuid(),
					fmt.Sprintf("has mode %04o, but it must be 0700; run: chmod 700 %s", mode, path))
			})
		}
	})

	t.Run("should_refuse_when_directory_is_a_symlink_or_owned_by_another_user", func(t *testing.T) {
		root := homeguard.New(t)
		path, link := filepath.Join(root, "signalbox"), filepath.Join(root, "link")
		makeDir(t, path, 0o700)
		if err := os.Symlink(path, link); err != nil {
			t.Fatal(err)
		}
		wantRefusal(t, root, link, os.Geteuid(), "is a symbolic link; signalbox does not use it")
		wantRefusal(t, root, link+"/", os.Geteuid(), "is a symbolic link; signalbox does not use it")
		wantRefusal(t, root, path, os.Geteuid()+1, "belongs to another user; signalbox does not use it")
	})
}

func TestNewDirectory(t *testing.T) {
	t.Run("should_refuse_and_remove_a_new_directory_when_it_is_not_private", func(t *testing.T) {
		// No file system of a test ignores the chmod. For another user the new
		// directory fails the same check, by its owner.
		root := homeguard.New(t)
		path := filepath.Join(root, "signalbox")
		_, err := datadir.OpenAs(path, clock.NewManual(startTime), os.Geteuid()+1)
		var refused *datadir.RefusedError
		want := path + " cannot be private, because the file system there does not keep permissions;" +
			" choose a place on another file system with --data-dir or SIGNALBOX_HOME"
		if !errors.As(err, &refused) || err.Error() != want {
			t.Errorf("error = %v, want a RefusedError: %s", err, want)
		}
		wantNames(t, root, "home")
	})
}

func TestRefusalCommand(t *testing.T) {
	t.Run("should_name_a_command_that_a_shell_can_run_when_the_path_has_special_characters", func(t *testing.T) {
		root := homeguard.New(t)
		for _, name := range []string{"my data", `it's "$HOME" & more;`, "~", "a*?"} {
			path := filepath.Join(root, name)
			makeDir(t, path, 0o750)
			_, err := datadir.Open(path, clock.NewManual(startTime))
			if err == nil {
				t.Fatalf("Open(%q) gives no error, want one", path)
			}
			_, command, _ := strings.Cut(err.Error(), "; run: ")
			shell := exec.Command("sh", "-c", command)
			shell.Dir = root
			if output, err := shell.CombinedOutput(); err != nil {
				t.Errorf("%s: %v: %s", command, err, output)
			}
			wantMode(t, path, fs.ModeDir|0o700)
		}
	})
}

func TestOpenFails(t *testing.T) {
	t.Run("should_fail_when_path_cannot_be_the_directory", func(t *testing.T) {
		root := homeguard.New(t)
		t.Chdir(root)
		file := filepath.Join(root, "file")
		write(t, file, "content")
		wantRefusal(t, root, file, os.Geteuid(), "is not a directory; signalbox does not use it")
		parent := filepath.Join(root, "missing")
		wantRefusal(t, root, filepath.Join(parent, "signalbox"), os.Geteuid(),
			"cannot be created, because "+parent+" does not exist; create that directory first,"+
				" or choose another one with --data-dir or SIGNALBOX_HOME")

		before := snapshot(t, root)
		for _, path := range []string{"", "signalbox", filepath.Join(file, "signalbox")} {
			_, err := datadir.Open(path, clock.NewManual(startTime))
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("Open(%q): error = %v, want one that names the path", path, err)
			}
		}
		// This parent exists, so the error must not call it missing.
		_, err := datadir.Open(filepath.Join(file, "signalbox"), clock.NewManual(startTime))
		if !errors.Is(err, syscall.ENOTDIR) {
			t.Errorf("error = %v, want %v", err, syscall.ENOTDIR)
		}
		if after := snapshot(t, root); after != before {
			t.Errorf("the failure changed the disk.\nbefore:\n%safter:\n%s", before, after)
		}
	})
}

func TestLock(t *testing.T) {
	t.Run("should_fail_with_lock_held_error_when_second_instance_starts", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		first := openDir(t, path)
		writeRuntime(t, first, address)

		_, err := datadir.Open(path, clock.NewManual(startTime))
		wantLockHeld(t, err, path)
		wantNames(t, path, "runtime.json", "signalbox.lock")

		if err := first.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
		openDir(t, path)
	})

	t.Run("should_free_the_lock_when_the_start_fails", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		makeDir(t, path, 0o700)
		inTheWay := filepath.Join(path, "runtime.json")
		makeDir(t, inTheWay, 0o700) // not empty, so Open cannot remove it
		if _, err := datadir.Open(path, clock.NewManual(startTime)); err == nil || !strings.Contains(err.Error(), inTheWay) {
			t.Errorf("error = %v, want one that names %s", err, inTheWay)
		}
		if err := os.RemoveAll(inTheWay); err != nil {
			t.Fatal(err)
		}
		openDir(t, path)
	})
}

func TestLockRace(t *testing.T) {
	t.Run("should_give_the_lock_to_one_when_several_start_in_a_new_directory", func(t *testing.T) {
		path := filepath.Join(homeguard.New(t), "signalbox")
		const starts = 8
		dirs, errs := make([]*datadir.Dir, starts), make([]error, starts)
		var running sync.WaitGroup
		for i := range starts {
			running.Go(func() { dirs[i], errs[i] = datadir.Open(path, clock.NewManual(startTime)) })
		}
		running.Wait()

		holders := 0
		for i, dir := range dirs {
			if errs[i] != nil {
				wantLockHeld(t, errs[i], path)
				continue
			}
			holders++
			if err := dir.Close(); err != nil {
				t.Errorf("Close: %v", err)
			}
		}
		if holders != 1 {
			t.Errorf("%d of %d starts got the lock, want 1", holders, starts)
		}
	})
}

func TestLockFile(t *testing.T) {
	t.Run("should_fail_when_the_lock_file_is_a_symlink", func(t *testing.T) {
		root := homeguard.New(t)
		path, target := filepath.Join(root, "signalbox"), filepath.Join(root, "target")
		makeDir(t, path, 0o700)
		if err := os.Symlink(target, filepath.Join(path, "signalbox.lock")); err != nil {
			t.Fatal(err)
		}
		_, err := datadir.Open(path, clock.NewManual(startTime))
		var refused *datadir.RefusedError
		want := filepath.Join(path, "signalbox.lock") + " is a symbolic link; signalbox does not use it"
		if !errors.As(err, &refused) || err.Error() != want {
			t.Errorf("error = %v, want a RefusedError: %s", err, want)
		}
		wantNames(t, root, "home", "signalbox")
	})
}

func wantLockHeld(t *testing.T, err error, path string) {
	t.Helper()
	var held *datadir.LockHeldError
	if want := "another signalbox daemon is using " + path; !errors.As(err, &held) || err.Error() != want {
		t.Errorf("error = %v, want a LockHeldError: %s", err, want)
	}
}

// failures is a test that records its failure instead of failing.
type failures struct {
	testing.TB
	messages []string
}

func (f *failures) Error(args ...any) { f.messages = append(f.messages, fmt.Sprint(args...)) }

// resolveWith calls Resolve with a flag, a SIGNALBOX_HOME and a HOME.
func resolveWith(t *testing.T, flag, variable, home string) error {
	t.Helper()
	t.Setenv(datadir.HomeVariable, variable)
	t.Setenv("HOME", home)
	_, err := datadir.Resolve(flag)
	return err
}

func TestHomeguard(t *testing.T) {
	t.Run("should_fail_test_run_when_resolved_directory_is_outside_the_temp_root", func(t *testing.T) {
		outside := t.TempDir()
		target := filepath.Join(outside, "signalbox")
		recorded := &failures{TB: t}
		root := homeguard.New(recorded)
		link := filepath.Join(root, "link")
		if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
		_, openErr := datadir.Open(target, clock.NewManual(startTime))
		for name, err := range map[string]error{
			"open":     openErr,
			"flag":     resolveWith(t, target, root, root),
			"variable": resolveWith(t, "", target, root),
			"home":     resolveWith(t, "", "", outside),
			"beside":   resolveWith(t, root+"-beside", root, root),
			"link":     resolveWith(t, filepath.Join(link, "signalbox"), root, root),
		} {
			if err == nil || !strings.Contains(err.Error(), "outside the temporary directory") {
				t.Errorf("%s: error = %v, want one that says the path is outside", name, err)
			}
		}
		if got := len(recorded.messages); got != 6 {
			t.Errorf("the test was failed %d times, want once for each of the 6 paths: %q", got, recorded.messages)
		}
		wantNames(t, outside)
	})
}

func TestHomeguardNested(t *testing.T) {
	t.Run("should_guard_the_outer_directory_again_when_an_inner_test_ends", func(t *testing.T) {
		recorded := &failures{TB: t}
		inside := filepath.Join(homeguard.New(recorded), "signalbox")
		outside := filepath.Join(t.TempDir(), "signalbox")
		t.Run("inner", func(t *testing.T) { homeguard.New(t) })

		if got, err := datadir.Resolve(""); err != nil || got != inside {
			t.Errorf("Resolve = %q, %v; want %q", got, err, inside)
		}
		if _, err := datadir.Resolve(outside); err == nil || len(recorded.messages) != 1 {
			t.Errorf("error = %v, failures of the test = %q; want one of each", err, recorded.messages)
		}
	})
}
