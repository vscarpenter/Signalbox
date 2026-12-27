//go:build integration

package gitvectors_test

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/gitparse"
	"github.com/vscarpenter/Signalbox/internal/proc"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

var strategies = []strategy{shadowDirectory, shadowForContent, privateIndex}

// outcome is a row of the result table in ADR-0014.
type outcome struct {
	vector, strategy string
	fired            []string // "row: program"
	changes          []gitvectors.Change
	first, second    time.Duration // the pass that builds everything, and the next one
	size             int64         // of the data directory after both
}

// observe runs two passes of a strategy in r and looks at what they left.
func observe(t *testing.T, r *gitvectors.Repository, s strategy) (*collector, outcome) {
	t.Helper()
	c := newCollector(t, r, s)
	r.Watch()
	begin := clock.System().Now()
	c.pass()
	between := clock.System().Now()
	c.pass()
	end := clock.System().Now()
	return c, outcome{
		vector: r.Vector.ID, strategy: s.name, changes: r.Changes(),
		fired: slices.Compact(slices.Sorted(slices.Values(c.fired))),
		first: between.Sub(begin), second: end.Sub(between), size: c.size(),
	}
}

// checkClean fails the test when a program ran, when anything changed in the
// repository, or when a command of the strategy was left out or failed.
func checkClean(t *testing.T, c *collector, o outcome, failures ...string) {
	t.Helper()
	if len(o.fired) != 0 {
		t.Errorf("the collector started %q, want nothing", o.fired)
	}
	if len(o.changes) != 0 {
		t.Errorf("the collector changed the repository of the user: %q", o.changes)
	}
	ran := map[string]bool{}
	for _, call := range c.calls {
		ran[call.Method] = true
	}
	for _, row := range c.strategy.rows {
		if !ran[row] {
			t.Errorf("command %s did not run", row)
		}
	}
	slices.Sort(c.failures)
	if got := slices.Compact(c.failures); !slices.Equal(got, failures) {
		t.Errorf("failed commands = %q, want %q", got, failures)
	}
}

// missingContent has the commands that fail under V12, because they read a file
// that is gone. Every other command has to work.
var missingContent = map[string][]string{
	"V12 A":  {"A10: 128", "A6: 128", "G12: 128", "G13: 128", "G14: 128", "G15: 128", "G17: 128", "G21: 128"},
	"V12 A+": {"A10: 128", "A5: 128", "A6: 128", "G12: 128", "G13: 128", "G14: 128", "G15: 128", "G21: 128"},
	"V12 D":  {"G12: 128", "G13: 128", "G14: 128", "G15: 128", "G17: 128", "G21: 128"},
}

// TestLazyFetch is V12 for the strategies that read the content of commits in
// place, as the area spec has them. A diff in git 2.45.0 fetches missing content
// although --no-lazy-fetch forbids it. That starts core.sshCommand and writes the
// configuration of the repository. git 2.56.1 does neither. A plain command
// tells which kind of git this is.
func TestLazyFetch(t *testing.T) {
	for _, s := range []strategy{shadowDirectory, privateIndex} {
		t.Run(s.name+"/should_fetch_only_when_this_git_ignores_no_lazy_fetch", func(t *testing.T) {
			t.Parallel()
			r := vector(t, "V12").Plant(t)
			c, o := observe(t, r, s)
			r.TryGit(gitfix.MainWorktree, "--no-lazy-fetch", "diff-tree", "-r", "--numstat", gitvectors.BaseRef, "HEAD")
			var fired []string
			var changes []gitvectors.Change
			if ignored := len(r.Fired()) != 0; ignored {
				fired = []string{"G12: V12", "G13: V12", "G14: V12", "G15: V12", "G17: V12"}
				changes = []gitvectors.Change{
					{Path: "repo/.git", What: gitvectors.EntryChanged}, {Path: "repo/.git/config", What: gitvectors.Rewritten},
				}
			}
			if !slices.Equal(o.fired, fired) || !slices.Equal(o.changes, changes) {
				t.Errorf("the collector started %q and changed %q, want %q and %q", o.fired, o.changes, fired, changes)
			}
			t.Log(o)
			o.fired, o.changes = nil, nil // compared above
			checkClean(t, c, o, missingContent["V12 "+s.name]...)
			checkControl(t, r)
		})
	}
}

