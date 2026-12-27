//go:build integration

package gitfix

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// checkMissing reports every file that exists, with the call that must not have
// created it.
func checkMissing(t *testing.T, call string, files ...string) {
	t.Helper()
	for _, file := range files {
		if _, err := os.Lstat(file); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s created %s", call, file)
		}
	}
}

func TestEscape(t *testing.T) {
	t.Run("should_fail_the_test_and_write_nothing_when_a_path_leaves_the_fixture", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "outside")
		for name, use := range map[string]func(f *Fixture, path string){
			"Write":       func(f *Fixture, path string) { f.Write(path, "") },
			"AddWorktree": func(f *Fixture, path string) { f.AddWorktree(path, "side") },
			"Git":         func(f *Fixture, path string) { f.Git(path, "init", "--quiet") },
		} {
			for _, path := range []string{outside, "../outside", "repo/../../outside"} {
				f := New(t)
				f.Write("repo/a.txt", "one\n")
				f.Branch("side", f.Commit(MainWorktree, "first"))

				got := failure(t, func(stub testing.TB) {
					f.t = stub
					use(f, path)
				})

				if !strings.Contains(got, "outside the fixture") {
					t.Errorf("%s(%q): failure = %q, want one that says it is outside the fixture", name, path, got)
				}
				checkMissing(t, fmt.Sprintf("%s(%q)", name, path),
					outside, filepath.Join(filepath.Dir(f.Path(".")), "outside"))
			}
		}
	})
}

func TestEscapeThroughSymlink(t *testing.T) {
	for name, use := range map[string]func(f *Fixture){
		"write_below_the_link":    func(f *Fixture) { f.Write("repo/link/new", "") },
		"write_below_a_directory": func(f *Fixture) { f.Write("repo/link/dir/new", "") },
		"write_to_the_link":       func(f *Fixture) { f.Write("repo/dangling", "") },
		"add_worktree_below_link": func(f *Fixture) { f.AddWorktree("repo/link/wt", "side") },
		"add_worktree_at_link":    func(f *Fixture) { f.AddWorktree("repo/link", "side") },
		"git_in_the_link":         func(f *Fixture) { f.Git("repo/link", "init", "--quiet") },
	} {
		t.Run("should_fail_the_test_and_write_nothing_when_a_symlink_leaves_the_fixture/"+name, func(t *testing.T) {
			outside := t.TempDir()
			f := New(t)
			f.Write("repo/a.txt", "one\n")
			f.Branch("side", f.Commit(MainWorktree, "first"))
			for link, target := range map[string]string{"link": outside, "dangling": filepath.Join(outside, "new")} {
				if err := os.Symlink(target, f.Path("repo/"+link)); err != nil {
					t.Fatal(err)
				}
			}

			got := failure(t, func(stub testing.TB) {
				f.t = stub
				use(f)
			})

			if !strings.HasPrefix(got, "gitfix: ") {
				t.Errorf("failure = %q, want one from the helper", got)
			}
			if left := list(t, outside); len(left) != 0 {
				t.Errorf("directory outside the fixture holds %q, want nothing", left)
			}
		})
	}
}

func TestEnclosingRepository(t *testing.T) {
	t.Run("should_not_reach_it_when_a_directory_has_no_repository_of_its_own", func(t *testing.T) {
		outer := New(t)
		outer.Write("repo/tmp/a.txt", "one\n")
		want := outer.Commit(MainWorktree, "outer") + "\n"
		f := New(tempDirTB{TB: t, dir: outer.Path("repo/tmp")})
		f.Write("wt/a.txt", "two\n")
		// Git takes a directory without this file for no repository.
		if err := os.Remove(f.Path("repo/.git/HEAD")); err != nil {
			t.Fatal(err)
		}

		for _, dir := range []string{".", "wt", MainWorktree} {
			got := failure(t, func(stub testing.TB) {
				f.t = stub
				f.Commit(dir, "escaped")
			})
			if !strings.Contains(got, "not a git repository") {
				t.Errorf("failure in %q = %q, want one that says there is no repository", dir, got)
			}
		}

		if got := string(outer.Git(MainWorktree, "rev-parse", "HEAD")); got != want {
			t.Errorf("HEAD of the enclosing repository = %q, want %q", got, want)
		}
		if got := string(outer.Git(MainWorktree, "ls-files")); got != "tmp/a.txt\n" {
			t.Errorf("index of the enclosing repository holds %q, want only tmp/a.txt", got)
		}
	})
}

func TestTempDirWithSeparator(t *testing.T) {
	t.Run("should_fail_the_test_when_git_cannot_be_kept_inside_it", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "a"+string(os.PathListSeparator)+"b", "fixture")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}

		got := failure(t, func(t testing.TB) { New(tempDirTB{TB: t, dir: dir}) })

		if !strings.Contains(got, "TMPDIR") {
			t.Errorf("failure = %q, want one that names TMPDIR", got)
		}
	})
}
