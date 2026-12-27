//go:build integration

package proc

import (
	"context"
	"errors"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// outcome is what one call of Run returned.
type outcome struct {
	result Result
	err    error
}

// begin calls Run in a goroutine of its own.
func begin(ctx context.Context, spec Spec) <-chan outcome {
	ended := make(chan outcome, 1)
	go func() {
		result, err := Run(ctx, spec)
		ended <- outcome{result, err}
	}()
	return ended
}

// wait returns what the call returned. It gives up on a call that hangs, so
// that the test ends and lets the helper processes go.
func wait(t *testing.T, call <-chan outcome) outcome {
	t.Helper()
	select {
	case got := <-call:
		return got
	case <-time.After(waitDelay + patience):
		t.Fatal("the call did not return")
		return outcome{}
	}
}

func TestKill(t *testing.T) {
	for name, tt := range map[string]struct {
		cause error
		want  Kind
	}{
		"should_kill_process_group_when_deadline_passes":    {context.DeadlineExceeded, KindTimedOut},
		"should_kill_process_group_when_the_caller_cancels": {context.Canceled, KindCanceled},
	} {
		t.Run(name, func(t *testing.T) {
			family := newFamily(t)
			ctx := newEndingContext(t, tt.cause)
			call := begin(ctx, helperSpec(t, "parent", family.address(), "in group", "0"))
			family.await(t, "child", "grandchild")

			ended := time.Now()
			ctx.end()
			got := wait(t, call)
			// The grandchild holds the outputs open. If it were not killed, the
			// call would last for the whole wait delay.
			if elapsed := time.Since(ended); elapsed >= waitDelay {
				t.Errorf("the call went on for %v, want less than %v", elapsed, waitDelay)
			}
			checkKind(t, got.err, tt.want)
			if !errors.Is(got.err, tt.cause) {
				t.Errorf("error = %v, want one that is %v", got.err, tt.cause)
			}
			if string(got.result.Stdout) != pattern {
				t.Errorf("stdout = %q, want what the child had printed: %q", got.result.Stdout, pattern)
			}
			family.checkGone(t, "child")
			family.checkGone(t, "grandchild")
		})
	}
}

func TestTimeout(t *testing.T) {
	for name, mode := range map[string]string{
		"should_time_out_when_only_the_spec_has_a_deadline": "connect",
		// On macOS a child that stops can look like one that has ended.
		"should_go_on_until_the_deadline_when_the_child_stops": "stop",
	} {
		t.Run(name, func(t *testing.T) {
			family := newFamily(t)
			spec := helperSpec(t, mode, family.address(), "child")
			spec.Timeout = 100 * time.Millisecond
			start := time.Now()
			got := wait(t, begin(t.Context(), spec))
			checkKind(t, got.err, KindTimedOut)
			if elapsed := time.Since(start); elapsed < spec.Timeout || elapsed > spec.Timeout+waitDelay {
				t.Errorf("the call went on for %v, want its deadline of %v", elapsed, spec.Timeout)
			}
		})
	}
}

// In these cases the id of the child may already name somebody else's group.
func TestGroupIsLeftAlone(t *testing.T) {
	kill, await := killGroup, endOfChild
	t.Cleanup(func() { killGroup, endOfChild = kill, await })
	kills := 0
	killGroup = func(int) { kills++ }

	t.Run("should_kill_only_the_child_when_waitid_has_failed", func(t *testing.T) {
		endOfChild = func(int) error { return syscall.ECHILD }
		family := newFamily(t)
		c := startChild(t, "connect", family.address(), "child")
		family.await(t, "child")
		c.finish()
		if err := c.kill(); err != nil || !c.killed || kills != 0 {
			t.Errorf("error %v, killed %v, %d kills of the group; want the child killed and no group", err, c.killed, kills)
		}
		if err := c.cmd.Wait(); err == nil {
			t.Error("the child ended by itself, want it killed")
		}
	})
	t.Run("should_kill_nothing_when_the_child_is_already_collected", func(t *testing.T) {
		kills = 0
		c := startChild(t, "write", "stdout", "5")
		if err := c.cmd.Wait(); err != nil {
			t.Fatal(err)
		}
		if err := c.kill(); !errors.Is(err, os.ErrProcessDone) || c.killed || kills != 0 {
			t.Errorf("error %v, killed %v, %d kills of the group; want %v and no kill", err, c.killed, kills, os.ErrProcessDone)
		}
	})
}

// startChild starts the helper as Run does, and leaves the rest to the test.
func startChild(t *testing.T, args ...string) *child {
	t.Helper()
	cmd := newCommand(t.Context(), helperSpec(t, args...))
	stdout, stderr, err := start(cmd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stdout.pipe.Close()
		stderr.pipe.Close()
	})
	return &child{cmd: cmd}
}

