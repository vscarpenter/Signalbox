package cli

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

// wantUsage is spelled out instead of being built from the command table, so
// that a change to the table or to the layout has to be repeated here.
const wantUsage = `Signalbox: mission control for your AI swarms.

Usage:
  signalbox <command> [flags]

Commands:
  version   Print the version
  help      Show this help

Run "signalbox <command> -h" for a command's flags.
`

// wantFakeUsage is the usage text of the table that fakeCommands returns. Its
// longest name is longer than any real one, so the summaries only line up if
// the width of the column comes from the table.
const wantFakeUsage = `Signalbox: mission control for your AI swarms.

Usage:
  signalbox <command> [flags]

Commands:
  one            First fake command
  twenty-three   Second fake command

Run "signalbox <command> -h" for a command's flags.
`

// fakeCommands returns a table that is only listed, never run.
func fakeCommands() []command {
	return []command{
		{name: "one", summary: "First fake command"},
		{name: "twenty-three", summary: "Second fake command"},
	}
}

// wantHint is the second line of an unknown-command error.
const wantHint = "Run \"signalbox help\" for usage.\n"

// panicking returns a command table whose one command, boom, panics with
// value. No real command panics, so the test brings its own.
func panicking(value any) []command {
	return []command{{
		name:    "boom",
		summary: "Panic",
		run:     func([]string, io.Writer, io.Writer) int { panic(value) },
	}}
}

// returning returns a command table whose one command, odd, writes nothing
// and returns code. No real command returns anything but 0 or 1, so the test
// brings its own.
func returning(code int) []command {
	return []command{{
		name:    "odd",
		summary: "Return an exit code",
		run:     func([]string, io.Writer, io.Writer) int { return code },
	}}
}

// fullDisk fails every write, as stdout does when it is redirected to a file
// on a full disk.
type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) {
	return 0, errors.New("no space left on device")
}

// wantWriteError is the report of a write that fullDisk refused.
const wantWriteError = "signalbox: cannot write to stdout: no space left on device\n"

