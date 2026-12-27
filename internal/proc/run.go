package proc

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// waitDelay is how long Run waits for the outputs of a child to end after its
// process group was killed. A grandchild that left the group survives the kill
// and can hold them open.
//
// This is not exec.Cmd.WaitDelay, because Cmd.Wait then returns only after the
// wait for the outputs. The group has to be killed before that: once the child
// was collected, the system may give the id of an empty group to a new one.
const waitDelay = 2 * time.Second

// Run starts the program of spec, waits for it and returns what it printed.
// The error is an *Error. Whatever happens, the process group of the child is
// killed before Run returns.
func Run(ctx context.Context, spec Spec) (Result, error) {
	if err := spec.check(); err != nil {
		return Result{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, spec.Timeout)
	defer cancel()

	cmd := newCommand(ctx, spec)
	killed := false
	cmd.Cancel = func() error {
		err := cmd.Process.Kill()
		killed = err == nil
		return err
	}
	stdout, stderr, err := start(cmd)
	if err != nil {
		return Result{}, spec.startError(ctx, err)
	}
	var reading sync.WaitGroup
	reading.Go(func() { stdout.read(spec.MaxStdout, cancel) })
	reading.Go(func() { stderr.read(spec.MaxStderr, cancel) })

	err = cmd.Wait()
	killGroup(cmd.Process.Pid)
	stdout.endWithin(waitDelay)
	stderr.endWithin(waitDelay)
	reading.Wait()

	result := Result{
		ExitCode: cmd.ProcessState.ExitCode(), Stdout: stdout.kept, Stderr: stderr.kept,
		Truncated: stdout.truncated || stderr.truncated,
	}
	switch {
	case result.Truncated:
		return result, spec.failure(KindTruncated, nil)
	case killed:
		return result, spec.stopped(ctx)
	}
	return result, spec.endError(err, errors.Join(stdout.err, stderr.err))
}

// newCommand prepares the program of spec as the leader of a process group of
// its own. It sets no Stdin, which gives the program the null device.
func newCommand(ctx context.Context, spec Spec) *exec.Cmd {
	cmd := exec.CommandContext(ctx, spec.Path, spec.Args...)
	cmd.Dir, cmd.Env = spec.Dir, environment(spec, os.LookupEnv)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

// killGroup kills every process of the group that the child with this process
// id leads or led. A group with no process left is no error.
func killGroup(id int) { _ = syscall.Kill(-id, syscall.SIGKILL) }

// start starts cmd with a pipe for each output.
func start(cmd *exec.Cmd) (stdout, stderr *output, err error) {
	fromStdout, toStdout, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	defer toStdout.Close() // the child has its own copy
	fromStderr, toStderr, err := os.Pipe()
	if err != nil {
		fromStdout.Close()
		return nil, nil, err
	}
	defer toStderr.Close()

	cmd.Stdout, cmd.Stderr = toStdout, toStderr
	if err := cmd.Start(); err != nil {
		fromStdout.Close()
		fromStderr.Close()
		return nil, nil, err
	}
	return &output{pipe: fromStdout}, &output{pipe: fromStderr}, nil
}

// output is one output of a child, and the first bytes that came out of it.
type output struct {
	pipe      *os.File
	kept      []byte
	truncated bool
	err       error // why reading stopped before the end
}

// read keeps the bytes up to limit. It calls full when there are more, which
// ends the context of the call and so the child.
func (o *output) read(limit int, full func()) {
	defer o.pipe.Close()
	// One byte above the limit tells an output that goes on from one that ends
	// there. The minimum keeps that sum from overflowing.
	atMost := int64(min(limit, math.MaxInt-1)) + 1
	o.kept, o.err = io.ReadAll(io.LimitReader(o.pipe, atMost))
	if len(o.kept) > limit {
		o.kept, o.truncated = o.kept[:limit], true
		full()
	}
}

// endWithin makes read give up after d. What is in the pipe by then is read.
func (o *output) endWithin(d time.Duration) {
	// It fails only when read has closed the pipe already. The system clock is
	// right here also in a test, because the pipe knows no other.
	_ = o.pipe.SetReadDeadline(clock.System().Now().Add(d))
}

// stopped is the error of a call whose context ended first.
func (s Spec) stopped(ctx context.Context) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return s.failure(KindTimedOut, ctx.Err())
	}
	return s.failure(KindCanceled, ctx.Err())
}

// startError keeps only the number of the system's error, because the rest of
// err holds paths.
func (s Spec) startError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return s.stopped(ctx)
	}
	var cause error
	if number, ok := errors.AsType[syscall.Errno](err); ok {
		cause = number
	}
	// A missing working directory gives the same number as a missing program.
	if _, err := os.Stat(s.Path); errors.Is(err, fs.ErrNotExist) {
		return s.failure(KindToolMissing, cause)
	}
	return s.failure(KindNotStarted, cause)
}

// endError is the error of a child that ended by itself, if there is one.
func (s Spec) endError(waitErr, readErr error) error {
	if exit, ok := errors.AsType[*exec.ExitError](waitErr); ok {
		failure := s.failure(KindExitCode, nil)
		failure.ExitCode = exit.ExitCode()
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			failure.Signal = status.Signal()
		}
		return failure
	}
	if waitErr != nil || readErr != nil {
		// The child ended well, but its output did not end within waitDelay. It
		// may lack something, so this is no success.
		return s.failure(KindTimedOut, context.DeadlineExceeded)
	}
	return nil
}
