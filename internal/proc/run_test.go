package proc

import (
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

func TestRunRefusal(t *testing.T) {
	t.Run("should_start_nothing_when_the_spec_is_refused", func(t *testing.T) {
		for _, tt := range refusalTests {
			spec := missingSpec()
			tt.change(&spec)
			if _, err := Run(t.Context(), spec); err == nil || err.Error() != tt.want {
				t.Errorf("%s: error = %v, want %s", tt.name, err, tt.want)
			}
		}
	})
}

func TestEndedContext(t *testing.T) {
	expired, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer cancel()
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	t.Run("should_start_nothing_when_the_deadline_has_passed", func(t *testing.T) {
		_, err := Run(expired, missingSpec())
		checkKind(t, err, KindTimedOut)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want one that is %v", err, context.DeadlineExceeded)
		}
	})
	t.Run("should_start_nothing_when_the_caller_has_canceled", func(t *testing.T) {
		_, err := Run(canceled, missingSpec())
		checkKind(t, err, KindCanceled)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want one that is %v", err, context.Canceled)
		}
	})
}

func TestAwaitEnd(t *testing.T) {
	// Run then leaves the group alone, because the id may be somebody else's.
	t.Run("should_return_an_error_when_the_process_is_no_child", func(t *testing.T) {
		if err := awaitEnd(os.Getpid()); err != syscall.ECHILD {
			t.Errorf("error = %v, want %v", err, syscall.ECHILD)
		}
	})
}
