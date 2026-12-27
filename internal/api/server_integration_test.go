//go:build integration

package api

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
	"github.com/vscarpenter/Signalbox/internal/domain"
)

// start listens on a free loopback port and serves until the test ends. It
// returns the address.
func start(t *testing.T, s *Server) string {
	t.Helper()
	bound, err := s.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	served := make(chan error, 1)
	go func() { served <- s.Serve() }()
	t.Cleanup(func() {
		s.http.Close()
		if err := receive(t, served, "the end of Serve"); err != nil && !errors.Is(err, http.ErrServerClosed) {
			t.Errorf("Serve: %v", err)
		}
	})
	return bound.String()
}

// newClient returns a client with connections of its own.
func newClient(t *testing.T) *http.Client {
	transport := &http.Transport{}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{Transport: transport, Timeout: patience}
}

// get returns the status and the body of an answer. The error is that of the
// request or of the body.
func get(client *http.Client, url string) (int, string, error) {
	answer, err := client.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer answer.Body.Close()
	body, err := io.ReadAll(answer.Body)
	return answer.StatusCode, string(body), err
}

// envelopeCode returns the code of an error answer.
func envelopeCode(t *testing.T, body string) domain.ErrorCode {
	t.Helper()
	var envelope domain.ErrorEnvelope
	if err := json.Unmarshal([]byte(body), &envelope); err != nil {
		t.Errorf("body %q: %v", body, err)
	}
	return envelope.Error
}

func TestListen(t *testing.T) {
	meta := route{method: "GET", path: "/api/v1/meta", handler: say("meta")}

	t.Run("should_report_the_bound_address_when_port_zero_is_given", func(t *testing.T) {
		address := start(t, testServer(t, Options{}, meta))
		bound, err := netip.ParseAddrPort(address)
		if err != nil || bound.Addr() != netip.MustParseAddr("127.0.0.1") || bound.Port() == 0 {
			t.Fatalf("address = %q, want 127.0.0.1 with the chosen port", address)
		}
		if status, body, err := get(newClient(t), "http://"+address+"/api/v1/meta"); status != 200 || body != "meta" {
			t.Errorf("answer = %d %q %v, want 200 and the text of the handler", status, body, err)
		}
	})
	t.Run("should_accept_every_literal_loopback_address_when_listening", func(t *testing.T) {
		for _, address := range []string{"127.0.0.2:0", "[::1]:0"} {
			s := testServer(t, Options{})
			bound, err := s.Listen(address)
			// macOS has only 127.0.0.1 of its range, and a system can be without IPv6.
			if errors.Is(err, syscall.EADDRNOTAVAIL) || address == "[::1]:0" && errors.Is(err, syscall.EAFNOSUPPORT) {
				t.Logf("this system does not have the address: %v", err)
				continue
			}
			if err != nil {
				t.Errorf("Listen(%q) = %v, want it accepted", address, err)
				continue
			}
			s.listener.Close()
			if got := netip.MustParseAddrPort(bound.String()).Addr(); got != netip.MustParseAddrPort(address).Addr() {
				t.Errorf("Listen(%q) bound %v", address, bound)
			}
		}
	})
	t.Run("should_return_the_error_of_the_system_when_the_port_is_busy", func(t *testing.T) {
		busy, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("take a port: %v", err)
		}
		defer busy.Close()
		s := testServer(t, Options{})
		bound, err := s.Listen(busy.Addr().String())
		if _, unwrapped := err.(*net.OpError); !unwrapped || !errors.Is(err, syscall.EADDRINUSE) {
			t.Errorf("error = %v, want the one of net.Listen for a busy port", err)
		}
		if bound != nil || s.listener != nil {
			t.Errorf("bound %v, want no other port", bound)
		}
	})
	t.Run("should_keep_the_first_listener_when_listen_is_called_twice", func(t *testing.T) {
		s := testServer(t, Options{}, meta)
		address := start(t, s)
		if bound, err := s.Listen("127.0.0.1:0"); err == nil || bound != nil {
			t.Errorf("the second Listen = %v, %v, want an error", bound, err)
		}
		if got := s.listener.Addr().String(); got != address {
			t.Errorf("the server listens on %s, want %s", got, address)
		}
	})
	t.Run("should_return_the_error_from_serve_when_the_listener_ends_by_itself", func(t *testing.T) {
		s := testServer(t, Options{})
		if _, err := s.Listen("127.0.0.1:0"); err != nil {
			t.Fatalf("listen: %v", err)
		}
		s.listener.Close()
		if err := s.Serve(); !errors.Is(err, net.ErrClosed) {
			t.Errorf("Serve = %v, want %v", err, net.ErrClosed)
		}
	})
}

