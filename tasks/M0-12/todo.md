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
- `spec.md`: the first version read it only. The review made five small changes necessary (see Deviations).

## Plan

- [x] Read the brief, the card, `spec.md`, the notes of M0-10 and the cards of the consuming tasks
- [x] Probe the git and SQLite facts the rules rest on
- [x] Write the check script and see it fail
- [x] Write `lifecycle.md`
- [x] Write ADR-0006 and ADR-0007
- [x] Green run, defect run, the commands of the card, the record checks, the `spec.md` checks
- [x] Commit
- [x] Independent review: 14 findings checked, corrected and recorded under Review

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
- `lifecycle.md` is 742 lines; the card estimated 310. The turn table, 33 examples, the turn sequences and the hand-over make the difference.
- `spec.md` is changed in five places after the review, because the two documents would contradict each other at the gate: the meaning of `TaskCard.branch` (7.3), the rule for the cost of a card (7.3), and three sentences that repeat that rule (4.2, 4.3, 13.2). No type, field, owner or enum changes, and the parts written by a script are untouched.
- D-06 names the path in the key of a card. TI-11 lets the path of an unfinished card change when its branch moves to another worktree. The id stays.

## Review

An independent reviewer examined `3be1ca2` and `ba99e92`: 1 blocking, 12 important, 1 nit. All 14 are valid. I declined none and deferred none.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 | BLOCKING | Fixed: SE-9, section 4.3, CW-4, SE-5, `spec.md` 7.3 | Reproduced in SQLite with one session on `main`, `feat/x`, `main`, `feat/y`. Old rule: `feat/x` nothing, `feat/y` 6.00 USD. New rule: 3.00 and 1.50 USD, and the parts add up to the total. |
| R-2 | IMPORTANT | Fixed: 6.1, 7.2, 8, 13 | A blocked prompt sends no event. After an answer that ends a turn the daemon sends `interrupt`; what Claude Code sends then is open until spike S4. |
| R-3 | IMPORTANT | Fixed: end table of 4.1, E-30, 13 | `interrupt`, `stop_failure`, a closing `prompt_submitted` and a SessionStart of the parent end its subagent sessions. The last one is not in the finding: a resume after a killed process has the same effect. |
| R-4 | IMPORTANT | Fixed: 7, 7.1, 7.4 | Reproduced by replaying 7.4 under both old readings. "Only the prompt writes": the missed prompt ends `running`. "Every tool event writes": a report of P1 during P2 ends `running`. |
| R-5 | IMPORTANT | Fixed: 1.7, TI-9, E-26 | git 2.56.1 lists a hand-deleted worktree with its branch and `prunable`; a locked one has no such mark. |
| R-6 | IMPORTANT | Fixed: TI-3, TI-5, TI-7, E-27 | git reports the main worktree in a stopped rebase as `detached` only. The rule needs no stored value now, and no canceled card stays behind. |
| R-7 | IMPORTANT | Fixed: TI-1, `spec.md` 7.3, 14 (M1-18, M1-23) | `spec.md` said "Null for a detached HEAD". |
| R-8 | IMPORTANT | Fixed: TI-11, TI-12, E-28, ADR-0006 | git keeps the branch in `worktree move`. The card now follows its branch, so there is no second card to choose from. |
| R-9 | IMPORTANT | Fixed: SE-7, 6.1, E-31, 6.5 | No `session_start` for a runner; M2-06 sends `session_end` for the session it replaces. |
| R-10 | IMPORTANT | Fixed: first row of 3.2 | A check evaluates the table for every combination of the three members. Before: one had no row and one contradicted `spec.md` 8.1. |
| R-11 | IMPORTANT | Fixed: CW-2, CW-7, CW-8, 4.2, 14 | A path that is gone cannot be resolved (checked). A failed list gives "unknown" and not "not registered". |
| R-12 | IMPORTANT | Fixed: heartbeat row of 7.2, 7.3, 7.4 | Replay with the old row: `queued`, then `heartbeat` ends `running`. The new row needs the stored value `reported_stage`. |
| R-13 | IMPORTANT | Fixed: marks in the text, 12 | The draft rule, the cost, the ends of runner and subagent sessions and the order of SE-5 have rows, and so have the defaults these corrections add. |
| R-14 | NIT | Fixed: 9.2, 9.4, ADR-0007 | Both tables say that the first row that applies decides. |

Found while correcting, and corrected as well: the awaiting-input item would have opened on a held card, whose session cannot take a prompt (9.4). A card of the default branch with a hold stays listed (9.2).

Red run, 2026-12-26 21:17 PST, on the committed text and before any edit: `check_review.py`, a second script in the session's scratch directory with one check per finding, 0 of 14 pass. R-1 and R-4 failed there only because their tables did not exist; the replays in the table above show the wrong results themselves. One check had a mistake of its own: it took the wrong row of 9.4 for the session end. I corrected the row it looks for.