// runTests gives the exit codes as numbers, not as ExitOK and ExitFailure, so
// that the values themselves are pinned. Every failure is exactly 1. Status 2
// is what the Go runtime picks for an uncaught panic and what the flag
// package picks for a bad flag, and Claude Code reads 2 from a hook as
// "block", so those are the cases that must not slip through as 2.
var runTests = []struct {
	name        string
	args        []string
	cmds        []command // nil means the real command table, through Run
	stdoutFails bool      // stdout is a fullDisk and not a buffer
	wantCode    int
	wantStdout  string
	wantStderr  string
}{
	// The version command: stdout and exit 0.
	{
		name:       "should_print_the_version_on_stdout_and_exit_0_when_the_command_is_version",
		args:       []string{"version"},
		wantCode:   0,
		wantStdout: "signalbox dev\n",
	},

	// Usage, when asked for: stdout and exit 0.
	{
		name:       "should_print_usage_on_stdout_and_exit_0_when_the_command_is_help",
		args:       []string{"help"},
		wantCode:   0,
		wantStdout: wantUsage,
	},
	{
		name:       "should_print_usage_on_stdout_and_exit_0_when_the_first_argument_is_-h",
		args:       []string{"-h"},
		wantCode:   0,
		wantStdout: wantUsage,
	},
	{
		name:       "should_print_usage_on_stdout_and_exit_0_when_the_first_argument_is_--help",
		args:       []string{"--help"},
		wantCode:   0,
		wantStdout: wantUsage,
	},

	// The list of commands is built from the table, whatever it holds.
	{
		name:       "should_list_each_command_of_the_table_in_one_column_when_usage_is_printed",
		args:       []string{"-h"},
		cmds:       fakeCommands(),
		wantCode:   0,
		wantStdout: wantFakeUsage,
	},

	// Usage, as the answer to a missing command: stderr and exit 1.
	{
		name:       "should_print_usage_on_stderr_and_exit_1_when_there_are_no_arguments",
		args:       []string{},
		wantCode:   1,
		wantStderr: wantUsage,
	},

	// Unknown first argument.
	{
		name:       "should_name_the_command_on_stderr_and_exit_1_when_the_command_is_unknown",
		args:       []string{"bogus"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"bogus\"\n" + wantHint,
	},
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_first_argument_is_an_unknown_flag",
		args:       []string{"--bogus"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"--bogus\"\n" + wantHint,
	},
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_first_argument_is_empty",
		args:       []string{""},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"\"\n" + wantHint,
	},

	// A near miss is unknown as well. A command name matches only as a whole
	// and in its own case. As the first argument only -h and --help ask for
	// help: -help and --h, which the flag package also takes after a command,
	// do not.
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_name_differs_only_in_case",
		args:       []string{"VERSION"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"VERSION\"\n" + wantHint,
	},
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_name_only_begins_with_a_command_name",
		args:       []string{"versions"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"versions\"\n" + wantHint,
	},
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_name_is_the_start_of_a_command_name",
		args:       []string{"ver"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"ver\"\n" + wantHint,
	},
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_first_argument_is_-help",
		args:       []string{"-help"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"-help\"\n" + wantHint,
	},
	{
		name:       "should_report_an_unknown_command_and_exit_1_when_the_first_argument_is_--h",
		args:       []string{"--h"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"--h\"\n" + wantHint,
	},
	{
		name:       "should_show_a_newline_as_an_escape_and_exit_1_when_the_unknown_command_holds_one",
		args:       []string{"a\nb"},
		wantCode:   1,
		wantStderr: "signalbox: unknown command \"a\\nb\"\n" + wantHint,
	},

	// Bad arguments to a known command: one line on stderr, exit 1. A second
	// message from the flag package would not show here, because that package
	// writes to the real os.Stderr and not to this buffer. The test of the
	// built binary in cmd/signalbox asserts that there is none.
	{
		name:       "should_name_the_flag_on_stderr_and_exit_1_when_version_gets_an_unknown_flag",
		args:       []string{"version", "--bogus"},
		wantCode:   1,
		wantStderr: "signalbox version: flag provided but not defined: -bogus\n",
	},
	{
		name:       "should_name_the_argument_on_stderr_and_exit_1_when_version_gets_an_argument",
		args:       []string{"version", "extra"},
		wantCode:   1,
		wantStderr: "signalbox version: unexpected argument \"extra\"\n",
	},
	{
		name:       "should_name_the_flag_on_stderr_and_exit_1_when_help_gets_an_unknown_flag",
		args:       []string{"help", "--bogus"},
		wantCode:   1,
		wantStderr: "signalbox help: flag provided but not defined: -bogus\n",
	},
	{
		name:       "should_name_the_argument_on_stderr_and_exit_1_when_help_gets_an_argument",
		args:       []string{"help", "extra"},
		wantCode:   1,
		wantStderr: "signalbox help: unexpected argument \"extra\"\n",
	},
	{
		name:       "should_name_the_first_argument_on_stderr_and_exit_1_when_version_gets_two_arguments",
		args:       []string{"version", "a", "b"},
		wantCode:   1,
		wantStderr: "signalbox version: unexpected argument \"a\"\n",
	},

	// An argument is echoed in the error. One that holds a newline or an
	// escape character must not split the error into lines or reach the
	// terminal as it is, so it is shown as a Go escape.
	{
		name:       "should_show_control_characters_as_escapes_and_exit_1_when_an_unknown_flag_holds_them",
		args:       []string{"version", "--a\nb\x1b[31m"},
		wantCode:   1,
		wantStderr: "signalbox version: flag provided but not defined: -a\\nb\\x1b[31m\n",
	},
	{
		name:       "should_show_a_newline_as_an_escape_and_exit_1_when_a_malformed_flag_holds_one",
		args:       []string{"help", "---\nx"},
		wantCode:   1,
		wantStderr: "signalbox help: bad flag syntax: ---\\nx\n",
	},
	{
		name:       "should_show_a_newline_as_an_escape_and_exit_1_when_an_argument_holds_one",
		args:       []string{"version", "x\ny"},
		wantCode:   1,
		wantStderr: "signalbox version: unexpected argument \"x\\ny\"\n",
	},

	// Help for one command: stdout and exit 0.
	{
		name:       "should_print_the_command_help_on_stdout_and_exit_0_when_version_gets_-h",
		args:       []string{"version", "-h"},
		wantCode:   0,
		wantStdout: "Usage:\n  signalbox version\n",
	},
	{
		name:       "should_print_the_command_help_on_stdout_and_exit_0_when_version_gets_--help",
		args:       []string{"version", "--help"},
		wantCode:   0,
		wantStdout: "Usage:\n  signalbox version\n",
	},
	{
		name:       "should_print_the_command_help_on_stdout_and_exit_0_when_help_gets_-h",
		args:       []string{"help", "-h"},
		wantCode:   0,
		wantStdout: "Usage:\n  signalbox help\n",
	},
	{
		name:       "should_print_the_command_help_on_stdout_and_exit_0_when_help_gets_--help",
		args:       []string{"help", "--help"},
		wantCode:   0,
		wantStdout: "Usage:\n  signalbox help\n",
	},

	// Arguments are read from left to right, and the first request for help
	// or the first error decides. What follows it is not looked at.
	{
		name:       "should_print_usage_on_stdout_and_exit_0_when_an_unknown_flag_follows_a_leading_-h",
		args:       []string{"-h", "--bogus"},
		wantCode:   0,
		wantStdout: wantUsage,
	},
	{
		name:       "should_print_the_command_help_on_stdout_and_exit_0_when_an_unknown_flag_follows_-h",
		args:       []string{"version", "-h", "--bogus"},
		wantCode:   0,
		wantStdout: "Usage:\n  signalbox version\n",
	},
	{
		name:       "should_name_the_flag_on_stderr_and_exit_1_when_an_unknown_flag_comes_before_-h",
		args:       []string{"version", "--bogus", "-h"},
		wantCode:   1,
		wantStderr: "signalbox version: flag provided but not defined: -bogus\n",
	},

	// A panic in a command: one line on stderr, no stack trace, exit 1.
	{
		name:       "should_print_one_line_on_stderr_and_exit_1_when_a_command_panics",
		args:       []string{"boom"},
		cmds:       panicking("kaboom"),
		wantCode:   1,
		wantStderr: "signalbox: internal error: kaboom\n",
	},
	{
		name:       "should_keep_the_report_on_one_line_and_exit_1_when_the_panic_value_spans_lines",
		args:       []string{"boom"},
		cmds:       panicking(errors.New("first line\nsecond line")),
		wantCode:   1,
		wantStderr: "signalbox: internal error: first line second line\n",
	},

	// Whatever a command returns, the exit code is 0 or 1. Claude Code would
	// read a returned 2 as "block", and the operating system keeps only the
	// low eight bits of a status, so a returned 256 would arrive as 0.
	{
		name:     "should_exit_1_when_a_command_returns_2",
		args:     []string{"odd"},
		cmds:     returning(2),
		wantCode: 1,
	},
	{
		name:     "should_exit_1_when_a_command_returns_256",
		args:     []string{"odd"},
		cmds:     returning(256),
		wantCode: 1,
	},
	{
		name:     "should_exit_1_when_a_command_returns_a_negative_number",
		args:     []string{"odd"},
		cmds:     returning(-1),
		wantCode: 1,
	},

	// A result that cannot be written: stderr and exit 1, on each of the four
	// paths that write one.
	{
		name:        "should_report_on_stderr_and_exit_1_when_stdout_cannot_be_written_by_version",
		args:        []string{"version"},
		stdoutFails: true,
		wantCode:    1,
		wantStderr:  wantWriteError,
	},
	{
		name:        "should_report_on_stderr_and_exit_1_when_stdout_cannot_be_written_by_help",
		args:        []string{"help"},
		stdoutFails: true,
		wantCode:    1,
		wantStderr:  wantWriteError,
	},
	{
		name:        "should_report_on_stderr_and_exit_1_when_stdout_cannot_be_written_by_a_leading_-h",
		args:        []string{"-h"},
		stdoutFails: true,
		wantCode:    1,
		wantStderr:  wantWriteError,
	},
	{
		name:        "should_report_on_stderr_and_exit_1_when_stdout_cannot_be_written_by_version_-h",
		args:        []string{"version", "-h"},
		stdoutFails: true,
		wantCode:    1,
		wantStderr:  wantWriteError,
	},
}

func TestRun(t *testing.T) {
	for _, tt := range runTests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var out io.Writer = &stdout
			if tt.stdoutFails {
				out = fullDisk{}
			}
			var code int
			if tt.cmds == nil {
				code = Run(tt.args, out, &stderr)
			} else {
				code = run(tt.args, out, &stderr, tt.cmds)
			}

			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			if got := stdout.String(); got != tt.wantStdout {
				t.Errorf("stdout = %q, want %q", got, tt.wantStdout)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}