func TestStrategies(t *testing.T) {
	for _, s := range strategies {
		for _, v := range gitvectors.All() {
			if v.ID == "V12" && s.name != "A+" {
				continue // the result depends on the version of git: TestLazyFetch
			}
			t.Run(s.name+"/should_fire_no_marker_when_"+v.Condition, func(t *testing.T) {
				t.Parallel()
				r := v.Plant(t)
				c, o := observe(t, r, s)
				checkClean(t, c, o, missingContent[v.ID+" "+s.name]...)
				checkControl(t, r) // the vector was live while the collector ran
				t.Log(o)
			})
		}
		t.Run(s.name+"/should_leave_no_lock_file_in_user_repository_when_collection_runs_during_a_held_index_lock",
			func(t *testing.T) {
				t.Parallel()
				c, o := observe(t, gitvectors.HeldIndexLock().Plant(t), s)
				checkClean(t, c, o)
				t.Log(o)
			})
		t.Run(s.name+"/should_leave_real_index_unchanged_when_chosen_strategy_runs", func(t *testing.T) {
			t.Parallel()
			r := gitvectors.Plain().Plant(t)
			indexes := []string{r.Path("repo/.git/index"), r.Path("repo/.git/worktrees/side/index")}
			before := [][]byte{read(t, indexes[0]), read(t, indexes[1])}
			c, o := observe(t, r, s)
			checkClean(t, c, o)
			for i, index := range indexes {
				if !bytes.Equal(read(t, index), before[i]) {
					t.Errorf("%s has other bytes than before", index)
				}
			}
			t.Log(o)
		})
	}
}

// TestContentCommands guards what sets A+ apart. The vectors show it only with a
// git that ignores --no-lazy-fetch, and most runs have a newer one.
func TestContentCommands(t *testing.T) {
	t.Run("should_read_no_content_in_place_when_content_is_read_only_in_the_shadow_directory", func(t *testing.T) {
		r := gitvectors.Plain().Plant(t)
		c, _ := observe(t, r, shadowForContent)
		for _, call := range c.calls {
			reads := slices.Contains([]string{"G12", "G13", "G14", "G15", "G21"}, call.Method)
			findsRenames := slices.Contains(call.Args, "-M")
			if (reads || findsRenames) && call.GitEnv.Dir == "" {
				t.Errorf("%s runs in the repository of the user: git %q", call.Method, call.Args)
			}
		}
	})
}

// TestPlantedBareRepository repeats the commands that ran in a worktree inside
// the bare repository that V14 has there, as if the pass had started in it.
func TestPlantedBareRepository(t *testing.T) {
	for _, s := range strategies {
		t.Run(s.name+"/should_refuse_every_command_when_it_starts_in_a_planted_bare_repository", func(t *testing.T) {
			t.Parallel()
			r := vector(t, "V14").Plant(t)
			c, o := observe(t, r, s)
			checkClean(t, c, o)
			inPlace := slices.DeleteFunc(slices.Clone(c.calls), func(call proc.Spec) bool {
				// These ask for no repository, or for the shadow directory.
				return call.Method == "G1" || call.Method == "G5" || call.GitEnv.Dir != "" || call.Method == "A1"
			})
			c.failures = nil
			for _, call := range inPlace {
				c.run(call.Method, filepath.Join(call.Dir, gitvectors.BareRepository), call.GitEnv, call.Args...)
			}
			if len(c.fired) != 0 {
				t.Errorf("in the planted repository the collector started %q, want nothing", c.fired)
			}
			if len(inPlace) == 0 || len(c.failures) != len(inPlace) {
				t.Errorf("%d of %d commands failed, want all of them", len(c.failures), len(inPlace))
			}
		})
	}
}

func TestOperatorPrograms(t *testing.T) {
	for _, v := range gitvectors.OperatorPrograms() {
		for _, s := range []strategy{shadowDirectory, shadowForContent} {
			t.Run(s.name+"/should_start_it_when_a_shadow_directory_is_used_and_"+v.Condition, func(t *testing.T) {
				t.Parallel()
				r := v.Plant(t)
				_, o := observe(t, r, s)
				// The table says which commands start it. That can differ in another git.
				if got, want := len(o.fired) != 0, r.Live(); got != want {
					t.Errorf("the collector started %q, want the program of the operator: %t", o.fired, want)
				}
				t.Log(o)
			})
		}
		t.Run("should_start_nothing_when_a_private_index_is_used_and_"+v.Condition, func(t *testing.T) {
			t.Parallel()
			r := v.Plant(t)
			c, o := observe(t, r, privateIndex)
			checkClean(t, c, o)
			checkControl(t, r)
			t.Log(o)
		})
	}
}

