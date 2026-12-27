# Wire contract v1: event stream and UI states

Status: draft for the owner's approval at gate M0-18. Written by task M0-11. This document is part of the area spec
`tasks/wire-contract-v1/`. Its siblings: [`spec.md`](spec.md) (types and conventions), [`routes.md`](routes.md) (routes, errors
and list types) and `lifecycle.md` (M0-12). The decision and its alternatives are in
[ADR-0005](../../docs/adr/0005-snapshot-first-event-stream.md).

Section 1 of `routes.md` explains the notation: "L344", "V2-02", "D-09", "M0-33", **default** and **unverified**.

## 1. The protocol in short

1. A client opens `GET /api/v1/stream`. The first event is a full `snapshot`. It replaces everything the client holds.
2. After it come whole entities, each under its own event name. The client replaces the entity it has under that id, or
   removes a card that says that the task list leaves it out (section 4.1).
3. A `keep_alive` event with the server time arrives every 15 s.
4. When anything goes wrong, the stream ends. The client connects again and starts at step 1. Nothing is replayed.

There is no other way to resume: no event id, no `Last-Event-ID`, no delta and no removal event (ADR-0005).

## 2. Server rules

### 2.1 Connection

| Rule | Value |
|---|---|
| Media type | `text/event-stream`, UTF-8, with `Cache-Control: no-store` (**default**). |
| Access | Operator class, with the request checks of every route (`routes.md` section 2.2). `EventSource` cannot send an `Authorization` header (review V2-02), so a browser uses the session cookie from M2-03 on. |
| Subscribe first | The server subscribes before it builds the snapshot. An event published in between is sent after the snapshot. It can repeat what the snapshot already holds, which is harmless because events are whole entities; it can never be lost (M0-30). It can also be the last event of a card that the snapshot already leaves out: that card has `inTaskList` false, and a client does not add it (section 4.1). |
| Same content | The first event holds what `GET /api/v1/snapshot` returns at that moment. One builder serves both (M0-33). |
| Snapshot fails | The answer is an error envelope with the status of its code, and no stream opens. |
| `Last-Event-ID` | Ignored. A request that carries it gets a snapshot like any other. |
| Write deadline | A new deadline before every write. **Default.** 10 s. The default write deadline of the server does not apply (`routes.md` section 2.5). |
| End of a stream | The client disconnects, a write fails, the buffer overflows, the daemon stops (M0-28 cancels the long-lived context), the simulator resets or drops its streams (M1-31), a purge commits (M2-62), or the daemon could not read a card after a commit (M1-49). The server sends no closing event. |

What is published: only rows that are stored and redacted, the cards and health values composed from them, and the runtime
members that `spec.md` section 4.4 names. No unsaved or unredacted value reaches the stream (M0-32).

### 2.2 Framing

An event is two lines and an empty line: `event:` with the name, then `data:` with one JSON object on one line. The server sends
no `id:` and no `retry:` line. The name stands in the `event:` line and not in the JSON, because the contract has no member whose
type depends on another member (ADR-0004). The error envelope is the one exception: there `error` selects the type of the
answer, because the product spec fixes that shape (`routes.md` section 4). In Go the envelope of M0-21 is the pair of name and
entity.

```text
event: keep_alive
data: {"serverTime": "2026-12-26T16:30:00.000Z"}

event: freeze
data: {"sequence": 1798299610002, "fleetFrozen": false, "holds": [], "updatedAt": "2026-12-26T16:47:52.108Z"}

```

### 2.3 Keep-alive

The server sends `keep_alive` every 15 s, whether or not other events flow. It is a named event, because `EventSource` ignores a
comment line and page script never sees one. The client needs it for two things: to notice a dead connection (section 4.3), and
to keep its clock on server time (M1-34).

#### KeepAlive

| Field | Type | Null | Meaning |
|---|---|---|---|
| `serverTime` | `Timestamp` | no | The daemon's clock when the event was sent. In simulate mode the clock of the simulation, so a page follows an advance at the next keep-alive. |

### 2.4 Coalescing and order