func TestCollecting(t *testing.T) {
	kill := killGroup
	t.Cleanup(func() { killGroup = kill })
	t.Run("should_kill_the_group_when_the_child_is_not_collected_yet", func(t *testing.T) {
		kills := 0
		killGroup = func(id int) {
			kills++
			// Signal 0 only asks whether the id is taken. An ended child has its
			// id until it is collected; after that, anybody can get it.
			if err := syscall.Kill(id, 0); err != nil {
				t.Errorf("the id of the child was free when its group was killed: %v", err)
			}
			kill(id)
		}
		result, err := Run(t.Context(), helperSpec(t, "write", "stdout", "5"))
		if err != nil || string(result.Stdout) != "01234" || kills != 1 {
			t.Errorf("stdout = %q, error %v, %d kills; want 5 bytes and one kill", result.Stdout, err, kills)
		}
	})
	t.Run("should_kill_the_group_twice_when_the_deadline_passes", func(t *testing.T) {
		// Once at the deadline and once more after the end of the child. A process
		// of the group that traces the child holds back the report of its end, and
		// the first kill must not wait for that.
		kills := 0
		killGroup = func(id int) {
			kills++
			kill(id)
		}
		family := newFamily(t)
		ctx := newEndingContext(t, context.DeadlineExceeded)
		call := begin(ctx, helperSpec(t, "connect", family.address(), "child"))
		family.await(t, "child")
		ctx.end()
		checkKind(t, wait(t, call).err, KindTimedOut)
		if kills != 2 {
			t.Errorf("%d kills of the group, want 2", kills)
		}
	})
	t.Run("should_report_the_child_when_the_caller_cancels_after_its_end", func(t *testing.T) {
		for range 20 {
			ctx := newEndingContext(t, context.Canceled)
			killGroup = func(id int) {
				ctx.end()
				for range 100 {
					runtime.Gosched() // time for a kill that must not come
				}
				kill(id)
			}
			if _, err := Run(ctx, helperSpec(t, "write", "stdout", "5")); err != nil {
				t.Fatalf("error = %v, want none: the child has ended by itself", err)
			}
		}
	})
}

func TestDescriptors(t *testing.T) {
	t.Run("should_leave_no_descriptor_open_when_calls_have_ended", func(t *testing.T) {
		// The garbage collector would close what Run forgets.
		defer debug.SetGCPercent(debug.SetGCPercent(-1))
		open := func() int {
			entries, err := os.ReadDir("/dev/fd")
			if err != nil {
				t.Fatal(err)
			}
			return len(entries)
		}
		good := helperSpec(t, "fail")
		bad := good
		bad.Dir += "/gone"
		call := func() {
			_, err := Run(t.Context(), good)
			checkKind(t, err, KindExitCode)
			_, err = Run(t.Context(), bad)
			checkKind(t, err, KindNotStarted)
		}
		call() // the first call opens what the Go runtime keeps
		before := open()
		for range 10 {
			call()
		}
		if after := open(); after != before {
			t.Errorf("%d descriptors are open after 20 calls, want %d as before", after, before)
		}
	})
}

