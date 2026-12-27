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
that reaches the whole process group, so that a hung or hostile `git` or `gh` cannot stall a collector, read the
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

Two tests were written after the code they check and never ran against a stub:
`should_kill_the_child_when_output_exceeds_cap_and_it_runs_on` and
`should_refuse_at_once_when_the_pool_is_full_and_the_spec_is_bad`. The table below shows that they can fail.

## Green run

The same commands with `-race`, exit 0:

- `go test -race -count=1 ./internal/proc/`
- `go test -race -count=1 -tags=integration ./internal/proc/`, about 4 s, nothing skipped

Also with `-count=10`, and 24 copies of the test binary at once on 12 processors, twice each: no failure. The tests
cover 97.7 percent of the statements.

## Changes to a copy

Each change was made alone in a copy of the module, and both tiers of `internal/proc` ran against it. All are caught.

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

## Checks

All from the repository root on linux/amd64:

- `make fmt-check`, `make test`, `make test-nocgo`, `go build ./...`,
  `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`: exit 0
- `grep -rl '"os/exec"' --include='*.go' . | grep -v '_test\.go'` lists `internal/proc/env.go`, `internal/proc/run.go`
  and `internal/testutil/gitfix/gitfix.go`
- `GOOS=darwin go vet ./internal/proc/` for amd64 and arm64, without and with the integration tag: exit 0. Nothing ran
  on macOS.
- `make ci`, which the card names, does not exist yet (M0-19)

## Deviations

- Size. 496 lines of production Go, 345 without comments and blank lines. With comments that is over the limit of 400.
  The card's split point is used for the commits: `Run`, the environment and the errors are 395 lines, the pools and
  the back-off helper 101. It stays one branch, because the card gives this task both and M1-22 needs both. Beside it:
  1,248 lines of tests and a test program of 43 lines.
- `exec.Cmd.WaitDelay` is not used, although the card and finding V2-24 name it. The wait of 2 s is a read deadline on the
  pipes, for the reason in section 3 of `spec.md`.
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
- The SIGPIPE test reads a variable of the Go runtime through `-checklinkname=0`. A later Go release can rename it; the
  build of the test program then fails, and the test with it.

## Last verified state

2026-12-27: both tiers pass on linux/amd64, with the race detector and with cgo off. The checks above were run by the
implementer. An independent review of the diff and a verification follow; whoever fixes their findings, or the
orchestrating session, records the results here.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- Whether the area spec takes the kind "canceled" into its list of error kinds (section 2.1). The code has it either way
  until someone objects.

## Next action

The independent review of `develop...feat/subprocess-wrapper` against `spec.md`.
