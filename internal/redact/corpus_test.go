package redact

import (
	"encoding/base64"
	"strings"
	"testing"
)

// The corpus mirrors the examples of section 9.4 of
// tasks/security-baseline/spec.md. No text in it may look like a secret in
// this file, so each one is put together at run time from short parts. A
// failure names the case and never prints its text.

// Words that make a text look like a secret, in two parts each.
const (
	password = "pass" + "word"
	token    = "tok" + "en"
	apiKey   = "api" + "_key"
	keyLabel = "PRIVATE" + " KEY"
	word     = "sword" + "fish"

	lowerAndDigits = "k3m9x2q7w5z8"
	mixed          = "aB3dE6gH9jK2mN5pQ8"
	upperAndDigits = "Q7W2E9R4T6Y1"
)

// chars returns n characters, taken from set again and again.
func chars(set string, n int) string {
	return strings.Repeat(set, n/len(set)+1)[:n]
}

// secretCase is a text with one secret in it.
type secretCase struct {
	name                string
	kind                Kind
	front, secret, back string
}

func (c secretCase) text() string { return c.front + c.secret + c.back }
func (c secretCase) want() string { return c.front + Marker + c.back }

// plainCase is a text that only resembles a secret of its kind. A case
// without a kind resembles no kind in particular.
type plainCase struct {
	name string
	kind Kind
	text string
}

func keyBlock(label, lineEnd string) string {
	line := chars(mixed+"+/", 64)
	return "-----BEGIN " + label + keyLabel + "-----" + lineEnd + line + lineEnd +
		"-----END " + label + keyLabel + "-----"
}

func jsonWebToken() string {
	encode := base64.RawURLEncoding.EncodeToString
	return encode([]byte(`{"alg":"none"}`)) + "." + encode([]byte(`{"sub":"demo"}`)) + "." + chars(mixed, 43)
}

// basicCredential encodes a user name, a colon and a password of n characters.
// Seven give a text with two "=" at its end, six one with none.
func basicCredential(n int) string {
	return base64.StdEncoding.EncodeToString([]byte("demo1:" + chars(lowerAndDigits, n)))
}

func secretCases() []secretCase {
	cases := append(append(blockAndURLCases(), prefixCases()...), headerCases()...)
	return append(append(cases, assignmentCases()...), escapedCases()...)
}

func blockAndURLCases() []secretCase {
	var cases []secretCase
	for _, label := range []string{"", "RSA ", "EC ", "OPENSSH ", "ENCRYPTED "} {
		cases = append(cases, secretCase{"key block, label " + label, KindPrivateKey, "", keyBlock(label, "\n"), "\nok"})
	}
	return append(cases,
		secretCase{"key block with line ends as two characters", KindPrivateKey, "cat key: ", keyBlock("RSA ", `\n`), " done"},
		secretCase{"key block without its end line", KindPrivateKey, "x ", strings.Split(keyBlock("EC ", "\n"), "\n-----END")[0], ""},
		secretCase{"key block of PGP", KindPrivateKey, "", strings.ReplaceAll(keyBlock("PGP ", "\n"), keyLabel, keyLabel+" BLOCK"), "."},
		secretCase{"password in a URL", KindURLPassword, "postgres://demo:", word[:6], "@db.example/app"},
		secretCase{"password in a URL without a user name", KindURLPassword, "redis://:", word, "@cache.example"},
	)
}

func prefixCases() []secretCase {
	var cases []secretCase
	for _, prefix := range []string{"ghp_", "github_" + "pat_", "gho_", "ghu_", "ghs_", "ghr_"} {
		cases = append(cases,
			secretCase{prefix + " and 20 characters", KindGitHubToken, "use ", prefix + chars(mixed, 20), " here"},
			secretCase{prefix + " and 36 characters", KindGitHubToken, "(", prefix + chars(mixed, 36), ")"},
		)
	}
	return append(cases,
		secretCase{"ghs_ with a number and a JSON web token", KindGitHubToken, "=", "ghs_" + "1234567_" + jsonWebToken(), "\n"},
		secretCase{"sk- and 20 characters", KindSKKey, "key ", "sk-" + chars(mixed, 20), ";"},
		secretCase{"sk-proj- and 48 characters", KindSKKey, "", "sk-" + "proj-" + chars(mixed, 48), ""},
		secretCase{"AKIA and 16 characters", KindAWSAccessKeyID, "id ", "AK" + "IA" + chars(upperAndDigits, 16), "."},
		secretCase{"ASIA and 16 characters", KindAWSAccessKeyID, "id ", "AS" + "IA" + chars(upperAndDigits, 16), ", ok"},
		secretCase{"JSON web token", KindJWT, "got ", jsonWebToken(), " back"},
	)
}

func headerCases() []secretCase {
	padded := basicCredential(7)
	return []secretCase{
		{"bearer with 26 characters", KindBearer, "Authorization: Bearer ", chars(mixed, 26), "\n"},
		{"bearer in lower case with 40 characters", KindBearer, "authorization: bearer ", chars(mixed+"-._~+/", 40), "'"},
		{"basic without padding", KindBasic, "Authorization: Basic ", basicCredential(6), "\n"},
		{"basic with padding", KindBasic, "Authorization: Basic ", padded, "\n"},
		{"basic with padding left out", KindBasic, "Authorization: Basic ", strings.TrimRight(padded, "="), " ok"},
	}
}

