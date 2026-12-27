# M0-13 · Draft the store and data-directory area spec

Task notes and hand-off record. The deliverables are `tasks/store-schema-v1/spec.md`,
`docs/adr/0002-sqlite-driver-and-cgo-off-builds.md`, `docs/adr/0008-migration-policy.md` and
`docs/adr/0009-data-directory-and-process-model.md`.

## Risk

Routine. Reason: documentation only. No code, schema file, dependency, CI file or settings file changes. The design
itself is about data that can be lost, so it binds nobody before gate M0-18: the tasks that write schema and
data-directory code are high-risk and start after that gate, and a person confirms the recovery plan there.

## Branch and git status recorded before editing

- Worktree: `.claude/worktrees/M0-13` (a linked worktree of the repository).
- Branch: `docs/spec-store-schema`, created from `develop`.
- `git status --short --branch` printed `## docs/spec-store-schema` and nothing else (clean).
- `git log --oneline -1` printed `7bdd08f Merge branch 'docs/spec-wire-entities' into develop`.

## Goal

One approved design for everything Signalbox keeps on disk, before any schema code exists: the tables, the store API,
the migration and backup policy, the data directory and the way back from lost data.

## Scope

1. `tasks/store-schema-v1/spec.md`: scope, acceptance criteria, verification steps and the tasks it covers; the tables
   of migrations 0001, 0002 and 0003 with columns, keys and indexes; the store API; the two handles and their pragmas;
   the migration, backup and retention policy; the data directory and the process model; the start-up failures; the
   recovery plan.
2. The points the orchestrating session asked this task to settle: the key of a spend event, columns for the stored
   members of section 4.4 of the wire contract only, and whether `failMode` gets a column.
3. ADR-0002 (driver, libc pin, minimum Go, cgo-off builds), ADR-0008 (migration policy) and ADR-0009 (data directory and
   process model), each `Proposed` until gate M0-18.

## Out of scope

- Wire field tables (M0-10), routes (M0-11), identity rules (M0-12), redaction and the session secret file (M0-14).
- `tasks/wire-contract-v1/spec.md` is not edited. What the store needs and the contract lacks is a follow-up for M1-01.
- Any SQL file or Go code (M0-23 to M0-25, M0-31, M1-06, M1-07) and the measurements of ADR-0002 (M0-26).
- Building retention, backup and purge (M2-62); crash tests (M2-63).
- `docs/adr/README.md` and its index, `tasks/v1-plan/`, `AGENTS.md` and `.claude/`.

## Plan

- [x] Read the working brief, the contract, the area specs in force and the cards of the tasks that use the store.
- [x] Write this file.
- [x] Write the check script and record its red run.
- [x] Run the SQLite experiments that the design rests on.
- [x] Write the spec.
- [x] Write the three records.
- [x] Record the green run, run the project checks, commit.

## Acceptance criteria

1. The spec opens with scope, acceptance criteria, verification steps and the tasks it covers.
2. Every table of the three migrations is defined with columns, keys and indexes, and lists its repo-scope column or
   says why it is global.
3. Every stored member of the wire contract has a column, and every other member of the read model has a stated reason
   for having none.
4. No table stores a value that the read model computes.
5. The SQL in the spec loads into SQLite 3.54.1, and each guard in it (keys, triggers, checks) was seen to refuse what
   it must refuse.
6. The start-up failure table covers the five cases with the message, exit status 1 and "nothing is modified".
7. The recovery plan names the affected records, the detection, the exact restore steps and every irreversible step, is
   marked "not confirmed", and its steps were run on a disposable database.
8. The names that later tasks take from here are fixed: database, lock, runtime, log and backup files, the members of
   the runtime file and the address variable.
9. Every default set here stands in one table for the owner.
10. The three records follow `docs/adr/README.md`, and its four checks print nothing.
11. The four commands under "Verify" of the plan card pass.

## Assumptions

