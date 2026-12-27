//go:build integration

package gitvectors_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// traits are the points in which versions of git differ for this suite. Beside
// the Setting of a vector, which says when that vector is live, no other place
// has a condition on the version. Plain commands find the traits out, so that
// the suite also runs on a version that nobody has written down here.
type traits struct {
	// A diff fetches missing content although --no-lazy-fetch forbids it. That
	// starts what the repository names, and writes its configuration.
	ignoresNoLazyFetch bool
	// diff-index --cached computes the trees of a sparse index. That writes them
	// into the repository, and looks for all content that the index names.
	buildsTrees bool
	// A hook can be set in the configuration.
	knowsConfiguredHooks bool
}

// versions has what each version did that the suite has run on. 2.45.1 is the
// oldest one that the daemon accepts. The tests accept a start or a new object
// only from a version that says so here, so that somebody has looked at it.
var versions = map[string]traits{
	"2.45.0": {ignoresNoLazyFetch: true, buildsTrees: true},
	"2.45.1": {buildsTrees: true},
	"2.56.1": {knowsConfiguredHooks: true},
}

// expect returns what the tests expect of a version that did this, and a
// complaint when they have to fail because it did. An untried version is
// expected to be safe, whatever it did.
func expect(version string, did traits) (want traits, complaint string) {
	want, known := versions[version]
	if !known {
		want = traits{knowsConfiguredHooks: did.knowsConfiguredHooks}
	}
	switch {
	case did == want:
		return want, ""
	case known:
		return want, fmt.Sprintf("git %s does %+v, want %+v as in the table of versions", version, did, want)
	default:
		return want, fmt.Sprintf("git %s has not been tried before and is not safe: it does %+v. With "+
			"ignoresNoLazyFetch a repository can start a program through A and D, see TestLazyFetch, and with "+
			"buildsTrees git writes into the repository, see TestSparseIndex. Decide whether the daemon may accept "+
			"this version, write that into ADR-0014, and only then add the version to the table of versions in "+
			"versions_integration_test.go", version, did)
	}
}

var probe struct {
	once    sync.Once
	version string
	did     traits
}

// thisGit returns what the tests expect of the git on the PATH.
func thisGit(t *testing.T) traits {
	t.Helper()
	want, _ := expect(probed(t))
	return want
}

// probed returns the version of the git on the PATH, and what it did.
func probed(t *testing.T) (version string, did traits) {
	t.Helper()
	probe.once.Do(func() {
		lazy := vector(t, "V12").Plant(t)
		probe.version = strings.TrimPrefix(word(lazy.Git(gitfix.MainWorktree, "version")), "git version ")
		lazy.TryGit(gitfix.MainWorktree, "--no-lazy-fetch", "diff-tree", "-r", "--numstat", gitvectors.BaseRef, "HEAD")
		probe.did.ignoresNoLazyFetch = len(lazy.Fired()) != 0

		sparse := gitvectors.SparseIndex().Plant(t)
		sparse.Watch()
		sparse.Git(gitfix.MainWorktree, "diff-index", "--cached", "--name-only", "HEAD")
		probe.did.buildsTrees = addsObject(sparse.Changes())

		probe.did.knowsConfiguredHooks = vector(t, "X3").Plant(t).Live()
	})
	return probe.version, probe.did
}

func TestVersions(t *testing.T) {
	t.Run("should_do_what_is_written_down_or_nothing_unsafe_when_this_git_is_asked", func(t *testing.T) {
		version, did := probed(t)
		t.Logf("git %s does %+v", version, did)
		if _, complaint := expect(version, did); complaint != "" {
			t.Error(complaint)
		}
	})
	const untried = "2.45.99"
	hooks := traits{knowsConfiguredHooks: true}
	for _, tt := range []struct {
		name, version string
		did, want     traits
		complains     bool
	}{
		{"should_complain_when_an_untried_version_fetches_in_spite_of_the_option",
			untried, traits{ignoresNoLazyFetch: true}, traits{}, true},
		{"should_complain_when_an_untried_version_writes_the_trees_of_a_sparse_index",
			untried, traits{buildsTrees: true, knowsConfiguredHooks: true}, hooks, true},
		{"should_not_complain_when_an_untried_version_does_neither", untried, hooks, hooks, false},
		{"should_complain_when_a_known_version_does_something_else",
			"2.56.1", traits{knowsConfiguredHooks: true, buildsTrees: true}, hooks, true},
		{"should_not_complain_when_a_known_version_does_what_is_written_down",
			"2.45.0", versions["2.45.0"], versions["2.45.0"], false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			want, complaint := expect(tt.version, tt.did)
			if want != tt.want {
				t.Errorf("the tests expect %+v of it, want %+v", want, tt.want)
			}
			if got := strings.Contains(complaint, "git "+tt.version+" "); got != tt.complains {
				t.Errorf("complaint = %q, want one that names the version: %t", complaint, tt.complains)
			}
		})
	}
}