- Three kinds of write are coalesced: a heartbeat, a spend report and a hook event, each only when it changes nothing on
  its card but times, activity and spend (section 3.2). For one task, at most one `task` event of these kinds goes out
  once per second. The first goes out at once. Later ones inside that second replace the one that is held, and the
  newest is sent when the second ends (M0-30).
- **Default.** What a write changes decides, not its kind. A write of one of the three kinds that changes more is a
  change of the next line and goes out at once, as a heartbeat does that starts a turn (`lifecycle.md` section 7.2).
- Every other change of a task goes out at once and drops the held event of that task, so an older card never follows a
  newer one.
- Events leave in the order of the commits, whoever wrote (M0-32).

### 2.5 Buffer

Each connection has a bounded buffer. When it is full, the server closes that stream and no other; the publisher never waits
(M0-30). The client connects again and gets a snapshot.

**Default.** The buffer holds 1024 events. A fleet hold sends one `freeze` event, one timeline event for each covered task that
is not finished, and one card for each covered task that the list holds, in one burst (M2-14). It also answers every waiter,
and each one that detaches is an `escalation` event (section 3.2). With 200 tasks that are not finished and one waiter each,
the number in the load test of M2-64, that is 601 events. A buffer of 256 would close the stream of every open page at the
moment the operator stops the fleet. The figure counts no finished card. A hold of scope `repo` or `fleet` is in force
over a finished task too (`spec.md` section 7.4), so each finished card that the list holds adds one `task` event,
without a timeline event. With the 200 tasks above, 423 such cards make 1024 events, the whole buffer. A stream that is
closed for this comes back with a snapshot, so its page shows the freeze late and never wrongly.

## 3. Events

### 3.1 Event names

| Event | Data | Sent when | From |
|---|---|---|---|
| `snapshot` | `Snapshot` | Once, as the first event of every connection | M0-33 |
| `repo` | `Repo` | A repository, its policy or its audit values changed | M1-49 |
| `repo_health` | `RepoHealth` | The state or the reason of a collector changed | M1-49 |
| `task` | `TaskCard` | Anything on a card changed, its sessions, checks and derived values included | M0-33 |
| `escalation` | `Escalation` | An escalation was opened, changed or closed | M1-49 |
| `timeline_event` | `TimelineEvent` | A timeline event was stored | M1-49 |
| `freeze` | `FreezeState` | A repo or fleet hold was applied or released | M2-14 |
| `metrics` | `FleetMetrics` | A figure changed, or the day window ended | M1-29 |
| `keep_alive` | `KeepAlive` | Every 15 s | M0-33 |

| Enum | Values | Notes |
|---|---|---|
| `StreamEventName` | `snapshot`, `repo`, `repo_health`, `task`, `escalation`, `timeline_event`, `freeze`, `metrics`, `keep_alive` | Registered like every enum, so the generated types name each event (M1-34). A new name is an additive change (`spec.md` section 3.8). |

- Every event carries a whole entity, never a part of one and never a "delta" as L344 has it.
- A `task` event always carries the composed card, the one that `GET /api/v1/tasks/{id}` returns. M0-33 starts with the stored
  row; M1-49 replaces it before the first view depends on it.
- **Default.** There is no event for a check or a session. Both are members of the card, so the `task` event carries them. The
  card of M1-49 speaks of check entities on the stream; this is how they arrive.

### 3.2 Stored change, entities published again

A committed write publishes the changed entity first and each affected card once at the end. Each is read after the commit
(M1-49). **Default.** The timeline events written with it go between the two. The writer names the affected tasks; it never publishes by itself (M0-32).

**Default.** A `task` event is published only for a card that the task list holds before the change or after it (`lifecycle.md`
section 9.2). Every card says with `inTaskList` whether the list holds it (`spec.md` section 7.3). So the change that takes a
card out of the list is still published, with `inTaskList` false, and a client removes that card (section 4.1). A card that
comes back into the list is published too. A card that the list has left out and still leaves out gets no event, and no client
has it in its store. Where a row below says "every task", it means every such task.

