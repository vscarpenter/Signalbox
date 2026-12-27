package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// ownOrigin is the origin of the page of the daemon, opened under ownHost.
const ownOrigin = "http://" + ownHost

// refusals has the status and the text of each refusal. The text is fixed, so
// it cannot repeat a value of the request.
var refusals = map[domain.ErrorCode]struct {
	status  int
	message string
}{
	"HOST_NOT_ALLOWED":       {403, "The daemon answers only under its own loopback address and port."},
	"FORBIDDEN_ORIGIN":       {403, "The daemon takes no request from another site."},
	"UNSUPPORTED_MEDIA_TYPE": {415, "A write needs the content type application/json."},
}

// guarded is a server whose handlers count their calls.
type guarded struct {
	*Server
	calls int
}

func newGuarded(t *testing.T, options Options) *guarded {
	t.Helper()
	g := &guarded{}
	count := func(w http.ResponseWriter, _ *http.Request) {
		g.calls++
		io.WriteString(w, "called")
	}
	stream := func(w http.ResponseWriter, _ *http.Request) {
		g.calls++
		http.NewResponseController(w).Flush()
	}
	table := []route{
		{method: "GET", path: "/api/v1/meta", handler: count},
		{method: "GET", path: "/api/v1/stream", handler: stream},
	}
	for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
		table = append(table, route{method: method, path: "/api/v1/repos", handler: count})
	}
	g.Server = testServer(t, options, table...)
	return g
}

// ask sends a request that passes every check, once change has altered it.
func (g *guarded) ask(method, target string, change func(*http.Request)) *httptest.ResponseRecorder {
	r := newRequest(method, target, nil)
	if change != nil {
		change(r)
	}
	answer := httptest.NewRecorder()
	g.calls = 0
	g.http.Handler.ServeHTTP(answer, r)
	return answer
}

// wantRefusal checks the answer of the last ask: the envelope, the headers that
// every answer has, and that no handler ran.
func (g *guarded) wantRefusal(t *testing.T, answer *httptest.ResponseRecorder, code domain.ErrorCode) {
	t.Helper()
	if message := wantError(t, answer, refusals[code].status, code); message != refusals[code].message {
		t.Errorf("message = %q, want %q", message, refusals[code].message)
	}
	wantSecurityHeaders(t, answer.Result().Header)
	if answer.Result().Header.Get("X-Request-Id") == "" {
		t.Error("the refusal has no X-Request-Id")
	}
	if g.calls != 0 {
		t.Errorf("the handler ran %d times, want none", g.calls)
	}
}

// wantCalled checks that the last ask reached a handler.
func (g *guarded) wantCalled(t *testing.T, answer *httptest.ResponseRecorder) {
	t.Helper()
	if answer.Code != http.StatusOK || g.calls != 1 {
		t.Errorf("answer = %d %q after %d calls of the handler, want 200 after one", answer.Code, answer.Body, g.calls)
	}
}

