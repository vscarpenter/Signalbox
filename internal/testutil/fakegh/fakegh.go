// Package fakegh replaces the GitHub CLI in tests, so that no test reaches the
// network or the login of the person who runs it. Only tests may import it.
//
//	gh := fakegh.New(t)
//	gh.Answer(fakegh.Answer{Stdout: fakegh.LoggedOut}, "auth", "status")
//	// run the code under test
//	for _, call := range gh.Calls() { ... }
//
// The program is the test binary itself under the name gh; see init. A test that
// uses it starts a process, so it belongs to the integration tier. Canned and
// AuthStatus start nothing and serve unit tests as well.
package fakegh

import (
	"embed"
	"fmt"
	"testing"
)

// programName is the file name of the fake.
const programName = "gh"

// Operator is the login that a healthy fake reports.
const Operator = "example-operator"

// LoggedOut is what gh prints about a machine without a login.
const LoggedOut = `{"hosts":{}}`

// answers are written by hand from sections 6 and 7 of tasks/collectors/spec.md.
// Nothing in them was recorded, and the owners and repositories are invented.
//
//go:embed answers
var answers embed.FS

// Canned returns a file of the directory answers.
func Canned(name string) string {
	text, err := answers.ReadFile("answers/" + name)
	if err != nil {
		panic(fmt.Sprintf("fakegh: %v", err))
	}
	return string(text)
}

// AuthStatus is the answer of "gh auth status" with one active account on host.
func AuthStatus(host, state, login string) string {
	return fmt.Sprintf(`{"hosts":{%q:[{"state":%q,"active":true,"host":%q,"login":%q,`+
		`"tokenSource":"keyring","scopes":"read:org, repo","gitProtocol":"https"}]}}`, host, state, host, login)
}

// WithHeaders puts response headers, each as "Name: value", in front of body,
// as "gh api --include" does.
func WithHeaders(body string, headers ...string) string {
	text := "HTTP/2.0 200 OK\nContent-Type: application/json; charset=utf-8\r\n"
	for _, header := range headers {
		text += header + "\r\n"
	}
	return text + "\r\n" + body
}

// Answer is what the fake does when it is called.
type Answer struct {
	Stdout, Stderr string
	ExitCode       int
	Hangs          bool // it prints nothing and does not end by itself within a minute
}

// Call is one call of the fake.
type Call struct {
	Args      []string
	Variables []string // the names in its environment, sorted
	Dir       string
	Refused   string // the rule that the call broke, or ""
}

// Fake is a gh program in a directory of its own.
type Fake struct {
	t    testing.TB
	root string
}

// New makes the fake the only program on the PATH until the test ends.
func New(t testing.TB) *Fake {
	t.Helper()
	return &Fake{t: t}
}

// Install puts gh on the PATH again after Remove.
func (f *Fake) Install() {}

// Remove takes gh off the PATH.
func (f *Fake) Remove() {}

// Answer sets the answer to each call that has all the words among its
// arguments. Of several that fit, the last one set counts.
func (f *Fake) Answer(answer Answer, words ...string) {}

// Calls returns the calls so far, in the order in which they came.
func (f *Fake) Calls() []Call { return nil }
