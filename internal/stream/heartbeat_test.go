package stream

import (
	"maps"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// A window has a goroutine as long as it is open. A test that leaves one open
// closes the broker, because the bubble waits for every goroutine.
var heartbeatTests = []brokerTest{
	{"should_coalesce_heartbeats_when_several_arrive_for_one_task_within_a_second", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		for _, title := range []string{"one", "two", "three"} {
			broker.Publish(heartbeat(taskA, title))
			broker.Publish(heartbeat(taskB, title))
			c.Advance(300 * time.Millisecond)
		}
		// The first of each task goes out at once: two tasks do not share a window.
		wantEvents(t, sub, "1 task_a one", "2 task_b one")

		c.Advance(5 * time.Second)
		wantEvents(t, sub, "3 task_a three", "4 task_b three")
	}},
	{"should_deliver_the_newest_heartbeat_when_the_coalescing_window_ends", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		broker.Publish(heartbeat(taskA, "one"))
		broker.Publish(heartbeat(taskA, "two"))
		broker.Publish(heartbeat(taskA, "three"))
		received(sub)

		c.Advance(time.Second - time.Nanosecond)
		wantEvents(t, sub)
		c.Advance(time.Nanosecond)
		wantEvents(t, sub, "2 task_a three")
	}},
	{"should_send_state_change_at_once_and_drop_the_held_heartbeat_for_that_task", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		broker.Publish(heartbeat(taskA, "one"))
		broker.Publish(heartbeat(taskA, "held"))
		broker.Publish(taskChange(taskA, "new state"))
		wantEvents(t, sub, "1 task_a one", "2 task_a new state")

		c.Advance(5 * time.Second)
		wantEvents(t, sub)
	}},
	{"should_keep_the_held_heartbeat_when_another_entity_changes", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		broker.Publish(heartbeat(taskA, "one"))
		broker.Publish(heartbeat(taskA, "held"))
		broker.Publish(taskChange(taskB, "new state"))
		// Two entities of different types can have the same id, as a
		// repository and its health do.
		broker.Publish(repoChange(taskA, "new repo"))
		wantEvents(t, sub, "1 task_a one", "2 task_b new state", "3 task_a new repo")

		c.Advance(time.Second)
		wantEvents(t, sub, "4 task_a held")
	}},
	{"should_send_one_heartbeat_per_second_when_they_never_stop", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		for beat := range 13 {
			broker.Publish(heartbeat(taskA, strconv.Itoa(beat)))
			c.Advance(250 * time.Millisecond)
		}
		wantEvents(t, sub, "1 task_a 0", "2 task_a 3", "3 task_a 7", "4 task_a 11")
	}},
	{"should_hold_a_heartbeat_until_the_window_ends_when_a_state_change_came_first", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		broker.Publish(heartbeat(taskA, "one"))
		c.Advance(400 * time.Millisecond)
		broker.Publish(taskChange(taskA, "new state"))
		broker.Publish(heartbeat(taskA, "two"))
		c.Advance(599 * time.Millisecond)
		wantEvents(t, sub, "1 task_a one", "2 task_a new state")

		c.Advance(time.Millisecond)
		wantEvents(t, sub, "3 task_a two")
	}},
	{"should_send_a_heartbeat_at_once_when_no_heartbeat_was_sent_in_the_last_second", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		defer broker.Close()
		sub := broker.Subscribe()
		broker.Publish(taskChange(taskA, "new state"))
		broker.Publish(heartbeat(taskA, "one"))
		c.Advance(time.Second)
		broker.Publish(heartbeat(taskA, "two"))
		wantEvents(t, sub, "1 task_a new state", "2 task_a one", "3 task_a two")
	}},
	{"should_forget_a_task_when_its_window_ends_without_a_held_heartbeat", 8, func(t *testing.T, broker *Broker, c *clock.Manual) {
		broker.Publish(heartbeat(taskA, "one"))
		broker.Publish(heartbeat(taskA, "two"))
		c.Advance(time.Second)
		wantWindows(t, broker, 1) // the held one has just gone out
		c.Advance(time.Second)
		wantWindows(t, broker, 0)
		// The broker stays open: if the goroutine of the window were left, the
		// bubble would now report a deadlock.
	}},
	{"should_send_nothing_more_when_the_broker_closes_with_a_held_heartbeat", 8, func(t *testing.T, _ *Broker, c *clock.Manual) {
		timers := &recordingClock{Manual: c}
		broker := NewBroker(timers, 8)
		sub := broker.Subscribe()
		broker.Publish(heartbeat(taskA, "one"))
		broker.Publish(heartbeat(taskA, "held"))
		wantWindows(t, broker, 1)

		broker.Close()
		synctest.Wait()
		wantWindows(t, broker, 0)
		for _, timer := range timers.started {
			if timer.Stop() {
				t.Error("a timer still runs, want it stopped")
			}
		}
		c.Advance(5 * time.Second)
		wantEvents(t, sub, "1 task_a one")
		wantEnded(t, sub, EndedByClose)
	}},
}

