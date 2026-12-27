# M0-30 · Implement the stream broker

Risk: routine. In-process fan-out in a new package that nothing calls yet. No I/O, wire format, schema, stored data or
dependency. The encoding of the stream is M0-33. A routine task needs no `spec.md`, so this file holds the plan, the
evidence and the decisions.

Branch: `feat/stream-broker`, created from `develop` at `3d6abcf`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## feat/stream-broker` and nothing else.

## Gate and specs

- Gate: "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read at `3d6abcf`. It approves the area specs under the
  owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of the specs: `develop`
  at `0800fa5`, with `1282665` as the last commit that changed one of them. `git diff 0800fa5 HEAD --
  tasks/wire-contract-v1` prints nothing, so this task read the approved text.
- Area spec: [`stream.md`](../wire-contract-v1/stream.md) sections 2.1, 2.3 to 2.5, 3 and 4.1. Decision record:
  [ADR-0005](../../docs/adr/0005-snapshot-first-event-stream.md), status Proposed.
- Card: M0-30 in `tasks/v1-plan/cards-M0.md`.

## Goal

An in-process broker fans stored events out to stream subscribers without ever blocking a publisher, and lets a new
subscriber take a snapshot without missing an event, so that M0-32 can publish and M0-33 can stream.

## Scope

- `internal/stream`: `Broker` with `Subscribe`, `Publish` and `Close`, built from a `clock.Clock` and a buffer size.
- Overflow: a subscriber whose buffer is full is closed, and no other.
- `SubscribeThenSnapshot`.
- At most one heartbeat event per task per second, on the injected clock.

## Out of scope

Encoding, keep-alive and write deadlines (M0-33). Publishing after a commit, and which event is a heartbeat (M0-32).
Ending all streams while the broker stays open (M1-31). A replay buffer and `Last-Event-ID` (not built, ADR-0005).

## Plan

- [x] Read the card, the area spec, the notes of M0-03 and M0-21, and the code
- [x] Record the branch and `git status`; write this file
- [ ] Part 1, broker with overflow and snapshot helper: stub and tests, red run, commit
- [ ] Part 1: implementation, green run, commit
- [ ] Part 2, heartbeat coalescing: stub and tests, red run, commit
- [ ] Part 2: implementation, green run, commit
- [ ] Rules broken one at a time in a copy, to show that a test notices
- [ ] Project checks; self-review; staged diff inspected; commit

## Acceptance criteria

1. `go test -race ./internal/stream/...` passes with the ten tests of the card. Each was first seen failing on its
   assertion.
2. `Publish` returns when a subscriber never reads and when the broker is closed.
3. A held heartbeat is delivered at the end of its window, or a newer row of the same task replaces it.
4. `grep -rnE --exclude='*_test.go' 'time\.(Now|Sleep|After|NewTimer|NewTicker)\(' internal/stream` prints nothing.
5. `go list -f '{{join .Imports "\n"}}' ./internal/stream` lists no package of this module other than
   `internal/domain` and `internal/clock`.
6. `make test-unit`, `make fmt-check`, `make vet` and `make ci` pass.

## Assumptions

None is confirmed by the owner.

- The defaults of `stream.md` apply: the buffer of 1024 events and the window of one second.

## Open decisions

None yet.

## Last verified state

`3d6abcf`, before any code.

## Next action

Part 1: stub and tests.
