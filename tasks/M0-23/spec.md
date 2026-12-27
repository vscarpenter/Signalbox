# M0-23 · Data directory, instance lock and runtime file

Risk: high. The layout of the directory and the form of the runtime file are a public interface, and the modes keep the
database, the logs and later the hashes of the operator sessions from other users of the machine.

Area spec: [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md), sections 2.1 to 2.4 (directory, files,
permissions, lock and runtime file) and 3.4 (rows 1 and 2: the messages). The reasons are in
[ADR-0009](../../docs/adr/0009-data-directory-and-process-model.md). This file repeats what the task builds. Where it
differs from the area spec, the area spec is right, except for the points under "Beyond the area spec".

Split on 2026-12-27: the function of section 2.5 of the area spec, which picked an address from four sources, was taken
off this branch for a follow-up task. With it `internal/datadir` had 407 lines by `wc -l`, over the limit of 400, and the
card of this task names this function as the point to split at. The function was dropped later that day, so there is no
follow-up task; see "The address" below.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

The record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) applies that approval to the area spec as it
is on `develop` at `0800fa5`. It is not an approval in the owner's own words.

## Goal

`internal/datadir` gives Signalbox one private directory that one daemon at a time holds, and tells other commands where
that daemon listens, so that two daemons never share a database and no other local user reads its files.

## Inputs / Outputs

| Function | Contract |
|---|---|
| `Resolve(flagValue)` | The absolute path of the directory: the flag value, else `SIGNALBOX_HOME`, else `.signalbox` below `os.UserHomeDir()`. An empty value counts as not given. A path that begins with `~` is refused. Reads and creates nothing on disk. |
| `Open(path, clock)` | Creates or checks the directory, takes the lock, removes the runtime file of a crash. Returns a `*Dir`. The start time is the time of this call. |
| `(*Dir).Path()` | The path of the directory. |
| `(*Dir).WriteRuntime(address)` | Writes `runtime.json`: pid, address, start time, `buildinfo.Version`. |
| `(*Dir).RemoveRuntime()` | Removes `runtime.json`. No error if there is none, so that a start that fails can call it. |
| `(*Dir).Close()` | Releases the lock. |
| `ReadRuntime(dir)` | The content of `runtime.json`, or an error that is `ErrNoRuntimeFile`, whatever the cause. It reads this file and nothing else, at most its first 16 KiB, and never waits for another program. |
| `SetPathGuard(check)` | For tests only: from then on `Resolve` and `Open` ask `check` about each path and fail with its error. A scan of the source fails when a file that is no test uses it. |

On disk, in the directory with mode 0700:

| Name | Mode | Life |
|---|---|---|
| `signalbox.lock` | 0600 | Empty. Made by the first `Open`, never deleted. |
| `runtime.json` | 0600 | From `WriteRuntime` to `RemoveRuntime`, or to the next `Open` after a crash. |
| `runtime.json.tmp` | 0600 | Inside `WriteRuntime` only. After a crash the next `Open` removes it. |

`runtime.json` is one line, with the time in UTC and the layout `2006-01-02T15:04:05.000Z`:

```json
{"pid":41234,"address":"127.0.0.1:49152","startedAt":"2026-12-26T16:29:03.250Z","version":"1.0.0"}
```

Errors that a caller can tell apart: `*RefusedError` with path and reason, `*LockHeldError` with the directory,
`ErrNoRuntimeFile`, and `ErrBadAddress` for an argument of `WriteRuntime` that is not `host:port`. The first two have the
words of section 3.4 of the area spec, with the additions below.

`internal/testutil/homeguard`: `New(t)` returns a temporary directory, points `HOME` and `SIGNALBOX_HOME` into it,
and sets a path guard until the test ends. A path outside that directory fails the test, and `Resolve` or `Open` returns
an error before anything on disk is touched.

**The address.** `repo` and `status` will call `ReadRuntime` and no other source (section 2.5 of the area spec). Nothing
in this task reads `SIGNALBOX_ADDR` or knows the default address. Point 46 of
[`tasks/cross-review-2/todo.md`](../cross-review-2/todo.md), whether the function with the four sources is built although
no V1 command calls it, went with the follow-up. On 2026-12-27 the owner struck the variable. The session reads that as
striking the function too, so there is no follow-up task.

## Beyond the area spec

The independent review and the verification found cases that the area spec leaves open. The behavior here is stricter or
says more, and the area spec is not changed. Nobody has confirmed these points.