- The plan defaults of D-03, D-05, D-06, D-08, D-09, D-11 to D-15 hold; gate M0-18 answers those that concern this spec.
- The `sqlite3` program on this machine reports 3.54.1, the version the pinned driver embeds. What was run with it is a
  fact about SQLite 3.54.1, not about the Go driver. Facts about the driver come from the plan's review, from the runs
  below or from the driver's documentation; the spec says which.

## Red run

2026-12-26, 21:00 PST, before any deliverable existed. The check script is in the session's scratch directory and is not
part of the branch. Command, from the worktree root: `python3 -I <scratch>/check.py`.

- Result: `0 of 19 checks pass`, exit 1.
- Key line: `FileNotFoundError: [Errno 2] No such file or directory: 'tasks/store-schema-v1/spec.md'`.
- Failing checks: all of `opening-sections`, `sql-loads-in-sqlite-3.54.1`, `tables-by-migration`,
  `every-table-has-a-key-and-a-scope`, `stored-members-have-a-column`, `no-derived-value-is-stored`,
  `guards-refuse-and-accept`, `purge-order-removes-one-repo-only`, `restore-steps-run`, `start-up-failures`,
  `recovery-plan`, `card-verify-commands`, `findings-and-decisions-have-a-section`, `defaults-in-one-table`,
  `cited-ids-exist`, `cited-tests-exist`, `section-references-resolve`, `links-text-and-examples`, `records`.

A missing file is a weak red. So nine changes were made to a copy of the finished documents, one at a time, and the
script run on each. Each was reported by the check that should find it:

| Change | Reported by |
|---|---|
| The column `health_flags` removed | `stored-members-have-a-column` |
| The replace trigger of `audit_log` never fires | `guards-refuse-and-accept` |
| The cost comparison of the spend trigger removed | `guards-refuse-and-accept` |
| A column `health_state` added to `tasks` | `no-derived-value-is-stored` |
| The scope row of `merges` removed | `every-table-has-a-key-and-a-scope` |
| One table left out of the purge | `purge-order-removes-one-repo-only` |
| The restore leaves the old `-wal` in place | `restore-steps-run` |
| One derived member not listed as not stored | `stored-members-have-a-column` |
| A task id that does not exist | `cited-ids-exist` |

The script was changed between the red and the green run, each time to correct or to tighten it: members of section
6.2 count as covered, trigger bodies are skipped when statements are listed, line breaks are ignored in the search for
phrases, and the restore check also runs the steps with a missing and with a damaged backup.

## Green run

2026-12-26, 21:11 PST, on the finished documents, with the same command: `python3 -I <scratch>/check.py`.

- Result: `19 of 19 checks pass`, exit 0.
- An earlier run on the first full draft gave `12 of 19 checks pass`. It found three tables without an index that
  starts with `repo_id`, which the spec now has. The other failures were missing records and errors of the script.

What the checks do that a reader cannot see: the SQL is taken out of the spec and loaded with `sqlite3` 3.54.1; 30
statements have to be refused and 10 accepted; the purge block runs on two repositories between which a session has
moved; the restore block runs, as written, on a database that a killed process left with a write-ahead log, and every
row is compared.

## Facts run for this task

A scratch program on `modernc.org/sqlite` v1.64.0 with `modernc.org/libc` v1.80.1, cgo off, Go 1.27.5, linux/amd64,
umask 022, and the SQL of the spec. Both modules were in the module cache of this machine already; the build ran with
`GOPROXY=off`, so nothing was downloaded. The files were in memory (tmpfs), so no time of a disk was measured.