| Stored change | Published, in this order | From |
|---|---|---|
| A repository is registered | `repo`, then `repo_health`, because the snapshot has a health entity for every repository | M1-17, M1-09 |
| A repeated `repo add` changes the path, the default branch or the GitHub identity of a repository (`tasks/store-schema-v1/spec.md` section 7.4) | `repo`; then `task` for every task of the repository when the default branch changed, because the list rule reads that branch | M1-17 |
| A collector changes a fact or an audit value of a repository | `repo` | M1-26 |
| The policy of a repository changes | `repo`, then `task` for every task of the repository, because caps, protected paths and overlaps follow from it | M2-21 |
| The health of a collector changes | `repo_health` | M1-09, M1-20 |
| A task is created, or a fact of it changes: worktree, branch, HEAD, diff, pull request, title, health flags, budget cap | `task` | M1-48, M2-21 |
| A lifecycle event changes the stage or the turn of a task | `timeline_event` when the stage changed, then `task` | M1-48 |
| A heartbeat or a spend report is accepted and changes nothing on its card but times, activity and spend: `lastHeartbeatAt`, `Session.lastEventAt`, `currentStep`, `lastAction`, `lastActionAt` and `cost` | `task`, coalesced (section 2.4); `metrics` when a figure changed | M0-32, M2-06, M1-29 |
| A hook event is accepted and changes nothing on its card but times and activity: `lastHeartbeatAt`, `Session.lastEventAt`, `Enforcement.lastCheckedAt`, the runtime members of the evidence, and `currentStep`, `lastAction` and `lastActionAt` where the hook reports them | `task`, coalesced like a heartbeat (section 2.4) | M2-45, M2-46, M2-51 |
| A session starts or ends, or a stored member of it other than `lastEventAt` changes | `task` of its card | M1-09, M2-45 |
| A session moves to another card (`lifecycle.md` CW-4, TI-6) | `task` of the card it left, then `task` of the card it joined | M2-45, M1-18 |
| A check is stored, changes or is removed | `timeline_event` when one was stored, then `task` of its card | M1-09, M2-07 |
| An escalation opens, is pinned again, is resolved or expires, or its merge gate changes | `escalation`, `timeline_event` when one was stored, then `task` of its card when it has one | M2-08, M2-12, M2-13 |
| Runtime: `resolvable` of an open escalation changes, because a waiter attached or the grace period ended | `escalation`, then `task` of its card when it has one | M2-08 |
| Runtime: `waiterAttached` of an open escalation changes and `resolvable` does not | `escalation` alone, because the card holds nothing that depends on it | M2-08 |
| Runtime: the badge of a card changes, because a hook event arrived or the window passed without a gating event | `task` | M2-51 |
| The conflict set of a task changes | `timeline_event` when one was stored, then `task` for every task in the old and in the new set | M1-21 |
| A hold of scope task is applied or released | `timeline_event`, then `task` | M2-14 |
| A hold of scope repo or fleet is applied or released | `freeze`, `timeline_event` for each event stored, then `task` for every task in the scope | M2-14 |
| A control command or a standing hold is acknowledged | `task` of its card | M2-16, M2-49 |
| A merge is recorded | `metrics`; the change of the card is a lifecycle event | M1-23, M1-29 |
| The day window ends, with no stored change | `metrics`, once | M1-29 |
| The listing period of a finished card ends, with no stored change: its `inTaskList` turns false | `task`, once | M1-49 |

Three rows name `metrics`, and they are not the only writes that change a figure. Whatever row applies, `metrics` follows when
a figure of `FleetMetrics` changed (M1-29). Besides a merge and a spend report, such a write is: a merge review is resolved
(M2-13); a repository is registered, or its GitHub identity changes; the first complete merge listing of a repository arrives
(M1-23); and the health of a GitHub collector changes, because it decides whether the merge figures are known (`spec.md`
section 7.1).

The three rows that start with "Runtime" come from runtime state and not from a stored value (`spec.md` section 4.4). They take
the same path as the others, so their place in the order is kept. Two rules belong to them:

- **Default.** `waiterAttached` is published on its own. For a hook permission it changes twice in each wait window, while
  `resolvable` stays true. A client offers actions by `resolvable` and `allowedActions`, never by `waiterAttached`.