| Case | Area spec | Here | Reason |
|---|---|---|---|
| The path from the flag, `SIGNALBOX_HOME` or `HOME` begins with `~` | 2.1: a relative path is made absolute against the working directory | Refused: `<path> begins with "~", which signalbox does not expand; write the path in full, or put ./ before it for a directory with that name` | A shell would have expanded it, but bash and sh do not in `--data-dir=~/x`, and nothing does in a service file. `~` alone made a directory named `~` in the working directory, so the daemon would use another database in each directory it starts in. To expand it here would add a second rule for what `~` means, with `~name` as its hard part. |
| The parent of the directory is missing | Says nothing | Refused: `<path> cannot be created, because <parent> does not exist; create that directory first, or choose another one with --data-dir or SIGNALBOX_HOME` | A chain of directories would need modes of its own, and a typing error would make one. |
| The directory lacks a bit of its owner, such as mode 0500 | 2.3: refused for a group or other bit | Refused with the same message: the mode must be 0700 | The daemon could not create files in it. Before, the person saw only `permission denied`. |
| The path in `chmod 700 <path>` has a space or another character that a shell treats specially | 3.4: the path as it is | In single quotes. A plain path stays as it is. | Without them the command names other paths. `Library/Application Support` on macOS is such a path. |
| A new directory does not have the mode 0700 and the user of the daemon as its owner after the chmod | 2.3: created with 0700 and an explicit chmod. Says nothing about a chmod without effect. | Refused, and the new directory is removed: `<path> cannot be private, because the file system there does not keep permissions; choose a place on another file system with --data-dir or SIGNALBOX_HOME` | The daemon would write its database where others can read it. The message of section 3.4 would not help: its `chmod` changes nothing there. |
| `signalbox.lock` is a symbolic link | Says nothing | `<path of the lock file> is a symbolic link; signalbox does not use it` | The words of section 3.4 in place of `too many levels of symbolic links`. |

## Constraints

- Standard library only. `flock` is `syscall.Flock`, which exists on Linux and macOS, so the package builds with cgo off
  for both (finding V2-22). It does not build for Windows, which V1 does not support.
- The mode of a directory that exists is never changed. The error says what to run.
- A new directory gets mode 0700 at once and then an explicit chmod, so no moment and no umask leaves it open on a file
  system that keeps modes. Others exist, so `Open` then checks a new directory with the same rules as an existing one.
  What counts is the mode that the directory has, not whether the chmod reports an error.
- A new file gets 0600 with its creation, before the first byte.
- The time comes from `internal/clock`. The package does not import `internal/domain`, which another branch creates.
- Whether a daemon runs is decided by the lock alone. No code reads the pid.
- Assumption: only the last directory of the path is created. If its parent is missing, `Open` refuses the path and names
  the parent.
- Assumption: `host:port` has a host and a number from 1 to 65535. The area spec gives the form and no limits.

## Edge Cases

| Case | Behavior |
|---|---|
| The path is a symbolic link, also when it ends in a slash | Refused. The link and its target stay as they are. |
| The path is a file, or relative | Refused; an error. |
| The path begins with `~` | `Resolve` refuses it. `./~` and an absolute path with a directory `~` in it are accepted. |
| Two daemons start at the same time in a new directory | Both may find or create it. One gets the lock, the other `*LockHeldError`. |
| The same under a umask that takes a bit from the owner, such as 0177 | The directory lacks that bit until the chmod of the daemon that makes it. A start that comes in between gets a `*RefusedError` with the mode and the chmod command, not `*LockHeldError`. A crash in between leaves such a directory, and the command repairs it. |
| The file system takes the chmod of a new directory and ignores it, or fails it, so that others can read it. FAT and exFAT disks and SMB shares without Unix extensions should be such; none was tried. | Refused, with the message under "Beyond the area spec". Nothing stays on disk: `Open` has removed the directory, which is empty, so there is nothing to repair and the next start says the same. If the removal fails, the error says that too, and the directory stays. A disk that is mounted so that its directories show 0700 and the right owner is accepted. |
| The directory exists on such a file system: a person has made it, a kill came before the removal, or another start is about to remove it | Refused with the message for its mode, as anywhere. If the other start removes it in the middle of this one, the error is a plain one that says `file exists`. Known case: the chmod command in the message for its mode changes nothing there. `Open` changes no directory that exists, so it cannot find out. When the directory is removed, the next start names the reason. |
| The parent is a symbolic link to nothing | Refused as a missing parent, with the path of the link. Known case: `mkdir` with that path then says `File exists`. The person has to make the target of the link or name another path. |
| A second `Open` while the lock is held | `*LockHeldError`, and the runtime file of the first daemon stays. |
| The umask, or a default ACL of the parent, takes reading or writing from the owner, such as 0777 or `default:user::r-x` | The new lock file is open once and not again: the next `Open` fails until a person repairs its mode. Nothing is open to others. |
| The process is killed | The kernel frees the lock. The next `Open` removes what is left. A live process with the pid of the old one changes nothing. |
| A program that the daemon started outlives it | It does not hold the lock: Go opens files with close-on-exec. |
| `WriteRuntime` or `RemoveRuntime` after `Close` | An error. Another daemon can hold the directory by then. |
| Writing the runtime file fails half way | The temporary file is removed, and the former `runtime.json`, if there is one, stays whole. |
| `runtime.json` is missing, unreadable, empty, half an object, or has a member of another type or form, or no address | `ErrNoRuntimeFile`. Members that the reader does not know are ignored. |
| `runtime.json` is a named pipe, a directory or a device, or an object of more than 16 KiB | `ErrNoRuntimeFile` at once. A daemon writes less than 1 KiB. |
| `runtime.json` is left from a crash | `ReadRuntime` returns it. It does not say that a daemon runs: the caller finds out when it connects. |
| `signalbox.lock` is a symbolic link | Refused. It is not followed. |
| `runtime.json.tmp` is a symbolic link when `WriteRuntime` starts | An error. The target is not written, and the link is removed. |
| Somebody deletes `signalbox.lock` while a daemon runs | A second daemon could start. Nothing in Signalbox deletes it. |
| Somebody can write to the parent of the directory | They could swap the directory between the check and its use. The default parent is the home directory. Not defended. |

