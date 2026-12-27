# M0-24 · Open the SQLite store with writer and reader handles

Risk: high. The task adds the first third-party Go modules, and it creates the file that will hold the data of a person.
The spec is [`spec.md`](spec.md).

Branch: `feat/store-open`, created from `develop` at `d2b7df1`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/store-open` and nothing else.

Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) opens this task. It approves the five
area specs under the owner's standing approval of 2026-12-26, not in the owner's own words, and names the commit it
approves: `develop` at `0800fa5`, where `1282665` is the last commit that changed one of them. The modules are approved in
the record of gate M0-17 in the same file.

## Goal

The daemon opens one SQLite database with one writing connection and up to four reading ones, all with the settings of the
area spec. It refuses a file system, a file or a setting that would put the data of a person at risk, and changes none of
that data.

## The split

The whole was written, reviewed and fixed on this branch. With the fixes it has 623 more lines of production Go than
`develop`, by `wc -l` with comments and blank lines. The limit is 400. The orchestrating session cut it into three parts,
which merge into `develop` in this order:

| Part | Branch | Has | Production lines |
|---|---|---|---|
| M0-52 | `refactor/private-files`, from `develop` | `internal/private`, and `internal/datadir` using it | 106 new, 39 fewer in `internal/datadir` |
| M0-24, this one | `feat/store-open` | `store.go` (196) and `checks.go` (204), the driver | 400 |
| M0-53 | `feat/store-content-check`, stacked on this branch | `damage.go` (157) and its call | 156 more |

- This branch has the files of M0-52 too, with the same content, so the second merge finds them already there.
- `d4cb787` is the whole. One commit after it, "refactor(store): move the check of the content to M0-53", takes out
  `damage.go`, its two test files and its call, and changes nothing else. M0-53 reverts that commit.
- **Until M0-53 a damaged database is opened like a good one, and nothing may call `Open`.** What this part refuses by
  itself is a log without its database, because a start would delete the commits in it (finding R-1).
- The orchestrating session merges the parts one right after the other, so that no pushed state lacks M0-53.

## Plan

- [x] Read the card, the area specs, the gate records, `docs/testing.md` and the notes of M0-23
- [x] Record the branch and `git status`; write this file
- [x] Try the open questions on the driver, in a scratch module
- [x] `spec.md`, committed alone before any code
- [x] The driver, and its audit
- [x] Stubs and red run, then the code
- [x] Rules broken on purpose; spec first, then tests for the gaps
- [x] By hand: kills, a full disk, stray logs and journals
- [x] Independent review of the whole: 9 findings
- [x] Fixes: the area spec, `spec.md`, failing tests, the code
- [x] The split
- [ ] Verification of the three parts

## Acceptance criteria

The numbered criteria, each with its test or check, are in [`spec.md`](spec.md#acceptance-criteria-and-verification-steps).
All are met on Linux. For macOS only the build and `go vet` were run.

## Assumptions

None is confirmed by the owner.

- `Open` takes the path of the directory and not the handle of `datadir.Open`. Section 7.1 of the area spec does not name
  the store among the importers of `internal/datadir`. That the caller holds the directory is a rule in the comment.
- The code 5386 of SQLite, shared memory that cannot be mapped, shows that WAL does not work. The codes for memory that
  cannot be made or cannot grow (4618, 4874) do not, because a full disk gives them.

## Review

One independent review of `develop...feat/store-open` at `ddef318`, before the split: 1 finding BLOCKING, 2 IMPORTANT and
6 NIT. All nine are fixed.

| Id | Severity | Finding | Action | Part |
|---|---|---|---|---|
| R-1 | BLOCKING | The opening part alone deletes the commits in a `-wal` beside a missing or empty database | `checkLog` in `checks.go` refuses it. The two tests moved here and fail on `5ad9d7e`. | M0-24; as a `*DamagedError` in M0-53 |
| R-2 | IMPORTANT | A kill during the first start after a restore leaves a journal, and every later start fails | A connection with `mode=rw` reads `user_version` once before the read-only check. The connection of its own for a new file is gone. `checkPrivate` looks at `-journal`. | M0-53; `-journal` in M0-24 |
| R-3 | IMPORTANT | A full disk is reported as a file system without WAL, with the advice to choose another directory | `*WALError` only for a wrong answer and for code 5386. Everything else is `cannot write to <dir>: <reason>`. | M0-24 |
| R-4 | NIT | `WriteTx` can commit what `fn` writes after an error that ended the transaction | The comment has the reason. "For later tasks" has a line for M0-32. | M0-24 |
| R-5 | NIT | The refusal of a log does not say what to do with it | The message says it. A log of another file is an edge case in `spec.md`. | M0-24 |
| R-6 | NIT | A large sort writes the text of rows to a file outside the directory | `temp_store` MEMORY on both handles, and the test of the pragmas reads it | M0-24 |
| R-7 | NIT | "Both stores work" is wrong for two calls of `Open` at the same time | The edge case says what happens | M0-24 |
| R-8 | NIT | Rules without a test, and one of them is a connection that stays open | `should_leave_no_descriptor_open_when_the_store_is_closed`. The others are in the table below. A line for M0-25. | Both |
| R-9 | NIT | Eight points beyond the area spec | "Changes of the area spec" | Area spec |

## Red run

Go 1.27.5 on linux/amd64. Each run is on stubs that compile, before the code it tests, and each is a commit. The run for
`internal/private` is in the notes of M0-52, and the one for the content check in those of M0-53.

**First version** (`4c1c282`): `go test -count=1 -tags=integration ./internal/store/`, exit 1. 35 of 36 tests fail:

| Test | Key line, shortened |
|---|---|
| `should_put_every_required_pragma_in_the_dsn_when_writer_and_reader_dsns_are_built` | `writer: parse ":memory:": missing protocol scheme` |
| `should_fail_the_wal_test_when_the_checkpoint_is_busy_or_copies_too_little` | `busy 1, logged 2, copied 2: no error, want one` |
| `should_report_wal_and_foreign_keys_on_when_store_opens` | `PRAGMA journal_mode = "memory", want "wal"` |
| `should_create_database_files_with_mode_0600_when_umask_is_permissive` | `lstat .../signalbox.db: no such file or directory` |
| `should_open_an_empty_database_file_like_a_new_one` | `SELECT ... FROM rows ... = "", want "a"` |
| `should_keep_committed_rows_when_store_is_closed_and_reopened` | `has the files ["signalbox.lock"], want ["signalbox.db" "signalbox.lock"]` |
| `should_open_the_intended_file_when_data_directory_path_has_a_question_mark_hash_or_percent` | `SELECT ... FROM rows ... = "", want "a"` |
| `should_fail_when_the_directory_is_not_an_absolute_path` | `Open("home"): error = <nil>, want one that says the path is not absolute` |
| `should_make_no_rollback_journal_when_a_database_is_new` | `the database is <nil> ...; want one that is not empty` |
| `should_create_no_file_when_a_connection_finds_none` | `:memory:: no error, want one` |
| `should_enforce_foreign_keys_and_recursive_triggers_on_every_pooled_connection` | `PRAGMA foreign_keys = "0", want "1"` |
| `should_refuse_connection_when_a_pragma_value_holds_two_statements` | `error = <nil>, want sqlite: _pragma value is more than one SQL statement` |
| `should_return_the_error_of_the_context_when_it_ends_during_the_open` | `error = <nil>, want context canceled` |
| `should_keep_committed_rows_when_the_process_is_killed` | `SELECT count(*) FROM rows = "", want "301"` |
| `should_keep_the_lock_of_a_writer_when_the_store_is_opened_again_in_the_process` | `SELECT ... FROM rows ... = "", want "a"` |
| `should_refuse_with_directory_named_when_write_and_checkpoint_check_fails` | `error = <nil>, want a WALError: the file system of ... does not support SQLite WAL mode` |
| `should_leave_the_database_files_alone_when_the_wal_test_fails` | the same |
| `should_fail_the_wal_test_when_the_database_has_no_log` | `error = <nil>, want journal_mode is delete, but it must be wal` |
| `should_remove_the_wal_test_file_when_a_crash_left_it` | `has the files [... "wal-check.db" "wal-check.db-journal" ...], want ["signalbox.db" "signalbox.lock"]` |
| `should_fail_and_name_the_path_when_the_wal_test_file_cannot_be_removed` | `error = <nil>, want one for the path .../wal-check.db` |
| `should_refuse_when_a_database_file_backups_or_shadow_has_a_loose_mode` | `error = <nil>, want a RefusedError: .../signalbox.db has mode 0640, but it must be 0600` |
| `should_refuse_when_a_database_file_backups_or_shadow_is_something_else` | `error = <nil>, want a RefusedError: .../signalbox.db is a symbolic link` |
| `should_refuse_a_database_when_it_belongs_to_another_user` | `error = <nil>, want a RefusedError: ... belongs to another user` |
| `should_refuse_and_leave_nothing_when_a_new_file_is_not_private` | `error = <nil>, want a RefusedError: .../wal-check.db cannot be private` |
| `should_refuse_when_a_side_file_is_loose_after_the_open` | `error = <nil>, want a RefusedError: .../signalbox.db-wal has mode 0644` |
| `should_refuse_when_a_pragma_reads_back_another_value` | `error = <nil>, want a PragmaError: ... pragma journal_mode is delete, but it must be wal` |
| `should_serialise_writers_when_two_goroutines_write_under_race_detector` | `SELECT count(*) FROM rows: SQL logic error: no such table: rows` |
| `should_let_reader_see_committed_row_when_writer_is_idle` | `SELECT ... FROM rows ... = "", want "a b"` |
| `should_hold_the_write_lock_from_the_start_when_a_write_transaction_begins` | `another writer: error = <nil>, want that the database is locked` |
| `should_roll_back_and_free_the_writer_when_transaction_function_fails_or_panics` | `error = <nil>, want the function failed` |
| `should_roll_back_when_the_context_ends_inside_the_transaction` | `error = <nil>, want context canceled` |
| `should_stop_waiting_when_the_context_ends_before_the_writer_is_free` | `SELECT ... FROM rows ... = "", want "a b"` |
| `should_refuse_a_write_transaction_when_it_is_inside_another` | `SELECT ... FROM rows ... = "", want "outer"` |
| `should_keep_every_row_when_store_is_closed_while_a_read_is_open` | prepares: `no such table: rows` |
| `should_fail_when_the_store_is_used_after_close` | `WriteTx: no error, want one` |

`should_fail_when_libc_version_differs_from_the_driver_requirement` passes: what it checks is `go.mod`, which is right,
and its altered copies show that it can fail. `should_make_no_rollback_journal_when_a_database_is_new` went away in `40f181b`
with its rule.

**Fixes of the review** (`40f181b`): the same command, exit 1. The tests of this part that fail:

| Test | Key line, shortened |
|---|---|
| `should_blame_the_file_system_only_when_the_error_is_about_wal` | `the file system of DIR does not support SQLite WAL mode (an error of SQLite (13)) ..., want that DIR cannot be written, and nothing about WAL or another directory`; the same for 1, 5, 14, 4874 and an error without a code |
| `should_name_no_other_directory_when_nothing_can_be_written` | The same message with `disk I/O error (778)` at a limit of 0 bytes, and with `disk I/O error (4874)` at 4096 and 20480 |
| `should_refuse_with_directory_named_when_write_and_checkpoint_check_fails`, `should_leave_the_database_files_alone_when_the_wal_test_fails` | The old words, `choose a directory on a local disk` |
| `should_refuse_and_keep_the_log_when_the_database_beside_it_is_missing_or_empty` | `... signalbox.db-wal has content); signalbox has not changed it`, without what to do with the log |
| `should_open_with_the_committed_rows_when_a_killed_process_left_a_rollback_journal`, `should_leave_no_descriptor_open_when_the_store_is_closed` | `Open: DIR/signalbox.db cannot be checked (attempt to write a readonly database (776))` |
| `should_refuse_when_a_database_file_backups_or_shadow_has_a_loose_mode`, `..._is_something_else` | `error = <nil>, want a RefusedError: DIR/signalbox.db-journal has mode 0660, but it must be 0600` |
| `should_enforce_foreign_keys_and_recursive_triggers_on_every_pooled_connection`, `should_put_every_required_pragma_in_the_dsn_when_writer_and_reader_dsns_are_built` | `PRAGMA temp_store = "0", want "2"` |

**R-1**: the two tests about a log without its database, put into a copy of `5ad9d7e`, the opening part that was reviewed:
exit 1, `error = <nil>` and `the disk has changed.` The log of 4152 bytes was gone. With an empty log the start works there
too.

## Green run

The same command, exit 0, nothing skipped: `5ad9d7e` for the first version, `0566ce6` for the fixes. On the way:

- `should_refuse_when_a_pragma_reads_back_another_value` failed once in the first version, because its seam answered
  without asking the database. The seam now asks first. The code did not change.
- `7e1354d` makes a test stricter. A broken rule showed that `cannot write to DIR: context canceled` passed it.
- `d4cb787`: the limit on the size of files is for a whole process. Without `-count=1`, `go test` writes a file of its own
  from the test process, and failed. The limited start runs in a process of its own now.

The limit is a real one (`RLIMIT_FSIZE`). A full disk needs a file system of one's own; that was run by hand, below.

## Rules broken on purpose

A script outside the repository breaks one rule at a time in a copy and runs the tests. The unchanged control passes.

- The whole at `d4cb787` with the packages of the three parts: 152 rules. A test fails for 142.
- This part alone: 110 rules. A test fails for 103.
- The reviewer's list of 40, adapted: two rules went with the code, 31 of 38 are noticed. 7 are left of the 9 before.

These rules have no test:

| Rule | Why not |
|---|---|
| `Close` closes the readers before the writer | The other order leaves the same files and rows. The area spec wants this one. |
| A new file is refused for its mode, and not only for its owner; such a refusal of `signalbox.db` ends the open | No file system of a test ignores a chmod, and `wal-check.db`, made in the same way, is refused first. M0-23 ran the case by hand for the directory. |
| The errors of closing a connection and a new file are returned | They do not fail on a local disk. |
| An `os.Lstat` that fails for another reason than a missing file ends the open, in `checkPrivate` and in `fileSize` | The directory would have to lose its permissions after `datadir.Open`. |
| A log of 1 to 32 bytes counts as content | It is shorter than its own header and holds no commit, so either answer loses nothing. |
| The WAL test runs before the log is looked at | Both refuse, and neither changes anything. M0-53 has a test for the order. |
| The holder of the directory is the caller | A rule in the comment. The store cannot see the lock. |
| No subprocess and no network call inside `WriteTx`; no code opens the database files | Rules in the comments. For the second, `should_keep_the_lock_of_a_writer_when_the_store_is_opened_again_in_the_process` fails if `Open` itself does it. |

The four rules that only M0-53 has are in its notes.

## Checked by hand

A small program outside the repository opens the store in disposable directories. The runs on the whole are in the notes of
M0-53. On this part alone, after the split:

- **Kills.** A tracer kills a start at its first, second, third file system call and so on, until a start ends by itself. The
  next two starts must work, and every promised row must be there.

  | Start | Kills | Later starts that failed |
  |---|---|---|
  | In a new directory | 315 | 0 |
  | With a backup in the place of the database | 308 | 0 |
  | With the journal of a kill during the change to WAL mode | 325 | 0 |

- **A log without its database**, missing and empty: refused, and every file is byte-identical.
- **A full disk**, on the whole; this part has the same code for it. A tmpfs in a user namespace, filled until 0, 4, 16 and
  40 KB were free, with a new directory, a database, and a database with a log: 12 refusals, all
  `cannot write to DIR: database or disk is full (13)` or `disk I/O error (4874)`. The files are byte-identical, and with
  room again every start works and every row is there. With 60 KB free the start works.
- **Shared memory that cannot be mapped**, by a tracer that lets `mmap` fail: `*WALError` with code 5386. **Locks that
  cannot be taken**: `cannot write to DIR: database is locked (5)`.
- **A sort of 24 MB** on a connection of the reader opens a file without a name in `TMPDIR` of 24,156,036 bytes. With
  `temp_store` MEMORY it opens none.

## This part alone

At the commit that takes out the check of the content, on linux/amd64:

- `gofmt -l cmd internal tools` prints nothing. `go vet ./...` and `go vet -tags=integration ./...`: exit 0
- `go test -race -count=1 -tags=integration ./internal/store`: pass; 95.8 % of the statements
- `make ci` and `make test-nocgo`: exit 0
- Rules broken on purpose: 7 of 110 without a test, all in the table above

## Modes of the side files

The driver gives `-wal` and `-shm` the mode of the database. With 0600 on `signalbox.db`, all three are 0600 under the
umasks 000, 022 and 0277. `Open` tightens nothing; it checks them before and after.

## Dependency vetting

One module is required directly; the versions, licences and reasons are in section 6 of
[`tasks/deps-baseline/spec.md`](../deps-baseline/spec.md), approved at gate M0-17. Checked here on 2026-12-27:

| In `go.mod` | Version | Licence |
|---|---|---|
| `modernc.org/sqlite`, direct | v1.64.0, with SQLite 3.54.1 | BSD-3-Clause; SQLite is in the public domain |
| `modernc.org/libc` | v1.80.1, exactly what the driver requires | BSD-3-Clause |
| `modernc.org/mathutil` | v1.7.1 | BSD-3-Clause |
| `modernc.org/memory` | v1.12.1 | BSD-3-Clause |
| `golang.org/x/sys` | v0.49.0 | BSD-3-Clause |
| `github.com/dustin/go-humanize` | v1.1.0 | MIT |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause |
| `github.com/remyoudompheng/bigfft` | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause |
| `github.com/mattn/go-isatty` | v0.0.24 | MIT |
| `github.com/ncruces/go-strftime` | v1.1.0 | MIT |

Only `go.sum` names these 15, which no build compiles: `github.com/google/pprof`
v0.0.0-20261016150608-1facf8f91b50 (Apache-2.0), `github.com/hashicorp/golang-lru/v2` v2.0.7 (MPL-2.0), and under
BSD-3-Clause `golang.org/x/mod` v0.42.0, `golang.org/x/sync` v0.24.0, `golang.org/x/tools` v0.52.0, `modernc.org/cc/v4`
v4.30.6-0.20261101114202-1b9d1a076f6b, `modernc.org/ccgo/v4` v4.38.1, `modernc.org/fileutil` v1.4.0, `modernc.org/gc/v2`
v2.6.5, `modernc.org/gc/v3` v3.2.0, `modernc.org/goabi0` v0.2.0, `modernc.org/opt` v0.2.0, `modernc.org/sortutil` v1.2.1,
`modernc.org/strutil` v1.2.1, `modernc.org/token` v1.1.0. 13 of them, all but `pprof` and `fileutil`, are open rows of gate
M0-17.

- `go get modernc.org/sqlite@v1.64.0` and `go mod tidy` give exactly the block of section 6.1. `go.sum` has 50 lines, and
  `go list -m all` names the 25 modules of sections 6.1 and 6.2.
- Audit: the request of section 6.4 to the OSV database, unchanged, answers with 25 empty results and exits 0, before the
  first commit with the driver and again at the end. It sends names and versions of modules and nothing else.
- The licence file of each of the 25 modules was read in the module cache and agrees with the sheet.

## Checks

On the whole, at `d4cb787`, all with exit 0 in the worktree unless the table says more:

| Command | Result |
|---|---|
| `gofmt -l cmd internal tools` | Prints nothing |
| `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./...` | 0 |
| `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` | 0 |
| `go test -race -count=1 ./...` | All packages pass |
| `go test -race -count=1 -tags=integration` of `internal/store`, `internal/private`, `internal/datadir` | Pass |
| `CGO_ENABLED=0 go test -count=1 -tags=integration ./internal/store/...` | Pass |
| `go test -race -count=20 -tags=integration ./internal/store` | Pass |
| `go test -cover -tags=integration` of the three packages, without `-count` | Pass; 96.7 % of the statements of `internal/store` |
| `darwin/arm64` with cgo off: `go build ./...`; `darwin/arm64`, `darwin/amd64` and `linux/arm64`: `go vet -tags=integration ./...` | 0 |
| `go list -deps ./cmd/signalbox`, searched for `modernc` | Prints nothing |
| `go mod verify`, `GOFLAGS=-mod=readonly go mod tidy -diff` | `all modules verified`; prints nothing |
| `go list -m modernc.org/sqlite modernc.org/libc` | v1.64.0 and v1.80.1 |
| `grep -nE '^(go\|toolchain) ' go.mod` | Only `go 1.27.0` |
| `make fmt-check`, `mod-check`, `adr-check`, `vet`, `test`, `build`, `test-nocgo`, `ci` | 0 |

`HOME` was an empty directory, and it was empty afterwards. `go.mod` and `go.sum` did not change after `4c1c282`, so the
audit was not repeated for the fixes.

Not checked: the tests on macOS (M2-65), a real file system without WAL support (M2-66; the test uses a part of SQLite that
has no shared memory instead), a loss of power, and a run as root.

## Changes of the area spec

`591072f` changes [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md), before the code that follows it. `94fdffc`
only moves three rows, so that it merges with what `develop` changed there since. Nobody has approved these changes: the
gate names an earlier commit.

| Section | Change |
|---|---|
| Head | A row "Changed" that points here |
| 2.2 | `signalbox.db-journal` belongs to the database too |
| 2.3 | A directory with a narrower mode than 0700 is refused too, and a file with a narrower one than 0600. The message for a file system that does not keep a mode. |
| 3.1 | Every name has `mode=rw` or `mode=ro` |
| 3.2 | `temp_store` MEMORY on both handles |
| 3.3 | Step 2 removes `wal-check.db-journal` too. Step 4 checks `signalbox.db-journal`. Step 5 refuses a log without its database, and lets SQLite undo a write that was cut off. A log or a journal of another file cannot be told apart. |
| 3.4 | Failure 3 only for what shows that WAL does not work, with the reason and other advice; `cannot write to <dir>`. Failure 5 for a log without its database too; `cannot be checked`. Both new messages are in the rows of failures 3 and 5, because the card of M0-35 counts ten failures. |
| 8.1, 8.3 | Word by word under "Open decisions" |
| 9.2 | Three new rows of defaults, and "without a log" in the one about a missing database |
| 12 | The line for M0-24 counts the causes of failure 5 again |

## Deviations

- Size: "The split". Beside the 400 lines of production Go this part has 1451 lines of tests in `internal/store` (the card
  expects about 490 for the whole) and 69 lines of `go.mod` and `go.sum`.
- The card names 15 tests. All are in this part or in M0-53 under their names. The other tests are for cases that the specs
  name.
- Card and area spec differ in two points, and the area spec is followed. The card asks for busy 0 from the checkpoint of
  the WAL test; the area spec also wants as many pages copied as logged. The card lets `Open` take the path of the
  database; section 3.3 of the area spec checks the whole directory, so `Open` takes that and adds the name.

## For later tasks

- M0-31: `Store.reader` is not exported. `WriteTx` gives the function a context, and the function has to use it.
- M0-32: the write function gets a handle that remembers the first error of the transaction and returns it for every later
  statement. With the plain `*sql.Tx`, a function that ignores an error can have a row committed although `WriteTx` returns
  an error (finding R-4).
- M0-35: hold the directory with `datadir.Open` before `store.Open`, and end reads and writes before `Close`, which does not
  wait. `errors.As` finds the errors; an error can have more than one line when closing fails too. Two starts without that
  lock lost no row in 60 rounds of kills, but 208 of the starts failed with a wrong reason.
- M2-63: `cannot write to`, `cannot be opened` or `cannot be checked`, and `cannot be private` are messages of this task
  that have no number of their own in section 3.4.
- M2-66: on a file system where locks cannot be taken at all, the message is `cannot write to DIR: database is locked (5)`.
  It does not say that the file system is the cause.
- `sqlite.StrictPragmas(true)` holds for the process. Whoever opens another database with the driver gets it too.

## Last verified state

The fixer ran the checks above on `d4cb787` and on this part alone. An independent verification of the three parts follows.

## Open decisions

- **For the owner: section 8 of the area spec, the recovery plan, has changed** since the commit that gate M0-18 names
  (`0800fa5`). The plan still waits for a person's confirmation (section 8.5). The three changes, word by word:

  1. Section 8.1, row "Somebody deletes or moves `signalbox.db`", second column.
     Before: "Every table. The daemon takes a missing file for a first start and makes an empty database without a message."
     Now: "Every table. If `signalbox.db-wal` stayed and has content, the daemon refuses to start (failure 5 of section
     3.4). If not, it takes the missing file for a first start and makes an empty database without a message."
  2. Section 8.3, the commands of the restore.
     Before: `for f in signalbox.db signalbox.db-wal signalbox.db-shm; do`
     Now: `for f in signalbox.db signalbox.db-wal signalbox.db-shm signalbox.db-journal; do`
  3. Section 8.3, the note about the files.
     Before: "All three files move together. If the old `-wal` stayed beside the restored file, SQLite would find a log that
     belongs to another database."
     Now: "All four files move together, each if it exists. If the old `-wal` or `-journal` stayed beside the restored file,
     SQLite would write what it holds into that file, without a message. Run for M0-24: the log of another database left 1 of
     301 rows, and an old journal cut a restored file from 671744 to 20480 bytes. The backup itself stays good."

- The recovery plan of the store (section 8.5 of [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md)) is not
  confirmed by a person. Until it is, nobody proposes a merge of store code into `main`.
- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification
  until Fable is available again on 2027-01-01.
- What happens with a damaged database is an open question to the owner. The default holds: refuse, and change nothing.
- The 13 modules that only `go.sum` names are open rows of gate M0-17. The plan goes on with them until the owner answers.

## Next action

An independent verification of M0-52, M0-24 and M0-53. Then the orchestrating session merges them into `develop` in this
order. M0-25 and M0-26 build on them.
