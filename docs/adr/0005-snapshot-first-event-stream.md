# ADR-0005: Snapshot-first event stream

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

The product spec describes the event stream in one row of a table. [`signalbox-spec.md`](../../signalbox-spec.md),
line 344: "SSE stream pushing incremental task, escalation, repo-audit, and metric deltas to the UI."

Finding V2-02 of the spec review shows what that leaves open: how a browser gets the current state on connect and on
reconnect, whether an event is a whole entity or a patch, what happens to a slow reader, and what keeps a quiet
connection alive. The finding also gives three limits that no design here can change:

- `EventSource` gives up for good after an answer that is not 200. The HTML standard says: "Once the user agent has
  failed the connection, it does not attempt to reconnect."
- `EventSource` cannot send an `Authorization` header.
- Over HTTP/1.1 a browser opens at most six connections to one host. Six open tabs with a stream each would hold up the
  request behind the emergency stop.

The daemon serves one person on one machine, and its whole state is small: some repositories, their task cards and the
open escalations. The screen must never show an old state as the current one, because an operator approves and stops
work from it.

## Decision

1. Every connection to `GET /api/v1/stream` starts with one `snapshot` event that holds the complete state. The client
   replaces its store with it.
2. The server subscribes first and builds the snapshot afterwards, so no change falls between the two.
3. After the snapshot, each event has a name and carries one whole entity as it is stored after the commit. The client
   replaces the entity with that id, or removes a card that says that the task list leaves it out. There are no patches.
4. There is no resume. The server sends no event id, keeps no history and ignores `Last-Event-ID`. A client that
   connects again gets a new snapshot.
5. A `keep_alive` event with the server time goes out every 15 s, also while other events flow.
6. Each connection has a bounded buffer. When it overflows, the server closes that stream only. The publisher never
   waits for a reader.
7. Changes of one task that move only times, activity and spend go out at most once per second. Others go out at once.
8. The client opens one stream per tab, closes it while the tab is hidden, and reconnects itself with a growing delay.
9. `GET /api/v1/snapshot` returns the content of the first event, for the CLI and for tests.

The exact rules, the event names and the numbers are in [`stream.md`](../../tasks/wire-contract-v1/stream.md) of the
area spec. This record holds the choice and its reasons.

## Consequences

Easier: first load, reconnect, a slow reader, a sleeping laptop and a restarted daemon are one case with one code path,
and each ends in a correct screen. The server keeps nothing for a client that is gone. An event that arrives twice does
no harm. A lost event can only be lost together with its connection, and the next snapshot repairs it.

Harder: each reconnect sends the complete state again, and a small change sends a whole card. For one local client this
is accepted. The size of a snapshot and the time to build it with 200 tasks are unverified; the load test M2-64
measures the daemon at that size.

- Timeline events that were stored while a client was away are not in the snapshot. An open timeline reads its first
  page again after each snapshot.
- There is no removal event. A card that leaves the task list is sent once more and says so, and the client removes
  it. Only a purge (M2-62) deletes cards; it ends the streams, so each client starts from a new snapshot.
- The buffer must hold the burst of a freeze over the whole fleet, or the stop control would disconnect every page.
- When a page cannot connect, it shows its last state as stale. It cannot tell whether a freeze is still in force, and
  it says so.

Out of scope: a remote or shared daemon with many clients, and HTTP/2.

## Alternatives

- **Resume with `Last-Event-ID` and a replay buffer.** The second protocol that V2-02 considered workable. It sends less after a
  short gap. It needs an ordered history, a rule for a client that is behind the history, and a second path that gives a
  snapshot anyway. That path would run rarely and so would be tested least. Rejected.
- **Patches ("deltas"), as line 344 has it.** Smaller events. But one lost or reordered patch leaves a wrong screen that
  nothing detects, and server and client would both need the merge rules. Rejected.
- **Read the lists over `GET`, then open the stream.** A change between the two is lost, or the client has to compare
  versions of every entity. Rejected.
- **WebSocket.** The client sends nothing on this channel; actions are ordinary requests with their own status codes. The
  Go standard library has no WebSocket server, so it would add a dependency. Rejected.
- **Polling the snapshot.** No long connection and no limit of six. A decision would reach the screen as late as the
  interval, and a short interval sends the complete state all the time. It stays the way a hidden tab refreshes its
  counts. Rejected for visible pages.
- **A comment line as the keep-alive**, as V2-02 recommends. It holds the connection open, but `EventSource` drops
  comments, so page script could not use it to notice a dead connection. Rejected in favour of a named event.
