# M0-24 · Open the SQLite store with writer and reader handles

Risk: high. The task adds the first third-party Go modules, and it creates the file that will hold the data of a person.

Area specs: [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md), sections 2.2, 2.3 and 3 (files, permissions,
opening the store), and [`tasks/deps-baseline/spec.md`](../deps-baseline/spec.md), section 6 (the Go modules). The reasons
are in [ADR-0002](../../docs/adr/0002-sqlite-driver-and-cgo-off-builds.md) and
[ADR-0009](../../docs/adr/0009-data-directory-and-process-model.md). This file repeats what the task builds. Where it
differs from an area spec, the area spec is right.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

The record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) applies that approval to the area specs as they
are on `develop` at `0800fa5`. It is not an approval in the owner's own words. The record of gate M0-17 in the same file
approves the modules of section 6.1 of the dependency sheet. The 13 modules that only `go.sum` names are open rows there;
they come with the driver, and the record says that the plan goes on with them until the owner answers.

## Goal

`internal/store` opens one SQLite database with one writing connection and a few reading ones, all with the same
settings, and refuses a file system, a file or a setting that would put the data of a person at risk, without changing
that data.

## Inputs / Outputs

| Function | Contract |
|---|---|
| `Open(ctx, dir)` | Checks, creates and opens the database `signalbox.db` in `dir`, the absolute path of a directory that the caller holds with `datadir.Open`. Returns a `*Store`. `ctx` ends the checks early; the store does not depend on it afterwards. |
| `(*Store).WriteTx(ctx, fn)` | Runs `fn` in one transaction on the writer, which has the write lock from its start. Commits when `fn` returns nil. Rolls back when it returns an error, panics or ends its goroutine, and when `ctx` ends. Returns the error of `fn` as it is. |
| `(*Store).Close()` | Closes the readers, then the writer. |

`fn` gets a context. A `WriteTx` with that context inside `fn` returns `ErrNestedWriteTx` at once: the store has one
writer, and the inner call would wait for the outer one for ever.

The reader handle is not exported. No code outside the package uses it before the queries of M0-31.

**Errors** that a caller can tell apart with `errors.As`. Numbers and words are those of section 3.4 of the area spec.

| Error | Failure | Says |
|---|---|---|
| `*private.RefusedError` | 1 | Path and reason: a symbolic link, another type, another user, or the mode with the command that repairs it |
| `*WALError` | 3 | The directory, what SQLite answered, and that a local disk is needed |
| `*DamagedError` | 5 | The database file, the reason, that nothing was changed, and the newest finished backup or that there is none |
| `*PragmaError` | 10 | The database file, the pragma, its value and the value it must have |

Two more have no type: `cannot write to <dir>: <reason>`, when the WAL test fails for a reason that says nothing about WAL,
and `<path> cannot be checked (<reason>); signalbox has not changed it`.

**`internal/private`**, a new package, holds the rule of section 2.3 of the area spec for `internal/datadir` and
`internal/store`:

| Name | Contract |
|---|---|
| `CheckDir`, `CheckFile` | The rule for something that exists: type, owner, and mode 0700 or 0600. They return a `*RefusedError` or nil. |
| `CreateFile` | Makes an empty file with 0600, and looks at it afterwards. An existing name is an error, and what has the name is not touched. |
| `NotKept` | The refusal for something new whose mode does not hold |

`refusal` and `shellWord` move there from `internal/datadir`, so there is one copy of the rule and of its words. Two other
ways were considered. Exporting them from `internal/datadir` would make the store import that package, and section 7.1 of
the area spec does not name the store among its importers. A second copy would drift. `datadir.RefusedError` stays as a
name for the same type, so callers of `internal/datadir` see no change, and its tests do not change.

**On disk**, in the directory:

| Name | Mode | Life |
|---|---|---|
| `signalbox.db` | 0600 | Made by the first `Open`, never deleted |
| `signalbox.db-wal`, `signalbox.db-shm` | 0600 | Made by SQLite while the database is open, and left by a crash |
| `signalbox.db-journal` | 0600 | Made by SQLite while the writer changes a new or a restored file to WAL mode, and left by a crash in that moment |
| `wal-check.db` and its side files | 0600 | Inside `Open` only. After a crash the next `Open` removes them. |

**Order of `Open`** (steps 2 to 7 of section 3.3 of the area spec, without the comparison of versions):