func TestLeftover(t *testing.T) {
	for name, kind := range map[string]string{"holding_the_output": "in group", "without_the_output": "quiet"} {
		t.Run("should_kill_a_leftover_grandchild_when_the_child_has_ended/"+name, func(t *testing.T) {
			family := newFamily(t)
			call := begin(t.Context(), helperSpec(t, "parent", family.address(), kind, "0"))
			family.await(t, "child", "grandchild")
			family.hangUp("child")
			if got := wait(t, call); got.err != nil {
				t.Errorf("error = %v, want none: the child has ended by itself", got.err)
			}
			family.checkGone(t, "grandchild")
		})
	}
}

func TestWaitDelay(t *testing.T) {
	const name = "should_return_within_deadline_plus_wait_delay_when_grandchild_holds_stdout_open"
	if waitDelay != 2*time.Second {
		t.Errorf("the wait delay is %v, want the 2s of the area spec", waitDelay)
	}
	// check waits for the call, which has to last for the wait delay. If it is
	// shorter, the grandchild did not hold the output, and the test shows nothing.
	check := func(t *testing.T, call <-chan outcome, ended time.Time, exitCode int) {
		t.Helper()
		got := wait(t, call)
		checkKind(t, got.err, KindTimedOut)
		if !errors.Is(got.err, context.DeadlineExceeded) {
			t.Errorf("error = %v, want one that is %v", got.err, context.DeadlineExceeded)
		}
		if elapsed := time.Since(ended); elapsed < waitDelay || elapsed > 2*waitDelay {
			t.Errorf("the call went on for %v, want %v and a little", elapsed, waitDelay)
		}
		if got.result.ExitCode != exitCode || string(got.result.Stdout) != pattern {
			t.Errorf("result = %+v, want exit code %d and %q", got.result, exitCode, pattern)
		}
	}
	t.Run(name+"/outside_the_group", func(t *testing.T) {
		t.Parallel()
		family := newFamily(t)
		ctx := newEndingContext(t, context.DeadlineExceeded)
		call := begin(ctx, helperSpec(t, "parent", family.address(), "escaped", "0"))
		family.await(t, "child", "grandchild")
		ended := time.Now()
		ctx.end()
		check(t, call, ended, -1)
		family.checkGone(t, "child")
	})
	for _, exitCode := range []int{0, 3} {
		status := strconv.Itoa(exitCode)
		t.Run(name+"/after_the_child_has_ended_with_exit_code_"+status, func(t *testing.T) {
			t.Parallel()
			family := newFamily(t)
			call := begin(t.Context(), helperSpec(t, "parent", family.address(), "escaped", status))
			family.await(t, "child", "grandchild")
			ended := time.Now()
			family.hangUp("child")
			check(t, call, ended, exitCode)
		})
	}
}

func TestFullOutput(t *testing.T) {
	for _, output := range []string{"stdout", "stderr"} {
		t.Run("should_kill_the_child_when_output_exceeds_cap_and_it_runs_on/"+output, func(t *testing.T) {
			family := newFamily(t)
			spec := helperSpec(t, "write and connect", family.address(), "child", output)
			if output == "stdout" {
				spec.MaxStdout = len(pattern) - 1
			} else {
				spec.MaxStderr = len(pattern) - 1
			}
			start := time.Now()
			got := wait(t, begin(t.Context(), spec))
			checkKind(t, got.err, KindTruncated)
			// It writes nothing more, so only a kill ends it before its deadline.
			if elapsed := time.Since(start); elapsed > spec.Timeout/2 {
				t.Errorf("the call went on for %v", elapsed)
			}
		})
	}
	t.Run("should_return_the_output_when_the_cap_is_the_largest_number", func(t *testing.T) {
		spec := helperSpec(t, "write", "stdout", "5")
		spec.MaxStdout = math.MaxInt
		result, err := Run(t.Context(), spec)
		if err != nil || string(result.Stdout) != "01234" {
			t.Errorf("stdout = %q, error %v; want 5 bytes", result.Stdout, err)
		}
	})
}