// TestLazyFetch is V12, also with a sparse index. TestGuard has the guard
// without the help of --no-lazy-fetch.
func TestLazyFetch(t *testing.T) {
	for _, s := range strategies {
		for _, id := range []string{"V12", sparseFetch} {
			v := vector(t, id)
			t.Run(s.name+"/should_fetch_only_when_nothing_in_this_git_forbids_it_and_"+v.Condition, func(t *testing.T) {
				t.Parallel()
				r := v.Plant(t)
				c, o := observe(t, r, s)
				t.Log(o)
				checkFetches(t, o, lazyRows(s, id, thisGit(t)), id == sparseFetch && thisGit(t).buildsTrees)
				o.fired, o.changes = nil, nil
				failures := s.missing
				if s.guarded && thisGit(t).ignoresNoLazyFetch {
					failures = guardedFailures(s, id, thisGit(t))
				}
				checkClean(t, c, o, failures...)
				checkControl(t, r)
			})
		}
	}
}

// checkFetches fails the test when other commands than those in want started a
// program, or when the repository changed in another way than a fetch changes it.
// Only the trees of a sparse index may be new among the objects.
func checkFetches(t *testing.T, o outcome, want []string, mayWrite bool) {
	t.Helper()
	var changes []gitvectors.Change
	if len(want) != 0 {
		changes = []gitvectors.Change{
			{Path: "repo/.git", What: gitvectors.EntryChanged},
			{Path: "repo/.git/config", What: gitvectors.Rewritten},
		}
	}
	objects, got := splitObjects(o.changes)
	if len(objects) != 0 && !mayWrite {
		t.Errorf("the collector changed the objects %q, want none", objects)
	}
	if !slices.Equal(o.fired, want) || !slices.Equal(got, changes) {
		t.Errorf("the collector started %q and changed %q, want %q and %q", o.fired, got, want, changes)
	}
}

// sparseFetch is the vector with a lazy fetch and a sparse index.
const sparseFetch = "F9"

// lazyRows returns the commands of a strategy that start the program of a
// repository in which content is missing, as "row: program".
func lazyRows(s strategy, id string, git traits) []string {
	if s.guarded || !git.ignoresNoLazyFetch {
		return nil
	}
	rows := slices.Clone(s.fetching)
	if id == sparseFetch && git.buildsTrees {
		rows = append(rows, "G16", "G17")
	}
	slices.Sort(rows)
	rows = slices.Compact(rows)
	for i, row := range rows {
		rows[i] = row + ": " + id
	}
	return rows
}

// guardedFailures returns the commands of a strategy with the guard that fail in
// a repository in which content is missing. To build the trees of a sparse index
// git needs all of its content, so G16 and G17 fail as well. Without the list of
// G17 no staged file is loaded, and A5 has no rename to look for.
func guardedFailures(s strategy, id string, git traits) []string {
	failures := slices.Clone(s.missing)
	if id == sparseFetch && git.buildsTrees {
		failures = slices.DeleteFunc(failures, func(failure string) bool { return failure == "A5: 128" })
		failures = append(failures, "G16: 128", "G17: 128")
	}
	slices.Sort(failures)
	return slices.Compact(failures)
}

// splitObjects tells changes of the object store from all others.
func splitObjects(changes []gitvectors.Change) (objects, others []gitvectors.Change) {
	for _, change := range changes {
		if strings.HasPrefix(change.Path+"/", "repo/.git/objects/") {
			objects = append(objects, change)
		} else {
			others = append(others, change)
		}
	}
	return objects, others
}

// addsObject reports whether something new is in the object store. git also
// renews the time of an object that it would write and that is there already.
func addsObject(changes []gitvectors.Change) bool {
	objects, _ := splitObjects(changes)
	return slices.ContainsFunc(objects, func(change gitvectors.Change) bool { return change.What == gitvectors.Appeared })
}

func TestSparseIndex(t *testing.T) {
	for _, s := range strategies {
		t.Run(s.name+"/should_write_objects_only_when_this_git_builds_the_trees_of_a_sparse_index", func(t *testing.T) {
			t.Parallel()
			r := gitvectors.SparseIndex().Plant(t)
			for _, worktree := range gitvectors.Worktrees() {
				directory := gitvectors.OutsideDirectory + "/"
				if got := word(r.Git(worktree, "ls-files", "--sparse", directory)); got != directory {
					t.Fatalf("the index of %s has %q, want one entry for the directory", worktree, got)
				}
			}
			c, o := observe(t, r, s)
			t.Log(o)
			objects, others := splitObjects(o.changes)
			builds := thisGit(t).buildsTrees
			if addsObject(objects) != builds || !builds && len(objects) != 0 {
				t.Errorf("the collector changed the objects %q, want a new one among them: %t", objects, builds)
			}
			o.changes = others
			checkClean(t, c, o)
			// The directory is not on disk, so a shadow directory shows its files as
			// deleted. See section 3.6 of the area spec.
			file := filepath.Join(gitvectors.OutsideDirectory, "deep/out.txt")
			for _, w := range c.trees {
				if got, want := slices.Contains(w.uncommitted, file), s.counts != nil; got != want {
					t.Errorf("uncommitted names = %q, want %s among them: %t", w.uncommitted, file, want)
				}
			}
		})
	}
}
