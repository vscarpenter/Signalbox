# M0-53 · Refuse a damaged database

Risk: high. The spec is [`spec.md`](spec.md). The orchestrating session split this task off M0-24 on 2026-12-27, under the
plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card.

Branch: `feat/store-content-check`, stacked on `feat/store-open` at `4f24faf`, in a linked worktree. `git status` was clean
before the first edit.

## Plan

- [x] Spec first, in a commit of its own
- [x] Bring the code and its tests back with `git revert` of `d8def45`
- [x] Green run and project checks
- [ ] Verification together with M0-52 and M0-24
- [ ] Merge into `develop` directly after M0-24, with one push, so that no pushed state lacks this part

## Size

By `wc -l`: `damage.go` has 157 lines, and `store.go` one line less than before. That is 156 lines of production Go.
`damage_integration_test.go` (245) and `damage_test.go` (14) are 259 lines of tests.

## On this branch

After the revert, on linux/amd64, 2026-12-27:

- `git diff d4cb787 -- internal go.mod go.sum cmd tools` prints nothing. `d4cb787` is the last commit of `feat/store-open`
  with the whole.
- The 27 commands of the table under "Checks" in [`tasks/M0-24/todo.md`](../M0-24/todo.md#checks) exit 0, `make ci` and
  `make test-nocgo` among them.

The code was written, reviewed and fixed on `feat/store-open` before the split, so the runs below are of the whole.

**Trial merges**, in a scratch clone, onto `develop` at `ce3aa26`. No conflict, and `make ci` and `make test-nocgo` exit 0 after
each:

| Merge | Production Go |
|---|---|
| `refactor/private-files` at `acf7799` | 119 lines added, 52 removed |
| `feat/store-open` at `4f24faf` | 400 added |
| `feat/store-content-check` at `453cd4b` | 161 added, 5 removed |

## Red run

Go 1.27.5 on linux/amd64. Each run is on stubs that compile, before the code it tests, and each is a commit.

**First version** (`c5823e6`): `go test -count=1 -tags=integration ./internal/store/`, exit 1. 7 of its 8 tests fail:

| Test | Key line, shortened |
|---|---|
| `should_refuse_to_open_when_quick_check_fails_on_a_corrupted_file` | `error = <nil>, want a DamagedError` and `the disk has changed.` |
| `should_refuse_and_keep_the_log_when_the_database_beside_it_is_missing_or_empty`, now in M0-24 | the same two |
| `should_not_call_the_database_damaged_when_it_cannot_be_checked` | `error = <nil>, want that .../signalbox.db cannot be checked` and `the disk has changed.` |
| `should_return_the_error_of_the_context_when_it_ends_during_the_check` | `error = <nil>, want context canceled` |
| `should_tell_damage_from_a_lock_and_a_missing_file_when_sqlite_answers_with_an_error` | `saysDamaged(file is not a database (26)) = false, want true` |
| `should_name_the_newest_finished_backup_when_the_database_is_damaged` | `newestBackup = "", <nil>; want ".../20261227T080000.000Z-v2.db"` |
| `should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed` | `error = <nil>, want that the database is damaged and that backups cannot be listed` |

`should_open_a_new_database_when_an_empty_log_is_all_that_is_left`, now in M0-24, passed on the stub.

**Fixes of the review** (`40f181b`): the same command, exit 1. The tests of this part that fail:

| Test | Key line, shortened |
|---|---|
| `should_open_with_the_committed_rows_when_a_killed_process_left_a_rollback_journal`, in M0-24 | `Open: DIR/signalbox.db cannot be checked (attempt to write a readonly database (776)); signalbox has not changed it` |
| `should_name_the_journal_when_the_database_is_damaged_after_an_undone_write` | the same, `want a DamagedError` |
| `should_name_the_backup_when_a_log_has_lost_its_database` | the reason ends with `but signalbox.db-wal has content`, `want ... one line with "or move that log away before a backup takes its place"` |
| `should_name_the_database_when_a_dsn_for_the_check_is_built` | `undo: parse ":memory:": missing protocol scheme` |
| `should_create_no_file_when_the_check_finds_none` | `:memory:: no error, want one` |

`should_not_call_the_database_damaged_when_it_cannot_be_checked` used a journal as its cause. It has another one now, a path
that is too long for SQLite, and passed at once.

## Green run

The same command, exit 0, nothing skipped: `3b6c00a` for the first version, `0566ce6` for the fixes. On the way:

- The reason was `*** in database main ***`, a heading that `quick_check` puts before some answers. The code leaves it out.
- When `backups/` could not be listed, the error was no `*DamagedError`, although the comment of `Open` promises one.
  `should_not_say_that_there_is_no_backup_when_the_backups_cannot_be_listed` failed with `want a DamagedError`, and passes
  since `9619dc1`.
- `2b5802b` and `9619dc1` dropped the read of `user_version`, because nothing uses the number yet. That was a mistake: the
  card asks for the read. `feaf0d9` and `cf17e3c` put it back.

## Review

The table of all nine findings is in `tasks/M0-24/todo.md`. Finding R-2 is about this part.

| Id | Severity | Finding | Action and evidence |
|---|---|---|---|
| R-2 | IMPORTANT | A kill during the first start after a restore leaves a journal. Every later start fails with code 776, and a second restore beside that journal is damaged. | Reproduced on `ddef318`: of 341 kills, the 235th to the 239th locked out every later start. Now 0 of 345. |

One mechanism deals with every journal: a connection that may write reads `user_version` once. So the separate connection that
changed a new file to WAL mode without a journal is gone. The reviewer had found 0 of 185 first starts stuck without it. The
first two rows of the next table are the same question at every file system call.

## Checked by hand

Small programs outside the repository, on disposable directories, with the code of `d4cb787`.

**Kills.** A tracer kills a start at its first, second, third file system call and so on, until a start ends by itself. The
next two starts must work, and every promised row must be there.

| Start | Kills | Later starts that failed |
|---|---|---|
| In a new directory | 316 | 0 |
| In a new directory, umask 000, and umask 077 | 316 and 316 | 0 |
| With a closed database | 339 | 0 |
| With a database and a log of a killed process | 333 | 0 |
| With a backup in the place of the database | 345 | 0 |
| With the journal of a kill during the change to WAL mode | 385 | 0 |

2350 kills together. 60 more rounds with kills at random moments of a program that writes: 181,359 promised rows, none lost.
60 rounds with two such programs and without the lock of `datadir.Open`: 157,213 promised rows, none lost.

**A journal of the right file beside a log with commits**, which no kill left in these runs: put together by hand, the
database opens and has the rows of the log.

**A second restore**, with the commands of section 8.3 of the area spec but for the lines that need another program. A kill
at the 243rd call has left the database in WAL mode with a journal, and a newer backup of 667,648 bytes is restored:

| Commands | Files moved away | Next start |
|---|---|---|
| As they were | `signalbox.db` | Refused: `invalid page number 163, after SQLite had read signalbox.db-journal`. The file has 20,480 bytes. |
| As they are now, with `signalbox.db-journal` | `signalbox.db`, `signalbox.db-journal` | Works, 3051 of 3051 rows |

The backup itself was good both times.

**A damaged `-wal`** (on `3b6c00a`). Six bytes of its first frame overwritten: `Open` works and finds 300 of 301 rows. The
committed row is lost, and nothing says so. `spec.md` has it under "Edge cases".

## Rules broken on purpose

On the whole, 152 rules in a copy, one at a time. A test fails for 142, and 6 of the other 10 are in the table of M0-24. The
other four are about this part:

| Rule | Why no test |
|---|---|
| `user_version` is read before `quick_check` | The number is not judged before M0-25, and `quick_check` refuses a damaged header too. |
| An extended code of SQLite is reduced to its primary code before it counts as damage | No damage that the tests make gives an extended code. |
| The check stops when the undo of a journal fails | The read-only connection then fails for the same reason. |
| The error of closing a connection of the check is returned | It does not fail on a local disk. That the connections close has a test. |

## Deviations

- Size, by the split.
- Two details beyond the area spec; `spec.md` has them with their reasons.
- The card of M0-24 counts these tests as its own. They have the names of the card.

## For later tasks

- M0-25: the comparison of `user_version` goes into `findDamage` in `damage.go`, where `ask` reads the number and drops it.
  **Add a test that the version is read before `quick_check`**: today none notices when the read is missing. `newestBackup`
  knows the form of the names. If M0-25 writes them, one constant should hold the form.
- M2-63: a damaged `-wal` loses commits without a message. That task can decide whether to look for it.
- Whoever changes the steps of a restore: a journal or a log of another file damages the restored one, and the daemon
  cannot tell.

## Last verified state

2026-12-27: the fixer ran the checks under "On this branch" with the files of `453cd4b`, the last commit that changes code. An
independent verification of the three parts follows.

## Open decisions

They are in `tasks/M0-24/todo.md` and hold for this part too. The recovery plan (section 8 of the area spec) is not confirmed
by a person. Until it is, nobody proposes a merge of store code into `main`. What happens with a damaged database is an open
question to the owner. The default holds: refuse, and change nothing.

## Next action

Verification, then the merge into `develop` after M0-52 and M0-24. M0-25 builds on it.
