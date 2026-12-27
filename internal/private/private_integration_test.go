//go:build integration

package private_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/private"
	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

// setUmask changes the umask of the process until the test ends. Such a test
// cannot run beside others. homeguard.New makes sure of that.
func setUmask(t *testing.T, mask int) {
	t.Helper()
	before := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(before) })
}

// describe returns the type, the mode and the content of path. It does not
// follow a link.
func describe(t *testing.T, path string) string {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		return err.Error()
	}
	if info.Mode().Type() == fs.ModeSymlink {
		target, err := os.Readlink(path)
		return fmt.Sprintf("link to %s, %v", target, err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%v %q", info.Mode(), content)
}

func wantRefusal(t *testing.T, err error, want string) {
	t.Helper()
	var refused *private.RefusedError
	if !errors.As(err, &refused) || err.Error() != want {
		t.Errorf("error = %v, want a RefusedError: %s", err, want)
	}
}

func TestCreateFile(t *testing.T) {
	t.Run("should_create_an_empty_file_with_mode_0600_when_the_umask_takes_or_leaves_bits", func(t *testing.T) {
		for _, mask := range []int{0o000, 0o022, 0o277} {
			t.Run(fmt.Sprintf("umask_%04o", mask), func(t *testing.T) {
				path := filepath.Join(homeguard.New(t), "file")
				setUmask(t, mask)
				if err := private.CreateFile(path, os.Geteuid()); err != nil {
					t.Errorf("CreateFile: %v", err)
				}
				if got, want := describe(t, path), `-rw------- ""`; got != want {
					t.Errorf("the file is %s, want %s", got, want)
				}
			})
		}
	})

	t.Run("should_leave_what_has_the_name_when_a_file_is_created", func(t *testing.T) {
		root := homeguard.New(t)
		file, link := filepath.Join(root, "file"), filepath.Join(root, "link")
		if err := os.WriteFile(file, []byte("content"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(root, "target"), link); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{file, link} {
			before := describe(t, path)
			if err := private.CreateFile(path, os.Geteuid()); !errors.Is(err, fs.ErrExist) {
				t.Errorf("CreateFile(%s): error = %v, want %v", path, err, fs.ErrExist)
			}
			if after := describe(t, path); after != before {
				t.Errorf("%s was %s and is %s", path, before, after)
			}
		}
		if _, err := os.Lstat(filepath.Join(root, "target")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("CreateFile followed the link: %v", err)
		}
	})

	t.Run("should_refuse_a_new_file_when_it_is_not_private", func(t *testing.T) {
		// No file system of a test ignores the chmod. For another user the new
		// file fails the same check, by its owner.
		path := filepath.Join(homeguard.New(t), "file")
		wantRefusal(t, private.CreateFile(path, os.Geteuid()+1), path+
			" cannot be private, because the file system there does not keep permissions;"+
			" choose a place on another file system with --data-dir or SIGNALBOX_HOME")
	})
}

// noOwner is the information about a file without its owner.
type noOwner struct{ fs.FileInfo }

func (noOwner) Sys() any { return nil }

func TestCheckFile(t *testing.T) {
	check := func(t *testing.T, path string, uid int) error {
		t.Helper()
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		return private.CheckFile(path, info, uid)
	}

	t.Run("should_refuse_a_file_when_its_mode_is_not_0600", func(t *testing.T) {
		// Each bit alone as well. 0400 is open to nobody else, but of no use.
		for _, mode := range []fs.FileMode{
			0o644, 0o666, 0o601, 0o602, 0o604, 0o610, 0o620, 0o640, 0o700, 0o400,
		} {
			path := filepath.Join(homeguard.New(t), "file")
			if err := os.WriteFile(path, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := check(t, path, os.Geteuid()); err != nil {
				t.Errorf("mode 0600: error = %v, want none", err)
			}
			if err := os.Chmod(path, mode); err != nil {
				t.Fatal(err)
			}
			wantRefusal(t, check(t, path, os.Geteuid()),
				fmt.Sprintf("%s has mode %04o, but it must be 0600; run: chmod 600 %s", path, mode, path))
		}
	})

	t.Run("should_refuse_what_is_no_file_or_belongs_to_another_user_when_it_is_checked", func(t *testing.T) {
		root := homeguard.New(t)
		file, link, dir := filepath.Join(root, "file"), filepath.Join(root, "link"), filepath.Join(root, "dir")
		if err := errors.Join(os.WriteFile(file, nil, 0o600), os.Symlink(file, link), os.Mkdir(dir, 0o700)); err != nil {
			t.Fatal(err)
		}
		wantRefusal(t, check(t, link, os.Geteuid()), link+" is a symbolic link; signalbox does not use it")
		wantRefusal(t, check(t, dir, os.Geteuid()), dir+" is not a regular file; signalbox does not use it")
		wantRefusal(t, check(t, file, os.Geteuid()+1), file+" belongs to another user; signalbox does not use it")

		info, err := os.Lstat(file)
		if err != nil {
			t.Fatal(err)
		}
		wantRefusal(t, private.CheckFile(file, noOwner{info}, os.Geteuid()),
			file+" belongs to another user; signalbox does not use it")
	})
}