// wantSecurityHeaders checks the headers of an answer on any path.
func wantSecurityHeaders(t *testing.T, header http.Header) {
	t.Helper()
	for name, want := range map[string]string{
		"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'; base-uri 'none'",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "no-referrer",
	} {
		if got := header.Values(name); !slices.Equal(got, []string{want}) {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	for name, values := range header {
		if strings.HasPrefix(name, "Access-Control-") {
			t.Errorf("%s = %q, want no CORS header", name, values)
		}
	}
}

// with returns a change that sets one header, once for each value.
func with(name string, values ...string) func(*http.Request) {
	return func(r *http.Request) { r.Header[http.CanonicalHeaderKey(name)] = values }
}

func withHost(host string) func(*http.Request) {
	return func(r *http.Request) { r.Host = host }
}

func TestHostCheck(t *testing.T) {
	g := newGuarded(t, Options{})
	refuse := func(t *testing.T, host string, requests ...string) {
		t.Helper()
		for _, request := range requests {
			t.Run(fmt.Sprintf("%s with %q", request, host), func(t *testing.T) {
				method, target, _ := strings.Cut(request, " ")
				g.wantRefusal(t, g.ask(method, target, withHost(host)), "HOST_NOT_ALLOWED")
			})
		}
	}

	t.Run("should_refuse_get_and_stream_when_host_header_is_not_allowed", func(t *testing.T) {
		for _, host := range []string{
			"evil.example:1234", "evil.example", "127.0.0.1:1234.evil.example", "localhost.evil.example:1234",
			"", ":1234", "127.0.0.1", "127.0.0.1:", "localhost", "[::1]", // no name or no port
			"LOCALHOST:1234", "localhost.:1234", "127.0.0.1.:1234", "127.0.0.1:01234", "127.0.0.1:1234/",
			" 127.0.0.1:1234", "127.0.0.1:1234 ", "user@127.0.0.1:1234", "http://127.0.0.1:1234",
			"127.0.0.2:1234", "127.1:1234", "0.0.0.0:1234", "[::]:1234", // other addresses and spellings
			"::1:1234", "[::1%25lo]:1234", "[::1%lo]:1234", "[0:0:0:0:0:0:0:1]:1234", "[::ffff:127.0.0.1]:1234",
		} {
			refuse(t, host, "GET /api/v1/meta", "GET /api/v1/stream")
		}
	})
	t.Run("should_refuse_every_method_and_path_when_host_header_is_not_allowed", func(t *testing.T) {
		refuse(t, "evil.example:1234", "HEAD /api/v1/meta", "POST /api/v1/repos", "PUT /api/v1/repos",
			"PATCH /api/v1/repos", "DELETE /api/v1/repos", "OPTIONS /api/v1/repos", "TRACE /api/v1/meta", "OPTIONS *",
			"GET /api/v1/none", "GET /api", "GET //api/v1/meta", "GET /", "POST /", "GET /assets/x.js")
	})
	t.Run("should_refuse_when_host_names_a_loopback_address_on_a_port_other_than_the_bound_one", func(t *testing.T) {
		for _, name := range []string{"127.0.0.1", "localhost", "[::1]"} {
			for _, port := range []string{"1235", "80", "12345", "234", "0"} {
				refuse(t, name+":"+port, "GET /api/v1/meta", "POST /api/v1/repos", "GET /")
			}
		}
	})
	t.Run("should_pass_when_host_is_a_loopback_name_with_the_bound_port", func(t *testing.T) {
		for _, host := range []string{"127.0.0.1:1234", "localhost:1234", "[::1]:1234"} {
			g.wantCalled(t, g.ask("GET", "/api/v1/meta", withHost(host)))
			g.wantCalled(t, g.ask("GET", "/api/v1/stream", withHost(host)))
			g.wantCalled(t, g.ask("POST", "/api/v1/repos", withHost(host)))
		}
	})
	t.Run("should_refuse_every_host_when_the_server_does_not_listen", func(t *testing.T) {
		silent := New(Options{Clock: clock.System(), ReportPanic: func(PanicReport) {}})
		for _, host := range []string{ownHost, "127.0.0.1:0", "127.0.0.1:", "127.0.0.1", ""} {
			answer := httptest.NewRecorder()
			r := newRequest("GET", "/api/v1/none", nil)
			r.Host = host
			silent.http.Handler.ServeHTTP(answer, r)
			wantError(t, answer, 403, "HOST_NOT_ALLOWED")
		}
	})
	t.Run("should_refuse_when_the_request_target_names_a_host", func(t *testing.T) {
		// net/http takes r.Host from such a target and drops the Host header.
		for _, request := range []string{
			"GET http://127.0.0.1:1234/api/v1/meta", "GET http://127.0.0.1:1234/", "POST http://localhost:1234/api/v1/repos",
			"GET http://user@127.0.0.1:1234/api/v1/meta", "GET https://127.0.0.1:1234/api/v1/meta", "CONNECT 127.0.0.1:1234",
		} {
			method, target, _ := strings.Cut(request, " ")
			answer := g.ask(method, target, func(r *http.Request) { r.Host = r.URL.Host })
			g.wantRefusal(t, answer, "HOST_NOT_ALLOWED")
		}
	})
}

func TestFetchMetadataCheck(t *testing.T) {
	g := newGuarded(t, Options{})
	// "same-origin" and "none" are the only good values. Other loopback ports are
	// the same site.
	foreign := []string{"cross-site", "same-site", "", "unknown", "Same-Origin", "same-origin ", "same-origin, none", "null"}

	t.Run("should_refuse_post_when_sec_fetch_site_is_cross_site", func(t *testing.T) {
		for _, method := range []string{"POST", "PUT", "PATCH", "DELETE"} {
			for _, site := range foreign {
				g.wantRefusal(t, g.ask(method, "/api/v1/repos", with("Sec-Fetch-Site", site)), "FORBIDDEN_ORIGIN")
			}
		}
	})
	t.Run("should_refuse_get_when_sec_fetch_site_is_cross_site_or_same_site", func(t *testing.T) {
		for _, request := range []string{"GET /api/v1/meta", "HEAD /api/v1/meta", "GET /api/v1/stream", "OPTIONS /api/v1/repos"} {
			method, target, _ := strings.Cut(request, " ")
			for _, site := range foreign {
				g.wantRefusal(t, g.ask(method, target, with("Sec-Fetch-Site", site)), "FORBIDDEN_ORIGIN")
				// The daemon's own origin does not make up for it.
				answer := g.ask(method, target, func(r *http.Request) {
					r.Header.Set("Sec-Fetch-Site", site)
					r.Header.Set("Origin", ownOrigin)
				})
				g.wantRefusal(t, answer, "FORBIDDEN_ORIGIN")
			}
		}
	})
	t.Run("should_pass_when_request_has_neither_sec_fetch_site_nor_origin", func(t *testing.T) {
		g.wantCalled(t, g.ask("GET", "/api/v1/meta", nil))
		g.wantCalled(t, g.ask("GET", "/api/v1/stream", nil))
		g.wantCalled(t, g.ask("POST", "/api/v1/repos", nil))
	})
	t.Run("should_pass_when_the_page_of_the_daemon_asks", func(t *testing.T) {
		for _, host := range []string{"127.0.0.1:1234", "localhost:1234", "[::1]:1234"} {
			for _, site := range []string{"same-origin", "none"} {
				for _, request := range []string{"GET /api/v1/meta", "POST /api/v1/repos"} {
					method, target, _ := strings.Cut(request, " ")
					g.wantCalled(t, g.ask(method, target, func(r *http.Request) {
						r.Host = host
						r.Header.Set("Sec-Fetch-Site", site)
						r.Header.Set("Origin", "http://"+host)
					}))
				}
			}
		}
	})
}

func TestOriginCheck(t *testing.T) {
	g := newGuarded(t, Options{})

	t.Run("should_refuse_when_origin_differs_from_host_or_is_null", func(t *testing.T) {
		for _, origin := range []string{
			"null", "", "http://evil.example", "http://evil.example:1234", "http://127.0.0.1:1235", "http://127.0.0.1",
			"http://127.0.0.1:80", "http://localhost:1234", "http://[::1]:1234", // the last two have another Host
			"https://" + ownHost, "ws://" + ownHost, "HTTP://" + ownHost, "http:" + ownHost, "//" + ownHost, ownHost,
			ownOrigin + "/", ownOrigin + "/api", ownOrigin + "?", "http://user@" + ownHost, ownOrigin + ".evil.example",
			ownOrigin + " ", ownOrigin + ", http://evil.example", ownOrigin + " http://evil.example",
		} {
			for _, request := range []string{"GET /api/v1/meta", "POST /api/v1/repos"} {
				t.Run(fmt.Sprintf("%s from %q", request, origin), func(t *testing.T) {
					method, target, _ := strings.Cut(request, " ")
					g.wantRefusal(t, g.ask(method, target, with("Origin", origin)), "FORBIDDEN_ORIGIN")
					// A good Sec-Fetch-Site does not make up for it.
					answer := g.ask(method, target, func(r *http.Request) {
						r.Header.Set("Origin", origin)
						r.Header.Set("Sec-Fetch-Site", "same-origin")
					})
					g.wantRefusal(t, answer, "FORBIDDEN_ORIGIN")
				})
			}
		}
	})
	t.Run("should_refuse_every_method_when_origin_is_foreign", func(t *testing.T) {
		for _, request := range []string{"HEAD /api/v1/meta", "GET /api/v1/stream", "PUT /api/v1/repos",
			"PATCH /api/v1/repos", "DELETE /api/v1/repos", "OPTIONS /api/v1/repos", "TRACE /api/v1/meta",
			"PROPFIND /api/v1/repos", "MADE-UP /api/v1/repos"} {
			method, target, _ := strings.Cut(request, " ")
			for _, origin := range []string{"null", "http://evil.example"} {
				g.wantRefusal(t, g.ask(method, target, with("Origin", origin)), "FORBIDDEN_ORIGIN")
			}
		}
	})
	t.Run("should_refuse_when_a_checked_header_is_sent_twice", func(t *testing.T) {
		for _, tt := range []struct {
			name   string
			values []string
			code   domain.ErrorCode
		}{
			{"Sec-Fetch-Site", []string{"same-origin", "cross-site"}, "FORBIDDEN_ORIGIN"},
			{"Sec-Fetch-Site", []string{"cross-site", "same-origin"}, "FORBIDDEN_ORIGIN"},
			{"Sec-Fetch-Site", []string{"same-origin", "same-origin"}, "FORBIDDEN_ORIGIN"},
			{"Origin", []string{ownOrigin, "http://evil.example"}, "FORBIDDEN_ORIGIN"},
			{"Origin", []string{"http://evil.example", ownOrigin}, "FORBIDDEN_ORIGIN"},
			{"Origin", []string{ownOrigin, ownOrigin}, "FORBIDDEN_ORIGIN"},
			{"Content-Type", []string{"application/json", "text/plain"}, "UNSUPPORTED_MEDIA_TYPE"},
			{"Content-Type", []string{"text/plain", "application/json"}, "UNSUPPORTED_MEDIA_TYPE"},
			{"Content-Type", []string{"application/json", "application/json"}, "UNSUPPORTED_MEDIA_TYPE"},
		} {
			t.Run(fmt.Sprintf("%s %q", tt.name, tt.values), func(t *testing.T) {
				g.wantRefusal(t, g.ask("POST", "/api/v1/repos", with(tt.name, tt.values...)), tt.code)
			})
		}
	})
}

func TestOriginCheckAndPaths(t *testing.T) {
	g := newGuarded(t, Options{})
	foreign := with("Origin", "http://evil.example")

	t.Run("should_refuse_foreign_origin_when_api_path_is_unknown", func(t *testing.T) {
		for _, method := range []string{"GET", "POST", "OPTIONS"} {
			wantError(t, g.ask(method, "/api/v1/none", nil), http.StatusNotFound, "NOT_FOUND")
			g.wantRefusal(t, g.ask(method, "/api/v1/none", foreign), "FORBIDDEN_ORIGIN")
		}
	})
	t.Run("should_refuse_a_foreign_origin_when_any_spelling_of_the_path_is_under_api", func(t *testing.T) {
		for _, target := range []string{
			"/api", "/api/", "/api//", "/api/v1/meta", "/api/v1/meta?x=1", "/api/v1/meta/", "/api/v1//meta",
			"//api/v1/meta", "///api", "/./api/v1/meta", "/x/../api/v1/meta", "/x/%2e%2e/api/v1/meta", "/../api/v1/meta",
			"/api/../x", "/api/..", "/api/v1/%2e%2e/v1/meta", "/api%2Fv1/meta", "/api%2fv1/meta", "/%2Fapi/v1/meta",
			"/%61pi/v1/meta", "/%61%70%69/v1/meta", "http:/api/v1/meta", "http:///api/v1/meta",
			"/x%2Fy/../api/v1/meta", "//api/%2e%2e", // under /api only when they are cleaned before they are decoded
		} {
			t.Run(target, func(t *testing.T) {
				g.wantRefusal(t, g.ask("GET", target, foreign), "FORBIDDEN_ORIGIN")
				g.wantRefusal(t, g.ask("GET", target, with("Sec-Fetch-Site", "cross-site")), "FORBIDDEN_ORIGIN")
				if target[0] == '/' { // the router does not clean the path of a CONNECT
					g.wantRefusal(t, g.ask("CONNECT", target, foreign), "FORBIDDEN_ORIGIN")
				}
			})
		}
	})
	t.Run("should_count_a_path_as_one_under_api_when_the_router_does", func(t *testing.T) {
		router := newRouter([]route{{method: "GET", path: "/api/v1/meta", handler: say("meta")}})
		// The router speaks for /api when it runs the row, answers in JSON, or
		// redirects to a path under /api.
		speaksForAPI := func(r *http.Request) bool {
			answer := httptest.NewRecorder()
			router.ServeHTTP(answer, r)
			to, err := url.Parse(answer.Header().Get("Location"))
			if err != nil {
				t.Fatalf("%s %s: Location: %v", r.Method, r.RequestURI, err)
			}
			return answer.Code == http.StatusOK || answer.Header().Get("Content-Type") == "application/json" ||
				to.Path == "/api" || strings.HasPrefix(to.Path, "/api/")
		}
		// Every path of one to three of the segments, with each start and each end.
		segments := []string{"api", "%61pi", "x", "x%2Fy", "..", "%2e%2e", ".", "v1"}
		var paths []string
		starts := []string{"/", "//"}
		for range 3 {
			var longer []string
			for _, start := range starts {
				for _, segment := range segments {
					longer = append(longer, start+segment+"/")
					paths = append(paths, start+segment, start+segment+"/", start+segment+"/v1/meta")
				}
			}
			starts = longer
		}
		spoke := 0
		for _, target := range paths {
			for _, method := range []string{"GET", "CONNECT"} { // the router does not clean the path of a CONNECT
				r := newRequest(method, target, nil)
				if !speaksForAPI(r) {
					continue
				}
				spoke++
				if !underAPI(r) {
					t.Errorf("%s %s: the router takes it for a path under /api, and the check does not", method, target)
				}
			}
		}
		if len(paths) != 3504 || spoke < 1000 {
			t.Errorf("the router spoke for /api in %d requests with %d paths, want at least 1000 with 3504", spoke, len(paths))
		}
	})
	t.Run("should_count_a_path_as_one_under_api_when_it_cannot_be_decoded", func(t *testing.T) {
		// No request that net/http accepts has such a path.
		if !spellsAPI("/x", "/%zz") {
			t.Error("a path that cannot be decoded is outside /api, want it under /api")
		}
	})
	t.Run("should_leave_the_origin_alone_when_the_path_is_outside_api", func(t *testing.T) {
		for _, target := range []string{
			"/", "/index.html", "/assets/x.js", "/apis", "/apiv1/meta", "/x/api/v1/meta", // paths of the page
			"/API/v1/meta", "/Api/v1/meta", "/api;x/v1/meta", "/api%00/v1/meta", "/api%252Fv1/meta", "/api%5Cv1/meta", "/api.",
			"http:api/v1/meta", // no slash, so net/http gives it an empty path
			`/x%2Fy/../api/"`,  // net/http encodes it anew because of the quote, and the router gets /x/y/../api/%22
		} {
			for _, change := range []func(*http.Request){foreign, with("Sec-Fetch-Site", "cross-site")} {
				answer := g.ask("GET", target, change)
				// No row can match such a path. The router answers it, not the check.
				if g.calls != 0 || answer.Code != http.StatusNotFound && answer.Code != http.StatusTemporaryRedirect {
					t.Errorf("%s: %d after %d calls of a handler, want 404 or 307 of the router", target, answer.Code, g.calls)
				}
			}
		}
	})
}

func TestContentTypeCheck(t *testing.T) {
	g := newGuarded(t, Options{})
	writes := []string{"POST", "PUT", "PATCH", "DELETE"}

	t.Run("should_return_415_when_mutating_request_is_text_plain", func(t *testing.T) {
		absent := func(r *http.Request) { r.Header.Del("Content-Type") }
		for _, method := range writes {
			g.wantRefusal(t, g.ask(method, "/api/v1/repos", absent), "UNSUPPORTED_MEDIA_TYPE")
			g.wantRefusal(t, g.ask(method, "/", with("Content-Type", "text/plain")), "UNSUPPORTED_MEDIA_TYPE")
			for _, value := range []string{
				"text/plain", "text/plain;charset=UTF-8", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x",
				"", ";", "json", "application", "application/", "*/*", "application/*", "text/json", "application/jsonp",
				"application/problem+json", "application/json/x", "application/json, text/plain", "application/json text/plain",
				"text/plain, application/json", "text/plain; application/json", "application/json; charset", "application/json; =",
				"application/json; charset=utf-16", "application/json; charset=", `application/json; charset=""`,
				"application/json; charset=iso-8859-1", "application/json; charset=utf8",
				"application/json; charset=utf-8; charset=utf-16", "application/json; charset=utf-16; charset=utf-8",
				"application/json; charset*=utf-16''utf-16", "application/json; charset*0*=utf-16''utf-16",
				"appl\u0130cation/json", "\u00a0application/json", "application/json\u0085", "application/json; version=\xff",
			} {
				t.Run(fmt.Sprintf("%s %q", method, value), func(t *testing.T) {
					g.wantRefusal(t, g.ask(method, "/api/v1/repos", with("Content-Type", value)), "UNSUPPORTED_MEDIA_TYPE")
				})
			}
		}
	})
	t.Run("should_accept_json_media_type_with_a_charset_parameter_when_request_is_mutating", func(t *testing.T) {
		for _, method := range writes {
			for _, value := range []string{
				"application/json", "application/json; charset=utf-8", "application/json;charset=UTF-8",
				`Application/JSON; Charset="Utf-8"`, "application/json; version=1", "application/json;",
			} {
				t.Run(fmt.Sprintf("%s %q", method, value), func(t *testing.T) {
					g.wantCalled(t, g.ask(method, "/api/v1/repos", with("Content-Type", value)))
				})
			}
		}
	})
	t.Run("should_not_ask_for_a_content_type_when_the_method_does_not_write", func(t *testing.T) {
		g.wantCalled(t, g.ask("GET", "/api/v1/meta", nil))
		g.wantCalled(t, g.ask("GET", "/api/v1/meta", with("Content-Type", "text/plain")))
		g.wantCalled(t, g.ask("HEAD", "/api/v1/meta", nil))
		wantError(t, g.ask("OPTIONS", "/api/v1/meta", nil), 405, "METHOD_NOT_ALLOWED")
	})
}

func TestCheckOrder(t *testing.T) {
	t.Run("should_answer_with_the_first_refusal_when_a_request_breaks_several_rules", func(t *testing.T) {
		g := newGuarded(t, Options{})
		badType := with("Content-Type", "text/plain")
		badOrigin := func(r *http.Request) { badType(r); with("Origin", "null")(r) }
		badSite := func(r *http.Request) { badType(r); with("Sec-Fetch-Site", "cross-site")(r) }
		badHost := func(r *http.Request) { badOrigin(r); badSite(r); r.Host = "evil.example" }
		wantFirst := func(t *testing.T) {
			t.Helper()
			// 404, 405 and the row, which would answer 413 to a body of any length.
			for _, target := range []string{"/api/v1/none", "/api/v1/meta", "/api/v1/repos"} {
				tooLong := func(change func(*http.Request)) func(*http.Request) {
					return func(r *http.Request) {
						change(r)
						r.Body, r.ContentLength = io.NopCloser(strings.NewReader("a")), 1
					}
				}
				g.wantRefusal(t, g.ask("POST", target, tooLong(badHost)), "HOST_NOT_ALLOWED")
				g.wantRefusal(t, g.ask("POST", target, tooLong(badOrigin)), "FORBIDDEN_ORIGIN")
				g.wantRefusal(t, g.ask("POST", target, tooLong(badSite)), "FORBIDDEN_ORIGIN")
				g.wantRefusal(t, g.ask("POST", target, tooLong(badType)), "UNSUPPORTED_MEDIA_TYPE")
			}
		}
		wantFirst(t)
		if err := g.Shutdown(t.Context()); err != nil {
			t.Fatalf("shut down: %v", err)
		}
		wantError(t, g.ask("POST", "/api/v1/repos", nil), 503, "SHUTTING_DOWN")
		wantFirst(t)
	})
}

func TestRefusalDeadline(t *testing.T) {
	t.Run("should_have_the_default_write_deadline_when_a_request_is_refused", func(t *testing.T) {
		manual := clock.NewManual(time.Date(2026, 12, 27, 9, 0, 0, 0, time.UTC))
		s := testServer(t, Options{Clock: manual})
		r := newRequest("GET", "/api/v1/meta", nil)
		r.Host = "evil.example"
		answer := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
		s.http.Handler.ServeHTTP(answer, r)
		// Without one, a client that does not read its refusal keeps the connection.
		if want := []time.Time{manual.Now().Add(90 * time.Second)}; !slices.Equal(answer.deadlines, want) {
			t.Errorf("deadlines = %v, want %v", answer.deadlines, want)
		}
		wantError(t, answer.ResponseRecorder, 403, "HOST_NOT_ALLOWED")
	})
}

// everyAnswer returns one answer of each kind that the server gives, by name.
// Those of a path outside /api have a name that starts with "page".
func everyAnswer(t *testing.T) map[string]*httptest.ResponseRecorder {
	t.Helper()
	send := func(s *Server, method, target string, body io.Reader, change func(*http.Request)) *httptest.ResponseRecorder {
		r := newRequest(method, target, body)
		if change != nil {
			change(r)
		}
		answer := httptest.NewRecorder()
		s.http.Handler.ServeHTTP(answer, r)
		return answer
	}
	quiet := Options{ReportPanic: func(PanicReport) {}}
	s := testServer(t, quiet,
		route{method: "GET", path: "/api/v1/meta", handler: say("meta")},
		route{method: "POST", path: "/api/v1/repos", handler: say("registered")},
		route{method: "GET", path: "/api/v1/panic", handler: func(http.ResponseWriter, *http.Request) { panic("x") }},
	)
	broken := testServer(t, Options{Clock: brokenClock{}, ReportPanic: quiet.ReportPanic})
	stopped := testServer(t, quiet)
	if err := stopped.Shutdown(t.Context()); err != nil {
		t.Fatalf("shut down: %v", err)
	}
	return map[string]*httptest.ResponseRecorder{
		"200":                        send(s, "GET", "/api/v1/meta", nil, nil),
		"200 to HEAD":                send(s, "HEAD", "/api/v1/meta", nil, nil),
		"404":                        send(s, "GET", "/api/v1/none", nil, nil),
		"404 for an unclean path":    send(s, "GET", "/api//", nil, nil),
		"307 to a path under /api":   send(s, "GET", "//api/v1/meta", nil, nil),
		"405":                        send(s, "POST", "/api/v1/meta", nil, nil),
		"405 to a preflight":         send(s, "OPTIONS", "/api/v1/repos", nil, with("Origin", ownOrigin)),
		"413":                        send(s, "POST", "/api/v1/repos", strings.NewReader("a"), nil),
		"403 for the Host":           send(s, "GET", "/api/v1/meta", nil, withHost("evil.example")),
		"403 for the origin":         send(s, "GET", "/api/v1/meta", nil, with("Origin", "null")),
		"403 to a foreign preflight": send(s, "OPTIONS", "/api/v1/repos", nil, with("Origin", "http://evil.example")),
		"415":                        send(s, "POST", "/api/v1/repos", nil, with("Content-Type", "text/plain")),
		"500":                        send(s, "GET", "/api/v1/panic", nil, nil),
		"500 of the middleware":      send(broken, "GET", "/api/v1/meta", nil, nil),
		"503":                        send(stopped, "GET", "/api/v1/meta", nil, nil),
		"page, 404":                  send(s, "GET", "/", nil, with("Origin", "http://evil.example")),
		"page, 307":                  send(s, "GET", "/a//b", nil, nil),
		"page, 400":                  send(s, "OPTIONS", "*", nil, nil),
	}
}

func TestResponseHeaders(t *testing.T) {
	t.Run("should_send_csp_nosniff_and_referrer_headers_when_any_route_responds", func(t *testing.T) {
		for name, answer := range everyAnswer(t) {
			t.Run(name, func(t *testing.T) {
				_, status, isPage := strings.Cut(name, ", ")
				if !isPage {
					status = name[:3]
				}
				if got := fmt.Sprint(answer.Code); got != status {
					t.Errorf("status = %s, want %s", got, status)
				}
				wantSecurityHeaders(t, answer.Result().Header)
			})
		}
	})
	t.Run("should_send_no_store_when_an_api_route_responds", func(t *testing.T) {
		for name, answer := range everyAnswer(t) {
			want := []string{"no-store"}
			if strings.HasPrefix(name, "page") {
				want = nil
			}
			if got := answer.Result().Header.Values("Cache-Control"); !slices.Equal(got, want) {
				t.Errorf("%s: Cache-Control = %q, want %q", name, got, want)
			}
		}
	})
	t.Run("should_send_no_store_when_a_request_outside_api_is_refused", func(t *testing.T) {
		g := newGuarded(t, Options{})
		// wantRefusal checks the header, as wantJSON does for every error answer.
		g.wantRefusal(t, g.ask("GET", "/", withHost("evil.example")), "HOST_NOT_ALLOWED")
	})
	t.Run("should_never_send_cors_headers_when_origin_is_present", func(t *testing.T) {
		for _, options := range []Options{{}, {DevOrigin: "http://127.0.0.1:5173"}} {
			g := newGuarded(t, options)
			for _, origin := range []string{ownOrigin, "http://127.0.0.1:5173", "http://evil.example", "null"} {
				for _, request := range []string{"OPTIONS /api/v1/repos", "GET /api/v1/meta", "POST /api/v1/repos", "OPTIONS /", "GET /"} {
					method, target, _ := strings.Cut(request, " ")
					answer := g.ask(method, target, func(r *http.Request) {
						r.Header.Set("Origin", origin)
						r.Header.Set("Access-Control-Request-Method", "POST")
						r.Header.Set("Access-Control-Request-Headers", "content-type")
						r.Header.Set("Access-Control-Request-Private-Network", "true")
					})
					wantSecurityHeaders(t, answer.Result().Header)
					if method == "OPTIONS" && answer.Code < 400 {
						t.Errorf("preflight for %s from %s = %d, want it to fail", target, origin, answer.Code)
					}
				}
			}
		}
	})
}

// headersOnly is an answer that ends its request as soon as the headers are
// written, so that a stream cannot hold the test.
type headersOnly struct {
	header http.Header
	status int
	end    context.CancelFunc
}

func (a *headersOnly) Header() http.Header { return a.header }

func (a *headersOnly) WriteHeader(status int) {
	if a.status == 0 && status >= http.StatusOK {
		a.header, a.status = a.header.Clone(), status
		a.end()
	}
}

func (a *headersOnly) Write(p []byte) (int, error) {
	a.WriteHeader(http.StatusOK)
	return len(p), nil
}

func (a *headersOnly) Flush() { a.WriteHeader(http.StatusOK) }

func (a *headersOnly) SetWriteDeadline(time.Time) error { return nil }

func askHeaders(t *testing.T, s *Server, r *http.Request) *headersOnly {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), patience)
	defer cancel()
	answer := &headersOnly{header: http.Header{}, end: cancel}
	s.http.Handler.ServeHTTP(answer, r.WithContext(ctx))
	if ctx.Err() == context.DeadlineExceeded {
		t.Errorf("%s %s: no headers after %v", r.Method, r.URL, patience)
	}
	answer.WriteHeader(http.StatusOK) // as net/http does for a handler that wrote nothing
	return answer
}

