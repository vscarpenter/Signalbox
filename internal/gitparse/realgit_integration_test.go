//go:build integration

package gitparse

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
)

// mainRef is the branch of the main worktree, which is the directory "repo" of
// a fixture.
const mainRef = "refs/heads/" + gitfix.FirstBranch

// checkParse compares what parse makes of real git output with the records
// that the steps of the test call for.
func checkParse[T comparable](t *testing.T, parse func([]byte) ([]T, error), output []byte, want ...T) {
	t.Helper()
	got, err := parse(output)
	if err != nil {
		t.Errorf("error = %v for %q", err, output)
	}
	if !slices.Equal(got, want) {
		t.Errorf("records = %#v, want %#v", got, want)
	}
}

// fiveLines is long enough for git to see a rename when one line is added.
const fiveLines = "1\n2\n3\n4\n5\n"

func worktreeList(f *gitfix.Fixture) []byte {
	return f.Git(gitfix.MainWorktree, "worktree", "list", "--porcelain", "-z")
}

// changes returns the numstat records between HEAD and its first parent.
func changes(f *gitfix.Fixture, flags ...string) []byte {
	args := slices.Concat([]string{"diff-tree", "-r"}, flags, []string{"--numstat", "-z", "HEAD~1", "HEAD"})
	return f.Git(gitfix.MainWorktree, args...)
}

func remove(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
}

func TestRealWorktreeList(t *testing.T) {
	t.Run("should_parse_real_worktree_list_output_when_fixture_has_three_worktrees", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/a.txt", "one\n")
		first := f.Commit(gitfix.MainWorktree, "first")
		f.Write("repo/a.txt", "two\n")
		second := f.Commit(gitfix.MainWorktree, "second")
		f.Branch("early", first)
		f.AddWorktree("wt/early", "early")
		f.Detach("wt/early")
		f.Branch("gone", first)
		f.AddWorktree("wt/gone", "gone")
		remove(t, f.Path("wt/gone"))

		checkParse(t, ParseWorktreeList, worktreeList(f),
			Worktree{Path: f.Path("repo"), Head: second, Branch: mainRef},
			Worktree{Path: f.Path("wt/early"), Head: first, Detached: true},
			Worktree{
				Path: f.Path("wt/gone"), Head: first, Branch: "refs/heads/gone",
				Prunable: true, PruneReason: "gitdir file points to non-existent location",
			})
	})
}

func TestRealLockedWorktree(t *testing.T) {
	t.Run("should_not_mark_prunable_when_a_locked_worktree_is_gone", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/a.txt", "one\n")
		first := f.Commit(gitfix.MainWorktree, "first")
		f.Branch("held", first)
		f.AddWorktree("wt/held", "held")
		f.Git(gitfix.MainWorktree, "worktree", "lock", "--reason=on a disk", f.Path("wt/held"))
		remove(t, f.Path("wt/held"))

		checkParse(t, ParseWorktreeList, worktreeList(f),
			Worktree{Path: f.Path("repo"), Head: first, Branch: mainRef},
			Worktree{
				Path: f.Path("wt/held"), Head: first, Branch: "refs/heads/held",
				Locked: true, LockReason: "on a disk",
			})
	})
}

func TestRealWorktreePath(t *testing.T) {
	t.Run("should_keep_white_space_when_worktree_path_begins_and_ends_with_it", func(t *testing.T) {
		// Git prints the path of the worktree itself, so white space at its
		// front can only stand after a slash. The space at the end is the one
		// that a parser could lose.
		f := gitfix.New(t)
		f.Write("repo/a.txt", "one\n")
		first := f.Commit(gitfix.MainWorktree, "first")
		f.Branch("padded", first)
		f.AddWorktree(" padded \t", "padded")

		checkParse(t, ParseWorktreeList, worktreeList(f),
			Worktree{Path: f.Path("repo"), Head: first, Branch: mainRef},
			Worktree{Path: f.Path(".") + "/ padded \t", Head: first, Branch: "refs/heads/padded"})
	})

	t.Run("should_keep_path_as_printed_when_git_prints_one_that_is_not_clean", func(t *testing.T) {
		// Git writes a clean path into its administrative file and prints
		// whatever that file holds.
		f := gitfix.New(t)
		f.Write("repo/a.txt", "one\n")
		first := f.Commit(gitfix.MainWorktree, "first")
		f.Branch("side", first)
		f.AddWorktree("wt/side", "side")
		unclean := f.Path("repo") + "/..//wt/./side"
		f.Write("repo/.git/worktrees/side/gitdir", unclean+"/.git\n")

		checkParse(t, ParseWorktreeList, worktreeList(f),
			Worktree{Path: f.Path("repo"), Head: first, Branch: mainRef},
			Worktree{Path: unclean, Head: first, Branch: "refs/heads/side"})
	})
}

