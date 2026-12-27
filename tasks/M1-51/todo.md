# M1-51 · Start children, wait for them and limit how many run

Risk: high. The contract is [`spec.md`](spec.md), with section 10 of [`tasks/M1-14/spec.md`](../M1-14/spec.md). The
orchestrating session split this task off M1-14 on 2026-12-27, under the plan's rule for a task that goes over 400 lines of
production code. The next upkeep of the plan adds its card.

Branch: `feat/subprocess-run`, stacked on `feat/subprocess-wrapper` at `9322f6f`, in a linked worktree. `git status` was
clean before the first edit.

## Plan

- [x] Spec first, in a commit of its own.
- [x] Bring the code and its tests back with `git revert` of `951b308`, which only removed files.
- [x] Green run and project checks.
- [x] Verification together with M1-14, by an agent that wrote no part of them.
- [ ] Merge into `develop` directly after M1-14, with one push for both, so that no pushed state lacks this part.

## Size

`run.go` (170 lines by `wc -l`), `child.go` (63), `wait.go` (49), `pool.go` (70) and `backoff.go` (31), together 383 lines of
  production Go. `run_test.go`, `pool_test.go`, `backoff_test.go`, `run_integration_test.go`,
  `helper_integration_test.go` and `pool_integration_test.go`, together 1,128 lines of tests. A test program of 43 lines
  under `testdata/sigpipe`.

## On this branch

Run by the orchestrating session on 2026-12-27 after the revert, on linux/amd64:

- `git diff 958023f -- internal/proc` prints nothing.
- `make fmt-check`, `make test` and `make test-nocgo`: exit 0.
- `GOOS=darwin GOARCH=arm64 go vet -tags=integration ./internal/proc/`: exit 0.

The sections up to "Review" are from the work on M1-14. The code was written, reviewed and fixed there before the split, so
the runs are of the whole package.

## macOS: what is only built and vetted there

- `awaitEnd` in `wait.go` calls `waitid` by its number and reads the reason from the answer. macOS 10.12 let the call
  return for a child that was only stopped (Go issue 19314). Then the reason is none of the three ways to end, and
  `awaitEnd` asks again after 100 ms. In the kernel source that Apple publishes today, `waitid` leaves out a stopped
  child unless WSTOPPED is asked for, and leaves an ended child as it is with WNOWAIT.
- The Go runtime can send a signal to a process id that was just collected on macOS (Go issue 13987). `Run` holds back
  every kill of the child after its end was seen, so this can happen only after `waitid` has failed.
- `should_go_on_until_the_deadline_when_the_child_stops` would show a mistake in the first point on macOS.
- Nobody ran any of this on macOS.

## Red run

Go 1.27.5 on linux/amd64, git 2.56.1. The stubs compile and return zero values.

1. `go test -count=1 ./internal/proc/`, exit 1. All tests fail on their assertions, except the eight rows of
   `TestExecImportScan` that expect no finding (see "Changes to a copy"). Of this part:
   - `should_limit_concurrent_processes_when_many_are_requested/git_passes`:
     `after all calls: 7 children run and 7 were started, want 4 and 4`
   - `should_give_up_waiting_for_a_slot_when_deadline_passes`: `error = <nil>, want one of the kind "timed out"`
   - `should_grow_delay_to_the_cap_and_reset_when_a_call_succeeds`: `delays = [0s 0s ...], want [5s 10s ...]`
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
| Environment inherited beside the list | `should_pass_only_allow_listed_variables_when_parent_environment_has_secrets` |
| Standard input of the daemon handed on | `should_give_end_of_input_when_child_reads_stdin` |
| SIGPIPE ignored by the parent instead of asked for | `should_end_child_by_sigpipe_when_its_reader_closes` |
| A full output does not end the call | `should_kill_the_child_when_output_exceeds_cap_and_it_runs_on` |
| Cap one byte too low; flag of standard error lost | `should_return_whole_output_when_it_fills_the_cap_exactly`; `should_return_truncated_flag_when_output_exceeds_cap/stderr` |
| Cancel called a timeout; path kept in the error; missing program not told apart; signal lost | `should_kill_process_group_when_the_caller_cancels`; `should_return_typed_error_when_child_cannot_start`; the SIGPIPE test |
| A place not returned; one pool in place of three | `should_limit_concurrent_processes_when_many_are_requested` |
| Context not asked again after a place came | `should_start_nothing_when_a_place_and_the_deadline_arrive_together` |
| Spec not checked before the wait for a place | `should_refuse_at_once_when_the_pool_is_full_and_the_spec_is_bad` |
| The delay doubles past half the cap | `should_not_overflow_when_failures_never_end` |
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
| A read end of a pipe stays open, after a call or after a failed start | `should_leave_no_descriptor_open_when_calls_have_ended` |

