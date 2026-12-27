//go:build integration

package gitfix

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// buildHistory uses every helper that changes a repository. It returns the
// fixture and all its refs with their ids, one on each line.
func buildHistory(t testing.TB) (f *Fixture, refs string) {
	t.Helper()
	f = New(t)
	f.Write("repo/a.txt", "one\n")
	first := f.Commit(MainWorktree, "first")
	f.Branch("side", first)
	f.AddWorktree("wt/side", "side")
	f.Write("wt/side/dir/b.txt", "two\n")
	second := f.Commit("wt/side", "second")
	f.Detach("wt/side")
	f.SetRemoteRef("side", second)
	f.Write("repo/a.txt", "changed and not committed\n")
	return f, string(f.Git(MainWorktree, "for-each-ref"))
}

// plantHostileFiles writes a home directory whose configuration would change
// or stop every commit, and returns it. Nothing in it leads to a real key.
func plantHostileFiles(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	config := fmt.Sprintf(`[user]
	name = Somebody Else
	email = else@example.invalid
[commit]
	template = %[1]s/message
	gpgSign = true
[gpg]
	program = %[1]s/no-such-program
[core]
	hooksPath = %[1]s/hooks
[init]
	defaultBranch = elsewhere
`, dir)
	files := map[string]string{
		".gitconfig":                config,
		".config/git/config":        config,
		".config/git/ignore":        "*\n",
		"message":                   "a commit template\n",
		"hooks/pre-commit":          "#!/bin/sh\nexit 1\n",
		"template/hooks/pre-commit": "#!/bin/sh\nexit 1\n",
	}
	for name, content := range files {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// plantHostileEnvironment points the variables that could change a fixture at
// the hostile files, or at a repository that does not exist. It returns the
// directory of the files.
func plantHostileEnvironment(t *testing.T) string {
	t.Helper()
	dir := plantHostileFiles(t)
	for name, value := range map[string]string{
		"HOME":                 dir,
		"XDG_CONFIG_HOME":      filepath.Join(dir, ".config"),
		"GIT_CONFIG_GLOBAL":    filepath.Join(dir, ".gitconfig"),
		"GIT_CONFIG_SYSTEM":    filepath.Join(dir, ".gitconfig"),
		"GIT_CONFIG_NOSYSTEM":  "0",
		"GIT_CONFIG_COUNT":     "1",
		"GIT_CONFIG_KEY_0":     "commit.gpgSign",
		"GIT_CONFIG_VALUE_0":   "true",
		"GIT_TEMPLATE_DIR":     filepath.Join(dir, "template"),
		"GIT_DIR":              filepath.Join(dir, "other.git"),
		"GIT_WORK_TREE":        filepath.Join(dir, "other"),
		"GIT_INDEX_FILE":       filepath.Join(dir, "other.index"),
		"GIT_OBJECT_DIRECTORY": filepath.Join(dir, "other.objects"),
		"GIT_DEFAULT_HASH":     "sha256",
		"GIT_TERMINAL_PROMPT":  "1",
		"GIT_AUTHOR_NAME":      "Somebody Else",
		"GIT_AUTHOR_EMAIL":     "else@example.invalid",
		"GIT_AUTHOR_DATE":      "2001-02-03T04:05:06Z",
		"GIT_COMMITTER_NAME":   "Somebody Else",
		"GIT_COMMITTER_EMAIL":  "else@example.invalid",
		"GIT_COMMITTER_DATE":   "2001-02-03T04:05:06Z",
	} {
		t.Setenv(name, value)
	}
	return dir
}

// list returns the names in a directory, sorted.
func list(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestFixture(t *testing.T) {
	t.Run("should_create_repository_with_fixed_commit_ids_when_built_twice", func(t *testing.T) {
		_, first := buildHistory(t)
		_, second := buildHistory(t)

		if first != second || strings.Count(first, "\n") != 3 {
			t.Errorf("refs of two builds:\n%s\n%s\nwant the same three refs", first, second)
		}
		if !strings.Contains(first, "\trefs/heads/"+FirstBranch+"\n") {
			t.Errorf("refs:\n%s\nwant the branch %s among them", first, FirstBranch)
		}
	})

	t.Run("should_resolve_remote_tracking_ref_when_no_remote_url_is_configured", func(t *testing.T) {
		f := New(t)
		f.Write("repo/a.txt", "one\n")
		old := f.Commit(MainWorktree, "old")
		f.Write("repo/a.txt", "two\n")
		f.Commit(MainWorktree, "new")

		f.SetRemoteRef("release/1", old)

		got := string(f.Git(MainWorktree, "rev-parse", "--verify", "refs/remotes/origin/release/1"))
		if old == "" || got != old+"\n" {
			t.Errorf("remote-tracking ref = %q, want %q", got, old)
		}
		if remotes := f.Git(MainWorktree, "remote"); len(remotes) != 0 {
			t.Errorf("remotes = %q, want none", remotes)
		}
	})
}

func TestCommit(t *testing.T) {
	t.Run("should_commit_on_the_branch_of_the_worktree_when_it_is_a_linked_one", func(t *testing.T) {
		f := New(t)
		f.Write("repo/a.txt", "one\n")
		first := f.Commit(MainWorktree, "first")
		f.Branch("side", first)
		f.AddWorktree("wt/side", "side")
		f.Write("wt/side/dir/b.txt", "two\n")

		second := f.Commit("wt/side", "on the side")

		want := fmt.Sprintf("%s first\n%s on the side\n", first, second)
		got := string(f.Git(MainWorktree, "log", "--no-walk=unsorted", "--format=%H %s", FirstBranch, "side"))
		if got != want || first == second {
			t.Errorf("commits of the two branches:\n%s\nwant what Commit returned:\n%s", got, want)
		}
		files := string(f.Git(MainWorktree, "ls-tree", "-r", "--format=%(objectmode) %(path)", "side"))
		if files != "100644 a.txt\n100644 dir/b.txt\n" {
			t.Errorf("files of the commit:\n%s\nwant two that are not executable", files)
		}
	})
}

func TestPath(t *testing.T) {
	t.Run("should_give_the_path_that_git_prints_when_the_temp_dir_is_behind_a_symlink", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(t.TempDir(), link); err != nil {
			t.Fatal(err)
		}

		f := New(tempDirTB{TB: t, dir: link})

		got := string(f.Git(MainWorktree, "rev-parse", "--show-toplevel"))
		if got != f.Path(MainWorktree)+"\n" {
			t.Errorf("git prints %q, Path returns %q", got, f.Path(MainWorktree))
		}
	})

	t.Run("should_give_an_absolute_path_when_the_temp_dir_is_relative", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if err := os.Mkdir("relative", 0o755); err != nil {
			t.Fatal(err)
		}

		f := New(tempDirTB{TB: t, dir: "relative"})

		if !filepath.IsAbs(f.Path(MainWorktree)) {
			t.Errorf("Path returns %q, want an absolute path", f.Path(MainWorktree))
		}
		f.Write("repo/a.txt", "one\n")
		f.Branch("side", f.Commit(MainWorktree, "first"))
		f.AddWorktree("wt/side", "side")
		if _, err := os.Stat(f.Path("wt/side/a.txt")); err != nil {
			t.Error(err)
		}
	})
}

func TestConfiguration(t *testing.T) {
	t.Run("should_ignore_user_and_system_git_config_when_fixture_runs", func(t *testing.T) {
		_, want := buildHistory(t)
		dir := plantHostileEnvironment(t)
		planted := list(t, dir)

		f, got := buildHistory(t)

		if got != want || got == "" {
			t.Errorf("refs under a hostile environment:\n%s\nwant:\n%s", got, want)
		}
		const person = "Signalbox Fixture <fixture@example.invalid> 1767225600 +0000\n"
		commit := string(f.Git(MainWorktree, "cat-file", "commit", "HEAD"))
		if !strings.Contains(commit, "\nauthor "+person+"committer "+person) {
			t.Errorf("commit:\n%s\nwant the author and the committer to be %s", commit, person)
		}
		if left := list(t, dir); !slices.Equal(left, planted) {
			t.Errorf("git left %q where the caller's variables point, want %q", left, planted)
		}
	})
}

func TestConfigurationFiles(t *testing.T) {
	t.Run("should_read_only_the_configuration_of_the_repository_when_git_runs", func(t *testing.T) {
		plantHostileEnvironment(t)
		f := New(t)

		for line := range strings.Lines(string(f.Git(MainWorktree, "config", "--list", "--show-scope"))) {
			if !strings.HasPrefix(line, "local\t") {
				t.Errorf("git reads the setting %q", line)
			}
		}
		if got := string(f.Git(MainWorktree, "var", "GIT_CONFIG_GLOBAL")); got != "/dev/null\n" {
			t.Errorf("global configuration = %q, want /dev/null", got)
		}
		// git var fails for a file that git does not read.
		for _, file := range []string{"GIT_CONFIG_SYSTEM", "GIT_ATTR_SYSTEM"} {
			if got, err := f.TryGit(MainWorktree, "var", file); err == nil {
				t.Errorf("git reads %s from %q, want no file", file, got)
			}
		}
	})
}

func TestEnvironment(t *testing.T) {
	t.Run("should_pass_on_no_variable_of_the_caller_when_git_runs", func(t *testing.T) {
		dir := plantHostileEnvironment(t)

		// An alias that begins with "!" runs in a shell, with git's environment.
		got := string(New(t).Git(MainWorktree, "-c", "alias.show-env=!env", "show-env"))

		for _, want := range []string{"GIT_TERMINAL_PROMPT=0\n", "LC_ALL=C\n"} {
			if !strings.Contains(got, want) {
				t.Errorf("environment of git:\n%s\nwant %q in it", got, want)
			}
		}
		for _, planted := range []string{dir, "Somebody Else", "GIT_CONFIG_COUNT", "GIT_DEFAULT_HASH"} {
			if strings.Contains(got, planted) {
				t.Errorf("environment of git:\n%s\nwant no %q in it", got, planted)
			}
		}
	})

	t.Run("should_keep_temporary_files_in_the_fixture_when_git_makes_them", func(t *testing.T) {
		f := New(t)
		f.Write("repo/a.txt", "one\n")
		f.Commit(MainWorktree, "first")
		f.Write("repo/a.txt", "two\n")

		// Git gives an external diff the committed file as a temporary one.
		got := string(f.Git(MainWorktree, "-c", `diff.external=printf '%s\n'`, "diff"))

		if !strings.HasPrefix(got, "a.txt\n"+f.Path("tmp")+"/") {
			t.Errorf("arguments of the external diff:\n%s\nwant a temporary file in %s", got, f.Path("tmp"))
		}
	})
}

func TestNewRepository(t *testing.T) {
	t.Run("should_start_without_hooks_when_repository_is_created", func(t *testing.T) {
		f := New(t)

		if _, err := os.Stat(f.Path("repo/.git/HEAD")); err != nil {
			t.Error(err)
		}
		if _, err := os.Stat(f.Path("repo/.git/hooks")); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("hooks directory: error = %v, want that it does not exist", err)
		}
	})

	t.Run("should_start_no_background_process_when_a_commit_is_made", func(t *testing.T) {
		f := New(t)

		trace := string(f.Git(MainWorktree, "-c",
			"alias.traced=!GIT_TRACE=1 git commit --quiet --allow-empty --message=traced 2>&1", "traced"))

		if !strings.Contains(trace, "git commit") || strings.Contains(trace, "maintenance") {
			t.Errorf("trace of a commit:\n%s\nwant the commit and no maintenance run", trace)
		}
	})
}

