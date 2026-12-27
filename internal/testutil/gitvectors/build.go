package gitvectors

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
)

var (
	// longAgo is older than every index that git writes in a test, so git
	// trusts the time that it recorded for such a file. It is not 0, which git
	// takes for "no time".
	longAgo = time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)
	// later is another old time. git has to read a file whose time changed.
	later = longAgo.Add(24 * time.Hour)
	// farAhead is newer than every index that git writes in a test.
	farAhead = time.Date(2100, time.January, 1, 0, 0, 0, 0, time.UTC)
)

// build makes a repository in which every command of a collector has something
// to read: commits since the base, staged, unstaged and untracked work, each of
// them in both worktrees. prepare runs before the first commit.
func build(t testing.TB, prepare func(*Repository)) *Repository {
	t.Helper()
	r := &Repository{Fixture: gitfix.New(t), t: t, globalConfig: os.DevNull}
	for _, name := range []string{
		"committed.txt", GeneratedFile, "old name.txt", "staged.txt", "staged away.txt", "edited.txt", "touched.txt",
	} {
		r.Write(filepath.Join(gitfix.MainWorktree, name), Lines(name, 20))
	}
	r.Write(gitfix.MainWorktree+"/.gitattributes", GeneratedFile+" -diff\n")
	if prepare != nil {
		prepare(r)
	}
	base := r.Commit(gitfix.MainWorktree, "base")
	r.SetRemoteRef(gitfix.FirstBranch, base)
	r.Git(gitfix.MainWorktree, "symbolic-ref", "refs/remotes/origin/HEAD", BaseRef)
	r.Git(gitfix.MainWorktree, "config", "remote.origin.url", "https://host.invalid/owner/name.git")
	r.config(gitfix.MainWorktree, "user.name", "Signalbox Fixture")
	r.Branch("side", base)
	r.AddWorktree(LinkedWorktree, "side")
	for _, worktree := range Worktrees() {
		r.work(worktree)
	}
	return r
}

// Lines returns a text of n lines that no other name gives.
func Lines(name string, n int) string {
	var text strings.Builder
	for i := range n {
		fmt.Fprintf(&text, "%s, line %d\n", name, i+1)
	}
	return text.String()
}

// work leaves the traces of an agent in a worktree.
func (r *Repository) work(worktree string) {
	r.t.Helper()
	write := func(name string, lines int) { r.Write(filepath.Join(worktree, name), Lines(name, lines)) }
	// git has to read both files to find a rename that also changes a line.
	rename := func(from, to string) {
		r.Git(worktree, "mv", from, to)
		r.Write(filepath.Join(worktree, to), Lines(from, 21))
	}

	write("committed.txt", 21)
	write(GeneratedFile, 21)
	write("added.txt", 3)
	rename("old name.txt", "new name.txt")
	r.Commit(worktree, "work in "+worktree)

	write("staged.txt", 22)
	write("staged new.txt", 4)
	rename("staged away.txt", "staged here.txt")
	r.Git(worktree, "add", "--all")
	r.recordTimes(worktree, longAgo)

	write("edited.txt", 25)
	r.setTime(worktree, later, "touched.txt")
	write("untracked.txt", 5)
}

// recordTimes gives every tracked file of a worktree the same time and lets
// git record it.
func (r *Repository) recordTimes(worktree string, to time.Time) {
	r.t.Helper()
	for name := range strings.SplitSeq(string(r.Git(worktree, "ls-files", "-z")), "\x00") {
		if name != "" {
			r.setTime(worktree, to, name)
		}
	}
	r.Git(worktree, "update-index", "-q", "--refresh")
}

func (r *Repository) setTime(worktree string, to time.Time, name string) {
	r.t.Helper()
	r.check(os.Chtimes(r.Path(filepath.Join(worktree, name)), to, to))
}

// config sets a value in the configuration that git in dir writes to.
func (r *Repository) config(dir, key, value string) {
	r.t.Helper()
	r.Git(dir, "config", key, value)
}

// attributes makes each worktree select a driver in its file .gitattributes. The
// change is not staged.
func (r *Repository) attributes(lines string) {
	r.t.Helper()
	for _, worktree := range Worktrees() {
		r.Write(filepath.Join(worktree, ".gitattributes"), lines+"\n")
	}
}

// command writes a program that leaves name in the marker file and fails. It
// returns the path, quoted for the shell that git starts most programs with.
func (r *Repository) command(name string) string {
	r.t.Helper()
	return quoted(r.program(name))
}

// program is command without the quotes.
func (r *Repository) program(name string) string {
	r.t.Helper()
	return r.script("bin/"+name, "echo "+name+" >>"+quoted(r.Path(markerFile)), "exit 1")
}

// script writes an executable shell script and returns its absolute path.
func (r *Repository) script(name string, lines ...string) string {
	r.t.Helper()
	// A program that a parallel test starts now would hold the file open for a
	// moment, and the system runs no script that is open for writing.
	syscall.ForkLock.RLock()
	defer syscall.ForkLock.RUnlock()
	r.Write(name, "#!/bin/sh\n"+strings.Join(lines, "\n")+"\n")
	r.check(os.Chmod(r.Path(name), 0o755))
	return r.Path(name)
}

func quoted(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