func TestOutput(t *testing.T) {
	const limit = 100_003 // no multiple of a buffer size
	want := strings.Repeat(pattern, limit/len(pattern)+1)[:limit]
	for _, output := range []string{"stdout", "stderr"} {
		call := func(t *testing.T, count string) (got, other []byte, result Result, err error) {
			// The caps differ, so that a mix-up shows.
			spec := helperSpec(t, "write", output, count)
			if output == "stdout" {
				spec.MaxStdout, spec.MaxStderr = limit, 2*limit
				result, err = Run(t.Context(), spec)
				return result.Stdout, result.Stderr, result, err
			}
			spec.MaxStdout, spec.MaxStderr = 2*limit, limit
			result, err = Run(t.Context(), spec)
			return result.Stderr, result.Stdout, result, err
		}
		t.Run("should_return_truncated_flag_when_output_exceeds_cap/"+output, func(t *testing.T) {
			got, other, result, err := call(t, "endless")
			checkKind(t, err, KindTruncated)
			if !result.Truncated {
				t.Error("the result is not marked as truncated")
			}
			if string(got) != want {
				t.Errorf("%d bytes, want the first %d of the output", len(got), limit)
			}
			if len(other) != 0 {
				t.Errorf("the other output has %d bytes, want none", len(other))
			}
			if cap(got) > 2*limit {
				t.Errorf("the buffer has room for %d bytes, want at most twice the cap", cap(got))
			}
		})
		t.Run("should_return_whole_output_when_it_fills_the_cap_exactly/"+output, func(t *testing.T) {
			got, _, result, err := call(t, "100003")
			if err != nil || result.Truncated || string(got) != want {
				t.Errorf("%d bytes, truncated %t, error %v; want all %d and no error",
					len(got), result.Truncated, err, limit)
			}
		})
	}
}

func TestChildEnvironment(t *testing.T) {
	secret := strings.Repeat("value of the daemon ", 2)
	for _, name := range secretNames {
		t.Setenv(name, secret+name)
	}
	for _, name := range inheritedNames {
		if name != "PATH" {
			t.Setenv(name, filepath.Join(t.TempDir(), name))
		}
	}
	for _, tool := range []Tool{Git, GitHubCLI} {
		t.Run("should_pass_only_allow_listed_variables_when_parent_environment_has_secrets/"+string(tool),
			func(t *testing.T) {
				spec := helperSpec(t, "environment")
				spec.Tool = tool
				if tool == Git {
					spec.GitEnv.IndexFile = "/shadow/index"
				}
				result, err := Run(t.Context(), spec)
				if err != nil {
					t.Fatalf("run: %v", err)
				}
				if strings.Contains(string(result.Stdout), secret) {
					t.Error("a value that the child must not have reached it")
				}
				got := slices.Sorted(strings.Lines(string(result.Stdout)))
				want := slices.Sorted(slices.Values(environment(spec, os.LookupEnv)))
				if strings.Join(got, "") != strings.Join(want, "\n")+"\n" {
					t.Errorf("environment = %q\nwant %q", got, want)
				}
			})
	}
}

func TestWorkingDirectory(t *testing.T) {
	t.Run("should_run_in_the_directory_of_the_spec_when_a_child_starts", func(t *testing.T) {
		spec := helperSpec(t, "directory")
		dir, err := filepath.EvalSymlinks(spec.Dir)
		if err != nil {
			t.Fatal(err)
		}
		result, err := Run(t.Context(), spec)
		if got, want := string(result.Stdout), dir+", error <nil>"; err != nil || got != want {
			t.Errorf("child ran in %q, error %v; want %q", got, err, want)
		}
	})
}

func TestStandardInput(t *testing.T) {
	t.Run("should_give_end_of_input_when_child_reads_stdin", func(t *testing.T) {
		// The standard input of a test is the null device already, so a Run that
		// handed it on would pass. This one has something to read.
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		writer.WriteString("for the daemon only")
		writer.Close()
		stdin := os.Stdin
		os.Stdin = reader
		defer func() { os.Stdin = stdin }()

		result, err := Run(t.Context(), helperSpec(t, "stdin"))
		if got, want := string(result.Stdout), "0 bytes, error <nil>, null device true"; err != nil || got != want {
			t.Errorf("child read %q, error %v; want %q", got, err, want)
		}
	})
}