`ReadRuntime` does not check the owner and the mode of the directory. The daemon does that before it writes there.

## Out of Scope

| Item | Task |
|---|---|
| The address from a flag, `SIGNALBOX_ADDR`, the runtime file or the default `127.0.0.1:4310`, with its source | Nobody: dropped on 2026-12-27, see "The address" |
| The database file, its modes, the store handles, `wal-check.db`, the check of `backups/` and `shadow/` | M0-24 |
| Backups | M0-25 |
| `shadow/`, and its removal by the purge | M1-16, M2-62 |
| The log file | M1-11 |
| The session file | M2-03 |
| The socket, its path and the client | M2-04 |
| `serve`: flags, start-up order, busy port, signals, the calls of `WriteRuntime` and `RemoveRuntime`, simulate mode | M0-35 |
| Commands that read the runtime file | M1-17, M1-44 |
| Refusing an empty `--data-dir ""` as a usage error | M0-35, M1-17, M1-44 |
| Repairing loose permissions | Nobody: the daemon says what to run |

## Data-Loss Recovery

The task stores no user data. The lock file is empty and `runtime.json` describes a running process, so losing either
loses nothing. After a crash the next `Open` is the whole recovery. The only files it removes are `runtime.json` and
`runtime.json.tmp`, in a directory it has checked and while it holds the lock. The only directory it removes is one that
the same call has made and refuses, and only if it is empty.

The recovery plan of the store (section 8 of the area spec) is not confirmed by a person. It does not cover this task's
files, but until it is confirmed nobody proposes to merge store code into `main`.

## Acceptance Criteria and Verification Steps

Tests are in `internal/datadir`, in the integration tier unless marked "unit". All run under the guard.

1. A missing directory is created with mode 0700 and the lock file with 0600, under a strict and a permissive umask.
   `should_create_directory_with_mode_0700_when_missing`: umask 022, 000 and 0177. The last one takes a bit of the owner
   away, so only the explicit chmod gives 0700. A new directory that is not private after the chmod is refused and
   removed: `should_refuse_and_remove_a_new_directory_when_it_is_not_private`. No file system of a test ignores a chmod,
   so the test passes another user id, which fails the same check. A run by hand on a file system that ignores it, and on
   one that fails it, is in [`todo.md`](todo.md).
2. A directory with a group or other bit is refused. The error has the path, the mode and the command to run, and nothing
   on disk changes. `should_refuse_to_start_when_directory_is_group_or_world_accessible`: 0750, 0705, 0777, each of the
   six bits alone, and 0500, which lacks a bit of the owner. A shell can run the command for any path:
   `should_name_a_command_that_a_shell_can_run_when_the_path_has_special_characters`.
3. A symbolic link and a directory of another user are refused with path and reason, and nothing on disk changes.
   `should_refuse_when_directory_is_a_symlink_or_owned_by_another_user`; the test passes the user id to the check. So are
   a file, a relative path and a path whose parent is missing: `should_fail_when_path_cannot_be_the_directory`.