func TestRealTable(t *testing.T) {
	t.Run("should_guard_every_row_when_the_real_table_is_walked", func(t *testing.T) {
		stream := route{method: "GET", path: "/api/v1/stream-of-this-test", handler: func(w http.ResponseWriter, r *http.Request) {
			http.NewResponseController(w).Flush()
			<-r.Context().Done()
		}}
		s := testServer(t, Options{ReportPanic: func(PanicReport) {}}, append(routes(), stream)...)
		noRow := route{method: "GET", path: "/api/v1/no-row-of-any-table"}
		wildcard := regexp.MustCompile(`\{[^}]*\}`)
		for _, row := range append(routes(), stream, noRow) {
			t.Run(row.pattern(), func(t *testing.T) {
				target := wildcard.ReplaceAllString(row.path, "x")
				wantSecurityHeaders(t, askHeaders(t, s, newRequest(row.method, target, nil)).header)

				for name, change := range map[string]struct {
					status int
					apply  func(*http.Request)
				}{
					"Host":           {403, withHost("evil.example")},
					"Origin":         {403, with("Origin", "http://evil.example")},
					"Sec-Fetch-Site": {403, with("Sec-Fetch-Site", "same-site")},
					"Content-Type":   {415, with("Content-Type", "text/plain")},
				} {
					if name == "Content-Type" && row.method == "GET" {
						continue
					}
					r := newRequest(row.method, target, nil)
					change.apply(r)
					answer := askHeaders(t, s, r)
					if answer.status != change.status {
						t.Errorf("a bad %s: status = %d, want %d", name, answer.status, change.status)
					}
					wantSecurityHeaders(t, answer.header)
				}
			})
		}
	})
}

