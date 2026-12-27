package api

import (
	"net/http"
	"runtime/debug"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// PanicReport describes a panic of a handler or of a closer. It can hold secrets.
type PanicReport struct {
	RequestID string // empty for a closer
	Value     any    // what recover returned
	Stack     []byte
}

// recoverPanics answers a panic with an envelope that says nothing about it, and
// reports it. When a part of the answer is out already, nothing can correct it.
// The connection is then cut, so that the client does not take the part for the
// whole.
func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := &trackedAnswer{ResponseWriter: w}
		defer func() {
			value := recover()
			if value == nil {
				return
			}
			if value == http.ErrAbortHandler { // the handler asks for a cut connection
				panic(value)
			}
			s.report(PanicReport{RequestID: requestID(r.Context()), Value: value, Stack: debug.Stack()})
			if answer.started {
				panic(http.ErrAbortHandler)
			}
			writeError(answer, domain.ErrorCodeInternalError, "The daemon failed to answer this request.")
		}()
		next.ServeHTTP(answer, r)
	})
}

// report passes a panic on. A panic of the reporter is dropped, because it could
// repeat the text of the first one, and net/http would write that to its log.
func (s *Server) report(report PanicReport) {
	defer func() { _ = recover() }()
	s.options.ReportPanic(report)
}

// trackedAnswer notes whether a part of the answer was sent. Whatever else a
// writer can do, http.ResponseController finds through Unwrap. A handler that
// takes the connection with Hijack closes it itself, also when it panics.
type trackedAnswer struct {
	http.ResponseWriter
	started bool
}

func (a *trackedAnswer) Unwrap() http.ResponseWriter { return a.ResponseWriter }

func (a *trackedAnswer) WriteHeader(status int) {
	a.ResponseWriter.WriteHeader(status)
	// After a 1xx the final status is still to come. 101 is a final one.
	if status >= http.StatusOK || status == http.StatusSwitchingProtocols {
		a.started = true
	}
}

func (a *trackedAnswer) Write(p []byte) (int, error) {
	a.started = true
	return a.ResponseWriter.Write(p)
}

// FlushError is here because a flush sends the status when nothing else has.
func (a *trackedAnswer) FlushError() error {
	a.started = true
	return http.NewResponseController(a.ResponseWriter).Flush()
}
