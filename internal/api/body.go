package api

import (
	"errors"
	"net/http"
)

// limitBody refuses a body of more than limit bytes. A declared length over it
// gets the 413 before next runs, so that a client that waits for 100 Continue
// never sends the body. In a chunked body only a read finds the limit, and the
// handler gives the error of that read to answerBodyOverLimit.
func limitBody(limit int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > limit {
			// Without this, net/http sends no answer before it has read the body.
			w.Header().Set("Connection", "close")
			writePayloadTooLarge(w, limit)
			return
		}
		limited := *r // a handler must not change the request that it was given
		limited.Body = http.MaxBytesReader(innermost(w), r.Body, limit)
		next.ServeHTTP(w, &limited)
	})
}

// answerBodyOverLimit writes the 413 when err, from a read of the body, says that
// the body is over the limit of the row. It returns false when err says anything
// else, and then the answer is still to be written.
func answerBodyOverLimit(w http.ResponseWriter, err error) bool {
	var tooLarge *http.MaxBytesError
	if !errors.As(err, &tooLarge) {
		return false
	}
	writePayloadTooLarge(w, tooLarge.Limit)
	return true
}

// innermost returns the writer of net/http. http.MaxBytesReader tells it to close
// the connection after a body over the limit, and does not look through Unwrap.
func innermost(w http.ResponseWriter) http.ResponseWriter {
	for {
		wrapper, ok := w.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			return w
		}
		w = wrapper.Unwrap()
	}
}