1. Remove what a crash left of `wal-check.db`. Create it, open it as the writer does, and test: `journal_mode` answers
   `wal`, a table and one row can be written, and `PRAGMA wal_checkpoint` answers busy 0 and as many pages copied as
   logged. Remove it. A wrong answer, or shared memory that cannot be mapped, is a `*WALError`. Every other error, such as
   a full disk, is `cannot write to <dir>: <reason>`.
2. Check `signalbox.db`, `-wal`, `-shm`, `-journal`, `backups/` and `shadow/`, each if it exists, with `os.Lstat`.
3. Check the content.
   - If the database is missing or empty, refuse a `-wal` with content, else go on with step 4.
   - If `-journal` has content, open the database with `mode=rw` and read `user_version` once. SQLite puts back what the
     journal holds and deletes it. Close it.
   - Open the database with `mode=ro`, read `user_version`, and run `PRAGMA quick_check`. A version that cannot be read is
     failure 5 too. The number itself is not judged: M0-25 compares it here.
4. Create the database, empty, if it is missing.
5. Open the writer, which puts the file in WAL mode, and the reader. Read `journal_mode`, `foreign_keys` and
   `recursive_triggers` back on both.
6. Check the files of step 2 again. `-wal` and `-shm` are now there.

A failed step closes what is open and returns its error. Nothing is repaired or moved.

**Handles.** Values are from sections 3.1 and 3.2 of the area spec.

| Handle | Connections | Data source name |
|---|---|---|
| Writer | 1 | `_txlock=immediate`; `busy_timeout` 5000, `journal_mode` WAL, `synchronous` FULL, `foreign_keys` 1, `recursive_triggers` 1, `secure_delete` 1, `temp_store` MEMORY |
| Reader | At most 4, all kept | `busy_timeout` 5000, `foreign_keys` 1, `recursive_triggers` 1, `query_only` 1, `temp_store` MEMORY |

Two connections live only inside step 3 of `Open`. Each has `busy_timeout` 5000 and no other pragma. All names have
`mode=rw`, but for the check, which has `mode=ro`.

## Beyond the area spec

The first version of this spec went beyond the area spec in eight points. After the review the area spec has them, with one
change: the connection of its own that changed a new file to WAL mode without a journal is gone, because step 3 below
deals with a journal. `todo.md` lists the changes. Two details are still only here:

| Case | Here | Reason |
|---|---|---|
| `backups/` cannot be listed when the message about damage needs the newest backup | The message ends with `Its backups cannot be listed: <reason>` | "There is no backup" could be false. |
| The database is damaged, and there was a rollback journal | The reason ends with `, after SQLite had read signalbox.db-journal` | SQLite has written to the file then, and the journal can be one of another file. |

## Constraints

- Modules: `modernc.org/sqlite` v1.64.0 and what section 6.1 of the dependency sheet lists, `modernc.org/libc` at exactly
  v1.80.1. The commands are those of section 6.4. A module or version that is not listed stops the task.
- `go.mod` keeps `go 1.27.0` and gets no `toolchain` line. Nothing that `cmd/signalbox` reaches imports the store.
- The data source name comes from `url.URL` with constant parameters. `sqlite.StrictPragmas(true)` is set before the first
  connection of `Open`. It holds for the process.
- No code of the package opens `signalbox.db`, `-wal` or `-shm`, except to create the first one while it does not exist.
  Closing such a file drops SQLite's locks of this process. Types, modes and sizes come from `os.Lstat`.
- No subprocess and no network call runs inside `WriteTx`. This is a rule for callers, in its comment.
- Only the public package of the driver is imported. The package reads no time.
- Size: at most 400 lines of production code by `wc -l`. The split point of the card is planned from the start: part 1 is
  everything without step 3, part 2 is step 3 with `DamagedError`. Part 1 has the refusal of a `-wal` without its database
  as a plain error, because without it a start would delete commits. Part 2 comes after it, and before M0-25.

## Edge Cases