func TestSigpipe(t *testing.T) {
	t.Run("should_end_child_by_sigpipe_when_its_reader_closes", func(t *testing.T) {
		program := filepath.Join(t.TempDir(), "sigpipe")
		build := exec.Command("go", "build", "-ldflags=-checklinkname=0", "-o", program, "./testdata/sigpipe")
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build the program: %v\n%s", err, out)
		}
		// What main does. An ignored signal would stay ignored in the child.
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGPIPE)
		defer signal.Stop(signals)

		spec := helperSpec(t)
		spec.Path = program
		_, err := Run(t.Context(), spec)
		if failure := checkKind(t, err, KindExitCode); failure.Signal != syscall.SIGPIPE || failure.ExitCode != -1 {
			t.Errorf("error = %v, want an end by SIGPIPE", err)
		}
	})
}

func TestExitCode(t *testing.T) {
	t.Run("should_return_exit_code_and_output_when_child_fails", func(t *testing.T) {
		result, err := Run(t.Context(), helperSpec(t, "fail"))
		if failure := checkKind(t, err, KindExitCode); failure.ExitCode != 3 || failure.Signal != 0 {
			t.Errorf("error = %#v, want exit code 3 and no signal", failure)
		}
		if want := "proc: probe: exit code 3"; err.Error() != want {
			t.Errorf("text = %q, want %q", err, want)
		}
		if result.ExitCode != 3 || string(result.Stdout) != "an answer" || string(result.Stderr) != "a complaint" {
			t.Errorf("result = %+v, want exit code 3 and both outputs", result)
		}
	})
}

func TestFailedStart(t *testing.T) {
	plainFile := filepath.Join(t.TempDir(), "git")
	if err := os.WriteFile(plainFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		change func(*Spec)
		kind   Kind
		want   string
		is     error
	}{
		"the_program_is_gone": {func(s *Spec) { s.Path = plainFile + "-gone" },
			KindToolMissing, "proc: probe: tool missing: no such file or directory", fs.ErrNotExist},
		"the_working_directory_is_gone": {func(s *Spec) { s.Dir += "/gone" },
			KindNotStarted, "proc: probe: not started: no such file or directory", fs.ErrNotExist},
		"the_file_is_no_program": {func(s *Spec) { s.Path = plainFile },
			KindNotStarted, "proc: probe: not started: permission denied", fs.ErrPermission},
		"an_argument_has_a_zero_byte": {func(s *Spec) { s.Args = []string{"a\x00b"} },
			KindNotStarted, "proc: probe: not started: invalid argument", syscall.EINVAL},
	} {
		t.Run("should_return_typed_error_when_child_cannot_start/"+name, func(t *testing.T) {
			spec := helperSpec(t, "fail")
			tt.change(&spec)
			_, err := Run(t.Context(), spec)
			checkKind(t, err, tt.kind)
			if err.Error() != tt.want || !errors.Is(err, tt.is) {
				t.Errorf("error = %v, want %s, which is %v", err, tt.want, tt.is)
			}
			// The text leaves the path out. A caller must not find it below either.
			if hidden, ok := errors.AsType[*fs.PathError](err); ok {
				t.Errorf("the error holds the path %q", hidden.Path)
			}
		})
	}
}

func TestFoundGit(t *testing.T) {
	t.Run("should_run_git_when_it_was_found", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		path, err := Find(Git)
		if err != nil {
			t.Fatalf("find git: %v", err)
		}
		spec := helperSpec(t)
		spec.Path, spec.Args = path, []string{"version"}
		result, err := Run(t.Context(), spec)
		if err != nil || !strings.HasPrefix(string(result.Stdout), "git version ") {
			t.Errorf("stdout = %q, error %v; want a version", result.Stdout, err)
		}
	})
}
