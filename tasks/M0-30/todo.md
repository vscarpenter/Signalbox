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
- [x] Part 1, broker with overflow and snapshot helper: stub and tests, red run, commit
- [x] Part 1: implementation, green run, commit
- [x] Part 2, heartbeat coalescing: stub and tests, red run, commit
- [x] Part 2: implementation, green run, commit
- [x] Rules broken one at a time in a copy, to show that a test notices
- [x] Project checks; self-review; staged diff inspected; commit

## Acceptance criteria

1. `go test -race ./internal/stream/...` passes with the ten tests of the card. Each was first seen failing on its
   assertion.
2. `Publish` returns when a subscriber never reads and when the broker is closed.
3. A held heartbeat is delivered at the end of its window, or a newer row of the same task replaces it.
4. `grep -rnE --exclude='*_test.go' 'time\.(Now|Sleep|After|NewTimer|NewTicker)\(' internal/stream` prints nothing.
5. `go list -f '{{join .Imports "\n"}}' ./internal/stream` lists no package of this module other than
   `internal/domain` and `internal/clock`.
6. `make test-unit`, `make fmt-check`, `make vet` and `make ci` pass.

## Red run

Go 1.27.5 on linux/amd64. Every run is `go test -race -count=1 ./internal/stream` on a stub that compiles. The commits
keep the order: `08362b6` and `9421c32` hold a stub with failing tests, and `b868b13` and `1f44526` the code for them.

Part 1, `08362b6`: a broker that does nothing. All 14 tests fail on their assertions. Among them:

- `should_deliver_events_in_publish_order_when_one_subscriber_listens`:
  `events = [], want ["2 task_a one" "3 repo_a two" "4 task_b three"]`
- `should_close_slow_subscriber_when_its_buffer_overflows`: `end reason = "", want "buffer overflow"`
- `should_keep_delivering_to_other_subscribers_when_one_overflows`: `events = [], want ["1 task_a change 0"]`
- `should_not_lose_an_event_when_it_is_published_between_subscribe_and_snapshot`:
  `events = [], want ["1 task_a during the snapshot"]`
- `should_reach_the_same_state_when_a_late_subscriber_replays_snapshot_and_events`:
  `snapshot = map[], <nil>, want a copy of the store`
- `should_end_all_subscriptions_when_broker_closes`: `end reason = "", want "broker closed"`
- `should_leave_no_goroutine_or_registry_entry_when_a_subscription_is_cancelled`:
  `the broker has 0 subscribers, want 1`

Part 2, `9421c32`: the broker of part 1, which does not read the heartbeat flag. 12 of the 16 new tests fail on their
assertions. Among them:

- `should_coalesce_heartbeats_when_several_arrive_for_one_task_within_a_second`: six events, want
  `["1 task_a one" "2 task_b one"]`
- `should_deliver_the_newest_heartbeat_when_the_coalescing_window_ends`: `events = [], want ["2 task_a three"]`
- `should_send_state_change_at_once_and_drop_the_held_heartbeat_for_that_task`:
  `events = ["1 task_a one" "2 task_a held" "3 task_a new state"], want ["1 task_a one" "2 task_a new state"]`

The other four say that something does not happen, or that an event goes out at once. Both hold without coalescing too.
"Rules broken on purpose" shows that each can fail.

## Green run

- Part 1, `b868b13`: the same command passes with 14 tests.
- Part 2, `1f44526`: the same command passes with 30 tests. One more test came later, so there are 31.
- At `b895618`: `go test -race -count=25 -cpu 1,2,4,16 ./internal/stream` passes. Every test takes at most 0.01 s
  under the race detector. Statement coverage of `internal/stream` is 100%.

One test of this task was flaky, and the cause is fixed (`724d28d`). The test in which publish, cancel and close run at
once hung in a run with one CPU. The goroutine that closes the broker subscribed only after the last change, so it
waited for ever. The broker was right. All readers now subscribe before the first change, and the test runs in a
bubble, which reports such a wait as a deadlock.

## Rules broken on purpose

A script outside the repository broke one rule at a time in a copy: 32 in `broker.go` and 21 in `heartbeat.go`. A test
failed for all 53, and the unchanged control passed. Among them:

- Delivery: numbering, the join position, a send that waits, an overflow that ends nobody or stops the fan-out, the
  buffer size and its default.
- Ends: the first reason, the registry entry, the closed channel, each step of `Close`, and calls after it.
- Snapshot: taken before the subscription; a subscription that is left after an error or a panic.
- Each of the six places that take the mutex.
- Windows: 1 ms shorter and longer, both parts of the key, the oldest heartbeat kept in place of the newest, a state
  change that leaves the held heartbeat, removes the window, opens one or is held itself, no window after a held
  heartbeat, a window that is never forgotten, a timer that is not stopped or that starts late.

