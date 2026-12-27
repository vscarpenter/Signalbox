# M1-14 · Subprocess wrapper

- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), section 2 (the wrapper) and the parts of section 3
  that say how git uses it. Decision record: [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md),
  decision 1. This file adds the shape of the Go package and the tests, and changes no rule of either.
- Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area spec, as it is on `develop` at `0800fa5`
  (last changed by `1282665`), under the owner's standing approval and not in the owner's own words. It opens M1-14.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.
- Card: M1-14 in `tasks/v1-plan/cards-M1.md`. Finding: V2-24. Requirements: RA-027, RA-211, RB-164. Decision: D-08; the
  wrapper is the same under strategy A and strategy D.
- Split: with the fixes of its review, the package has more than 400 lines of production code. This task keeps what
  decides about a call before it starts. The follow-up task M1-51 starts the child, waits for it and limits how many run.
  Section 10 has its part of this spec. The orchestrating session merges both one right after the other and pushes once.

## 1. Goal

One package starts every external program with a required deadline, bounded output, a scrubbed environment and a kill
that reaches the whole process group, so that a hung or hostile `git` or `gh` cannot stall a collector, inherit the
daemon's environment or outlive its call.

This task delivers the description of a call with its refusals, the lookup of a tool, the environment of a child, the
typed errors, and the scan that keeps every other package from starting programs. Nothing here starts a program.

## 2. Inputs and outputs

New package `internal/proc`, standard library only. No other package changes. Nothing calls it yet: M1-51 is the first
to use it.

| Name | Contract |
|---|---|
| `Tool` | `Git` or `GitHubCLI`. It decides which variables of section 2.2 of the area spec the child gets. |
| `Find(tool)` | The absolute path of the tool, looked up on `PATH` at each call. The caller keeps the answer: git from start-up on, `gh` until the next probe. A missing tool is an error of the kind "tool missing". |
| `Spec` | `Method`, `Tool`, `Path`, `Args`, `Dir`, `Timeout`, `MaxStdout`, `MaxStderr`, `GitEnv`. All but `GitEnv` are required. |
| `GitEnv` | The values of `GIT_CEILING_DIRECTORIES`, `GIT_INDEX_FILE`, `GIT_DIR` and `GIT_WORK_TREE`. An empty one is not passed. |
| `Result` | `ExitCode`, `Stdout`, `Stderr`, `Truncated`. Only the type is here; `Run` of M1-51 fills it. |
| `Error` | `Method`, `Kind`, `ExitCode`, `Signal`. The kinds are listed in section 3. |

Two functions have no caller outside the tests until M1-51: `check`, which refuses a `Spec`, and `environment`.

## 3. Constraints

The rules are those of section 2.1 of the area spec. How the package keeps them:

| Point | How |
|---|---|
| Refused before anything starts | No method name, an unknown tool, a relative path, an empty argument array, a working directory that is not absolute, no deadline, a cap that is not positive, a `GitEnv` value for `gh`. |
| Environment | Built from the table in section 2.2 of the area spec, for the tool of the call. |
| Errors | The kinds are refused, tool missing, not started, timed out, exit code and truncated, as section 2.1 of the area spec lists them, and canceled (section 4). The text has the method, the kind, and the exit code, the signal or the error text of the operating system. It has no path, no argument, no output and no value from the environment. |
| Platforms | Linux and macOS, the build targets. |
| Dependencies | None. |

## 4. Choices

The area spec leaves these open. None contradicts it. Choices 3, 5 and 6 are in section 10.

1. **A seventh kind, "canceled".** Section 2.1 of the area spec lists six kinds and has none for a call that its own
   caller cancels, as the daemon does when it stops. "Timed out" would be untrue there and could end up in a health
   reason. `errors.Is` finds `context.Canceled` in it, and `context.DeadlineExceeded` in "timed out".
2. **The deadline is a duration.** The options of section 5.1 of the area spec are durations, and an instant from the
   manual clock of a test would mean nothing to the real clock that ends the child.
4. **`Find` skips relative entries of `PATH`.** A program in the directory the daemon was started from is not found, and
   an entry such as `.` does not hide a git that is installed further down the list.