| Fact | Result |
|---|---|
| Version of SQLite in the driver | 3.54.1 |
| The three migrations through the driver, each in one transaction with its `user_version` | Version 3, `quick_check` ok |
| A directory named `a ?#%41'b`, data source name built with `net/url` | The right file opens |
| Modes after a 0600 `signalbox.db` was created first | `-wal` and `-shm` are 0600 |
| `query_only` on the reader | A write fails: "attempt to write a readonly database" |
| `VACUUM INTO ?` on an empty 0600 file | Stays 0600, keeps `user_version` 3, journal mode `delete`; a second run fails: "output file already exists" |
| Read-only open of a copy with a left `-wal`, `quick_check`, close | Rows of the log are visible; both files byte-identical |
| The same with a read-write open | The main file changed |
| Three damaged leaf pages; a damaged header; a file of 0 bytes | `quick_check` reports the pages; "file is not a database"; ok. Files byte-identical |
| `INSERT OR REPLACE` on `audit_log`, `recursive_triggers` on and off (`sqlite3`) | Refused both times; through the driver the error has code 1811 |
| A path that is not valid UTF-8 | Comes back unchanged |
| `secure_delete` 0 and 1, 50 deleted rows, after a checkpoint | 50 copies of the text in the file; 0 copies |
| `PRAGMA wal_checkpoint` on the scratch file (`sqlite3`) | `0\|3\|3` |
| `_pragma` with two statements after `StrictPragmas(true)` | `sqlite.ErrMultiStatementPragma` |
| 200,000 spend rows through the trigger | 36 microseconds a row; 310 bytes a row with ids of full length (100,000 rows, `sqlite3`) |
| `quick_check` of 39 MB | 0.18 s |

Read in the documentation of the driver and not run: closing any descriptor of the database file drops SQLite's POSIX
locks (`OFDLocking`), and `Fdatasync`.

## Project checks

Run on 2026-12-26 with the documents in place. This task changes no Go file.

| Command | Result |
|---|---|
| `gofmt -l cmd internal tools` | Prints nothing |
| `go vet ./...` and `go build ./...` | Pass |
| `go test -race -count=1 ./...` | Pass |
| `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` | Pass |
| `make fmt-check vet test-nocgo test-integration` | Exit 0 |
| The four commands under "Verify" of the plan card | Three print what they should or nothing; the fourth finds `conflictingTaskIds` on one line, in section 6.2 "Not stored" |
| The checks of `docs/adr/README.md` | Print nothing |

## Deviations

1. The spec has 1,733 lines, not 600. About 560 are SQL. The card asks for every
   column, key and index, and for restore steps that a person can follow.
2. Migration 0003 has two tables that the card does not name: `hold_acks` (the place for the acknowledgement of a
   standing hold) and `control_state` (the control counter, which no other row keeps).
3. The WAL test uses its own file and runs first. The cards of this task and of M0-24 speak of a scratch table, and
   M0-24 puts it last. The version and `quick_check` are read on a read-only connection. Section 3.3 gives the
   reasons.
4. `tasks` has a column for the spend of the M0 skeleton, because M0-31 and M0-39 show spend before spend events exist.
5. Three references to a session have no foreign key, because a session can move to another repository.
6. Four members of the contract that count as stored have no column, because they are constant in V1:
   `RepoPolicy.dailyBudgetEnforced`, `RepoPolicy.identityPolicy`, `AgentIdentity.tokenScopeSummary` and
   `TaskCard.claimedPaths`. The card says that every stored field has a column. Section 6.2 lists them as a class of
   this document, and M1-01 is asked to name them in the contract.
7. The key of `ingest_credentials` is the client key. The card of M1-07 says task and client key, but `lifecycle.md`
   (section 3.2) gives a client key exactly one card.

## Follow-ups

Section 12 of the spec lists them by task. No finding of the review was deferred, but these tasks have to build or test
what the fixes say, and their cards do not mention it yet. The orchestrating session should carry them into the cards.

