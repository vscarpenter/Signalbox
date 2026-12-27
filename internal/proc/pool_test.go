package proc

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// fakeChildren stands in for Run. Each child runs until the test lets one end
// or its context has ended.
type fakeChildren struct {
	running, started atomic.Int32
	end              chan struct{}
}

// into makes pool start fake children. Call it inside the bubble.
func (f *fakeChildren) into(pool *Pool) {
	f.end = make(chan struct{})
	pool.run = func(ctx context.Context, _ Spec) (Result, error) {
		f.started.Add(1)
		f.running.Add(1)
		defer f.running.Add(-1)
		select {
		case <-f.end:
		case <-ctx.Done():
		}
		return Result{}, nil
	}
}

func (f *fakeChildren) check(t *testing.T, when string, running, started int32) {
	t.Helper()
	if r, s := f.running.Load(), f.started.Load(); r != running || s != started {
		t.Errorf("%s: %d children run and %d were started, want %d and %d", when, r, s, running, started)
	}
}

func TestPools(t *testing.T) {
	pools := map[string]struct {
		places int32
		choose func(*Pools) (pool *Pool, others [2]*Pool)
	}{
		"git_passes": {4, func(p *Pools) (*Pool, [2]*Pool) {
			return &p.GitPass, [2]*Pool{&p.GitRequest, &p.GitHub}
		}},
		"git_requests": {2, func(p *Pools) (*Pool, [2]*Pool) {
			return &p.GitRequest, [2]*Pool{&p.GitPass, &p.GitHub}
		}},
		"github": {2, func(p *Pools) (*Pool, [2]*Pool) {
			return &p.GitHub, [2]*Pool{&p.GitPass, &p.GitRequest}
		}},
	}
	for name, tt := range pools {
		t.Run("should_limit_concurrent_processes_when_many_are_requested/"+name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				all := NewPools(DefaultLimits())
				pool, others := tt.choose(&all)
				testLimit(t, pool, others, tt.places)
			})
		})
	}
}

// testLimit asks pool for three children more than it has places.
func testLimit(t *testing.T, pool *Pool, others [2]*Pool, places int32) {
	var full fakeChildren
	var free [2]fakeChildren
	full.into(pool)
	free[0].into(others[0])
	free[1].into(others[1])
	var calls sync.WaitGroup
	call := func(pool *Pool) {
		calls.Go(func() {
			if _, err := pool.Run(t.Context(), missingSpec()); err != nil {
				t.Errorf("call: %v", err)
			}
		})
	}

	for range places + 3 {
		call(pool)
	}
	synctest.Wait()
	full.check(t, "after all calls", places, places)

	call(others[0])
	call(others[1])
	synctest.Wait()
	free[0].check(t, "another pool beside the full one", 1, 1)
	free[1].check(t, "another pool beside the full one", 1, 1)

	full.end <- struct{}{}
	synctest.Wait()
	full.check(t, "after one child has ended", places, places+1)

	close(full.end)
	close(free[0].end)
	close(free[1].end)
	calls.Wait()
	full.check(t, "at the end", 0, places+3)
}

// waitForPlace runs wait while the only place of a pool is taken, and returns
// how long it took and its error.
func waitForPlace(t *testing.T, wait func(context.Context, Pool) error) (time.Duration, error) {
	var children fakeChildren
	pool := newPool(1)
	children.into(&pool)
	var first sync.WaitGroup
	first.Go(func() {
		if _, err := pool.Run(t.Context(), missingSpec()); err != nil {
			t.Errorf("first call: %v", err)
		}
	})
	synctest.Wait()

	// Ends the wait of a pool that never gives up.
	ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
	defer cancel()
	start := time.Now()
	err := wait(ctx, pool)
	elapsed := time.Since(start)

	children.check(t, "after the wait", 1, 1)
	close(children.end)
	first.Wait()
	return elapsed, err
}