The ten rules that depend on the order of goroutines were broken ten times each at `b895618`, and a test failed every
time. Before `59c5f57` a reason that is read without the lock was noticed in nine of ten runs; the test
added there finds it every time.

The four tests that passed on the stub of part 2 fail here:

| Test | Fails when |
|---|---|
| `should_send_a_heartbeat_at_once_when_no_heartbeat_was_sent_in_the_last_second` | an empty window is not forgotten |
| `should_not_send_the_held_heartbeat_after_a_state_change_when_the_window_ends_with_it` | a state change leaves the held heartbeat |
| `should_send_nothing_after_the_end_when_the_broker_closes_as_a_window_ends` | `Close` leaves the windows |
| `should_never_send_an_older_row_after_a_newer_one_when_all_calls_run_at_once` | a state change is held like a heartbeat |

`should_answer_with_a_reason_or_none_when_asked_during_a_cancel` was written after its code. It fails when the reason is
read without the lock.

## Checks

All exit 0 at `b895618`: `gofmt -l cmd internal tools` (prints nothing), `go vet ./...`, `go build ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make test-unit` and `make ci`. The two commands of criteria 4
and 5 print nothing, and `internal/clock`, `internal/domain`, `sync` and `time`.

Not checked: macOS.

## Decisions of this task

- The type in the key of an entity is the name of its event. So `Change` has only the id, and the two cannot disagree.
- A window belongs to the heartbeats alone. A state change neither opens nor ends one. So a heartbeat right after a
  state change goes out at once when no window is open, and waits for the end of the window when one is.
- The next window starts when a held heartbeat goes out. A window that ends with nothing held is forgotten, with its
  goroutine and timer. So a task that never comes back takes no memory two seconds after its last heartbeat.
- `Timer` still has no `Reset`: each window starts a new timer. The broker uses no context deadline.
- One mutex guards the broker. Every send and every close of a channel happens under it, and a send never waits. The
  only lock taken under it is the one inside the clock, and a clock never calls the broker.
- "The buffer is full" means that an event finds no place. A subscriber can be exactly 1024 events behind.
- What is in the buffer when a subscription ends can still be read, without a gap.
- `Close` drops the heartbeats that are held. The client gets the row with its next snapshot.

A subscriber that joins while a heartbeat is held gets it at the end of the window, as all others do. It was stored
before the subscriber joined, so the snapshot holds the same row or a newer one. If the snapshot has a newer row that is
stored but not published yet, the client sees the older row for the moment until that publish. That is the repeat which
`stream.md` section 2.1 allows; `TestJoinWithHeldHeartbeat` shows that the client ends with the newest row.

## Deviations

- The card has all tests in `broker_test.go`. The tests of the coalescing are in `heartbeat_test.go`, beside
  `heartbeat.go`, because one file would have over 700 lines.
- 21 tests more than the ten of the card.
- No difference between the card and `stream.md` was found.

Size: 313 lines of production Go with comments and blank lines (232 in `broker.go`, 81 in `heartbeat.go`), 190 without.
Part 1 is 215 of them and part 2 adds 98. Beside it: 743 lines of test code and this file. No dependency.

## Assumptions

None is confirmed by the owner.

- The defaults of `stream.md` apply: the buffer of 1024 events and the window of one second.

## Notes for later tasks

- M0-32: set `EntityID` on every task event. With an empty id all tasks would share one window, and heartbeats would be
  lost. Do not write to an entity after `Publish`, because all subscribers share what its pointers lead to. A held
  heartbeat goes out on the timer and not under the ordering mutex, so it can leave between a commit and its publish.
- M0-33: `SubscribeThenSnapshot` returns the error of the snapshot as it is, so the handler can map it. Call `Cancel`
  when the handler returns. After an overflow the handler still reads what is in the buffer, and then finds the channel
  closed. On a closed broker the helper returns the snapshot and a subscription that has ended.
- M1-31, M1-49 and M2-62 end all streams while the broker stays open. That call also has to drop the heartbeats that
  are held. Otherwise the card of a task that was just removed goes out up to a second later, after the new snapshot,
  and appears again on every page. Set `held` to nil in each window and leave the windows in the map: the goroutine of
  a removed window would still run, and end the next window of that task too early.

## Open decisions

None.

## Last verified state

`b895618`, the last commit that changes a Go file: every check above, run by the implementer. The commit after it
changes only this file. An independent review and a verification follow; whoever fixes their findings, or the
orchestrating session, records the results in this file.

## Next action

The independent review of the branch.
