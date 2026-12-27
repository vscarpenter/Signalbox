package redact

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// fuzzCase is a text that the fuzz target surrounds, and the parts of it that
// must not come out.
type fuzzCase struct {
	text    string
	secrets []string
	// ownLine keeps the fuzzed text in front on a line of its own. A match on
	// the same line can take the name of an assignment or its opening quote
	// away, and then its value stays. That is a limit of the list.
	ownLine bool
}

func fuzzCases() []fuzzCase {
	var cases []fuzzCase
	for _, c := range secretCases() {
		cases = append(cases, fuzzCase{c.text(), []string{c.secret}, c.kind == KindAssignment})
	}
	for _, text := range familyA() {
		cases = append(cases, fuzzCase{text, []string{"abc/defg", "abc?defg"}, true})
	}
	for _, text := range familyB() {
		cases = append(cases, fuzzCase{text, []string{"ab$cdef", "ab`cdef"}, true})
	}
	return append(cases, fuzzCase{familyC(3), []string{"abc/defg"}, true}, fuzzCase{familyC(4), []string{"abc/defg"}, true})
}

// separators are characters that belong to no token.
const separators = "\n \t\"'(),;<>"

// addSeeds adds each case once, and texts in front that a pattern begins with.
func addSeeds(f *testing.F) {
	for i := range fuzzCases() {
		f.Add("before", uint16(i), uint8(0), "after")
	}
	for i, front := range []string{"", token + "=", token + `="`, "a://u:", "Bearer", "basic x+", "\xff\u202e", token + "=" + token + "="} {
		f.Add(front, uint16(i*7), uint8(i), "@h;")
	}
}

// surround returns the text of the case between the fuzzed texts, and what must
// not come out of it.
func surround(t *testing.T, c fuzzCase, before string, separator uint8, after string) (string, []string) {
	if holdsAny(before+after, c.secrets) {
		t.Skip("the fuzzed text holds the secret itself")
	}
	gap := string(separators[int(separator)%len(separators)])
	front := gap
	if c.ownLine {
		front = "\n"
	}
	return before + front + c.text + gap + after, c.secrets
}

// FuzzRedact is should_never_emit_a_corpus_secret_when_fuzzed_with_surrounding_text.
// The fuzzed values are the text around a secret and an index into the corpus.
// The secret itself is no fuzzed value, so a failing input that Go saves in
// testdata holds none.
func FuzzRedact(f *testing.F) {
	addSeeds(f)
	cases := fuzzCases()
	f.Fuzz(func(t *testing.T, before string, index uint16, separator uint8, after string) {
		text, secrets := surround(t, cases[int(index)%len(cases)], before, separator, after)
		once, report := redactor.String(text)
		if holdsAny(once, secrets) || !utf8.ValidString(once) {
			t.Errorf("the filtered text holds the secret or is not valid UTF-8 (%v)", utf8.ValidString(once))
		}
		if twice, again := redactor.String(once); twice != once || !reflect.DeepEqual(again, Report{}) {
			t.Errorf("a second filtering changed the text or reported %+v", again)
		}
		if plain, plainReport := filterPlainly(text); plain != once || !reflect.DeepEqual(plainReport, report) {
			t.Errorf("report %+v, without the shortcuts %+v, same text %v", report, plainReport, plain == once)
		}
		if whole, wholeReport := filterWhole(text); !report.RanOut && (whole != once || !reflect.DeepEqual(wholeReport, report)) {
			t.Errorf("report %+v, as a whole %+v, same text %v", report, wholeReport, whole == once)
		}
	})
}

func holdsAny(text string, secrets []string) bool {
	for _, secret := range secrets {
		if strings.Contains(text, secret) {
			return true
		}
	}
	return false
}