func TestLeftovers(t *testing.T) {
	t.Run("should_leave_no_file_outside_temp_dir_when_fixture_is_removed", func(t *testing.T) {
		temp, home := t.TempDir(), t.TempDir()
		checkout := list(t, ".")
		t.Setenv("TMPDIR", temp)
		t.Setenv("HOME", home)

		t.Run("fixture", func(t *testing.T) {
			f, _ := buildHistory(t)

			if created := list(t, temp); len(created) != 1 {
				t.Errorf("temporary directory holds %q, want only the one of this test", created)
			}
			root := f.Path(".")
			if beside := list(t, filepath.Dir(root)); !slices.Equal(beside, []string{filepath.Base(root)}) {
				t.Errorf("parent of the fixture holds %q, want only the fixture", beside)
			}
			if inHome := list(t, f.Path("home")); len(inHome) != 0 {
				t.Errorf("git wrote %q into its home directory", inHome)
			}
		})

		for _, dir := range []string{temp, home} {
			if left := list(t, dir); len(left) != 0 {
				t.Errorf("%s holds %q after the fixture is gone, want nothing", dir, left)
			}
		}
		if after := list(t, "."); !slices.Equal(after, checkout) {
			t.Errorf("package directory holds %q, want %q", after, checkout)
		}
	})
}

