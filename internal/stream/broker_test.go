package stream

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

const (
	taskA = "task_a"
	taskB = "task_b"
)

// brokerTest is a test of a new broker on a manual clock. It runs in a
// synctest bubble, which waits for every goroutine that was started in it and
// panics when one of them can never end.
type brokerTest struct {
	name       string
	bufferSize int
	test       func(t *testing.T, broker *Broker, c *clock.Manual)
}

func runBrokerTests(t *testing.T, tests []brokerTest) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := newManualClock()
				tt.test(t, NewBroker(c, tt.bufferSize), c)
			})
		})
	}
}

func newManualClock() *clock.Manual {
	c := clock.NewManual(time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC))
	c.OnStep(synctest.Wait)
	return c
}

var deliveryTests = []brokerTest{
	{"should_deliver_events_in_publish_order_when_one_subscriber_listens", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		broker.Publish(taskChange(taskA, "before the subscription"))
		sub := broker.Subscribe()

		broker.Publish(taskChange(taskA, "one"))
		broker.Publish(repoChange("repo_a", "two"))
		broker.Publish(taskChange(taskB, "three"))

		if got := sub.Position(); got != 1 {
			t.Errorf("position = %d, want 1", got)
		}
		wantEvents(t, sub, "2 task_a one", "3 repo_a two", "4 task_b three")
		wantOpen(t, sub)
	}},
	{"should_close_slow_subscriber_when_its_buffer_overflows", 2, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		slow := broker.Subscribe()

		broker.Publish(taskChange(taskA, "one"))
		broker.Publish(taskChange(taskA, "two"))
		wantOpen(t, slow)
		broker.Publish(taskChange(taskA, "three"))

		// What was in the buffer can still be read, without a gap.
		wantEvents(t, slow, "1 task_a one", "2 task_a two")
		wantEnded(t, slow, EndedByOverflow)
		wantSubscribers(t, broker, 0)
	}},
	{"should_keep_delivering_to_other_subscribers_when_one_overflows", 1, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		// These never read. They are many, because the broker visits its
		// subscribers in no fixed order: some come before the reader.
		for range 20 {
			broker.Subscribe()
		}
		reader := broker.Subscribe()

		for i := range 5 {
			broker.Publish(taskChange(taskA, "change "+strconv.Itoa(i)))
			wantEvents(t, reader, fmt.Sprintf("%d task_a change %d", i+1, i))
		}
		wantOpen(t, reader)
		wantSubscribers(t, broker, 1)
	}},
	{"should_hold_1024_events_when_the_buffer_has_its_default_size", DefaultBufferSize, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		sub := broker.Subscribe()
		for range 1024 {
			broker.Publish(taskChange(taskA, "burst"))
		}
		wantOpen(t, sub)
		broker.Publish(taskChange(taskA, "one too many"))
		wantEnded(t, sub, EndedByOverflow)
	}},
}

func TestDelivery(t *testing.T) { runBrokerTests(t, deliveryTests) }

var snapshotTests = []brokerTest{
	{"should_not_lose_an_event_when_it_is_published_between_subscribe_and_snapshot", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		snapshot, sub, err := SubscribeThenSnapshot(broker, func() (string, error) {
			broker.Publish(taskChange(taskA, "during the snapshot"))
			return "the snapshot", nil
		})
		if err != nil || snapshot != "the snapshot" {
			t.Errorf("snapshot = %q, %v, want what the function returned", snapshot, err)
		}
		wantEvents(t, sub, "1 task_a during the snapshot")
		wantOpen(t, sub)
	}},
	{"should_reach_the_same_state_when_a_late_subscriber_replays_snapshot_and_events", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		stored := entities{}
		store := func(change Change) {
			stored.apply(change.Event)
			broker.Publish(change)
		}
		earlyState, early := subscribeWithState(t, broker, stored, nil)
		store(taskChange(taskA, "one"))
		store(taskChange(taskB, "one"))

		lateState, late := subscribeWithState(t, broker, stored, func() { store(taskChange(taskA, "two")) })
		store(taskChange(taskB, "two"))
		store(repoChange("repo_a", "new"))

		earlyState.replay(received(early))
		lateState.replay(received(late))
		want := entities{taskA: "two", taskB: "two", "repo_a": "new"}
		if !maps.Equal(earlyState, want) || !maps.Equal(lateState, want) {
			t.Errorf("early = %v, late = %v, want both %v", earlyState, lateState, want)
		}
	}},
	{"should_leave_no_subscription_when_the_snapshot_fails", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		failure := errors.New("the store cannot be read")
		_, sub, err := SubscribeThenSnapshot(broker, func() (string, error) {
			wantSubscribers(t, broker, 1)
			return "", failure
		})
		if sub != nil || err != failure {
			t.Errorf("subscription = %v, error = %v, want none and %v", sub, err, failure)
		}
		wantSubscribers(t, broker, 0)
	}},
	{"should_leave_no_subscription_when_the_snapshot_panics", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		defer func() {
			if recovered := recover(); recovered != "broken" {
				t.Errorf("recovered %v, want the panic of the snapshot", recovered)
			}
			wantSubscribers(t, broker, 0)
		}()
		SubscribeThenSnapshot(broker, func() (string, error) { panic("broken") })
	}},
}

