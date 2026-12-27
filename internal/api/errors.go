package api

import (
	"encoding/json/v2"
	"fmt"
	"net/http"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

// statusOf holds the one HTTP status of each error code, as section 5 of
// tasks/wire-contract-v1/routes.md gives it. It has the codes that this
// package sends.
var statusOf = map[domain.ErrorCode]int{
	domain.ErrorCodeNotFound:         http.StatusNotFound,
	domain.ErrorCodeMethodNotAllowed: http.StatusMethodNotAllowed,
	domain.ErrorCodeInternalError:    http.StatusInternalServerError,
}

// writeError answers with a code that has no members of its own. The message
// is one sentence for a person. It must not repeat a header, a token, a panic
// or a path that the client did not send.
func writeError(w http.ResponseWriter, code domain.ErrorCode, message string) {
	writeErrorBody(w, code, domain.ErrorEnvelope{Error: code, Message: message})
}

// writeErrorBody is what the writers of the error types have in common. It
// panics when the code has no status or the body is no valid JSON. Both are
// mistakes in the code, and the recovery answers them.
func writeErrorBody(w http.ResponseWriter, code domain.ErrorCode, body any) {
	status, ok := statusOf[code]
	if !ok {
		panic(fmt.Sprintf("api: the error code %q has no status", code))
	}
	text, err := json.Marshal(body)
	if err != nil {
		panic(fmt.Sprintf("api: encode the answer for %s: %v", code, err))
	}
	header := w.Header()
	// These describe the answer that the handler had planned. The others stay:
	// among them are the headers that the middleware sets on every answer.
	for _, name := range []string{"Content-Length", "Content-Encoding", "ETag", "Last-Modified"} {
		header.Del(name)
	}
	header.Set("Cache-Control", "no-store") // the planned answer may have had a long life
	header.Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(text) // fails only when the client is gone
}
