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

1. The spec has about 1,400 lines, not 600. About 480 are the SQL of the three migrations. The card asks for every
   column, key and index, and for restore steps that a person can follow.
2. Migration 0003 has two tables that the card does not name: `hold_acks` (the place for the acknowledgement of a
   standing hold) and `control_state` (the control counter, which no other row keeps).
3. The WAL test uses its own file and runs first. The cards of this task and of M0-24 speak of a scratch table, and
   M0-24 puts it last. The version and `quick_check` are read on a read-only connection. Section 3.3 gives the
   reasons.
4. `tasks` has a column for the spend of the M0 skeleton, because M0-31 and M0-39 show spend before spend events exist.
5. Three references to a session have no foreign key, because a session can move to another repository.

## Open decisions

For the owner at gate M0-18:

- **Needs decision: confirm the recovery plan** (section 8 of the spec, questions in 8.5). Only a person can. The
  standing approval does not cover it.
- **Needs decision: a damaged database.** Default: refuse to start and change nothing. Alternative: move it aside and
  start empty with a banner (section 3.4).
- The 21 defaults of section 9.2.

For other tasks: section 12 of the spec lists the follow-ups. Those for M0-24, M0-25 and M1-07 change what a card
says, so the orchestrating session should carry them into the cards.

## Last verified state

What the implementer verified: the green run, the facts and the project checks above, on the files of this branch. Not
verified: the statements in section 11 of the spec, and anything on macOS. An independent review and a verification
follow this task; whoever fixes findings or records the result adds it below this line.

## Next action

The review of this branch. After that gate M0-18, where a person answers the two "Needs decision" points.