func TestSubscribeThenSnapshot(t *testing.T) { runBrokerTests(t, snapshotTests) }

var endTests = []brokerTest{
	{"should_end_all_subscriptions_when_broker_closes", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		first, second := broker.Subscribe(), broker.Subscribe()

		broker.Close()
		broker.Publish(taskChange(taskA, "too late"))
		broker.Publish(heartbeat(taskA, "too late"))
		broker.Close()

		for _, sub := range []*Subscription{first, second} {
			wantEvents(t, sub)
			wantEnded(t, sub, EndedByClose)
		}
		wantSubscribers(t, broker, 0)
		wantWindows(t, broker, 0)
	}},
	{"should_return_an_ended_subscription_when_the_broker_is_closed", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		broker.Close()
		wantEnded(t, broker.Subscribe(), EndedByClose)
		wantSubscribers(t, broker, 0)
	}},
	{"should_leave_no_goroutine_or_registry_entry_when_a_subscription_is_cancelled", 8, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		sub := broker.Subscribe()
		readerEnded := false
		go func() {
			for range sub.Events() {
			}
			readerEnded = true
		}()
		synctest.Wait()
		wantOpen(t, sub)
		wantSubscribers(t, broker, 1)

		sub.Cancel()
		synctest.Wait()

		if !readerEnded {
			t.Error("the goroutine that reads the subscription still runs")
		}
		wantEnded(t, sub, EndedByCancel)
		wantSubscribers(t, broker, 0)
		// The broker stays open: if it had a goroutine of its own left, the
		// bubble would now report a deadlock.
	}},
	{"should_keep_the_first_reason_when_a_subscription_ends_again", 1, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		canceled, overflowed, closed := broker.Subscribe(), broker.Subscribe(), broker.Subscribe()
		canceled.Cancel()
		broker.Publish(taskChange(taskA, "one"))
		received(closed)
		broker.Publish(taskChange(taskA, "two"))
		broker.Close()

		for sub, want := range map[*Subscription]EndReason{
			canceled: EndedByCancel, overflowed: EndedByOverflow, closed: EndedByClose,
		} {
			sub.Cancel()
			sub.Cancel()
			wantEnded(t, sub, want)
		}
	}},
	{"should_answer_with_a_reason_or_none_when_asked_during_a_cancel", 1, func(t *testing.T, broker *Broker, _ *clock.Manual) {
		// Nothing orders the two calls, so the race detector reports a
		// reason that is read without the lock.
		sub := broker.Subscribe()
		var reason EndReason
		go func() { reason = sub.EndReason() }()
		sub.Cancel()
		synctest.Wait()
		if reason != NotEnded && reason != EndedByCancel {
			t.Errorf("end reason = %q, want none or %q", reason, EndedByCancel)
		}
	}},
}

func TestEnd(t *testing.T) { runBrokerTests(t, endTests) }

func TestNewBroker(t *testing.T) {
	t.Run("should_panic_when_the_buffer_holds_no_event", func(t *testing.T) {
		for _, size := range []int{0, -1} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("buffer size %d: no panic, want one", size)
					}
				}()
				NewBroker(clock.System(), size)
			}()
		}
	})
}

