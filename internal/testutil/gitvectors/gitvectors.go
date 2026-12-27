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
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/proc"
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
	// GeneratedFile is changed in a commit of each worktree. The committed file
	// .gitattributes says that git shows and counts none of its lines.
	GeneratedFile = "generated.txt"

	markerFile     = "fired"
	operatorConfig = "home/.gitconfig"
)

// Repository is a repository with a vector in it.
type Repository struct {
	*gitfix.Fixture
	Vector Vector

	t            testing.TB
	globalConfig string            // the configuration of the operator
	watched      map[string]string // the state of each path at the call of Watch
}

// Worktrees returns the directories of the main and of the linked worktree.
func Worktrees() []string { return []string{gitfix.MainWorktree, LinkedWorktree} }

// Fired returns the names of the planted programs that ran since the last call,
// sorted and each of them once.
func (r *Repository) Fired() []string {
	r.t.Helper()
	marker := r.Path(markerFile)
	content, err := os.ReadFile(marker)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	r.check(err)
	r.check(os.Remove(marker))
	names := strings.Fields(string(content))
	slices.Sort(names)
	return slices.Compact(names)
}

// Live reports whether this git knows the setting of the vector. One that does
// not starts nothing, in the control either.
func (r *Repository) Live() bool {
	r.t.Helper()
	if r.Vector.Setting == "" {
		return true
	}
	settings := strings.Split(string(r.Git(gitfix.MainWorktree, "help", "--config")), "\n")
	return slices.Contains(settings, r.Vector.Setting)
}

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
func (r *Repository) Watch() {
	r.t.Helper()
	r.walk(func(path string, info fs.FileInfo) {
		if info.IsDir() {
			r.check(os.Chtimes(path, longAgo, longAgo))
		}
	})
	r.watched = r.state()
}

// Changes returns what happened since Watch, ordered by path.
func (r *Repository) Changes() []Change {
	r.t.Helper()
	now := r.state()
	var changes []Change
	for path, before := range r.watched {
		after, there := now[path]
		switch {
		case !there:
			changes = append(changes, Change{path, Gone})
		case after != before && strings.HasPrefix(before, "d"):
			changes = append(changes, Change{path, EntryChanged})
		case after != before:
			changes = append(changes, Change{path, Rewritten})
		}
	}
	for path := range now {
		if _, there := r.watched[path]; !there {
			changes = append(changes, Change{path, Appeared})
		}
	}
	slices.SortFunc(changes, func(a, b Change) int { return strings.Compare(a.Path, b.Path) })
	return changes
}

// state describes each file and directory of the repository and its worktrees.
// The description of a directory begins with a "d".
func (r *Repository) state() map[string]string {
	r.t.Helper()
	state := map[string]string{}
	r.walk(func(path string, info fs.FileInfo) {
		text := fmt.Sprint(info.Mode(), " ", info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			content, err := os.ReadFile(path)
			r.check(err)
			text += fmt.Sprintf(" %x", sha256.Sum256(content))
		}
		name, err := filepath.Rel(r.Path("."), path)
		r.check(err)
		state[name] = text
	})
	return state
}

// walk visits the repository and everything below the directory of the linked
// worktrees.
func (r *Repository) walk(visit func(path string, info fs.FileInfo)) {
	r.t.Helper()
	for _, tree := range []string{gitfix.MainWorktree, filepath.Dir(LinkedWorktree)} {
		r.check(filepath.Walk(r.Path(tree), func(path string, info fs.FileInfo, err error) error {
			if err == nil {
				visit(path, info)
			}
			return err
		}))
	}
}

// GitProgram returns the program that proc.Spec takes as Path. It is a script
// that runs git with the variables that keep the configuration of this machine
// out: those that internal/proc does not pass, and a HOME in the fixture in
// place of the one that it does. More variables, as "NAME=value", go before all
// others.
func (r *Repository) GitProgram(more ...string) string {
	r.t.Helper()
	git, err := proc.Find(proc.Git)
	r.check(err)
	home := filepath.Dir(r.Path(operatorConfig))
	lines := []string{"export " + strings.Join([]string{
		"HOME=" + quoted(home), "XDG_CONFIG_HOME=" + quoted(filepath.Join(home, ".config")),
		"GIT_CONFIG_GLOBAL=" + quoted(r.globalConfig), "GIT_CONFIG_NOSYSTEM=1", "GIT_ATTR_NOSYSTEM=1",
	}, " ")}
	for _, variable := range more {
		lines = append(lines, "export "+quoted(variable))
	}
	name := fmt.Sprintf("bin/run-git-%x", sha256.Sum256([]byte(strings.Join(more, "\n"))))
	return r.script(name, append(lines, "exec "+quoted(git)+` "$@"`)...)
}

func (r *Repository) check(err error) {
	r.t.Helper()
	if err != nil {
		r.t.Fatalf("gitvectors: %v", err)
	}
}
