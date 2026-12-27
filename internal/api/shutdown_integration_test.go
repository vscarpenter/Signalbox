//go:build integration

package api

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// connection is a raw connection to the server under test.
type connection struct {
	net.Conn
	reader *bufio.Reader
}

func dial(t *testing.T, address string) *connection {
	t.Helper()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(patience))
	return &connection{conn, bufio.NewReader(conn)}
}

// ask sends the text of a request and reads one answer.
func (c *connection) ask(request string) (status int, body string, err error) {
	if _, err := io.WriteString(c, request); err != nil {
		return 0, "", err
	}
	answer, err := http.ReadResponse(c.reader, nil)
	if err != nil {
		return 0, "", err
	}
	defer answer.Body.Close()
	text, err := io.ReadAll(answer.Body)
	return answer.StatusCode, string(text), err
}

const askMeta = "GET /api/v1/meta HTTP/1.1\r\nHost: test\r\n\r\n"

// dialIdle returns a connection that has had one answer and stays open.
func dialIdle(t *testing.T, address string) *connection {
	t.Helper()
	conn := dial(t, address)
	if status, _, err := conn.ask(askMeta); err != nil || status != http.StatusOK {
		t.Fatalf("first request of a connection: %d %v", status, err)
	}
	return conn
}

// waitForDrain returns once the server has begun to drain. net/http closes the
// idle connections then, and no step before it does.
func waitForDrain(t *testing.T, idle *connection) {
	t.Helper()
	if _, err := idle.reader.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("read of an idle connection = %v, want it closed by the drain", err)
	}
}

// inBackground runs a shutdown and returns where its error arrives.
func inBackground(ctx context.Context, s *Server) <-chan error {
	result := make(chan error, 1)
	go func() { result <- s.Shutdown(ctx) }()
	return result
}

var metaRow = route{method: "GET", path: "/api/v1/meta", handler: say("meta")}

