package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
)

// endableContext has a deadline that passes when the test closes passed.
type endableContext struct {
	context.Context
	passed chan struct{}
}

func (c endableContext) Done() <-chan struct{} { return c.passed }

func (c endableContext) Err() error {
	select {
	case <-c.passed:
		return context.DeadlineExceeded
	default:
		return nil
	}
}

func newEndableContext() endableContext {
	return endableContext{context.Background(), make(chan struct{})}
}

// passedDeadline returns a context whose deadline has passed.
func passedDeadline() context.Context {
	ctx := newEndableContext()
	close(ctx.passed)
	return ctx
}

// record is a list that several goroutines may add to.
type record struct {
	mu    sync.Mutex
	steps []string
}

func (r *record) add(step string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.steps = append(r.steps, step)
}

func (r *record) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.steps)
}

// inBackground runs a shutdown and returns where its error arrives.
func inBackground(ctx context.Context, s *Server) <-chan error {
	result := make(chan error, 1)
	go func() { result <- s.Shutdown(ctx) }()
	return result
}

// stuckListener cannot be closed.
type stuckListener struct {
	net.Listener
	err error
}

func (l stuckListener) Close() error { return l.err }

func TestShutdownWithoutRequests(t *testing.T) {
	t.Run("should_return_the_error_when_the_listener_does_not_close", func(t *testing.T) {
		s := testServer(t, Options{})
		stuck := errors.New("the port stays open")
		s.listener = stuckListener{err: stuck}
		if err := s.Shutdown(t.Context()); !errors.Is(err, stuck) {
			t.Errorf("error = %v, want %v", err, stuck)
		}
	})
	t.Run("should_run_every_final_closer_when_one_fails", func(t *testing.T) {
		first, third := errors.New("first"), errors.New("third")
		var steps record
		closer := func(name string, err error) func() error {
			return func() error { steps.add(name); return err }
		}
		s := testServer(t, Options{
			CloseStreams: []func(){func() { steps.add("stream 1") }, func() { steps.add("stream 2") }},
			CloseLast:    []func() error{closer("last 1", first), closer("last 2", nil), closer("last 3", third)},
		})
		err := s.Shutdown(t.Context())
		if !errors.Is(err, first) || !errors.Is(err, third) {
			t.Errorf("error = %v, want both that the closers returned", err)
		}
		if got, want := steps.all(), []string{"stream 1", "stream 2", "last 1", "last 2", "last 3"}; !slices.Equal(got, want) {
			t.Errorf("steps = %q, want %q", got, want)
		}
	})
	t.Run("should_run_every_final_closer_when_a_closer_panics", func(t *testing.T) {
		const secret = "the text of the panic"
		for _, broken := range []string{"stream 1", "last 1"} {
			t.Run(broken, func(t *testing.T) {
				var steps record
				var reports []PanicReport
				run := func(name string) {
					steps.add(name)
					if name == broken {
						panicWith(secret)
					}
				}
				s := testServer(t, Options{
					ReportPanic:  func(report PanicReport) { reports = append(reports, report) },
					CloseStreams: []func(){func() { run("stream 1") }, func() { run("stream 2") }},
					CloseLast:    []func() error{func() error { run("last 1"); return nil }, func() error { run("last 2"); return nil }},
				})
				var first error
				func() {
					defer func() {
						if value := recover(); value != nil {
							t.Errorf("the panic %q left Shutdown", value)
						}
					}()
					first = s.Shutdown(t.Context())
				}()
				if first == nil || strings.Contains(first.Error(), secret) {
					t.Errorf("error = %v, want one that does not repeat the panic", first)
				}
				if second := s.Shutdown(t.Context()); second == nil || second != first {
					t.Errorf("error of a later call = %v, want the first one, %v", second, first)
				}
				if got, want := steps.all(), []string{"stream 1", "stream 2", "last 1", "last 2"}; !slices.Equal(got, want) {
					t.Errorf("steps = %q, want %q", got, want)
				}
				if len(reports) != 1 || reports[0].Value != secret || !strings.Contains(string(reports[0].Stack), "api.panicWith") {
					t.Errorf("reports = %v, want one with the panic and its stack", reports)
				}
			})
		}
	})
	t.Run("should_run_each_step_once_when_shutdown_is_called_again", func(t *testing.T) {
		failed := errors.New("the store did not close")
		var steps record
		s := testServer(t, Options{
			CloseStreams: []func(){func() { steps.add("streams") }},
			CloseLast:    []func() error{func() error { steps.add("last"); return failed }},
		})
		var calls sync.WaitGroup
		for range 8 {
			calls.Go(func() {
				if err := s.Shutdown(t.Context()); !errors.Is(err, failed) {
					t.Errorf("error = %v, want the one of the closer", err)
				}
			})
		}
		calls.Wait()
		if err := s.Shutdown(t.Context()); !errors.Is(err, failed) {
			t.Errorf("error of a later call = %v, want the same", err)
		}
		if got := steps.all(); !slices.Equal(got, []string{"streams", "last"}) {
			t.Errorf("steps = %q, want each once", got)
		}
	})
	t.Run("should_return_the_first_result_when_a_later_call_has_no_time_left", func(t *testing.T) {
		failed := errors.New("the store did not close")
		s := testServer(t, Options{CloseLast: []func() error{func() error { return failed }}})
		s.Shutdown(t.Context())
		for range 100 { // a choice at random would pass once
			if err := s.Shutdown(passedDeadline()); !errors.Is(err, failed) {
				t.Fatalf("error = %v, want the one of the closer", err)
			}
		}
	})
	t.Run("should_return_its_own_deadline_error_when_a_second_shutdown_waits", func(t *testing.T) {
		closing, release := make(chan struct{}), make(chan struct{})
		s := testServer(t, Options{CloseLast: []func() error{func() error { close(closing); <-release; return nil }}})
		first := inBackground(t.Context(), s)
		receive(t, closing, "the final closer")

		second := inBackground(passedDeadline(), s)
		if err := receive(t, second, "the second call"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error of the second call = %v, want its deadline", err)
		}
		close(release)
		if err := receive(t, first, "the first call"); err != nil {
			t.Errorf("error of the first call = %v, want none", err)
		}
	})
	t.Run("should_refuse_to_listen_when_shutdown_has_begun", func(t *testing.T) {
		s := testServer(t, Options{})
		if err := s.Shutdown(t.Context()); err != nil {
			t.Fatalf("shut down: %v", err)
		}
		if bound, err := s.Listen("127.0.0.1:0"); !errors.Is(err, http.ErrServerClosed) || bound != nil {
			t.Errorf("Listen = %v, %v, want %v", bound, err, http.ErrServerClosed)
			s.listener.Close()
		}
	})
}