func TestHeartbeats(t *testing.T) { runBrokerTests(t, heartbeatTests) }

// A subscriber can join while a heartbeat is held. Its snapshot then holds an
// older row than that, the same one, or a newer one, which is stored but not
// published yet when the window ends.
func TestJoinWithHeldHeartbeat(t *testing.T) {
	for _, tt := range []struct {
		name, snapshot string
		later          []Change // published after the held heartbeat went out
	}{
		{"older_row", "older", nil},
		{"held_row", "held", nil},
		{"newer_row_of_a_state_change", "newer", []Change{taskChange(taskA, "newer")}},
		{"newer_row_of_a_heartbeat", "newer", []Change{heartbeat(taskA, "newer")}},
	} {
		t.Run("should_reach_the_same_state_when_the_snapshot_has_the_"+tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := newManualClock()
				broker := NewBroker(c, 8)
				defer broker.Close()
				early := broker.Subscribe()
				broker.Publish(heartbeat(taskA, "older"))
				broker.Publish(heartbeat(taskA, "held"))

				lateState, late := subscribeWithState(t, broker, entities{taskA: tt.snapshot}, nil)
				c.Advance(time.Second)
				wantLate := []string{"held"}
				for _, change := range tt.later {
					broker.Publish(change)
					wantLate = append(wantLate, "newer")
				}
				c.Advance(time.Second) // a newer heartbeat waits for the end of the next window

				lateEvents := received(late)
				if got := titles(lateEvents); !slices.Equal(got, wantLate) {
					t.Errorf("events of the late subscriber = %q, want %q", got, wantLate)
				}
				lateState.replay(lateEvents)
				earlyState := entities{}
				earlyState.replay(received(early))
				want := entities{taskA: wantLate[len(wantLate)-1]}
				if !maps.Equal(earlyState, want) || !maps.Equal(lateState, want) {
					t.Errorf("early = %v, late = %v, want both %v", earlyState, lateState, want)
				}
			})
		})
	}
}

// endOfWindowRaces begin with a broker that has sent the heartbeat "one" to sub
// and holds the heartbeat "held". endWindow fires the timer of its window. The
// goroutine of the window then meets the next call of the test on the way.
var endOfWindowRaces = []struct {
	name string
	race func(t *testing.T, broker *Broker, sub *Subscription, endWindow func())
}{
	{"should_not_send_the_held_heartbeat_after_a_state_change_when_the_window_ends_with_it", func(t *testing.T, broker *Broker, sub *Subscription, endWindow func()) {
		endWindow()
		broker.Publish(taskChange(taskA, "new state"))
		synctest.Wait()
		wantOneOf(t, sub, []string{"one", "held", "new state"}, []string{"one", "new state"})
	}},
	{"should_send_nothing_after_the_end_when_the_broker_closes_as_a_window_ends", func(t *testing.T, broker *Broker, sub *Subscription, endWindow func()) {
		endWindow()
		broker.Close()
		synctest.Wait()
		wantOneOf(t, sub, []string{"one", "held"}, []string{"one"})
		wantEnded(t, sub, EndedByClose)
		wantWindows(t, broker, 0)
	}},
	{"should_still_deliver_to_the_others_when_a_subscriber_cancels_as_a_window_ends", func(t *testing.T, broker *Broker, sub *Subscription, endWindow func()) {
		other := broker.Subscribe()
		endWindow()
		sub.Cancel()
		synctest.Wait()
		wantOneOf(t, sub, []string{"one", "held"}, []string{"one"})
		wantEvents(t, other, "2 task_a held")
	}},
}

