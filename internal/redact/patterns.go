package redact

import (
	"encoding/base64"
	"math/bits"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// A rule is one row of the pattern table in section 9.4 of
// tasks/security-baseline/spec.md.
type rule struct {
	kind Kind
	// words are parts of the pattern in lower case. Every match holds at least
	// one of them, so a text that holds none has no match.
	words []string
	// pattern has the secret as its group 1. The rest of a match stays.
	pattern *regexp.Regexp
	// end returns where the secret ends whose group 1 is text[from:to]. The
	// backslashes in front of a quote belong to the quote, and in a string
	// inside a string no pattern can tell which quote is the closing one.
	end func(text string, from, to int) int
	// isSecret decides on a match by its value and the text behind the value.
	isSecret func(value, rest string) bool
	// skip says how many bytes of a value that is no secret the search may
	// pass over, because no secret can be found from there.
	skip func(value string) int
	// isLast keeps the rule back until a pass in which the rules before it
	// replaced nothing in the line. A match can take the name of the assignment
	// behind it, and such a rule must not take one that the others find.
	isLast bool
}

const (
	// secretName is a name that ends with a word for a secret, in any case.
	secretName = `(?i:[a-z0-9_.-]*(?:password|passwd|passphrase|secret|token|credentials?|` +
		`(?:api|access|secret|private|signing|encryption)[_.-]?key|secret_key_base))`
	// secretVariable is such a name as shells have it.
	secretVariable = `[A-Z0-9_]*(?:PASSWORD|PASSWD|PASSPHRASE|SECRET|TOKEN|CREDENTIALS?|` +
		`(?:API|ACCESS|SECRET|PRIVATE|SIGNING|ENCRYPTION)_?KEY|SECRET_KEY_BASE)`
	operator = `[ \t]*(?::=|=>|=|:)[ \t]*`
	// assigned is everything in front of a value.
	assigned = `\b` + secretName + `["']?` + operator
	// quote is a quote in a text that was put into another string: it has
	// backslashes in front, or is a single quote as a shell writes it inside
	// single quotes.
	quote            = `(?:'\\+''|\\*["'])`
	assignedInString = `\b` + secretName + quote + `?` + operator

	keyBlockLabel = `(?:[A-Z0-9]+ )*PRIVATE KEY(?: BLOCK)?-----`
)

// newRules returns the pattern table, in its order. Only the first rule may
// match a line feed: String runs the others on single lines.
func newRules() []rule {
	rules := append(append(shapeRules(), assignmentRules()...), lastRules()...)
	for i := range rules {
		if rules[i].end == nil {
			rules[i].end = func(_ string, _, to int) int { return to }
		}
		if rules[i].isSecret == nil {
			rules[i].isSecret = func(_, _ string) bool { return true }
		}
		if rules[i].skip == nil {
			rules[i].skip = func(string) int { return 0 }
		}
	}
	return rules
}

// shapeRules find a secret by its own shape or by the word in front of it.
func shapeRules() []rule {
	return []rule{
		{kind: KindPrivateKey, words: []string{"private key"},
			pattern: regexp.MustCompile(`(?s)(-----BEGIN ` + keyBlockLabel + `.*?(?:-----END ` + keyBlockLabel + `|\z))`)},
		{kind: KindURLPassword, words: []string{"://"},
			pattern: regexp.MustCompile("\\b[A-Za-z][A-Za-z0-9+.-]*://[^\\s/?#:@\"'`<>()$]*:([^\\s/?#@\"'`<>()$]+)@")},
		{kind: KindGitHubToken, words: []string{"ghp_", "gho_", "ghu_", "ghr_"},
			pattern: regexp.MustCompile(`\b(gh[pour]_[A-Za-z0-9_]{20,})`)},
		{kind: KindGitHubToken, words: []string{"ghs_"},
			pattern: regexp.MustCompile(`\b(ghs_[A-Za-z0-9_-]{20,}(?:\.[A-Za-z0-9_-]+)*)`)},
		{kind: KindGitHubToken, words: []string{"github_pat_"},
			pattern: regexp.MustCompile(`\b(github_pat_[A-Za-z0-9_]{20,})`)},
		{kind: KindSKKey, words: []string{"sk-"},
			pattern: regexp.MustCompile(`\b(sk-[A-Za-z0-9_-]{20,})`)},
		{kind: KindAWSAccessKeyID, words: []string{"akia", "asia"},
			pattern: regexp.MustCompile(`\b((?:AKIA|ASIA)[A-Z0-9]{16,})\b`)},
		{kind: KindJWT, words: []string{"eyj"},
			pattern: regexp.MustCompile(`\b(eyJ[A-Za-z0-9_-]{8,}(?:\.[A-Za-z0-9_-]*){2}(?:\.[A-Za-z0-9_-]+){0,2})`)},
		{kind: KindBearer, words: []string{"bearer"},
			pattern: regexp.MustCompile(`(?i)\bbearer[ \t]+([A-Za-z0-9._~+/-]{20,}=*)`)},
		{kind: KindBasic, words: []string{"basic"}, isSecret: isBasicCredential,
			pattern: regexp.MustCompile(`(?i)\bbasic[ \t]+([A-Za-z0-9+/]{8,}={0,2})`)},
	}
}

// nameWords returns the words of which every secret-like name holds one.
func nameWords() []string {
	return []string{"password", "passwd", "passphrase", "secret", "token", "credential", "key"}
}

// assignmentRules find a value by the name that it is assigned to.
func assignmentRules() []rule {
	names := nameWords()
	return []rule{
		{kind: KindAssignment, words: names, end: beforeQuote,
			pattern: regexp.MustCompile(`(?:\b` + secretVariable + `|--` + secretName + ")=([^\\s\"'`;&|()<>$]{6,})")},
		{kind: KindAssignment, words: names, end: beforeEscape,
			pattern: regexp.MustCompile(assigned + "\"([^\"`$\\r\\n]{6,})\"")},
		{kind: KindAssignment, words: names, end: beforeEscape,
			pattern: regexp.MustCompile(assigned + `'([^'\r\n]{6,})'`)},
		{kind: KindAssignment, words: names, isSecret: isUnquotedSecret, skip: lastName,
			pattern: regexp.MustCompile(assigned + `([A-Za-z0-9_+/=.~-]{8,})`)},
	}
}

// lastRules find a value by its name in a text that was put into another
// string, such as a JSON body in a shell command.
func lastRules() []rule {
	names := nameWords()
	return []rule{
		{kind: KindAssignment, words: names, end: closingQuote, isSecret: isQuotedSecret, isLast: true,
			pattern: regexp.MustCompile(assignedInString + quote + `()`)},
		{kind: KindAssignment, words: names, isSecret: isSecretInString, skip: lastName, isLast: true,
			pattern: regexp.MustCompile(assignedInString + `([A-Za-z0-9_+/=.~-]{8,})`)},
	}
}

// backslashes returns how many backslashes stand at the end of text.
func backslashes(text string) int {
	return len(text) - len(strings.TrimRight(text, `\`))
}

// beforeQuote takes the backslashes off a value without quotes that a quote
// follows. How many of them belong to the quote is unknown, so all stay.
func beforeQuote(text string, from, to int) int {
	if to < len(text) && (text[to] == '"' || text[to] == '\'') {
		return to - backslashes(text[from:to])
	}
	return to
}

// beforeEscape takes the backslash off a value between quotes that escapes the
// quote behind it. Two backslashes are one that the value holds itself, but
// backslashes alone are no value: they all belong to the quote.
func beforeEscape(text string, from, to int) int {
	run := backslashes(text[from:to])
	if run == to-from {
		return from
	}
	return to - run%2
}

// closingQuote returns where the value ends that begins at from, behind a
// quote. It returns from if no quote ends the value.
//
// Putting a text into a string doubles its backslashes, and a quote gets one
// more if the string needs that. So the number in front of the opening quote,
// opening, tells how a quote inside the value looks: it has opening+unit in
// front, and each backslash that the value holds itself adds 2*unit. With any
// other number a quote ends the value, or the string around it.
func closingQuote(text string, from, _ int) int {
	// Between single quotes a shell knows no escapes. For an apostrophe it ends
	// the string, writes a quote and begins the string again.
	const apostrophe = `'\''`
	opening := backslashes(text[:from-1])
	unit := 1 << bits.Len(uint(opening))
	// The search stops at a command that a shell could run, so that it stays
	// readable for the person who approves it. Between single quotes without a
	// backslash it goes on: a shell runs none there, unless they stand inside
	// double quotes or a here-document, and that is not followed here.
	const inString, outside = "\r\n", "\r\n$`"
	stops := outside
	if text[from-1] == '\'' && opening == 0 {
		stops = inString
	}
	// In front of the opening quote stands an operator. If a quote stands there,
	// the opening one is itself the end of an apostrophe.
	isPlain := stops == inString && text[from-2] != '\''
	i, end, escaped, run := from, from, from, 0
	for ; i < len(text) && strings.IndexByte(stops, text[i]) < 0; i++ {
		if text[i] == '\\' {
			run++
			continue
		}
		if text[i] == text[from-1] {
			more := (run - opening) % (2 * unit)
			switch {
			case isPlain && strings.HasPrefix(text[i:], apostrophe):
				end, i = i, i+len(apostrophe)-1
			case more == 0:
				return i - opening
			case more == unit:
				// A shell ends a string in single quotes here. What stands behind
				// can be a command, also behind an apostrophe.
				end, stops = i-opening-unit, outside
				escaped = end
			default:
				return i - run
			}
		}
		run = 0
	}
	if i < len(text) && (text[i] == '$' || text[i] == '`') {
		// Not in front of an apostrophe: the next pass would no longer see the
		// quote with the backslash, and would go on over the command.
		return escaped
	}
	return end
}

// between matches the text between two strings. The first one can end with a
// name and a colon. Its closing quote then looks like the opening one of a value.
var between = regexp.MustCompile(`^(?:[\s,:;()\[\]{}]|\\+[nrt])*$`)

func isQuotedSecret(value, _ string) bool {
	return utf8.RuneCountInString(value) >= 6 && !between.MatchString(value)
}

// isBasicCredential accepts what decodes to a user name, a colon and a
// password. The padding is cut off first, so a wrong one saves nothing.
func isBasicCredential(value, _ string) bool {
	decoded, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(value, "="))
	return err == nil && utf8.Valid(decoded) && strings.Contains(string(decoded), ":")
}

// isUnquotedSecret keeps ordinary words: a value without quotes counts only if
// it holds a digit and ends where a value ends.
func isUnquotedSecret(value, rest string) bool {
	return hasDigit(value) && (rest == "" || strings.IndexByte(" \t\r\n,;\"'}])&", rest[0]) >= 0)
}

// isSecretInString also takes a value that ends at a backslash, or at the
// marker: a token stood there, glued to the value.
func isSecretInString(value, rest string) bool {
	return isUnquotedSecret(value, rest) ||
		hasDigit(value) && (strings.HasPrefix(rest, `\`) || strings.HasPrefix(rest, Marker))
}

func hasDigit(value string) bool { return strings.ContainsAny(value, "0123456789") }

// lastName returns where the last name in an unquoted value begins that is no
// secret. A value that begins before it, behind another name, ends where this
// one ends. So it is no secret for the same reason: it has no digit either, or
// the same character behind it. Without the skip, a chain such as
// "token=token=token=" would be read again from each of its names.
func lastName(value string) int {
	return strings.LastIndexAny(value[:len(value)-1], "+/=~") + 1
}

// rulesFor returns the rules that can match text. One look is enough for all
// passes: a replacement puts the marker between two parts of the text, and no
// word holds a bracket or stands in the marker.
func rulesFor(text string, rules []rule) []rule {
	// A pattern that ignores case takes U+017F for an "s" and U+212A for a "k".
	// ToLower turns only the second one into the letter.
	lower := strings.ReplaceAll(strings.ToLower(text), "\u017f", "s")
	var possible []rule
	for _, rule := range rules {
		if slices.ContainsFunc(rule.words, func(word string) bool { return strings.Contains(lower, word) }) {
			possible = append(possible, rule)
		}
	}
	return possible
}

// replace returns text with every secret of the rule replaced by the marker,
// and how many there were.
//
// A value that is no secret does not end the search: it goes on inside the
// value, where a second name can stand with a secret behind it. The pattern
// then sees the rest of the text alone, and "\b" means the same there as in
// the whole text: in front of a value is never a word character, and behind a
// replaced one never a character that begins a match of the same pattern.
func (r rule) replace(text string) (string, int) {
	var out strings.Builder
	found, copied, at := 0, 0, 0
	for {
		match := r.pattern.FindStringSubmatchIndex(text[at:])
		if match == nil {
			break
		}
		from := at + match[2]
		to := r.end(text, from, at+match[3])
		value := text[from:to]
		if value == Marker || value == "" {
			at = from
			continue
		}
		if !r.isSecret(value, text[to:]) {
			at = from + r.skip(value)
			continue
		}
		out.WriteString(text[copied:from])
		out.WriteString(Marker)
		found, copied, at = found+1, to, to
	}
	if found == 0 {
		return text, 0
	}
	out.WriteString(text[copied:])
	return out.String(), found
}
