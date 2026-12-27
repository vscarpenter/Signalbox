# M1-14 · Implement the subprocess wrapper

Risk: high. The package starts external programs on the user's machine with the rights of the daemon. A fault can leave
a program running, block a collector, or hand a secret of the daemon's environment to a child. `spec.md` in this
directory was written before any code.

Branch: `feat/subprocess-wrapper`, created from `develop` at `cf6c0ce`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## feat/subprocess-wrapper` and nothing else.

Approval: the record of gate M0-18 (`tasks/v1-plan/todo.md`, "Gate M0-18 record", on `develop`). It approves the area
specs under the owner's standing approval of 2026-12-26 and not in the owner's own words. It names the specs as they
are on `develop` at `0800fa5`; the last commit that changed any of them is `1282665`. It lists M1-14 among the tasks it
opens.

## Goal

One package starts every external program with a required deadline, bounded output, a scrubbed environment and a kill
that reaches the whole process group, so that a hung or hostile `git` or `gh` cannot stall a collector, inherit the
daemon's environment or outlive its call.

## Scope

- `internal/proc`: `Find`, `Run`, three pools of running children, a back-off helper, typed errors.
- A source scan that fails when another package imports `os/exec` outside a test file or `internal/testutil/`.

## Out of scope

Each with its owner in `spec.md`: git flags and the command list, the `gh` probe, one pass per repository, the planted
vectors, the hook command. Also `README.md`, `AGENTS.md`, `CLAUDE.md`, `.claude/` and `tasks/v1-plan/`.

## Plan

- [x] Read the card, sections 2, 3, 5.1 to 5.4 and 6.1 of the collectors spec, ADR-0014, the notes of M0-01 and M0-03
- [x] Record the branch and `git status`; write this file
- [x] `spec.md`, committed alone
- [x] Stubs, tests, red run
- [x] Implementation, green run
- [x] `spec.md` changed in a commit of its own: the group is killed as soon as the child has ended
- [x] Red run and green run of that change
- [x] Changes to a scratch copy that show what each test catches
- [x] Project checks, self-review, staged diff, commits
- [x] Fixes of the independent review: `spec.md` first, then red run, code, green run, changes to a copy, checks
- [ ] Split: the scope of part 2 moves to M1-51, and one commit removes its files

## Acceptance criteria

Numbered as in `spec.md`, which pairs each with its tests.

1. A call that runs past its deadline returns a timeout error within the deadline plus 2 s, and no process of its group
   remains.
2. Output past a cap sets the truncation flag, keeps the bytes up to the cap and ends the group. Memory stays bounded by
   the cap.
3. No variable outside the list of the area spec reaches a child. No error holds output or an environment value.
4. A child reads end of input at once and starts with the default SIGPIPE action.
5. A bad `Spec` is refused before anything starts. A missing tool or a failed start is a typed error. Nothing panics.
6. Never more children run than their pool has places. A waiter past its deadline starts nothing. A full pool holds up
   no other.
7. The delay after failures doubles up to the cap and starts again after a success.
8. Outside test files `os/exec` is imported only under `internal/proc` and `internal/testutil/`.

## Assumptions

None is confirmed by the owner. The choices that the area spec leaves open are in `spec.md`, "Choices".

## Red run

Go 1.27.5 on linux/amd64, git 2.56.1. The stubs compile and return zero values.

1. `go test -count=1 ./internal/proc/`, exit 1. All tests fail on their assertions, except the eight rows of
   `TestExecImportScan` that expect no finding (see "Changes to a copy"). Among them:
   - `should_refuse_to_run_when_spec_has_no_deadline` and the other 11 refusals
   - `should_return_tool_absent_error_when_tool_is_not_installed`: `error = <nil>, want one of the kind "tool missing"`
   - `should_limit_concurrent_processes_when_many_are_requested/git_passes`:
     `after all calls: 7 children run and 7 were started, want 4 and 4`
   - `should_give_up_waiting_for_a_slot_when_deadline_passes`: `error = <nil>, want one of the kind "timed out"`
   - `should_grow_delay_to_the_cap_and_reset_when_a_call_succeeds`: `delays = [0s 0s ...], want [5s 10s ...]`
   - `should_fail_when_another_package_imports_os_exec`: `imports = [], want ["internal/a/a.go:3"]`