func TestShutdownWithRequests(t *testing.T) {
	t.Run("should_finish_in_flight_request_and_refuse_new_ones_when_shutdown_starts", func(t *testing.T) {
		entered, release := make(chan struct{}), make(chan struct{})
		work := func(w http.ResponseWriter, r *http.Request) {
			close(entered)
			<-release
			if r.Context().Err() == nil { // work that stops when its context is cancelled
				io.WriteString(w, "done")
			}
		}
		var idle *connection
		late := make(chan string, 1)
		askLate := func() {
			_, body, err := idle.ask(askMeta)
			late <- body + errorText(err)
		}
		s := testServer(t, Options{CloseStreams: []func(){askLate}}, metaRow,
			route{method: "GET", path: "/api/v1/work", handler: work})
		address := start(t, s)
		idle = dialIdle(t, address)
		silent := dial(t, address) // accepted before the request below, and has sent nothing yet
		answer := make(chan string, 1)
		go func() {
			_, body, err := get(&http.Client{Transport: &http.Transport{}}, "http://"+address+"/api/v1/work")
			answer <- body + errorText(err)
		}()
		receive(t, entered, "the request in flight")

		result := inBackground(t.Context(), s)
		if got := receive(t, late, "the late request"); envelopeCode(t, got) != domain.ErrorCodeShuttingDown {
			t.Errorf("request before the drain = %q, want the code %s", got, domain.ErrorCodeShuttingDown)
		}
		waitForDrain(t, idle)
		// net/http itself refuses a request that comes during the drain.
		if status, body, err := silent.ask(askMeta); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("request during the drain = %d %q %v, want the connection closed", status, body, err)
		}
		if conn, err := net.Dial("tcp", address); err == nil {
			conn.Close()
			t.Error("a new connection was accepted")
		}
		close(release)
		if got := receive(t, answer, "the answer in flight"); got != "done" {
			t.Errorf("answer in flight = %q, want it whole", got)
		}
		if err := receive(t, result, "Shutdown"); err != nil {
			t.Errorf("Shutdown = %v, want no error", err)
		}
	})
	t.Run("should_answer_shutting_down_when_a_request_arrives_between_the_first_and_the_third_step", func(t *testing.T) {
		var open *connection
		var got string
		s := testServer(t, Options{CloseStreams: []func(){func() {
			_, body, err := open.ask(askMeta)
			got = body + errorText(err)
		}}}, metaRow)
		open = dialIdle(t, start(t, s))
		if err := receive(t, inBackground(t.Context(), s), "Shutdown"); err != nil {
			t.Errorf("Shutdown = %v, want no error", err)
		}
		if envelopeCode(t, got) != domain.ErrorCodeShuttingDown {
			t.Errorf("answer = %q, want the code %s", got, domain.ErrorCodeShuttingDown)
		}
	})
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestShutdownOrder(t *testing.T) {
	t.Run("should_run_shutdown_steps_in_order_when_a_long_request_is_open", func(t *testing.T) {
		var steps record
		var s *Server
		entered := make(chan struct{}, 2)
		streamEnded, release := make(chan struct{}), make(chan struct{})
		stream := func(_ http.ResponseWriter, r *http.Request) {
			entered <- struct{}{}
			<-s.longLived.Done()
			steps.add("stream ended")
			close(streamEnded)
		}
		work := func(http.ResponseWriter, *http.Request) {
			entered <- struct{}{}
			<-release
			steps.add("request finished")
		}
		var address string
		closeStreams := func() {
			if conn, err := net.Dial("tcp", address); err == nil {
				conn.Close()
				steps.add("listener still open")
			}
			select {
			case <-streamEnded: // a closer may wait for its streams
			case <-time.After(patience):
			}
			steps.add("streams closed")
		}
		s = testServer(t, Options{
			CloseStreams: []func(){closeStreams},
			CloseLast:    []func() error{func() error { steps.add("store closed"); return nil }},
		}, metaRow,
			route{method: "GET", path: "/api/v1/stream", handler: stream},
			route{method: "GET", path: "/api/v1/work", handler: work},
		)
		address = start(t, s)
		idle := dialIdle(t, address)
		for _, name := range []string{"stream", "work"} {
			io.WriteString(dial(t, address), "GET /api/v1/"+name+" HTTP/1.1\r\nHost: test\r\n\r\n")
			receive(t, entered, name)
		}

		ctx, cancel := context.WithTimeout(t.Context(), patience)
		defer cancel()
		result := inBackground(ctx, s)
		waitForDrain(t, idle)
		close(release)
		if err := receive(t, result, "Shutdown"); err != nil {
			t.Errorf("Shutdown = %v, want no error before the deadline", err)
		}
		want := []string{"stream ended", "streams closed", "request finished", "store closed"}
		if got := steps.all(); !slices.Equal(got, want) {
			t.Errorf("steps = %q, want %q", got, want)
		}
	})
}

