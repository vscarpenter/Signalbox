// Package clock is where Signalbox gets the time.
//
// Code that needs the time, a timer or a ticker takes a Clock. The program
// passes System and a test passes a Manual, which stands still until the test
// moves it. A source scan in this package's tests fails when any other
// non-test file uses the clock functions of the time package.
//
// # Manual in a synctest bubble
//
// A goroutine that waits on a manual timer counts as durably blocked, so
// synctest.Wait works with it. With OnStep(synctest.Wait), the goroutines in
// the bubble handle each deadline before the clock moves on to the next one.
// Two rules come from testing/synctest:
//
//   - Create the clock and its timers inside the bubble that uses them. A
//     channel belongs to the bubble that made it.
//   - Move the clock from one goroutine at a time. synctest.Wait must not be
//     called by two goroutines of one bubble at once.
package clock

import "time"

// Clock tells the time and starts timers and tickers. Its methods may be
// called from several goroutines at once.
type Clock interface {
	Now() time.Time
	NewTimer(d time.Duration) Timer
	// NewTicker panics when d is not positive.
	NewTicker(d time.Duration) Ticker
	// After returns the channel of a new timer that cannot be stopped.
	After(d time.Duration) <-chan time.Time
}

// Timer sends one time on C, once its duration has passed.
type Timer interface {
	C() <-chan time.Time
	// Stop keeps the timer from delivering and reports whether it did: false
	// means that the time was received or the timer was stopped before. A
	// time that was sent but not received yet is taken back. Stop does not
	// close C.
	Stop() bool
}

// Ticker sends the time on C once per interval. It drops a tick when the
// last one has not been received yet.
type Ticker interface {
	C() <-chan time.Time
	// Stop ends the ticks and takes back one that was not received yet. It
	// does not close C.
	Stop()
}

// System returns the real clock.
func System() Clock { return systemClock{} }

type systemClock struct{}

func (systemClock) Now() time.Time                         { return time.Now() }
func (systemClock) NewTimer(d time.Duration) Timer         { return systemTimer{time.NewTimer(d)} }
func (systemClock) NewTicker(d time.Duration) Ticker       { return systemTicker{time.NewTicker(d)} }
func (systemClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

type systemTimer struct{ timer *time.Timer }

func (t systemTimer) C() <-chan time.Time { return t.timer.C }
func (t systemTimer) Stop() bool          { return t.timer.Stop() }

type systemTicker struct{ ticker *time.Ticker }

func (t systemTicker) C() <-chan time.Time { return t.ticker.C }
func (t systemTicker) Stop()               { t.ticker.Stop() }
