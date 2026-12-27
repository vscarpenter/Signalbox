# M0-23 · Implement the data directory, the instance lock and the runtime file

Risk: high. The layout of the data directory and the form of the runtime file are a public interface, and
the modes of the directory and its files keep secrets from other users of the machine: the database, the logs and
later the hashes of the operator sessions are in it. The spec is [`spec.md`](spec.md).

Branch: `feat/data-directory`, created from `develop` at `cf6c0ce`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## feat/data-directory` and nothing else.

Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) opens this task. It approves the five
area specs under the owner's standing approval of 2026-12-26, not in the owner's own words, and names the commit it
approves: `develop` at `0800fa5`, where `1282665` is the last commit that changed one of them. This task takes sections
2.1 to 2.4 and rows 1 and 2 of section 3.4 of [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md).

Split: the address resolver of section 2.5 was built here in `d0cfd1e` and then taken off the branch. It moves to a
follow-up task, which the orchestrating session numbers and which merges before M0-35. "Deviations" says why.

## Goal

Two daemons never share one database, other users of the machine never read private files, and a command can read where
the daemon of a directory listens, on any port.

## Scope

- `internal/datadir`: resolve, create and check the directory; the instance lock; the runtime file and its reader.
- `internal/testutil/homeguard`: the helper that keeps this and later packages' tests in a temporary directory.
- Their tests, `spec.md` and this file.

## Out of scope

