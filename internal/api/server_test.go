package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// patience ends a test that would hang. No test waits for it to pass.
const patience = 10 * time.Second

// receive returns the next value of from.
func receive[T any](t *testing.T, from <-chan T, what string) T {
	t.Helper()
	select {
	case value := <-from:
		return value
	case <-time.After(patience):
		t.Fatalf("waited %v for %s", patience, what)
		panic("not reached")
	}
}

// ownHost is the address that the server of a unit test takes for its own.
// Nothing listens there.
const (
	ownPort = "1234"
	ownHost = "127.0.0.1:" + ownPort
)

// newRequest returns a request that passes the request checks: it has the
// address of the server, and a write has the JSON media type.
func newRequest(method, target string, body io.Reader) *http.Request {
	r := httptest.NewRequest(method, target, body)
	r.Host = ownHost
	if !slices.Contains([]string{"GET", "HEAD", "OPTIONS"}, method) {
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

// testServer returns a server with table as its route table. An option that is
// not set gets a value for tests: the real clock, and a reporter that fails the
// test.
func testServer(t *testing.T, options Options, table ...route) *Server {
	t.Helper()
	if options.Clock == nil {
		options.Clock = clock.System()
	}
	if options.ReportPanic == nil {
		options.ReportPanic = func(report PanicReport) { t.Errorf("a handler panicked: %v", report.Value) }
	}
	s := newServer(options)
	s.hosts = loopbackHosts(ownPort)
	s.install(table)
	return s
}

func TestServerSettings(t *testing.T) {
	t.Run("should_set_header_and_idle_timeouts_and_no_write_timeout_when_server_is_built", func(t *testing.T) {
		got := New(Options{Clock: clock.System(), ReportPanic: func(PanicReport) {}}).http

		if got.ReadHeaderTimeout != 5*time.Second || got.IdleTimeout != 2*time.Minute {
			t.Errorf("header timeout %v, idle timeout %v, want 5s and 2m0s", got.ReadHeaderTimeout, got.IdleTimeout)
		}
		// Either of these two would end every stream and every long poll.
		if got.WriteTimeout != 0 || got.ReadTimeout != 0 {
			t.Errorf("write timeout %v, read timeout %v, want none", got.WriteTimeout, got.ReadTimeout)
		}
		if got.MaxHeaderBytes != 64<<10 {
			t.Errorf("header limit = %d, want 65536", got.MaxHeaderBytes)
		}
		if !got.DisableGeneralOptionsHandler {
			t.Error("net/http answers OPTIONS * itself, want it to reach the middleware")
		}
	})
	t.Run("should_panic_when_a_required_option_is_missing", func(t *testing.T) {
		for name, options := range map[string]Options{
			"Clock":       {ReportPanic: func(PanicReport) {}},
			"ReportPanic": {Clock: clock.System()},
		} {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("New without %s did not panic", name)
					}
				}()
				New(options)
			}()
		}
	})
}

// deadlineRecorder is an answer that notes the write deadlines it is given.
type deadlineRecorder struct {
	*httptest.ResponseRecorder
	deadlines []time.Time
}

func (r *deadlineRecorder) SetWriteDeadline(deadline time.Time) error {
	r.deadlines = append(r.deadlines, deadline)
	return nil
}

func TestDefaultWriteDeadline(t *testing.T) {
	t.Run("should_set_the_default_write_deadline_when_a_request_arrives", func(t *testing.T) {
		manual := clock.NewManual(time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC))
		var answer *deadlineRecorder
		var want time.Time
		slow := func(http.ResponseWriter, *http.Request) {
			if !slices.Equal(answer.deadlines, []time.Time{want}) {
				t.Errorf("the handler starts with the deadlines %v, want %v", answer.deadlines, want)
			}
			manual.Advance(time.Minute)
		}
		s := testServer(t, Options{Clock: manual}, route{method: "GET", path: "/api/v1/slow", handler: slow})
		for _, path := range []string{"/api/v1/slow", "/api/v1/none", "/api//"} {
			manual.Advance(time.Hour) // the server has run for a while when a request arrives
			answer = &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
			want = manual.Now().Add(90 * time.Second)

			s.http.Handler.ServeHTTP(answer, newRequest("GET", path, nil))

			if !slices.Equal(answer.deadlines, []time.Time{want}) {
				t.Errorf("%s: deadlines = %v, want only %v", path, answer.deadlines, want)
			}
		}
	})
}

func TestErrorAnswers(t *testing.T) {
	t.Run("should_answer_with_code_and_status_of_the_contract_when_a_request_fails", func(t *testing.T) {
		s := testServer(t, Options{ReportPanic: func(PanicReport) {}},
			route{method: "GET", path: "/api/v1/meta", handler: say("meta")},
			route{method: "GET", path: "/api/v1/panic", handler: func(http.ResponseWriter, *http.Request) { panic("x") }},
		)
		for _, tt := range []struct {
			name, method, path string
			status             int
			code               domain.ErrorCode
		}{
			{"unknown path", "GET", "/api/v1/none", 404, "NOT_FOUND"},
			{"unclean path", "GET", "/api/v1//meta", 404, "NOT_FOUND"},
			{"wrong method", "POST", "/api/v1/meta", 405, "METHOD_NOT_ALLOWED"},
			{"panic", "GET", "/api/v1/panic", 500, "INTERNAL_ERROR"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				wantError(t, ask(s.http.Handler, tt.method, tt.path), tt.status, tt.code)
			})
		}
		t.Run("payload too large", func(t *testing.T) {
			answer := httptest.NewRecorder()
			s.http.Handler.ServeHTTP(answer, newRequest("GET", "/api/v1/meta", strings.NewReader("a")))
			wantPayloadTooLarge(t, answer, 0) // the row has no limit of its own
		})
		if err := s.Shutdown(t.Context()); err != nil {
			t.Fatalf("shut down: %v", err)
		}
		for _, path := range []string{"/api/v1/meta", "/api/v1/none", "/api//", "/"} {
			t.Run("shutting down "+path, func(t *testing.T) {
				wantError(t, ask(s.http.Handler, "GET", path), 503, "SHUTTING_DOWN")
			})
		}
	})
}