2. `go test -count=1 -tags=integration ./internal/proc/`, limited to the integration tests, exit 1. All 22 fail:
   - `should_kill_process_group_when_deadline_passes`, `should_return_within_deadline_plus_wait_delay_...` and
     `should_kill_a_leftover_grandchild_...`: `wait for the processes ["child" "grandchild"], of which 0 run`
   - `should_return_truncated_flag_when_output_exceeds_cap`: `error = <nil>, want one of the kind "truncated"`
   - `should_pass_only_allow_listed_variables_when_parent_environment_has_secrets`: `environment = []`
   - `should_give_end_of_input_when_child_reads_stdin`: `child read "", ...; want "0 bytes, ... null device true"`
   - `should_end_child_by_sigpipe_when_its_reader_closes`: `error = <nil>, want one of the kind "exit code"`
3. After the change of the spec, against the first implementation:
   `go test -race -count=1 -tags=integration -run 'TestKill|TestWaitDelay' ./internal/proc/`, exit 1:
   `should_kill_a_leftover_grandchild_when_the_child_has_ended/holding_the_output` fails after 2 s with
   `error = proc: probe: timed out, want none: the child has ended by itself`.

4. For the review, against the code of `5ac47f0` with the kill of the group behind a variable:
   `go test -race -count=1 -tags=integration ./internal/proc/`, exit 1:
   - `should_kill_the_group_when_the_child_is_not_collected_yet`:
     `the id of the child was free when its group was killed: no such process`
   - `should_return_within_deadline_plus_wait_delay_.../after_the_child_has_ended_with_exit_code_3`:
     `error = &proc.Error{Method:"probe", Kind:"exit code", ExitCode:3, ...}, want one of the kind "timed out"`

   The other tests that the review asked for pass there, because the code was right. The next table shows that each can
   fail.

Two tests were written after the code they check and never ran against a stub:
`should_kill_the_child_when_output_exceeds_cap_and_it_runs_on` and
`should_refuse_at_once_when_the_pool_is_full_and_the_spec_is_bad`. The table below shows that they can fail.

## Green run

The same commands with `-race`, exit 0:

- `go test -race -count=1 ./internal/proc/`
- `go test -race -count=1 -tags=integration ./internal/proc/`, about 4 s, nothing skipped

After the fixes of the review: also with `-count=10`, and 24 copies of the test binary at once on 12 processors, two
rounds each, six times: no failure. The first such run failed once in `should_go_on_until_the_deadline_when_the_child_stops`,
because the helper process could end before its own SIGSTOP took effect. The helper now waits, and the six runs came
after that. The tests cover 96.6 percent of the statements. What is missing are the errors of `os.Pipe` and the two
branches of `awaitEnd` named below.

## Changes to a copy

Each change was made alone in a copy of the module, and both tiers of `internal/proc` ran against it. All are caught.
The list ran again after the fixes of the review, with the rows from "The group is killed after" on as new ones.