4. While one handle holds the lock a second `Open` returns `*LockHeldError` and leaves the runtime file, and a further one
   succeeds after `Close`. `should_fail_with_lock_held_error_when_second_instance_starts`. Of several that start at once
   in a new directory one gets the lock: `should_give_the_lock_to_one_when_several_start_in_a_new_directory`. An `Open`
   that fails after it took the lock releases it: `should_free_the_lock_when_the_start_fails`. A lock file that is a
   symbolic link is refused and not followed: `should_fail_when_the_lock_file_is_a_symlink`.
5. The same holds between two processes, and a killed one frees the lock at once.
   `should_free_the_lock_when_the_daemon_is_killed`: the test starts its own binary again, and kills it.
6. A child process does not keep the lock. `should_not_leave_the_lock_with_a_child_when_the_daemon_closes`
7. A stale runtime file, and a temporary one, is gone after the next `Open`, also when it names a live pid.
   `should_replace_stale_runtime_file_when_lock_is_free_after_a_crash`
8. The runtime file has exactly the four members in the documented form, mode 0600 under umask 000, and no temporary file
   remains. `should_write_runtime_file_with_mode_0600_when_umask_is_permissive`. A second write puts a new file in place,
   so no reader sees a part: `should_put_a_new_file_in_place_when_the_runtime_file_is_written_again`. A write that fails
   leaves nothing new: `should_leave_no_temporary_file_when_the_runtime_file_cannot_be_replaced`,
   `should_write_nothing_when_the_address_is_not_host_and_port`. One that stops half way keeps the former file whole:
   `should_keep_the_former_file_when_the_new_one_is_written_only_in_part`, which limits the size of files in a child
   process, because the limit holds for all files of a process. A link in the place of the temporary file is not followed:
   `should_not_write_through_a_link_when_one_has_the_name_of_the_temporary_file`. An IPv6 address and the port 65535 come
   back as written: `should_give_back_the_address_when_it_is_ipv6_with_the_highest_port`.
9. After `RemoveRuntime` and `Close` only the lock file is left, and a second `RemoveRuntime` is no error.
   `should_remove_runtime_file_when_shutdown_completes`
10. A closed handle changes no runtime file. `should_leave_runtime_file_alone_when_handle_is_closed`
11. The directory comes from the flag, then `SIGNALBOX_HOME`, then the home directory, is absolute, and resolving creates
    nothing. Unit: `should_prefer_flag_then_environment_then_home_when_directory_is_resolved`,
    `should_return_error_when_there_is_no_home_directory`. A path that begins with `~` is refused, and `./~` is not:
    `should_refuse_the_path_when_it_begins_with_a_tilde`,
    `should_accept_a_directory_named_tilde_when_the_path_says_so`.
12. A missing, unreadable or malformed runtime file means "no runtime file".
    `should_report_no_runtime_file_when_it_is_malformed`. A member that the reader does not know does not make it
    malformed: `should_ignore_members_when_the_reader_does_not_know_them`. The reader waits for nobody and reads no more
    than 16 KiB: `should_report_no_runtime_file_at_once_when_it_is_a_named_pipe`, which has a deadline of five seconds, and
    `should_read_only_the_first_16_kib_when_the_file_is_larger`.
13. A path outside the temporary directory fails the test that has the guard, and nothing is created there.
    `should_fail_test_run_when_resolved_directory_is_outside_the_temp_root`. The guard of an outer test holds again when
    an inner one ends: `should_guard_the_outer_directory_again_when_an_inner_test_ends`. Only tests set the guard or import
    a package below `internal/testutil`. Unit, in `internal/testutil/homeguard`:
    `should_find_no_use_outside_of_tests_when_the_repository_is_scanned`.
14. No test listens on or dials port 4310, and none touches the real home directory. Check: read the tests; run the
    compiled tests with a `HOME` of their own and see that it stays empty.
15. The package builds with cgo off for Linux and macOS.

That two opens in one process conflict under `flock` is an assumption of the area spec (its section 11). The red run
without a lock and the green run settle it for Linux. For macOS the scheduled job of M2-65 does.

Commands, from the repository root:

- `go test -race ./internal/datadir/...`
- `go test -race -tags=integration ./internal/datadir/...`
- `go test -race ./internal/testutil/homeguard`
- `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build ./internal/datadir/...`
- `make test` and `make test-nocgo`
- `make fmt-check` and `make vet`