## 5. Edge cases

| Case | Result |
|---|---|
| A `PATH` with relative entries | Passed to the child unchanged, as section 2.2 of the area spec says. The fixed flags of section 3.2 there keep git from starting a program. |
| `HOME` or another variable is not set in the daemon | Not passed |
| A program of the same user reads `/proc/<id of the daemon>/environ` | Known limit on Linux: the list decides what is handed over, not what the child can open. The defence is that the daemon holds no token. |

## 6. Out of scope

| Subject | Owner |
|---|---|
| `Run`, the wait for a child, the kill of its group, the three pools and the back-off helper | M1-51 (section 10) |
| The vectors against both strategies | M1-15 |
| Git flags, the list of commands, the version check, the path policy | M1-16 |
| `gh` flags, the probe and its cadence | M1-22 |
| One pass per repository, cadence, health, the options struct that `serve` passes in | M1-20 for git, M1-25 for `gh` |
| The process handling of the hook command | M2-44 |
| `make ci`, which the card names. It came to `develop` after this branch was created. | M0-19 |

## 7. Data-loss recovery

Not applicable: the package writes no file and stores nothing. The commands it will run only read a repository, or
write below the daemon's own data directory (section 1.6 of the area spec).

## 8. Acceptance criteria

T-numbers are those of the card. "Unit" tests start no process. Criteria 1, 2, 4, 6 and 7 are in section 10.

| # | Criterion | Tests |
|---|---|---|
| 3 | The list has no variable beside those of the area spec. No error holds output or an environment value | `should_build_environment_of_the_tool_when_parent_environment_is_full` (unit); `should_name_method_and_code_when_a_call_fails` (unit) |
| 5 | A bad `Spec` is refused. A missing tool is a typed error | T1 `should_refuse_to_run_when_spec_has_no_deadline` and one row for each other refusal (unit); T2 `should_return_tool_absent_error_when_tool_is_not_installed` (unit); `should_return_absolute_path_when_a_relative_entry_comes_first` (integration) |
| 8 | Outside test files `os/exec` is imported only under `internal/proc` and `internal/testutil/` | T12 `should_fail_when_another_package_imports_os_exec` (unit), on a planted tree in memory, as the scan of `internal/clock` does it, and on the module |

The scan reads imports. It does not see `os.StartProcess` or `syscall.ForkExec`; a reviewer has to.

## 9. Verification steps

From the repository root:

1. `go test -race -count=1 ./internal/proc/`, then `go test -race -count=1 -tags=integration ./internal/proc/`
2. `grep -rl '"os/exec"' --include='*.go' . | grep -v '_test\.go'` lists only files under `internal/proc/` and
   `internal/testutil/`
3. `make fmt-check`, `make test`, `make test-nocgo`, `go build ./...`
4. `GOOS=darwin GOARCH=arm64 go vet ./internal/proc/`, without and with the integration tag: it compiles there. No test
   ran on macOS.
5. An independent review of the diff against this file, before the merge into `develop`

## 10. Follow-up task M1-51: start, wait, limit

M1-51 brings back `run.go`, `wait.go`, `pool.go`, `backoff.go` and their tests. Its branch starts at the last commit of
this one and reverts the commit that removed them. This section is its part of the spec. The review read it at `5ac47f0`.
These rows changed after that, beside small cuts: Kill, The group and `WaitDelay`; `setsid`, the empty group, the failing
`waitid`, the stopped child and macOS among the edge cases; choice 6. The verification read them, and once more what changed
because of it. The section uses
the numbers of the sections above.

### Inputs and outputs

| Name | Contract |
|---|---|
| `Run(ctx, spec)` | Starts the program, waits for it and returns a `Result` and an error. |
| `Result` | It is filled as far as the child came, also beside an error: a non-zero exit of `gh` can carry an answer (section 6.1 of the area spec), and a cut patch is still shown (section 3.5). |
| `Limits`, `DefaultLimits()`, `NewPools(limits)` | `Pools` has the pools `GitPass`, `GitRequest` and `GitHub`, by default with 4, 2 and 2 places. |
| `Pool.Run(ctx, spec)` | Waits for a place, then does what `Run` does. |
| `Backoff` | `Base` and `Cap`. `Failed()` counts one more failure and returns the delay before the next try; `Succeeded()` starts again. |

