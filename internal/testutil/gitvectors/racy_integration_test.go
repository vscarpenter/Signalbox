//go:build integration

package gitvectors_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// rounds is how often TestRacyRounds stages a file and reads the worktree. With
// -count=4 it makes the 200 rounds of ADR-0014.
const rounds = 50

// TestRacyRounds does what an agent and the collector do: a file is staged, and
// a moment later the worktree is read. Whether git then takes the entry for
// racily clean depends on the clock, so one round proves nothing. V11 has the
// same state without the race.
func TestRacyRounds(t *testing.T) {
	for _, s := range strategies {
		t.Run(s.name+"/should_fire_no_marker_when_a_file_is_staged_and_read_at_once", func(t *testing.T) {
			t.Parallel()
			r := vector(t, "V7").Plant(t)
			inPlace := func() bool {
				r.Git(gitfix.MainWorktree, "diff-files", "--name-only")
				return len(r.Fired()) != 0
			}
			if inPlace() {
				t.Fatal("diff-files ran the filter before a file was staged, so the rounds would show nothing")
			}
			c := newCollector(t, r, s)
			w := c.inPlace(r.Path(gitfix.MainWorktree), gitvectors.BaseRef)
			live := 0
			for i := range rounds {
				r.Write(gitfix.MainWorktree+"/staged.txt", gitvectors.Lines(fmt.Sprintf("round %d", i), 20))
				r.Git(gitfix.MainWorktree, "add", "staged.txt")
				r.Fired() // the filter that the agent's own git add ran
				c.index(&w)
				s.names(c, &w)
				if !slices.Contains(w.uncommitted, "edited.txt") {
					t.Fatalf("round %d: uncommitted names = %q, want edited.txt among them", i, w.uncommitted)
				}
				if inPlace() {
					live++
				}
			}
			t.Logf("in place diff-files ran the filter in %d of %d rounds", live, rounds)
			if live == 0 {
				t.Error("the race never happened, so the rounds show nothing")
			}
			if len(c.fired) != 0 || len(c.failures) != 0 {
				t.Errorf("the collector started %q and failed in %q, want neither", c.fired, c.failures)
			}
		})
	}
}

// TestIndexTime is the second control of V11: what protects D is the time 0,
// and not that the copy is old.
func TestIndexTime(t *testing.T) {
	for _, seconds := range []int64{1, 2, 1_000_000_000} {
		t.Run(fmt.Sprintf("should_fire_marker_when_the_copy_of_the_index_has_the_time_%d", seconds), func(t *testing.T) {
			t.Parallel()
			r := vector(t, "V11").Plant(t)
			c := newCollector(t, r, privateIndex)
			w := c.probe(r.Path(gitfix.MainWorktree))
			index := c.copyIndex(&w, time.Unix(seconds, 0))
			c.withIndex("G19", &w, index, diffArgs("diff-files --name-only -z", "--")...)
			if len(c.fired) == 0 {
				t.Error("the filter did not run, want it to: the time 0 would then protect nothing")
			}
		})
	}
}