- **Default.** A hook event that leaves the badge as it was publishes nothing on that account (M2-51). It still moves times of
  the card, so it is published like a heartbeat: coalesced, at most one `task` event per second for the task (section 2.4).
  `lastCheckedAt` and the evidence of the sessions travel with that event. So an open page is at most one second behind a new
  snapshot in these times, and never ahead of it.

**Default.** The end of a listing period is published. A finished card leaves the list when its period ends (`lifecycle.md`
section 9.2), and no write marks that moment. The daemon then publishes the card once, with `inTaskList` false, on the same path
as the other rows. It is the one `task` event with `inTaskList` false that no write causes. With it, an open page holds the
cards that a new snapshot would hold.

### 3.3 Removals

There is no removal event (**default**). In V1 no card row is deleted except by a purge: a removed worktree cancels a card that
is queued or working and leaves every other card in its stage (`lifecycle.md` section 6.2). The snapshot and the task list leave
cards out as `lifecycle.md` section 9.2 says. A card that drops out of them is sent once more, as a `task` event with
`inTaskList` false (section 3.2), and a connected client removes it (section 4.1). So no event needs a name of its own, and
every event stays a whole entity. A check proof that a collector write removes (`tasks/store-schema-v1/spec.md`
section 7.4) is a member of its card: the next `task` event of the card comes without it, and the client replaces the
card (section 4.1). Two things remove whole entities. The daily retention trims old timeline rows, and an open page may
keep showing them until its next snapshot. A purge (M2-62) removes the cards of a repository, so the daemon ends every
open stream after the commit, with the call that M1-31 adds for the stream drop, and each client starts from a snapshot
without them.

## 4. Client rules

### 4.1 Reading

- The client replaces its store on every `snapshot`. An entity that the new snapshot lacks is gone.
- Any other event replaces the one entity with its id. `repo_health` is keyed by `repoId`; `freeze` and `metrics` are single
  entities. An entity the client does not know yet is added.
- One event takes an entity out of the store: a `task` event whose card has `inTaskList` false. The client removes the card
  with that id. It adds no card when it holds none with that id. A control that waited for a change of that card ends.
- So the store holds only cards of the task list. For an id that the store does not hold, a view may ask
  `GET /api/v1/tasks/{id}` once (M1-38). Once means that the view does not ask again by itself: after a failed read the
  person presses Retry (section 5.3). **Default.** A card that comes back with `inTaskList` false is no entity of the
  store, and no event updates it while the list leaves it out. The view shows it with the time of the read and offers no
  action on it.
- The client ignores an event name and a member it does not know. It keeps an entity with an unknown enum value (`spec.md`
  section 3.8). It drops an event whose data is not valid JSON and keeps the stream (M0-38).
- After a snapshot, an open Timeline tab loads its first page again: events of the gap are in no snapshot. Events that arrive on
  the stream are merged by id (M1-41).
- A client writes no result of its own action into the store. The screen changes when the stream delivers the change (M2-26).

### 4.2 Connecting again

`EventSource` gives up for good after a non-200 answer (review V2-02). So the client does not rely on its retry:

| Rule | Value |
|---|---|
| When | After every error, a non-200 answer included: close the `EventSource`, wait, open a new one. |
| Back-off | **Default.** 1 s, doubled after each failure, at most 30 s. It starts again at 1 s when a `snapshot` arrives, not when the connection opens. |
| Limit | None. The client never stops trying, except in the state `unauthenticated` (section 4.3). |
| New build | When the `buildId` of a snapshot differs from the first one the page saw, the banner asks the person to reload. It never reloads by itself (M1-35). |

### 4.3 Connection states

| State | Meaning | Leaves it when |
|---|---|---|
| `connecting` | No snapshot yet, or the page is or was hidden and its next snapshot has not arrived | A snapshot is applied: `live`. An error: `reconnecting` |
| `live` | A snapshot is applied and events or keep-alives arrive | An error, or 45 s without any event, which is three keep-alives (M1-35): `reconnecting` |
| `reconnecting` | The stream is down. The store holds the last known state, or nothing when no snapshot ever arrived. | A snapshot: `live`. Five failed retries in a row: `offline` |
| `offline` | The daemon cannot be reached. Retries go on. | A snapshot: `live` |
| `unauthenticated` | A read answered `UNAUTHENTICATED` (M2-03) | The session exchange succeeds |

