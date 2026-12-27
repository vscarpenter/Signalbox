package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// linkedVersion is stamped into the binary under test. It is not the default
// "dev", so the version line proves that -ldflags -X reaches the variable.
const linkedVersion = "test-1.2.3"

// binaryTests gives the exit codes as numbers: 1 for every failure and never
// 2, which Claude Code reads from a hook as "block". The exact texts are
// asserted in internal/cli. Here each case says only which stream carries the
// output, which is what catches main passing stdout and stderr the wrong way
// round.
var binaryTests = []struct {
	name       string
	args       []string
	wantCode   int
	wantStdout bool // whether stdout carries any output
	wantStderr bool // whether stderr carries any output
}{
	{
		name:       "should_exit_0_and_write_to_stdout_only_when_the_command_is_version",
		args:       []string{"version"},
		wantCode:   0,
		wantStdout: true,
	},
	{
		name:       "should_exit_0_and_write_to_stdout_only_when_the_command_is_help",
		args:       []string{"help"},
		wantCode:   0,
		wantStdout: true,
	},
	{
		name:       "should_exit_0_and_write_to_stdout_only_when_a_command_gets_-h",
		args:       []string{"version", "-h"},
		wantCode:   0,
		wantStdout: true,
	},
	{
		name:       "should_exit_1_and_write_to_stderr_only_when_there_are_no_arguments",
		args:       nil,
		wantCode:   1,
		wantStderr: true,
	},
	{
		name:       "should_exit_1_and_write_to_stderr_only_when_the_command_is_unknown",
		args:       []string{"bogus"},
		wantCode:   1,
		wantStderr: true,
	},
	{
		name:       "should_exit_1_and_write_to_stderr_only_when_the_first_argument_is_an_unknown_flag",
		args:       []string{"--bogus"},
		wantCode:   1,
		wantStderr: true,
	},
	{
		name:       "should_exit_1_and_write_to_stderr_only_when_a_command_gets_an_unknown_flag",
		args:       []string{"version", "--bogus"},
		wantCode:   1,
		wantStderr: true,
	},
}

// binaryTextTests pin the texts that a test inside the process cannot check in
// full. The version is the one that the linker set. And whatever is printed
// straight to os.Stderr, by the flag package or by a stray print, misses the
// writer that such a test hands to cli.Run.
var binaryTextTests = []struct {
	name       string
	args       []string
	wantStdout string
	wantStderr string
}{
	{
		name:       "should_print_the_version_set_at_link_time_when_the_command_is_version",
		args:       []string{"version"},
		wantStdout: "signalbox " + linkedVersion + "\n",
	},
	{
		// The flag package prints its own error and usage text to the real
		// os.Stderr unless it is told not to.
		name:       "should_print_one_error_line_and_no_more_when_a_command_gets_an_unknown_flag",
		args:       []string{"version", "--bogus"},
		wantStderr: "signalbox version: flag provided but not defined: -bogus\n",
	},
	{
		name:       "should_print_two_error_lines_and_no_more_when_the_command_is_unknown",
		args:       []string{"bogus"},
		wantStderr: "signalbox: unknown command \"bogus\"\nRun \"signalbox help\" for usage.\n",
	},
}

// TestBinary runs the real binary, because only a real process shows the exit
// status that the operating system reports and what reaches the real stderr.
func TestBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the binary, which takes about a second")
	}
	bin := buildBinary(t)

	for _, tt := range binaryTests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBinary(t, bin, tt.args...)

			if got.code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", got.code, tt.wantCode)
			}
			if (got.stdout != "") != tt.wantStdout {
				t.Errorf("stdout = %q, want output: %t", got.stdout, tt.wantStdout)
			}
			if (got.stderr != "") != tt.wantStderr {
				t.Errorf("stderr = %q, want output: %t", got.stderr, tt.wantStderr)
			}
		})
	}
	for _, tt := range binaryTextTests {
		t.Run(tt.name, func(t *testing.T) {
			got := runBinary(t, bin, tt.args...)

			if got.stdout != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got.stdout, tt.wantStdout)
			}
			if got.stderr != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got.stderr, tt.wantStderr)
			}
		})
	}
	testBrokenPipes(t, bin)
}

