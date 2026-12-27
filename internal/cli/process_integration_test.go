//go:build integration

package cli

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

// panicChildEnv, when set, tells TestPanicInARealProcess that it is the
// child half.
const panicChildEnv = "SIGNALBOX_TEST_PANIC_CHILD"

// TestPanicInARealProcess checks the report of a panic where a buffer cannot:
// on the real stderr of a process. debug.PrintStack and the log package write
// to os.Stderr itself, so a stack trace added that way never passes through
// the writer that TestRun hands to run.
//
// No real command panics, so the test runs its own test binary a second time.
// That child calls run with a panicking command and the real streams, the way
// main calls Run.
func TestPanicInARealProcess(t *testing.T) {
	if os.Getenv(panicChildEnv) != "" {
		if code := run([]string{"boom"}, os.Stdout, os.Stderr, panicking("kaboom")); code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
		return
	}

	t.Run("should_print_one_line_and_no_stack_trace_on_the_real_stderr_when_a_command_panics", func(t *testing.T) {
		exe, err := os.Executable()
		if err != nil {
			t.Fatalf("find the test binary: %v", err)
		}
		var stdout, stderr bytes.Buffer
		cmd := exec.Command(exe, "-test.run=^TestPanicInARealProcess$")
		// GORACE: a binary built with -race sleeps for a second before it
		// exits, to give late reports time to appear. The child has none.
		cmd.Env = append(os.Environ(), panicChildEnv+"=1", "GORACE=atexit_sleep_ms=0")
		cmd.Stdout, cmd.Stderr = &stdout, &stderr

		// The child half fails, and so exits with a non-zero status, when run
		// does not return 1. Its stdout then says so.
		if err := cmd.Run(); err != nil {
			t.Fatalf("child: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
		}
		want := "signalbox: internal error: kaboom\n"
		if got := stderr.String(); got != want {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	})
}