With the back-off of section 4.2 the fifth retry starts 31 s after the first error, so a page reads "offline" about half a minute
after the daemon stopped. Whether a failed `EventSource` tells page script its status is **unverified**. M2-03 settles it; if it
does not, the page learns the state from one `fetch` of a protected read.

### 4.4 One stream per tab, none while hidden

A browser opens at most six connections to one host over HTTP/1.1, across all its tabs (review V2-02). A stream holds one for as
long as it lives. So the client opens one stream per tab, closes it while the tab is hidden, cancels a pending retry, and opens a
new one when the tab is visible again. A hidden page goes to `connecting`, without a banner.

A hidden page may refresh its counts with `GET /api/v1/escalations` every 30 to 60 s, which holds no connection open. When a
refresh fails, the count leaves the title, so that a stale number is never shown (M2-34).

### 4.5 Development

The Vite development proxy passes the stream unbuffered. On Vite 8.4.6 each event arrived within 10 ms, and when the client
aborted, the request to the daemon was closed (run on 2026-12-26 for the plan). M0-39 repeats the check in the project.

## 5. UI state inventory

Every view reads the store that the stream fills. Five things hold for all views and are not repeated in the tables:

- **Before the first snapshot** a view shows loading and never an empty state.
- **Not live** means every state of section 4.3 except `live`. The last known data stays on screen and is marked stale. Ages
  stop and are greyed. Every action is disabled with the reason "Not connected to the daemon". The health of a card stays the
  server's: the client derives nothing from an age (M1-35). This includes `connecting`: a page that was hidden holds its old
  data until the new snapshot arrives. In `unauthenticated` the page of section 5.6 stands in place of the views.
- **One banner** above every view says since when the page is not connected, in the states `reconnecting` and `offline`.
  `connecting` shows no banner. While offline the banner adds "Freeze state unknown: daemon unreachable; fail-open hooks are not
  being blocked" (review V3-24).
- **Unknown is a value.** Null, `unknown` and `missing` are shown as such, with the reason the server gives, and never as a pass.
- **Updates paused.** While the person has paused live updates (ADR-0025 rule 4, M1-50), every view shows the state and
  the server time of the moment of the press. The control says since when, and how many changes wait. The stream stays
  open, and the store goes on applying events. Three things still follow the live store: the freeze banner, the
  connection state with its banner and the disabling of every action, and a changed commit on the selected item. A
  resume shows the newest state at once. A reload of the page starts with live updates. **Default.** Actions stay
  enabled and rest on the live store. The stop dialog opens with the current holds, capabilities and control sequence
  (M2-32). The commit that an approval sends stays the one the person reviewed (M1-40). A press that the live store no
  longer allows, because the item is closed, gone or not resolvable, sends nothing and says so. A pending action ends
  when the live store receives the change. Its control then says what became of the item and stays off until the resume,
  because the view still shows the item as it was.

### 5.1 Needs You Inbox

| State | What the operator sees | Data it needs | Built by |
|---|---|---|---|
| Loading | A loading state in the place of the list | None | M2-27 |
| Empty | A text that says nothing is open. With a repository filter it names the filter. | `escalations`, `repos` | M2-27 |
| Data | Two sections, Decisions and Blocked, with the proof of each row and its countdown | `escalations`, `tasks`, `repos`, server time | M2-27, M2-28 |
| Data: a row without its card | A closed escalation can name a task whose card the store does not hold. An open one cannot: it keeps its card in the list (`lifecycle.md` section 9.2). The row shows what the escalation and its repository say, and a note that the task list leaves the task out. It shows no agent and no checks, and never "unmanaged" or "No CI", because the page does not know them. It sends no request of its own. A click opens the drawer, which reads the card by its id (section 5.3). | `escalations`, `repos` | M2-28 |
| Error | An action that was refused or failed: its message on the bar of that row, which keeps its place. A deep link to an item that is not open: a notice. | The error envelope | M2-29, M2-34 |
| Stale | The last list, marked, with frozen countdowns and disabled actions | The store, the time of disconnection | M2-27, M1-35 |
| Offline | As stale, with the offline banner | The same | M2-27, M1-35 |