No test shows two things: that `awaitEnd` goes on after EINTR, and that it asks again when macOS reports a stop. The
verifier found a way to run the second by hand on Linux: with
`WSTOPPED` added to the options in a copy of `wait.go`, Linux reports the stop as macOS 10.12 did, and all tests pass. With
the upper bound of the reason removed as well, `should_go_on_until_the_deadline_when_the_child_stops` fails.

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
- `grep -rl '"os/exec"' --include='*.go' . | grep -v '_test\.go'` lists `internal/proc/env.go`, `internal/proc/run.go`,
  `internal/proc/child.go` and `internal/testutil/gitfix/gitfix.go`
- `GOOS=darwin go vet ./internal/proc/` for amd64 and arm64, without and with the integration tag: exit 0. Nothing ran
  on macOS.
- `make ci`, which the card names, is on `develop` since `00f3739` and not on this branch. It runs after the merge.

## Review

The findings of the review of M1-14 at `5ac47f0` that are about this part. The numbers are those of the review.

| Id | Severity | Finding | Fix and evidence |
|---|---|---|---|
| R-1 | IMPORTANT | The kill of the group came after the child was collected, and could hit another group | `awaitEnd` waits with `waitid` and `WNOWAIT`; then the group is killed, then `Cmd.Wait` collects. Red run 4; 0 hits in the pid namespace, 28 before. The kill at the deadline, on cancel and for a full output relied on the same order only on macOS, where the Go runtime cannot hold it back. It now never starts after the end of the child was seen. |
| R-2 | IMPORTANT | No test noticed a SIGTERM in place of SIGKILL | The helper processes ignore SIGTERM. Both changes are caught. |
| R-3 | IMPORTANT | No test noticed swapped caps | The other output has twice the cap in `TestOutput`. Caught. |
| R-4 | IMPORTANT | No test noticed that the wait for a place does not count | A test in a bubble: the place comes after 3 s of a timeout of 5 s, and the child ends after 5 s. Caught. |
| R-5 | IMPORTANT | Five more changes survived | One test or assertion for each, the count of the descriptors too. All caught. |
| R-6 | IMPORTANT | An exit code hid an output that did not end | "Timed out" whatever the exit code; `Result.ExitCode` keeps it. Red run 4. |

## Verification

An Opus agent that wrote no part of the package verified M1-14 at `9322f6f` and this branch at `7292335` on 2026-12-27.
Verdict: pass, with five minor points. All are taken up here:

| Finding | Action | Evidence |
|---|---|---|
| V-1: at the deadline only the child is killed, and its group after the end of the child. A process of the group that traces the child holds that end back, and the call hangs. The code of `5ac47f0` did the same. | fixed: the group is killed right after the child, and once more after its end | Red: `1 kills of the group, want 2` in `should_kill_the_group_twice_when_the_deadline_passes`. The probe of the verifier, a grandchild that traces the child: the call had not returned 6 s after the deadline before, it returned after 1 ms after. |
| V-2: two comments in `run.go` said more than the code does | fixed | read |
| V-3: two changes survived both tiers: a full standard error that does not end the call, and a cap of the largest number that overflows | two tests: `should_kill_the_child_when_output_exceeds_cap_and_it_runs_on` for each output, and `should_return_the_output_when_the_cap_is_the_largest_number` | The code was right. In a copy, each change now fails its test. |
| V-4: both specs called section 10 "reviewed", but it changed after the review | fixed in both | read |
| V-5: there is a way to run the macOS branch of `awaitEnd` on Linux | noted under "Changes to a copy" | read |