| Task | What the card lacks |
|---|---|
| M0-24 | The WAL test first and on its own file; `quick_check` read-only; the check of `backups/` |
| M0-25 | The `.partial` name, the check, the syncs and the link; tests with a killed copy and an empty file; messages 6 to 9 |
| M0-24 | Failure 5 also for a version that cannot be read; failure 10, a pragma that is read back with another value |
| M0-31 | `pair_listed` and `pr_state` on `tasks` |
| M0-35, M2-63 | Ten start-up failures, not five |
| M0-15, M1-19 | One escaped form for a path that is not valid UTF-8, also inside the JSON columns |
| M1-01 | Members for `permissionMode` and the tool outcome of an escalation; the counter also rises at a start; the four constant members of section 6.2 |
| M1-06 | The client key, the turn columns, the reported stage and the counted spend on `sessions`; the key of a runner session |
| M1-07 | The tables `hold_acks` and `control_state`; five spend increments and four triggers; the client key as the key of `ingest_credentials`. Consider an insert trigger on `control_state` that refuses an existing id, as `audit_log` has (named here only, not in section 12). |
| M1-08 | The schema scan leaves out `timeline_events.conflict_task_ids`; the cost of a card is the sum of the increments of its own spend rows |
| M1-10, M2-10, M2-15 | The audit row of a refusal whose target does not exist |
| M1-17 | What a repeated `repo add` writes, and merges of a former GitHub repository |
| M1-18, M1-23 | A card whose key changes is updated by its id; `pair_listed` and `pr_state` are written with their events |
| M1-29 | Spend of a day is a sum of increments |
| M2-01, M2-06 | One client key, one card; a session is looked up by client key and session id |
| M2-14, M2-16 | The start raises the control counter |
| M2-18 | The 60 seconds of the awaiting-input item count from `turn_changed_at` |
| M2-18 to M2-20 | Health flags are added and removed, never written as a list |
| M2-20 | The card says "the latest cumulative row"; it has to be the sum of the increments of the card |
| M2-54 | The totals to compare with are on the session; cost per merged task is the sum of the increments of the card |
| M2-46, M2-52 | Their columns exist |
| M2-62 | The text before the confirmation, the busy checkpoint, the reset of the audit values, the version that `backup` prints |

## Review

An independent reviewer read commit `ba8236d` and reported 14 findings: 1 BLOCKING, 11 IMPORTANT, 2 NIT. All 14 were
reproduced or found in the files, and all are fixed. None was declined or deferred.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1 Interrupted backup | BLOCKING | Fixed: 4.2, 3.3, 3.4, 8.1 to 8.3, ADR-0008 | Before: a copy killed after 2 ms, an empty file and a copy of version 1 each replaced the database, exit 0. Now each is refused and nothing is moved. |
| R-2 Refusal for an unknown target | IMPORTANT | Fixed: 5.1, 5.4, 5.5, 7.2, 7.3 | Four such refusals are stored; seven wrong rows are refused, among them a done action without a repository. |
| R-3 `CHECK` can be changed | IMPORTANT | Fixed: 4.1, 5.2, 9.2, ADR-0008 | `DROP CONSTRAINT` and `ADD CONSTRAINT` run through the driver. A check without a name cannot be dropped, so the 16 checks on an enum value have names now, and each was dropped once. |
| R-4 What cannot be rebuilt | IMPORTANT | Fixed: 8.1 | A table with every one of the 18 tables, compared with the schema. |
| R-5 Counter after a restore | IMPORTANT | Fixed: 5.5, 3.3, 8.3, 8.4 | Every start raises the counter to the clock. Tried with a restored row, with a version 2 backup and with a clock set back. |
| R-6 Text that a purge leaves | IMPORTANT | Fixed: 4.4, 8.4 | Busy checkpoint run through the driver: 5 s, busy 1, text left; none left after a clean close. |
| R-7 Audit values after a purge | IMPORTANT | Fixed: 4.4 | All five read `not_checked` afterwards; the other repository keeps its values. |
| R-8 Values without a column | IMPORTANT | Fixed: 5.3, 5.4, 6.3 | `escalations.tool_outcome`, `tool_outcome_at`, `tasks.outside_gate_paths`. |
| R-9 Patches | IMPORTANT | Fixed: 7.4 | Health flags are added and removed. Every column of `tasks`, `repos` and `sessions` is in one patch. |
| R-10 Start-up failures | IMPORTANT | Fixed: 1.3, 2.3, 3.3, 3.4, 8.2 | Nine failures with messages; criterion 5 agrees with step 8; step 4 checks `backups/`. |
| R-11 Spend of a day | IMPORTANT | Fixed: 5.5, 4.4 | The figure of the second repository is 150,000 before and after the purge of the first. One limit is stated. |
| R-12 `RepoHealth.updatedAt` | IMPORTANT | Fixed: 6.1, 5.5 | The time of registration while no row exists. |
| R-13 Paths in JSON | NIT | Fixed: 5.4, 5.6, 12 | `encoding/json/v2` refuses such a string (Go 1.27.5). The form itself is for M0-15. |
| R-14 Schema scan of M1-08 | NIT | Fixed: 12 | Row for M1-08. |

