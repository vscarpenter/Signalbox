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
area spec. It refuses a file system, a file, a damaged database or a setting that would put the data of a person at risk,
and changes none of that data.

## Scope

- `internal/store`: `Open` with its checks, the two handles, `WriteTx`, `Close`, and the errors of failures 1, 3, 5 and
  10 of section 3.4 of the area spec.
- `internal/private`: the rule for private files and directories, moved out of `internal/datadir`, which now uses it.
- `go.mod` and `go.sum`: `modernc.org/sqlite` v1.64.0 and what it needs.
- Their tests, `spec.md` and this file.

## Out of scope

The list with the task that owns each item is in [`spec.md`](spec.md#out-of-scope). Nothing that `cmd/signalbox` reaches
imports the store.

## Plan

- [x] Read the card, the area specs, the gate records, `docs/testing.md` and the notes of M0-23
- [x] Record the branch and `git status`; write this file
- [x] Try the open questions on the driver, in a scratch module
- [x] `spec.md`, committed alone before any code
- [x] `internal/private`: stub and red run, then the code; the tests of `internal/datadir` unchanged
- [x] The driver, and its audit
- [x] Part 1: stubs and red run, then the code; it passes its tests alone
- [x] Part 2, the check of the content: stub and red run, then the code
- [x] Rules broken on purpose; spec first, then tests for the gaps
- [x] By hand: kill first starts, watch the directory, damage a `-wal`
- [x] Project checks, self-review, staged diff inspected, commit

## Acceptance criteria

The 23 numbered criteria, each with its test or check, are in
[`spec.md`](spec.md#acceptance-criteria-and-verification-steps). All 23 are met on Linux. For macOS only the build and
`go vet` were run.

## Assumptions

None is confirmed by the owner.

- The eight points under "Beyond the area spec" in `spec.md`.
- `Open` takes the path of the directory and not the handle of `datadir.Open`. Section 7.1 of the area spec does not name
  the store among the importers of `internal/datadir`. That the caller holds the directory is a rule in the comment.
- A new package for the rule on private files is within the scope: M0-23 left the export to this task ("Follow-ups"
  there).

## Red run

Go 1.27.5 on linux/amd64. Each run is on stubs that compile, before the code it tests, and each is a commit.

**`internal/private`** (`7f83c44`): `go test -count=1 -tags=integration ./internal/private/`, exit 1. All 5 tests fail on
their assertion, for example `CreateFile(.../file): error = <nil>, want file already exists` and `error = <nil>, want a
RefusedError: .../link is a symbolic link`.

**Part 1** (`4c1c282`): `go test -count=1 -tags=integration ./internal/store/`, exit 1. 35 of 36 tests fail:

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
and its altered copies show that it can fail.

**Part 2** (`c5823e6`): the same command, exit 1. 7 of its 8 tests fail:

| Test | Key line, shortened |
|---|---|
| `should_refuse_to_open_when_quick_check_fails_on_a_corrupted_file` | `error = <nil>, want a DamagedError` and `the disk has changed.` |
| `should_refuse_and_keep_the_log_when_the_database_beside_it_is_missing_or_empty` | the same two |
| `should_not_call_the_database_damaged_when_it_cannot_be_checked` | `error = <nil>, want that .../signalbox.db cannot be checked` and `the disk has changed.` |
| `should_return_the_error_of_the_context_when_it_ends_during_the_check` | `error = <nil>, want context canceled` |
| `should_tell_damage_from_a_lock_and_a_missing_file_when_sqlite_answers_with_an_error` | `saysDamaged(file is not a database (26)) = false, want true` |
| `should_name_the_newest_finished_backup_when_the_database_is_damaged` | `newestBackup = "", <nil>; want ".../20261227T080000.000Z-v2.db"` |
| `should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed` | `error = <nil>, want that the database is damaged and that backups cannot be listed` |

`should_open_a_new_database_when_an_empty_log_is_all_that_is_left` passes on the stub. It fails when an empty log counts
as content ("Rules broken on purpose").

## Green run

The same commands on the code, exit 0, nothing skipped: `831bcc1` for `internal/private`, `5ad9d7e` for part 1, `3b6c00a`
for part 2. Two corrections were needed on the way:

- Part 1: `should_refuse_when_a_pragma_reads_back_another_value` failed once, because its seam answered without asking the
  database. No connection had opened then, so `Close` had none to close, and what the killed process had left stayed. The
  seam now asks first. The code did not change.
- Part 2: the reason was `*** in database main ***`, a heading that `quick_check` puts before some answers. The code now
  leaves it out.

Part 1 also passed 15 runs in a row with `-race`, and the final code 20.

## Tests written after the code

The first round of broken rules found gaps ("Rules broken on purpose"). These tests passed at once, since the code was
right. Their red run is the broken rule:

- `should_fail_the_wal_test_when_a_checkpoint_cannot_copy_every_page`, `should_fail_when_a_pragma_cannot_be_read`,
  `should_return_the_error_of_the_context_when_it_ends_during_the_creation`
- More cases in eight tests: the leftovers of a crash are looked at before SQLite runs; a directory in the place of
  `wal-check.db-wal`; a damaged first page; a file whose owner is not known; a function that returns after the rollback; an
  empty database file where no journal can be made; the data source names of the check and of the creation; and those two
  find no file and make none.

One change of the code came out of the self-review, with a failing test first: when `backups/` could not be listed, the
error for a damaged database was no `*DamagedError`, although the comment of `Open` promises one.
`should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed` failed with `want a DamagedError`, and passes
since `9619dc1`.

Every `WriteTx` of a test helper has a deadline of 10 seconds, so a transaction that keeps the writer fails a test and does
not hang it.

## Rules broken on purpose

A script outside the repository breaks one rule at a time in a copy and runs the tests of `internal/store`,
`internal/private` and `internal/datadir`. The unchanged control passes.

- First round, on `3b6c00a`: 118 rules. For 14 of them every test passed, 4 did not compile, and 2 made a test hang until
  the limit of `go test`.
- After the corrections: 124 rules, and a test fails on an assertion for 121 of them. The 30 rules about the content and the
  backups ran on the final code. The others ran before the last changes of `damage.go`, which is the only code that
  changed after them.

These rules have no test:

| Rule | Why not |
|---|---|
| `Close` closes the readers before the writer | In the script, without a test. The other order leaves the same files and rows. The area spec wants this one. |
| An extended code of SQLite is reduced to its primary code before it counts as damage | In the script, without a test. No damage that the tests make gives an extended code. |
| `user_version` is read before `quick_check` | In the script, without a test. The number is not judged before M0-25, and `quick_check` refuses a damaged header too. |
| A new file is refused for its mode, and not only for its owner | No file system of a test ignores a chmod. The check is the same function. M0-23 ran this case by hand for the directory. |
| The errors of closing a new file, of looking at it right after, and of closing a connection are returned | They do not fail on a local disk. |
| An `os.Lstat` that fails for another reason than a missing file ends the open | The directory would have to lose its permissions after `datadir.Open`. |
| The WAL test fails on a full disk, with SQLite's reason | No full disk was available. |
| The holder of the directory is the caller | A rule in the comment. The store cannot see the lock. |
| No subprocess and no network call inside `WriteTx`; no code opens the database files | Rules in the comments. For the second, `should_keep_the_lock_of_a_writer_when_the_store_is_opened_again_in_the_process` fails if `Open` itself does it. |

## Checked by hand

- **Kills.** A small program outside the repository opens the store in a new directory. 200 first starts were killed at
  moments spread over 1.2 times the length of a start, about 7 ms. Among what was left: 22 times nothing, 19 times a
  `signalbox.db` of 0 bytes, 9 times one in WAL mode without side files, 96 times one with them, and 54 times files of
  `wal-check.db`, two of them with a `-journal`. Each of the 200 next starts worked and left only `signalbox.db`.
- **No journal.** `inotifywait` on the directory during a first start: SQLite makes and deletes `wal-check.db-journal`, and
  for the database only `signalbox.db`, `-wal` and `-shm` appear. Without the connection of its own, a run in the scratch
  module stopped with a debugger before the journal is deleted left `signalbox.db-journal`, and every read-only open failed
  with code 776.
- **A damaged `-wal`.** Six bytes of its first frame overwritten: `Open` works and finds 300 of 301 rows. The committed row
  is lost, and nothing says so. SQLite treats a frame with a wrong checksum as the end of the log. `spec.md` has it under
  "Edge Cases".

The numbers are from `3b6c00a`. The kills and the watch were repeated on `cf17e3c`: again each of 200 next starts worked,
and no `signalbox.db-journal` appeared. The damaged `-wal` was tried on `3b6c00a` only.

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

On the final code, all with exit 0 in the worktree unless the table says more:

| Command | Result |
|---|---|
| `gofmt -l cmd internal tools` | Prints nothing |
| `go vet ./...`, `go build ./...`, `CGO_ENABLED=0 go build ./...` | 0 |
| `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` | 0 |
| `go test -race -count=1 ./...` | All packages pass |
| `go test -race -count=1 -tags=integration` of `internal/store`, `internal/private`, `internal/datadir` | Pass |
| `CGO_ENABLED=0 go test -count=1 -tags=integration ./internal/store/...` | Pass |
| `go test -race -count=20 -tags=integration ./internal/store` | Pass |
| `go test -cover -tags=integration` of the three packages, without `-count` | Pass; 95.5 % of the statements of `internal/store` |
| `darwin/arm64` with cgo off: `go build ./...`; `darwin/arm64`, `darwin/amd64` and `linux/arm64`: `go vet -tags=integration ./...` | 0 |
| `go list -deps ./cmd/signalbox`, searched for `modernc` | Prints nothing |
| `go mod verify`, `GOFLAGS=-mod=readonly go mod tidy -diff` | `all modules verified`; prints nothing |
| `go list -m modernc.org/sqlite modernc.org/libc` | v1.64.0 and v1.80.1 |
| `grep -nE '^(go\|toolchain) ' go.mod` | Only `go 1.27.0` |
| `make fmt-check`, `mod-check`, `adr-check`, `vet`, `test`, `build`, `test-nocgo`, `ci` | 0 |

`HOME` was an empty directory, and it was empty afterwards.

Not checked: the tests on macOS (M2-65), a file system without WAL support (M2-66; the test uses a part of SQLite that has
no shared memory instead), a loss of power, a full disk, and a run as root.

## Deviations

- Size, by `wc -l` with comments and blank lines. The card expects about 245 lines of production code. The whole is over the
  limit of 400, so it is committed in the two parts of the split point:

  | Part | `internal/store` | `internal/private` | `internal/datadir` | Sum |
  |---|---|---|---|---|
  | 1, up to `5ad9d7e` | 375 | 106 | 39 fewer | 442 |
  | 2, after it | 151 more | 0 | 0 | 151 |
  | Both | 526 | 106 | 39 fewer | 593 |

  Part 1 is 42 lines over 400 when the new package counts, which holds what left `internal/datadir`, `CreateFile` and the
  doc comments. Nothing was squeezed. If the limit is meant for each branch, part 2 can move to a branch of its own:
  `5ad9d7e` builds and passes its tests alone.
- Beside it: 1640 lines of tests (the card expects about 490), 69 lines of `go.mod` and `go.sum`, and `spec.md` and this
  file.
- The card names 15 tests. All are here under their names. The other tests are for cases that `spec.md` names.
- Card and area spec differ in two points, and the area spec is followed. The card asks for busy 0 from the checkpoint of
  the WAL test; the area spec also wants as many pages copied as logged. The card lets `Open` take the path of the
  database; section 3.3 of the area spec checks the whole directory, so `Open` takes that and adds the name.
- `spec.md` goes beyond the area spec in eight points and gives a reason for each. The area spec is not changed.
- `internal/datadir` changed, a package of M0-23: `refusal` and `shellWord` moved to `internal/private`.
  `datadir.RefusedError` is a second name for the same type. Its tests pass unchanged.
- `2b5802b` and `9619dc1` dropped the read of `user_version`, because nothing uses the number yet. That was a mistake: the
  card asks for the read. `feaf0d9` and `cf17e3c` put it back.

## Follow-ups

- M0-25: the comparison of `user_version` goes into `findDamage` in `damage.go`, where the number is read. A backup is a new
  file, so `private.CreateFile` fits, or `private.CheckFile` after `VACUUM INTO`. `newestBackup` knows the form of the
  names. If M0-25 writes them, one constant should hold the form.
- M0-31: `Store.reader` is not exported. `WriteTx` gives the function a context, and the function has to use it.
- M0-35: hold the directory with `datadir.Open` before `store.Open`, and end reads and writes before `Close`, which does not
  wait. `errors.As` finds the errors; an error can have more than one line when closing fails too.
- M2-63: the messages beyond the area spec are `cannot be checked (...)`, `cannot be private`, `it is missing or empty, but
  signalbox.db-wal has content`, and SQLite's reason in the WAL message. A damaged `-wal` loses commits without a message
  ("Checked by hand"); that task can decide whether to look for it.
- `sqlite.StrictPragmas(true)` holds for the process. Whoever opens another database with the driver gets it too.
- Whoever next changes the area spec can take over the eight points.

## Last verified state

The implementer ran every check above on `cf17e3c`, the last commit that changes code. The commit of this file changes none.
An independent review and a verification follow. The fixer or the orchestrating session records their results here.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- The recovery plan of the store (section 8.5 of [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md)) is not
  confirmed by a person. Until it is, nobody proposes a merge of store code into `main`.
- What happens with a damaged database is an open question to the owner. The default holds: refuse, and change nothing.
- The 13 modules that only `go.sum` names are open rows of gate M0-17. The plan goes on with them until the owner answers.
- The eight points of [`spec.md`](spec.md#beyond-the-area-spec) that the area spec does not have. Nobody has confirmed them.

## Next action

An independent review of this branch against `spec.md`. After it and the fixes, the orchestrating session merges the branch
into `develop`. M0-25 and M0-26 build on it.
