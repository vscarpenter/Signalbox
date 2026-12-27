// Package ghrun runs the GitHub CLI, and is the only package that does. A scan
// in its tests fails when another one starts gh.
//
// It has one method for each command of section 6.3 of tasks/collectors/spec.md,
// and all of them only read. The repository comes from an Identity and is named
// in every call, and never comes from a directory or a variable. No method takes
// an argument of gh. The operator's own configuration of gh stays in force.
//
// gh uses its own credential store. This package never reads, passes or keeps a
// token, and no error of it repeats what gh printed.
package ghrun

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/vscarpenter/Signalbox/internal/proc"
)

// Options are the values of section 5.1 of tasks/collectors/spec.md that a call
// of gh needs.
type Options struct {
	Dir                string        // where gh runs: the data directory, never a repository
	Timeout            time.Duration // of each call, the wait for a place in the pool included
	MaxOutputBytes     int
	MaxErrorBytes      int
	OpenListLimit      int // pull requests in the open list
	MergedListLimit    int // pull requests in the merged list
	RequiredQueryPulls int // pull requests in one query for required checks
}

// DefaultOptions returns the options for a data directory, an absolute path.
func DefaultOptions(dir string) Options {
	return Options{
		Dir: dir, Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20, MaxErrorBytes: 64 << 10,
		OpenListLimit: 100, MergedListLimit: 100, RequiredQueryPulls: 10,
	}
}

// Runner starts gh. Its methods can be called at the same time.
type Runner struct {
	run     func(context.Context, proc.Spec) (proc.Result, error)
	find    func() (string, error)
	options Options
	path    atomic.Value // the string that the last probe found, or ""
}

// New returns a Runner that takes its places from pool, which is the pool
// GitHub of proc.Pools.
func New(pool proc.Pool, options Options) *Runner {
	find := func() (string, error) { return proc.Find(proc.GitHubCLI) }
	return &Runner{run: pool.Run, find: find, options: options}
}

// call runs one command of gh about repo and hands what it printed and its exit
// code to read, which says in words of this package what is wrong with it.
//
// The answer decides and not the exit code: gh can end with a failure and have
// printed a whole answer. But where the answer says that there is nothing, a gh
// that failed may not have been able to look.
func (r *Runner) call(ctx context.Context, method string, repo Identity, args []string, read func([]byte, int) error) error {
	fail := func(kind Kind, cause error) error { return &Error{Method: method, Kind: kind, cause: cause} }
	path, _ := r.path.Load().(string)
	switch {
	case repo == Identity{}:
		return fail(KindRefused, errors.New("the repository has no identity"))
	case path == "":
		return fail(KindRefused, errors.New("no probe has found gh"))
	}
	result, err := r.run(ctx, proc.Spec{
		Method: method, Tool: proc.GitHubCLI, Path: path, Args: args, Dir: r.options.Dir,
		Timeout: r.options.Timeout, MaxStdout: r.options.MaxOutputBytes, MaxStderr: r.options.MaxErrorBytes,
	})
	exit, ended := errors.AsType[*proc.Error](err)
	if err != nil && !(ended && exit.Kind == proc.KindExitCode) {
		return fail(KindFailed, err)
	}

	problem := read(result.Stdout, result.ExitCode)
	switch {
	case problem == nil:
		return nil
	case saysRateLimit(result.Stderr):
		return fail(KindRateLimited, err)
	case err != nil:
		return fail(KindFailed, err)
	}
	return fail(KindUnreadable, problem)
}

// saysRateLimit looks for the words that GitHub uses for its limits. An
// Enterprise host whose limits are off says so with the same words. Nothing else
// is ever taken from standard error, because it could hold a token.
func saysRateLimit(stderr []byte) bool {
	text := bytes.ReplaceAll(bytes.ToLower(stderr), []byte("rate limiting is not enabled"), nil)
	return bytes.Contains(text, []byte("rate limit"))
}