**Red run.** 2026-12-26, 21:26 PST, on `ba8236d`, before any edit: `python3 -I <scratch>/check_fixes.py`, one check for
each finding. Result: `0 of 14 checks pass`, exit 1. Key lines: `an empty file: exit 0, output '0\nok\n', database
replaced: True` and `unknown repo: refused: ... CHECK constraint failed`.

**Green run.** 2026-12-26, 21:32 PST, on the fixed documents: `14 of 14 checks pass`, and `19 of 19 checks pass` for the
first script. Between the runs two checks of the new script were corrected (a marker that matched two SQL blocks, and
table rows counted twice) and one was made stricter. The first script was adapted to the new column, to `N` in the
restore block and to nine failures; it now also restores from an empty file.

**Mutations.** 16 changes to a copy of the fixed documents, one at a time: each is reported by the check that should
find it. The first round missed one, an unfinished copy with the name of a backup, which is why that check is stricter
now.

**Facts run for the fixes**, with the driver and versions named above, offline, on tmpfs:

| Fact | Result |
|---|---|
| `VACUUM INTO` killed at once, after 20 ms, after 100 ms | A file of 0 bytes with version 0; then 8 MB and 66 MB with a `-journal`, and every read with `mode=ro` fails |
| The steps of section 4.2, twice with the same name | The first gives a 0600 file; in the second `os.Link` fails because the name exists |
| `ALTER TABLE` with `DROP CONSTRAINT`, `ADD CONSTRAINT ... CHECK` | Work; a new check that a row breaks is refused; `DROP CHECK (...)` is a syntax error |
| `ALTER COLUMN ... SET NOT NULL` and `DROP NOT NULL` (`sqlite3`) | Work |
| `wal_checkpoint(TRUNCATE)` while `sqlite3` holds a read transaction | Busy 1 after 5 s; the deleted text is still in the main file |
| The three migrations with the new columns, 200,000 spend rows | Version 3, `quick_check` ok; 311 bytes a row with ids of full length |

The project checks were run again after the fixes, with the results of the table above.

### Verification

An independent verifier read commit `411129e` and did not pass it: 1 BLOCKING, 1 IMPORTANT, 4 NIT. M0-12 had been merged
into `develop` after that commit, so the first two could not be seen on the branch. All six were found in the files or
reproduced, and all are fixed. None was declined or deferred.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-1 Cost of a card | BLOCKING | Fixed: 1.4, 4.4, 5.1, 5.4, 5.5, 6.1, 8.1, 9.2, 12 | Before, with the example of section 4.3 of `lifecycle.md`: 6.00 USD on `feat/y` and no cost on the other two cards. Now 1.50, 3.00 and 1.50 USD, and the same split in each token class. After a purge of the former repository an increase of 0.50 USD was refused and 6.50 accepted; now it is the other way round. |
| V-2 Values without a column | IMPORTANT | Fixed: 5.3, 5.4, 6.3, 7.4, 9.2, 12 | Five columns. The two comparisons found two more errors. Two runners on one card with the same session id collided: the key is now the client key and the id. One client key could have two cards: it is now the primary key of `ingest_credentials`. |
| V-3 Constant members | NIT | Fixed: 6.2, 9.2, 12, "Deviations" | The class is named as this document's own, with its four members for M1-01. |
| V-4 Two columns without a place | NIT | Fixed: 6.3, 7.4 | A check now compares every column with sections 6.1 and 6.3. It found these two and no other. |
| V-5 Two refusals without a message | NIT | Fixed: 1.3, 3.3, 3.4, 8.2, 12 | `PRAGMA user_version` on a file with a damaged header fails with "file is not a database": failure 5. A pragma with another value: failure 10. |
| V-6 Order of these notes | NIT | Fixed | "Open decisions" stands before "Next action". |

