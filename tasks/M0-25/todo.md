# M0-25 · Implement the migration runner with backup and version refusal

Risk: high. The runner changes the schema of a person's database at each update, and its backup is the only way back.
The spec is [`spec.md`](spec.md).

Branch: `feat/migration-runner`, created from `develop` at `c419532`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/migration-runner` and nothing else.

Gate: the record of gate M0-18 in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md). It approves the five area specs under the
owner's standing approval of 2026-12-26, not in the owner's own words, and names the commit it approves: `develop` at
`0800fa5`, where `1282665` is the last commit that changed one of them. The area spec of this task has changed since, by M0-24
and M0-53.

## Goal

An update of `signalbox` changes the schema of an existing database completely or not at all, and never without a copy to
go back to.

## Scope

- The check of the names and numbers of the migration files, before the database is opened
- The refusal of a database that is newer than the binary, before `quick_check` and before a writer opens
- `Migrate`: each file with its version in one transaction, a backup before the first one, `quick_check` after the last
- The embedded directory `internal/store/migrations/` with a `README.md` and no migration

## Out of scope

[`spec.md`](spec.md#out-of-scope) has the list with the task that owns each item.

## Plan

- [x] Read the brief, the area spec, the code and the notes of M0-24, M0-52 and M0-53
- [x] Record the branch and `git status`; write this file
- [ ] Try the open questions on the driver, in a scratch module
- [ ] `spec.md` and the corrections of the area spec, committed before any code
- [ ] Part 1: file names, version refusal, runner. Red run, then the code
- [ ] Part 2: backup. Red run, then the code
- [ ] Part 3: the check after a migration. Red run, then the code
- [ ] Rules broken on purpose, in a copy
- [ ] By hand: kills, a full disk, both blocks of section 8.3 of the area spec
- [ ] Project checks and a trial merge in a scratch clone

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification
  until Fable is available again on 2027-01-01.
- The owner confirmed the recovery plan of the store (section 8 of the area spec) on 2026-12-27, as it stands at `c419532`. If this
  task has to change what that section says, the owner sees the change first.

## Handoff

- State on 2026-12-27: `spec.md` is a draft that nobody has reviewed. No code, no test and no correction of the area spec is
  written. The open questions on the driver were tried in a scratch module; "Decisions" in `spec.md` has the results.
- Next action: read `spec.md` against the area spec, commit the corrections that it lists, then part 1 of the plan, tests first.