| Change | Test that fails |
|---|---|
| No kill of the group; no group of its own | `should_kill_process_group_when_deadline_passes`, `should_kill_a_leftover_grandchild_when_the_child_has_ended` |
| No limit on the wait for the outputs; an output cut by it counts as a success | `should_return_within_deadline_plus_wait_delay_when_grandchild_holds_stdout_open` |
| Deadline of the spec replaced by 20 s | `should_time_out_when_only_the_spec_has_a_deadline`. The first version of this test did not catch it; it now checks how long the call took. |
| Environment inherited beside the list; `GH_TOKEN` or the parent's `GIT_DIR` on the list | `should_pass_only_allow_listed_variables_when_parent_environment_has_secrets` |
| Standard input of the daemon handed on | `should_give_end_of_input_when_child_reads_stdin` |
| SIGPIPE ignored by the parent instead of asked for | `should_end_child_by_sigpipe_when_its_reader_closes` |
| A full output does not end the call | `should_kill_the_child_when_output_exceeds_cap_and_it_runs_on` |
| Cap one byte too low; flag of standard error lost | `should_return_whole_output_when_it_fills_the_cap_exactly`; `should_return_truncated_flag_when_output_exceeds_cap/stderr` |
| Cancel called a timeout; path kept in the error; missing program not told apart; signal lost | `should_kill_process_group_when_the_caller_cancels`; `should_return_typed_error_when_child_cannot_start`; the SIGPIPE test |
| A place not returned; one pool in place of three | `should_limit_concurrent_processes_when_many_are_requested` |
| Context not asked again after a place came | `should_start_nothing_when_a_place_and_the_deadline_arrive_together` |
| Spec not checked before the wait for a place | `should_refuse_at_once_when_the_pool_is_full_and_the_spec_is_bad` |
| `Find` takes relative entries | `should_return_absolute_path_when_a_relative_entry_comes_first` |
| The delay doubles past half the cap | `should_not_overflow_when_failures_never_end` |
| The scan exempts nothing; `internal/glob` imports `os/exec` | The `should_pass_...` rows of the scan; `should_find_no_import_of_os_exec_when_the_repository_is_scanned` |
| The group is killed after the child was collected; the wait for the end collects the child | `should_kill_the_group_when_the_child_is_not_collected_yet` |
| A kill of the child can start after its end was seen | `should_report_the_child_when_the_caller_cancels_after_its_end` |
| The group is killed without a wait for the end of the child | `should_run_the_program_when_the_pool_has_a_place` and others |
| An id that belongs to no child counts as an ended child | `should_return_an_error_when_the_process_is_no_child` |
| An exit code hides an output that was cut | `should_return_within_deadline_plus_wait_delay_when_grandchild_holds_stdout_open`, exit code 3 |
| SIGTERM in place of SIGKILL, for the group and for the child | `should_kill_process_group_when_deadline_passes` and others |
| Standard error read with the cap of standard output | `should_return_truncated_flag_when_output_exceeds_cap/stderr` |
| The pool hands on the context without the deadline of the call | `should_end_the_child_at_the_deadline_of_the_call_when_it_waited_for_a_place` |
| A wait delay of 1 s; no wait delay for standard error | `TestWaitDelay` |
| Another working directory | `should_run_in_the_directory_of_the_spec_when_a_child_starts` |
| The output is lost beside a timeout | `should_kill_process_group_when_deadline_passes` |
| A cap of 0 for standard error is taken | `should_refuse_to_run_when_stderr_has_no_cap` |
| A read end of a pipe stays open, after a call or after a failed start | `should_leave_no_descriptor_open_when_calls_have_ended` |

No test shows three things: that `awaitEnd` goes on after EINTR, that it asks again when macOS reports a stop, and that
`Run` leaves the group alone when `waitid` fails. Linux gives no way to cause them from a test.

## Run in a pid namespace

This is the run of the reviewer, before and after the fix. The namespace has 350 ids. 20 busy loops keep the 12
processors occupied. For 8 s, 4 goroutines call `Run` with a program that ends at once. Beside them, 6 processes keep
starting bystanders, each the leader of its own group. Nobody else sends a signal. 5 runs each, on Linux 7.3:

| Code | Bystanders in a run | Of them ended by SIGKILL, run by run | Calls of `Run` that failed |
|---|---|---|---|
| `5ac47f0`, group killed after the child was collected | 59,134 to 61,096 | 3, 4, 9, 3, 9 | 15 of 70,796, each with `exit code -1: signal 9, killed` |
| With the fix | 42,776 to 62,528 | 0, 0, 0, 0, 0 | 0 of 60,619 |

## Checks

All from the repository root on linux/amd64:

- `make fmt-check`, `make test`, `make test-nocgo`, `go build ./...`,
  `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`: exit 0
- `grep -rl '"os/exec"' --include='*.go' . | grep -v '_test\.go'` lists `internal/proc/env.go`, `internal/proc/run.go`
  and `internal/testutil/gitfix/gitfix.go`
- `GOOS=darwin go vet ./internal/proc/` for amd64 and arm64, without and with the integration tag: exit 0. Nothing ran
  on macOS.
- `make ci`, which the card names, is on `develop` since `00f3739` and not on this branch. It runs after the merge.

## Review

One independent review of `develop...feat/subprocess-wrapper` at `5ac47f0`: 6 findings of the severity IMPORTANT and 4
of the severity NIT, none BLOCKING. All are fixed.

