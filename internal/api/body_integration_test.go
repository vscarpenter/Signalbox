//go:build integration

package api

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

const postHead = "POST /api/v1/repos HTTP/1.1\r\nHost: test\r\n"

func startWithBodyLimit(t *testing.T, handler http.HandlerFunc) *connection {
	t.Helper()
	s := testServer(t, Options{}, metaRow, route{method: "POST", path: "/api/v1/repos", bodyLimit: 1 << 10, handler: handler})
	return dial(t, start(t, s))
}

// wantClosed checks that the server takes no other request on conn.
func wantClosed(t *testing.T, conn *connection) {
	t.Helper()
	if status, body, err := conn.ask(askMeta); err == nil {
		t.Errorf("next request of the connection = %d %q, want it closed", status, body)
	}
}

func TestBodyLimitOnAConnection(t *testing.T) {
	t.Run("should_close_the_connection_when_a_chunked_body_is_over_the_limit", func(t *testing.T) {
		conn := startWithBodyLimit(t, (&bodyReader{read: readText}).serve)
		chunk := fmt.Sprintf("%x\r\n%s\r\n", 1025, strings.Repeat("a", 1025))
		status, body, err := conn.ask(postHead + "Transfer-Encoding: chunked\r\n\r\n" + chunk + "0\r\n\r\n")
		if err != nil || status != http.StatusRequestEntityTooLarge || envelopeCode(t, body) != domain.ErrorCodePayloadTooLarge {
			t.Errorf("answer = %d %q %v, want 413 %s", status, body, err, domain.ErrorCodePayloadTooLarge)
		}
		wantClosed(t, conn)
	})
	t.Run("should_keep_the_answer_and_close_the_connection_when_a_long_body_is_never_read", func(t *testing.T) {
		conn := startWithBodyLimit(t, say("not read"))
		sent := make(chan struct{})
		go func() {
			defer close(sent)
			io.WriteString(conn, postHead+"Transfer-Encoding: chunked\r\n\r\n")
			chunk := fmt.Sprintf("%x\r\n%s\r\n", 1<<10, strings.Repeat("a", 1<<10))
			for range 1 << 10 { // 1 MiB, unless the server closes the connection before
				if _, err := io.WriteString(conn, chunk); err != nil {
					return
				}
			}
		}()
		answer, err := http.ReadResponse(conn.reader, nil)
		if err != nil {
			t.Fatalf("no answer: %v", err)
		}
		if body, err := io.ReadAll(answer.Body); err != nil || answer.StatusCode != http.StatusOK || string(body) != "not read" {
			t.Errorf("answer = %d %q %v, want the one of the handler", answer.StatusCode, body, err)
		}
		conn.Close()
		receive(t, sent, "the end of the body")
		if !answer.Close {
			t.Error("the connection stays open, want it closed after the answer")
		}
	})
	t.Run("should_not_ask_for_the_body_when_its_declared_length_is_over_the_limit", func(t *testing.T) {
		const expect = "Expect: 100-continue\r\nContent-Length: "
		conn := startWithBodyLimit(t, (&bodyReader{read: readText}).serve)
		if status, body, err := conn.ask(postHead + expect + "4\r\n\r\n"); status != http.StatusContinue {
			t.Fatalf("answer to 4 bytes = %d %q %v, want 100", status, body, err)
		}
		if status, body, err := conn.ask("body"); status != http.StatusOK || body != "read" {
			t.Errorf("answer after the body = %d %q %v, want 200", status, body, err)
		}
		status, body, err := conn.ask(postHead + expect + "1025\r\n\r\n")
		if err != nil || status != http.StatusRequestEntityTooLarge || envelopeCode(t, body) != domain.ErrorCodePayloadTooLarge {
			t.Errorf("answer to 1025 bytes = %d %q %v, want 413 at once", status, body, err)
		}
		wantClosed(t, conn)
	})
}
