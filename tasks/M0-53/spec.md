# M0-53 · Refuse a damaged database

- Area spec: [`tasks/store-schema-v1/spec.md`](../store-schema-v1/spec.md), steps 5 and 6 of section 3.3, failure 5 of
  section 3.4, and the recovery plan in section 8.
- Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md), which opens M0-24. This task is the
  last of three parts of M0-24, split off on 2026-12-27 because the whole had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1), not in the owner's own words; reviewed
  independently together with M0-24.

Risk: high. A damaged database that is opened for writing can lose what is still good in it.

## Goal

`Open` refuses a damaged database, says what is broken, whether its files can have changed, and names the newest backup.
It changes nothing itself. Only SQLite undoes an unfinished write first, if a rollback journal is there. After this task
`Open` may be called.

## Scope

- `internal/store/damage.go` with its tests, brought back by the revert of the last commit of
  [M0-24](../M0-24/spec.md) that changes code, and its call in `Open`.
- The comment of `Open` names the `*DamagedError` again and loses the warning that the content is not checked.
- From the verification of the three parts: a message that is true after an undone write, the refusal of a journal without
  its database, and the recovery plan (sections 8.1 to 8.3 of the area spec), which had gaps.
- From the second verification: a database of 1 byte counts as empty, as it does for SQLite. The message speaks of this
  start alone. The recovery plan has one block for a restore, which needs no program of SQLite, and one for a start
  without a backup.

## Inputs / Outputs

`Open` returns two more errors. The words are those of failure 5 in the area spec.

| Error | Says |
|---|---|
| `*DamagedError`, found by `errors.As` | The database file, the reason, what has changed, and the newest finished backup or that there is none |
| No type | `<path> cannot be checked (<reason>)` and what has changed, when SQLite fails for a reason that says nothing about the content, such as a lock of another program |

**What has changed** is one of two texts in both messages:

- `this start has not changed it`: no byte of the database, `-wal` and `-journal` is another one than before this start.
  An earlier start can have undone a write. The journal is gone then, so the next start cannot know.
- `SQLite first tried to undo an unfinished write in it, which can have changed signalbox.db and signalbox.db-wal and
  removed signalbox.db-journal`: step 2 below has run. It says "can" because the code does not compare the files.

**The check.** It is step 3 of `Open` in the spec of M0-24:

1. If the database is missing or empty, refuse a `-wal` with content, now as a `*DamagedError`. "Empty" is what SQLite takes
   for it: 0 bytes or 1 byte. If the database is missing or has 1 byte, refuse a `-journal` with content too. Without such
   a file there is nothing to check.
2. If `-journal` has content, open the database with `mode=rw` and read `user_version` once. SQLite puts back what the
   journal holds and deletes it. Close it. That moves a `-wal` into the database.
3. Open the database with `mode=ro`, read `user_version`, and run `PRAGMA quick_check(1)`. A version that cannot be read is
   damage too. The number itself is not judged: M0-25 compares it here. Close it.

Both connections have `busy_timeout` 5000 and no other pragma.

SQLite's answer counts as damage when its primary code is 11 (corrupt), 26 (not a database) or 1 (a generic error, for
example a schema format that does not exist). Every other error, such as a lock or a file that cannot be opened, does not.

## Beyond the area spec

