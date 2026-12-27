# M0-53 · Refuse a damaged database

- Area spec: [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md), steps 5 and 6 of section 3.3, and failure 5 of
  section 3.4.
- Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md), which opens M0-24. This task is the
  last of three parts of M0-24, split off on 2026-12-27 because the whole had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1), not in the owner's own words; reviewed
  independently together with M0-24.

Risk: high. A damaged database that is opened for writing can lose what is still good in it.

## Goal

`Open` refuses a damaged database and changes nothing in it, says what is broken, and names the newest backup. After
this task `Open` may be called.

## Scope

- `internal/store/damage.go` with its tests, brought back by the revert of the last commit of
  [M0-24](../M0-24/spec.md#the-split) that changes code, and its call in `Open`.
- The comment of `Open` names the `*DamagedError` again and loses the warning that the content is not checked.

## Inputs / Outputs

`Open` returns two more errors. The words are those of failure 5 in the area spec.

| Error | Says |
|---|---|
| `*DamagedError`, found by `errors.As` | The database file, the reason, that nothing was changed, and the newest finished backup or that there is none |
| No type | `<path> cannot be checked (<reason>); signalbox has not changed it`, when SQLite fails for a reason that says nothing about the content, such as a lock of another program |

**The check.** It is step 3 of `Open` in the spec of M0-24:

1. If the database is missing or empty, refuse a `-wal` with content, now as a `*DamagedError`. Without such a log there is
   nothing to check.
2. If `-journal` has content, open the database with `mode=rw` and read `user_version` once. SQLite puts back what the
   journal holds and deletes it. Close it.
3. Open the database with `mode=ro`, read `user_version`, and run `PRAGMA quick_check(1)`. A version that cannot be read is
   damage too. The number itself is not judged: M0-25 compares it here. Close it.

Both connections have `busy_timeout` 5000 and no other pragma.

SQLite's answer counts as damage when its primary code is 11 (corrupt), 26 (not a database) or 1 (a generic error, for
example a schema format that does not exist). Every other error, such as a lock or a file that cannot be opened, does not.

## Beyond the area spec

| Case | Here | Reason |
|---|---|---|
| `backups/` cannot be listed when the message needs the newest backup | The message ends with `Its backups cannot be listed: <reason>` | "There is no backup" could be false. |
| The database is damaged, and there was a rollback journal | The reason ends with `, after SQLite had read signalbox.db-journal` | SQLite has written to the file then, and the journal can be one of another file. |

## Constraints

- No code opens a database file itself. Sizes come from `os.Lstat`, and only SQLite reads the content.
- Nothing is repaired, moved or deleted.
- Size: with the call at most 400 lines of production code by `wc -l`.

## Edge cases

| Case | Behavior |
|---|---|
| `quick_check` fails while a `-wal` with content is there | Refused. `signalbox.db` and `-wal` are byte-identical afterwards. `-shm` is an index of the `-wal` without data of its own; the first connection of any start builds it again, so its bytes can differ. |
| `quick_check` fails and there is no `-wal` | Refused. The read-only connection can leave a `-shm` and a `-wal` of 0 bytes (section 3.4 of the area spec). |
| A process was killed while a new or a restored file changed to WAL mode | Without step 2 the read-only connection would fail with code 776 at every start. With it the database opens and has what was committed. |
| The journal belongs to another file | SQLite writes the old pages into the database before the check. The check then finds the damage, and the reason names the journal. The backup stays good. The steps of a restore prevent this (section 8.3 of the area spec). |
| The `-wal` belongs to another file | Not noticed: `quick_check` can say `ok` while rows are gone. In a run 1 of 301 was left. The same steps prevent it. |
| The `-wal` itself is damaged | SQLite reads it up to the first frame with a wrong checksum and ignores the rest. This check does not see that. |
| `backups/` has unfinished copies or files with other names | They are not named as a backup. |
| `backups/` cannot be listed | The error says so, and does not say that there is no backup. |
| The context ends during the check | Its error comes back, and the database is not called damaged. |

## Out of scope

| Item | Task |
|---|---|
| The comparison of `user_version`, making backups, `quick_check` after a migration | M0-25 |
| Damage tests on the real schema, the exact messages, a damaged `-wal` | M2-63 |
| Moving a damaged file aside, if the owner wants that | Nobody yet: open question of gate M0-18 |

## Data-loss recovery

The recovery plan is section 8 of the area spec. **A person has not confirmed it** (section 8.5 there). Until then nobody
proposes a merge of store code into `main`.

- Affected records: none today. No table exists before M0-31, and no command opens the store before M0-35.
- What this task can write: through SQLite, the pages of a rollback journal, back into the database that a write was cut
  off in. That journal holds no commit. If it belongs to another file, the database is damaged by it; the backup it came
  from is not.
- Detection: `quick_check`, which does not compare indexes with their tables.
- Damaged databases are refused and stay as they are. That is the default of the area spec. The owner has not answered
  the question.

## Acceptance criteria

The numbers are those of the whole in the spec of M0-24. Tests are in `internal/store`, in the integration tier unless marked
"unit". A test that damages a file does so to a file it has made in its temporary directory.

- 4. The two connections of the check have the right names and make no database file. Unit:
  `should_name_the_database_when_a_dsn_for_the_check_is_built`. `should_create_no_file_when_the_check_finds_none`
- 18. The database of a killed process that left a journal opens, and has what was committed:
  `should_open_with_the_committed_rows_when_a_killed_process_left_a_rollback_journal`. Check by hand: kill a first start, and
  a first start after a restore, at each file system call; each next start works.
- 19. A damaged page and a damaged header are refused, with a `-wal` of a killed process and without one. `signalbox.db` and
  `-wal` are byte-identical afterwards. The error has the path, the reason and the newest finished backup, or says that
  there is none. `should_refuse_to_open_when_quick_check_fails_on_a_corrupted_file`,
  `should_name_the_newest_finished_backup_when_the_database_is_damaged`,
  `should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed`. After an undone write the reason names the
  journal: `should_name_the_journal_when_the_database_is_damaged_after_an_undone_write`.
- 20. A log without its database is a `*DamagedError`: `should_name_the_backup_when_a_log_has_lost_its_database`.
- 21. A database that SQLite cannot open or that is locked is not called damaged, and neither is one whose check the context
  ended. `should_not_call_the_database_damaged_when_it_cannot_be_checked`,
  `should_tell_damage_from_a_lock_and_a_missing_file_when_sqlite_answers_with_an_error`,
  `should_return_the_error_of_the_context_when_it_ends_during_the_check`
- The Go files equal those of `d4cb787`, the last commit of `feat/store-open` with the whole:
  `git diff d4cb787 -- internal go.mod go.sum` prints nothing.
- `make ci` and `make test-nocgo` pass, also after the merge of the three parts into `develop`.
