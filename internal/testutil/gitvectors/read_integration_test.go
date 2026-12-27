//go:build integration

package gitvectors_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/gitparse"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

var (
	committedCounts = []gitparse.NumStat{
		{Path: "added.txt", Added: 3}, {Path: "committed.txt", Added: 1},
		{Path: gitvectors.GeneratedFile, Binary: true}, {Path: "new name.txt", OldPath: "old name.txt", Added: 1},
	}
	committedLetters = []string{
		"A added.txt", "M committed.txt", "M " + gitvectors.GeneratedFile, "R old name.txt -> new name.txt",
	}
	committedPatches = map[string]string{
		"committed.txt": "+committed.txt, line 21", "new name.txt": "rename from old name.txt",
		gitvectors.GeneratedFile: "Binary files a/generated.txt and b/generated.txt differ",
	}
	shadowUncommitted = []string{"edited.txt", "staged away.txt", "staged.txt"}
	shadowCountsWant  = []gitparse.NumStat{
		{Path: "added.txt", Added: 3}, {Path: "committed.txt", Added: 1}, {Path: "edited.txt", Added: 5},
		{Path: gitvectors.GeneratedFile, Binary: true}, {Path: "new name.txt", OldPath: "old name.txt", Added: 1},
		{Path: "staged here.txt", OldPath: "staged away.txt", Added: 1},
		{Path: "staged new.txt", Added: 4}, {Path: "staged.txt", Added: 2},
	}
	// The numbers of the uncommitted work alone.
	shadowUncommittedCounts = []gitparse.NumStat{
		{Path: "edited.txt", Added: 5}, {Path: "staged here.txt", OldPath: "staged away.txt", Added: 1},
		{Path: "staged new.txt", Added: 4}, {Path: "staged.txt", Added: 2},
	}
	shadowPatches = map[string]string{
		"edited.txt": "+edited.txt, line 25", "staged here.txt": "rename from staged away.txt",
	}
)

const stagedRename = "R staged away.txt -> staged here.txt"

func shadowLetters(staged ...string) map[string][]string {
	return map[string][]string{
		"G17": staged, "A5": {"M edited.txt", stagedRename, "A staged new.txt", "M staged.txt"},
	}
}

type readTest struct {
	name        string
	strategy    strategy
	uncommitted []string
	working     []gitparse.NumStat
	patches     map[string]string // a line in the patch of each uncommitted file
	letters     map[string][]string
}

var readTests = []readTest{
	{"should_read_names_lines_and_patches_when_a_shadow_directory_is_used", shadowDirectory,
		shadowUncommitted, shadowCountsWant, shadowPatches,
		shadowLetters(stagedRename, "A staged new.txt", "M staged.txt")},
	// The old name of a staged rename is deleted for G17 here. A5 still names it,
	// so whoever joins the two lists can tell that it is no file of its own.
	{"should_read_the_same_when_content_is_read_only_in_the_shadow_directory", shadowForContent,
		shadowUncommitted, shadowCountsWant, shadowPatches,
		shadowLetters("D staged away.txt", "A staged here.txt", "A staged new.txt", "M staged.txt")},
	{"should_read_names_of_uncommitted_work_when_a_private_index_is_used", privateIndex,
		[]string{"edited.txt", "touched.txt"}, nil, nil,
		map[string][]string{
			"G17": {stagedRename, "A staged new.txt", "M staged.txt"}, "G20": {"M edited.txt", "M touched.txt"}}},
}

// TestWhatIsRead shows that the commands read what they are for. A collector
// that finds nothing would start nothing either. The first pass counts as well:
// git also reads .gitattributes from the index, which a new shadow directory
// does not have yet when the commits are read.
func TestWhatIsRead(t *testing.T) {
	for _, tt := range readTests {
		for _, v := range []gitvectors.Vector{gitvectors.Plain(), gitvectors.Settings()} {
			t.Run(tt.name+"_and_"+v.Condition, func(t *testing.T) {
				t.Parallel()
				r := v.Plant(t)
				c := newCollector(t, r, tt.strategy)
				for range 2 {
					c.pass()
					for _, name := range gitvectors.Worktrees() {
						tt.check(t, c.trees[r.Path(name)])
					}
				}
			})
		}
	}
}