func TestEndOfWindowRaces(t *testing.T) {
	const rounds = 100
	for _, tt := range endOfWindowRaces {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				for round := range rounds {
					c := newManualClock()
					c.OnStep(nil) // Advance does not wait for the goroutine of the window
					broker := NewBroker(c, 8)
					sub := broker.Subscribe()
					broker.Publish(heartbeat(taskA, "one"))
					broker.Publish(heartbeat(taskA, "held"))
					tt.race(t, broker, sub, func() {
						c.Advance(time.Second)
						if round%2 == 1 {
							// A head start, so that each side is the first in some rounds.
							runtime.Gosched()
						}
					})
					broker.Close()
				}
			})
		})
	}
}

// Each publisher writes one task, so the numbers in the titles of a task grow.
// No reader may ever see them fall.
func TestConcurrentHeartbeats(t *testing.T) {
	t.Run("should_never_send_an_older_row_after_a_newer_one_when_all_calls_run_at_once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			const publishers, changesEach, readers = 4, 90, 6
			c := newManualClock()
			c.OnStep(nil)
			broker := NewBroker(c, publishers*changesEach)
			var reading, working sync.WaitGroup
			for i := range readers {
				sub := broker.Subscribe()
				reading.Go(func() { readRisingTitles(t, sub, i%2 == 0) })
			}
			for i := range publishers {
				working.Go(func() {
					task := "task_" + strconv.Itoa(i)
					for n := range changesEach {
						change := taskChange(task, strconv.Itoa(n))
						change.Heartbeat = n%3 != 0
						broker.Publish(change)
					}
				})
			}
			working.Go(func() {
				for range changesEach {
					c.Advance(500 * time.Millisecond)
				}
			})
			working.Wait()
			broker.Close()
			reading.Wait()
		})
	})
}

// readRisingTitles reads until sub ends and reports a title that is not higher
// than the last one of its task. It cancels after 50 events if leave is set.
func readRisingTitles(t *testing.T, sub *Subscription, leave bool) {
	last := map[string]int{}
	count := 0
	for event := range sub.Events() {
		id, title := describe(event.StreamEvent)
		n, err := strconv.Atoi(title)
		if before, seen := last[id]; err != nil || (seen && n <= before) {
			t.Errorf("%s: row %q came after row %d", id, title, before)
		}
		last[id] = n
		if count++; leave && count == 50 {
			sub.Cancel()
		}
	}
	// Every third change is no heartbeat, so more than 50 events always come.
	if count < 50 {
		t.Errorf("got %d events, want at least 50", count)
	}
}

func heartbeat(id, title string) Change {
	change := taskChange(id, title)
	change.Heartbeat = true
	return change
}

// recordingClock keeps the timers that it has started.
type recordingClock struct {
	*clock.Manual
	started []clock.Timer
}

func (c *recordingClock) NewTimer(d time.Duration) clock.Timer {
	timer := c.Manual.NewTimer(d)
	c.started = append(c.started, timer)
	return timer
}

func titles(events []Event) []string {
	var titles []string
	for _, event := range events {
		_, title := describe(event.StreamEvent)
		titles = append(titles, title)
	}
	return titles
}

// wantOneOf compares the titles of the events in the buffer of sub with the
// orders that are allowed.
func wantOneOf(t *testing.T, sub *Subscription, allowed ...[]string) {
	t.Helper()
	got := titles(received(sub))
	if !slices.ContainsFunc(allowed, func(want []string) bool { return slices.Equal(got, want) }) {
		t.Errorf("events = %q, want one of %q", got, allowed)
	}
}

func wantWindows(t *testing.T, broker *Broker, want int) {
	t.Helper()
	broker.mu.Lock()
	defer broker.mu.Unlock()
	if got := len(broker.windows); got != want {
		t.Errorf("the broker has %d open windows, want %d", got, want)
	}
}
