//go:build integration

package gitvectors_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/testutil/gitfix"
	"github.com/vscarpenter/Signalbox/internal/testutil/gitvectors"
)

// BenchmarkLargeRepository gives the times and the disk use of ADR-0014 for a
// worktree of 5000 files. No test runs it:
//
//	go test -tags=integration -run '^$' -bench . ./internal/testutil/gitvectors/
func BenchmarkLargeRepository(b *testing.B) {
	r := largeRepository(b)
	names := func(c *collector, w *worktree) { c.strategy.names(c, w) }
	measure(b, r, "names_when_the_shadow_directory_is_new", shadowDirectory, func(c *collector, w *worktree) {
		c.check(os.RemoveAll(c.shadow(w)))
		clear(c.loaded)
		w.copied = nil
		openShadow(c, w)
		names(c, w)
	})
	measure(b, r, "names_when_head_moved", shadowDirectory, func(c *collector, w *worktree) {
		clear(c.loaded)
		names(c, w)
	})
	measure(b, r, "names_when_nothing_moved", shadowDirectory, names)
	measure(b, r, "counts_and_patches", shadowDirectory, shadowCounts)
	measure(b, r, "names", privateIndex, names)
	for _, s := range strategies {
		measure(b, r, "commands_that_every_strategy_has", s, func(c *collector, _ *worktree) {
			c.read(r.Path(gitfix.MainWorktree), gitvectors.BaseRef)
		})
	}
}

// measure times one step of a strategy in the main worktree, after a pass has
// made what the step needs.
func measure(b *testing.B, r *gitvectors.Repository, name string, s strategy, step func(*collector, *worktree)) {
	b.Run(s.name+"/"+name, func(b *testing.B) {
		c := newCollector(b, r, s)
		defer func() { c.check(os.RemoveAll(c.data)) }()
		w := c.read(r.Path(gitfix.MainWorktree), gitvectors.BaseRef)
		s.names(c, &w)
		for b.Loop() {
			step(c, &w)
		}
		b.ReportMetric(float64(c.size())/1024, "KiB")
		b.ReportMetric(0, "ns/op")
		b.ReportMetric(float64(b.Elapsed().Milliseconds())/float64(b.N), "ms/op")
		if len(c.failures) != 0 {
			b.Errorf("failed commands: %q", c.failures)
		}
	})
}

// largeRepository has 5000 more files, two of them changed by the last commit.
func largeRepository(b *testing.B) *gitvectors.Repository {
	b.Helper()
	r := gitvectors.Plain().Plant(b)
	for i := range 5000 {
		name := fmt.Sprintf("tree/%02d/file %d.txt", i%100, i)
		r.Write(gitfix.MainWorktree+"/"+name, gitvectors.Lines(name, 100))
	}
	r.Git(gitfix.MainWorktree, "add", "tree")
	r.Git(gitfix.MainWorktree, "commit", "--quiet", "--message=tree", "--", "tree")
	// The base moves, or every file of the tree would count as work of the agent.
	r.SetRemoteRef(gitfix.FirstBranch, word(r.Git(gitfix.MainWorktree, "rev-parse", "HEAD")))
	for _, name := range []string{"tree/00/file 0.txt", "tree/01/file 1.txt"} {
		r.Write(gitfix.MainWorktree+"/"+name, gitvectors.Lines(name, 110))
	}
	r.Git(gitfix.MainWorktree, "commit", "--quiet", "--message=work", "--", "tree")
	r.Git(gitfix.MainWorktree, "repack", "-a", "-d", "--quiet")
	return r
}
