//go:build integration

package api

import (
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// The requests of this file are written to the socket as text, because Go's
// client corrects or refuses most of them.

// wire is a running server whose handlers count their calls.
type wire struct {
	address string
	port    string
	calls   atomic.Int32
}

func startWire(t *testing.T) *wire {
	t.Helper()
	w := &wire{}
	count := func(answer http.ResponseWriter, _ *http.Request) {
		w.calls.Add(1)
		io.WriteString(answer, "called")
	}
	w.address = start(t, testServer(t, Options{},
		route{method: "GET", path: "/api/v1/meta", handler: count},
		route{method: "POST", path: "/api/v1/repos", bodyLimit: 1 << 10, handler: count}))
	_, port, err := net.SplitHostPort(w.address)
	if err != nil {
		t.Fatalf("address: %v", err)
	}
	w.port = port
	return w
}

// exchange sends the text of a request, with the address of the server for OWN
// and its port for PORT, and reads one answer.
func (w *wire) exchange(t *testing.T, conn *connection, request string) (*http.Response, string) {
	t.Helper()
	w.calls.Store(0)
	if err := conn.send(strings.ReplaceAll(request, "PORT", w.port)); err != nil {
		t.Fatalf("send: %v", err)
	}
	method, _, _ := strings.Cut(request, " ")
	answer, err := http.ReadResponse(conn.reader, &http.Request{Method: method})
	if err != nil {
		t.Fatalf("no answer: %v", err)
	}
	defer answer.Body.Close()
	body, err := io.ReadAll(answer.Body)
	if err != nil {
		t.Fatalf("read the answer: %v", err)
	}
	return answer, string(body)
}

// wantWireRefusal checks a refusal of the middleware. Its id shows that the
// request passed net/http and got as far as the middleware.
func (w *wire) wantWireRefusal(t *testing.T, answer *http.Response, body string, code domain.ErrorCode) {
	t.Helper()
	if answer.StatusCode != refusals[code].status {
		t.Errorf("status = %d %q, want %d", answer.StatusCode, body, refusals[code].status)
	}
	if got := envelopeCode(t, body); got != code {
		t.Errorf("code = %q, want %q", got, code)
	}
	wantSecurityHeaders(t, answer.Header)
	if answer.Header.Get("X-Request-Id") == "" {
		t.Error("the refusal has no X-Request-Id")
	}
	if calls := w.calls.Load(); calls != 0 {
		t.Errorf("the handler ran %d times, want none", calls)
	}
}

func TestHostOnAConnection(t *testing.T) {
	const meta = "GET /api/v1/meta "

	t.Run("should_answer_by_the_host_of_the_wire_when_a_raw_request_arrives", func(t *testing.T) {
		for _, tt := range []struct {
			name, request string
			status        int
			code          domain.ErrorCode // empty when the answer is no refusal of the middleware
		}{
			{"127.0.0.1", meta + "HTTP/1.1\r\nHost: 127.0.0.1:PORT\r\n\r\n", 200, ""},
			{"localhost", meta + "HTTP/1.1\r\nHost: localhost:PORT\r\n\r\n", 200, ""},
			{"[::1]", meta + "HTTP/1.1\r\nHost: [::1]:PORT\r\n\r\n", 200, ""},
			{"HTTP/1.0 with a Host", meta + "HTTP/1.0\r\nHost: OWN\r\n\r\n", 200, ""},
			{"another name", meta + "HTTP/1.1\r\nHost: evil.example:PORT\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"another port", meta + "HTTP/1.1\r\nHost: 127.0.0.1:1\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"no port", meta + "HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"capitals", meta + "HTTP/1.1\r\nHost: LOCALHOST:PORT\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"trailing dot", meta + "HTTP/1.1\r\nHost: localhost.:PORT\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"IPv6 without brackets", meta + "HTTP/1.1\r\nHost: ::1:PORT\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"IPv6 with a zone", meta + "HTTP/1.1\r\nHost: [::1%25lo]:PORT\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"empty", meta + "HTTP/1.1\r\nHost:\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"HTTP/1.0 without a Host", meta + "HTTP/1.0\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"rebound name with its own origin", meta + "HTTP/1.1\r\nHost: evil.example:PORT\r\n" +
				"Origin: http://evil.example:PORT\r\nSec-Fetch-Site: same-origin\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"page", "GET / HTTP/1.1\r\nHost: evil.example\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"target with the own host, foreign Host", "GET http://OWN/api/v1/meta HTTP/1.1\r\nHost: evil.example\r\n\r\n",
				403, "HOST_NOT_ALLOWED"},
			{"target with a foreign host, own Host", "GET http://evil.example/api/v1/meta HTTP/1.1\r\nHost: OWN\r\n\r\n",
				403, "HOST_NOT_ALLOWED"},
			{"CONNECT to the own address", "CONNECT OWN HTTP/1.1\r\nHost: OWN\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"CONNECT without a Host", "CONNECT /api/v1/meta HTTP/1.1\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			{"HTTP/2 preface", "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n", 403, "HOST_NOT_ALLOWED"},
			// net/http refuses these itself.
			{"no Host", meta + "HTTP/1.1\r\n\r\n", 400, ""},
			{"two Hosts", meta + "HTTP/1.1\r\nHost: OWN\r\nHost: evil.example\r\n\r\n", 400, ""},
			{"the same Host twice", meta + "HTTP/1.0\r\nHost: OWN\r\nHost: OWN\r\n\r\n", 400, ""},
			{"list of Hosts", meta + "HTTP/1.1\r\nHost: OWN, evil.example\r\n\r\n", 400, ""},
			{"Host with a user", meta + "HTTP/1.1\r\nHost: user@OWN\r\n\r\n", 400, ""},
		} {
			t.Run(tt.name, func(t *testing.T) {
				server := startWire(t)
				answer, body := server.exchange(t, dial(t, server.address), tt.request)
				if tt.code != "" {
					server.wantWireRefusal(t, answer, body, tt.code)
					return
				}
				// net/http gives no id, so a 400 without one never reached a check.
				hasID := answer.Header.Get("X-Request-Id") != ""
				if called := server.calls.Load() == 1; answer.StatusCode != tt.status || called != hasID || called != (tt.status == 200) {
					t.Errorf("answer = %d %q, request id %v, handler called %v, want %d", answer.StatusCode, body, hasID, called, tt.status)
				}
			})
		}
	})
	t.Run("should_refuse_head_without_a_body_when_host_is_not_allowed", func(t *testing.T) {
		server := startWire(t)
		answer, body := server.exchange(t, dial(t, server.address), "HEAD /api/v1/meta HTTP/1.1\r\nHost: evil.example\r\n\r\n")
		if answer.StatusCode != http.StatusForbidden || body != "" || server.calls.Load() != 0 {
			t.Errorf("answer = %d %q, want 403 without a body", answer.StatusCode, body)
		}
		wantSecurityHeaders(t, answer.Header)
	})
	t.Run("should_refuse_options_star_when_host_is_not_allowed", func(t *testing.T) {
		server := startWire(t)
		answer, body := server.exchange(t, dial(t, server.address), "OPTIONS * HTTP/1.1\r\nHost: evil.example\r\n\r\n")
		server.wantWireRefusal(t, answer, body, "HOST_NOT_ALLOWED")

		// With an allowed Host the router answers, and the headers are there too.
		answer, body = server.exchange(t, dial(t, server.address), "OPTIONS * HTTP/1.1\r\nHost: OWN\r\n\r\n")
		if answer.StatusCode != http.StatusBadRequest || body != "" {
			t.Errorf("answer to the own Host = %d %q, want 400 without a body", answer.StatusCode, body)
		}
		wantSecurityHeaders(t, answer.Header)
	})
}

func TestHeadersOnAConnection(t *testing.T) {
	const post = "POST /api/v1/repos HTTP/1.1\r\nHost: OWN\r\nContent-Length: 0\r\n"
	const isJSON = "Content-Type: application/json\r\n"

	t.Run("should_refuse_a_header_that_is_sent_twice_or_empty_when_it_arrives_on_a_connection", func(t *testing.T) {
		for _, tt := range []struct {
			name, headers string
			code          domain.ErrorCode // empty when the request has to pass
		}{
			{"one of each", isJSON + "Origin: http://OWN\r\nSec-Fetch-Site: same-origin\r\n", ""},
			{"names in lower case", "content-type: application/json\r\norigin: http://OWN\r\nsec-fetch-site: same-origin\r\n", ""},
			{"foreign origin in lower case", isJSON + "origin: http://evil.example\r\n", "FORBIDDEN_ORIGIN"},
			{"empty origin", isJSON + "Origin:\r\n", "FORBIDDEN_ORIGIN"},
			{"empty site", isJSON + "Sec-Fetch-Site:\r\n", "FORBIDDEN_ORIGIN"},
			{"empty type", "Content-Type:\r\n", "UNSUPPORTED_MEDIA_TYPE"},
			{"two origins, the good one first", isJSON + "Origin: http://OWN\r\nOrigin: null\r\n", "FORBIDDEN_ORIGIN"},
			{"two origins, the good one last", isJSON + "origin: null\r\nOrigin: http://OWN\r\n", "FORBIDDEN_ORIGIN"},
			{"the same origin twice", isJSON + "Origin: http://OWN\r\nOrigin: http://OWN\r\n", "FORBIDDEN_ORIGIN"},
			{"two sites", isJSON + "Sec-Fetch-Site: none\r\nSec-Fetch-Site: cross-site\r\n", "FORBIDDEN_ORIGIN"},
			{"the same site twice", isJSON + "Sec-Fetch-Site: none\r\nSec-Fetch-Site: none\r\n", "FORBIDDEN_ORIGIN"},
			{"two types", isJSON + "Content-Type: text/plain\r\n", "UNSUPPORTED_MEDIA_TYPE"},
			{"the same type twice", isJSON + isJSON, "UNSUPPORTED_MEDIA_TYPE"},
		} {
			t.Run(tt.name, func(t *testing.T) {
				server := startWire(t)
				answer, body := server.exchange(t, dial(t, server.address), post+tt.headers+"\r\n")
				if tt.code != "" {
					server.wantWireRefusal(t, answer, body, tt.code)
				} else if answer.StatusCode != http.StatusOK || server.calls.Load() != 1 {
					t.Errorf("answer = %d %q, want the one of the handler", answer.StatusCode, body)
				}
			})
		}
	})
	t.Run("should_refuse_a_foreign_origin_when_the_path_of_the_wire_is_unclean", func(t *testing.T) {
		for _, target := range []string{
			"//api/v1/meta", "/x/../api/v1/meta", "/api%2Fv1/meta", "/%61pi/v1/meta", "/api/../api/v1/meta", "http:/api/v1/meta",
			"/x%2Fy/../api/v1/meta", "//api/%2e%2e",
		} {
			server := startWire(t)
			answer, body := server.exchange(t, dial(t, server.address),
				"GET "+target+" HTTP/1.1\r\nHost: OWN\r\nOrigin: http://evil.example\r\n\r\n")
			server.wantWireRefusal(t, answer, body, "FORBIDDEN_ORIGIN")
		}
	})
}

func TestRefusalAndTheConnection(t *testing.T) {
	// Each head breaks one rule.
	heads := map[domain.ErrorCode]string{
		"HOST_NOT_ALLOWED":       "POST /api/v1/repos HTTP/1.1\r\nHost: evil.example\r\nContent-Type: application/json\r\n",
		"FORBIDDEN_ORIGIN":       postHead + "Origin: null\r\n",
		"UNSUPPORTED_MEDIA_TYPE": "POST /api/v1/repos HTTP/1.1\r\nHost: OWN\r\nContent-Type: text/plain\r\n",
	}

	t.Run("should_refuse_at_once_when_the_body_never_comes", func(t *testing.T) {
		for code, head := range heads {
			for name, framing := range map[string]string{
				"declared length": "Content-Length: 10\r\n\r\n",
				"chunked":         "Transfer-Encoding: chunked\r\n\r\n",
				// An answer of 100 would ask for the body, and is not the refusal.
				"after 100 Continue": "Expect: 100-continue\r\nContent-Length: 10\r\n\r\n",
			} {
				t.Run(string(code)+", "+name, func(t *testing.T) {
					server := startWire(t)
					conn := dial(t, server.address)
					answer, body := server.exchange(t, conn, head+framing)
					server.wantWireRefusal(t, answer, body, code)
					if !answer.Close {
						t.Error("the answer does not tell the client to close the connection")
					}
					// The text of this request is the late body. It must not be served.
					wantClosed(t, conn)
					if calls := server.calls.Load(); calls != 0 {
						t.Errorf("the handler ran %d times for the body of a refused request", calls)
					}
				})
			}
		}
	})
	t.Run("should_keep_the_connection_when_a_refused_request_has_no_body", func(t *testing.T) {
		for code, head := range heads {
			server := startWire(t)
			conn := dial(t, server.address)
			answer, body := server.exchange(t, conn, head+"Content-Length: 0\r\n\r\n")
			server.wantWireRefusal(t, answer, body, code)
			if status, _, err := conn.ask(askMeta); err != nil || status != http.StatusOK {
				t.Errorf("%s: next request of the connection = %d %v, want 200", code, status, err)
			}
		}
	})
}