// The broker holds its mutex only for a moment, so its callers can run in a
// bubble (docs/testing.md). A goroutine that would wait for ever is then
// reported at once.
func TestConcurrentUse(t *testing.T) {
	t.Run("should_leave_no_gap_when_publish_cancel_and_close_run_at_once", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			const publishers, changesEach, readers = 4, 100, 8
			broker := NewBroker(newManualClock(), publishers*changesEach)
			for i := range readers {
				sub := broker.Subscribe()
				if i%2 == 0 {
					go readWithoutGap(t, sub, 20*(i+1), sub.Cancel)
				} else {
					go readWithoutGap(t, sub, publishers*changesEach/2, broker.Close)
				}
			}
			for range publishers {
				go func() {
					for range changesEach {
						broker.Publish(taskChange(taskA, "change"))
						broker.Subscribe().Cancel()
					}
				}()
			}
			synctest.Wait()
			wantSubscribers(t, broker, 0)
		})
	})
}

// readWithoutGap reads until sub ends and reports a gap in the sequence
// numbers. It calls atCount after that many events, and reports it when fewer
// arrive.
func readWithoutGap(t *testing.T, sub *Subscription, count int, atCount func()) {
	last, got := sub.Position(), 0
	for event := range sub.Events() {
		last++
		got++
		if event.Sequence != last {
			t.Errorf("sequence = %d, want %d", event.Sequence, last)
		}
		if got == count {
			atCount()
		}
	}
	if got < count {
		t.Errorf("got %d events, want at least %d", got, count)
	}
}

func taskChange(id, title string) Change {
	card := domain.TaskCard{ID: domain.TaskID(id), Title: title}
	return Change{Event: domain.NewStreamEvent(card), EntityID: id}
}

func repoChange(id, name string) Change {
	repo := domain.Repo{ID: domain.RepoID(id), DisplayName: name}
	return Change{Event: domain.NewStreamEvent(repo), EntityID: id}
}

// entities is what a client holds: the text of each entity by its id.
type entities map[string]string

func (e entities) apply(event domain.StreamEvent) {
	id, text := describe(event)
	e[id] = text
}

func (e entities) replay(events []Event) {
	for _, event := range events {
		e.apply(event.StreamEvent)
	}
}

// subscribeWithState subscribes with a copy of stored as the snapshot. It
// calls before, if there is one, after it has subscribed and before it copies.
func subscribeWithState(t *testing.T, broker *Broker, stored entities, before func()) (entities, *Subscription) {
	t.Helper()
	state, sub, err := SubscribeThenSnapshot(broker, func() (entities, error) {
		if before != nil {
			before()
		}
		return maps.Clone(stored), nil
	})
	if err != nil || state == nil {
		t.Fatalf("snapshot = %v, %v, want a copy of the store", state, err)
	}
	return state, sub
}

func describe(event domain.StreamEvent) (id, text string) {
	switch entity := event.Data().(type) {
	case domain.TaskCard:
		return string(entity.ID), entity.Title
	case domain.Repo:
		return string(entity.ID), entity.DisplayName
	}
	panic(fmt.Sprintf("no test publishes a %T", event.Data()))
}

// received takes the events out of the buffer of sub and does not wait for more.
func received(sub *Subscription) []Event {
	var events []Event
	for {
		select {
		case event, open := <-sub.Events():
			if !open {
				return events
			}
			events = append(events, event)
		default:
			return events
		}
	}
}

// wantEvents compares what is in the buffer of sub with want: the sequence
// number, the id and the text of each event.
func wantEvents(t *testing.T, sub *Subscription, want ...string) {
	t.Helper()
	var got []string
	for _, event := range received(sub) {
		id, text := describe(event.StreamEvent)
		got = append(got, fmt.Sprintf("%d %s %s", event.Sequence, id, text))
	}
	if !slices.Equal(got, want) {
		t.Errorf("events = %q, want %q", got, want)
	}
}

func wantOpen(t *testing.T, sub *Subscription) {
	t.Helper()
	if got := sub.EndReason(); got != NotEnded {
		t.Errorf("end reason = %q, want an open subscription", got)
	}
}

// wantEnded empties the buffer of sub to see that its channel is closed.
func wantEnded(t *testing.T, sub *Subscription, reason EndReason) {
	t.Helper()
	if got := sub.EndReason(); got != reason {
		t.Errorf("end reason = %q, want %q", got, reason)
	}
	received(sub)
	select {
	case <-sub.Events():
	default:
		t.Error("the channel of the events is not closed")
	}
}

func wantSubscribers(t *testing.T, broker *Broker, want int) {
	t.Helper()
	broker.mu.Lock()
	defer broker.mu.Unlock()
	if got := len(broker.subscribers); got != want {
		t.Errorf("the broker has %d subscribers, want %d", got, want)
	}
}
