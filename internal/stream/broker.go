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
//	// The subscription has ended: sub.EndReason() says why.
//
// The example leaves two things out that a handler needs. It also waits for its
// contexts and its keep-alive, or it does not notice a client that has left. And
// it stops before a write when sub.EndReason() is not NotEnded, or it first sends
// a slow client all that the buffer still holds.
package stream

import (
	"sync"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// DefaultBufferSize is the number of events that a subscriber can be behind.
// Section 2.5 of tasks/wire-contract-v1/stream.md derives it from the burst of
// events that a hold of the whole fleet causes.
const DefaultBufferSize = 1024

// Change is an entity that was stored, as a publisher passes it on.
type Change struct {
	// Event carries the whole entity. All subscribers share what its pointers
	// lead to, so nobody may write to it after Publish.
	Event domain.StreamEvent
	// EntityID is the id of the entity in Event. Together with the name of
	// the event it says which entity this is. It is empty only for an entity
	// that exists once, such as the freeze state. Entities that share an id
	// and the name of the event share a window, and the heartbeat of one
	// replaces that of another.
	EntityID string
	// Heartbeat marks a change of nothing but times, activity and spend. An
	// entity sends at most one event of this kind per second: the first at
	// once, and the newest of those that follow when the second ends.
	Heartbeat bool
}

// Event is a change as a subscriber receives it.
type Event struct {
	domain.StreamEvent
	// Sequence counts the events of the broker, so it is one more than in the
	// event before. The count starts again with each process.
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
	clock      clock.Clock
	bufferSize int
	done       chan struct{} // closed by Close; ends the goroutines of the windows

	// mu guards the fields below and the reason of every subscription. Events
	// are sent and channels are closed only while it is held, so that no send
	// can meet a closed channel. Nothing waits while it is held, and the only
	// lock that is taken under it is the one inside a clock.
	mu          sync.Mutex
	closed      bool
	sequence    uint64 // of the event that was sent last
	subscribers map[*Subscription]struct{}
	windows     map[entityKey]*window // the open ones
}

// NewBroker returns a broker whose subscribers have a buffer of bufferSize
// events each. It panics when bufferSize is not positive.
func NewBroker(c clock.Clock, bufferSize int) *Broker {
	if bufferSize <= 0 {
		panic("stream: the buffer of a subscriber must hold at least one event")
	}
	return &Broker{
		clock:       c,
		bufferSize:  bufferSize,
		done:        make(chan struct{}),
		subscribers: map[*Subscription]struct{}{},
		windows:     map[entityKey]*window{},
	}
}

// Publish passes change on to every subscriber, at once unless it is a
// heartbeat that has to wait. It never waits for a subscriber: one whose buffer
// is full is ended instead. After Close it does nothing.
func (b *Broker) Publish(change Change) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	if !b.hold(change) {
		b.send(change.Event)
	}
}

// Subscribe returns a subscription to every event from now on. When the broker
// is closed, the subscription has already ended.
//
// To start from a snapshot, use SubscribeThenSnapshot.
func (b *Broker) Subscribe() *Subscription {
	b.mu.Lock()
	defer b.mu.Unlock()
	sub := &Subscription{
		broker:   b,
		events:   make(chan Event, b.bufferSize),
		position: b.sequence,
	}
	b.subscribers[sub] = struct{}{}
	if b.closed {
		b.end(sub, EndedByClose)
	}
	return sub
}

// Close ends every subscription and drops the heartbeats that are held. A
// second call does nothing.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.closed = true
	close(b.done)
	clear(b.windows)
	for sub := range b.subscribers {
		b.end(sub, EndedByClose)
	}
}

// send gives event the next number and puts it into every buffer. The caller
// holds mu.
func (b *Broker) send(event domain.StreamEvent) {
	b.sequence++
	numbered := Event{StreamEvent: event, Sequence: b.sequence}
	for sub := range b.subscribers {
		select {
		case sub.events <- numbered:
		default:
			b.end(sub, EndedByOverflow)
		}
	}
}

// end takes sub out of the broker and closes its channel. The first reason
// stays when it is called again. The caller holds mu.
func (b *Broker) end(sub *Subscription, reason EndReason) {
	if sub.reason != NotEnded {
		return
	}
	sub.reason = reason
	delete(b.subscribers, sub)
	close(sub.events)
}

// Subscription is the place of one subscriber in the broker. Call Cancel when
// the subscriber is done.
type Subscription struct {
	broker   *Broker
	events   chan Event
	position uint64
	reason   EndReason // guarded by broker.mu
}

// Events returns the channel of the events, in the order of their sequence
// numbers. It is closed when the subscription ends. The events that are in the
// buffer by then can still be read.
func (s *Subscription) Events() <-chan Event { return s.events }

// Position returns the sequence number of the last event before the
// subscription. The first event that it receives has the next number.
func (s *Subscription) Position() uint64 { return s.position }

// EndReason says why the subscription ended, or NotEnded.
func (s *Subscription) EndReason() EndReason {
	s.broker.mu.Lock()
	defer s.broker.mu.Unlock()
	return s.reason
}

// Cancel ends the subscription. It does nothing when the subscription has
// ended already, so it can be called twice.
func (s *Subscription) Cancel() {
	s.broker.mu.Lock()
	defer s.broker.mu.Unlock()
	s.broker.end(s, EndedByCancel)
}

// SubscribeThenSnapshot subscribes, then calls snapshot, and returns the
// results of both. An event that is published while snapshot runs is therefore
// waiting in the subscription, and nothing falls between the two. The snapshot
// may hold that change already. This does no harm, because an event carries the
// whole entity.
//
// When snapshot fails, its error is returned as it is, without a subscription.
func SubscribeThenSnapshot[T any](b *Broker, snapshot func() (T, error)) (T, *Subscription, error) {
	sub := b.Subscribe()
	built := false
	defer func() {
		if !built { // also when snapshot panics
			sub.Cancel()
		}
	}()

	state, err := snapshot()
	if err != nil {
		var none T
		return none, nil, err
	}
	built = true
	return state, sub, nil
}
