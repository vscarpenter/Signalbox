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

// FuzzRedact is should_never_emit_a_corpus_secret_when_fuzzed_with_surrounding_text.
// The fuzzed values are the text around a secret and an index into the corpus.
// The secret itself is no fuzzed value, so a failing input that Go saves in
// testdata holds none.
func FuzzRedact(f *testing.F) {
	cases := fuzzCases()
	for i := range cases {
		f.Add("before", uint16(i), uint8(0), "after")
	}
	for i, front := range []string{"", token + "=", token + `="`, "a://u:", "Bearer", "basic x+", "\xff\u202e", token + "=" + token + "="} {
		f.Add(front, uint16(i*7), uint8(i), "@h;")
	}
	f.Fuzz(func(t *testing.T, before string, index uint16, separator uint8, after string) {
		c := cases[int(index)%len(cases)]
		gap := separators[int(separator)%len(separators)]
		front := string(gap)
		if c.ownLine {
			front = "\n"
		}
		text := before + front + c.text + string(gap) + after
		for _, secret := range c.secrets {
			if strings.Contains(before+after, secret) {
				t.Skip("the fuzzed text holds the secret itself")
			}
		}
		checkFuzzedText(t, text, c.secrets)
		checkFuzzedDocument(t, text, c.secrets)
	})
}

func checkFuzzedText(t *testing.T, text string, secrets []string) {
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
}

func checkFuzzedDocument(t *testing.T, text string, secrets []string) {
	value := string(quoted(strings.ToValidUTF8(text, "\uFFFD")))
	once, _, err := redactor.JSON([]byte(`{"note":` + value + `,"` + apiKey + `":[` + value + `,{"` + apiKey + `":` + value + `}]}`))
	if err != nil || holdsAny(string(once), secrets) || !utf8.Valid(once) {
		t.Fatalf("the filtered document holds the secret, is not valid UTF-8 (%v) or failed: %v", utf8.Valid(once), err)
	}
	if twice, again, err := redactor.JSON(once); err != nil || string(twice) != string(once) || !reflect.DeepEqual(again, Report{}) {
		t.Errorf("a second walk changed the document, reported %+v or failed: %v", again, err)
	}
}

func holdsAny(text string, secrets []string) bool {
	for _, secret := range secrets {
		if strings.Contains(text, secret) {
			return true
		}
	}
	return false
}