After the fixes: `go test -race -count=3 -tags=integration ./internal/proc/`, `make fmt-check`, `make test`, `make test-nocgo`
and the vet for macOS exit 0.

The same agent then verified these fixes at `76df93a` and `44f98cb`. Verdict: fail, with one important and two minor points:

| Finding | Action | Evidence |
|---|---|---|
| V-6, important: the new kill at the deadline can hit somebody else's group if `waitid` has failed. `Run` is in `Cmd.Wait` then, which can collect the child between the kill of the child and that of the group. No supported system is known on which `waitid` fails while the child is ours. With a forced failure, 5 of 352,077 bystanders were hit. | fixed: once `waitid` has failed, the group is left alone. The kills are in `child.go` now, because `Run` had 57 lines; the move alone kept all tests green. | Red after the move: `error <nil>, killed true, 1 kills of the group; want the child killed and no group` in `should_kill_only_the_child_when_waitid_has_failed`. Green with the guard. |
| V-7: a process that left the group and traces the child still blocks the call | named as a known limit in section 10 of the spec of M1-14 | read |
| V-8: the list of rows that changed after the review was not complete | completed there | read |

`should_kill_nothing_when_the_child_is_already_collected` closes a gap that the same report names: no test noticed a kill of
the group after a failed kill of the child. In a copy, seven rules of `child.go` were broken one at a time, and a test failed
each time.

The same agent verified that at `1938386` and `b53270c`. The behavior holds: no race and no deadlock, none of 677,080 bystanders
hit with a working `waitid`, and none on Linux with one that fails. Both merges pass `make ci` and `make test-nocgo` on
`develop` at `7bf0cdd`. The verdict was still fail, for words alone. With `waitid` forced to fail and the `os` package as on
macOS, the kill of the child itself hit 21 of 612,211 bystanders, and a comment and a row of the spec said that this cannot be.
The kill stays, because the call could otherwise run past its deadline; it is a known limit now. The closing commits correct
these words as the agent proposed, and two smaller ones. Nobody has read them again before the merge.

## Deviations

- `exec.Cmd.WaitDelay` is not used, although the card and finding V2-24 name it. The wait of 2 s is a read deadline on the
  pipes. With the field, `Cmd.Wait` does not say that an output was cut when the child also failed.
- The integration tests are in files that end in `_integration_test.go`, as `docs/testing.md` asks, and not in the
  `run_test.go` of the card.

## For later tasks

- M1-16, M1-22: a non-zero exit, a cut output and a timeout come as an `*proc.Error` beside a filled `Result`. `errors.AsType`
  gives the kind and the exit code.
- M1-16, M1-22: `Spec.Dir` is required, for `git version` too.
- M1-16: git splits `GIT_CEILING_DIRECTORIES` at each colon, so a path with a colon needs a look there.
- M1-20, M1-25: an error of the kind "canceled" is no failure of the repository. It gives no health entry and no back-off.
- M2-65: its macOS job is the first run of `awaitEnd` and of these tests on macOS.
- M1-20, M1-25: `proc.Limits` holds the three pool sizes of section 5.1 of the area spec, for the options struct.
- The SIGPIPE test reads a variable of the Go runtime through `-checklinkname=0`. A later Go release can rename it; the
  build of the test program then fails, and the test with it.

## Last verified state

The commit that records the third verification, which changes one comment and no statement of the program: the tests of `internal/proc` with the race detector three times, `make fmt-check`,
`make test`, `make test-nocgo` and the vet for macOS exit 0, run by the orchestrating session.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Next action

Both merges into `develop` and one push. M1-15 is the first task that uses the package.