### 5.2 Swarm Board

| State | What the operator sees | Data it needs | Built by |
|---|---|---|---|
| Loading | A loading state in the place of the columns | None | M1-36 |
| Empty | Five columns with an empty board text; a single empty column says so. Without a repository the text names `signalbox repo add`. | `tasks`, `repos` | M1-36 |
| Data | One card for each task in one of five columns. A card that a hold is in force over keeps its column and has a strip. The table of `spec.md` section 7.4 gives the text of the strip: `PAUSED` or `STOPPED` only for a confirmed state, "pause requested" or "stop requested" while nothing has confirmed it, and `heldLabel` on a card of the mode `advisory_only` | `tasks`, `repos`, server time | M1-36, M2-33 |
| Error | None of its own: a failed read ends the stream, and the connection state shows it. A failing collector shows in Guardrails (section 5.4). | `repoHealth` | M1-43 |
| Stale | The last cards, with greyed ages that stand still | The store, the time of disconnection | M1-36, M1-35 |
| Offline | As stale, with the offline banner | The same | M1-35 |

### 5.3 Evidence Drawer

| State | What the operator sees | Data it needs | Built by |
|---|---|---|---|
| Loading | The drawer with a loading state, when the address names a task before the first snapshot, and while a card is read by its id (section 4.1). Inside it, the diff list, a patch and a timeline page each load on their own. | `tasks`; the task, diff and timeline routes | M1-38, M1-40, M1-41 |
| Empty | "No changes against the base"; a task without events; the transcript tab, which says that capture is not part of V1 and sends no request | `TaskDiff`, `TimelinePage` | M1-40, M1-41 |
| Data | Four tabs: proof, worktree and locks, timeline, transcript | `tasks`, `escalations`, `repos`, `TaskDiff`, `FilePatch`, `TimelinePage` | M1-38 to M1-41, M2-31 |
| Data: a card outside the task list | The card that `GET /api/v1/tasks/{id}` returned with `inTaskList` false, with the time of the read and a note that the task list leaves it out. No action is offered, and no event updates it while the list leaves it out (section 4.1). | The answer of the route | M1-38, M2-31, M2-32, M2-71 |
| Error: no such task | "Task not found", with a close button, for an id that names nothing and for a text in the address that is no id | `tasks`, then the answer `NOT_FOUND` or `VALIDATION_FAILED` of `GET /api/v1/tasks/{id}` | M1-38 |
| Error: a request failed | The message with Retry, for the card that is read by its id, the diff or the timeline page alone; loaded rows stay | The error envelope or a network failure | M1-38, M1-40, M1-41 |
| Error: patch unavailable | The reason of the server (`available: false`), or "too large" with the part that is shown | `TaskDiff`, `FilePatch` | M1-40 |
| Error: HEAD moved | "HEAD moved, reload", or "New commits since you reviewed" beside an approval, with both commits | `HEAD_SHA_MISMATCH` | M1-40, M2-30 |
| Stale | The last card, marked; the action bar is disabled exactly as in the Inbox | The store, the time of disconnection | M2-31, M1-35 |
| Offline | As stale, with the offline banner; a card read by its id, a diff or a timeline page that is not loaded yet shows its failed state | The same | M1-35, M1-38, M1-40, M1-41 |

### 5.4 Guardrails and Repo Economics