M1-15, M1-16 and M1-22 are the first callers.

### Constraints

| Point | How |
|---|---|
| Arguments | `Args` goes to the program as it is. No shell, and nothing splits a string. |
| Deadline | `Timeout`, counted from the call of `Run` or `Pool.Run`, so waiting for a place counts. An earlier deadline of `ctx` wins. |
| Kill | The child leads a process group of its own (`Setpgid`). At the deadline, on cancel and when an output passes its cap, the child and then its group get SIGKILL, unless the end of the child was seen before (and see "`waitid` fails"). So this kill cannot hit another process that got the id later. The group does not wait for the end of the child here: a process of the group that traces the child holds back the report of its end. |
| The group | It gets SIGKILL, once more after a kill of the child, as soon as the child has ended, whether it was killed or ended by itself, and before the child is collected: `waitid` with `WNOWAIT` waits for the end and leaves the child as it is. Until it is collected, the system gives its id to no other process or group. So nothing that stays in the group outlives the call or holds an output open, and the kill hits nobody else. |
| `WaitDelay` | 2 s, counted from the kill of the group. It is a read deadline on the two output pipes and not the field of `exec.Cmd` with that name. With the field, `Cmd.Wait` does not say that an output was cut when the child also failed, and choice 6 has to know it. |
| Standard input | The null device. |
| Time | No use of the clock functions of the `time` package, which the scan of M0-03 forbids. `context.WithTimeout` runs on the real clock, as `docs/testing.md` says, and so does the read deadline of the pipes, which takes the time from `clock.System()`. |

### Choices

3. **A pool without places refuses every call.** A limit below 1 is a mistake in the options. Waiting until the deadline
   would hide it, and a panic would stop the daemon.
5. **A program that has gone since `Find`** gives "tool missing" and not "not started", so that a `gh` that was
   uninstalled between two probes reads as absent.
6. **The output did not end.** The child has ended by itself, but a process that left its group still holds the output
   open 2 s later. Nobody can say that the output is whole, so the call is "timed out", whatever the exit code: a code
   that is not 0 can carry an answer too (section 6.1 of the area spec). `Result.ExitCode` still has the code.

### Edge cases

| Case | Result |
|---|---|
| Output of exactly the cap | Whole: no flag |
| Standard error passes its cap | The group is killed as for standard output, so standard output can be cut too. One flag covers both. |
| The output passes its cap and the deadline passes too | Truncated: the flag counts first |
| `ctx` has ended before the call | Timed out or canceled; nothing starts |
| A place and the deadline arrive together | Timed out; nothing starts |
| The child changes its group | It is killed all the same, by its own process id |
| A grandchild calls `setsid` | It leaves the group and survives the kill. It cannot block the caller by an open output: after `WaitDelay` the pipes are closed. Known limits: ending such a process needs a control group or a sandbox. And if it traces the child, it holds back the report of the child's end, and `Run` waits until it ends. |
| The child does not end on SIGKILL (blocked inside the kernel, such as on a dead disk) | Known limit: `Run` waits for it, and its place stays taken. The other pools go on. |
| The daemon itself is killed | Known limit: a running child goes on until it ends by itself. |
| The group is empty when it is killed | The child has ended but is not collected yet, so the id is still taken and the kill ends nobody. |
| `waitid` fails | The system then has no such child any more, and its id may belong to somebody else. So the group gets no kill from then on, at a later deadline either. The child itself still gets one then, through `os.Process`, or the call could run past its deadline. On Linux `os.Process` knows whether the child was collected. Known limit: on macOS it can miss that for a moment (Go issue 13987), and the kill can hit another process. `Cmd.Wait` decides about the call. It should not happen: nothing else in the daemon collects a child. |
| The child is stopped, as by SIGSTOP | It has not ended. The call goes on until it does, or until the deadline. |
| macOS lets `waitid` return for a child that was only stopped | macOS 10.12 did so (Go issue 19314). The answer names the reason, and the wrapper asks again after 100 ms. This part is built and vetted for macOS and never ran there. |
| A zero byte in an argument or a value | Not started |
| Many failures in a row | The delay stays at the cap and does not overflow |

