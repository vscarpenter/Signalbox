package clock

import (
	"testing"
	"testing/synctest"
	"time"
)

// clocks lists both clocks with the way to move each. Every test in
// clockTests runs on both, so the manual clock cannot drift from the real one.
//
// Each test runs in a synctest bubble, where the time package, and with it
// the system clock, runs on fake time: the time.Sleep below takes no real time.
var clocks = []struct {
	name  string
	start func() (c Clock, advance func(time.Duration))
}{
	{"system", func() (Clock, func(time.Duration)) {
		return System(), func(d time.Duration) {
			time.Sleep(d)
			synctest.Wait()
		}
	}},
	{"manual", func() (Clock, func(time.Duration)) {
		m := NewManual(epoch)
		m.OnStep(synctest.Wait)
		return m, m.Advance
	}},
}

// epoch is where the manual clock starts in these tests.
var epoch = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

var clockTests = []struct {
	name string
	test func(t *testing.T, c Clock, advance func(time.Duration))
}{
	{"should_show_the_time_that_has_passed_when_read", func(t *testing.T, c Clock, advance func(time.Duration)) {
		begin := c.Now()
		advance(90 * time.Second)
		if got := c.Now().Sub(begin); got != 90*time.Second {
			t.Errorf("time passed = %v, want 1m30s", got)
		}
	}},
	{"should_fire_timer_when_clock_advances_past_deadline", func(t *testing.T, c Clock, advance func(time.Duration)) {
		deadline := c.Now().Add(time.Minute)
		timer := c.NewTimer(time.Minute)

		advance(time.Minute - time.Nanosecond)
		wantNothing(t, timer.C())
		advance(time.Second)
		wantTime(t, timer.C(), deadline)
		advance(time.Hour)
		wantNothing(t, timer.C())
	}},
	{"should_fire_timer_at_once_when_duration_is_zero_or_negative", func(t *testing.T, c Clock, _ func(time.Duration)) {
		for _, d := range []time.Duration{0, -time.Minute} {
			wantTime(t, c.NewTimer(d).C(), c.Now())
		}
	}},
	{"should_not_fire_timer_when_stopped_before_deadline", func(t *testing.T, c Clock, advance func(time.Duration)) {
		timer := c.NewTimer(time.Minute)

		wantStop(t, timer, true)
		advance(time.Hour)
		wantNothing(t, timer.C())
		wantStop(t, timer, false)
	}},
	{"should_take_the_time_back_when_a_fired_timer_is_stopped_unread", func(t *testing.T, c Clock, advance func(time.Duration)) {
		timer := c.NewTimer(time.Minute)
		advance(time.Minute)

		wantStop(t, timer, true)
		wantNothing(t, timer.C())
	}},
	{"should_report_false_when_a_timer_is_stopped_after_it_was_read", func(t *testing.T, c Clock, advance func(time.Duration)) {
		deadline := c.Now().Add(time.Minute)
		timer := c.NewTimer(time.Minute)
		advance(time.Minute)
		wantTime(t, timer.C(), deadline)

		wantStop(t, timer, false)
	}},
	{"should_deliver_on_after_channel_when_duration_has_passed", func(t *testing.T, c Clock, advance func(time.Duration)) {
		begin := c.Now()
		wantTime(t, c.After(0), begin)
		wantTime(t, c.After(-time.Minute), begin)
		after := c.After(time.Minute)

		advance(time.Minute - time.Nanosecond)
		wantNothing(t, after)
		advance(time.Nanosecond)
		wantTime(t, after, begin.Add(time.Minute))
	}},
	{"should_tick_once_per_interval_when_advanced_by_several_intervals", testEveryTick},
	{"should_drop_ticks_when_the_last_one_was_not_read", func(t *testing.T, c Clock, advance func(time.Duration)) {
		begin := c.Now()
		ticker := c.NewTicker(time.Minute)
		defer ticker.Stop()

		advance(3*time.Minute + time.Second)
		wantTime(t, ticker.C(), begin.Add(time.Minute))
		wantNothing(t, ticker.C())
		advance(time.Minute)
		wantTime(t, ticker.C(), begin.Add(4*time.Minute))
	}},
	{"should_not_tick_when_the_ticker_is_stopped", func(t *testing.T, c Clock, advance func(time.Duration)) {
		begin := c.Now()
		ticker := c.NewTicker(time.Minute)
		advance(time.Minute)
		wantTime(t, ticker.C(), begin.Add(time.Minute))
		advance(time.Minute)

		ticker.Stop() // takes the unread second tick back
		wantNothing(t, ticker.C())
		advance(time.Hour)
		wantNothing(t, ticker.C())
	}},
	{"should_panic_when_ticker_interval_is_not_positive", func(t *testing.T, c Clock, _ func(time.Duration)) {
		for _, d := range []time.Duration{0, -time.Minute} {
			wantPanic(t, func() { c.NewTicker(d) })
		}
	}},
}

// testEveryTick advances once by three intervals. A goroutine that reads has
// to get every tick, and has to get it while the clock shows that tick's time.
func testEveryTick(t *testing.T, c Clock, advance func(time.Duration)) {
	type tick struct{ stamp, now time.Time }
	begin := c.Now()
	ticker := c.NewTicker(time.Minute)
	done := make(chan struct{})
	var ticks []tick
	go func() {
		for {
			select {
			case stamp := <-ticker.C():
				ticks = append(ticks, tick{stamp, c.Now()})
			case <-done:
				return
			}
		}
	}()

	advance(3*time.Minute + time.Second)
	ticker.Stop()
	close(done)
	synctest.Wait()

	if len(ticks) != 3 {
		t.Fatalf("got %d ticks, want 3: %v", len(ticks), ticks)
	}
	for i, got := range ticks {
		want := begin.Add(time.Duration(i+1) * time.Minute)
		if !got.stamp.Equal(want) || !got.now.Equal(want) {
			t.Errorf("tick %d = %v, read at %v, want both %v", i+1, got.stamp, got.now, want)
		}
	}
}

func TestClock(t *testing.T) {
	for _, clock := range clocks {
		for _, tt := range clockTests {
			t.Run(clock.name+"/"+tt.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					c, advance := clock.start()
					tt.test(t, c, advance)
				})
			})
		}
	}
}

// wantTime checks that ch holds want.
func wantTime(t *testing.T, ch <-chan time.Time, want time.Time) {
	t.Helper()
	select {
	case got := <-ch:
		if !got.Equal(want) {
			t.Errorf("channel holds %v, want %v", got, want)
		}
	default:
		t.Errorf("channel is empty, want %v", want)
	}
}

// wantNothing checks that ch is empty.
func wantNothing(t *testing.T, ch <-chan time.Time) {
	t.Helper()
	select {
	case got := <-ch:
		t.Errorf("channel holds %v, want nothing", got)
	default:
	}
}

func wantStop(t *testing.T, timer Timer, want bool) {
	t.Helper()
	if got := timer.Stop(); got != want {
		t.Errorf("Stop() = %t, want %t", got, want)
	}
}

func wantPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("no panic, want one")
		}
	}()
	f()
}
