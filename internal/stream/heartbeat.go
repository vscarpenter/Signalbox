package stream

import (
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// heartbeatWindow is the time in which an entity sends at most one heartbeat
// event (section 2.4 of tasks/wire-contract-v1/stream.md).
const heartbeatWindow = time.Second

// entityKey says which entity an event carries. The name of the event is part
// of it, because a repository and its health have the same id.
type entityKey struct {
	event domain.StreamEventName
	id    string
}

// window is the time after a heartbeat event of an entity in which its next
// heartbeats are held back. Each open window has a goroutine that waits for
// its end. An entity without heartbeats has no window, so one that never comes
// back takes no memory.
type window struct {
	held *domain.StreamEvent // the newest heartbeat since the last event, or nil
}

// hold keeps change back if it is a heartbeat inside a window, and reports
// whether it did. Any other change of the entity drops the heartbeat that is
// held, so that an older row never follows a newer one. The caller holds mu.
func (b *Broker) hold(change Change) bool {
	key := entityKey{event: change.Event.Name(), id: change.EntityID}
	w, open := b.windows[key]
	switch {
	case open && change.Heartbeat:
		w.held = &change.Event
		return true
	case open:
		w.held = nil
	case change.Heartbeat:
		b.windows[key] = &window{}
		// The timer starts here and not in the goroutine, so that the window
		// begins with the event and not when the goroutine first runs.
		go b.runWindow(key, b.clock.NewTimer(heartbeatWindow))
	}
	return false
}

// runWindow waits for the end of the window of key, and of each window that
// follows it without a break. It returns when none follows or the broker closes.
func (b *Broker) runWindow(key entityKey, timer clock.Timer) {
	for timer != nil {
		select {
		case <-timer.C():
			timer = b.endWindow(key)
		case <-b.done:
			timer.Stop()
			return
		}
	}
}

// endWindow sends the heartbeat that is held and returns the timer of the next
// window, which starts with that event. When none is held, it removes the
// window and returns nil.
func (b *Broker) endWindow(key entityKey) clock.Timer {
	b.mu.Lock()
	defer b.mu.Unlock()
	w, open := b.windows[key]
	if !open { // Close was faster than this timer
		return nil
	}
	if w.held == nil {
		delete(b.windows, key)
		return nil
	}
	b.send(*w.held)
	w.held = nil
	return b.clock.NewTimer(heartbeatWindow)
}