func TestWriteDeadlineOnAConnection(t *testing.T) {
	// The clock is years behind, so the default deadline of every request has
	// passed when its handler starts. No test has to wait for one.
	late := Options{Clock: clock.NewManual(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))}

	t.Run("should_cut_the_answer_when_the_default_write_deadline_has_passed", func(t *testing.T) {
		address := start(t, testServer(t, late, route{method: "GET", path: "/api/v1/meta", handler: say("meta")}))
		if status, body, err := get(newClient(t), "http://"+address+"/api/v1/meta"); err == nil {
			t.Errorf("answer = %d %q, want none", status, body)
		}
	})
	t.Run("should_allow_flush_and_write_deadline_through_middleware_when_handler_uses_response_controller", func(t *testing.T) {
		failures := make(chan error, 1)
		more := make(chan struct{})
		handler := func(w http.ResponseWriter, r *http.Request) {
			control := http.NewResponseController(w)
			cleared := control.SetWriteDeadline(time.Time{})
			io.WriteString(w, "one ")
			failures <- errors.Join(cleared, control.Flush())
			<-more
			io.WriteString(w, "two")
		}
		address := start(t, testServer(t, late, route{method: "GET", path: "/api/v1/stream", handler: handler}))

		answer, err := newClient(t).Get("http://" + address + "/api/v1/stream")
		if err != nil {
			close(more)
			t.Fatalf("no answer: %v", err)
		}
		defer answer.Body.Close()
		first := make([]byte, 4)
		_, err = io.ReadFull(answer.Body, first)
		close(more) // the client had the first part while the handler was still running
		if err != nil || string(first) != "one " {
			t.Errorf("first part = %q, %v", first, err)
		}
		if err := receive(t, failures, "the handler"); err != nil {
			t.Errorf("the response controller failed: %v", err)
		}
		if rest, err := io.ReadAll(answer.Body); err != nil || string(rest) != "two" {
			t.Errorf("second part = %q, %v", rest, err)
		}
	})
}

func TestPanicOnAConnection(t *testing.T) {
	t.Run("should_cut_the_connection_when_handler_panics_after_a_part_of_the_answer", func(t *testing.T) {
		for name, flush := range map[string]bool{"part on the wire": true, "part in the buffer": false} {
			t.Run(name, func(t *testing.T) {
				reports := make(chan PanicReport, 2)
				handler := func(w http.ResponseWriter, _ *http.Request) {
					io.WriteString(w, "part")
					if flush {
						http.NewResponseController(w).Flush()
					}
					panic("late")
				}
				s := testServer(t, Options{ReportPanic: func(report PanicReport) { reports <- report }},
					route{method: "GET", path: "/api/v1/late", handler: handler})
				if status, body, err := get(newClient(t), "http://"+start(t, s)+"/api/v1/late"); err == nil {
					t.Errorf("answer = %d %q, want the client to see that it was cut", status, body)
				}
				if report := receive(t, reports, "the report"); report.Value != "late" {
					t.Errorf("reported value = %v, want the one of the handler", report.Value)
				}
			})
		}
	})
	t.Run("should_return_internal_error_envelope_when_the_reporter_panics", func(t *testing.T) {
		const secret = "the text of the panic"
		s := testServer(t, Options{ReportPanic: func(report PanicReport) { panic(report.Value) }},
			route{method: "GET", path: "/api/v1/panic", handler: func(http.ResponseWriter, *http.Request) { panic(secret) }})
		address := start(t, s)
		var logged bytes.Buffer
		before := log.Writer()
		log.SetOutput(&logged)
		status, body, err := get(newClient(t), "http://"+address+"/api/v1/panic")
		log.SetOutput(before) // net/http logs before it closes the connection, so nothing is still to come
		if err != nil {
			t.Errorf("no answer: %v", err)
		} else if code := envelopeCode(t, body); status != http.StatusInternalServerError || code != domain.ErrorCodeInternalError {
			t.Errorf("answer = %d %s, want 500 %s", status, code, domain.ErrorCodeInternalError)
		}
		if strings.Contains(logged.String(), secret) || strings.Contains(body, secret) {
			t.Errorf("the text of the panic is in the log or the answer: %q, %q", logged.String(), body)
		}
	})
	t.Run("should_return_internal_error_envelope_when_handler_panics_after_an_informational_status", func(t *testing.T) {
		s := testServer(t, Options{ReportPanic: func(PanicReport) {}},
			route{method: "GET", path: "/api/v1/early", handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusEarlyHints)
				panic("after 103")
			}})
		status, body, err := get(newClient(t), "http://"+start(t, s)+"/api/v1/early")
		if err != nil {
			t.Fatalf("no answer: %v", err)
		}
		if code := envelopeCode(t, body); status != http.StatusInternalServerError || code != domain.ErrorCodeInternalError {
			t.Errorf("answer = %d %s, want 500 %s", status, code, domain.ErrorCodeInternalError)
		}
	})
}
