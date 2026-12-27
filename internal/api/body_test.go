package api

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// chunked hides the length of text, as a body in chunks does.
func chunked(text string) io.Reader { return struct{ io.Reader }{strings.NewReader(text)} }

// bodyReader is a handler that reads its body with read, and answers with the
// text or with the refusal.
type bodyReader struct {
	read  func(io.Reader) (string, error)
	calls int
	got   string // what the last call read
}

func (b *bodyReader) serve(w http.ResponseWriter, r *http.Request) {
	b.calls++
	var err error
	b.got, err = b.read(r.Body)
	if err != nil {
		if !answerBodyOverLimit(w, err) {
			w.WriteHeader(http.StatusTeapot) // stands for the handler's own refusal
		}
		return
	}
	io.WriteString(w, "read")
}

func readText(body io.Reader) (string, error) {
	text, err := io.ReadAll(body)
	return string(text), err
}

func readJSON(body io.Reader) (text string, err error) {
	err = json.UnmarshalRead(body, &text)
	return text, err
}

func send(t *testing.T, handler *bodyReader, limit int64, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	s := testServer(t, Options{}, route{method: "POST", path: "/api/v1/repos", bodyLimit: limit, handler: handler.serve})
	answer := httptest.NewRecorder()
	s.http.Handler.ServeHTTP(answer, httptest.NewRequest("POST", "/api/v1/repos", body))
	return answer
}

func TestBodyLimit(t *testing.T) {
	const limit = 1 << 10
	tooLong := `"` + strings.Repeat("a", limit-1) + `"`

	t.Run("should_reject_body_with_payload_too_large_when_over_route_limit", func(t *testing.T) {
		for _, tt := range []struct {
			name  string
			body  io.Reader
			read  func(io.Reader) (string, error)
			calls int
		}{
			{"declared length", strings.NewReader(tooLong), readText, 0},
			{"chunked", chunked(tooLong), readText, 1},
			{"chunked, read by the JSON decoder", chunked(tooLong), readJSON, 1},
		} {
			t.Run(tt.name, func(t *testing.T) {
				handler := &bodyReader{read: tt.read}
				answer := send(t, handler, limit, tt.body)

				var refusal domain.PayloadTooLargeError
				wantJSON(t, answer, http.StatusRequestEntityTooLarge, &refusal)
				if refusal.Error != domain.ErrorCodePayloadTooLarge || refusal.LimitBytes != limit || refusal.Message == "" {
					t.Errorf("refusal = %+v, want PAYLOAD_TOO_LARGE with the limit 1024 and a message", refusal)
				}
				var envelope domain.ErrorEnvelope
				if err := json.Unmarshal(answer.Body.Bytes(), &envelope); err != nil || envelope.Error != refusal.Error {
					t.Errorf("as an envelope = %+v, %v, want the same code", envelope, err)
				}
				if handler.calls != tt.calls || len(handler.got) > limit {
					t.Errorf("the handler ran %d times and read %d bytes, want %d times and at most %d bytes",
						handler.calls, len(handler.got), tt.calls, limit)
				}
			})
		}
	})
	t.Run("should_pass_the_whole_body_when_it_is_exactly_the_limit", func(t *testing.T) {
		text := strings.Repeat("a", limit)
		for name, body := range map[string]io.Reader{"declared length": strings.NewReader(text), "chunked": chunked(text)} {
			handler := &bodyReader{read: readText}
			if answer := send(t, handler, limit, body); answer.Code != http.StatusOK || handler.got != text {
				t.Errorf("%s: status %d after %d bytes, want 200 after 1024", name, answer.Code, len(handler.got))
			}
		}
	})
	t.Run("should_refuse_every_body_when_the_row_has_no_limit", func(t *testing.T) {
		for name, body := range map[string]io.Reader{"declared length": strings.NewReader("a"), "chunked": chunked("a")} {
			answer := send(t, &bodyReader{read: readText}, 0, body)
			if answer.Code != http.StatusRequestEntityTooLarge {
				t.Errorf("%s: status = %d, want 413", name, answer.Code)
			}
		}
	})
	t.Run("should_leave_the_answer_to_the_handler_when_a_read_fails_for_another_reason", func(t *testing.T) {
		broken := func(io.Reader) (string, error) { return "", errors.New("the client is gone") }
		if answer := send(t, &bodyReader{read: broken}, limit, strings.NewReader("a")); answer.Code != http.StatusTeapot {
			t.Errorf("status = %d, want the one of the handler", answer.Code)
		}
	})
}
