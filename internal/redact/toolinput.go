package redact

import (
	"strings"
	"unicode/utf8"
)

// The limits of ToolInput, from section 9.7 of the security baseline.
const (
	maxRead    = 131072 // bytes of string values that are filtered
	maxWritten = 65536  // bytes of the copy
	maxTail    = 4096   // bytes that a value loses at its end when maxRead cuts it
)

// A ToolInput is the copy of a tool input that may be stored and shown.
type ToolInput struct {
	// Text is JSON text. It ends in the middle of the document if Truncated is
	// set.
	Text string
	// Truncated says that something of the document is missing at the end.
	Truncated bool
	Report    Report
}

// ToolInput filters the tool input of a call that cannot be refused, however
// long it is. It works as JSON without typed members, and it stops at the first
// of two limits: 131072 bytes of string values read, or 65536 bytes written.
// Filtering megabytes would take longer than the caller waits for its answer.
//
// The error is a *SyntaxError, and then there is no copy.
func (r *Redactor) ToolInput(document []byte) (ToolInput, error) {
	w, err := r.walk(document, nil, maxRead, maxWritten)
	if err != nil {
		return ToolInput{}, err
	}
	return ToolInput{Text: cut(string(w.out), maxWritten), Truncated: w.stopped, Report: w.report}, nil
}

// cut returns the first n bytes of text, or fewer: it splits no character and
// no marker. text is valid UTF-8. A negative n is taken as 0.
func cut(text string, n int) string {
	n = max(n, 0)
	if n >= len(text) {
		return text
	}
	for !utf8.RuneStart(text[n]) {
		n--
	}
	// A marker in this part begins before n and ends behind it.
	from, to := max(n-len(Marker)+1, 0), min(n+len(Marker)-1, len(text))
	if at := strings.Index(text[from:to], Marker); at >= 0 {
		return text[:from+at]
	}
	return text[:n]
}
