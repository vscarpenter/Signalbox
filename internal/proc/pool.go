package proc

import (
	"context"
	"errors"
)

// Limits is the number of children that each pool runs at once.
type Limits struct {
	GitPassChildren    int
	GitRequestChildren int
	GitHubChildren     int
}

// DefaultLimits returns the limits of section 5.1 of tasks/collectors/spec.md.
func DefaultLimits() Limits {
	return Limits{GitPassChildren: 4, GitRequestChildren: 2, GitHubChildren: 2}
}

// Pools has one pool for each kind of call, so that no kind can use up the
// places of another: a few slow repositories do not delay an approval.
type Pools struct {
	GitPass    Pool // the passes of the git collector
	GitRequest Pool // git behind a request, such as a fresh HEAD or a patch
	GitHub     Pool // gh
}

// NewPools returns pools with the given limits. A pool with a limit below 1
// refuses every call.
func NewPools(limits Limits) Pools {
	return Pools{
		GitPass:    newPool(limits.GitPassChildren),
		GitRequest: newPool(limits.GitRequestChildren),
		GitHub:     newPool(limits.GitHubChildren),
	}
}

// Pool runs a limited number of children at once. Its copies share the places.
type Pool struct {
	places chan struct{}
	run    func(context.Context, Spec) (Result, error)
}

func newPool(limit int) Pool {
	return Pool{places: make(chan struct{}, max(limit, 0)), run: Run}
}

// Run waits for a place and then does what the function Run does. The wait
// counts against the deadline of spec. If that passes first, nothing starts.
func (p Pool) Run(ctx context.Context, spec Spec) (Result, error) {
	if err := spec.check(); err != nil {
		return Result{}, err
	}
	if cap(p.places) == 0 {
		return Result{}, spec.failure(KindRefused, errors.New("the pool has no places"))
	}
	ctx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()

	select {
	case p.places <- struct{}{}:
		defer func() { <-p.places }()
	case <-ctx.Done():
	}
	// Asked again, because a place and the deadline can come at once.
	if ctx.Err() != nil {
		return Result{}, spec.stopped(ctx)
	}
	return p.run(ctx, spec)
}