func TestFailure(t *testing.T) {
	t.Run("should_fail_the_test_when_git_is_not_on_path", func(t *testing.T) {
		t.Setenv("PATH", t.TempDir())

		got := failure(t, func(t testing.TB) { New(t) })

		if !strings.Contains(got, "needs git on the PATH") {
			t.Errorf("failure = %q, want one that says git is not on the PATH", got)
		}
	})

	t.Run("should_fail_the_test_with_the_message_of_git_when_a_command_fails", func(t *testing.T) {
		got := failure(t, func(t testing.TB) { New(t).Git(MainWorktree, "rev-parse", "--verify", "no-such-ref") })

		if !strings.Contains(got, "no-such-ref") || !strings.Contains(got, "fatal: Needed a single revision") {
			t.Errorf("failure = %q, want the command and the message of git", got)
		}
	})

	t.Run("should_give_the_reason_when_there_is_nothing_to_commit", func(t *testing.T) {
		got := failure(t, func(t testing.TB) { New(t).Commit(MainWorktree, "empty") })

		if !strings.Contains(got, "nothing to commit") {
			t.Errorf("failure = %q, want the reason that git writes to standard output", got)
		}
	})

	t.Run("should_return_the_output_and_an_error_when_a_command_is_meant_to_fail", func(t *testing.T) {
		f, _ := buildHistory(t)

		got, err := f.TryGit(MainWorktree, "diff", "--exit-code")

		if err == nil || !strings.Contains(string(got), "\n+changed and not committed\n") {
			t.Errorf("output = %q, error = %v, want the diff and an error", got, err)
		}
	})
}

