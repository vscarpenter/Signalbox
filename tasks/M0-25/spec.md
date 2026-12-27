# M0-25 · Implement the migration runner with backup and version refusal

Risk: high. The runner changes the schema of a person's database at each update, and its backup is the only way back.

Area spec: [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md), sections 3.3 (steps 5 to 8), 3.4 (messages 4 and 6
to 9), 4.1, 4.2 and 8. The reasons are in [ADR-0008](../../docs/adr/0008-migration-policy.md). This file repeats what the task
builds. Where it differs from the area spec, the area spec is right.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

The record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) applies that approval to the area specs as they are on
`develop` at `0800fa5`. It is not an approval in the owner's own words. For the recovery plan see
[Data-Loss Recovery](#data-loss-recovery).

## Goal

An update of `signalbox` changes the schema of an existing database completely or not at all, and never without a checked
copy to go back to.

## Inputs / Outputs

| Function | Contract |
|---|---|
| `Open(ctx, dir)` | Its parameters stay. It now checks the names of the migration files in the binary before it opens the database, and compares the version of the database with the highest number before `quick_check` and before a writer opens. The `Store` keeps the checked files. |
| `(*Store).Migrate(ctx, clk)` | Backs up, applies what is pending and checks the result. Does nothing if nothing is pending. `clk` gives the time in the name of the backup. The end of `ctx` stops it: the file that runs is rolled back, and the files before it stay. |

`Open` takes no list of files. The package embeds them, no other package has any, and so `Open` and `Migrate` cannot get
different ones. A test of the package puts its own files in their place, as it does with the other parts of `environment`.

**For M0-31**: add `internal/store/migrations/0001_<name>.sql`. Its tests call `Open` and then `Migrate`. No Go code changes.

**For M0-35**, inside the lock of `datadir.Open`:

```go
db, err := store.Open(ctx, dir.Path()) // steps 3 to 7 of section 3.3
// ...
err = db.Migrate(ctx, clock.System())  // step 8; on an error close db and end with status 1
```

**Errors** that a caller can tell apart with `errors.As`. Numbers and words are those of section 3.4 of the area spec.

| Error | Failure | From |
|---|---|---|
| `*NewerSchemaError` | 4 | `Open` |
| `*DamagedError`, for a version below 0 too | 5 | `Open` |
| `*MigrationFileError` | 6 | `Open` |
| `*BackupError` | 7 | `Migrate` |
| `*MigrationError` | 8 | `Migrate` |
| `*MigratedCheckError` | 9 | `Migrate` |

`Migrate` inside a `WriteTx` returns `ErrNestedWriteTx`. If the version or the list of tables cannot be read, the error has no
type and says `cannot migrate <path>: <reason>; nothing was migrated`.

**The files.** `internal/store/migrations/` has a `README.md` with the rules and no migration yet. `internal/store` embeds the
directory, so the build needs no `.sql` file.

**The check of the files**, without a database: each name that ends in `.sql` has the form `NNNN_<name>.sql`, with `<name>` of
lower-case letters, digits and `_`; the numbers are 0001, 0002 and so on; no file has a zero byte, because the driver reads
nothing after one. Every other name is ignored.

**`Migrate`** has these steps:

1. Reserve the one connection that writes. Every other write of the program waits until `Migrate` returns, so none falls
   between the copy and the first file.
2. Read the version. If no file has a higher number, end.
3. If the database has a table, back it up as section 4.2 of the area spec says.
4. Run each pending file in a transaction of its own that also sets the version.
5. Run `PRAGMA quick_check(1)` on the same connection.

**One transaction for a file.** SQLite asks the program about each statement while it compiles it (an authorizer). While a file
runs, the answer is no for `BEGIN`, `COMMIT`, `ROLLBACK`, `SAVEPOINT`, `PRAGMA`, `ATTACH` and `DETACH`. The statement does not
run then, the file is rolled back, and the error says which kind it was. `PRAGMA quick_check` is allowed: SQLite runs it itself
when a file adds a column to a `STRICT` table. A file for which SQLite never asked has no statement, and fails too.

**A backup** gets its name only after these steps, each of which can fail:

1. Make `backups/` with 0700 if it is missing, else check its type, owner and mode. Remove the `.partial` and
   `.partial-journal` files that have the name of a backup before that ending.
2. Refuse the new name if a backup has the same or a later one.
3. Create `<name>.partial` with 0600, and run `VACUUM INTO` on it.
4. Open it read-only and compare: `quick_check` finds nothing, the version is the same, and `sqlite_schema` has as many rows.
5. Sync it, link it to its name, remove the `.partial` name, and sync `backups/`, and the data directory too if `backups/` is
   new.

One function writes the form of a backup name, and the function that recognises one compares with what it writes.

## Corrections of the area spec

They are in the commit after this file. None is in section 8.

| Section | Correction |
|---|---|
| 3.3, 3.4 | A version below 0 is damage (failure 5). No Signalbox writes one, and "start the newer signalbox" would be wrong advice. |
| 3.4 | Failure 6 for a zero byte in a file. Failure 7 for a backup with a later name. Failure 9 has a second text for a check that did not come to its end, because "fails quick_check" would be false. |
| 4.1 | The runner refuses what would leave the transaction of a file, and a file without a statement |
| 4.2 | A name that does not sort after every other backup is refused. The clock went back then, and the last name would not be the newest copy, although the daemon and the restore steps take it for that. |
| 4.2 | Which connection runs the check after a migration, what the check of a copy does not see, and why nothing runs `PRAGMA foreign_key_check` |
| 7.1 | `internal/store` embeds the directory. `internal/store/migrations` is no Go package. |

## Constraints

- No new dependency. The authorizer is part of the public package of the driver, v1.64.0.
- No numbered migration: 0001 belongs to M0-31.
- The time comes from `internal/clock`. Nothing in `internal/store` reads the real clock.
- No code opens `signalbox.db`, `-wal` or `-shm`. A copy is another file, so it can be opened for the sync.
- No statement of the runner removes a table or a row, and no code removes a finished backup.
- Size: at most 400 lines of production code by `wc -l`, with comments and blank lines.

**The parts**, each a commit or more that builds and passes its tests alone:

1. File names, version refusal, runner. `Migrate` refuses a database with a table, because there is no backup yet.
2. The backup, in place of that refusal
3. `quick_check` after a migration

If the code goes over 400 lines, the parts that do not fit go to M0-54, the next free id. The refusal of part 1 then stays
until the backup is there.

## Decisions

- **No `PRAGMA foreign_key_check` after a migration.** A migration cannot break a foreign key: the writer checks them, a file
  cannot switch that off, and SQLite refuses a new column with a reference and a default. A key that another program had
  broken before would stop an update that is not its cause. The check is not free either: on 42 MB with 200,000 references it
  took 0.16 to 0.23 s, and `quick_check` 0.06 to 0.07 s. A restore puts back the rows as they were, so it breaks none. A later
  spec that allows a rebuild of a table switches foreign keys off, and has to add the check.
- **The check of a copy reads only.** It does not see a row that breaks a `CHECK`, a wrong value that is well formed, or an
  index that does not fit its table. That is right for a copy: it has to be as the database is.
- **A clock that went back stops the update** and does not lead to another name. A name with a made-up time would mislead the
  person who has to choose a backup.
- **Version 0 with tables** is migrated like any other database: with a backup, and rolled back if a name is taken. No
  Signalbox makes such a file. Nothing in it is lost.
- **A version above 0 without a table** is migrated without a backup, as section 4.2 of the area spec says: there is no row.

## Edge Cases

| Case | Behavior |
|---|---|
| A file has several statements, a trigger with a body, a comment or white space at its end, no last semicolon, or a byte order mark | Every statement runs. |
| A file is empty, or has only comments, white space, semicolons or a byte order mark | Failure 8, rolled back. Its number would be used up, and the file could never be corrected. |
| The second statement of a file fails | The first one is undone too. Files before it in the same start stay. |
| `ctx` ends between two files or inside one | Failure 8 with the error of the context, for the file that was next or that ran |
| Another write of the program comes while `Migrate` runs | It waits until `Migrate` returns, and then finds the new schema. |
| Two calls of `Migrate` at the same time | The second waits and finds nothing pending. |
| Another program writes between the copy and the first file | Not noticed. The row is in the database and not in the backup. The lock of the data directory keeps other daemons away. |
| A new database, or one of 0 bytes | No backup, and no `backups/` |
| `backups/` is a regular file, a symbolic link, of another user, or has a loose mode | `Open` refuses it already (failure 1). If that happens after `Open`, failure 7. |
| The clock stands still or went back | Failure 7 names the backup that is in the way, and says what to do. |
| The disk is full during the copy or its sync | Failure 7. The `.partial` file is removed. |
| The disk is full during a file | Failure 8. The file is rolled back. |
| The process is killed during the copy | A `.partial` file stays, and a `-journal` can. No refusal names it. The next start that migrates removes both. |
| The process is killed between the link and the removal of the `.partial` name | The backup is whole. The next start that migrates removes the other name. |
| The process is killed during a file | SQLite undoes the file at the next open. |
| A start fails after its backup, and the person starts again | One more backup, as section 3.4 says |
| A row broke a `CHECK` before the update | Failure 9, although the migration is not the cause. The check at the start cannot see it. The next start has nothing pending and works. |
| The path of the data directory has a quote, a space, `?`, `#` or `%` | The backup is in that directory. |

## Out of Scope

| Item | Task |
|---|---|
| `0001`, the first tables, their scoped queries | M0-31 |
| `0002` and `0003` | M1-06, M1-07 |
| The call at start-up, the prefix of the message, the exit status | M0-35 |
| Retention, `signalbox backup`, purge | M2-62 |
| Upgrades from each earlier version, kills on the real schema, the exact messages | M2-63 |
| Tests on macOS | M2-65 |
| Down migrations, a restore by the program | Nobody: the policy is forward only, and a person restores |
| A rebuild of a table, or a change that removes or rewrites rows | Nobody yet. It needs a spec with a recovery plan that the owner approved. |

## Data-Loss Recovery

The recovery plan is section 8 of the area spec. **The owner confirmed it on 2026-12-27**, as it stands at `c419532`, with the
words "yes - I confirm the recovery plan in section 8 as it stands". The orchestrating session told this task so and records it
in section 8.5. The confirmation is for that text. This task does not change section 8. It is no permission for a merge into
`main`.

- Affected records: every row of a database that an update migrates. Today there is none: no migration exists before M0-31, and
  no command calls `Migrate` before M0-35.
- What the task writes: new schema objects and the version, in one transaction for each file; a new file in `backups/`. What it
  removes: `.partial` and `.partial-journal` files with the name of a backup before that ending, in `backups/` only.
- Detection: failures 4 and 6 to 9 of the area spec. None is repaired by itself.
- Recovery: after failures 4, 6 and 7 nothing has changed. After failure 8 the old binary still works if the version did not
  move. Otherwise a person restores the backup that the message names, with the steps of section 8.3.
- Irreversible: once rows are written after a migration, a restore loses them.

## Acceptance Criteria and Verification Steps

Tests are in `internal/store`, in the integration tier unless marked "unit". Each uses its own temporary directory and its own
migration files.

**Files and versions**

1. A gap, a duplicate, a first number above 0001, another form of name, and a zero byte fail before the database is opened. Unit:
   `should_fail_when_migration_numbers_have_a_gap_or_duplicate`, `should_ignore_a_file_when_its_name_does_not_end_in_sql`,
   `should_find_no_fault_when_the_embedded_files_are_checked`. Integration:
   `should_not_open_the_database_when_a_migration_file_is_faulty`.
2. A newer database is refused with both versions, before a writer opens: `signalbox.db` and `-wal` are byte-identical, also when
   the version is only in the log. `should_refuse_to_open_when_database_version_is_newer_than_binary`. The version comes before
   `quick_check`: `should_say_that_the_database_is_newer_when_it_is_damaged_too`. A version below 0 is damage:
   `should_call_the_database_damaged_when_its_version_is_below_zero`.

**The runner**

3. All files run in order on a new database, without a backup, and the version is the highest number.
   `should_apply_pending_migrations_in_order_when_database_is_empty`. A second run changes nothing:
   `should_change_nothing_when_no_migration_is_pending`.
4. A failed statement leaves the schema and the version as they were before that file, and the error names the file.
   `should_leave_version_unchanged_when_a_migration_statement_fails`
5. A file that would leave its transaction is rolled back, whatever stands before and after that statement.
   `should_roll_back_a_file_when_it_leaves_its_transaction`. So is one without a statement:
   `should_roll_back_a_file_when_it_has_no_statement`. The writer works as before afterwards:
   `should_leave_the_writer_free_when_a_migration_has_failed`.
6. Every statement of a file runs, in each form of the first edge case.
   `should_run_every_statement_when_a_file_has_a_trigger_a_comment_or_a_byte_order_mark`,
   `should_add_a_column_with_a_check_when_the_table_is_strict`
7. The end of the context rolls back the file that runs and keeps the ones before it.
   `should_keep_the_files_before_it_when_the_context_ends_inside_a_file`,
   `should_apply_no_further_file_when_the_context_has_ended`
8. One `Migrate` runs at a time, and no other write in between. `should_migrate_once_when_two_calls_run_at_the_same_time`,
   `should_make_another_write_wait_when_a_migration_runs`,
   `should_refuse_to_migrate_when_it_is_called_inside_a_write_transaction`

**The backup**

9. A database with a table gets exactly one new backup before the first statement of a file runs. It has mode 0600, the version
   from before, and the rows from before. `should_write_backup_before_migrating_when_database_has_rows`,
   `should_create_backup_target_with_mode_0600_before_the_copy_starts`. One without a table gets none:
   `should_write_no_backup_when_the_database_has_no_table`.
10. A copy that fails, or does not pass its check, stops the update and leaves nothing behind.
    `should_remove_the_backup_target_when_the_copy_fails`, `should_not_migrate_when_the_copy_does_not_pass_its_check`,
    `should_not_migrate_when_backup_cannot_be_written`, `should_not_migrate_when_the_disk_is_full`
11. A killed copy is never offered as a backup, and the next start that migrates removes it and no other file.
    `should_offer_no_backup_when_the_copy_was_killed_or_is_empty`,
    `should_remove_the_leftover_of_a_killed_copy_when_the_next_start_migrates`
12. No backup is overwritten, and the newest copy has the last name.
    `should_keep_the_existing_backup_when_a_backup_name_is_already_taken`,
    `should_not_migrate_when_a_backup_has_a_later_name`. Unit: `should_recognise_a_backup_name_when_the_runner_wrote_it`
13. Special characters in the path change nothing. `should_write_backup_when_data_directory_path_contains_a_quote_and_a_space`
14. The steps of a restore bring back every row, and refuse a file that is empty, cut or of another version before anything is
    moved. `should_restore_identical_rows_when_backup_file_is_opened`,
    `should_move_nothing_when_the_file_to_restore_is_empty_cut_or_of_another_version`

**The check after a migration**

15. A database that fails the check is named together with its version and its backup.
    `should_name_the_backup_path_when_quick_check_fails_after_migrating`. The connection may write, so it finds a broken `CHECK`:
    `should_find_a_row_that_breaks_a_check_when_the_migrations_are_done`. A check that did not end is not called a failed one:
    `should_not_say_that_the_check_failed_when_it_did_not_end`.

**Kills**

16. After a kill at each of a few places the next start ends well, no row is lost, and the version fits the schema.
    `should_end_well_when_the_start_before_was_killed`

**Checks by hand**, with commands and output in [`todo.md`](todo.md):

17. A start that backs up and migrates is killed at each file system call it makes. After each kill the next start ends well, no
    row is lost, the version is the old or a new one with the schema that belongs to it, and no unfinished copy has the name of a
    backup.
18. A full disk at each place, with a limit on the size of files in a process of its own; a failed sync, link and directory.
19. Both blocks of section 8.3 of the area spec, taken out of the file by a program, on a disposable database that this runner has
    migrated and backed up. No step uses the program `sqlite3`.
20. Each rule of the code is broken on purpose in a copy, and a test notices.

Commands, from the repository root:

- `go test -race -tags=integration ./internal/store/...`
- `CGO_ENABLED=0 go test -tags=integration ./internal/store/...`
- `make build`, on a tree without a numbered migration
- `make ci` and `make test-nocgo`
