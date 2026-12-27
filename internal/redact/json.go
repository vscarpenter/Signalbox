package redact

import (
	"bytes"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// A SyntaxError says that a text is not one JSON document. It names a place
// and repeats nothing of the text, because the text was not filtered.
type SyntaxError struct {
	Offset int64 // how many bytes were read before the problem
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("redact: not one JSON document: syntax error behind byte %d", e.Offset)
}

// JSON filters the string values of one JSON document, each on its own. A
// string is decoded first, so a secret is found however its characters are
// written. The names, numbers and literals, their order and the nesting stay as
// they are; white space between them goes.
//
// typed names the members that hold typed values, such as SHAs, ids and paths.
// They are left alone: a string value, and the strings of an array. The members
// of an object under such a name have names of their own.
//
// A string value of 6 characters or more under a name such as "api_key" is
// replaced as a whole, unless it is a reference to a variable or holds a
// command substitution. The strings of an array stand under the name of the
// member that holds the array. The control and direction characters of section
// 12.2 of the security baseline are written as \u escapes, wherever they stand.
//
// The error is a *SyntaxError, and then there is no document.
func (r *Redactor) JSON(document []byte, typed ...string) ([]byte, Report, error) {
	w, err := r.walk(document, typed, math.MaxInt, math.MaxInt)
	if err != nil {
		return nil, Report{}, err
	}
	return w.out, w.report, nil
}

// wholeSecretName matches the name of a member whose value is a secret.
var wholeSecretName = regexp.MustCompile(`^` + secretName + `$`)

// reference matches a value that names a variable and holds nothing else.
var reference = regexp.MustCompile(`^\$(?:[A-Za-z_][A-Za-z0-9_]*|\{[^{}]*\})$`)

// isMemberSecret says whether the value of a member is a secret by the name of
// the member. A command substitution stays readable for the person who approves
// the call.
func isMemberSecret(name, value string) bool {
	return utf8.RuneCountInString(value) >= 6 && value != Marker && wholeSecretName.MatchString(name) &&
		!strings.Contains(value, "$(") && !strings.Contains(value, "`") && !reference.MatchString(value)
}

// member filters the string value of a member. It looks at the name once more
// after the filter, which can replace the part that made the value a command
// substitution. A second walk would replace the value then.
func (r *Redactor) member(name, value string) (string, Report) {
	if isMemberSecret(name, value) {
		return Marker, Report{Counts: map[Kind]int{KindAssignment: 1}}
	}
	filtered, report := r.String(value)
	if isMemberSecret(name, filtered) {
		report.add(KindAssignment, 1)
		return Marker, report
	}
	return filtered, report
}

// A walker writes the filtered copy of one document.
type walker struct {
	redactor *Redactor
	typed    []string
	unread   int // how many bytes of string values it may still filter
	limit    int // how many bytes it writes before it stops
	levels   []level
	out      []byte
	report   Report
	stopped  bool // a limit was reached: the copy ends here
}

// A level is an object or an array that is open, or the document itself.
type level struct {
	name  string // the member whose value comes next, or that holds the array
	typed bool   // the strings here are left alone
}

// walk reads document to its end, also behind a limit, so that a malformed
// document gives an error wherever it is malformed.
func (r *Redactor) walk(document []byte, typed []string, unread, limit int) (*walker, error) {
	r.check()
	w := &walker{redactor: r, typed: typed, unread: unread, limit: limit, levels: make([]level, 1)}
	// The second option makes U+FFFD of a byte that is not UTF-8, and of half a
	// surrogate pair that is written as an escape.
	decoder := jsontext.NewDecoder(bytes.NewBuffer(document),
		jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	for {
		parent, index := decoder.StackIndex(decoder.StackDepth())
		kind, raw, err := readToken(decoder)
		// The text ends behind one document. Behind a second one the index is 2.
		if err == io.EOF && index == 1 {
			return w, nil
		}
		if err != nil {
			return nil, &SyntaxError{Offset: decoder.InputOffset()}
		}
		if !w.stopped {
			w.separate(kind, parent, index)
			w.write(kind, raw, parent == jsontext.KindBeginObject && index%2 == 0)
			w.stopped = w.stopped || len(w.out) > w.limit
		}
	}
}

// readToken returns the next token as it was written.
func readToken(decoder *jsontext.Decoder) (jsontext.Kind, []byte, error) {
	switch kind := decoder.PeekKind(); kind {
	case '{', '}', '[', ']':
		_, err := decoder.ReadToken()
		return kind, []byte{byte(kind)}, err
	default:
		raw, err := decoder.ReadValue()
		return kind, raw, err
	}
}

// separate writes what stands in front of a token: index tokens came before it
// in the object, array or document that is its parent.
func (w *walker) separate(kind, parent jsontext.Kind, index int64) {
	switch {
	case index == 0 || kind == jsontext.KindEndObject || kind == jsontext.KindEndArray:
	case parent == jsontext.KindBeginObject && index%2 == 1:
		w.out = append(w.out, ':')
	default:
		w.out = append(w.out, ',')
	}
}

// write writes one token. Only a string value that is not typed is filtered.
func (w *walker) write(kind jsontext.Kind, raw []byte, isName bool) {
	top := &w.levels[len(w.levels)-1]
	switch kind {
	case jsontext.KindBeginObject:
		w.levels = append(w.levels, level{})
	case jsontext.KindBeginArray:
		w.levels = append(w.levels, *top)
	case jsontext.KindEndObject, jsontext.KindEndArray:
		w.levels = w.levels[:len(w.levels)-1]
	case jsontext.KindString:
		if isName {
			top.name = unquote(raw)
			top.typed = slices.Contains(w.typed, top.name)
		} else if !top.typed {
			w.out = appendString(w.out, w.filter(top.name, unquote(raw)))
			return
		}
	}
	for _, r := range string(raw) {
		// A name can be megabytes long. Behind the limit only the end of a
		// marker matters, so that the copy is not cut inside it.
		if len(w.out)-len(Marker) > w.limit {
			return
		}
		w.out = appendRune(w.out, r)
	}
}

// filter returns the filtered text of a string value. A value that the walker
// may not read to its end loses the end of its filtered text too: a secret that
// the limit cut in two can stand there, and half of it may match no pattern.
func (w *walker) filter(name, value string) string {
	part := cut(value, w.unread)
	w.unread -= len(part)
	filtered, report := w.redactor.member(name, part)
	w.report.merge(report)
	if len(part) == len(value) {
		return filtered
	}
	w.stopped = true
	return cut(filtered, len(filtered)-maxTail) + Marker
}

// merge adds what other counts to r.
func (r *Report) merge(other Report) {
	for kind, n := range other.Counts {
		r.add(kind, n)
	}
	r.RanOut = r.RanOut || other.RanOut
}

// unquote decodes a JSON string that the decoder has read. The one error that
// is left says that a part of it became U+FFFD.
func unquote(raw []byte) string {
	text, _ := jsontext.AppendUnquote(nil, raw)
	return string(text)
}

// appendString appends text as a JSON string.
func appendString(out []byte, text string) []byte {
	out = append(out, '"')
	for _, r := range text {
		switch r {
		case '"', '\\':
			out = append(out, '\\', byte(r))
		case '\n':
			out = append(out, `\n`...)
		case '\t':
			out = append(out, `\t`...)
		default:
			out = appendRune(out, r)
		}
	}
	return append(out, '"')
}

// appendRune appends r, as an escape if it is a refused character. It may be
// used on a string that is already quoted: a refused character can stand raw in
// one, and the escape is the same character for every reader of the JSON.
func appendRune(out []byte, r rune) []byte {
	if isRefused(r) {
		return fmt.Appendf(out, `\u%04x`, r)
	}
	return utf8.AppendRune(out, r)
}

// isRefused reports the characters of section 12.2 of the security baseline:
// control characters without tab and line feed, and direction characters. In a
// command they can make a person read something else than what runs.
func isRefused(r rune) bool {
	switch {
	case r == '\t' || r == '\n':
		return false
	case r < 0x20, 0x7f <= r && r <= 0x9f:
		return true
	default:
		return r == 0x061c || r == 0x200e || r == 0x200f || 0x202a <= r && r <= 0x202e || 0x2066 <= r && r <= 0x2069
	}
}
