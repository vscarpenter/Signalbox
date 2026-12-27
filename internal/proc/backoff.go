package proc

import "time"

// Backoff computes how long to wait after a failure: Base after the first one,
// then twice as long each time, up to Cap. It never waits itself; the caller
// starts a timer of internal/clock.
//
// Each repository and source has its own. It is not safe for use by several
// goroutines at once.
type Backoff struct {
	Base, Cap time.Duration // both positive

	last time.Duration // the delay after the last failure; 0 after a success
}

// Failed counts one more failure and returns the delay before the next try.
func (b *Backoff) Failed() time.Duration {
	switch {
	case b.last == 0:
		b.last = min(b.Base, b.Cap)
	case b.last > b.Cap/2: // doubling would pass the cap, or overflow
		b.last = b.Cap
	default:
		b.last *= 2
	}
	return b.last
}

// Succeeded forgets the failures.
func (b *Backoff) Succeeded() { b.last = 0 }
