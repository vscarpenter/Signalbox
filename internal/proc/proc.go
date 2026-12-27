// Package proc starts external programs, and is the only package that does. A
// source scan in its tests fails when another one imports os/exec.
//
// The programs are git and gh. Both can hang, print without end or start
// programs of their own, so every call has a deadline, a cap on each output
// and an environment that is built and not inherited:
//
//	path, err := proc.Find(proc.Git) // once, when the daemon starts
//	...
//	result, err := pools.GitPass.Run(ctx, proc.Spec{
//		Method: "version", Tool: proc.Git, Path: path,
//		Args: []string{"version"}, Dir: "/",
//		Timeout: 5 * time.Second, MaxStdout: 1 << 10, MaxStderr: 1 << 16,
//	})
//
// It knows nothing about the commands of git and gh. Which commands may run,
// and the flags that every other git command needs in a repository that is not
// trusted, belong to the packages that call it. It runs on Linux and macOS.
package proc

import (
	"errors"
	"path/filepath"
	"time"
)

// Spec describes one call of a program. Every field but GitEnv is required.
type Spec struct {
	Method string   // names the call in errors, such as "worktree list"
	Tool   Tool     // decides which variables the child gets
	Path   string   // the absolute path of the program, from Find
	Args   []string // the arguments, passed on as they are and never through a shell
	Dir    string   // the working directory, an absolute path
	// Timeout is the deadline, counted from the call. An earlier deadline of
	// the context wins.
	Timeout time.Duration
	// MaxStdout and MaxStderr are the most bytes that are kept of each output.
	MaxStdout, MaxStderr int
	GitEnv               GitEnv
}

// Result is what a child left behind. Beside an error it holds what there was
// until then.
type Result struct {
	ExitCode       int // -1 when a signal ended the child
	Stdout, Stderr []byte
	// Truncated says that an output passed its cap. The child was then killed,
	// so the other output can be incomplete as well.
	Truncated bool
}

// check refuses a call that must not start.
func (s Spec) check() error {
	reason := ""
	switch {
	case s.Method == "":
		reason = "no method name"
	case fixedVariables[s.Tool] == nil:
		reason = "unknown tool"
	case !filepath.IsAbs(s.Path):
		reason = "the tool path is not absolute"
	case len(s.Args) == 0:
		reason = "no arguments"
	case !filepath.IsAbs(s.Dir):
		reason = "the working directory is not absolute"
	case s.Timeout <= 0:
		reason = "no deadline"
	case s.MaxStdout <= 0 || s.MaxStderr <= 0:
		reason = "an output has no cap"
	case s.Tool != Git && s.GitEnv != GitEnv{}:
		reason = "a git variable for another tool"
	default:
		return nil
	}
	return s.failure(KindRefused, errors.New(reason))
}

func (s Spec) failure(kind Kind, cause error) *Error {
	return &Error{Method: s.Method, Kind: kind, cause: cause}
}