### Acceptance criteria

In the integration tier each program is the test binary run again in a helper mode, chosen by its first argument because
a child gets no other variable, except in T8 and in the one test that runs git.

| # | Criterion | Tests |
|---|---|---|
| 1 | A call that runs past its deadline returns a timeout error within the deadline plus 2 s, and no process of its group remains | T3 `should_kill_process_group_when_deadline_passes` (integration), also on cancel; T4 `should_return_within_deadline_plus_wait_delay_when_grandchild_holds_stdout_open` (integration), with a grandchild that left the group, at the deadline and after the child has ended by itself, with exit code 0 and with another; `should_time_out_when_only_the_spec_has_a_deadline` (integration); `should_kill_a_leftover_grandchild_when_the_child_has_ended` (integration), with and without the output in its hands; `should_kill_the_group_when_the_child_is_not_collected_yet`, `should_kill_the_group_twice_when_the_deadline_passes`, `should_kill_only_the_child_when_waitid_has_failed`, `should_kill_nothing_when_the_child_is_already_collected`, `should_report_the_child_when_the_caller_cancels_after_its_end`, `should_go_on_until_the_deadline_when_the_child_stops` and `should_leave_no_descriptor_open_when_calls_have_ended` (integration); `should_return_an_error_when_the_process_is_no_child` (unit). The helper processes ignore SIGTERM, so only a SIGKILL ends them. |
| 2 | Output past a cap sets the flag, keeps the bytes up to the cap and ends the group; memory stays bounded by the cap | T5 `should_return_truncated_flag_when_output_exceeds_cap` (integration), for each output, with a child that never stops writing; `should_return_whole_output_when_it_fills_the_cap_exactly` (integration); `should_kill_the_child_when_output_exceeds_cap_and_it_runs_on` (integration), for each output; `should_return_the_output_when_the_cap_is_the_largest_number` (integration) |
| 3 | No variable outside the list reaches a child; no error holds output or an environment value | T6 `should_pass_only_allow_listed_variables_when_parent_environment_has_secrets` (integration), for each tool; `should_return_exit_code_and_output_when_child_fails` (integration) |
| 4 | A child reads end of input at once and starts with the default SIGPIPE action | T7 `should_give_end_of_input_when_child_reads_stdin` (integration); T8 `should_end_child_by_sigpipe_when_its_reader_closes` (integration) |
| 5 | A bad `Spec` is refused before anything starts. A failed start is a typed error | `should_start_nothing_when_the_spec_is_refused` (unit), for each refusal of section 3; `should_return_typed_error_when_child_cannot_start` (integration); `should_run_in_the_directory_of_the_spec_when_a_child_starts` (integration) |
| 6 | Never more children than places; a waiter past its deadline starts nothing; a full pool holds up no other | T9 `should_limit_concurrent_processes_when_many_are_requested`, for each pool (unit, `testing/synctest`); T10 `should_give_up_waiting_for_a_slot_when_deadline_passes` (unit, `testing/synctest`); `should_end_the_child_at_the_deadline_of_the_call_when_it_waited_for_a_place` (unit, `testing/synctest`); `should_start_nothing_when_a_place_and_the_deadline_arrive_together` (unit); `should_refuse_every_call_when_a_pool_has_no_places` (unit); `should_run_the_program_when_the_pool_has_a_place` (integration) |
| 7 | The delay doubles from the base to the cap and starts again after a success | T11 `should_grow_delay_to_the_cap_and_reset_when_a_call_succeeds` (unit) |

T8 needs a program that sees which SIGPIPE action it was started with. The Go runtime hides it, and git sets the default
by itself. So the test builds a small Go program from `testdata` that reads what the runtime saved at its start.

### Verification steps

Those of section 9, and on Linux, in a pid namespace with 350 ids and busy processors: many calls of `Run` beside many
short processes that lead groups of their own. None of those ends by SIGKILL. The kill of a group after its child was
collected fails this.