func TestDevOrigin(t *testing.T) {
	const vite = "http://127.0.0.1:5173"

	t.Run("should_trust_vite_origin_only_when_dev_flag_is_set", func(t *testing.T) {
		off, on := newGuarded(t, Options{}), newGuarded(t, Options{DevOrigin: vite})
		for _, request := range []string{"GET /api/v1/meta", "GET /api/v1/stream", "POST /api/v1/repos"} {
			method, target, _ := strings.Cut(request, " ")
			off.wantRefusal(t, off.ask(method, target, with("Origin", vite)), "FORBIDDEN_ORIGIN")
			on.wantCalled(t, on.ask(method, target, with("Origin", vite)))
			on.wantCalled(t, on.ask(method, target, with("Origin", ownOrigin)))
			on.wantCalled(t, on.ask(method, target, nil))
			for _, second := range []string{
				"http://127.0.0.1:5174", "http://localhost:5173", "https://127.0.0.1:5173", "http://127.0.0.1:5173/",
				"http://evil.example", "null", "",
			} {
				on.wantRefusal(t, on.ask(method, target, with("Origin", second)), "FORBIDDEN_ORIGIN")
			}
		}
	})
	t.Run("should_keep_every_other_check_when_dev_flag_is_set", func(t *testing.T) {
		on := newGuarded(t, Options{DevOrigin: vite})
		fromVite := func(change func(*http.Request)) func(*http.Request) {
			return func(r *http.Request) { r.Header.Set("Origin", vite); change(r) }
		}
		on.wantRefusal(t, on.ask("GET", "/api/v1/meta", fromVite(withHost("127.0.0.1:5173"))), "HOST_NOT_ALLOWED")
		for _, site := range []string{"same-site", "cross-site"} {
			on.wantRefusal(t, on.ask("GET", "/api/v1/meta", fromVite(with("Sec-Fetch-Site", site))), "FORBIDDEN_ORIGIN")
		}
		on.wantRefusal(t, on.ask("GET", "/api/v1/meta", with("Origin", vite, vite)), "FORBIDDEN_ORIGIN")
		on.wantRefusal(t, on.ask("POST", "/api/v1/repos", fromVite(with("Content-Type", "text/plain"))), "UNSUPPORTED_MEDIA_TYPE")
	})
	t.Run("should_panic_when_the_dev_origin_is_no_loopback_http_origin", func(t *testing.T) {
		panics := func(origin string) (value any) {
			defer func() { value = recover() }()
			New(Options{Clock: clock.System(), ReportPanic: func(PanicReport) {}, DevOrigin: origin})
			return nil
		}
		for _, origin := range []string{
			"*", "null", "http://", "http://*", "http://*:5173", "http://127.0.0.1:*", "127.0.0.1:5173", "//127.0.0.1:5173",
			"https://127.0.0.1:5173", "HTTP://127.0.0.1:5173", "http://evil.example:5173", "http://0.0.0.0:5173",
			"http://127.0.0.2:5173", "http://192.168.1.2:5173", "http://127.0.0.1.evil.example:5173", "http://LOCALHOST:5173",
			"http://localhost.:5173", "http://::1:5173", "http://[::1%25lo]:5173", "http://127.0.0.1:5173/",
			"http://127.0.0.1:5173/x", "http://user@127.0.0.1:5173", "http://127.0.0.1:5173, http://evil.example",
			"http://127.0.0.1:5173 ", " http://127.0.0.1:5173", "http://127.0.0.1", "http://127.0.0.1:", "http://127.0.0.1:0",
			"http://127.0.0.1:65536", "http://127.0.0.1:05173", "http://127.0.0.1:+5173", "http://127.0.0.1:-1", "http://127.0.0.1:http",
		} {
			if panics(origin) == nil {
				t.Errorf("New took the development origin %q, want a panic", origin)
			}
		}
		for _, origin := range []string{"", vite, "http://localhost:5173", "http://[::1]:5173", "http://127.0.0.1:1", "http://127.0.0.1:65535"} {
			if value := panics(origin); value != nil {
				t.Errorf("New(%q) panicked: %v", origin, value)
			}
		}
	})
}
