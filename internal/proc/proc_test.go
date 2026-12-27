package proc

import (
	"context"
	"errors"
	"syscall"
	"testing"
	"time"
)

// missingProgram is an absolute path that names nothing. A Run that did not
// refuse a call would try to start it and return another kind of error, so
// these tests show a refusal without starting a process.
const missingProgram = "/nonexistent/signalbox-test/git"

// missingSpec is a valid call of a program that is not there.
func missingSpec() Spec {
	return Spec{
		Method: "probe", Tool: Git, Path: missingProgram, Args: []string{"version"}, Dir: "/",
		Timeout: time.Minute, MaxStdout: 1, MaxStderr: 1,
	}
}

// checkKind fails the test when err is not an *Error of the kind want.
func checkKind(t *testing.T, err error, want Kind) *Error {
	t.Helper()
	failure, ok := errors.AsType[*Error](err)
	if !ok || failure.Kind != want {
		t.Fatalf("error = %#v, want one of the kind %q", err, want)
	}
	return failure
}

var refusalTests = []struct {
	name   string
	change func(*Spec)
	want   string
}{
	{"should_refuse_to_run_when_spec_has_no_deadline",
		func(s *Spec) { s.Timeout = 0 }, "proc: probe: refused: no deadline"},
	{"should_refuse_to_run_when_the_deadline_is_negative",
		func(s *Spec) { s.Timeout = -time.Second }, "proc: probe: refused: no deadline"},
	{"should_refuse_to_run_when_the_tool_path_is_a_bare_name",
		func(s *Spec) { s.Path = "git" }, "proc: probe: refused: the tool path is not absolute"},
	{"should_refuse_to_run_when_the_tool_path_is_relative",
		func(s *Spec) { s.Path = "./bin/git" }, "proc: probe: refused: the tool path is not absolute"},
	{"should_refuse_to_run_when_the_argument_array_is_empty",
		func(s *Spec) { s.Args = nil }, "proc: probe: refused: no arguments"},
	{"should_refuse_to_run_when_the_method_has_no_name",
		func(s *Spec) { s.Method = "" }, "proc: : refused: no method name"},
	{"should_refuse_to_run_when_the_tool_is_unknown",
		func(s *Spec) { s.Tool = "sh" }, "proc: probe: refused: unknown tool"},
	{"should_refuse_to_run_when_there_is_no_working_directory",
		func(s *Spec) { s.Dir = "" }, "proc: probe: refused: the working directory is not absolute"},
	{"should_refuse_to_run_when_the_working_directory_is_relative",
		func(s *Spec) { s.Dir = "repo" }, "proc: probe: refused: the working directory is not absolute"},
	{"should_refuse_to_run_when_stdout_has_no_cap",
		func(s *Spec) { s.MaxStdout = 0 }, "proc: probe: refused: an output has no cap"},
	{"should_refuse_to_run_when_the_cap_of_stderr_is_negative",
		func(s *Spec) { s.MaxStderr = -1 }, "proc: probe: refused: an output has no cap"},
	{"should_refuse_to_run_when_gh_gets_a_variable_of_git",
		func(s *Spec) { s.Tool, s.GitEnv.Dir = GitHubCLI, "/shadow" },
		"proc: probe: refused: a git variable for another tool"},
}

func TestRefusal(t *testing.T) {
	for _, tt := range refusalTests {
		t.Run(tt.name, func(t *testing.T) {
			spec := missingSpec()
			tt.change(&spec)
			_, err := Run(t.Context(), spec)
			checkKind(t, err, KindRefused)
			if err.Error() != tt.want {
				t.Errorf("error = %v, want %s", err, tt.want)
			}
		})
	}
}

func TestEndedContext(t *testing.T) {
	expired, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer cancel()
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	t.Run("should_start_nothing_when_the_deadline_has_passed", func(t *testing.T) {
		_, err := Run(expired, missingSpec())
		checkKind(t, err, KindTimedOut)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want one that is %v", err, context.DeadlineExceeded)
		}
	})
	t.Run("should_start_nothing_when_the_caller_has_canceled", func(t *testing.T) {
		_, err := Run(canceled, missingSpec())
		checkKind(t, err, KindCanceled)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want one that is %v", err, context.Canceled)
		}
	})
}

func TestErrorText(t *testing.T) {
	t.Run("should_name_method_and_code_when_a_call_fails", func(t *testing.T) {
		for want, err := range map[string]*Error{
			"proc: HEAD: exit code 128": {Method: "HEAD", Kind: KindExitCode, ExitCode: 128},
			"proc: HEAD: exit code -1: signal 13, broken pipe": {
				Method: "HEAD", Kind: KindExitCode, ExitCode: -1, Signal: syscall.SIGPIPE},
			"proc: HEAD: truncated": {Method: "HEAD", Kind: KindTruncated},
			"proc: HEAD: timed out": {Method: "HEAD", Kind: KindTimedOut, cause: context.DeadlineExceeded},
			"proc: HEAD: canceled":  {Method: "HEAD", Kind: KindCanceled, cause: context.Canceled},
			"proc: gh: tool missing: no such file or directory": {
				Method: "gh", Kind: KindToolMissing, cause: syscall.ENOENT},
			"proc: HEAD: not started: permission denied": {
				Method: "HEAD", Kind: KindNotStarted, cause: syscall.EACCES},
		} {
			if got := err.Error(); got != want {
				t.Errorf("text = %q, want %q", got, want)
			}
		}
	})
}
