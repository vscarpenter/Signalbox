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

Split: the address resolver of section 2.5 was built here in `d0cfd1e` and then taken off the branch, for a follow-up
task. "Deviations" says why. On 2026-12-27 the owner struck the variable `SIGNALBOX_ADDR`, and the session dropped the
resolver with it, so that task is not done; see "Open decisions".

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
- [x] Fix the findings of the independent review; spec first; tests before code; checks again
- [x] Fix the findings of the verification; spec first; tests before code; checks again

## Acceptance criteria

The 15 numbered criteria, each with its test or check, are in
[`spec.md`](spec.md#acceptance-criteria-and-verification-steps). All 15 are met on Linux. For macOS only the build and
`go vet` were run.

## Assumptions

None is confirmed by the owner. The first two are in `spec.md` as well, and so are the six points under "Beyond the area
spec", which came from the review and the verification.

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

## Red and green run of the fixes

The tests were written first and ran against the code of `5eb41a7`: `go test -count=1 -timeout 60s -tags=integration
./internal/datadir/ ./internal/testutil/homeguard/`, exit 1.

| Test | Finding | Key line, shortened |
|---|---|---|
| `should_fail_when_path_cannot_be_the_directory` | R-2 | `error = create the data directory: mkdir .../missing/signalbox: no such file or directory, want a RefusedError: ... because .../missing does not exist` |
| `should_refuse_the_path_when_it_begins_with_a_tilde` | R-2 | `{flag:~ ...}: Resolve = ".../001/~", <nil>; want a RefusedError` and three more forms |
| `should_name_a_command_that_a_shell_can_run_when_the_path_has_special_characters` | R-7 | `chmod 700 .../my data: exit status 1: chmod: cannot access '.../my': No such file or directory` |
| `should_refuse_to_start_when_directory_is_group_or_world_accessible/0500` | R-8 | `error = open the lock file: ... permission denied, want a RefusedError: ... has mode 0500` |
| `should_fail_when_the_lock_file_is_a_symlink` | R-8 | `error = ... too many levels of symbolic links, want a RefusedError` |
| `should_report_no_runtime_file_at_once_when_it_is_a_named_pipe` | R-9 | `writer false: ReadRuntime still waits after 5 seconds`, and the same with a writer that is silent |
| `should_read_only_the_first_16_kib_when_the_file_is_larger` | R-9 | `ReadRuntime = {PID:1 ...}, <nil>; want ErrNoRuntimeFile` |

The tests for R-1, R-3, R-4 and R-5 passed at once, because the code was right and only a test was missing. For them the
red run is a broken rule: seven of those that the review named (three masks, `O_TRUNC`, the error of the write, IPv6,
port 65535) pass the tests of `5eb41a7` and fail the tests here. With the fixes the same command exits 0, nothing skipped, and 20 runs under the race
detector pass as well.

## Red and green run after the verification

**V-1, the test that failed at random.** One test set a limit of 10 bytes for the size of files, for the whole test
process. Without `-count`, `go test` lets the test binary write a log of the files and variables that the tests use, and
passes it with `-test.testlogfile`. The log goes to disk in blocks of 4 KiB. When a block was full while the limit held,
the write failed, and so did the package, after `PASS`:
`testing: can't write .../testlog.txt: ... file too large`. Whether that happens depends on the length of `TMPDIR`, on
random digits in the names of the temporary directories, and on `PATH`, because each directory in it gives a line.
`-count` turns the log off, so no run with it can show the failure.

The compiled test binary with `-test.testlogfile`, 400 runs for each length of `TMPDIR`, on the code of `33f3fe9` and on
the fix. `go test` puts the `bin` directory of Go first in `PATH`, so the first two columns are what it does:

| Length of `TMPDIR` | `PATH` as in `go test`: before | After | `PATH` of the shell: before | After |
|---|---|---|---|---|
| 42 | 12 | 0 | 56 | 0 |
| 49 | 186 | 0 | 3 | 0 |
| 53 | 75 | 0 | 1 | 0 |
| 54 | 0 | 0 | 64 | 0 |
| 58 | 115 | 0 | 30 | 0 |
| 63 | 6 | 0 | 239 | 0 |
| 67 | 1 | 0 | 75 | 0 |
| 72 | 59 | 0 | 99 | 0 |
| 76 | 12 | 0 | 24 | 0 |

Also after the fix: 0 of 2720 runs for all lengths from 42 to 110 but 43, 40 runs each; 0 of 200 with the race detector and
0 of 200 with `-cover`, at 49 and 63. Plain `go test -tags=integration ./internal/datadir/` with a new `TMPDIR` of 49
characters for each run, so that no result comes from the cache: 14 of 40 fail before, 0 of 100 after.
`make test-integration` on `33f3fe9` with 49 characters: 4 of 10 fail. `make test` on the fix: 0 of 10 with 49 and 0 of
3 with 63 characters.

The test is now in a child process that it starts itself, with no flag but the name of the test. The child lifts the limit
before it ends: a first version did not, and failed under `-cover`, where the child writes a file at its end.

**V-2, a new directory that is not private.** The test ran first against the code of `33f3fe9`:
`go test -count=1 -tags=integration ./internal/datadir/`, exit 1.

| Test | Key line, shortened |
|---|---|
| `should_refuse_and_remove_a_new_directory_when_it_is_not_private` | `error = <nil>, want a RefusedError: ... cannot be private, because the file system there does not keep permissions`, and `has the files ["home" "signalbox"], want ["home"]` |

The test passes another user id, so the new directory fails the check by its owner. The case of the finding, a mode that
does not hold, was run by hand: two starts with a small FUSE file system that shows every object with mode 0777. It was
mounted in a user and mount namespace of its own, without root, once with a chmod that does nothing and once with one that
fails.

| Chmod | Code | First start | Left on disk | Second start |
|---|---|---|---|---|
| does nothing | `33f3fe9` | Holds the directory with mode 0777 | The directory | Refused: `has mode 0777 ... run: chmod 700`, which exits 0 and changes nothing |
| fails | `33f3fe9` | The bare error of the chmod | The directory with mode 0777 | The same |
| does nothing | Fix | Refused with the new message | Nothing | The same as the first |
| fails | Fix | Refused with the new message | Nothing | The same as the first |

## What the tests change for the whole process

Every test of this branch was read for this after V-1. No test is parallel, so nothing runs beside a change.

| Change | Where | Undone | Can it break the run |
|---|---|---|---|
| Limit of the file size, and `SIGXFSZ` ignored | `writeInPart` | In the child process, before it ends | Not any more: it holds in the child only |
| Umask 0, 022 and 0177 | `setUmask`, in the tests of the new directory and of the mode of the runtime file | `t.Cleanup` | No. It counts only when a file is created. The test process opens its log and its profiles before the first test or after the last one, and `go test` creates its own files in another process. |
| Working directory | `t.Chdir`, in four tests | By `testing` | No. `go test` passes absolute paths. |
| `HOME`, `SIGNALBOX_HOME` | `t.Setenv` only, most of it in `homeguard.New` | By `testing` | No |
| The path guard of `internal/datadir` | `homeguard.New` | `t.Cleanup` puts the former one back | No |

No test calls `os.Setenv`, sets a flag, or changes a setting of the Go runtime. The children that the tests start are killed
or have ended when the test ends.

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

After the fixes the script breaks 94 rules, those of the review among them: the masks 0066, 0044 and 0011 and each single
bit left out, `O_TRUNC` for `O_EXCL`, the error of the write dropped, an IPv6 host refused, a test helper imported and the
guard set by product code. The unchanged control passes, and a test fails for 90 of the 94.

After the verification it breaks 99. New are: a new directory accepted right after the chmod, as before; refused with the
message for an existing one; left on disk; and an existing directory removed like a new one. The rule that the error of the
chmod is returned is gone: the mode decides now. The control passes, and a test fails for 94 of the 99. The other five are
the first five rows here. These rules have no test:

| Rule | Why not |
|---|---|
| A new directory gets 0700 with its creation and not only with the chmod | A test cannot see the moment between the two. |
| The error of closing `runtime.json.tmp` is returned | Only some file systems report a failed write that late, such as NFS. |
| The lock file is closed when another daemon has the lock | Only a descriptor stays open, and the command that gets this error ends. The lock of the other daemon is not touched. |
| When a refused new directory cannot be removed, the error says so | Something would have to put a file in it between the creation and the removal. |
| When a new directory cannot be looked at, the error says why | The directory would have to vanish right after its creation. |
| A refused new directory is removed only when it is empty, and a file in its place stays | Another program would have to act between the creation and the removal. The code calls `rmdir`, which removes nothing else. |
| A new directory is refused for its mode, and not only for its owner | No file system of a test ignores a chmod. The check is the same function, and the run by hand above shows it. An earlier version of this table said that this chmod does not fail on a local disk. That missed a chmod that does nothing. |
| `lock <file>: <error>` for a file system without `flock` | None was available. |
| A failed `Stat` of the open `runtime.json` | It does not fail for an open file on a local disk. |

## Checks

Run again after the fixes of the verification. All exit 0 in the worktree: `gofmt -l cmd internal tools` (prints nothing),
`go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`,
`make fmt-check`, `make vet`, `make test`, `make test-nocgo`, `go test -race` of `internal/datadir` and `homeguard` without
the tag and 20 times with `-tags=integration`, `go test -cover` with the tag, and for `darwin/arm64`, `darwin/amd64` and
`linux/arm64` with cgo off `go build ./internal/datadir/...` and `go vet -tags=integration` of both packages. `HOME` was an
empty directory, and it was empty afterwards.

Correction: the version of this file in `33f3fe9` lists `make test` with exit 0. That run did happen, but it was luck.
`make test` runs `go test` without `-count`, and with the test of V-1 it failed in a part of the runs. The checks with
`-count` beside it could not show that. One pass of `make test` is weak evidence for a second reason: `go test` prints a
stored result, marked `(cached)`, when nothing it knows of has changed. The runs of `make test` listed above each had a new
`TMPDIR`, and none of them was cached for `internal/datadir`.

Not checked: the tests on macOS (the scheduled job of M2-65), a network file system, a real FAT or exFAT disk, and a run as
root.

## Deviations

- Split. `internal/datadir` had 407 lines of production code by `wc -l`, which is how the plan measures the limit of 400
  (`tasks/v1-plan/plan.md`, section 2, D-01). The first version of this file counted 281, without comments and blank lines,
  and so kept the resolver. That was the wrong count. The card names the resolver as the split point, so it moves to the
  follow-up task. `d0cfd1e` has its code, its tests and their red and green runs.
- Size now, by `wc -l`: 400 lines of production code in `internal/datadir` (`datadir.go` 237, `runtime.go` 163), 54 of them
  from the fixes of the review and the verification. That is the limit, so nothing more fits on this branch. The test helper
  `homeguard` has 62 lines, which only tests import; with it the sum is 462.
  Tests: 1047 lines, 120 of them the scan in `homeguard`. The card expects about 260 lines of production code, 60 of them
  for the resolver.
- The card has 12 tests. Nine are here under their names, and of a tenth, on a malformed runtime file, the half that checks
  the reader. The other half and two tests are for the resolver. The 22 other tests in `internal/datadir` are for cases that
  the spec names: two processes, several starts at once, a failed start, a closed handle, a failed write, bad addresses,
  paths that cannot be used, the nested guard, and since the review and the verification the cases of their findings.
- No difference between the card and the area spec was found for the part that stays. The code goes beyond the area spec in
  six points: a path that begins with `~`, a missing parent, a directory without a bit of its owner, the quotes in the
  chmod command, a new directory whose permissions do not hold, and a link in place of the lock file.
  [`spec.md`](spec.md#beyond-the-area-spec) has each with its reason. The area spec is not changed.
- `~` is refused and not expanded. A refusal that says what to write is the safer reading: a shell would have expanded it,
  except in `--data-dir=~/x`, and a daemon that made a directory named `~` would hide the mistake.
- `should_prefer_flag_then_environment_then_home_when_directory_is_resolved` is in the unit tier, as the card has it. It
  writes no file, but its guard makes a temporary directory.

## Follow-ups

- Struck: the follow-up task M0-47 for the resolver with `SIGNALBOX_ADDR`; see "Open decisions". Its number is not used
  again.
- M1-17, M1-44: `ReadRuntime` trusts the directory it is given. `SIGNALBOX_HOME` or `--data-dir` can name a directory of
  another user, whose `runtime.json` then says where the command connects. The daemon refuses such a directory. Whether
  the commands should is for their specs; from M2-04 on the owner check of the socket covers it.
- M0-24: the check of `backups/`, `shadow/` and the database files needs the rules of `refusal` in `datadir.go`, for
  files with mode 0600, and the quotes of `shellWord` in its chmod command. Neither is exported yet, because nothing uses
  them. What it creates needs the check after the creation as well (V-2). If it removes a directory that it refuses, it
  calls `rmdir`, which cannot delete a file.
- M0-35: `errors.As` finds the errors of `Open`; a type assertion does not find each of them. An error can have two lines
  when a refused directory cannot be removed. A daemon calls `RemoveRuntime` before `Close`. `Open` wants an absolute path and an existing parent. For
  `~/.signalbox` the parent is the home directory.
- M2-63 compares the messages of section 3.4 of the area spec. The chmod command has its path in single quotes when the
  path has a special character, and the refusals under "Beyond the area spec" are new. Whoever next changes the area spec
  can take the six points over.
- M2-66: the operator documentation can say that the data directory needs a file system that keeps permissions, and that a
  Windows drive in WSL2 may not. It can also name the known case in `spec.md`: for a directory that a person has made on such
  a file system, the chmod command of the message changes nothing.
- A parent that is a symbolic link to nothing is called missing (V-4). `spec.md` has it as a known case. To name the link
  takes a few lines in `createOrCheck`; the next task that changes this function can add them.
- `docs/testing.md` could say that a test which sets a limit for its whole process belongs in a child process, and that
  `-count` hides a failure of the log of `go test`. Not done here: the card does not list the file.
- `docs/testing.md` could name `homeguard.New(t)` beside the rule that no test uses `~/.signalbox`. Not done here: the
  card does not list the file.

## Review

One independent review of `5eb41a7`: three findings IMPORTANT, six NIT, none BLOCKING. All nine were reproduced or read in
the code, and all are fixed.

| Id | Severity | Finding | Action | Evidence |
|---|---|---|---|---|
| R-1 | IMPORTANT | A mask of 0066, 0044 or 0011 for "any group or other bit" passes every test | Fixed: the table has the six single bits too | With each of the three masks, and with each single bit left out, `should_refuse_to_start_when_directory_is_group_or_world_accessible` fails |
| R-2 | IMPORTANT | With a missing parent the error does not say what to do; `~` makes a directory of that name | Fixed: both are refused, with what to do | Red and green run above. The test compares the whole message |
| R-3 | IMPORTANT | `O_EXCL` has no test, and the list of rules without one is not complete | Fixed: a test with a link at `runtime.json.tmp`, one for a write that stops half way, and the full list | Both tests fail with the rule broken. The list is under "Rules broken on purpose" |
| R-4 | NIT | No test of an IPv6 address or of port 65535 | Fixed: `[::1]:65535` is written and read back | The test fails when `checkAddress` refuses either |
| R-5 | NIT | Nothing enforces that only tests call `SetPathGuard` | Fixed: a scan of the source in the unit tier, for `SetPathGuard` and for every package below `internal/testutil` | The scan fails when `runtime.go` uses either. The hook did not change |
| R-6 | NIT | `ErrBadAddress` is exported and its use not said | Fixed: the comment of `WriteRuntime` names it | Read |
| R-7 | NIT | The chmod command is wrong for a path with a space | Fixed: single quotes when they are needed | The test runs the command with `sh` for four such names |
| R-8 | NIT | Two bare system errors at the lock file | Fixed: a link is refused by name, and a directory without a bit of its owner gets the message with the chmod command | Red and green run above |
| R-9 | NIT | `ReadRuntime` waits for ever on a named pipe and reads a file of any size | Fixed: it opens without waiting, takes a regular file only and reads 16 KiB | Red and green run above. The test has a deadline of five seconds |

An independent verification of `33f3fe9` confirmed the nine and did not pass the branch: one finding BLOCKING, one
IMPORTANT, three NIT. All five were reproduced on `33f3fe9`.

| Id | Severity | Finding | Action | Evidence |
|---|---|---|---|---|
| V-1 | BLOCKING | A test limits the size of files for the whole test process, so `go test` without `-count`, and `make test`, fail at random | Fixed: the part with the limit runs in a child process | "Red and green run after the verification": up to 239 of 400 runs fail before, 0 after |
| V-2 | IMPORTANT | `Open` accepts a new directory whose mode does not hold. The next start refuses it with a command that changes nothing | Fixed: a new directory is checked like an existing one. The refusal names the file system and another place, and removes the directory. A chmod that fails takes the same way | Red and green run, and the run by hand on a FUSE file system |
| V-3 | NIT | Under umask 0177 a start between the creation and the chmod gets `*RefusedError`, not `*LockHeldError` | Fixed in `spec.md`, "Edge Cases" | Reproduced: 113 of 2400 starts. The behavior is as before |
| V-4 | NIT | A parent that is a symbolic link to nothing is called missing | Named as a known case in `spec.md`; see "Follow-ups". The code has no line left for it | Reproduced: `mkdir` then says `File exists` |
| V-5 | NIT | A default ACL can take reading or writing from the owner of the lock file, as a umask can | Fixed in `spec.md`: the row names the ACL | Reproduced with `default:user::r-x`: the lock file has mode 0400 and the second start fails |

## Last verified state

The second fixer ran every check above at `2d183f2`. The review of `5eb41a7` and the verification of `33f3fe9` are done,
and "Review" has an action for each of their findings.

Second verification, 2026-12-27, by the Opus agent that made the first one and wrote no part of the task. `2d183f2`: pass,
with nothing blocking, nothing important and four minor points. The first was that `os.Remove` could delete a file that
another program puts in the place of the new directory. `d0b51e8` takes them up, with `syscall.Rmdir`. The same agent
verified that commit too: pass, with two points on wording, which the commit of this text closes. In its probe, `2d183f2`
deleted 385 files of 500 and `d0b51e8` none. A trial merge onto `develop` at `3d6abcf` passes `make ci` and
`make test-nocgo`. No code changed after that.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- The recovery plan of the store (section 8.5 of the store spec) is not confirmed by a person. Until it is, nobody
  proposes a merge of store code into `main`.
- Point 46 of [`tasks/cross-review-2/todo.md`](../cross-review-2/todo.md), whether `SIGNALBOX_ADDR` and the function with
  the four sources are built at all. Answered: they are not. On 2026-12-27 the orchestrating session asked "should I drop
  `SIGNALBOX_ADDR` from version 1?", in one sentence with the question about git 2.45.0 (`tasks/M0-19/todo.md`), and the
  owner answered "Yes". That the function goes with the variable is the session's reading: the question named the variable
  alone, and the other choice of YF-2 in the same file strikes both.
- The six points of [`spec.md`](spec.md#beyond-the-area-spec) that the area spec does not have, such as the refusal of a
  path that begins with `~`. Nobody has confirmed them.

## Next action

None here: the branch is merged into `develop`. M0-24 builds on it.