func TestPoolWaiting(t *testing.T) {
	t.Run("should_give_up_waiting_for_a_slot_when_deadline_passes", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			elapsed, err := waitForPlace(t, func(ctx context.Context, pool Pool) error {
				spec := missingSpec()
				spec.Timeout = 5 * time.Second
				_, err := pool.Run(ctx, spec)
				return err
			})
			checkKind(t, err, KindTimedOut)
			if !errors.Is(err, context.DeadlineExceeded) || elapsed != 5*time.Second {
				t.Errorf("error = %v after %v, want the deadline after 5s", err, elapsed)
			}
		})
	})
	t.Run("should_give_up_waiting_for_a_slot_when_the_caller_cancels", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			elapsed, err := waitForPlace(t, func(ctx context.Context, pool Pool) error {
				ctx, cancel := context.WithCancel(ctx)
				time.AfterFunc(time.Second, cancel)
				_, err := pool.Run(ctx, missingSpec())
				return err
			})
			checkKind(t, err, KindCanceled)
			if elapsed != time.Second {
				t.Errorf("gave up after %v, want 1s", elapsed)
			}
		})
	})
}

func TestPoolDeadline(t *testing.T) {
	t.Run("should_end_the_child_at_the_deadline_of_the_call_when_it_waited_for_a_place", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var children fakeChildren
			pool := newPool(1)
			children.into(&pool)
			var first sync.WaitGroup
			first.Go(func() { pool.Run(t.Context(), missingSpec()) })
			synctest.Wait()
			// The only place comes back 3 s after the call and 2 s before its deadline.
			time.AfterFunc(3*time.Second, func() { children.end <- struct{}{} })

			// Ends a child that does not know the deadline of the call.
			ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
			defer cancel()
			spec := missingSpec()
			spec.Timeout = 5 * time.Second
			start := time.Now()
			pool.Run(ctx, spec)
			if elapsed := time.Since(start); elapsed != spec.Timeout {
				t.Errorf("the child ended %v after the call, want %v", elapsed, spec.Timeout)
			}
			first.Wait()
			children.check(t, "at the end", 0, 2)
		})
	})
	t.Run("should_start_nothing_when_a_place_and_the_deadline_arrive_together", func(t *testing.T) {
		started := 0
		pool := newPool(1)
		pool.run = func(context.Context, Spec) (Result, error) {
			started++
			return Result{}, nil
		}
		expired, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
		defer cancel()
		// A select takes either of two ready channels, so one call proves nothing.
		for range 100 {
			_, err := pool.Run(expired, missingSpec())
			checkKind(t, err, KindTimedOut)
		}
		if started != 0 {
			t.Errorf("%d of 100 calls started a child", started)
		}
	})
}

func TestPoolRefusal(t *testing.T) {
	t.Run("should_refuse_at_once_when_the_pool_is_full_and_the_spec_is_bad", func(t *testing.T) {
		pool := newPool(1)
		pool.places <- struct{}{}
		for _, tt := range refusalTests {
			spec := missingSpec()
			tt.change(&spec)
			// A call that waited would end with the context, as timed out.
			ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
			_, err := pool.Run(ctx, spec)
			cancel()
			if err == nil || err.Error() != tt.want {
				t.Errorf("error = %v, want %s", err, tt.want)
			}
		}
	})
}

func TestPoolWithoutPlaces(t *testing.T) {
	t.Run("should_refuse_every_call_when_a_pool_has_no_places", func(t *testing.T) {
		negative := NewPools(Limits{GitPassChildren: -1})
		for name, pool := range map[string]Pool{
			"zero value": {}, "limit 0": negative.GitHub, "limit -1": negative.GitPass,
		} {
			_, err := pool.Run(t.Context(), missingSpec())
			if want := "proc: probe: refused: the pool has no places"; err == nil || err.Error() != want {
				t.Errorf("%s: error = %v, want %s", name, err, want)
			}
		}
	})
}
