# ADR-0008: Migration policy

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18 (with the recovery plan of the store spec)

## Context

The product spec has one phrase on this: "SQLite WAL persistence & migrations"
([`signalbox-spec.md`](../../signalbox-spec.md), line 54). Finding V2-17 of the spec review lists what it leaves open:
where the version is kept, what an old binary does with a newer database, the backup, and damage.

The database is on the machine of the user, and nobody operates it. An update of the binary migrates it at the next
start, without anyone watching. It holds things that cannot be collected again: holds, decisions, audit rows, policy.

What SQLite 3.54.1 gives (plan review; the second point was run for the store spec):

- `PRAGMA user_version` is part of the transaction: a rollback takes it back.
- `ALTER TABLE` can rename a table, rename, add or drop a column, set or drop `NOT NULL`, add a `CHECK`, and drop one
  that has a name. Other changes, such as a new type or a new key, are a rebuild that ends by removing the old table,
  which `AGENTS.md` lists as a protected operation.
- `VACUUM INTO` writes a consistent copy while the database is open. A copy of the main file alone is not one, because
  a WAL database is up to three files.

## Decision

1. Migrations are numbered SQL files, embedded in the binary and applied in order at start-up. They go forward only.
2. The version is `PRAGMA user_version`. Each file and its version commit in one transaction.
3. Migrations only add: tables, indexes, triggers, columns. A change that rewrites or removes rows, or rebuilds a
   table, needs its own approved spec with a recovery plan.
4. Before the first pending migration changes a database that has tables, the daemon writes a backup with
   `VACUUM INTO`. The copy gets the name of a backup only after it was checked and synced, so an interrupted one is
   never taken for a backup. If the backup fails, nothing is migrated and the daemon does not start.
5. A database that is newer than the binary is refused. So is one that fails `quick_check`. The daemon repairs nothing
   and moves nothing.
6. The way back is a person who restores the backup by the written steps.
7. A merged migration file is never edited.
8. No `CHECK` lists the values of an enum: the Go types own them, and a new value needs no migration. A `CHECK` about
   a single enum value has a name, so that it can be replaced later without a rebuild.

The rules in detail, the file names, the messages and the restore steps are in
[`tasks/store-schema-v1/spec.md`](../../tasks/store-schema-v1/spec.md#4-migrations-backup-retention-purge), sections
3.4, 4 and 8.

## Consequences

Easier: a failed migration file leaves the database as it was before that file. Files that the same start applied
before it stay, and the way back from them is the backup of that start. Every update has a way back that was tested.
A reader of the directory sees the whole history of the schema.

Harder:

- A column that turns out wrong stays in the table. `skeleton_cost_micro_usd` in migration 0001 is the first case.
- Going back to an older binary loses the rows written since the update.
- Each update that migrates leaves one more copy of the database in `backups/`. A person deletes old ones.
- The daemon stays down until a person acts when the file is damaged. For a tool that holds agents back, that is
  better than an empty database that holds nobody.
- The schema does not know which enum values are valid. The Go types do, and a wrong value is a bug that no key catches.

Out of scope: moving to another database, and migrations while the daemon serves requests.

## Alternatives

- **Down migrations.** Rejected: an additive change needs none, and a down file for anything else removes data. It
  would be tested least and used at the worst moment.
- **A migration library.** Rejected: the runner is one loop over embedded files, and a dependency needs approval.
- **A table of applied migrations instead of `user_version`.** Rejected: it allows gaps and another order, which this
  policy forbids. The number in the file header is enough.
- **Move a damaged file aside and start empty with a banner**, the alternative to finding V2-17's question. Not
  chosen, and the owner decides at M0-18. The store spec gives the reason and the cards that would change, in section
  3.4.
- **Restore the newest backup automatically.** Rejected: it loses the newest rows without asking, among them a freeze.