func TestShutdownDeadline(t *testing.T) {
	// openPost starts a request that names ten bytes and sends three, so that
	// net/http does not notice when its connection closes.
	const openPost = "POST /api/v1/work HTTP/1.1\r\nHost: test\r\nContent-Length: 10\r\n\r\nabc"

	t.Run("should_cancel_base_context_when_drain_deadline_passes", func(t *testing.T) {
		contexts := make(chan context.Context, 1)
		ended := make(chan struct{})
		work := func(_ http.ResponseWriter, r *http.Request) {
			contexts <- r.Context()
			<-r.Context().Done()
			close(ended)
		}
		var steps record
		s := testServer(t, Options{CloseLast: []func() error{func() error { steps.add("store closed"); return nil }}},
			metaRow, route{method: "POST", path: "/api/v1/work", bodyLimit: 1 << 10, handler: work})
		address := start(t, s)
		idle := dialIdle(t, address)
		io.WriteString(dial(t, address), openPost)
		request := receive(t, contexts, "the request")

		deadline := newEndableContext()
		result := inBackground(deadline, s)
		waitForDrain(t, idle)
		if err := request.Err(); err != nil {
			t.Errorf("context of the request during the drain = %v, want it alive", err)
		}
		close(deadline.passed)
		if err := receive(t, result, "Shutdown"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want the error of the deadline", err)
		}
		receive(t, ended, "the end of the handler")
		if got := steps.all(); len(got) != 1 {
			t.Errorf("final closers = %q, want them run after the deadline too", got)
		}
	})
	t.Run("should_end_a_handler_that_waits_for_a_body_when_drain_deadline_passes", func(t *testing.T) {
		entered, read := make(chan struct{}), make(chan error, 1)
		work := func(_ http.ResponseWriter, r *http.Request) {
			close(entered)
			_, err := io.ReadAll(r.Body)
			read <- err
		}
		s := testServer(t, Options{}, route{method: "POST", path: "/api/v1/work", bodyLimit: 1 << 10, handler: work})
		io.WriteString(dial(t, start(t, s)), openPost)
		receive(t, entered, "the request")
		if err := receive(t, inBackground(passedDeadline(), s), "Shutdown"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want the error of the deadline", err)
		}
		if err := receive(t, read, "the end of the read"); err == nil {
			t.Error("the handler read a whole body, want an error")
		}
	})
	t.Run("should_return_when_a_handler_ignores_its_context", func(t *testing.T) {
		entered, release, ended := make(chan struct{}), make(chan struct{}), make(chan struct{})
		work := func(http.ResponseWriter, *http.Request) {
			close(entered)
			<-release
			close(ended)
		}
		var steps record
		s := testServer(t, Options{CloseLast: []func() error{func() error { steps.add("store closed"); return nil }}},
			route{method: "GET", path: "/api/v1/work", handler: work})
		conn := dial(t, start(t, s))
		io.WriteString(conn, "GET /api/v1/work HTTP/1.1\r\nHost: test\r\n\r\n")
		receive(t, entered, "the request")

		if err := receive(t, inBackground(passedDeadline(), s), "Shutdown"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want the error of the deadline", err)
		}
		if _, err := conn.reader.ReadByte(); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("read = %v, want the connection closed", err)
		}
		if got := steps.all(); len(got) != 1 {
			t.Errorf("final closers = %q, want them run", got)
		}
		close(release)
		receive(t, ended, "the end of the handler")
	})
}

func TestServeResult(t *testing.T) {
	listening := func(t *testing.T) *Server {
		t.Helper()
		s := testServer(t, Options{})
		if _, err := s.Listen("127.0.0.1:0"); err != nil {
			t.Fatalf("listen: %v", err)
		}
		return s
	}
	t.Run("should_return_nil_from_serve_when_shutdown_begins", func(t *testing.T) {
		served := make(chan error, 1)
		duringStep2 := errors.New("Serve did not return")
		s := testServer(t, Options{CloseStreams: []func(){func() {
			select {
			case duringStep2 = <-served:
			case <-time.After(patience):
			}
		}}}, metaRow)
		bound, err := s.Listen("127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		go func() { served <- s.Serve() }()
		dialIdle(t, bound.String()) // the server serves
		if err := s.Shutdown(t.Context()); err != nil || duringStep2 != nil {
			t.Errorf("Shutdown = %v, Serve = %v, want no error", err, duringStep2)
		}
	})
	t.Run("should_return_nil_from_serve_when_shutdown_came_first", func(t *testing.T) {
		s := listening(t)
		address := s.listener.Addr().String()
		if err := s.Shutdown(t.Context()); err != nil {
			t.Errorf("Shutdown = %v, want no error", err)
		}
		if conn, err := net.Dial("tcp", address); err == nil {
			conn.Close()
			s.listener.Close()
			t.Error("the port is still open")
		}
		if err := s.Serve(); err != nil {
			t.Errorf("Serve = %v, want no error", err)
		}
	})
	t.Run("should_return_the_error_from_serve_when_the_listener_ends_by_itself", func(t *testing.T) {
		s := listening(t)
		s.listener.Close()
		if err := s.Serve(); !errors.Is(err, net.ErrClosed) {
			t.Errorf("Serve = %v, want %v", err, net.ErrClosed)
		}
	})
	t.Run("should_close_without_an_error_when_the_listener_is_closed_twice", func(t *testing.T) {
		// Both Shutdown and net/http close it, and an error of the second would
		// become the result of Shutdown.
		s := listening(t)
		if err := errors.Join(s.listener.Close(), s.listener.Close()); err != nil {
			t.Errorf("error = %v, want none", err)
		}
	})
}
