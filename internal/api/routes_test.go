package api

import (
	"io"
	"net/http"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// say returns a handler that answers 200 with text.
func say(text string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, text) }
}

// sampleTable has a path with one method, one with two, and a wildcard that
// also matches a path of another row.
func sampleTable() []route {
	return []route{
		{method: "GET", path: "/api/v1/meta", handler: say("meta")},
		{method: "GET", path: "/api/v1/repos", handler: say("list")},
		{method: "POST", path: "/api/v1/repos", handler: say("register")},
		{method: "GET", path: "/api/v1/tasks/{id}", handler: func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "task "+r.PathValue("id"))
		}},
		{method: "POST", path: "/api/v1/tasks/upsert", handler: say("upsert")},
	}
}

func TestRouting(t *testing.T) {
	router := newRouter(sampleTable())

	t.Run("should_call_the_handler_with_path_values_when_a_row_matches", func(t *testing.T) {
		for _, tt := range []struct{ method, path, want string }{
			{"GET", "/api/v1/meta", "meta"},
			{"GET", "/api/v1/meta?x=//", "meta"},
			{"POST", "/api/v1/repos", "register"},
			{"GET", "/api/v1/tasks/task_1", "task task_1"},
			{"GET", "/api/v1/tasks/upsert", "task upsert"},
			{"POST", "/api/v1/tasks/upsert", "upsert"},
		} {
			answer := ask(router, tt.method, tt.path)
			if answer.Code != http.StatusOK || answer.Body.String() != tt.want {
				t.Errorf("%s %s: %d %q, want 200 %q", tt.method, tt.path, answer.Code, answer.Body, tt.want)
			}
		}
	})
	t.Run("should_serve_head_when_the_row_is_a_get", func(t *testing.T) {
		if answer := ask(router, "HEAD", "/api/v1/meta"); answer.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", answer.Code)
		}
	})
	t.Run("should_build_the_router_when_the_real_table_is_registered", func(t *testing.T) {
		// Two patterns that conflict panic here, which would be the start of the daemon.
		s := New(Options{Clock: clock.System(), ReportPanic: func(PanicReport) {}})
		s.hosts = loopbackHosts(ownPort)
		wantError(t, ask(s.http.Handler, "GET", "/api/v1/none"), http.StatusNotFound, domain.ErrorCodeNotFound)
	})
}

func TestUnknownPath(t *testing.T) {
	router := newRouter(sampleTable())

	t.Run("should_return_json_404_when_api_path_is_unknown", func(t *testing.T) {
		for _, method := range []string{"GET", "POST", "OPTIONS"} {
			for _, path := range []string{"/api/v1/none", "/api/v2/meta", "/api/v1/tasks", "/api/v1/tasks/a/b", "/api/x"} {
				t.Run(method+" "+path, func(t *testing.T) {
					answer := ask(router, method, path)
					wantError(t, answer, http.StatusNotFound, domain.ErrorCodeNotFound)
					if allow, ok := answer.Result().Header["Allow"]; ok {
						t.Errorf("Allow = %q, want no such header", allow)
					}
				})
			}
		}
	})
	t.Run("should_return_json_404_when_api_path_is_not_clean", func(t *testing.T) {
		for _, method := range []string{"GET", "POST"} {
			for _, path := range []string{
				"/api", "/api/", "/api/v1//meta", "/api/./x", "/api/v1/../v1/meta", "/api/../x", "/api/v1/meta/",
				"/api/v1/%2e%2e/v1/meta", "/api/v1/x%2F", "/api%2Fv1/meta", "/%61pi/v1/meta", "/api//",
				// To the mux, each of these is a value for the wildcard of a row.
				"/api/v1/tasks/%2e%2e", "/api/v1/tasks/x%2F", "/api/v1/tasks/%2Fx",
			} {
				t.Run(method+" "+path, func(t *testing.T) {
					wantError(t, ask(router, method, path), http.StatusNotFound, domain.ErrorCodeNotFound)
				})
			}
		}
	})
	t.Run("should_leave_the_path_to_the_router_when_it_is_outside_api", func(t *testing.T) {
		for path, status := range map[string]int{
			"/":               http.StatusNotFound,
			"/apis":           http.StatusNotFound,
			"/a//b":           http.StatusTemporaryRedirect,
			"//api/v1/meta":   http.StatusTemporaryRedirect,
			"/x/../api/v1/me": http.StatusTemporaryRedirect,
		} {
			answer := ask(router, "GET", path)
			if got := answer.Result().Header.Get("Content-Type"); answer.Code != status || got == "application/json" {
				t.Errorf("%s: %d %s, want %d and no JSON", path, answer.Code, got, status)
			}
		}
	})
}

func TestWrongMethod(t *testing.T) {
	router := newRouter(sampleTable())

	t.Run("should_return_json_405_with_allow_header_when_method_is_wrong", func(t *testing.T) {
		for _, tt := range []struct{ method, path, allow string }{
			{"POST", "/api/v1/meta", "GET, HEAD"},
			{"OPTIONS", "/api/v1/meta", "GET, HEAD"},
			{"DELETE", "/api/v1/repos", "GET, HEAD, POST"},
			{"PATCH", "/api/v1/tasks/task_1", "GET, HEAD"},
			{"PUT", "/api/v1/tasks/upsert", "GET, HEAD, POST"},
		} {
			t.Run(tt.method+" "+tt.path, func(t *testing.T) {
				answer := ask(router, tt.method, tt.path)
				wantError(t, answer, http.StatusMethodNotAllowed, domain.ErrorCodeMethodNotAllowed)
				if got := answer.Result().Header.Get("Allow"); got != tt.allow {
					t.Errorf("Allow = %q, want %q", got, tt.allow)
				}
			})
		}
	})
	t.Run("should_leave_head_out_of_allow_when_the_path_has_no_get", func(t *testing.T) {
		answer := ask(newRouter([]route{{method: "POST", path: "/api/v1/session", handler: say("in")}}), "HEAD", "/api/v1/session")
		wantError(t, answer, http.StatusMethodNotAllowed, domain.ErrorCodeMethodNotAllowed)
		if got := answer.Result().Header.Get("Allow"); got != "POST" {
			t.Errorf("Allow = %q, want POST", got)
		}
	})
}
