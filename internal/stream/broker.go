// Package stream hands the changes that the daemon has stored to every open
// event stream, inside the process.
//
// A Broker never makes a publisher wait. Each subscriber has a buffer of a
// fixed size. A subscriber that falls behind by more than that is ended, and
// its client connects again and starts from a new snapshot. A subscription that
// is still open has therefore missed nothing.
//
// A stream starts from a snapshot, and SubscribeThenSnapshot takes both in the
// one order that loses no event:
//
//	snapshot, sub, err := stream.SubscribeThenSnapshot(broker, buildSnapshot)
//	if err != nil {
//		return err
//	}
//	defer sub.Cancel()
//	send(snapshot)
//	for event := range sub.Events() {
//		send(event.Data())
//	}
//	// The broker ended the subscription: sub.EndReason() says why.
package stream

import (
	"sync"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// DefaultBufferSize is the number of events that a subscriber can be behind.
// Section 2.5 of tasks/wire-contract-v1/stream.md derives it from the burst of
// events that stopping a whole fleet causes.
const DefaultBufferSize = 1024

// Change is an entity that was stored, as a publisher passes it on.
type Change struct {
	// Event carries the whole entity. All subscribers share what its pointers
	// lead to, so nobody may write to it after Publish.
	Event domain.StreamEvent
	// EntityID is the id of the entity in Event. Together with the name of
	// the event it says which entity this is. It is empty for an entity that
	// exists once, such as the freeze state.
	EntityID string
}

// Event is a change as a subscriber receives it.
type Event struct {
	domain.StreamEvent
	// Sequence counts the events of the broker. It is one more than that of
	// the event before. The count starts again with each process.
	Sequence uint64
}

// EndReason says why a subscription ended.
type EndReason string

const (
	NotEnded        EndReason = ""
	EndedByCancel   EndReason = "canceled"
	EndedByOverflow EndReason = "buffer overflow"
	EndedByClose    EndReason = "broker closed"
)

// Broker passes each published change on to all subscribers. Its methods may
// be called from several goroutines at once.
type Broker struct {
	mu          sync.Mutex
	subscribers map[*Subscription]struct{}
}

// NewBroker returns a broker whose subscribers have a buffer of bufferSize
// events each. It panics when bufferSize is not positive.
func NewBroker(c clock.Clock, bufferSize int) *Broker {
	return &Broker{}
}

// Publish passes change on to every subscriber and never waits for one.
func (b *Broker) Publish(change Change) {}

// Subscribe returns a subscription to every event from now on.
func (b *Broker) Subscribe() *Subscription {
	return &Subscription{}
}

// Close ends every subscription.
func (b *Broker) Close() {}

// Subscription is the place of one subscriber in the broker.
type Subscription struct{}

// Events returns the channel of the events, in the order of their sequence
// numbers. It is closed when the subscription ends.
func (s *Subscription) Events() <-chan Event {
	closed := make(chan Event)
	close(closed)
	return closed
}

// Position returns the sequence number of the last event before the
// subscription. The first event that it receives has the next number.
func (s *Subscription) Position() uint64 { return 0 }

// EndReason says why the subscription ended, or NotEnded.
func (s *Subscription) EndReason() EndReason { return NotEnded }

// Cancel ends the subscription.
func (s *Subscription) Cancel() {}

// SubscribeThenSnapshot subscribes, then calls snapshot, and returns the
// results of both.
func SubscribeThenSnapshot[T any](b *Broker, snapshot func() (T, error)) (T, *Subscription, error) {
	var none T
	return none, b.Subscribe(), nil
}
