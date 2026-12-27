package api

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// ask sends one request without a body to handler, inside the process.
func ask(handler http.Handler, method, target string) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, httptest.NewRequest(method, target, nil))
	return answer
}

// wantError checks an answer that has the two members of the envelope and no
// other, and returns its message.
func wantError(t *testing.T, answer *httptest.ResponseRecorder, status int, code domain.ErrorCode) string {
	t.Helper()
	var envelope domain.ErrorEnvelope
	wantJSON(t, answer, status, &envelope)
	if envelope.Error != code {
		t.Errorf("code = %q, want %q", envelope.Error, code)
	}
	if envelope.Message == "" {
		t.Error("the message is empty")
	}
	return envelope.Message
}

// wantPayloadTooLarge checks an answer of its own type, and that a client that
// knows only the envelope can read it.
func wantPayloadTooLarge(t *testing.T, answer *httptest.ResponseRecorder, limit int64) {
	t.Helper()
	var refusal domain.PayloadTooLargeError
	wantJSON(t, answer, http.StatusRequestEntityTooLarge, &refusal)
	if refusal.Error != domain.ErrorCodePayloadTooLarge || refusal.LimitBytes != limit || refusal.Message == "" {
		t.Errorf("refusal = %+v, want PAYLOAD_TOO_LARGE with the limit %d and a message", refusal, limit)
	}
	var envelope domain.ErrorEnvelope
	if err := json.Unmarshal(answer.Body.Bytes(), &envelope); err != nil || envelope.Error != refusal.Error {
		t.Errorf("as an envelope = %+v, %v, want the same code", envelope, err)
	}
}

// wantJSON checks the status and the headers of every error answer, and decodes
// the body into target. A member that target does not have is an error.
func wantJSON(t *testing.T, answer *httptest.ResponseRecorder, status int, target any) {
	t.Helper()
	if answer.Code != status {
		t.Errorf("status = %d, want %d", answer.Code, status)
	}
	if got := answer.Result().Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got := answer.Result().Header.Values("Cache-Control"); !slices.Equal(got, []string{"no-store"}) {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if err := json.Unmarshal(answer.Body.Bytes(), target, json.RejectUnknownMembers(true)); err != nil {
		t.Errorf("body %q: %v", answer.Body, err)
	}
}

func TestWriteError(t *testing.T) {
	t.Run("should_drop_headers_of_the_planned_answer_when_an_error_is_written", func(t *testing.T) {
		planned := []string{"Content-Length", "Content-Encoding", "ETag", "Last-Modified"}
		answer := httptest.NewRecorder()
		for _, name := range planned {
			answer.Header().Set(name, "planned")
		}
		answer.Header().Set("Content-Type", "text/plain")
		answer.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		answer.Header().Set("X-Other", "kept")

		writeError(answer, domain.ErrorCodeNotFound, "Nothing is here.")

		if got := wantError(t, answer, http.StatusNotFound, domain.ErrorCodeNotFound); got != "Nothing is here." {
			t.Errorf("message = %q, want the one that was given", got)
		}
		for _, name := range planned {
			if got := answer.Result().Header.Values(name); len(got) != 0 {
				t.Errorf("%s = %q, want no such header", name, got)
			}
		}
		if got := answer.Result().Header.Get("X-Other"); got != "kept" {
			t.Errorf("X-Other = %q, want it unchanged", got)
		}
	})
}