| State | What the operator sees | Data it needs | Built by |
|---|---|---|---|
| Loading | A loading state in the place of the sections | None | M1-43 |
| Empty | No repository is registered: the text names `signalbox repo add`. A figure that is unknown or not applicable is shown so, with the reason, and never as 0. A known 0 is shown as 0: a repository without a merge on a day that its merge listing covers shows 0 merges, and its median time and cost per merged task as unknown. | `repos`, `metrics` | M1-43 |
| Data | One section for each repository: audit, alerts, economics by day, policy with its sources | `repos`, `repoHealth`, `tasks`, `metrics.repoDays` | M1-43 |
| Error: a collector fails | A banner in the section of that repository, with the reason; the other sections are unchanged | `repoHealth` | M1-43 |
| Error: a save is refused | The message beside each field, from `fields`; the stored value stays on screen | `VALIDATION_FAILED` | M2-35 |
| Stale | The last values, marked; the policy form cannot be saved | The store, the time of disconnection | M1-35, M2-35 |
| Offline | As stale, with the offline banner | The same | M1-35 |

### 5.5 Header

| State | What the operator sees | Data it needs | Built by |
|---|---|---|---|
| Loading | The mark, the name and the navigation, which need no data. Five metric cells and the badge without a number. | None | M1-33, M1-42, M2-34 |
| Empty | The badge in its zero state, neutral. "No cap" when no repository has a daily cap. | `escalations`, `metrics` | M2-34, M1-42 |
| Data | Repository filter, simulator badge, five figures, the badge with two counts, the control "Pause live updates", the stop control, the freeze banner with its coverage | `server.mode`, `repos`, `metrics`, `escalations`, `freeze`, `tasks` | M1-33, M1-42, M1-50, M2-32 to M2-34 |
| Error | A figure that is unknown or not applicable, with the reason of the server. The cap is the exception: `dailyCap` is unknown only when no repository has a daily budget (`tasks/collectors/spec.md` section 8.2), and the header then reads "No cap". A filter that names no repository reads "Unknown repository", with a way back. | `metrics`, `repos` | M1-42, M1-33 |
| Stale | The last figures and counts, marked; the stop control is disabled with the reason | The store, the time of disconnection | M1-35, M2-32 |
| Offline | The freeze banner reads "Freeze state unknown", without counts and without Resume | The connection state | M1-35, M2-33 |

The metrics strip reads `metrics` from the snapshot, so the header sends no request of its own. The card of M1-42 asks
for one `GET /api/v1/metrics` after each snapshot only if this document leaves the figures out of the snapshot.

### 5.6 The states that V2-01 lists

| State of V2-01 | Where it shows | Decided by | Built by |
|---|---|---|---|
| First load | Every view: loading | No snapshot has been applied | M1-35 and each view |
| Per-repo error | Guardrails: the banner of the section | `RepoHealth.git` or `RepoHealth.github` is not `ok` | M1-43 |
| Reconnecting | The global banner; every view stale | Connection state `reconnecting` | M1-35 |
| Daemon unreachable | The global banner with the freeze sentence; every view offline | Connection state `offline` | M1-35 |
| Unauthorised | A page that asks the person to open the link from the terminal, in place of the views | `UNAUTHENTICATED` on a read | M2-03, M2-26 |
| Frozen | The freeze banner above every view; the strip of section 5.2 on each covered card | `FreezeState.holds`, `TaskCard.control`, `TaskCard.enforcement` | M2-33, M1-36 |
| Action pending | The pressed control, until the stream delivers the change. A card that arrives with `inTaskList` false delivers it too: the card leaves the store, and the control ends (section 4.1). | A request that has no answer, or an answer without its event yet | M2-26, M2-29 |
| Action failed | The bar or the dialog that sent it, with the message; nothing else changes | An error envelope or a network failure | M2-29, M2-32 |
| Escalation resolved elsewhere | The bar: "Resolved elsewhere" with the resolution, "Answered in the terminal", or "Gate lapsed"; no retry | `ESCALATION_NOT_OPEN` with `resolution` or `expiryOutcome`, or the `escalation` event | M2-29, M2-28 |

## 6. Defaults set by this document

