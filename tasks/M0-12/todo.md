# M0-12 · Draft the identity and lifecycle tables

Card: `tasks/v1-plan/` (task M0-12). The card is the working brief.

## Risk

Routine: documentation only. No code, schema, interface or dependency changes. The tables become binding at gate M0-18.

## Branch and git status recorded before editing

- Branch `docs/spec-identity-lifecycle`, a linked worktree, at `7bdd08f` (the tip of `develop`).
- `git status --short --branch` on 2026-12-26 20:42 PST: `## docs/spec-identity-lifecycle`, no changes.

## Goal

`tasks/wire-contract-v1/lifecycle.md` fixes what a repository and a task card are, how a working directory resolves to a card, and which event moves a card from which stage to which, so that M1-12, M1-17, M1-18, M1-23 and M2-45 implement one table.

## Scope

- `tasks/wire-contract-v1/lifecycle.md`: repository identity, task identity, sessions, the resolver, the transition table, turn state, hook events, columns, retention, attention rules, overlap, identity policy.
- `docs/adr/0006-task-and-repository-identity.md` and `docs/adr/0007-lifecycle-reducer-and-stage-semantics.md`, both `Proposed`.
- This file.

## Out of scope

- Field tables (M0-10), routes (M0-11), tables and columns (M0-13), git commands (M0-15), stale and offline timing (M2-18), holds and Kill (M2-01), any Go code.
- `spec.md`: read, not changed.

## Plan

- [x] Read the brief, the card, `spec.md`, the notes of M0-10 and the cards of the consuming tasks
- [x] Probe the git and SQLite facts the rules rest on
- [x] Write the check script and see it fail
- [x] Write `lifecycle.md`
- [x] Write ADR-0006 and ADR-0007
- [x] Green run, defect run, the commands of the card, the record checks, the `spec.md` checks
- [x] Commit

## Acceptance criteria

1. The grid has a stage or `ignored` for each of 18 events and 7 stages, in one table with the fixed column order.
2. `done`, `canceled`, `failed` and `needs_you` are reached only as D-07 says.
3. Every event has a row in the turn table, and every value in it is a `TurnState` of `spec.md` or "unchanged".
4. Every stage has exactly one board column.
5. Every identity, session and resolver rule has a worked example, with the cases the card names.
6. Each of the 14 hook events names a lifecycle event or "None".
7. The awaiting-input item equals its row in `spec.md` section 9.2.
8. V2-10, V2-13, V3-01, V3-07, V3-20, D-06 and D-07 each name the section that addresses them.
9. Every default and every unverified statement is listed in one place for the owner.
10. Both records follow `docs/adr/README.md`; its four checks print nothing.

## Assumptions

- D-06 (a) and D-07 (a), the defaults of the plan. The owner answers both at gate M0-18.
- `spec.md` wins where the card differs from it (see Deviations).

## Red run

2026-12-26 20:52 PST, before the three documents existed. The check script is `check_lifecycle.py` in the session's scratch directory, not in the repository. It parses the tables and compares them with `spec.md`.

- `check_lifecycle.py`: 0 of 15 checks pass, exit 1. Each says "cannot run: missing" and names the three files.
- The `ls` command of the card: exit 2, three files missing. Its hook-event loop, tried with three names, printed "missing" for each.

This run proves only that the files were absent. The defect run below shows that the checks fail for their own reasons.

The first complete draft passed 10 of 15. The failures and what I did:

- Text: the `sh` block held two adjacent pipe characters, which the empty-cell command of the card reports; one unverified statement was not marked in its section; no example used the word "detached"; a test name stood on the line after its task id. All four corrected in the text.
- Script: its word list lacked `ignored` and `purge`. I added both words. No check was removed or relaxed.

## Green run

2026-12-26 21:04 PST, on the committed text.

| Check | Result |
|---|---|
| `check_lifecycle.py` | 15 of 15 checks pass |
| Defect run: 20 planted defects, one at a time, in a copy of the tree | 20 caught, each by the check meant for it; the unchanged copy passes |
| The four commands of the card's Verify section | Three files listed; the other three print nothing |
| The checks of `docs/adr/README.md` | Print nothing |
| The 29 checks of M0-10 on `spec.md` | 29 pass, before and after |
| `gofmt -l cmd internal tools`, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` | Clean, all pass |
| `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`; `make fmt-check test-integration test-nocgo` | Pass |

Not covered by a defect: the check that runs the commands in the text failed only together with the empty-cell check.

Facts probed in temporary repositories with git 2.56.1 and SQLite 3.54.1: `lifecycle.md` section 13 lists them. Claude Code behaviour comes from saved copies of its public documentation; no Claude Code session was started.

## Deviations

- The card says `canceled` is reached by a removed worktree. In the grid that holds for `queued` and `working`. A card in review ignores it, because its pull request is still open. Reason and alternative: `lifecycle.md` section 6.3.
- The card says `githubActor` comes from the `gh` account. `spec.md` section 7.3 and M1-26 say it is the login of the pull request author. `lifecycle.md` follows `spec.md`.
- The card says a duplicate registration is refused. M1-17 returns the existing repository. `lifecycle.md` follows M1-17; there is no second row either way.
- The card calls the remote configurable. No request type has a member for it, so V1 uses `origin`.
- `tool_activity` also comes from PostToolUseFailure, as M2-46 says; the card lists three hook events.
- `lifecycle.md` is about 600 lines; the card estimated 310. The turn table, 25 examples and the hand-over make the difference.

## Follow-ups for other tasks

`lifecycle.md` section 14 lists what other tasks take from it. Two entries change what a card says today:

- M2-71 refuses "mark done" while an escalation is open. The awaiting-input item has to be an exception, or a card whose session was killed while idle cannot be closed.
- M1-18 keys a detached worktree by its path. A worktree that detaches from a branch has to keep its card, or a stopped rebase cancels it.

## Last verified state

The three documents are committed on `docs/spec-identity-lifecycle`. I ran the checks above myself. An independent review and a verification follow; whoever applies their findings records the results here.

## Open decisions

For the owner at gate M0-18. All defaults are in `lifecycle.md` section 12; these matter most:

1. A removed worktree does not cancel a card whose pull request is open.
2. Finished cards are listed for 7 days.
3. A runner that is finished reports `queued`, or `ReportedStage` gets an `idle` value before M1-05.
4. V1 has no action that reopens a card marked done by mistake.

## Next action

Review the branch against the card, then merge it into `develop`. After the merge M0-15 can start from `lifecycle.md` section 14.