func TestRealNumStat(t *testing.T) {
	t.Run("should_parse_real_numstat_output_when_fixture_has_rename_and_binary_file", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/edited.txt", "one\ntwo\n")
		f.Write("repo/logo.png", "\x00\x01")
		f.Write("repo/old/name.txt", fiveLines)
		f.Commit(gitfix.MainWorktree, "before")
		f.Write("repo/edited.txt", "one\n2\n3\n")
		f.Write("repo/logo.png", "\x00\x02")
		f.Write("repo/new/name.txt", fiveLines+"6\n")
		remove(t, f.Path("repo/old/name.txt"))
		f.Commit(gitfix.MainWorktree, "after")

		checkParse(t, ParseNumStat, changes(f, "-M"),
			NumStat{Path: "edited.txt", Added: 2, Deleted: 1},
			NumStat{Path: "logo.png", Binary: true},
			NumStat{Path: "new/name.txt", OldPath: "old/name.txt", Added: 1})
		checkParse(t, ParseNumStat, changes(f),
			NumStat{Path: "edited.txt", Added: 2, Deleted: 1},
			NumStat{Path: "logo.png", Binary: true},
			NumStat{Path: "new/name.txt", Added: 6},
			NumStat{Path: "old/name.txt", Deleted: 5})
	})
}

func TestRealNumStatNames(t *testing.T) {
	t.Run("should_report_only_the_new_name_when_a_copy_is_not_looked_for", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/a.txt", fiveLines)
		f.Commit(gitfix.MainWorktree, "before")
		f.Write("repo/a.txt", fiveLines+"6\n")
		f.Write("repo/copy.txt", fiveLines)
		f.Commit(gitfix.MainWorktree, "after")

		checkParse(t, ParseNumStat, changes(f, "-M"),
			NumStat{Path: "a.txt", Added: 1},
			NumStat{Path: "copy.txt", Added: 5})
		checkParse(t, ParseNumStat, changes(f, "-C"),
			NumStat{Path: "a.txt", Added: 1},
			NumStat{Path: "copy.txt", OldPath: "a.txt"})
	})

	t.Run("should_keep_white_space_when_a_changed_path_begins_and_ends_with_it", func(t *testing.T) {
		const padded, moved = " padded.txt ", "\tmoved.txt\n"
		f := gitfix.New(t)
		f.Write("repo/"+padded, fiveLines)
		f.Commit(gitfix.MainWorktree, "before")
		f.Write("repo/"+padded, fiveLines+"6\n")
		f.Commit(gitfix.MainWorktree, "edit")

		checkParse(t, ParseNumStat, changes(f, "-M"), NumStat{Path: padded, Added: 1})

		f.Git(gitfix.MainWorktree, "mv", padded, moved)
		f.Commit(gitfix.MainWorktree, "rename")

		checkParse(t, ParseNumStat, changes(f, "-M"), NumStat{Path: moved, OldPath: padded})
	})
}

func TestRealNumStatModes(t *testing.T) {
	t.Run("should_report_one_line_each_way_when_a_gitlink_moves", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/a.txt", "one\n")
		first := f.Commit(gitfix.MainWorktree, "first")
		// Git takes an empty directory for a submodule that is not checked out.
		if err := os.Mkdir(f.Path("repo/module"), 0o755); err != nil {
			t.Fatal(err)
		}
		f.Git(gitfix.MainWorktree, "update-index", "--add", "--cacheinfo", "160000,"+first+",module")
		second := f.Commit(gitfix.MainWorktree, "add the gitlink")
		f.Git(gitfix.MainWorktree, "update-index", "--cacheinfo", "160000,"+second+",module")

		checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, "diff-index", "--cached", "--name-only", "-z", "HEAD"),
			"module")
		f.Commit(gitfix.MainWorktree, "move the gitlink")
		checkParse(t, ParseNumStat, changes(f, "-M"), NumStat{Path: "module", Added: 1, Deleted: 1})
	})

	t.Run("should_report_one_record_when_a_symlink_became_a_file", func(t *testing.T) {
		f := gitfix.New(t)
		if err := os.Symlink("target", f.Path("repo/link")); err != nil {
			t.Fatal(err)
		}
		f.Commit(gitfix.MainWorktree, "before")
		remove(t, f.Path("repo/link"))
		f.Write("repo/link", "one\ntwo\n")

		checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, "diff-files", "--name-only", "-z"), "link")
		f.Commit(gitfix.MainWorktree, "after")
		// The target of the symlink counts as one line.
		checkParse(t, ParseNumStat, changes(f, "-M"), NumStat{Path: "link", Added: 2, Deleted: 1})
	})
}

