package clock

import (
	"slices"
	"sync"
	"time"
)

// Manual is a Clock for tests. It shows the same time until Set or Advance
// moves it, and it fires the deadlines on the way in order of time. It starts
// no goroutine.
//
// Set and Advance are for one goroutine at a time. The other methods may be
// called from several at once.
type Manual struct {
	mu     sync.Mutex
	now    time.Time
	moving bool      // Set or Advance is running
	armed  []*waiter // the deadlines still to come, in order of creation
	step   func()    // called after each deadline; may be nil
}

// waiter is what a timer and a ticker have in common.
type waiter struct {
	clock    *Manual
	c        chan time.Time // holds one time, so that sending never blocks
	deadline time.Time
	interval time.Duration // 0 for a timer
}

// NewManual returns a manual clock that shows start.
func NewManual(start time.Time) *Manual { return &Manual{now: start} }

// Now returns the time that the clock shows. While Set or Advance runs, that
// is the deadline that was fired last.
func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

// NewTimer returns a timer that fires when the clock reaches now plus d, and
// at once when d is not positive.
func (m *Manual) NewTimer(d time.Duration) Timer {
	return manualTimer{m.newWaiter(d, 0)}
}

// NewTicker returns a ticker with interval d. It panics when d is not
// positive, as time.NewTicker does.
func (m *Manual) NewTicker(d time.Duration) Ticker {
	if d <= 0 {
		panic("clock: the interval of a ticker must be positive")
	}
	return manualTicker{m.newWaiter(d, d)}
}

// After returns the channel of a new timer.
func (m *Manual) After(d time.Duration) <-chan time.Time { return m.NewTimer(d).C() }

// OnStep makes Set and Advance call fn after each deadline that they fire,
// before the clock moves on. In a synctest bubble, pass synctest.Wait: the
// goroutines that wait on the clock then run between two deadlines. Without
// it they may not run until the clock has stopped, and a ticker drops the
// ticks that nobody has read by then.
//
// fn must not move the clock.
func (m *Manual) OnStep(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.step = fn
}

// Set moves the clock to t and fires the deadlines up to and including t. It
// panics when t is before the time that the clock shows.
func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.moveTo(t)
}

// Advance moves the clock forward by d, as Set does.
func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.moveTo(m.now.Add(d))
}

// moveTo runs with mu held and gives it up only while the step function runs.
func (m *Manual) moveTo(target time.Time) {
	if m.moving {
		panic("clock: the manual clock was moved while it was already moving")
	}
	if target.Before(m.now) {
		panic("clock: the manual clock was moved backwards")
	}
	m.moving = true
	defer func() { m.moving = false }()

	// The next deadline is looked up again after each step, because the
	// goroutines that ran may have started or stopped timers.
	for w := m.next(); w != nil && !w.deadline.After(target); w = m.next() {
		m.now = w.deadline
		m.fire(w)
		m.runStep()
	}
	m.now = target
}

// next returns the waiter with the earliest deadline, or nil. Of two equal
// deadlines it picks the one that was created first.
func (m *Manual) next() *waiter {
	if len(m.armed) == 0 {
		return nil
	}
	return slices.MinFunc(m.armed, func(a, b *waiter) int { return a.deadline.Compare(b.deadline) })
}

// fire sends w its deadline, then arms a ticker again and drops a timer.
func (m *Manual) fire(w *waiter) {
	select {
	case w.c <- w.deadline:
	default: // the last tick was not read, so this one is dropped
	}
	if w.interval > 0 {
		w.deadline = w.deadline.Add(w.interval)
		return
	}
	m.disarm(w)
}

func (m *Manual) runStep() {
	if m.step == nil {
		return
	}
	step := m.step
	m.mu.Unlock()
	defer m.mu.Lock()
	step()
}

func (m *Manual) newWaiter(d, interval time.Duration) *waiter {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := &waiter{clock: m, c: make(chan time.Time, 1), deadline: m.now.Add(d), interval: interval}
	if d <= 0 {
		w.c <- m.now
		return w
	}
	m.armed = append(m.armed, w)
	return w
}

// disarm takes w off the list and reports whether it was on it.
func (m *Manual) disarm(w *waiter) bool {
	i := slices.Index(m.armed, w)
	if i < 0 {
		return false
	}
	m.armed = slices.Delete(m.armed, i, i+1)
	return true
}

// stop disarms w and takes back a time that nobody has read. It reports
// whether either was needed, which is what the timers of the time package do.
func (w *waiter) stop() bool {
	w.clock.mu.Lock()
	defer w.clock.mu.Unlock()
	pending := w.clock.disarm(w)
	select {
	case <-w.c:
		return true
	default:
		return pending
	}
}

type manualTimer struct{ w *waiter }

func (t manualTimer) C() <-chan time.Time { return t.w.c }
func (t manualTimer) Stop() bool          { return t.w.stop() }

type manualTicker struct{ w *waiter }

func (t manualTicker) C() <-chan time.Time { return t.w.c }
func (t manualTicker) Stop()               { t.w.stop() }
