# M0-53 · Refuse a damaged database

Risk: high. The spec is [`spec.md`](spec.md). The orchestrating session split this task off M0-24 on 2026-12-27, under the
plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card.

Branch: `feat/store-content-check`, stacked on `feat/store-open` at `4f24faf`, in a linked worktree. `git status` was clean
before the first edit.

## Plan

- [x] Spec first, in a commit of its own
- [x] Bring the code and its tests back with `git revert` of `d8def45`
- [x] Green run and project checks
- [x] Verification together with M0-52 and M0-24: 8 findings, the second table under "Review"
- [x] Fixes of the verification: specs, red tests, code, notes
- [ ] Another look at these fixes
- [ ] Merge into `develop` directly after M0-24, with one push, so that no pushed state lacks this part

## Size

By `wc -l`: `damage.go` has 192 lines, and `store.go` one line more than before. That is 193 lines of production Go.
`damage_integration_test.go` (360) and `damage_test.go` (14) are 374 lines of tests.

## On this branch

After the revert, on linux/amd64, 2026-12-27:

- `git diff d4cb787 -- internal go.mod go.sum cmd tools` prints nothing. `d4cb787` is the last commit of `feat/store-open`
  with the whole.
- The 27 commands of the table under "Checks" in [`tasks/M0-24/todo.md`](../M0-24/todo.md#checks) exit 0, `make ci` and
  `make test-nocgo` among them.

The code was written, reviewed and fixed on `feat/store-open` before the split, so the runs below are of the whole, but for
those that name a later commit.

After the fixes of the verification, at `60bffc3`, the last commit that changes code or tests, the same commands exit 0 again.
The tests cover 96.8 % of the statements of `internal/store`. `HOME` was an empty directory, and it was empty afterwards.

**Trial merges**, in a scratch clone, onto `develop` at `ce3aa26`. No conflict, and `make ci` and `make test-nocgo` exit 0 after
the last:

| Merge | Production Go |
|---|---|
| `refactor/private-files` at `acf7799` | 119 lines added, 52 removed |
| `feat/store-open` at `4f24faf` | 400 added |
| `feat/store-content-check` at `60bffc3` | 198 added, 5 removed |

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

**Fixes of the verification** (`05bd4b2`): the same command, exit 1. All tests that fail:

| Test | Key line, shortened |
|---|---|
| `should_say_what_has_changed_when_there_was_a_journal`, all 6 cases | `...; signalbox has not changed it. ..., but signalbox.db-wal was ... 4152 bytes ... and is ... 0 bytes`, and the same for `signalbox.db` and `signalbox.db-journal` |
| `should_return_a_damaged_error_when_sqlite_fails_after_an_undone_write`, both cases | `file is not a database (26), ...; signalbox has not changed it`, want `SQLite first tried to undo an unfinished write in it` |
| `should_not_say_that_nothing_has_changed_when_the_check_fails_after_a_journal` | `cannot be checked (context canceled); signalbox has not changed it` |
| `should_refuse_and_keep_the_journal_when_the_database_beside_it_is_missing` | `error = <nil>, want a DamagedError`, `the disk has changed.` and `SELECT count(*) FROM rows = "304", want "300"` |

The type of the error in the second test was right before. The test is there because no other one noticed a broken rule
(V-7).

`should_open_a_new_database_when_an_empty_journal_is_all_that_is_left` (`60bffc3`) passed at once: the code was right, and
a rule broken on purpose had shown that no test held it.

## Green run

The same command, exit 0, nothing skipped: `3b6c00a` for the first version, `0566ce6` for the fixes of the review, `e2f977e`
for those of the verification. On the way:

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
first two rows of the table of kills under "Checked by hand" are the same question at every file system call.

An independent verification of M0-52, M0-24 and M0-53 found eight more. The fixes are on this branch. The other two keep their
last commits.

| Id | Severity | Finding | Action and evidence |
|---|---|---|---|
| V-1 | IMPORTANT | The refusal says "signalbox has not changed it" also after SQLite has written a journal into the database or emptied its log. | Fixed in `e2f977e`. A test compares the bytes of the three files with the message for 6 cases. The specs and question 2 of section 8.5 say it too. |
| V-2 | IMPORTANT | The way of section 8.3 without `sqlite3` prints nothing for step 4, and moves the files also for a cut backup or one of another version. | Fixed in `d1d6503`: a complete second block. 138 runs of both blocks, 0 with another result than the text says. |
| V-3 | IMPORTANT | Sections 8.1 and 8.2 leave out losses without a message. | Fixed in `d1d6503` and `a8df5b4`: three new rows in 8.1, three in 8.2, each from a run. |
| V-4 | IMPORTANT | `spec.md`: the check "then finds the damage" of a journal of another file. Not always. | Fixed in `d1d6503` and `a8df5b4`. It says "in some cases and not in all", because the runs do not show "most". See "Deviations". |
| V-5 | NIT | Section 8.3 does not say to look for a moved database first, nor where the names of the backups are, nor "nothing was moved" for a cut or damaged backup. | Fixed in `d1d6503`, steps 2 and 3 and `\|\| V=""` in the first block. |
| V-6 | NIT | A journal with content beside a missing database is deleted without a word. If the database was only moved, that made it damaged. | Fixed in `e2f977e`. Refused, and with the database back 300 of 300 rows. Beside a database of 0 bytes nothing changes: kills of a first start left that 4,357 times and a journal without a database never. |
| V-7 | NIT | No test notices when damage after an undone write has another type than `*DamagedError`. | Fixed in `05bd4b2`. The broken rule now fails 1 test. |
| V-8 | NIT | `private.go` of M0-52 names a section that says the rule only after the merge of M0-24, and its size is not under "Deviations". | Nothing to do: the three parts go to `develop` with one push. |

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

The backup itself was good both times. Since `e2f977e` the message has no such end; it says what SQLite can have changed.

**A damaged `-wal`** (on `3b6c00a`). Six bytes of its first frame overwritten: `Open` works and finds 300 of 301 rows. The
committed row is lost, and nothing says so. `spec.md` has it under "Edge cases".

### For the fixes of the verification

With the code of `e2f977e`, which has the same production code as the last commit.

**Kills again**, for every start, because the check runs in each. Also with a write that is cut in the middle ("torn").

| Runs | Kills | Later starts that failed | Promised rows that were lost |
|---|---|---|---|
| At each file system call: in a new directory, with an empty file, a closed database, a log of a crash, a backup in the place of the database, and with each of the 38 journals that such a kill left; umask 022, and 077 and 000 for one start each | 22,162 | 0 | 0 |
| The same with a torn write, umask 022, 40 journals | 22,380 | 0 | 0 |
| 1500 chains of several kills, one after the other | 5,157 | 0 | 0 |
| At random moments of a program that writes, 60 s, with and without restores in between | 7,045 | 0 | 0 |
| A start that refuses, because only the log or only the journal of a moved database is there | 404 | None works, as it must be. No file has changed, and with the database back every row is there. | 0 |

With umask 0277 a later start failed in all 443 runs: the daemon cannot open its own `signalbox.lock` again, or its directory
has another mode than 0700. No row was lost. That is a finding about M0-23 and not about this part, and the table leaves it
out.

What the kills at each call left behind, 23,102 runs: a database of 0 bytes with a journal that has content 4,357 times, and a
journal without a database never.

**A log or a journal of another file** beside a restored or a closed database. Each count is a number of starts:

| Beside the database | Refused as damaged | Works with every row | Works with other rows or none, no message |
|---|---|---|---|
| The `-wal` of another database | 0 | 0 | 40 |
| The journal of a kill during the first start after a restore | 72 | 136 | 0 |
| The journal of a kill during the first start in a new directory | 0 | 70 | 50 |
| The journal of another program that was killed in a large write | 4 | 0 | 36 |

This run was made just before `e2f977e`, which then got other comments and no other code. How many journals the kills leave
differs from run to run. A repeat with `e2f977e` gave 80 refused and 120 with every row in the second line, and the same in the
other three. A run with the old code gave 96 and 104 there. No run had a database in that line that worked with other rows.

**A damaged or missing `-wal`** after a kill, 300 rows in it: with a damaged header, a damaged first frame, 0 bytes, or no file,
0 rows are left. With one damaged frame between the 5th and the 54th of 61, 20 to 260. Cut to half, 140. No start gave a
message. When the kill came while SQLite moved the log into the database and the log was gone then: 263 starts with 0 of 300
rows, 5 with all, 40 refused as damaged.

**The commands of section 8.3**, taken from the text of the area spec: 23 cases, two blocks, and three shells (`bash`, `bash` as
`sh`, the `ash` of BusyBox 1.36.1), with a space in the path. That is 138 runs, and none did anything else than the text says.
Among the cases: a cut, an empty and a missing backup, one of another version, one with a damaged page, a journal of a kill, a
wrong `N`, and a second round with the older backup.

- `sqlite3` was a stand-in, a small Go program with the driver of this repository, because its row in the dependency sheet is
  not approved. In the runs of the second block no such program was in the path.
- `dash` is not on this machine, and nothing ran on macOS. The manual pages of macOS have the options of `od` and `wc` that the
  block uses.
- The size of a backup is its page size times its number of pages in 200 of 200 files made as in section 4.2, of 12,288 to
  470,577,152 bytes.

**A database that was only moved.** Its log stayed: refused, and with the file back 300 of 300 rows. A start had made a new one
in its place: with the old file put over it 60 of 300 rows, and 300 of 300 when the new one and its log were moved away first.
Step 2 of section 8.3 says that.

## Rules broken on purpose

On the whole, 152 rules in a copy, one at a time. A test fails for 142, and 6 of the other 10 are in the table of M0-24. The
other four are about this part:

| Rule | Why no test |
|---|---|
| `user_version` is read before `quick_check` | The number is not judged before M0-25, and `quick_check` refuses a damaged header too. |
| An extended code of SQLite is reduced to its primary code before it counts as damage | No damage that the tests make gives an extended code. |
| The check stops when the undo of a journal fails | The read-only connection then fails for the same reason. |
| The error of closing a connection of the check is returned | It does not fail on a local disk. That the connections close has a test. |

For the fixes of the verification 23 rules of the check, at `e2f977e`. A test failed for 22. The other one was a refusal of an
empty journal without a database. It has a test since `60bffc3`, and that one fails for the broken rule.

## Deviations

- Size, by the split.
- Two details beyond the area spec; `spec.md` has them with their reasons.
- The card of M0-24 counts these tests as its own. They have the names of the card.
- V-4: the session asked for the sentence that the damage of a foreign journal is found "in most cases, not in all". The runs
  do not show that. Of the 162 databases that a journal of another file had damaged or emptied, or whose rows it had replaced,
  76 starts were refused. For a journal of another program it was 4 of 40. So the specs say "in some cases" and give the
  counts.
- The message says "tried to undo" and "can have changed", and not what happened. For a cut journal or one of 1 byte SQLite
  undoes nothing or only a part, and the code does not compare the files.
- Two commits change documents and not one: `a8df5b4` corrects `d1d6503` after a run with the new code had shown a case that
  was missing.

## For later tasks

- M0-25: the comparison of `user_version` goes into `findDamage` in `damage.go`, where `ask` reads the number and drops it.
  **Add a test that the version is read before `quick_check`**: today none notices when the read is missing. `newestBackup`
  knows the form of the names. If M0-25 writes them, one constant should hold the form.
- M2-63: a damaged `-wal` loses commits without a message. That task can decide whether to look for it.
- Whoever changes the steps of a restore: a journal or a log of another file damages the restored one, and the daemon
  cannot tell.

## Last verified state

2026-12-27: an independent verification of the three parts found V-1 to V-8. The second fixer ran the checks under "On this
branch" with the files of `60bffc3`, the last commit that changes code or tests. Nobody else has looked at these fixes yet.

## Open decisions

- **For the owner: section 8 of the area spec, the recovery plan, has changed at 22 places** since the commit that gate M0-18
  names (`0800fa5`). The list below has all of them, those of M0-24 included, and takes the place of the one in
  `tasks/M0-24/todo.md`. No person has confirmed the plan, neither the old text nor the new one (section 8.5). Until one does,
  nobody proposes a merge of store code into `main`.
- What happens with a damaged database is an open question to the owner. The default holds: refuse, and change nothing but what
  SQLite does with a journal.
- The program `sqlite3` is an open row of the dependency sheet. Until the owner answers, only the second block of section 8.3
  can be used in a task.
- The other decisions in `tasks/M0-24/todo.md` hold for this part too.

### Every change of section 8 since `0800fa5`

Word by word. A program has put these texts into the old section and got the present one, byte for byte.

1. Section 8.1, the row about a deleted or moved database. M0-24 had changed its second column, without the journal.

    Before:

    ```text
    | Somebody deletes or moves `signalbox.db` | Every table. The daemon takes a missing file for a first start and makes an empty database without a message. | What the newest backup holds |
    ```

    Now:

    ```text
    | Somebody deletes or moves `signalbox.db` | Every table. If `signalbox.db-wal` or `signalbox.db-journal` stayed and has content, the daemon refuses to start (failure 5 of section 3.4). If not, it takes the missing file for a first start and makes an empty database without a message. | What the newest backup holds. A file that was only moved has everything, together with the `-wal` and the `-journal` that belong to it (step 2 of section 8.3). |
    ```

2. Section 8.1, a new row.

    Before: nothing. It is new, after the line that begins with ``| Somebody deletes or moves `signalbox.db` |``.

    Now:

    ```text
    | `signalbox.db` has 0 bytes, for example after a copy that failed | Every table. If `signalbox.db-wal` has content, the daemon refuses to start. If not, it takes the file for a new database and starts without a message. | What the newest backup holds |
    ```

3. Section 8.1, a new row.

    Before: nothing. It is new, after the line that begins with ``| `signalbox.db` has 0 bytes, for example af``.

    Now:

    ```text
    | `signalbox.db-wal` is damaged, cut or deleted after a crash | The commits from the damaged place on. That can be every commit since SQLite last moved the log into the database. As a rule the daemon starts without a message. | The commits before that place. If the crash came while SQLite moved the log, the database can be damaged too, and only what the newest backup holds is safe. |
    ```

4. Section 8.1, a new row.

    Before: nothing. It is new, after the line that begins with ``| `signalbox.db-wal` is damaged, cut or dele``.

    Now:

    ```text
    | A `-wal` or a `-journal` of another file is beside `signalbox.db`, for example because somebody copied a backup over it by hand | Every table. SQLite writes what the other file holds into the database or empties it, and the daemon can start without a message (section 8.2). | What the backups hold. The steps of section 8.3 prevent this. |
    ```

5. Section 8.2, a new row.

    Before: nothing. It is new, after the line that begins with ``| `user_version` at every start | A database``.

    Now:

    ```text
    | The look for a `-wal` with content beside a missing or empty `signalbox.db`, and for a `-journal` with content beside a missing one, at every start | A database that was deleted, moved or emptied after a crash | A missing or empty `signalbox.db` without such a file. It counts as a first start. |
    ```

6. Section 8.2, the row about a new backup, last column.

    Before:

    ```text
    | The check of a new backup (section 4.2) | A copy that is empty, cut short or of another version | Damage to the file later. The restore steps check it again. |
    ```

    Now:

    ```text
    | The check of a new backup (section 4.2) | A copy that is empty, cut short or of another version | Damage to the file later. The restore steps check it again, without `sqlite3` only its header and its size. |
    ```

7. Section 8.2, a new row.

    Before: nothing. It is new, after the line that begins with ``| An error of a query while the daemon runs``.

    Now:

    ```text
    | No check of `signalbox.db-wal` | - | A damaged, cut or deleted log. SQLite reads it up to the first damaged place and ignores the rest without a word. Run for M0-53: of 300 rows in the log, 0 to 260 were left. |
    ```

8. Section 8.2, a new row.

    Before: nothing. It is new, after the line that begins with ``| No check of `signalbox.db-wal` | - | A dam``.

    Now:

    ```text
    | `quick_check`, after SQLite has used a `-wal` or a `-journal` of another file | A part of the damage. Run for M0-53: all 72 databases that the journal of a first start after a restore had damaged | In the same run all 40 logs, 36 of 40 journals that another program had left in a large write, and all 50 databases that the journal of a first start in a new directory had emptied. The daemon then starts with other rows than before, or with none, and no message. |
    ```

9. Section 8.2, the sentence after the table.

    Before:

    ```text
    Each of the first four ends the start with one message and exit status 1; section 3.4 has the words.
    ```

    Now:

    ```text
    Each of the first five ends the start with one message and exit status 1; section 3.4 has the words.
    ```

10. Section 8.3, step 2.

    Before:

    ```text
    2. **Choose the backup.** The message of the daemon names the newest one. `N` in `-v<N>.db` is the version it has;
       `signalbox backup` prints it for a file with another name. A name that ends in `.partial` is not a backup.
    ```

    Now:

    ```text
    2. **If `signalbox.db` is missing, look for it first.** If it was only moved, put it back beside its `-wal` and
       `-journal`. Nothing is lost then, and no restore is needed. If a start has made a new `signalbox.db` since, first
       move that one away, together with its `-wal`, `-shm` and `-journal`.
       **Else choose the backup.** The message of the daemon names the newest one. Without a message look into `backups/` in
       the data directory: the last name is the newest. `N` in `-v<N>.db` is the version it has; `signalbox backup` prints
       it for a file with another name. A name that ends in `.partial` is not a backup.
    ```

11. Section 8.3, step 3 and the heading of the first block.

    Before:

    ```text
    3. **Run these commands.** Set the two paths and `N` first. They copy the backup beside the database, check the copy,
       move the present files away and put the copy in their place. If the backup is missing, damaged, empty or of another
       version than `N`, they stop with a message before anything is moved.

    ```

    Now:

    ```text
    3. **Run one of the two blocks**, the first one if you have `sqlite3` 3.38 or newer. Set the two paths and `N` first. If
       your shell is not `sh` or `bash`, type `sh` before. The commands copy the backup beside the database, check the copy,
       move the present files away and put the copy in their place. If the backup is missing, empty, cut or of another
       version than `N`, they stop with a message before anything is moved. For a damaged page only the first block does so.

    With `sqlite3`:

    ```

12. Section 8.3, the first block, the check of the copy.

    Before:

    ```text
      V="$(sqlite3 "$D/restored.db" 'PRAGMA user_version; PRAGMA quick_check;')"
    ```

    Now:

    ```text
      V="$(sqlite3 "$D/restored.db" 'PRAGMA user_version; PRAGMA quick_check;')" || V=""
    ```

13. Section 8.3, the first block, the files that move. Of M0-24.

    Before:

    ```text
      for f in signalbox.db signalbox.db-wal signalbox.db-shm; do
    ```

    Now:

    ```text
      for f in signalbox.db signalbox.db-wal signalbox.db-shm signalbox.db-journal; do
    ```

14. Section 8.3, a new block after the first one.

    Before: nothing. It is new, after the blank line after the first block.

    Now:

    ````text
    Without `sqlite3`:

    ```sh
    D="$HOME/.signalbox"
    B="$D/backups/20261226T204100.250Z-v2.db"
    N=2
    (
      set -eu
      umask 077
      K="$D/damaged-$(date -u +%Y%m%dT%H%M%SZ)"
      F="$D/restored.db"
      bytes() { od -An -v -tu1 -j"$1" -N"$2" "$F"; }
      number() { s=0; for x in $(bytes "$1" "$2"); do s=$((s * 256 + x)); done; echo "$s"; }
      cp "$B" "$F"
      if [ "$N" -ge 1 ] && [ "$(number 60 4)" = "$N" ] &&
        [ "$(echo $(bytes 0 16))" = "83 81 76 105 116 101 32 102 111 114 109 97 116 32 51 0" ] &&
        [ $(($(number 16 2) * $(number 28 4))) -eq $(($(wc -c < "$F"))) ]; then
        mkdir "$K"
      else
        echo "not a whole backup of version $N, nothing was moved: $B" >&2; exit 1
      fi
      for f in signalbox.db signalbox.db-wal signalbox.db-shm signalbox.db-journal; do
        if [ -e "$D/$f" ]; then mv "$D/$f" "$K/"; fi
      done
      mv "$F" "$D/signalbox.db"
      F="$D/signalbox.db"
      number 60 4
      echo "size ok"
    )
    ```

    ````

15. Section 8.3, step 4.

    Before:

    ```text
    4. **Read the output.** It must be two lines: the number `N` of the backup, then `ok`. A further line names a broken
       foreign key. With any other output do not start the daemon: beside a missing `signalbox.db` it would make an empty
       one. Keep all files and try the next older backup. If there is no new `damaged-` directory, nothing was moved, and
       a `restored.db` that stayed behind can be deleted.
    ```

    Now:

    ```text
    4. **Read the output.** It must be two lines: the number `N` of the backup, then `ok`, or `size ok` from the second
       block. A further line names a broken foreign key. With any other output do not start the daemon: beside a missing
       `signalbox.db` it would make an empty one. Keep all files and try the next older backup. If there is no new
       `damaged-` directory, nothing was moved, and a `restored.db` that stayed behind can be deleted.
    ```

16. Section 8.3, step 5.

    Before:

    ```text
    5. **Start the daemon** with the binary from above. If a migration is pending it writes a new backup first.
    ```

    Now:

    ```text
    5. **Start the daemon** with the binary from above. If a migration is pending it writes a new backup first. If it
       refuses the restored file as damaged, go back to step 2 with the next older backup. Its message names the refused one
       again.
    ```

17. Section 8.3, step 7.

    Before:

    ```text
    7. **Keep the `damaged-` directory** until nothing is missing. No command removes it.
    ```

    Now:

    ```text
    7. **Keep the `damaged-` directory** until nothing is missing. No command removes it. After a second round there are
       two: the older one has the files from before the restore, the newer one the backup that the daemon refused.
    ```

18. Section 8.3, the note about the files. Of M0-24.

    Before:

    ```text
    - All three files move together. If the old `-wal` stayed beside the restored file, SQLite would find a log that
      belongs to another database.
    ```

    Now:

    ```text
    - All four files move together, each if it exists. If the old `-wal` or `-journal` stayed beside the restored file, SQLite
      would write what it holds into that file, without a message. Run for M0-24: the log of another database left 1 of 301
      rows, and an old journal cut a restored file from 671744 to 20480 bytes. The backup itself stays good.
    ```

19. Section 8.3, the note about `sqlite3`.

    Before:

    ```text
    - `sqlite3` has to be 3.38 or newer: the tables are `STRICT` and use JSON functions. Without it, first run
      `od -An -tu1 -j60 -N4 "$B"`: it must print the version as four bytes, for example `0 0 0 2`, and it fails on an
      empty file. Then leave out the lines from `V=` to `fi` and the last command. The daemon runs `quick_check` itself at
      the start.
    ```

    Now:

    ```text
    - `sqlite3` has to be 3.38 or newer: the tables are `STRICT` and use JSON functions. The second block reads the header
      of the copy with `od`: the text at its start, the version at byte 60, and the page size at byte 16 times the number of
      pages at byte 28, which must be the size of the file. Run for M0-53: that holds for 200 of 200 backups made as in
      section 4.2, of 12 KB to 470 MB.
    ```

20. Section 8.3, a new note.

    Before: nothing. It is new, after the line that begins with ``section 4.2, of 12 KB to 470 MB.``.

    Now:

    ```text
    - Both blocks ran on Linux in `bash`, also as `sh`, and in the `ash` of BusyBox, the first one with a stand-in for
      `sqlite3`. They have not run in `dash` or on macOS. The manual pages of macOS have the same options of `od` and `wc`.
    ```

21. Section 8.3, the note about the task that tries the restore.

    Before:

    ```text
    - No task installs `sqlite3`. It has a row in section 10.2 of the [dependency sheet](../deps-baseline/spec.md). A task
      that tries this restore runs the commands above once the owner has approved that row. Until then it uses the way
      without the program and says so in its notes.
    ```

    Now:

    ```text
    - No task installs `sqlite3`. It has a row in section 10.2 of the [dependency sheet](../deps-baseline/spec.md). A task
      that tries this restore runs the first block once the owner has approved that row. Until then it uses the second one
      and says so in its notes.
    ```

22. Section 8.5, question 2.

    Before:

    ```text
    | Is it right that the daemon refuses a damaged database and changes nothing (section 3.4)? | Open |
    ```

    Now:

    ```text
    | Is it right that the daemon refuses a damaged database and changes nothing in it, except that SQLite first undoes an unfinished write if a `signalbox.db-journal` is there (section 3.4)? | Open |
    ```

## Next action

A look at the fixes of the verification, then the merge into `develop` after M0-52 and M0-24. M0-25 builds on it.
