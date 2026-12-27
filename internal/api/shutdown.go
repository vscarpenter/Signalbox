package api

import (
	"context"
	"errors"
	"net/http"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// Shutdown ends the server in four steps:
//
//  1. It stops accepting. The listener closes, and a request that still arrives
//     on an open connection gets the shutting-down envelope.
//  2. It ends the streams: the long-lived context, then Options.CloseStreams.
//  3. It lets the requests in flight finish until ctx ends. Then it cancels their
//     contexts and closes their connections.
//  4. It calls Options.CloseLast, also when ctx has ended or one of them fails.
//
// The error joins that of the listener, that of ctx and those of CloseLast. It
// does not wait for a handler that ignores its context.
//
// A second call runs nothing. It returns the result of the first, or the error
// of its own ctx when that ends earlier.
func (s *Server) Shutdown(ctx context.Context) error {
	if !s.stopping.CompareAndSwap(false, true) {
		select {
		case <-s.stopped:
			return s.stopErr
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	defer close(s.stopped)

	failures := []error{s.closeListener()}

	// The context comes first, so that a closer can wait for its streams to end.
	s.endLongLived()
	for _, closeStream := range s.options.CloseStreams {
		closeStream()
	}

	err := s.http.Shutdown(ctx)
	s.cancelBase() // not earlier: it would end a write that is in flight
	if err != nil {
		// A handler that waits for a body notices only this, not its context.
		s.http.Close()
	}
	failures = append(failures, err)
	for _, closeLast := range s.options.CloseLast {
		failures = append(failures, closeLast())
	}
	s.stopErr = errors.Join(failures...)
	return s.stopErr
}

func (s *Server) refuseWhenStopping(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.stopping.Load() {
			writeError(w, domain.ErrorCodeShuttingDown, "The daemon is stopping, so try again in a moment.")
			return
		}
		next.ServeHTTP(w, r)
	})
}
