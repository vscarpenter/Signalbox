// Package redact replaces secrets in text by the marker "[REDACTED]". Every
// text that an agent, a runner or an operator supplies passes through it
// before it is stored, published or logged.
//
//	redactor := redact.New()
//	text, report := redactor.String(note)
//
// The filter is best-effort. It knows an explicit list of patterns: private
// key blocks, passwords in URLs, the tokens of GitHub, keys that begin with
// "sk-", AWS access key ids, JSON web tokens, Bearer and Basic credentials,
// and values that are assigned to a name such as "password" or "api_key". It
// does not guess: there is no entropy detection, so a secret without one of
// these shapes stays. The names of JSON members are not redacted either.
//
// The patterns, their order and the rules around them are section 9 of
// tasks/security-baseline/spec.md, which also lists what they do not find. A
// value whose format the daemon checks, such as a commit SHA, an id or a
// branch name, must not go through the filter: two values that something
// compares could both become the marker.
//
// A replaced text is gone. The package keeps no copy of it, and its errors
// repeat nothing of what they were given.
package redact

import "strings"

// Marker stands in the place of every secret.
const Marker = "[REDACTED]"

// maxPasses is how often the list runs over one line at most.
const maxPasses = 5

// Kind names what a pattern looks for.
type Kind string

// The kinds of the pattern list.
const (
	KindPrivateKey     Kind = "private_key"
	KindURLPassword    Kind = "url_password"
	KindGitHubToken    Kind = "github_token"
	KindSKKey          Kind = "sk_key"
	KindAWSAccessKeyID Kind = "aws_access_key_id"
	KindJWT            Kind = "jwt"
	KindBearer         Kind = "bearer"
	KindBasic          Kind = "basic"
	KindAssignment     Kind = "assignment"
)

// A Report says what the filter replaced. It holds nothing of the text. The
// zero Report means that nothing was replaced.
type Report struct {
	// Counts has the number of replaced matches by kind, over all passes.
	Counts map[Kind]int
	// RanOut says that the last allowed pass over a line still replaced
	// something. Each such line is then the marker, and the others stay.
	RanOut bool
}

func (r *Report) add(kind Kind, n int) {
	if n == 0 {
		return
	}
	if r.Counts == nil {
		r.Counts = make(map[Kind]int)
	}
	r.Counts[kind] += n
}

// A Redactor holds the compiled pattern list. It never changes, so any number
// of goroutines may use one Redactor. Only New makes a usable one: every method
// of another one panics.
type Redactor struct {
	rules []rule
}

// New compiles the pattern list. A process needs one Redactor.
func New() *Redactor {
	return &Redactor{rules: newRules()}
}

// check panics if New did not make r. Without a pattern the filter would return
// every secret with an empty report, and a caller that forgot to set a field
// would store them. A panic shows at the first text, whatever the text is.
func (r *Redactor) check() {
	if r == nil || len(r.rules) == 0 {
		panic("redact: this Redactor was not made by redact.New")
	}
}

// String returns text with every secret replaced by the marker. Bytes that are
// not UTF-8 are replaced by U+FFFD first, so the result is always valid UTF-8.
//
// Key blocks span lines and are replaced first. Then each line is filtered on
// its own, so that lines which have nothing to do with each other do not use up
// one another's passes. No other pattern matches a line feed, and no replacement
// in a line makes the begin line of a key block, so this finds what a filter of
// the whole text finds. Section 9.3 of the area spec has the reasons in full.
//
// The filter is slow: 128 KiB can take seconds. A caller sets a limit on every
// text that somebody else sends, before the filter.
func (r *Redactor) String(text string) (string, Report) {
	r.check()
	text = strings.ToValidUTF8(text, "\uFFFD")
	var report Report
	rules := rulesFor(text, r.rules)
	if len(rules) > 0 && rules[0].kind == KindPrivateKey {
		next, n := rules[0].replace(text)
		report.add(KindPrivateKey, n)
		text, rules = next, rules[1:]
	}
	if len(rules) == 0 {
		return text, report
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = settle(line, rulesFor(line, rules), &report)
	}
	return strings.Join(lines, "\n"), report
}

// settle returns line with every secret replaced by the marker.
//
// The list runs again after a pass that replaced something, because a
// replacement can take away the character that kept an earlier pattern from
// matching. If the last allowed pass still replaced something, the result is
// the marker alone. So filtering a filtered line changes and counts nothing.
func settle(line string, rules []rule, report *Report) string {
	for range maxPasses {
		replaced := false
		for _, rule := range rules {
			if rule.isLast && replaced {
				break
			}
			next, n := rule.replace(line)
			report.add(rule.kind, n)
			line, replaced = next, replaced || n > 0
		}
		if !replaced {
			return line
		}
	}
	report.RanOut = true
	return Marker
}