Green run, 2026-12-26 21:20 PST, on the corrected text:

| Check | Result |
|---|---|
| `check_review.py` | 14 of 14 |
| `check_lifecycle.py` | 15 of 15 |
| Defect run, now 36 planted defects | 36 caught; the unchanged copy passes |
| The 29 checks of M0-10 on the changed `spec.md` | 29 pass |
| The commands of the card, the checks of `docs/adr/README.md` | As before: three files listed, nothing else printed |
| `gofmt -l`, `go vet`, `go build`, `go test -race -count=1 ./...`, the build without cgo, `make fmt-check test-integration test-nocgo` | Pass |

Not covered: most checks for R-2, R-3, R-5 to R-9, R-11 and R-13 look for the rule in the text. They do not prove that the rule is right.

## After the final verification

An independent verifier examined the branch at `93135da`. Verdict: pass, with four points of severity NIT. All four are valid and corrected in `0383af1`.

| Point | Change |
|---|---|
| 1. The first stage of a card that the collector does not make was not stated | `lifecycle.md` 3.1: every new card starts at `working`, and a stage that a runner reports is applied after that. TI-3 and row 6 of 3.2 refer to it. The plan gives this stage only to an unmanaged worktree, so it is a default and has a row in section 12. |
| 2. Three choices were missing from the list for the owner | Section 12 has a row for each. `pull_request_opened` on a finished card and `runner_failed` on a card in review are two new rows of the table in 6.3, under its default mark. SE-8 has a mark in 4.1. No cell of the grid changed. |
| 3. Example E-13 said that the old card is `working` again | The old card keeps its id. It is `working` again only if it was canceled; a card in review stays in review. |
| 4. Two loose phrases about a detached HEAD in `spec.md` | `title` (7.3) and the row `AgentTaskCard.branch` (10.1) now speak of a card without a branch, or keyed by its path. The parts written by a script are untouched. |

Checks on the corrected text, 2026-12-26 21:53 PST: `check_lifecycle.py` 15 of 15, `check_review.py` 14 of 14, the 29 checks of M0-10 pass, 36 of 36 planted defects are caught, and the checks of `docs/adr/README.md` print nothing. No check looks for the four corrections themselves; I compared them with the grid, SE-7 and E-12 by reading. `lifecycle.md` now has 742 lines.

## Follow-ups for other tasks

`lifecycle.md` section 14 lists what other tasks take from it. These entries change what a card or a draft says today:

- M0-13, whose draft is being written at the same time: the cost of a card is the sum of the increases of its spend events, not the newest counters of the sessions attached now. When a purge removes the earlier events of a session that moved to another repository, the next increase must stay right. Shown in SQLite: with stored counters only, 3.00 USD becomes 4.00 USD. New stored value: `reported_stage`.
- M2-20 reads the latest cumulative row of the task. It has to read the cost of section 4.3.
- M1-18 records a detached HEAD with a null branch and does not list the enumeration for the resolver. M2-45 has to run it.
- M1-23 skips detached worktrees. A card that keeps its branch by TI-5 is still polled.
- M2-49 has to send `interrupt` after an answer that ends a turn. M2-39 has to give the answer to a gating event when the resolver says "unknown".
- M2-71 refuses "mark done" while an escalation is open. The awaiting-input item has to be an exception, or a card whose session was killed while idle cannot be closed.
- M1-18 keys a detached worktree by its path. A worktree that detaches from a branch has to keep its card, or a stopped rebase cancels it.

## Last verified state

2026-12-26 21:53 PST. The final verification passed at `93135da`. Its four points are corrected on `docs/spec-identity-lifecycle`, and the checks listed under After the final verification pass on that text. Nobody else has examined these four corrections yet.

## Open decisions

For the owner at gate M0-18. All defaults are in `lifecycle.md` section 12; these matter most:

1. A removed worktree does not cancel a card whose pull request is open.
2. Finished cards are listed for 7 days.
3. A runner that is finished reports `queued`, or `ReportedStage` gets an `idle` value before M1-05.
4. V1 has no action that reopens a card marked done by mistake.
5. What a session spent stays with the card it was spent on. This replaces the sum that `spec.md` had.
6. A draft pull request moves a card to In Review.
7. A card follows its branch when the worktree moves, so the path in the key of D-06 can change.

## Next action

The final verification passed, and its four points are closed (section "After the final verification"): merge the branch into `develop`. The entry for M0-13 above goes to that task, whose draft was written in parallel: it is carried into the store spec before gate M0-18, or recorded there as open. After the merge M0-15 can start from `lifecycle.md` section 14.