| Case | Behavior |
|---|---|
| The path of the directory has `?`, `#`, `%`, a quote or a space | The database is in that directory and nowhere else. |
| The path is not absolute | An error. Nothing is created. |
| The process is killed after the creation of `signalbox.db` and before its first write | An empty file stays. It holds nothing, and the next `Open` goes on with it as with a new one. |
| The process is killed, or the machine loses power, while a new or a restored file changes to WAL mode | `signalbox.db-journal` can stay. The next `Open` lets SQLite undo the change, and does it again. |
| `signalbox.db-journal` belongs to another file, because somebody put a backup in the place of the database and left the old journal | SQLite writes the old pages into the new file and cuts it to the old length, at the first connection that may write, and gives no error. A restored file of 671744 bytes became one of 20480 with `invalid page number`. SQLite cannot tell whose journal it is, and neither can `Open`. Only the steps of a restore prevent this: section 8.3 of the area spec moves the journal away. The backup itself stays good. |
| `signalbox.db-wal` belongs to another file, for the same reason | The same: `Open` succeeds, `quick_check` says `ok`, and of 301 rows 1 was left. Section 8.3 moves the log away too, and the refusal of a log without its database says so. |
| A journal beside a missing or empty database | SQLite deletes it. It holds no commit: only pages as they were before a write that did not end. |
| The process is killed later | `-wal` and `-shm` stay. The next `Open` checks the database with them, and every commit is there. |
| `quick_check` fails while such a `-wal` is there | Refused. `signalbox.db` and `-wal` are byte-identical afterwards. `-shm` is an index of the `-wal` without data of its own; the first connection of any start builds it again, so its bytes can differ. |
| `quick_check` fails and there is no `-wal` | Refused. The read-only connection can leave a `-shm` and a `-wal` of 0 bytes (section 3.4 of the area spec). |
| The `-wal` itself is damaged | SQLite reads it up to the first frame with a wrong checksum and ignores the rest. No check of this task sees that. |
| Refusals 1 and 3 | The database is not opened: it, `-wal` and `-shm` are byte-identical. |
| Refusal 10 | No row is changed. Closing the writer can copy the `-wal` into the database. |
| The disk is full | The WAL test fails, so the database is not opened. The message has the reason and names no other directory: a person who chose one would start with an empty store, without holds. |
| `backups/` has unfinished copies or files with other names | They are not named as a backup. |
| `backups/` cannot be listed | The error says so, and does not say that there is no backup. |
| A second `Open` of the same directory | The lock of `datadir.Open` prevents it. If it happens all the same: one after the other, both stores work, and the second takes no lock away from the first. Two calls at the same time use the same `wal-check.db`, so one or both can fail with a wrong reason, such as `file exists`. No committed row is lost. |
| Two calls of `WriteTx` at once | The second waits until the first ends or its own context does. |
| `WriteTx` inside `WriteTx` with another context than the one that `fn` got | Not recognised. It waits until that context ends, so for ever with `context.Background()`. The comment says so. |
| `fn` ignores an error of `tx` | SQLite can have ended the transaction with that error, for example when a context of one statement ends. What `fn` wrote before is gone, and what it writes after is committed alone, also when `WriteTx` then returns an error. The comment says so. |
| `ctx` ends inside `fn` | `database/sql` rolls back. `WriteTx` returns an error, also when `fn` returns nil. |
| `Close` while a read is open | `Close` does not wait. The read goes on to its end, and its connection closes then. Nothing is lost. The caller ends its reads and writes before it gives up the directory. |
| A call after `Close` | An error of `database/sql` |

## Out of Scope

| Item | Task |
|---|---|
| Migration files and their check, the comparison of `user_version`, backups, `quick_check` after a migration | M0-25 |
| Tables, scoped queries | M0-31 |
| The write function of `internal/ingest` | M0-32 |
| The cost of the driver in the binary | M0-26 |
| `serve`: the order with lock and listener, the prefix of the message, the exit status | M0-35 |
| Retention, `signalbox backup`, purge | M2-62 |
| Crash and damage tests on the real schema, the exact messages | M2-63 |
| Tests on macOS; file systems without WAL support | M2-65, M2-66 |
| Moving a damaged file aside, if the owner wants that | Nobody yet: open question of gate M0-18 |
| Repairing loose permissions | Nobody: the message says what to run |

## Data-Loss Recovery

The recovery plan is section 8 of the area spec. **A person has not confirmed it** (section 8.5 there). Until then nobody
proposes a merge of store code into `main`.

- Affected records: none today. No table exists before M0-31, and no command opens the store before M0-35. From then on
  `Open` is what stands between a start and every row.
- What `Open` can write or remove: `wal-check.db` and its side files, which are its own; a `signalbox.db` that is missing
  or empty; and through SQLite the `-wal`, whose commits go into the database when the last connection closes, and the
  `-journal`, which SQLite uses to undo a write that did not end.
- What `Open` removes: only files with the names of `wal-check.db`. The area spec reserves these names, the caller holds
  the directory, and `unlink` removes no directory. A refused `signalbox.db` always stays, also a new one: it is empty,
  and since step 1 makes a file in the same way, the next start fails there with the right message.
