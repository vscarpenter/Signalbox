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
	"bytes"
	"embed"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
	account := map[string]any{
		"state": state, "active": true, "host": host, "login": login,
		"tokenSource": "keyring", "scopes": "read:org, repo", "gitProtocol": "https",
	}
	text, err := json.Marshal(map[string]any{"hosts": map[string]any{host: []any{account}}})
	if err != nil {
		panic(fmt.Sprintf("fakegh: %v", err))
	}
	return string(text)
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
	root string     // has the program in bin, and the files that the program reads and writes
	set  []scripted // what Answer was called with
}

// New makes the fake the only program on the PATH until the test ends, and
// moves the configuration of gh into the temporary directory of the test. A
// call that the fake refuses fails the test, also when the code under test
// ignored the error.
//
// The variables belong to the process, so a parallel test cannot call New. A
// test that needs git too builds its git fixture first.
func New(t testing.TB) *Fake {
	t.Helper()
	f := &Fake{t: t, root: t.TempDir()}
	for name, dir := range map[string]string{
		"PATH": "bin", "HOME": "home", "XDG_CONFIG_HOME": "config", "GH_CONFIG_DIR": "gh",
	} {
		dir = filepath.Join(f.root, dir)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatalf("fakegh: %v", err)
		}
		t.Setenv(name, dir)
	}
	// The last two lead to the keyring, which can hold the token of a real gh.
	for _, name := range append([]string{"GH_HOST", "GH_REPO", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"},
		tokenVariables...) {
		t.Setenv(name, "") // brings the value back when the test ends
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("fakegh: %v", err)
		}
	}
	f.Install()
	t.Cleanup(f.reportRefused)
	return f
}

func (f *Fake) reportRefused() {
	f.t.Helper()
	for _, call := range f.Calls() {
		if call.Refused != "" {
			f.t.Errorf("fakegh refused gh %q: %s", call.Args, call.Refused)
		}
	}
}

func (f *Fake) program() string { return filepath.Join(f.root, "bin", programName) }

// Install puts gh on the PATH again after Remove.
func (f *Fake) Install() {
	f.t.Helper()
	testBinary, err := os.Executable()
	if err != nil {
		f.t.Fatalf("fakegh: %v", err)
	}
	if err := os.Symlink(testBinary, f.program()); err != nil {
		f.t.Fatalf("fakegh: %v", err)
	}
}

// Remove takes gh off the PATH.
func (f *Fake) Remove() {
	f.t.Helper()
	if err := os.Remove(f.program()); err != nil {
		f.t.Fatalf("fakegh: %v", err)
	}
}

// Answer sets the answer to each call that has all the words among its
// arguments. Of several that fit, the last one set counts.
func (f *Fake) Answer(answer Answer, words ...string) {
	f.t.Helper()
	f.set = append(f.set, scripted{Words: words, Answer: answer})
	data, err := json.Marshal(f.set)
	if err != nil {
		f.t.Fatalf("fakegh: %v", err)
	}
	// A rename, so that a call that runs now reads a whole file.
	draft := answersFile(f.root) + ".new"
	if err := errors.Join(os.WriteFile(draft, data, 0o600), os.Rename(draft, answersFile(f.root))); err != nil {
		f.t.Fatalf("fakegh: %v", err)
	}
}

// Calls returns the calls so far, in the order in which they came.
func (f *Fake) Calls() []Call {
	f.t.Helper()
	data, err := os.ReadFile(callsFile(f.root))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		f.t.Fatalf("fakegh: %v", err)
	}
	var calls []Call
	for line := range bytes.Lines(data) {
		var call Call
		if err := json.Unmarshal(line, &call); err != nil {
			f.t.Fatalf("fakegh: %v", err)
		}
		calls = append(calls, call)
	}
	return calls
}