**Red run.** 2026-12-26, 22:17 PST, on `411129e`, before any edit. The first script had the example of section 4.3 as
a new check and seeds for the new columns; a third script has one or two checks for each finding. Both read the
contract and `lifecycle.md` as they are on `develop`. Results: `15 of 21`, `11 of 14` and `0 of 8 checks pass`, each
with exit 1. Key lines: `0 queries in the spec give the cost of a card from its own spend events`,
`no column tasks.pair_listed`, `tasks.skeleton_cost_micro_usd: in 0 patches`. Three of the six failures of the first
script and one of the second have only one cause, a new column in the seeds that the old schema lacks.

**Green run.** 2026-12-26, 22:24 PST, on the fixed documents: `21 of 21`, `14 of 14` and `8 of 8 checks pass`, exit 0.
42 statements have to be refused and 14 accepted. Between the runs two things in the scripts were corrected: a marker
that matched two queries, and a section reference that a line break had hidden.

**Mutations.** 16 new changes to a copy of the fixed documents, one at a time: each is reported by the check that should
find it. Of the 16 changes of the first round, 14 still apply and are reported as before. The other two were made to a
trigger that has been replaced.

**Facts run for the fixes**, with the driver and versions named above, offline, on tmpfs:

| Fact | Result |
|---|---|
| The three migrations with the new columns and the four spend triggers | Version 3, `quick_check` ok |
| 200,000 spend rows through the triggers, ids of full length | 40 microseconds and 368 bytes a row. Section 4.3 of the spec has the new figure. |
| A lower token class, a wrong increment, a card the session is not on | Refused, code 1811, each with its own message |

The project checks were run again, with the results of the table above.

### Closing round

A final verification read commit `2c7a4e1` and passed it, with five NIT points. All five are closed. Points 1 and 2 come
from `tasks/wire-contract-v1/routes.md`, which reached `develop` with `stream.md` after the branch had last read it.
Both documents were read from `develop` at `d9ffdbe`; `develop` was not merged into the branch.

| Point | What was done |
|---|---|
| 1. Refusal whose target does not exist | Section 5.4: a key row in the first three cases only. A malformed id is refused by the request checks, whose refusals are never stored under the key (`routes.md` sections 2.2 and 2.4). M2-01 defines how that is audited. |
| 2. Order of the lists | Section 7.2: time and id, with paging, for the timeline and the audit read of M1-10. For the other lists it names section 3.3 of `routes.md`. |
| 3. Second limit of a purge | Section 8.4 repeats the sentence of section 4.4 on new cards. |
| 4. Guard of `control_state` | Section 5.5 says that it depends on `recursive_triggers`. No trigger was added; the follow-up is in the row of M1-07. |
| 5. These notes | "Follow-ups", "Deviations" (size), "Last verified state" and "Next action". |

No SQL of the spec changed: every code block is the same as in `2c7a4e1`.

**Runs for point 4**, 2026-12-26, 22:52 PST, `sqlite3 :memory:` 3.54.1, with the table and the two triggers copied from
the spec and one row with counter 1000 and freeze sequence 5:

| Statement | `recursive_triggers` 0 | `recursive_triggers` 1 |
|---|---|---|
| `UPDATE` to counter 900 | `control_state: the control counter never falls` | The same |
| `DELETE` | `control_state: the control counter is never removed` | The same |
| `INSERT OR REPLACE` with counter 10 and freeze sequence 0 | No error | `control_state: the control counter is never removed` |
| The row afterwards | `1\|10\|0` | `1\|1000\|5` |

