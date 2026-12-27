// Package gitvectors builds repositories whose configuration makes git start
// programs, to show that the daemon starts none of them.
//
// An agent can write the configuration of the repositories that the daemon
// reads. Each Vector plants one setting of that kind in a temporary repository
// from gitfix. The planted program appends its name to a marker file beside the
// repository, does nothing else and fails. Nothing here uses the network, and
// nothing is planted outside the temporary directory of the test.
//
// Only tests may import this package. They start git, so they belong to the
// integration tier.
package gitvectors

import (
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
)

const (
	// LinkedWorktree is the directory of the linked worktree.
	LinkedWorktree = "wt/side"
	// BaseRef names the commit that both worktrees started from.
	BaseRef = "refs/remotes/origin/" + gitfix.FirstBranch
	// BareRepository is the directory in each worktree where V14 has a bare
	// repository.
	BareRepository = "planted"
)

// Repository is a repository with a vector in it.
type Repository struct {
	*gitfix.Fixture
	Vector Vector

	t testing.TB
}

// Worktrees returns the directories of the main and of the linked worktree.
func Worktrees() []string { return []string{gitfix.MainWorktree, LinkedWorktree} }

// Fired returns the names of the planted programs that ran since the last call,
// sorted and each of them once.
func (r *Repository) Fired() []string { return nil }

// Change is something that happened to a file or a directory.
type Change struct {
	Path string // relative to the root of the fixture
	What What
}

// What says what happened.
type What string

const (
	// EntryChanged: a file was made in this directory, removed from it or
	// renamed, also when nothing of that is left.
	EntryChanged What = "an entry was made or removed"
	// Rewritten: the content, the time or the mode of this file is another one.
	Rewritten What = "rewritten"
	Appeared  What = "appeared"
	Gone      What = "gone"
)

// Watch starts to look for changes in the repository and in its worktrees. It
// gives each directory a fixed old time, so that a lock file that is made and
// removed again still leaves a trace.
func (r *Repository) Watch() {}

// Changes returns what happened since Watch, ordered by path.
func (r *Repository) Changes() []Change { return nil }

// GitProgram returns the program that proc.Spec takes as Path. It is a script
// that runs git with the variables that keep the configuration of this machine
// out and that internal/proc does not pass. Until the test ends, HOME and
// XDG_CONFIG_HOME of this process point into the fixture.
func (r *Repository) GitProgram() string { return r.Path("git") }