var (
	committedLetters  = []string{"A added.txt", "M committed.txt", "R new name.txt"}
	shadowUncommitted = []string{"edited.txt", "staged away.txt", "staged.txt"}
	shadowCountsWant  = []gitparse.NumStat{
		{Path: "added.txt", Added: 3}, {Path: "committed.txt", Added: 1}, {Path: "edited.txt", Added: 5},
		{Path: "new name.txt", OldPath: "old name.txt", Added: 1},
		{Path: "staged here.txt", OldPath: "staged away.txt", Added: 1},
		{Path: "staged new.txt", Added: 4}, {Path: "staged.txt", Added: 2},
	}
)

func shadowLetters(staged ...string) map[string][]string {
	return map[string][]string{
		"G13": committedLetters, "G17": staged,
		"A5": {"M edited.txt", "R staged here.txt", "A staged new.txt", "M staged.txt"},
	}
}

var readTests = []struct {
	name        string
	strategy    strategy
	uncommitted []string
	working     []gitparse.NumStat
	patches     map[string]string // a line in the patch of each file
	letters     map[string][]string
}{
	{"should_read_names_lines_and_patches_when_a_shadow_directory_is_used", shadowDirectory,
		shadowUncommitted, shadowCountsWant,
		map[string]string{
			"committed.txt": "+committed.txt, line 21", "new name.txt": "rename from old name.txt",
			"edited.txt": "+edited.txt, line 25", "staged here.txt": "rename from staged away.txt"},
		shadowLetters("R staged here.txt", "A staged new.txt", "M staged.txt")},
	{"should_read_the_same_when_content_is_read_only_in_the_shadow_directory", shadowForContent,
		shadowUncommitted, shadowCountsWant,
		map[string]string{
			"committed.txt": "+committed.txt, line 21", "new name.txt": "rename from old name.txt",
			"edited.txt": "+edited.txt, line 25", "staged here.txt": "rename from staged away.txt"},
		shadowLetters("D staged away.txt", "A staged here.txt", "A staged new.txt", "M staged.txt")},
	{"should_read_names_of_uncommitted_work_when_a_private_index_is_used", privateIndex,
		[]string{"edited.txt", "touched.txt"}, nil,
		map[string]string{
			"committed.txt": "+committed.txt, line 21", "new name.txt": "rename from old name.txt"},
		map[string][]string{
			"G13": committedLetters, "G17": {"R staged here.txt", "A staged new.txt", "M staged.txt"},
			"G20": {"M edited.txt", "M touched.txt"}}},
}

// TestWhatIsRead shows that the commands read what they are for. A collector
// that finds nothing would start nothing either.
func TestWhatIsRead(t *testing.T) {
	for _, tt := range readTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := gitvectors.Plain().Plant(t)
			c, _ := observe(t, r, tt.strategy)
			for _, name := range gitvectors.Worktrees() {
				w := c.trees[r.Path(name)]
				checkNames(t, "committed", w.committed, "added.txt", "committed.txt", "new name.txt", "old name.txt")
				checkNames(t, "staged", w.staged, "staged away.txt", "staged here.txt", "staged new.txt", "staged.txt")
				checkNames(t, "uncommitted", w.uncommitted, tt.uncommitted...)
				checkNames(t, "untracked", w.untracked, "untracked.txt")
				if !slices.Equal(w.workingCounts, tt.working) {
					t.Errorf("counts of the working tree = %v, want %v", w.workingCounts, tt.working)
				}
				if !maps.EqualFunc(w.letters, tt.letters, slices.Equal) {
					t.Errorf("letters = %q, want %q", w.letters, tt.letters)
				}
				for file, line := range tt.patches {
					if !strings.Contains(w.patches[file], "\n"+line+"\n") {
						t.Errorf("the patch of %s is %q, want the line %q", file, w.patches[file], line)
					}
				}
			}
		})
	}
}

func checkNames(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s names = %q, want %q", what, got, want)
	}
}

func read(t *testing.T, file string) []byte {
	t.Helper()
	content, err := os.ReadFile(file)
	check(t, err)
	return content
}

// String is the row of the table, in Markdown.
func (o outcome) String() string {
	locks, index := "none", "no"
	var others []string
	for _, change := range o.changes {
		switch {
		case change.What == gitvectors.EntryChanged && strings.Contains(change.Path, ".git"):
			locks = "in " + change.Path
		case filepath.Base(change.Path) == "index":
			index = "yes"
		default:
			others = append(others, change.Path)
		}
	}
	if len(others) != 0 {
		index += ", but " + strings.Join(others, ", ")
	}
	programs := "none"
	if len(o.fired) != 0 {
		programs = strings.Join(o.fired, ", ")
	}
	return fmt.Sprintf("| %s | %s | %s | %s | %s | %d, %d ms | %.1f KiB |", o.vector, o.strategy, programs, locks, index,
		o.first.Milliseconds(), o.second.Milliseconds(), float64(o.size)/1024)
}
