// Package gitfix builds small repositories with real git for tests.
//
// A fixture lives in the temporary directory of its test and comes out the
// same on every run: the same steps give the same commit ids. Git gets a fixed
// environment, so it reads neither the configuration of the person or of the
// system nor a GIT_ variable of the caller. The helpers use no network.
//
// Every path that a helper takes is relative to the root of the fixture, and a
// path that leaves it fails the test. Only tests may import this package. A
// test that does so starts git, so it belongs to the integration tier.
package gitfix

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// MainWorktree is the directory of the main worktree.
	MainWorktree = "repo"
	// FirstBranch is the branch that the main worktree starts on.
	FirstBranch = "trunk"

	// homeDir is the home directory that git gets. It stays empty unless a
	// test writes to it.
	homeDir = "home"

	personName  = "Signalbox Fixture"
	personEmail = "fixture@example.invalid"
	commitDate  = "2026-01-01T00:00:00Z"
)

// Fixture is one repository with its linked worktrees. A helper that fails
// ends the test.
type Fixture struct {
	t    testing.TB
	git  string // absolute path of the git program
	root string // absolute path, without symlinks
	env  []string
}

// New creates a repository without a commit. It fails the test when git is not
// installed: a test that was skipped would look like one that passed.
func New(t testing.TB) *Fixture {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("gitfix: this test needs git on the PATH: %v", err)
	}
	// Git prints paths without symlinks, and the temporary directory can be
	// behind one, as it is on macOS.
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("gitfix: %v", err)
	}
	f := &Fixture{t: t, git: git, root: root}
	f.env = environment(f.Path(homeDir))
	for _, dir := range []string{homeDir, MainWorktree} {
		if err := os.Mkdir(f.Path(dir), 0o755); err != nil {
			t.Fatalf("gitfix: %v", err)
		}
	}
	// The empty template keeps out the hooks and the exclude file that a system
	// can install into every new repository.
	f.Git(MainWorktree, "init", "--quiet", "--template=", "--initial-branch="+FirstBranch)
	// Otherwise a commit starts a maintenance process that goes on in the
	// background and can write to the repository while the test removes it.
	f.Git(MainWorktree, "config", "maintenance.auto", "false")
	return f
}

// environment returns the whole environment of git. Only PATH comes from the
// caller.
func environment(home string) []string {
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"LC_ALL=C",
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_AUTHOR_NAME=" + personName,
		"GIT_AUTHOR_EMAIL=" + personEmail,
		"GIT_AUTHOR_DATE=" + commitDate,
		"GIT_COMMITTER_NAME=" + personName,
		"GIT_COMMITTER_EMAIL=" + personEmail,
		"GIT_COMMITTER_DATE=" + commitDate,
	}
}

// Path returns the absolute path of a file or directory in the fixture, as git
// prints it.
func (f *Fixture) Path(name string) string {
	f.t.Helper()
	if !filepath.IsLocal(name) {
		f.t.Fatalf("gitfix: path %q is outside the fixture", name)
	}
	return filepath.Join(f.root, name)
}

// Write creates or replaces a file, and creates the directories that lead to
// it. It stages nothing.
func (f *Fixture) Write(name, content string) {
	f.t.Helper()
	file := f.Path(name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		f.t.Fatalf("gitfix: %v", err)
	}
	if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
		f.t.Fatalf("gitfix: %v", err)
	}
}

// Commit stages every change in a worktree, new and deleted files included,
// commits it and returns the commit id.
func (f *Fixture) Commit(worktree, message string) string {
	f.t.Helper()
	f.Git(worktree, "add", "--all")
	f.Git(worktree, "commit", "--quiet", "--message="+message)
	return strings.TrimSpace(string(f.Git(worktree, "rev-parse", "HEAD")))
}

// Branch creates a branch at a commit and checks it out nowhere.
func (f *Fixture) Branch(name, commit string) {
	f.t.Helper()
	f.Git(MainWorktree, "branch", name, commit)
}

// AddWorktree checks out a branch that exists in a new linked worktree.
func (f *Fixture) AddWorktree(worktree, branch string) {
	f.t.Helper()
	f.Git(MainWorktree, "worktree", "add", "--quiet", f.Path(worktree), branch)
}

// Detach takes a worktree off its branch and leaves it on the same commit.
func (f *Fixture) Detach(worktree string) {
	f.t.Helper()
	f.Git(worktree, "checkout", "--quiet", "--detach")
}

// SetRemoteRef points refs/remotes/origin/<branch> at a commit, as a fetch
// would. The repository has no remote.
func (f *Fixture) SetRemoteRef(branch, commit string) {
	f.t.Helper()
	f.Git(MainWorktree, "update-ref", "refs/remotes/origin/"+branch, commit)
}

// Git runs git in a directory of the fixture, which is a worktree as a rule,
// and returns what it writes to standard output. The arguments reach git
// unchanged.
func (f *Fixture) Git(worktree string, args ...string) []byte {
	f.t.Helper()
	output, err := f.TryGit(worktree, args...)
	if err != nil {
		f.t.Fatalf("gitfix: %v", err)
	}
	return output
}

// TryGit is Git for a command that is meant to fail, such as a merge with a
// conflict. The error holds what git wrote to standard error.
func (f *Fixture) TryGit(worktree string, args ...string) ([]byte, error) {
	f.t.Helper()
	cmd := exec.Command(f.git, args...)
	cmd.Dir = f.Path(worktree)
	cmd.Env = f.env
	output, err := cmd.Output()
	if err == nil {
		return output, nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		err = fmt.Errorf("%w: %s", err, exit.Stderr)
	}
	return output, fmt.Errorf("git %q in %s: %w", args, worktree, err)
}