func (tt readTest) check(t *testing.T, w worktree) {
	t.Helper()
	checkNames(t, "committed", w.committed,
		"added.txt", "committed.txt", gitvectors.GeneratedFile, "new name.txt", "old name.txt")
	checkNames(t, "staged", w.staged, "staged away.txt", "staged here.txt", "staged new.txt", "staged.txt")
	checkNames(t, "uncommitted", w.uncommitted, tt.uncommitted...)
	checkNames(t, "untracked", w.untracked, "untracked.txt")
	checkCounts(t, "commits", w.committedCounts, committedCounts)
	checkCounts(t, "the working tree", w.workingCounts, tt.working)
	if tt.strategy.counts != nil {
		checkCounts(t, "uncommitted work", w.uncommittedCounts, shadowUncommittedCounts)
	}
	checkPatches(t, w.patches, committedPatches)
	checkPatches(t, w.patches, tt.patches)
	letters := maps.Clone(tt.letters)
	letters["G13"] = committedLetters
	if !maps.EqualFunc(w.letters, letters, slices.Equal) {
		t.Errorf("letters = %q, want %q", w.letters, letters)
	}
}

func checkNames(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s names = %q, want %q", what, got, want)
	}
}

func checkCounts(t *testing.T, what string, got, want []gitparse.NumStat) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("counts of %s = %v, want %v", what, got, want)
	}
}

func checkPatches(t *testing.T, got, lines map[string]string) {
	t.Helper()
	for file, line := range lines {
		if !strings.Contains(got[file], "\n"+line+"\n") {
			t.Errorf("the patch of %s is %q, want the line %q", file, got[file], line)
		}
	}
}

// TestSettings is the control of the settings that TestWhatIsRead runs under:
// each of them changes what git prints when a command does not override it.
func TestSettings(t *testing.T) {
	r := gitvectors.Settings().Plant(t)
	c := newCollector(t, r, shadowDirectory)
	w := c.read(r.Path(gitfix.MainWorktree), gitvectors.BaseRef)
	t.Run("should_list_unchanged_files_when_the_settings_of_the_repository_are_not_copied", func(t *testing.T) {
		w.copied = nil
		shadowNames(c, &w)
		checkNames(t, "uncommitted", w.uncommitted,
			"edited.txt", "line ends.txt", "staged away.txt", "staged.txt", "touched.txt")
	})
	t.Run("should_find_no_rename_when_a_command_has_no_limit_of_its_own", func(t *testing.T) {
		revisions := []string{"--end-of-options", w.base, w.head, "--"}
		for where, output := range map[string][]byte{
			"in place":                c.at("G13", w.root, diffArgs("diff-tree -r -M --raw -z", revisions...)...),
			"in the shadow directory": c.inShadow("G13", &w, diffArgs("diff-tree -r -M --raw -z", revisions...)...),
		} {
			w.note("G13", c.records(output))
			if got := w.letters["G13"]; !slices.Contains(got, "D old name.txt") {
				t.Errorf("letters %s = %q, want the old name of the rename as deleted", where, got)
			}
		}
	})
}

// TestLocalDiffSettings shows what a shadow directory does not see: attributes
// in info/attributes, and what the configuration says about a driver. The
// commands that run in place see both.
func TestLocalDiffSettings(t *testing.T) {
	inPlace := []string{"added.txt", "committed.txt", gitvectors.GeneratedFile}
	inShadow := []string{gitvectors.GeneratedFile}
	for _, tt := range []struct {
		strategy         strategy
		commits, working []string // files that count as binary
	}{
		{shadowDirectory, inPlace, inShadow},
		{shadowForContent, inShadow, inShadow},
		{privateIndex, inPlace, nil},
	} {
		t.Run(tt.strategy.name+"/should_use_them_only_in_place_when_the_repository_has_its_own_attributes_and_driver",
			func(t *testing.T) {
				t.Parallel()
				r := gitvectors.Plain().Plant(t)
				r.Write("repo/.git/info/attributes", "committed.txt -diff\n")
				r.Git(gitfix.MainWorktree, "config", "diff.table.binary", "true")
				for _, worktree := range gitvectors.Worktrees() {
					r.Write(worktree+"/.gitattributes", gitvectors.GeneratedFile+" -diff\nadded.txt diff=table\n")
				}
				c := newCollector(t, r, tt.strategy)
				for range 2 {
					c.pass()
					for _, w := range c.trees {
						checkNames(t, "binary committed", binary(w.committedCounts), tt.commits...)
						checkNames(t, "binary working", binary(w.workingCounts), tt.working...)
					}
				}
			})
	}
}

// binary returns the files whose lines git did not count.
func binary(counts []gitparse.NumStat) []string {
	var names []string
	for _, count := range counts {
		if count.Binary {
			names = append(names, count.Path)
		}
	}
	return names
}
