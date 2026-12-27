package ghrun

// Kind says why a call gave no answer.
type Kind string

const (
	// KindRefused: an argument breaks a rule of this package, or no probe has
	// found gh. Nothing started.
	KindRefused Kind = "refused"
	// KindFailed: gh did not start, was ended by internal/proc, or ended with a
	// failure and without an answer, or with one that says that something is not
	// there; a signal from elsewhere is a failure like another. A *proc.Error in
	// the chain has the reason. A gh that could not reach its host in time has
	// none; errors.Is finds context.DeadlineExceeded then, as it does for a call
	// that timed out.
	KindFailed Kind = "failed"
	// KindUnreadable: gh ended well, but what it printed is not what was asked
	// for.
	KindUnreadable Kind = "unreadable"
	// KindRateLimited: GitHub refused the call because of a rate limit.
	KindRateLimited Kind = "rate limited"
)

// Error is the error of every method of Runner. Its text can go into a log: it
// has the words of this package and of internal/proc, and nothing that gh
// printed or got as an argument.
type Error struct {
	Method string
	Kind   Kind
	cause  error
}

func (e *Error) Error() string {
	text := "ghrun: " + e.Method + ": " + string(e.Kind)
	if e.cause != nil {
		text += ": " + e.cause.Error()
	}
	return text
}

func (e *Error) Unwrap() error { return e.cause }