- Detection: step 3 for damage, and the refusal of an empty database beside a `-wal` with content.
- Irreversible: nothing for a database that is refused. Once it is open, SQLite overwrites what a caller deletes
  (`secure_delete`). That is wanted. A journal or a log of another file, left beside a restored one, damages the restored
  file. The backup it came from stays good.
- Damaged databases are refused and stay as they are. That is the default of the area spec. The owner has not answered
  the question.

## Acceptance Criteria and Verification Steps

Tests are in `internal/store`, in the integration tier unless marked "unit". Each uses `homeguard.New(t)` and files in its
temporary directory, never `:memory:`. A test that damages a file does so to a file it has made there.

1. The modules are the approved ones. `go list -m modernc.org/sqlite modernc.org/libc` prints v1.64.0 and v1.80.1,
   `go mod verify` passes, `go mod tidy -diff` prints nothing, the requirements equal the block in section 6.1 of the
   dependency sheet, `grep -nE '^(go|toolchain) ' go.mod` prints only `go 1.27.0`, and the audit of section 6.4 finds
   nothing.
2. A changed libc version fails a test. Unit: `should_fail_when_libc_version_differs_from_the_driver_requirement`, on the
   real `go.mod` and on altered copies in memory.
3. After `Open`, `journal_mode` is `wal` and foreign keys are on. `should_report_wal_and_foreign_keys_on_when_store_opens`
4. Every connection of both handles has every pragma of its handle, `temp_store` too; a broken foreign key fails on the
   writer, and a write fails on each reader.
   `should_enforce_foreign_keys_and_recursive_triggers_on_every_pooled_connection`. Unit:
   `should_put_every_required_pragma_in_the_dsn_when_writer_and_reader_dsns_are_built`, and for the two connections of
   step 3 `should_name_the_database_when_a_dsn_for_the_check_is_built`. No connection makes a database file:
   `should_create_no_file_when_a_connection_finds_none`, `should_create_no_file_when_the_check_finds_none`.
5. The database, `-wal` and `-shm` have mode 0600 under the umasks 000, 022 and 0277.
   `should_create_database_files_with_mode_0600_when_umask_is_permissive`
6. Twenty writers and twenty readers at once: each write commits, and no caller sees a busy error, under the race
   detector. `should_serialise_writers_when_two_goroutines_write_under_race_detector`. A write transaction has the lock
   before its first write: `should_hold_the_write_lock_from_the_start_when_a_write_transaction_begins`.
7. A reader sees a committed row, and not one that is not committed.
   `should_let_reader_see_committed_row_when_writer_is_idle`
8. Rows survive `Close` and a kill. `should_keep_committed_rows_when_store_is_closed_and_reopened`,
   `should_keep_committed_rows_when_the_process_is_killed`
9. A failed WAL test names the directory, and neither `signalbox.db` nor `wal-check.db` is there afterwards.
   `should_refuse_with_directory_named_when_write_and_checkpoint_check_fails`. A database that was there is as before:
   `should_leave_the_database_files_alone_when_the_wal_test_fails`. The test itself finds a connection that has no WAL and
   a checkpoint that copies too little: `should_fail_the_wal_test_when_the_database_has_no_log`,
   `should_fail_the_wal_test_when_a_checkpoint_cannot_copy_every_page`, and in the unit tier
   `should_fail_the_wal_test_when_the_checkpoint_is_busy_or_copies_too_little`. It removes what a crash left, and works
   after it: `should_remove_the_wal_test_file_when_a_crash_left_it`. What it cannot remove is named:
   `should_fail_and_name_the_path_when_the_wal_test_file_cannot_be_removed`. An error that says nothing about WAL is
   reported as what it is, without another directory, and the database is as before:
   `should_blame_the_file_system_only_when_the_error_is_about_wal`, and with a real limit on the size of files
   `should_name_no_other_directory_when_nothing_can_be_written`.
10. A database file, `backups/` or `shadow/` with a loose mode, of another type or of another user is refused, and
    everything on disk is as before. `should_refuse_when_a_database_file_backups_or_shadow_has_a_loose_mode`,
    `should_refuse_when_a_database_file_backups_or_shadow_is_something_else`,
    `should_refuse_a_database_when_it_belongs_to_another_user`. So is a new file that is not private, and nothing stays:
    `should_refuse_and_leave_nothing_when_a_new_file_is_not_private`. A side file that gets a loose mode while `Open` runs
    is refused too: `should_refuse_when_a_side_file_is_loose_after_the_open`.
11. A pragma with another value is refused with its name and both values.
    `should_refuse_when_a_pragma_reads_back_another_value`, for each of the three pragmas on each handle. One that cannot
    be read fails the open: `should_fail_when_a_pragma_cannot_be_read`.