| Case | Here | Reason |
|---|---|---|
| `backups/` cannot be listed when the message needs the newest backup | The message ends with `Its backups cannot be listed: <reason>` | "There is no backup" could be false. |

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
| The journal belongs to another file | SQLite writes the old pages into the database before the check. The check finds the damage in some cases and not in all. Two that it cannot find: a journal of another program that holds every page of its own database, whose rows are there then, and the journal of a first start in a new directory, which says that the database was empty and makes it so. [`todo.md`](todo.md#checked-by-hand) has the counts. The backup stays good. The steps of a restore prevent this (section 8.3 of the area spec). |
| The journal is cut, or is no journal | SQLite puts back what it can read of it, if anything. If the database is damaged after that, it is refused. |
| A journal with content is beside a database that is missing or has 1 byte | Refused, and nothing changes. The spec of M0-24 let SQLite delete it. If the database was only moved, its unfinished write is undone once it is back. The daemon never leaves this beside a missing file: it makes `signalbox.db` before SQLite makes a journal. For 1 byte see two rows below. |
| A journal with content is beside a database of 0 bytes | Opened like a new one. A kill of the daemon's first start leaves this, and a refusal would lock it out. |
| The database has 1 byte, for example after `echo > signalbox.db` | With a `-wal` or a `-journal` that has content, refused. SQLite would delete either without a word. Alone, opened like a new one. The daemon never makes such a file. If a start with one is killed at the wrong moment, a journal stays beside it and the next start refuses. |
| The database has 2 to 101 bytes | Left to SQLite. It keeps a `-wal` then: the start is refused, or has every row if the log has every page. With a `-journal` the start is refused too, unless that journal says that the database was empty. |
| The `-wal` belongs to another file | Not noticed: `quick_check` says `ok` while rows are gone. The same steps prevent it. |
| The `-wal` itself is damaged | SQLite reads it up to the first frame with a wrong checksum and ignores the rest. This check does not see that. If SQLite had begun to move that log into the database, the two no longer fit, and the check finds only a part of the damage. |
| A start after one that has undone a write | The message says `this start has not changed it`. |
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
  off in, and at the end of that connection the commits of a `-wal`. That journal holds no commit. If it belongs to
  another file, the database is damaged by it; the backup it came from is not. The message says that SQLite did this.
- Detection: `quick_check`, which does not compare indexes with their tables. Section 8.2 of the area spec has what it does
  not find.
- Damaged databases are refused and stay as they are, but for what step 2 does. That is the default of the area spec. The
  owner has not answered the question.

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
  `should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed`.
- 19a. The message says that nothing has changed only if that is so, and names every file that has. The bytes before and
  after are compared for a journal of another file, a cut one, and one of 1 byte, beside a damaged database, with and
  without a good `-wal`: `should_say_what_has_changed_when_there_was_a_journal`. The same for a database that cannot be
  checked: `should_not_say_that_nothing_has_changed_when_the_check_fails_after_a_journal`.
- 19b. Damage that SQLite reports as an error after an undone write is a `*DamagedError` too:
  `should_return_a_damaged_error_when_sqlite_fails_after_an_undone_write`.
- 19c. The start after an undone write says that this start has changed nothing, and no byte is another one:
  `should_speak_of_this_start_only_when_an_earlier_one_has_undone_a_write`.
- 20. A log or a journal without its database is a `*DamagedError`, also beside 1 byte:
  `should_name_the_backup_when_a_log_has_lost_its_database`,
  `should_refuse_and_keep_the_journal_when_the_database_beside_it_is_missing_or_has_one_byte`. Put back, the database opens
  with every committed row. A database of 2 bytes is left to SQLite, and the log stays:
  `should_leave_a_database_of_two_bytes_to_sqlite_when_a_log_or_a_journal_is_beside_it`. An empty journal alone is no reason
  to refuse:
  `should_open_a_new_database_when_an_empty_journal_is_all_that_is_left`.
- 21. A database that SQLite cannot open or that is locked is not called damaged, and neither is one whose check the context
  ended. `should_not_call_the_database_damaged_when_it_cannot_be_checked`,
  `should_tell_damage_from_a_lock_and_a_missing_file_when_sqlite_answers_with_an_error`,
  `should_return_the_error_of_the_context_when_it_ends_during_the_check`
- At `453cd4b` the Go files equal those of `d4cb787`, the last commit of `feat/store-open` with the whole. After it only the
  tests, `internal/store/damage.go` and a comment in `store.go` change, for the findings of the verification.
- Check by hand: both blocks of section 8.3 of the area spec, as they are in the text, in `sh`, `bash` and an Almquist shell,
  with a space and quotes in the path. A good backup comes back with every row. For a bad one no file is moved, except for a
  damaged page, which the start then refuses. A second round with the older backup works. After an interruption between any
  two commands the same block again has the same result, and no file from before is lost.
- `make ci` and `make test-nocgo` pass, also after the merge of the three parts into `develop`.
