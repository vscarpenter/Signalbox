package clock

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestManual(t *testing.T) {
	t.Run("should_return_set_time_when_manual_clock_is_read", func(t *testing.T) {
		m := NewManual(epoch)
		wantNow(t, m, epoch)
		m.Set(epoch.Add(time.Hour))
		wantNow(t, m, epoch.Add(time.Hour))
		m.Advance(time.Minute)
		wantNow(t, m, epoch.Add(time.Hour+time.Minute))
	})
	t.Run("should_fire_timer_when_manual_clock_is_set_past_deadline", func(t *testing.T) {
		m := NewManual(epoch)
		timer := m.NewTimer(time.Minute)
		m.Set(epoch.Add(time.Hour))
		wantTime(t, timer.C(), epoch.Add(time.Minute))
	})
	t.Run("should_fire_only_once_when_timer_duration_is_zero_or_less", func(t *testing.T) {
		for _, d := range []time.Duration{0, -time.Minute} {
			m := NewManual(epoch)
			timer := m.NewTimer(d)
			wantTime(t, timer.C(), epoch)
			m.Advance(time.Hour)
			wantNothing(t, timer.C())
		}
	})
	t.Run("should_keep_its_time_when_manual_clock_is_moved_by_zero", func(t *testing.T) {
		m := NewManual(epoch)
		m.Set(epoch)
		m.Advance(0)
		wantNow(t, m, epoch)
	})
	t.Run("should_panic_when_manual_clock_is_moved_backwards", func(t *testing.T) {
		m := NewManual(epoch)
		wantPanic(t, func() { m.Set(epoch.Add(-time.Nanosecond)) })
		wantPanic(t, func() { m.Advance(-time.Nanosecond) })
		wantNow(t, m, epoch)
	})
	t.Run("should_panic_when_the_step_function_moves_the_clock", func(t *testing.T) {
		m := NewManual(epoch)
		m.NewTimer(time.Minute)
		m.OnStep(func() { m.Advance(time.Second) })
		wantPanic(t, func() { m.Advance(time.Hour) })
	})
	t.Run("should_fire_deadlines_in_time_order_when_timers_and_tickers_are_mixed", testFiringOrder)
	t.Run("should_fire_a_timer_started_by_a_receiver_when_it_falls_within_the_same_advance", testChainedTimers)
	t.Run("should_let_synctest_wait_return_when_goroutines_block_on_manual_timers", testDurablyBlocked)
	t.Run("should_stay_consistent_when_timers_are_created_and_stopped_while_the_clock_advances", testConcurrentUse)
}

func wantNow(t *testing.T, m *Manual, want time.Time) {
	t.Helper()
	if got := m.Now(); !got.Equal(want) {
		t.Errorf("Now() = %v, want %v", got, want)
	}
}

// testFiringOrder reads every channel after each step, so a step that fired
// more than one deadline, or the wrong one, shows in the order.
func testFiringOrder(t *testing.T) {
	m := NewManual(epoch)
	channels := []struct {
		name string
		c    <-chan time.Time
	}{
		{"timer-5s", m.NewTimer(5 * time.Second).C()},
		{"ticker-2s", m.NewTicker(2 * time.Second).C()},
		{"after-4s", m.After(4 * time.Second)}, // due together with the second tick
		{"timer-1s", m.NewTimer(time.Second).C()},
	}
	var got []string
	m.OnStep(func() {
		for _, ch := range channels {
			select {
			case stamp := <-ch.c:
				wantNow(t, m, stamp)
				got = append(got, ch.name+"@"+stamp.Sub(epoch).String())
			default:
			}
		}
	})

	m.Advance(6 * time.Second)

	// At 4 s the ticker goes first, because it was created first.
	want := []string{"timer-1s@1s", "ticker-2s@2s", "ticker-2s@4s", "after-4s@4s", "timer-5s@5s", "ticker-2s@6s"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
	wantNow(t, m, epoch.Add(6*time.Second))
}

// testChainedTimers has a goroutine that starts its next timer only when the
// last one has fired, as a retry loop does.
func testChainedTimers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewManual(epoch)
		m.OnStep(synctest.Wait)
		var got []time.Duration
		go func() {
			for range 3 {
				select {
				case stamp := <-m.After(time.Minute):
					got = append(got, stamp.Sub(epoch))
				case <-t.Context().Done():
					return
				}
			}
		}()
		synctest.Wait() // the first timer exists

		m.Advance(time.Hour)

		if want := []time.Duration{time.Minute, 2 * time.Minute, 3 * time.Minute}; !slices.Equal(got, want) {
			t.Errorf("fired at %v, want %v", got, want)
		}
	})
}

// testDurablyBlocked relies on synctest.Test as well: it fails when a
// goroutine is left behind in the bubble.
func testDurablyBlocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := NewManual(epoch)
		woken := 0
		go func() {
			select {
			case <-m.NewTimer(time.Minute).C():
				woken++
			case <-t.Context().Done():
			}
		}()

		synctest.Wait()
		if woken != 0 {
			t.Error("the goroutine ran on before the deadline")
		}
		m.Advance(time.Minute)
		synctest.Wait()
		if woken != 1 {
			t.Error("the goroutine still waits after the deadline")
		}
	})
}

// testConcurrentUse is for the race detector. It also checks that a timer
// that was not stopped in time did deliver.
func testConcurrentUse(t *testing.T) {
	m := NewManual(epoch)
	var users sync.WaitGroup
	for range 8 {
		users.Go(func() {
			for range 200 {
				ticker := m.NewTicker(time.Second)
				timer := m.NewTimer(2 * time.Second)
				m.Now()
				ticker.Stop()
				if !timer.Stop() {
					t.Error("Stop() = false for a timer that nobody read")
				}
			}
		})
	}
	for range 1000 {
		m.Advance(time.Second)
	}
	users.Wait()

	wantNow(t, m, epoch.Add(1000*time.Second))
	timer := m.NewTimer(time.Second)
	m.Advance(time.Second)
	wantTime(t, timer.C(), epoch.Add(1001*time.Second))
}
