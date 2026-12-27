//go:build integration

package gitvectors_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// lists are what a worktree shows by G12, G18 and G19.
type lists struct {
	binary    []string // files of commits whose lines git does not count
	untracked []string
	unstaged  []string
}

const (
	outside   = gitvectors.OutsideDirectory + "/"
	table     = outside + "table.txt"
	newFile   = outside + "new.txt"
	ignored   = outside + "ignored.key"
	trackedIn = outside + "deep/out.txt"
)

// missingTests have an object that git looks for only while it makes a list. It
// goes on without the object, so the list is a wrong one and git exits with 0.
var missingTests = []struct {
	condition   string
	object      string
	sparseIndex bool
	rows        []string // the commands that answer something else
	silent      bool     // git writes no message
	want        lists
}{
	// The ignored file can hold a secret, and is listed as an untracked one.
	{"an_ignore_file_is_missing", "HEAD:" + outside + ".gitignore", false, []string{"G18"}, true, lists{
		binary:    []string{gitvectors.GeneratedFile, table},
		untracked: []string{ignored, newFile, "untracked.txt"},
		unstaged:  []string{"edited.txt", trackedIn},
	}},
	{"an_attributes_file_is_missing", "HEAD:" + outside + ".gitattributes", false, []string{"G12"}, true, lists{
		binary:    []string{gitvectors.GeneratedFile},
		untracked: []string{newFile, "untracked.txt"},
		unstaged:  []string{"edited.txt", trackedIn},
	}},
	// G12 fails here, with every form of the call.
	{"a_directory_of_a_sparse_index_is_missing", "HEAD:" + gitvectors.OutsideDirectory, true,
		[]string{"G18", "G19", "G20"}, false, lists{
			untracked: []string{trackedIn, ignored, newFile, "untracked.txt"},
			unstaged:  []string{"edited.txt"},
		}},
}

// TestMissingContent shows what the ways to forbid a lazy fetch do to a list in a
// partial clone. The commands run in place under every strategy, G19 and G20
// under D only.
func TestMissingContent(t *testing.T) {
	right := lists{
		binary:    []string{gitvectors.GeneratedFile, table},
		untracked: []string{newFile, "untracked.txt"},
		unstaged:  []string{"edited.txt", trackedIn},
	}
	for _, form := range []struct {
		name          string
		option, guard bool
	}{
		{"should_answer_wrongly_when_a_call_has_the_option_and_", true, false},
		{"should_answer_wrongly_when_a_call_has_the_option_and_the_guard_and_", true, true},
		{"should_fail_when_a_call_has_only_the_guard_and_", false, true},
		{"should_start_a_program_when_a_call_has_neither_and_", false, false},
	} {
		for _, tt := range missingTests {
			t.Run(form.name+tt.condition, func(t *testing.T) {
				t.Parallel()
				r := gitvectors.PartialClone(tt.sparseIndex).Plant(t)
				s := privateIndex
				s.lazy, s.guarded = !form.option, form.guard
				c := newCollector(t, r, s)
				if got := c.lists(); !reflect.DeepEqual(got, right) {
					t.Errorf("with all content the lists are %q, want %q", got, right)
				}
				if len(c.failures) != 0 || len(c.fired) != 0 {
					t.Errorf("with all content %q failed and %q started, want neither", c.failures, c.fired)
				}
				clear(c.messages)
				r.Lose(tt.object)
				got := c.lists()
				fails, starts := form.guard && !form.option, !form.guard && !form.option
				for _, row := range tt.rows {
					if failed := slices.Contains(c.failures, row+": 128"); failed != fails {
						t.Errorf("%s failed: %t, want %t", row, failed, fails)
					}
					if started := slices.Contains(c.fired, row+": promisor"); started != starts {
						t.Errorf("%s started the program: %t, want %t", row, started, starts)
					}
					if message := c.messages[row]; form.option && tt.silent && message != "" {
						t.Errorf("%s says %q, want nothing", row, message)
					}
				}
				if len(c.fired) != 0 && !starts {
					t.Errorf("the collector started %q, want nothing", c.fired)
				}
				if !fails && !reflect.DeepEqual(got, tt.want) {
					t.Errorf("the lists are %q, want %q", got, tt.want)
				}
			})
		}
	}
}

// lists reads the main worktree.
func (c *collector) lists() lists {
	c.t.Helper()
	w := c.read(c.r.Path(gitfix.MainWorktree), gitvectors.BaseRef)
	c.strategy.names(c, &w)
	return lists{binary: binary(w.committedCounts), untracked: w.untracked, unstaged: w.uncommitted}
}