func TestRealNameList(t *testing.T) {
	t.Run("should_keep_name_bytes_when_file_name_has_a_space_and_a_non_ascii_byte", func(t *testing.T) {
		// The last byte of the name is not valid UTF-8. The file is only in the
		// index, because not every file system can store such a name.
		const name = " with space \xe9"
		f := gitfix.New(t)
		f.Write("repo/a.txt", "one\n")
		f.Commit(gitfix.MainWorktree, "first")
		blob := strings.TrimSpace(string(f.Git(gitfix.MainWorktree, "rev-parse", "HEAD:a.txt")))
		f.Git(gitfix.MainWorktree, "update-index", "--add", "--cacheinfo", "100644,"+blob+","+name)

		for _, args := range [][]string{
			{"diff-files", "--name-only", "-z"},
			{"diff-index", "--cached", "--name-only", "-z", "HEAD"},
		} {
			checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, args...), name)
		}
		checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, "ls-files", "-z"), name, "a.txt")
	})
}

func TestRealNameListPaths(t *testing.T) {
	t.Run("should_return_only_paths_when_real_diff_index_and_diff_files_output_is_parsed", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/modified.txt", "one\n")
		f.Write("repo/old.txt", "moved\n")
		f.Commit(gitfix.MainWorktree, "first")
		f.Write("repo/modified.txt", "two\n")
		f.Write("repo/staged.txt", "new\n")
		f.Git(gitfix.MainWorktree, "add", "staged.txt")
		f.Git(gitfix.MainWorktree, "mv", "old.txt", "renamed.txt")
		f.Write("repo/untracked/file.txt", "new\n")

		checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, "diff-files", "--name-only", "-z"), "modified.txt")
		checkParse(t, ParseNameList,
			f.Git(gitfix.MainWorktree, "diff-index", "--cached", "--name-only", "-z", "HEAD"),
			"old.txt", "renamed.txt", "staged.txt")
		checkParse(t, ParseNameList,
			f.Git(gitfix.MainWorktree, "ls-files", "--others", "--exclude-standard", "-z"),
			"untracked/file.txt")
	})
}

func TestRealConflict(t *testing.T) {
	t.Run("should_repeat_the_path_when_a_merge_left_a_conflict", func(t *testing.T) {
		f := gitfix.New(t)
		f.Write("repo/both.txt", "base\n")
		f.Branch("theirs", f.Commit(gitfix.MainWorktree, "base"))
		f.AddWorktree("wt/theirs", "theirs")
		f.Write("wt/theirs/both.txt", "theirs\n")
		f.Commit("wt/theirs", "theirs")
		f.Write("repo/both.txt", "ours\n")
		f.Commit(gitfix.MainWorktree, "ours")
		if _, err := f.TryGit(gitfix.MainWorktree, "merge", "--quiet", "theirs"); err == nil {
			t.Fatal("the merge succeeded, want a conflict")
		}

		// The second record compares the file, which now has the conflict
		// markers in it, with "ours".
		checkParse(t, ParseNumStat, f.Git(gitfix.MainWorktree, "diff-files", "--numstat", "-z"),
			NumStat{Path: "both.txt"}, NumStat{Path: "both.txt", Added: 4})
		checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, "diff-files", "--name-only", "-z"),
			"both.txt", "both.txt")
		// Once for each stage: the base, ours and theirs.
		checkParse(t, ParseNameList, f.Git(gitfix.MainWorktree, "ls-files", "-z"),
			"both.txt", "both.txt", "both.txt")
	})
}