// testBrokenPipes runs the binary with a stream whose reader has gone, as
// stdout is in `signalbox help | true` once true has exited. Left alone, the
// Go runtime ends the process with SIGPIPE on a write to such a stream. A
// process that a signal ended has no exit status, and ExitCode reports -1.
func testBrokenPipes(t *testing.T, bin string) {
	t.Run("should_report_on_stderr_and_exit_1_when_stdout_is_a_broken_pipe", func(t *testing.T) {
		var stderr bytes.Buffer
		cmd := exec.Command(bin, "version")
		cmd.Stdout, cmd.Stderr = brokenPipe(t), &stderr

		code := exitCode(t, cmd)

		if code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
		want := "signalbox: cannot write to stdout: write /dev/stdout: broken pipe\n"
		if got := stderr.String(); got != want {
			t.Errorf("stderr = %q, want %q", got, want)
		}
	})
	t.Run("should_exit_1_and_leave_stdout_empty_when_stderr_is_a_broken_pipe", func(t *testing.T) {
		var stdout bytes.Buffer
		cmd := exec.Command(bin, "bogus")
		cmd.Stdout, cmd.Stderr = &stdout, brokenPipe(t)

		code := exitCode(t, cmd)

		if code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
		if got := stdout.String(); got != "" {
			t.Errorf("stdout = %q, want none", got)
		}
	})
}

// brokenPipe returns the write end of a pipe whose read end is closed.
func brokenPipe(t *testing.T) *os.File {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("close the read end: %v", err)
	}
	t.Cleanup(func() {
		if err := w.Close(); err != nil {
			t.Errorf("close the write end: %v", err)
		}
	})
	return w
}

// buildBinary builds this package into a temporary directory, with
// linkedVersion stamped in, and returns the path of the binary.
func buildBinary(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "signalbox")
	ldflags := "-X github.com/vscarpenter/Signalbox/internal/buildinfo.Version=" + linkedVersion
	out, err := exec.Command("go", "build", "-ldflags", ldflags, "-o", bin, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

// result is what one run of the binary produced.
type result struct {
	code   int
	stdout string
	stderr string
}

func runBinary(t *testing.T, bin string, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	code := exitCode(t, cmd)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// exitCode runs cmd and returns the exit status of the process, or -1 when a
// signal ended it.
func exitCode(t *testing.T, cmd *exec.Cmd) int {
	t.Helper()
	// A non-zero exit status arrives as an *exec.ExitError, and several cases
	// expect one. Any other error means the binary did not run at all.
	var exitErr *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("run %q: %v", cmd.Args, err)
	}
	return cmd.ProcessState.ExitCode()
}

// argumentsTests covers the one step main takes before cli.Run, where a
// panic would not be recovered and the Go runtime would exit with status 2.
var argumentsTests = []struct {
	name string
	argv []string
	want []string
}{
	{
		name: "should_return_no_arguments_when_the_vector_is_empty",
		argv: nil,
		want: nil,
	},
	{
		name: "should_return_no_arguments_when_the_vector_holds_only_the_program_name",
		argv: []string{"signalbox"},
		want: nil,
	},
	{
		name: "should_return_everything_after_the_program_name_when_arguments_follow_it",
		argv: []string{"signalbox", "version", "-h"},
		want: []string{"version", "-h"},
	},
}

func TestArguments(t *testing.T) {
	for _, tc := range argumentsTests {
		t.Run(tc.name, func(t *testing.T) {
			got := arguments(tc.argv)
			if !slices.Equal(got, tc.want) {
				t.Errorf("arguments(%q) = %q, want %q", tc.argv, got, tc.want)
			}
		})
	}
}
