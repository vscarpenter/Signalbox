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
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

var strategies = []strategy{shadowDirectory, privateIndex}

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

// expectedFailures are the commands that fail because a vector took away what
// they read. Everything else has to work.
func expectedFailures(vector, strategy string) []string {
	switch {
	case vector != "V12":
		return nil
	case strategy == "A":
		return []string{"A6: 128", "G12: 128", "G14: 128"}
	}
	return []string{"G12: 128", "G14: 128"}
}

func TestStrategies(t *testing.T) {
	for _, s := range strategies {
		for _, v := range gitvectors.All() {
			t.Run(s.name+"/should_fire_no_marker_when_"+v.Condition, func(t *testing.T) {
				t.Parallel()
				r := v.Plant(t)
				c, o := observe(t, r, s)
				checkClean(t, c, o, expectedFailures(v.ID, s.name)...)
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
	t.Run("should_start_the_programs_of_the_operator_when_a_shadow_directory_is_used", func(t *testing.T) {
		t.Parallel()
		r := gitvectors.OperatorPrograms().Plant(t)
		_, o := observe(t, r, shadowDirectory)
		// Which command starts them is in the table. A later git can differ there.
		started := map[string]bool{}
		for _, fired := range o.fired {
			_, program, _ := strings.Cut(fired, ": ")
			started[program] = true
		}
		if got := slices.Sorted(maps.Keys(started)); !slices.Equal(got, r.Vector.Programs) {
			t.Errorf("the collector started %q, want %q", got, r.Vector.Programs)
		}
		t.Log(o)
	})
	t.Run("should_start_none_when_a_private_index_is_used", func(t *testing.T) {
		t.Parallel()
		c, o := observe(t, gitvectors.OperatorPrograms().Plant(t), privateIndex)
		checkClean(t, c, o)
		t.Log(o)
	})
}

// TestWhatIsRead shows that the commands read what they are for. A collector
// that finds nothing would start nothing either.
func TestWhatIsRead(t *testing.T) {
	for _, tt := range []struct {
		name        string
		strategy    strategy
		uncommitted []string
		working     []gitparse.NumStat
		patches     map[string]string // a line in the patch of each file
	}{
		{"should_read_names_lines_and_patches_when_a_shadow_directory_is_used", shadowDirectory,
			[]string{"edited.txt", "staged away.txt", "staged.txt"},
			[]gitparse.NumStat{
				{Path: "added.txt", Added: 3}, {Path: "committed.txt", Added: 1}, {Path: "edited.txt", Added: 5},
				{Path: "new name.txt", OldPath: "old name.txt"}, {Path: "staged here.txt", OldPath: "staged away.txt"},
				{Path: "staged new.txt", Added: 4}, {Path: "staged.txt", Added: 2}},
			map[string]string{
				"committed.txt": "+committed.txt, line 21", "new name.txt": "rename from old name.txt",
				"edited.txt": "+edited.txt, line 25", "staged here.txt": "rename from staged away.txt"}},
		{"should_read_names_of_uncommitted_work_when_a_private_index_is_used", privateIndex,
			[]string{"edited.txt", "touched.txt"}, nil,
			map[string]string{
				"committed.txt": "+committed.txt, line 21", "new name.txt": "rename from old name.txt"}},
	} {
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
	for _, change := range o.changes {
		switch {
		case change.What == gitvectors.EntryChanged && strings.Contains(change.Path, ".git"):
			locks = "in " + change.Path
		case filepath.Base(change.Path) == "index":
			index = "yes"
		}
	}
	programs := "none"
	if len(o.fired) != 0 {
		programs = strings.Join(o.fired, ", ")
	}
	return fmt.Sprintf("| %s | %s | %s | %s | %s | %d, %d ms | %.1f KiB |", o.vector, o.strategy, programs, locks, index,
		o.first.Milliseconds(), o.second.Milliseconds(), float64(o.size)/1024)
}
