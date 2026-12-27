# ADR-0007: Lifecycle reducer and stage semantics

- Date: 2026-12-26
- Status: Accepted
- Deciders: Repository owner, at gate M0-18

## Context

The product spec defines seven stages and lets a hook set one of them:
[`signalbox-spec.md`](../../signalbox-spec.md), line 315, says that Stop "transitions the task to `in_review` (if an
open PR is detected) or `needs_you`". Finding V3-01 of the spec review shows why this fails:

- Claude Code sends Stop at the end of every turn, not at the end of a task. Every card would move to `needs_you`
  after its first answer, and nothing would move it back.
- An interrupt sends no Stop, and an API error sends StopFailure in its place. Such a turn would look as if it still
  ran.
- Nothing produces `queued`, `done`, `failed` or `canceled` for a Claude session or an unmanaged worktree.

Several sources change one card at the same time: hooks, the worktree pass, the pull request poll and runners. Finding
V2-11 shows that a source which sends the whole card overwrites fields it does not own. If each source set
stages, the order of two writes would decide whether a merged card stays merged.

## Decision

1. Sources send events. One pure, table-driven reducer (M1-12) decides the next stage and turn state. One ingest
   method, `ApplyLifecycle` (M1-48), writes the stage, the turn state, the completion time and the `stage_changed`
   event in one transaction.
2. The table is the grid in [`lifecycle.md`](../../tasks/wire-contract-v1/lifecycle.md), section 6. It has a cell for
   every event and stage. A test compares the Go table with the document.
3. Turn state (`none`, `running`, `idle`, `waiting_background`) is separate from the stage and belongs to a session.
   A turn event never changes a stage.
4. `needs_you` is never stored. The wire shows it while the card has an open escalation.
5. `done` means that the pull request was merged or the operator marked the card. `canceled` means that the pull
   request was closed unmerged or the worktree is gone. `failed` is a runner's report. `failed` and `canceled` are
   shown in the Done column with a badge.
6. Only the GitHub poller reports pull request state. While a pull request is open, a removed worktree and a runner's
   `queued` or `working` leave the card in review. A runner's `failed` and the operator's "mark done" still move it.
7. A merge wins over `failed` and `canceled`, so the result does not depend on which source came first.
8. A session that is idle for about 60 s gets one awaiting-input item, not one per Stop.

## Consequences

- The Needs You column and the Inbox agree, because both follow open escalations.
- A missing event does little harm: the next prompt or the session end closes a turn whose end never came.
- Every new source must be expressed as an event with a full row, and the document changes with the code.
- A card in review whose worktree is gone stays on the board until its pull request ends. The poller must follow a
  pull request by number.
- A finished card does not reopen when somebody works there again. It reopens in three cases: a pull request opens, the
  worktree of a canceled card comes back, or a runner reports `queued` for a failed card. V1 has no action that
  reopens a card marked done by mistake.
- Out of scope: pause and Kill, which are control states (ADR-0017), and the timing of stale and offline (ADR-0019).

## Alternatives

- **Stop moves the card to `needs_you`,** as the product spec says. Rejected: the column fills after every turn while
  the Inbox stays empty.
- **An Inbox item at every Stop.** Rejected: it asks for attention after each answer, also when the person is reading
  it.
- **Each source writes the stage it knows.** Rejected: the last writer wins, and no single place shows the rules.
- **A stored `needs_you`.** Rejected: the stage the card came from would have to be kept beside it, and each opened
  or closed escalation would be one more event that changes a stage.
- **`failed` in Needs You, or a sixth column.** Rejected: a failure without an open question asks for nothing; the
  badge shows it.
- **Turn state as more stages.** Rejected: one card can have several sessions, each with its own turn.