func TestWrite(t *testing.T) {
	t.Run("should_fail_the_test_when_a_file_cannot_be_written", func(t *testing.T) {
		got := failure(t, func(t testing.TB) { New(t).Write(MainWorktree, "a directory has this name") })

		if !strings.Contains(got, "is a directory") {
			t.Errorf("failure = %q, want one that says the file is a directory", got)
		}
	})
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
				for _, file := range []string{outside, filepath.Join(filepath.Dir(f.Path(".")), "outside")} {
					if _, err := os.Lstat(file); !errors.Is(err, fs.ErrNotExist) {
						t.Errorf("%s(%q) created %s", name, path, file)
					}
				}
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

// failure runs fn with a stand-in for t and returns the message of the
// failure that ended it, or "" when fn came to its end.
func failure(t *testing.T, fn func(t testing.TB)) string {
	stub := &fatalTB{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn(stub)
	}()
	<-done
	return stub.message
}

// fatalTB keeps the message of a fatal failure and does not pass it on.
type fatalTB struct {
	testing.TB
	message string
}

func (t *fatalTB) Fatalf(format string, args ...any) {
	t.message = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

// tempDirTB gives out a directory of the test's choice.
type tempDirTB struct {
	testing.TB
	dir string
}

func (t tempDirTB) TempDir() string { return t.dir }
