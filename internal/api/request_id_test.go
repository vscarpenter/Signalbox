package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestRequestID(t *testing.T) {
	t.Run("should_return_a_request_id_when_any_response_is_written", func(t *testing.T) {
		var inHandler, inReport string
		s := testServer(t, Options{ReportPanic: func(report PanicReport) { inReport = report.RequestID }},
			route{method: "GET", path: "/api/v1/meta", handler: func(_ http.ResponseWriter, r *http.Request) {
				inHandler = requestID(r.Context())
			}},
			route{method: "GET", path: "/api/v1/panic", handler: func(http.ResponseWriter, *http.Request) { panic("x") }},
			route{method: "POST", path: "/api/v1/repos", handler: say("registered")},
		)
		idOf := func(t *testing.T, method, path string, status int) string {
			t.Helper()
			var body io.Reader
			if method == "POST" {
				body = strings.NewReader("a body over the limit 0")
			}
			request := httptest.NewRequest(method, path, body)
			request.Header.Set("X-Request-Id", "chosen by the client")
			answer := httptest.NewRecorder()
			s.http.Handler.ServeHTTP(answer, request)
			ids := answer.Result().Header["X-Request-Id"]
			if answer.Code != status || len(ids) != 1 || ids[0] == "" || ids[0] == "chosen by the client" {
				t.Errorf("%s %s: status %d, ids %q, want %d and one id of the server", method, path, answer.Code, ids, status)
				return ""
			}
			return ids[0]
		}

		idOf(t, "GET", "/api/v1/none", 404)
		idOf(t, "GET", "/api//", 404)
		idOf(t, "PATCH", "/api/v1/meta", 405)
		idOf(t, "POST", "/api/v1/repos", 413)
		if id := idOf(t, "GET", "/api/v1/panic", 500); inReport != id {
			t.Errorf("id in the report = %q, want %q", inReport, id)
		}
		answer := ask(s.http.Handler, "GET", "/api/v1/meta")
		if id := answer.Result().Header.Get("X-Request-Id"); id == "" || inHandler != id {
			t.Errorf("id in the handler = %q, id in the answer = %q, want the same", inHandler, id)
		}
		if err := s.Shutdown(t.Context()); err != nil {
			t.Fatalf("shut down: %v", err)
		}
		idOf(t, "GET", "/api/v1/meta", 503)
	})
	t.Run("should_make_different_ids_when_requests_arrive_at_the_same_time", func(t *testing.T) {
		const requests = 100
		s := testServer(t, Options{}, route{method: "GET", path: "/api/v1/meta", handler: say("meta")})
		var ids sync.Map
		var running sync.WaitGroup
		for range requests {
			running.Go(func() {
				id := ask(s.http.Handler, "GET", "/api/v1/meta").Result().Header.Get("X-Request-Id")
				if _, seen := ids.LoadOrStore(id, true); seen || id == "" {
					t.Errorf("id %q is empty or was given to another request", id)
				}
			})
		}
		running.Wait()
	})
}
