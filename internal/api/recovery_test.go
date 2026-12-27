package api

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// panicRun is what one request to a handler that panics led to.
type panicRun struct {
	answer  *httptest.ResponseRecorder
	reports []PanicReport
	passed  any // the panic that left the middleware, or nil
}

func runPanicking(t *testing.T, handler http.HandlerFunc) panicRun {
	t.Helper()
	return runPanickingWith(t, clock.System(), handler)
}

func runPanickingWith(t *testing.T, now clock.Clock, handler http.HandlerFunc) panicRun {
	t.Helper()
	run := panicRun{answer: httptest.NewRecorder()}
	options := Options{Clock: now, ReportPanic: func(report PanicReport) { run.reports = append(run.reports, report) }}
	s := testServer(t, options, route{method: "GET", path: "/api/v1/panic", handler: handler})
	func() {
		defer func() { run.passed = recover() }()
		s.http.Handler.ServeHTTP(run.answer, httptest.NewRequest("GET", "/api/v1/panic", nil))
	}()
	return run
}

// panicWith is named in the stack of the panics below.
func panicWith(value any) { panic(value) }

// brokenClock stands for a mistake in the middleware.
type brokenClock struct{ clock.Clock }

func (brokenClock) Now() time.Time { panic("no time") }

func TestRecovery(t *testing.T) {
	t.Run("should_return_internal_error_envelope_when_handler_panics", func(t *testing.T) {
		const secret = "the text of the panic"
		for name, value := range map[string]any{
			"text": secret, "error": errors.New(secret), "value that cannot be compared": []string{secret},
		} {
			t.Run(name, func(t *testing.T) {
				run := runPanicking(t, func(w http.ResponseWriter, _ *http.Request) {
					w.Header().Set("Content-Length", "5")
					panicWith(value)
				})
				message := wantError(t, run.answer, http.StatusInternalServerError, domain.ErrorCodeInternalError)
				if message != "The daemon failed to answer this request." {
					t.Errorf("message = %q, want the one that says nothing about the panic", message)
				}
				if got := run.answer.Result().Header.Get("Content-Length"); got != "" {
					t.Errorf("Content-Length = %q, want the one of the handler gone", got)
				}
				if len(run.reports) != 1 || !reflect.DeepEqual(run.reports[0].Value, value) {
					t.Fatalf("reports = %v, want one with %v", run.reports, value)
				}
				if stack := string(run.reports[0].Stack); !strings.Contains(stack, "api.panicWith") {
					t.Errorf("the stack does not name the function that panicked:\n%s", stack)
				}
				if run.passed != nil {
					t.Errorf("the panic %v left the middleware", run.passed)
				}
			})
		}
	})
	t.Run("should_return_internal_error_envelope_when_handler_panics_with_nil", func(t *testing.T) {
		run := runPanicking(t, func(http.ResponseWriter, *http.Request) { panicWith(nil) })
		wantError(t, run.answer, http.StatusInternalServerError, domain.ErrorCodeInternalError)
		if len(run.reports) != 1 {
			t.Fatalf("reports = %v, want one", run.reports)
		}
		if _, ok := run.reports[0].Value.(*runtime.PanicNilError); !ok {
			t.Errorf("reported value = %v, want the error of a nil panic", run.reports[0].Value)
		}
	})
	t.Run("should_return_internal_error_envelope_when_the_middleware_panics", func(t *testing.T) {
		run := runPanickingWith(t, brokenClock{}, say("not reached"))
		wantError(t, run.answer, http.StatusInternalServerError, domain.ErrorCodeInternalError)
		if len(run.reports) != 1 || run.reports[0].Value != "no time" || run.passed != nil {
			t.Errorf("reports = %v, panic that reaches net/http = %v, want one report and none", run.reports, run.passed)
		}
	})
	t.Run("should_return_internal_error_when_an_error_answer_cannot_be_written", func(t *testing.T) {
		for name, handler := range map[string]http.HandlerFunc{
			"code without a status": func(w http.ResponseWriter, _ *http.Request) { writeError(w, "NO_SUCH_CODE", "x") },
			"message that is no text": func(w http.ResponseWriter, _ *http.Request) {
				writeError(w, domain.ErrorCodeNotFound, "\xff")
			},
			"status that net/http refuses": func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(1000) },
		} {
			t.Run(name, func(t *testing.T) {
				run := runPanicking(t, handler)
				wantError(t, run.answer, http.StatusInternalServerError, domain.ErrorCodeInternalError)
				if len(run.reports) != 1 {
					t.Errorf("reports = %v, want one", run.reports)
				}
			})
		}
	})
}

func TestRecoveryAborts(t *testing.T) {
	t.Run("should_abort_and_add_nothing_when_handler_panics_after_a_part_of_the_answer", func(t *testing.T) {
		for name, part := range map[string]struct {
			send   func(http.ResponseWriter)
			status int
			want   string
		}{
			"text":   {func(w http.ResponseWriter) { io.WriteString(w, "part") }, http.StatusOK, "part"},
			"status": {func(w http.ResponseWriter) { w.WriteHeader(http.StatusOK) }, http.StatusOK, ""},
			"status 101, final like a 200": {func(w http.ResponseWriter) { w.WriteHeader(http.StatusSwitchingProtocols) },
				http.StatusSwitchingProtocols, ""},
			"flush": {func(w http.ResponseWriter) { http.NewResponseController(w).Flush() }, http.StatusOK, ""},
		} {
			t.Run(name, func(t *testing.T) {
				run := runPanicking(t, func(w http.ResponseWriter, _ *http.Request) {
					part.send(w)
					panicWith("late")
				})
				if run.passed != http.ErrAbortHandler {
					t.Errorf("panic that reaches net/http = %v, want %v", run.passed, http.ErrAbortHandler)
				}
				if got := run.answer.Body.String(); got != part.want || run.answer.Code != part.status {
					t.Errorf("answer = %d %q, want %d %q", run.answer.Code, got, part.status, part.want)
				}
				if len(run.reports) != 1 || run.reports[0].Value != "late" {
					t.Errorf("reports = %v, want one with the value of the handler", run.reports)
				}
			})
		}
	})
	t.Run("should_abort_without_a_report_when_handler_panics_with_err_abort_handler", func(t *testing.T) {
		run := runPanicking(t, func(http.ResponseWriter, *http.Request) { panicWith(http.ErrAbortHandler) })
		if run.passed != http.ErrAbortHandler {
			t.Errorf("panic that reaches net/http = %v, want %v", run.passed, http.ErrAbortHandler)
		}
		if len(run.reports) != 0 || run.answer.Body.Len() != 0 {
			t.Errorf("reports = %v, answer = %q, want none", run.reports, run.answer.Body)
		}
	})
}
