package redact

import (
	"encoding/base64"
	"strings"
	"testing"
)

// edgeSecrets are the shortest texts that a pattern takes, and forms that the
// examples of the area spec do not show.
func edgeSecrets() []secretCase {
	parts := strings.Split(jsonWebToken(), ".")
	encode := base64.StdEncoding.EncodeToString
	upperToken := strings.ToUpper(token)
	return []secretCase{
		{"key block whose label has two words", KindPrivateKey, "", keyBlock("SSH2 RSA ", "\n"), ""},
		{"URL password of one character", KindURLPassword, "a://u:", "x", "@h"},
		{"JSON web token with an empty last part", KindJWT, "", parts[0] + "." + parts[1] + ".", " x"},
		{"JSON web token of five parts", KindJWT, "", strings.Join(append(parts, parts[1], parts[2]), "."), " x"},
		{"JSON web token with the shortest header", KindJWT, "", "ey" + "J" + chars(mixed, 8) + "..", ""},
		{"bearer in upper case, behind a tab and a space", KindBearer, "BEARER\t ", chars(mixed, 20) + "==", " x"},
		{"basic in upper case with eight characters", KindBasic, "BASIC\t ", encode([]byte("a:bcde")), ""},
		{"shell value of six characters", KindAssignment, upperToken + "=", "abcdef", ""},
		{"flag in upper case", KindAssignment, "--" + upperToken + "=", "abcdef", ""},
		{"value of six characters in double quotes", KindAssignment, token + `="`, "abcdef", `"`},
		{"value of six characters in single quotes", KindAssignment, token + `='`, "abcdef", `'`},
	}
}

// edgePlain are texts that miss a pattern by one character or one condition.
func edgePlain() []plainCase {
	parts := strings.Split(jsonWebToken(), ".")
	encode := base64.StdEncoding.EncodeToString
	upperToken := strings.ToUpper(token)
	return []plainCase{
		{"AWS id with a small letter behind it", "", "AK" + "IA" + chars(upperAndDigits, 16) + "x"},
		{"JSON web token of two parts", "", parts[0] + "." + parts[1]},
		{"JSON web token with a header of ten characters", "", "ey" + "J" + chars(mixed, 7) + ".."},
		{"basic with a text that has no colon", "", "Basic " + encode([]byte("no colon here"))},
		{"basic with bytes that are not UTF-8", "", "Basic " + encode([]byte("\xff\xfe:abcdef"))},
		{"variable as a URL password", "", "https://user:$OTHER@host.example"},
		{"shell value of five characters", "", upperToken + "=abcde"},
		{"shell name behind a small letter", "", "x" + upperToken + "=abcdef"},
		{"flag with one dash", "", "-" + token + "=abcdef"},
		{"value of five characters in double quotes", "", token + `="abcde"`},
		{"value of five characters in single quotes", "", token + "='abcde'"},
		{"line end in double quotes", "", token + ": \"abc\ndefgh\""},
		{"line end in single quotes", "", token + ": 'abc\ndefgh'"},
		{"unquoted value of seven characters", "", token + ": abcdef1"},
	}
}

func TestPatternEdges(t *testing.T) {
	t.Run("should_replace_the_secret_when_it_has_just_what_the_pattern_asks_for", func(t *testing.T) {
		for _, c := range edgeSecrets() {
			t.Run(c.name, func(t *testing.T) { checkText(t, c.text(), c.want(), map[Kind]int{c.kind: 1}) })
		}
	})
	t.Run("should_leave_the_text_when_one_part_of_the_pattern_is_missing", func(t *testing.T) {
		for _, c := range edgePlain() {
			t.Run(c.name, func(t *testing.T) { checkText(t, c.text, c.text, nil) })
		}
	})
}