12. The database is where it should be for a path with special characters.
    `should_open_the_intended_file_when_data_directory_path_has_a_question_mark_hash_or_percent`. A relative path fails:
    `should_fail_when_the_directory_is_not_an_absolute_path`.
13. After `Open` the process refuses a pragma value with two statements.
    `should_refuse_connection_when_a_pragma_value_holds_two_statements`
14. A transaction that fails, panics or ends its goroutine leaves no row, and the next one works.
    `should_roll_back_and_free_the_writer_when_transaction_function_fails_or_panics`. The same when the context ends inside
    it, with the error of the context: `should_roll_back_when_the_context_ends_inside_the_transaction`.
15. A waiting `WriteTx` returns when its context ends. `should_stop_waiting_when_the_context_ends_before_the_writer_is_free`.
    A nested one returns at once: `should_refuse_a_write_transaction_when_it_is_inside_another`.
16. `Close` with an open read loses nothing: `should_keep_every_row_when_store_is_closed_while_a_read_is_open`. A call
    after `Close` fails: `should_fail_when_the_store_is_used_after_close`.
17. A second `Open` in the same process takes no lock from the first: while a write transaction is open, another process
    still cannot write. `should_keep_the_lock_of_a_writer_when_the_store_is_opened_again_in_the_process`
18. An empty database is opened like a new one. `should_open_an_empty_database_file_like_a_new_one`. So is one with the
    rollback journal of a killed process, and it has what was committed:
    `should_open_with_the_committed_rows_when_a_killed_process_left_a_rollback_journal`. Check by hand: kill a first
    start, and a first start after a restore, at each file system call; each next start works. When the context ends,
    `Open` returns its error and blames neither the file system nor the database:
    `should_return_the_error_of_the_context_when_it_ends_during_the_open`,
    `should_return_the_error_of_the_context_when_it_ends_after_the_creation`. No connection stays open:
    `should_leave_no_descriptor_open_when_the_store_is_closed`.
19. Part 2. A damaged page and a damaged header are refused, with a `-wal` of a killed process and without one.
    `signalbox.db` and `-wal` are byte-identical afterwards. The error has the path, the reason and the newest finished
    backup, or says that there is none. `should_refuse_to_open_when_quick_check_fails_on_a_corrupted_file`,
    `should_name_the_newest_finished_backup_when_the_database_is_damaged`,
    `should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed`. After an undone write the reason names the
    journal: `should_name_the_journal_when_the_database_is_damaged_after_an_undone_write`.
20. A missing or empty database beside a `-wal` with content is refused, nothing changes, and the message says what to do
    with the log. `should_refuse_and_keep_the_log_when_the_database_beside_it_is_missing_or_empty`. An empty `-wal` alone is
    no reason to refuse: `should_open_a_new_database_when_an_empty_log_is_all_that_is_left`. Part 2 makes it a
    `*DamagedError`: `should_name_the_backup_when_a_log_has_lost_its_database`.
21. Part 2. A database that SQLite cannot open or that is locked is not called damaged, and neither is one whose check the
    context ended. `should_not_call_the_database_damaged_when_it_cannot_be_checked`,
    `should_tell_damage_from_a_lock_and_a_missing_file_when_sqlite_answers_with_an_error`,
    `should_return_the_error_of_the_context_when_it_ends_during_the_check`
22. `internal/private`: a new file has 0600 under any umask, an existing name is not touched, and a file whose mode does
    not hold is refused. `should_create_an_empty_file_with_mode_0600_when_the_umask_takes_or_leaves_bits`,
    `should_leave_what_has_the_name_when_a_file_is_created`, `should_refuse_a_new_file_when_it_is_not_private`. The rule
    for a file that exists: `should_refuse_a_file_when_its_mode_is_not_0600`,
    `should_refuse_what_is_no_file_or_belongs_to_another_user_when_it_is_checked`. The tests of `internal/datadir` pass
    without a change.
23. The store tests pass with `-race` and with cgo off. `go list -deps ./cmd/signalbox | grep modernc` prints nothing.

Commands, from the repository root:

- `go mod verify`, `go list -m modernc.org/sqlite modernc.org/libc`, and the audit of section 6.4 of the dependency sheet
- `go test -race -tags=integration ./internal/store/... ./internal/private/... ./internal/datadir/...`
- `CGO_ENABLED=0 go test -tags=integration ./internal/store/...`
- `CGO_ENABLED=0 go build ./...`, and the same with `GOOS=darwin GOARCH=arm64`
- `make ci`
