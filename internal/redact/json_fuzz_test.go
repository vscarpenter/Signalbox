package redact

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzJSON is should_never_emit_a_corpus_secret_when_a_document_holds_fuzzed_text.
// It has the seeds and the fuzzed values of FuzzRedact.
func FuzzJSON(f *testing.F) {
	addSeeds(f)
	cases := fuzzCases()
	f.Fuzz(func(t *testing.T, before string, index uint16, separator uint8, after string) {
		text, secrets := surround(t, cases[int(index)%len(cases)], before, separator, after)
		for _, secret := range secrets {
			secrets = append(secrets, encoded(secret, 1)) // as the document has it
		}
		value := string(quoted(strings.ToValidUTF8(text, "\uFFFD")))
		once, _, err := redactor.JSON([]byte(`{"note":` + value + `,"` + apiKey + `":[` + value + `,{"` + apiKey + `":` + value + `}]}`))
		if err != nil || holdsAny(string(once), secrets) || !utf8.Valid(once) {
			t.Fatalf("the filtered document holds the secret, is not valid UTF-8 (%v) or failed: %v", utf8.Valid(once), err)
		}
		if twice, again, err := redactor.JSON(once); err != nil || string(twice) != string(once) || !reflect.DeepEqual(again, Report{}) {
			t.Errorf("a second walk changed the document, reported %+v or failed: %v", again, err)
		}
	})
}
