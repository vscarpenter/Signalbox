// Package ghrun runs the GitHub CLI, and is the only package that does. A scan
// in its tests fails when another one starts gh.
//
// It has one method for each command of section 6.3 of tasks/collectors/spec.md,
// and all of them only read. The repository comes from an Identity and is named
// in every call, so that nothing depends on a directory or a variable. No method
// takes an argument of gh.
//
// gh uses its own credential store. This package never reads, passes or keeps a
// token, and no error of it repeats what gh printed.
package ghrun

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
)

// Options are the values of section 5.1 of tasks/collectors/spec.md that a call
// of gh needs.
type Options struct {
	Dir                string        // where gh runs: the data directory, never a repository
	Timeout            time.Duration // of each call, the wait for a place in the pool included
	MaxOutputBytes     int
	MaxErrorBytes      int
	OpenListLimit      int // pull requests in the open list
	MergedListLimit    int // pull requests in the merged list
	RequiredQueryPulls int // pull requests in one query for required checks
}

// DefaultOptions returns the options for a data directory, an absolute path.
func DefaultOptions(dir string) Options { return Options{} }

// Runner starts gh. Its methods can be called at the same time.
type Runner struct {
	run     func(context.Context, proc.Spec) (proc.Result, error)
	find    func() (string, error)
	options Options
	path    atomic.Value // the string that the last probe found, or ""
}

// New returns a Runner that takes its places from pool, which is the pool
// GitHub of proc.Pools.
func New(pool proc.Pool, options Options) *Runner { return &Runner{options: options} }