The list with the task that owns each item is in [`spec.md`](spec.md#out-of-scope). No command is added, and
`internal/cli` does not change.

## Plan

- [x] Read the card, the area spec, ADR-0009, the gate record and `docs/testing.md`
- [x] Record the branch and `git status`; write this file
- [x] `spec.md`, committed alone before any code
- [x] Stubs that compile, the tests, the red run
- [x] Implementation, the green run
- [x] Rules broken on purpose, to see that a test notices each
- [x] Project checks, self-review, staged diff inspected, commit
- [x] Take the address resolver and its tests off the branch; spec first; checks again

## Acceptance criteria

The 15 numbered criteria, each with its test or check, are in
[`spec.md`](spec.md#acceptance-criteria-and-verification-steps). All 15 are met on Linux. For macOS only the build and
`go vet` were run.

## Assumptions

None is confirmed by the owner. The first two are in `spec.md` as well.

- `Open` creates the last directory of the path and not its parents. The area spec does not say.
- An address in `runtime.json` needs a host and a port from 1 to 65535. It need not be a loopback address.
- The start time in `runtime.json` is the time of `Open`, not of `WriteRuntime`, so that a long migration does not make
  the daemon look younger.
- "Another user" means another id than the effective user id of the process.
- A runtime file is malformed when a known member has another type, when the address is not `host:port`, or when the time
  is not in the documented form. A missing pid or version is accepted, because no code decides by them.
- `ReadRuntime` does not look at the owner or the mode of the directory (see Follow-ups).

## Red run

Go 1.27.5 on linux/amd64. The final tests against stubs that compile and do nothing, in a copy of the module:
`go test -count=1 -tags=integration -v ./internal/datadir/`, exit 1. 22 of the 23 tests fail,
19 on their assertion and three while they prepare it, because the stub makes no directory or file:

| Test | Key line, shortened |
|---|---|
| `should_create_directory_with_mode_0700_when_missing` | `mode of .../signalbox: lstat ...: no such file or directory` |
| `should_refuse_to_start_when_directory_is_group_or_world_accessible` | `error = <nil>, want a RefusedError: ... has mode 0750, but it must be 0700` |
| `should_refuse_when_directory_is_a_symlink_or_owned_by_another_user` | `error = <nil>, want a RefusedError: ... is a symbolic link` |
| `should_fail_when_path_cannot_be_the_directory` | `Open(""): error = <nil>, want one that names the path` |
| `should_fail_with_lock_held_error_when_second_instance_starts` | `error = <nil>, want a LockHeldError` |
| `should_give_the_lock_to_one_when_several_start_in_a_new_directory` | `8 of 8 starts got the lock, want 1` |
| `should_free_the_lock_when_the_start_fails` | `error = <nil>, want one that names .../runtime.json` |
| `should_fail_when_the_lock_file_is_a_symlink` | `Open followed the link, want an error` |
| `should_free_the_lock_when_the_daemon_is_killed` | `error = <nil>, want a LockHeldError` |
| `should_write_runtime_file_with_mode_0600_when_umask_is_permissive` | `mode of .../runtime.json: lstat ...: no such file or directory` |
| `should_put_a_new_file_in_place_when_the_runtime_file_is_written_again` | prepares: `open .../runtime.json: no such file or directory` |
| `should_leave_no_temporary_file_when_the_runtime_file_cannot_be_replaced` | prepares: `mkdir .../runtime.json: no such file or directory` |
| `should_write_nothing_when_the_address_is_not_host_and_port` | `WriteRuntime("127.0.0.1"): error = <nil>, want ErrBadAddress` |
| `should_remove_runtime_file_when_shutdown_completes` | `read .../signalbox: ... no such file or directory` |
| `should_leave_runtime_file_alone_when_handle_is_closed` | prepares: `lstat .../signalbox: no such file or directory` |
| `should_replace_stale_runtime_file_when_lock_is_free_after_a_crash` | `has the files ["keep" "runtime.json" "runtime.json.tmp"], want ["keep" "signalbox.lock"]` |
| `should_ignore_members_when_the_reader_does_not_know_them` | `ReadRuntime = {PID:0 ...}, want {PID:7 ...}` |
| `should_report_no_runtime_file_when_it_is_malformed` | `ReadRuntime = {PID:0 ...}, <nil>; want ErrNoRuntimeFile` |
| `should_prefer_flag_then_environment_then_home_when_directory_is_resolved` | `Resolve("from-flag") = "", want ".../from-flag"` |
| `should_return_error_when_there_is_no_home_directory` | `Resolve = "" and no error, want an error` |
| `should_fail_test_run_when_resolved_directory_is_outside_the_temp_root` | `flag: error = <nil>, want one that says the path is outside` |
| `should_guard_the_outer_directory_again_when_an_inner_test_ends` | `Resolve = "", <nil>; want ".../signalbox"` |

`should_not_leave_the_lock_with_a_child_when_the_daemon_closes` passes on the stub, which has no lock to leave. It fails
when the lock file is opened without close-on-exec ("Rules broken on purpose").

The first red run was in this worktree, before the implementation, with the same command: 19 of the 20 tests of that time
failed, three tests of the resolver among them. Six tests were added after the implementation, for cases that the spec
names. For those, and for the three that fail while they prepare, the broken rules of the section after the next show an
assertion that fails.

When the resolver left, two of the tests above got their present name. `should_report_no_runtime_file_when_it_is_malformed`
is the half of a test that checks `ReadRuntime`; the other half checked the fallback to the default address. And
`should_write_nothing_when_the_address_is_not_host_and_port` took over the table of bad addresses from a test of the
resolver, because `checkAddress` stays. The table shows a run with the present tests.

## Green run

The same command on the implementation, exit 0, nothing skipped. `go test -race -count=20 -tags=integration
./internal/datadir/` passes as well. On Linux this settles the assumption in section 11 of the area spec: two opens in
one process conflict under `flock`.

## Rules broken on purpose

A script outside the repository breaks one rule at a time in a copy. Before the split it broke 66, and a test failed for
each. 59 of them belong to the part that stays: 51 in `internal/datadir`, 4 in its path guard, 4 in `homeguard`. They ran
again after the split, because `checkAddress` moved to `runtime.go` and some tests changed: a test failed for all 59, and
the unchanged control passed. The other 7 went with the resolver: its four sources, its variable, its check of a given
address, and `SIGNALBOX_ADDR` that `homeguard` no longer clears because nothing reads it.

The first round found one gap: nothing noticed a guard that is cleared, not restored, when an inner test ends. The nested
test now does.

All these runs had `HOME`, `SIGNALBOX_HOME` and a `SIGNALBOX_ADDR` of a person who has set them. The home directory was
empty afterwards.

Two rules have no test. A new directory gets 0700 with its creation and not only with the chmod: the moment between the
two cannot be seen from a test. And the message `lock <file>: <error>` for a file system without `flock`: none was
available.

## Checks

Run again after the split. All exit 0 in the worktree: `gofmt -l cmd internal tools` (prints nothing),
`go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`,
`make fmt-check`, `make vet`, `make test`, `make test-nocgo`, `go test -race ./internal/datadir/...` with and without
`-tags=integration`, `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./internal/datadir/...`, the same for
`linux/arm64`, and `go vet -tags=integration` of both packages for `darwin/amd64`.

Not checked: the tests on macOS (the scheduled job of M2-65), a network file system, and a run as root.

## Deviations

- Split. `internal/datadir` had 407 lines of production code by `wc -l`, which is how the plan measures the limit of 400
  (`tasks/v1-plan/plan.md`, section 2, D-01). The first version of this file counted 281, without comments and blank lines,
  and so kept the resolver. That was the wrong count. The card names the resolver as the split point, so it moves to the
  follow-up task. `d0cfd1e` has its code, its tests and their red and green runs.
- Size now, by `wc -l`: 346 lines of production code in `internal/datadir` (`datadir.go` 207, `runtime.go` 139). The test
  helper `homeguard` has 62 lines, which only tests import; with it the sum is 408. Tests: 703 lines. The card expects
  about 260 lines of production code, 60 of them for the resolver.
- The card has 12 tests. Nine are here under their names, and of a tenth, on a malformed runtime file, the half that checks
  the reader. The other half and two tests are for the resolver. The 13 other tests here are for cases that the spec names:
  two processes, several starts at once, a failed start, a closed handle, a failed write, bad addresses, paths that cannot
  be used, and the nested guard.
- No difference between the card and the area spec was found for the part that stays.
- `should_prefer_flag_then_environment_then_home_when_directory_is_resolved` is in the unit tier, as the card has it. It
  writes no file, but its guard makes a temporary directory.

## Follow-ups

- The follow-up task for the resolver: the function of section 2.5 of the area spec with `SIGNALBOX_ADDR`, the default
  address and the source; its tests; and `homeguard`, which has to clear `SIGNALBOX_ADDR` once something reads it.
  `checkAddress`, `ErrBadAddress` and `ReadRuntime` are here for it to use.
- M1-17, M1-44: `ReadRuntime` trusts the directory it is given. `SIGNALBOX_HOME` or `--data-dir` can name a directory of
  another user, whose `runtime.json` then says where the command connects. The daemon refuses such a directory. Whether
  the commands should is for their specs; from M2-04 on the owner check of the socket covers it.
- M0-24: the check of `backups/`, `shadow/` and the database files needs the rules of `refusal` in `datadir.go`, for
  files with mode 0600. It is not exported yet, because nothing uses it.
- M0-35: a daemon calls `RemoveRuntime` before `Close`. `Open` wants an absolute path and an existing parent.
- `docs/testing.md` could name `homeguard.New(t)` beside the rule that no test uses `~/.signalbox`. Not done here: the
  card does not list the file.

## Last verified state

The implementer ran every check above on the code of the commit that adds this text. An independent review and a
verification follow; the fixer or the orchestrating session records their results here.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- The recovery plan of the store (section 8.5 of the store spec) is not confirmed by a person. Until it is, nobody
  proposes a merge of store code into `main`.
- Point 46 of [`tasks/cross-review-2/todo.md`](../cross-review-2/todo.md), whether `SIGNALBOX_ADDR` and the function with
  the four sources are built at all: it goes with the follow-up task. The owner has not struck them.
- A missing parent of the data directory: `Open` fails. The area spec does not say what happens (see Assumptions).

## Next action

The independent review of this branch against `spec.md`, then its findings, then the merge into `develop`. M0-24 is the
next task that builds on it.
