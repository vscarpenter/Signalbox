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
Ending all streams while the broker stays open (M1-49, the first task that needs it; M1-31 and M2-62
use it too). A replay buffer and `Last-Event-ID` (not built, ADR-0005).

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
- Part 2, `1f44526`: the same command passes with 30 tests. One more test came later, and one case after the review, so there are 32.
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
stored but not published yet, the client sees the older row for a moment. When the newer row is a state change, that is
until its publish. When it is a heartbeat, it can be one second more, because the event of the older row has just opened a
window. `stream.md` allows both: the repeat in section 2.1, and the second in section 3.2. `TestJoinWithHeldHeartbeat`
shows that the client ends with the newest row. This rests on M0-32: the client keeps the older row for good when the
newer one is stored and never published.

## Deviations

- The card has all tests in `broker_test.go`. The tests of the coalescing are in `heartbeat_test.go`, beside
  `heartbeat.go`, because one file would have over 700 lines.
- 22 tests more than the ten of the card.
- No difference between the card and `stream.md` was found.

Size: 320 lines of production Go with comments and blank lines (239 in `broker.go`, 81 in `heartbeat.go`), 190 without.
Beside it: 752 lines of test code and this file. No dependency.

## Review

An Opus agent that wrote no part of the task reviewed the branch at `87ed0e6` on 2026-12-27. Nothing blocks, one point is
important, three are minor. All four are about notes and comments, and all are taken up. Its own model agreed with the broker
in 8,000 random sequences of calls, and 400 runs of the tests with 1 to 16 CPUs and under load passed. It broke 34 rules in a
copy; the tests noticed 33, and the last one is no required behaviour.

| Finding | Action |
|---|---|
| Important: the advice to leave the windows in the map stops all heartbeats of a task when M1-31 resets the clock | "Notes for later tasks" has both traps and a form without them |
| The note on a snapshot that is newer than the held row gave too short a time, and not its condition | "Decisions of this task" corrected; M0-32 has a note on order and completeness; `TestJoinWithHeldHeartbeat` has the case of a newer heartbeat |
| A handler written like the example sends up to 1024 more events after an overflow, and does not notice a client that left | the package comment and the note for M0-33 |
| The comment of `EntityID` did not say that an empty id loses heartbeats | the comment |

The new case passed at once, because the code was right. Seen failing in a copy whose windows forget what they hold after an
event of a held heartbeat:
`events of the late subscriber = ["held"], want ["held" "newer"]`.

## Verification

An Opus agent that neither wrote nor reviewed the branch verified it at `c45e21d` on 2026-12-27. Verdict: pass, 17 of 17
criteria, with four minor points: the order of the clock and the call in the note for M1-31, the difference between that
note and the cards, one word in the comment of `EntityID`, and a number in this file. All are taken up. A handler written as
the package comment says stopped after an overflow and noticed a client that had left. On a trial merge onto `develop` at
`6d076c6`, `make ci` and `make test-nocgo` exit 0.

## Assumptions

None is confirmed by the owner.

- The defaults of `stream.md` apply: the buffer of 1024 events and the window of one second.

## Notes for later tasks

- M0-32: set `EntityID` on every task event. With an empty id all tasks would share one window, and heartbeats would be
  lost. Do not write to an entity after `Publish`, because all subscribers share what its pointers lead to. A held
  heartbeat goes out on the timer and not under the ordering mutex, so it can leave between a commit and its publish.
- M0-32, order and completeness: one mutex spans the commit and the publish, so that the publishes have the order of the
  commits. After a commit the publish always happens: no return because of a cancelled context or an error between the
  two. If a stored row cannot be published, all streams have to end and the held heartbeats go (M1-49 builds that).
- M0-33: `SubscribeThenSnapshot` returns the error of the snapshot as it is, so the handler can map it. Call `Cancel`
  when the handler returns. After an overflow the handler still finds up to 1024 events in the buffer before the channel is
  closed. `stream.md` section 2.5 has the server close the stream then, so ask `EndReason` before each write and return
  when it is not `NotEnded`. Select on both contexts and the keep-alive too: a loop over `Events` alone does not notice a
  client that has left. On a closed broker the helper returns the snapshot and a subscription that has ended.
- M1-31, M1-49 and M2-62 end all streams while the broker stays open. That call also has to drop the heartbeats that
  are held. Otherwise the card of a task that was just removed goes out up to a second later, after the new snapshot,
  and appears again on every page. M1-49 needs the call first and builds it here, with a test; M1-31 and M2-62 use it.
  Section 3.3 of `stream.md` and the cards of M1-31 and M2-62 still say that M1-31 adds it, and the card of M1-49 does not
  list it. The call comes after the commit and inside the ordering mutex of M0-32. It has two traps:
  - A window that is only taken out of the map leaves its goroutine running, which then ends the next window of that task
    too early.
  - A window that stays in the map with `held` set to nil waits for its old timer. When M1-31 resets the clock to its base
    time under a broker that stays, that timer never fires, and every later heartbeat of the task is held for good.

  The reviewer tried a form without either: under one lock, end the subscriptions, close `done` and make a new one, and
  clear the windows. `runWindow` gets its window and its `done` as arguments, and `endWindow` does nothing unless the map
  still holds that very window. It took 15 more lines in `broker.go` and 8 changed ones in `heartbeat.go`.

  M1-31 sets the clock back before this call, and does both inside the ordering mutex. A heartbeat between the call and the
  reset would open a window on the old clock, and the second trap is back.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

The commit that records the verification: `make ci`, `make test-nocgo` and 20 runs of the package under the race
detector, run by the orchestrating session. No statement of the program changed after `b895618`, only comments and one test.

## Next action

The merge into `develop`. M0-32 and M0-33 build on it.
