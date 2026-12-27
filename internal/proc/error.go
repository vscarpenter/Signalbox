package proc

import (
	"fmt"
	"syscall"
)

// Kind says why a call failed.
type Kind string

const (
	// KindRefused: the Spec breaks a rule of this package. Nothing started.
	KindRefused Kind = "refused"
	// KindToolMissing: the program is not installed, or not any more.
	KindToolMissing Kind = "tool missing"
	// KindNotStarted: the system did not start the program, for example
	// because the working directory is gone.
	KindNotStarted Kind = "not started"
	// KindTimedOut: the deadline passed, while the call waited for a place or
	// while the program ran, or the output did not end after the program had.
	KindTimedOut Kind = "timed out"
	// KindCanceled: the caller's context was canceled.
	KindCanceled Kind = "canceled"
	// KindExitCode: the program ended with a status other than 0, or by a
	// signal that did not come from this package.
	KindExitCode Kind = "exit code"
	// KindTruncated: an output passed its cap.
	KindTruncated Kind = "truncated"
)

// Error is the error of a failed call. Its text can go into a log: it holds
// no output, no path, no argument and no value of the environment.
//
// errors.Is finds context.DeadlineExceeded, context.Canceled and the error
// number of the system in it.
type Error struct {
	Method   string // of the Spec; for Find, the tool
	Kind     Kind
	ExitCode int            // for KindExitCode; -1 when a signal ended the program
	Signal   syscall.Signal // the signal that ended the program, or 0
	cause    error
}

func (e *Error) Error() string {
	text := "proc: " + e.Method + ": " + string(e.Kind)
	switch e.Kind {
	case KindExitCode:
		text += fmt.Sprintf(" %d", e.ExitCode)
		if e.Signal != 0 {
			text += fmt.Sprintf(": signal %d, %v", int(e.Signal), e.Signal)
		}
	case KindRefused, KindToolMissing, KindNotStarted:
		if e.cause != nil {
			text += ": " + e.cause.Error()
		}
	}
	return text
}

func (e *Error) Unwrap() error { return e.cause }