**Red run.** 22:51 PST, before any edit: a new script with a check for each point gave `3 of 9 checks pass`, exit 1. The
three that passed look for what must not change. The three scripts of the earlier rounds gave `21 of 21`, `14 of 14` and
`8 of 8 checks pass`.

**Green run.** 22:52 PST, on the changed documents:

| Check | Last line |
|---|---|
| The new script | `9 of 9 checks pass` |
| The first script, the contract of `develop` at `d9ffdbe` | `21 of 21 checks pass` |
| The second script | `14 of 14 checks pass` |
| The third script, the same contract | `8 of 8 checks pass` |
| The checks of `docs/adr/README.md` | Print nothing |
| Links of the spec and of these notes | `PROBLEMS (0)` |

The scripts compare the spec with a saved copy of the contract. That copy was the one of `104c693`; it was replaced by
the one of `d9ffdbe`, and nothing else in the scripts changed. With the old copy one check of the third script fails,
because "Last verified state" names the newer commit now. The project checks were not run again: no Go file changed.

Size: the spec has 1,733 lines and these notes 383; the branch adds 2,324 lines in 5 files.

## Last verified state

2026-12-26, 22:52 PST, on the files of this branch: the four check scripts, the checks of `docs/adr/README.md` and the
links. The project checks and the four commands of the plan card last ran on `2c7a4e1`, in the final verification. The
scripts compared the spec with the contract and `lifecycle.md` of `develop` at `d9ffdbe`. `develop` also holds
`routes.md` and `stream.md` now; of these two the sections on checks, answers, reads, single routes, hand-over and
published changes were read for the closing round. Since `104c693`, the commit named here before, `lifecycle.md` has not
changed, and the contract has changed in the descriptions of two members, one paragraph and one example, none of which
touches a column. The branch still starts at `7bdd08f`; `develop` was not merged into it, and no file is changed on both
sides. Not verified: the statements in section 11 of the spec, among them a power loss during a backup, and anything on
macOS. The changes of the closing round have not been read by a second person or agent.

2026-12-27, the cross-review: it added two columns to `sessions` (`declared_agent_id`, `declared_agent_role`) and
changed sentences of the spec. On the changed files the first three check scripts gave `21 of 21`, `14 of 14` and
`8 of 8 checks pass`. The fourth compares the SQL with `2c7a4e1`; with the two columns added to what it expects it gave
`9 of 9 checks pass`.

## Open decisions

For the owner at gate M0-18:

- **Needs decision: confirm the recovery plan** (section 8 of the spec, questions in 8.5). Only a person can. The
  standing approval does not cover it.
- **Needs decision: a damaged database.** Default: refuse to start and change nothing. Alternative: move it aside and
  start empty with a banner (section 3.4).
- The 35 defaults of section 9.2. Nine came with the review: they are the rows on unfinished copies, on the purge (two),
  on refusals without a target, on the spend increment, on the control counter, on the columns for M2-46 and M2-52, on
  `RepoHealth.updatedAt` and on a repeated `repo add`. Five came with the verification: the names of the five values
  from `lifecycle.md`, `turn_changed_at` before the first turn, the counted values on the session, the purge that
  forgets a session, and the four constant members. One went: that the card key covers finished cards is a rule of
  `lifecycle.md` (TI-1). One came with the cross-review: what a runner declares as its agent id and role is stored for
  each session, and the card shows the identity of the session that SE-5 picks.
- For M0-12 as well: a purge of the repository that a session **is** on forgets its counters, so its next report counts
  in full on the new card (section 5.5). Section 14 of `lifecycle.md` rules only on the repository a session came from.

## Next action

The orchestrating session reads the diff of the closing round, runs the checks again and merges the branch into
`develop`. After that gate M0-18, where a person confirms the recovery plan of section 8 and answers the other "Needs
decision" point.