| Id | Severity | Finding | Fix and evidence |
|---|---|---|---|
| R-1 | IMPORTANT | The kill of the group came after the child was collected, and could hit another group | `awaitEnd` waits with `waitid` and `WNOWAIT`; then the group is killed, then `Cmd.Wait` collects. Red run 4; 0 hits in the pid namespace, 28 before. The kill at the deadline, on cancel and for a full output relied on the same order only on macOS, where the Go runtime cannot hold it back. It now never starts after the end of the child was seen. |
| R-2 | IMPORTANT | No test noticed a SIGTERM in place of SIGKILL | The helper processes ignore SIGTERM. Both changes are caught. |
| R-3 | IMPORTANT | No test noticed swapped caps | The other output has twice the cap in `TestOutput`. Caught. |
| R-4 | IMPORTANT | No test noticed that the wait for a place does not count | A test in a bubble: the place comes after 3 s of a timeout of 5 s, and the child ends after 5 s. Caught. |
| R-5 | IMPORTANT | Five more changes survived | One test or assertion for each, the count of the descriptors too. All caught. |
| R-6 | IMPORTANT | An exit code hid an output that did not end | "Timed out" whatever the exit code; `Result.ExitCode` keeps it. Red run 4. |
| R-7 | NIT | The callers do not learn of the kind "canceled" | A line in "For later tasks". The orchestrating session adds the kind to section 2.1 of the area spec. |
| R-8 | NIT | The package example showed a git call without the fixed flags | It shows `git version`, the one call that needs none. |
| R-9 | NIT | `/proc/<id of the daemon>/environ` was no known limit | Added to section 5 of `spec.md`; the goal says "inherit" and not "read". |
| R-10 | NIT | Part 1 brought no record of its verification | This file comes with part 1. The session merges both parts one right after the other. |

## Deviations

- Size. 557 lines of production Go with the fixes, 383 without comments and blank lines, over the limit of 400. The
  first cut, `Run` with all it needs, would have 456 lines. So the package is cut after what decides about a call before
  it starts: `proc.go`, `env.go` and `error.go` have 218 lines, `run.go`, `wait.go`, `pool.go` and `backoff.go` 339.
  Beside it: 1,454 lines of tests and a test program of 43 lines.
- `exec.Cmd.WaitDelay` is not used, although the card and finding V2-24 name it. The wait of 2 s is a read deadline on the
  pipes. With the field, `Cmd.Wait` does not say that an output was cut when the child also failed.
- A seventh kind of error, "canceled", beside the six of section 2.1 of the area spec (`spec.md`, section 4).
- The integration tests are in files that end in `_integration_test.go`, as `docs/testing.md` asks, and not in the
  `run_test.go` of the card. The planted tree of the import scan is in memory, as in `internal/clock`, and not in `testdata`.
- The card gives one list of variables. The area spec gives one for each tool, and the code follows the area spec: git
  gets no `GH_` variable and `gh` no `GIT_` variable.

## For later tasks

- M1-16, M1-22: a non-zero exit, a cut output and a timeout come as an `*proc.Error` beside a filled `Result`. `errors.AsType`
  gives the kind and the exit code. `Spec.Dir` is required, also for `git version`.
- M1-16: `GIT_CEILING_DIRECTORIES` is a list that git splits at each `:`. For a worktree below a directory with a `:` in
  its name the variable does not hold, and the check of the G2 answer has to.
- M1-20, M1-25: `proc.Limits` holds the three pool sizes of section 5.1 of the area spec, for the options struct.
- M1-20, M1-25: an error of the kind "canceled" is no failure of the repository. The caller ended the call itself, as the
  daemon does when it stops. It gives no health entry and no back-off.
- The SIGPIPE test reads a variable of the Go runtime through `-checklinkname=0`. A later Go release can rename it; the
  build of the test program then fails, and the test with it.

## Last verified state

2026-12-27, after the fixes of the review: both tiers pass on linux/amd64, with the race detector and with cgo off, and
all checks above ran again. A verification of the fixes follows; the orchestrating session records its result here.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- The orchestrating session adds the kind "canceled" to section 2.1 of the area spec. This task does not edit that file.

## Next action

The split into M1-14 and M1-51.