func assignmentCases() []secretCase {
	return []secretCase{
		{"shell variable", KindAssignment, "DB_" + strings.ToUpper(password) + "=", word, " make"},
		{"flag", KindAssignment, "deploy --" + password + "=", word, " --now"},
		{"double quotes", KindAssignment, `"` + password + `": "`, "correct " + word, `", "a": 1`},
		{"single quotes", KindAssignment, "client" + "Secret = '", word + "$1", "';"},
		{"unquoted", KindAssignment, apiKey + ": ", chars(lowerAndDigits, 14), "\n"},
	}
}

func plainCases() []plainCase {
	upperToken := strings.ToUpper(token)
	cases := []plainCase{
		{"private key in prose", KindPrivateKey, "The private key stays on the build host."},
		{"port behind a user name", KindURLPassword, "ssh://git@github.com:22/a/b"},
		{"port, then an at sign", KindURLPassword, "https://example.com:443/@user"},
		{"task id", KindSKKey, "task-17"},
		{"risk level", KindSKKey, "risk-high"},
		{"disk usage", KindSKKey, "disk-usage"},
		{"branch name", KindSKKey, "feature/task-123"},
		{"sk- glued to a word", KindSKKey, "ta" + "sk-" + chars(mixed, 30)},
		{"sk- and 19 characters", KindSKKey, "sk-" + chars(mixed, 19)},
		{"AKIA and 4 characters", KindAWSAccessKeyID, "AK" + "IA" + "Q7W2"},
		{"AKIA and 15 characters", KindAWSAccessKeyID, "AK" + "IA" + chars(upperAndDigits, 15)},
		{"base64url text without dots", KindJWT, strings.Split(jsonWebToken(), ".")[0]},
		{"the word Bearer", KindBearer, "The word Bearer in prose, Bearer authentication is used"},
		{"bearer and 19 characters", KindBearer, "Bearer " + chars(mixed, 19)},
		{"the word Basic", KindBasic, "Basic authentication and basic functionality"},
		{"a type", KindAssignment, password + ": string"},
		{"a call", KindAssignment, token + ": getToken()"},
		{"a number of tokens", KindAssignment, "max_" + token + "s=4096"},
		{"a variable", KindAssignment, upperToken + "=$OTHER"},
		{"a switch", KindAssignment, "DEBUG_" + upperToken + "=true"},
		{"a value without a digit", KindAssignment, password + ": " + word},
		{"a SHA", "", chars("0123456789abcdef", 40)},
		{"a UUID", "", "01a2b32f-2d92-7000-8000-000000000002"},
		{"an id of the contract", "", "task_01a2b32f-2d92-7000-8000-000000000002"},
		{"a base64 image", "", "data:image/png;base64," + chars("iVBORw0KGgoAAAANSUhEUg+/", 200) + "=="},
		{"the marker", "", Marker},
	}
	for _, prefix := range []string{"ghp_", "github_" + "pat_", "gho_", "ghu_", "ghs_", "ghr_"} {
		cases = append(cases,
			plainCase{prefix + " and 5 characters", KindGitHubToken, prefix + chars(mixed, 5)},
			plainCase{prefix + " and 19 characters", KindGitHubToken, prefix + chars(mixed, 19)},
		)
	}
	return cases
}

// familyA has an assignment inside the user name or the password of a URL. The
// first pass takes away the character that kept the URL from matching.
func familyA() []string {
	const host = "@host.example"
	return []string{
		"https://user:--" + password + "=abc/defg;" + host,
		"https://user:" + token + "=abc/defg1," + host,
		"https://user:DB_" + strings.ToUpper(password) + "=abc?defg&h" + host,
		"https://--" + token + "=abc/defgh;i:jk" + host,
	}
}

// familyB has a value in single quotes inside a value in double quotes.
func familyB() []string {
	return []string{
		password + `: "` + token + `='ab$cdef' ok"`,
		apiKey + ` = "` + password + "='ab`cdef' ok\"",
	}
}

// familyC nests short URLs. Each level needs one pass more.
func familyC(levels int) string {
	text := "a://:;--" + password + "=abc/defg;@h"
	for range levels - 1 {
		text = "a://:;" + strings.ToUpper(token) + "=" + text + ";@h"
	}
	return text
}

func TestCorpus(t *testing.T) {
	t.Run("should_have_a_positive_and_a_negative_case_when_a_kind_is_in_the_list", func(t *testing.T) {
		positive, negative := map[Kind]bool{}, map[Kind]bool{}
		for _, c := range secretCases() {
			positive[c.kind] = true
		}
		for _, c := range plainCases() {
			negative[c.kind] = true
		}
		if len(redactor.rules) != 16 {
			t.Errorf("the list has %d patterns, want the 16 of the area spec", len(redactor.rules))
		}
		for _, r := range redactor.rules {
			if !positive[r.kind] || !negative[r.kind] {
				t.Errorf("kind %s: positive case %v, negative case %v, want both", r.kind, positive[r.kind], negative[r.kind])
			}
		}
	})
}