| Default | Where | Source | What changes otherwise |
|---|---|---|---|
| `Cache-Control: no-store` on the stream | 2.1 | This document. The plan names no caching header for it. | A header. The stream holds the text of escalations, which no cache should keep. |
| A write deadline of 10 s for each event | 2.1 | This document. M0-33 asks for a deadline and names no number. | A number. It bounds how long a stalled client holds its connection. |
| A heartbeat or a spend report is coalesced only when it changes nothing on its card but times, activity and spend; one that also starts a turn goes out at once | 2.4 | M0-30 sends a state change at once and leaves it to M0-32 to say which events are heartbeats. The row for hook events in section 3.2 has the same limit. | If every heartbeat is coalesced, a turn that a heartbeat starts shows up to one second late. Nothing is lost, because a held event is replaced by a newer whole card. |
| A buffer of 1024 events for each connection | 2.5 | This document. M0-30 takes the number from here. | A smaller buffer closes streams during a large freeze; a larger one costs memory for a stalled client. |
| No event for a check or a session | 3.1 | This document. They are members of the card (`spec.md` section 7.3). | Two more events repeat what the card says, and a client would have to merge them. |
| A change of `waiterAttached` alone is published, as the escalation without its card | 3.2 | This document. M2-08 publishes a change of `resolvable` only. | Without it an open page shows a waiter that is gone, or none where one waits. With it an open hook gate costs two events in each wait window. |
| A hook event that changes only times and activity is published like a heartbeat: coalesced, at most one card per second for a task | 3.2 | L312 calls the report of a hook a heartbeat, and L415 shows the heartbeat age on the card. M0-30 gives the second. M2-51 publishes the card for the badge only when its value changes. | Published at once, each tool call sends a card. Not published, the heartbeat age and the time of the last check grow on an open page while the agent works. |
| Timeline events go out before the cards of the same write | 3.2 | This document. M1-49 fixes only the changed row before the cards. | Nothing for a client: it keys every entity by id. |
| A `task` event only for a card that the list holds before or after the change; the change that takes a card out carries `inTaskList` false, and a client removes the card | 3.2 | This document. `lifecycle.md` section 9.2 says which cards the list leaves out and does not speak of events. | Without the rule every change of a card that the list leaves out brings the card back on an open page, and a freeze publishes an event for each stored card, however old, against the buffer of section 2.5. Without the member an open page keeps a card that left the list and gets no further event for it. |
| The end of the listing period of a finished card is published, once, with `inTaskList` false | 3.2 | This document. `lifecycle.md` section 9.2 ends the period by the clock, and no write marks that moment. | Without it a finished card stays on an open page after its period and misses every later change that names many cards: a freeze, a policy change, a new conflict set. |
| No removal event: a card that leaves the list is sent once more and says so; a purge ends the streams | 3.3 | This document. M2-62 asks whether this file defines removals. | A removal event is a new event name whose data is no whole entity. Without the end of the streams a purged card stays on an open page until its next reconnect. |
| A card that a view read by its id while the list leaves it out is shown with the time of the read and offers no action | 4.1 | This document. The card of M1-38 reads such a card once and does not load it again. | With actions on it, a control waits for an event that never comes, because the list holds the card neither before nor after the change. |
| Back-off from 1 s, doubled, at most 30 s | 4.2 | This document. M0-38 asks for a cap and names no number. | Another start value moves the moment a page reads "offline". |
| Actions stay enabled while live updates are paused, and they rest on the live store | 5 | This document. ADR-0025 rule 4 and the card of M1-50 ask for the pause and do not speak of actions. The cards of M2-30 and M2-33 already read the selected commit and the holds from the live store. | Disabled until the person resumes, except the stop control: no decision then starts from a held view, and a person who needs the pause gives it up for each decision. |

The 15 s of the keep-alive, the one second of the coalescing, the 45 s of the watchdog, the five retries and the 30 to 60 s of a
hidden page are the plan's.

## 7. Unverified statements

| Statement | Where | Settled by |
|---|---|---|
| Whether a failed `EventSource` tells page script the status | 4.3 | M2-03 |
| That the proxy of the project passes the stream unbuffered, as the trial did | 4.5 | M0-39 |
| How a browser test puts a page into the hidden state | 4.4 | M1-35 |

The statements about `EventSource` and about six connections are from finding V2-02 of the spec review. This task did not run
them again.
