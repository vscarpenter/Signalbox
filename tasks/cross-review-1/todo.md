# Cross-review 1 · Read the five area specs against each other

Not a task of the plan. The orchestrating session added it before gate M0-18, which freezes these documents. Each of
them was verified alone, by its own task (M0-10 to M0-13). Nobody had read them against each other.

## Risk

Routine: documentation only. No code, migration file, interface or dependency changes. The documents become binding at
gate M0-18. On paper the change adds one member to a wire type and two columns to a table of migration 0002. Nothing
is built from either yet.

## Branch and git status recorded before editing

- Branch `docs/spec-cross-review-1`, a linked worktree, created on 2026-12-26 23:14 PST at `1d4a1ab`, which was the
  tip of `develop` then.
- `git status --short --branch` there on 2026-12-27 00:34 PST, before the first edit: `## docs/spec-cross-review-1`,
  no changes.

## Goal

Wherever two of the five documents speak about one subject, they say the same thing: the entity contract
(`tasks/wire-contract-v1/spec.md`), the lifecycle tables (`lifecycle.md`), the routes (`routes.md`), the event stream
(`stream.md`) and the store (`tasks/store-schema-v1/spec.md`).

## Scope

- The five documents and `docs/adr/0005-snapshot-first-event-stream.md`.
- The lines of two earlier notes that a decision or a check script names: `tasks/M0-11/todo.md` and
  `tasks/M0-13/todo.md`.
- This file.

## Out of scope

- The security baseline (M0-14) and the collectors spec (M0-15). Neither was merged when this round started. The
  second round reads them against these five.
- The plan cards under `tasks/v1-plan/`. The follow-ups below go into them with the next plan upkeep.
- `signalbox-spec.md`. Nothing here edits it.

## How it ran

| Step | Who | Result |
|---|---|---|
| Read | Three readers, read-only, on a checkout pinned at `1d4a1ab`. Lens A: `routes.md` and `stream.md` against `spec.md`. Lens B: `lifecycle.md` against `routes.md` and `stream.md`. Lens C: the store spec against the wire contract. | 36 findings: 7 blocking, 21 important, 8 nits (A: 15, B: 10, C: 11) |
| Verify and decide | Two verifiers, one for each group of findings. Each tried to refute every finding from the documents, the plan cards and the product spec, and decided the real ones. Findings about one fault became one decision. | 27 decisions for the 36 findings. None was refuted; 3 hold in part. 5 blocking, 16 important, 6 nits. 8 are defaults for the owner. |
| Apply | Three editors, each on the files it owned, then a fourth who joined their work and ran the checks | 97 decided edits in eight files |
| Check | One checker, who had seen none of the work, read the change against the decisions | Fail. One important finding: the editors had changed three task notes beyond what the decisions name. Three nits. |
| Close | One editor, then a second check by another checker | Pass, with three nits (D-1 to D-3 under "Rulings") |
| Read | The orchestrating session read the whole diff and ran every check again | Two more lines changed, see "Rulings" |

The groups: XS is what the event stream publishes and what an open page keeps. XR is what a route answers and what the
store keeps.

## Decisions

"Default" marks a choice that neither the product spec, the review nor the plan makes. The owner can change it at gate
M0-18, and "Other choice" says what the alternative is. A decision without that mark makes one document follow another
one, a plan card or the product spec. The reason is given for the defaults and for the blocking findings. Line numbers
in the texts are those of `1d4a1ab`.

| Decision | Findings | Severity | Verdict | Default |
|---|---|---|---|---|
| XS-1 | A-1, B-4 | blocking | confirmed | yes |
| XS-2 | B-9 | nit | confirmed | yes |
| XS-3 | A-2, B-1, C-8 | blocking | confirmed | - |
| XS-4 | A-4, B-7 | important | confirmed | yes |
| XS-5 | B-6 | important | confirmed | - |
| XS-6 | B-8 | important | confirmed | - |
| XS-7 | C-6 | important | confirmed | - |
| XS-8 | A-13, B-10 | nit | confirmed | - |
| XS-9 | A-5 | important | confirmed | - |
| XS-10 | A-6 | important | confirmed in part | yes |
| XS-11 | A-14 | nit | confirmed | - |
| XS-12 | A-15 | nit | confirmed | - |
| XS-13 | A-11 | important | confirmed | - |
| XR-1 | A-3, B-2 | blocking | confirmed | - |
| XR-2 | A-7, C-11 | important | confirmed | - |
| XR-3 | A-8, B-3 | important | confirmed | - |
| XR-4 | A-9, B-5 | important | confirmed | - |
| XR-5 | A-10 | important | confirmed in part | - |
| XR-6 | A-12 | important | confirmed | yes |
| XR-7 | C-1 | blocking | confirmed | yes |
| XR-8 | C-2 | blocking | confirmed | yes |
| XR-9 | C-3 | important | confirmed | - |
| XR-10 | C-4 | important | confirmed | - |
| XR-11 | C-5 | important | confirmed | - |
| XR-12 | C-7 | important | confirmed | yes |
| XR-13 | C-9 | nit | confirmed in part | - |
| XR-14 | C-10 | nit | confirmed | - |

### XS-1 · blocking, default

The list rule becomes one design in four parts. (1) A new derived member `TaskCard.inTaskList` says whether the
snapshot and the task list hold the card. (2) The publish filter of stream.md 3.2 stays: a `task` event only for a
card that the list holds before or after the change. The change that takes a card out is sent with `inTaskList` false
and the client removes the card. A card that comes back is sent with true and the client adds it. A card that is out
before and after gets no event and is in no client store. (3) The one change of the list that no write makes, the end
of the listing period of a finished card, is published once by the daemon with `inTaskList` false. (4) A card that a
view read by its id while the list leaves it out is not put into the store, is shown with the time of the read, and
offers no action. So an open page holds the cards that a new snapshot would hold, and a control is offered only on a
card whose next change is published.

Why: The product spec is silent. Card M1-49 accepts the kept card as an exception, but that behaviour breaks the rule
of ADR-0005: the operator acts on a card that shows an old state as the current one. So the card does not decide.
Resolutions weighed: (a) A removal event. It is also a wire change, a new event name whose data is no whole entity,
against ADR-0005 and stream.md line 17, and a card read by its id still could not say that the list leaves it out. (b)
The fix of B-4, always publish the card that an operator request names. No wire change, but the kept card stays on the
page and goes stale for every change that no operator request makes (a removed worktree, a freeze, a collector), and a
card that no page holds would come back onto a page. (c) Publish without the filter. Every freeze then sends each
stored card, however old, against the buffer of 1024, and old cards return to open pages. (d) The client applies the
list rule itself. The card carries only sessions that have not ended (spec.md 904), so the client cannot compute the 7
days, and a client clock would decide what the operator sees. (e) End every stream when a card drops out. That is a
reconnect and a full snapshot each time a session on `main` ends. (f) The member without the publish at the end of the
period. Smaller, but a finished card stays on an open page after its 7 days and misses a later freeze or policy
change, which is the same defect in a rarer place. The member is the smallest change that makes the four quoted
sentences true together: one boolean, no new event name, no new route, no column.

Other choice: A removal event (`task_removed` with the id of the card) instead of the member: no new member, but a new
event name whose data is no whole entity, and a card read by its id cannot say that the list leaves it out.

On the wire or in the schema: New derived member `TaskCard.inTaskList` (`boolean`, not null, owner server, no column).
It is guarded in `TaskUpsertRequest` and `HeartbeatRequest`. Counts: 424 fields (312 new), `TaskCard` 34 members,
guarded lists 28 and 30. No new event name, route, error code or column. New behaviour on the stream: a `task` event
with `inTaskList` false makes a client remove the card, and the end of a listing period publishes one such event.

### XS-2 · nit, default

Only a hold of scope `task` on the card lists a card on the default branch. A repo or fleet hold alone does not list
it.

Why: The product spec and the cards are silent. With the wide reading every freeze brings each card of `main` back
onto the board, publishes it in the burst of stream.md 2.5, and the release takes it away again, while the freeze
banner already shows the hold. The narrow reading keeps the board as it is, matches the wording of spec.md 1445, and
is the smaller change: one phrase in two rows.

Other choice: Every hold in force over the card lists it, so each freeze shows the cards of `main` with their strip
until the release.

On the wire or in the schema: None in shape. It fixes which cards the snapshot and the task list hold: a repo or fleet
hold does not list a card on the default branch.

### XS-3 · blocking

A hold of scope `repo` or `fleet` records one timeline event of scope `task` for each covered task that is not
finished, and so does its release. It records no event of its own scope, and no V1 task records an event of scope
`fleet`. spec.md 7.7 changes. stream.md 2.5 keeps 601 and says which tasks and cards it counts.

Why: The product spec does not say how a freeze is recorded. Card M2-14 is the writer and tests the count: N timeline
events for N tasks that are not finished. It breaks no decision record, so it decides. Resolutions weighed: (a) Both
kinds, N task events and one fleet event. That is 602 events, against the count that M2-14 asserts, and it stores a
row that no route and no view reads. (b) The reading of spec.md, one fleet event only. Then no task timeline shows the
freeze, because the timeline route returns events of scope `task` only, and the test of M2-14 fails. (c) The chosen
one changes one cell of spec.md and one paragraph of stream.md and no schema: the store allows both.

Other choice: Record one event of scope `fleet` beside the task events, so the freeze itself has a row; stream.md 2.5
then counts 602 and card M2-14 changes its count.

On the wire or in the schema: No shape or schema change. The meaning of `TimelineEvent.scope` changes in spec.md 7.7:
a repo or fleet hold is recorded as events of scope `task`, and V1 records no event of scope `fleet`. The enum value
stays.

### XS-4 · important, default

For the stream a hook event is a heartbeat. A hook event that changes nothing on its card but times and activity is
published as a `task` event, coalesced like a heartbeat: at most one per second for a task. Every other change still
goes out at once. lifecycle.md 6.4 says that its table speaks of `ApplyLifecycle` only.

Why: The product spec decides. L312 calls the report of a hook a heartbeat, and L415 shows the heartbeat age on the
card and colours it when it is old. Resolutions weighed: (a) Publish nothing, the old default. The age then grows on
an open page while the agent works, and the page shows a working agent as stale. (b) Publish at once, the reading of
the session row. Each tool call then sends a full card. (c) Coalesce, the chosen one. It is what M0-30 already builds
for heartbeats, so it needs no new mechanism, and an open page is at most one second behind.

Other choice: Publish nothing for a hook event that only moves times, so the heartbeat age and the time of the last
check on an open page move only with the next other event of the card.

On the wire or in the schema: No shape change. Publishing changes: a hook event that changes only times and activity
publishes a coalesced `task` event. The default 'A new `lastCheckedAt` waits for the next event of the card' is
replaced.

### XS-5 · important

The publish table gets a row for a session that moves to another card: `task` of the card it left, then `task` of the
card it joined.

On the wire or in the schema: None in shape. One more row of the publish table; the general rule 'each affected card
once' already asked for it.

### XS-6 · important

The publish table gets a row for a repeated `repo add` that changes the path, the default branch or the GitHub
identity: `repo`, then `task` for every task of the repository when the default branch changed. With the filter of 3.2
the cards that enter the list are sent with `inTaskList` true and those that leave it with false.

On the wire or in the schema: None in shape. One more row of the publish table.

### XS-7 · important

The store spec describes the final form of the function in six steps. The function of the caller names what it changed
and the affected tasks. Before the commit the function reads on the reader which affected cards the list holds. It
commits. It then reads the entities and the cards, leaves out what stream.md 3.2 leaves out, and publishes. One
sentence keeps the M0 form for the time before M1-49.

On the wire or in the schema: None. The function is internal to the daemon; no wire or schema change.

### XS-8 · nit

stream.md 3.3 says what the grid says: a removed worktree cancels a card that is queued or working and leaves every
other card in its stage, and no card row is deleted except by a purge.

### XS-9 · important

One paragraph under the publish table: whatever row applies, `metrics` follows when a figure of `FleetMetrics`
changed, and it names the writes besides a merge and a spend report that can change a figure.

On the wire or in the schema: None in shape. It states when the existing `metrics` event is published.

### XS-10 · important, default

`TaskCard.pullRequest` is stored and keeps its last value while the GitHub collector fails. It is null only when no
pull request is known. A client marks it as last known while `RepoHealth.localOnly` of its repository is true. No
member of a card is derived from `localOnly`, so the health row of stream.md stays as it is.

Why: The product spec speaks of the checks only, and card M1-24 tests that half. For the pull request, card M1-23
tests that the attached facts are kept, and spec.md 4.4 counts the member as stored. Null in local-only mode would
make it a derived member: each change of `localOnly` would have to publish every card of the repository, and a card in
review would lose its link at each failed poll and get it back at the next good one. Keeping the value and marking it
from the health entity, which is already published, keeps the screen truthful with no new event and no new member.

Other choice: Make `pullRequest` null while the repository is local-only, name it as derived in spec.md 4.4, and
publish every card of the repository when `localOnly` changes.

On the wire or in the schema: No shape change. The meaning of `TaskCard.pullRequest` changes: it is no longer null
because the repository is local-only.

### XS-11 · nit

The row of spec.md 4.4 names every input: recorded merges, spend events, the daily budgets and the resolved merge
reviews, and what decides whether a merge figure is known.

### XS-12 · nit

The head of `FleetMetrics` in spec.md says that the metrics route takes a `repoId`, that every figure then covers that
repository alone and `repoDays` holds its rows only, and that the snapshot and the `metrics` event always carry the
figures over all repositories.

On the wire or in the schema: None. The text states the behaviour that routes.md 3.3 already fixes.

### XS-13 · important

The table of routes.md section 8 lists seven settings. It adds the daily budget of a repository, the window of the
enforcement badge and the display name of a repository. The question to the owner stays, and one sentence says that a
new member of `RepoPolicyRequest` is a breaking change after the freeze.

### XR-1 · blocking

The task match wins. Rows 3 and 5 of lifecycle.md say that a caller with a credential gets `FORBIDDEN`. The validation
error of row 3 and the not-found code of row 5 stay for a request that passes the task match. routes.md says that step
8 reads the body alone and that a refusal that needs a stored value comes from the handler, after the task match.

Why: Weighed two. (a) `FORBIDDEN` first: card M2-05 tests the forbidden code against the task in the path or the body,
routes.md has it as a default for every task id (line 105, and two rows of its section 9), and no card tests the 422
of row 3. (b) Exempt the upsert so that the 422 of row 3 wins: it breaks that default, tells a runner that the other
task exists, and puts a store lookup into step 8, which routes.md says speaks about the body alone. (a) needs no new
default and no wire change.

Other choice: routes.md 2.2 exempts the upsert, so that a known client key with the id of another task answers 422 on
`taskId` before the task match.

On the wire or in the schema: none. No code, member or status changes. One request that had two answers now has one:
403 before 422.

### XR-2 · important

spec.md follows routes.md, the store spec and the card: a repeat returns the escalation that exists for the key,
whatever its status is.

On the wire or in the schema: none. spec.md takes the meaning that routes.md and the store already have.

### XR-3 · important

No new code now. routes.md states the rule in the upsert row of 3.4 (refused, another try allowed, never
`REPO_NOT_REGISTERED`, nothing stored) and hands the name of the code to M2-01 in section 10. lifecycle.md adds the
same point to its M2-01 row.

Other choice: Add a 503 code now, for example `WORKTREES_UNREADABLE`, to `ErrorCode`, the code table, the upsert row
and the list of answers that are never stored.

On the wire or in the schema: none now. When M2-01 names the code, these change: the `ErrorCode` enum in routes.md 6.1
(26 values become 27), the code table of section 5, the upsert row of the route table in 3.1, the list of answers of
500 and above in 2.4 if its status is one of them, and the test of M2-06.

### XR-4 · important

routes.md takes the exception in three places: the M2-71 row of 5.4, the note of `PreconditionReason`, and a new row
for the route in 3.4. lifecycle.md names the exception in its hand-over to M0-11.

On the wire or in the schema: none. No code or enum value changes; `escalation_open` keeps its name and gets its
exception.

### XR-5 · important

routes.md section 4 says how the envelope is typed: `ErrorEnvelope` with the two members for a code without extra
members, and one type for each code with extra members, named after the code. An answer has the members of its own
code and none of another. stream.md names the error envelope as the one exception to its sentence. `reason` keeps its
name.

Other choice: Rename the member of `PRECONDITION_REFUSED` to `condition`, so that `reason` is always a text.

On the wire or in the schema: No body on the wire changes. The contract gains type names: `ErrorEnvelope`, the name
that the cards of M0-21 and M0-28 already use, and one type for each of the 11 codes with extra members
(`VALIDATION_FAILED`, `HEAD_SHA_MISMATCH`, `ESCALATION_NOT_OPEN`, `ESCALATION_NOT_RESOLVABLE`, `MERGE_GATE_BLOCKED`,
`SCOPE_FROZEN`, `CONTROL_SEQUENCE_STALE`, `ACTION_NOT_SUPPORTED`, `PRECONDITION_REFUSED`, `REPO_NOT_REGISTERED`,
`PAYLOAD_TOO_LARGE`): 12 registered types. The count in spec.md line 44, '67 v1 types', is the number of type headings
in spec.md sections 7 and 8 (counted: 67) and does not change. routes.md states no count of its types.

### XR-6 · important, default

Default: while the worktree of a card is gone, its merge review cannot be approved or overridden. A try that passes
the earlier checks answers `HEAD_UNREADABLE` until the worktree is listed again. `reject` and the end of the pull
request still close the review. routes.md says so in 3.4, in the code table, in 2.4, in its list of defaults and in
the hand-over to M2-01. lifecycle.md says it where it keeps the card in review.

Why: The product spec is silent. The cards of M2-11 and M2-12 test the refusal for a HEAD that cannot be read and want
all three commits equal; no card tests an approval without a HEAD. Without a worktree the diff routes have nothing to
show, so an approval would confirm a commit that the screen cannot show. The default keeps the guarantee and changes
no code.

Other choice: For a review that is pinned to a pull request head, only the first comparison applies when the card has
no worktree, so the operator can approve without a local HEAD.

On the wire or in the schema: No new code, member or status. The trigger text of `HEAD_UNREADABLE` now names a
worktree that is gone, and section 2.4 no longer calls such a status a matter of one moment. The answer is still never
stored under its key.

### XR-7 · blocking, default

The set that counts is the set of cards. lifecycle.md drops 'the shared paths' from the rule and names the choice as a
default. The store spec says that the column holds the cards and that a change of the paths alone records no event.

Why: Weighed two. (a) Narrow lifecycle.md to the set of cards: the store, stream.md and the card of M1-21 already work
on task ids, the card and the badge show the same overlap, and no V1 view shows the shared paths. (b) Store the shared
paths with the event: a column or a JSON value in migration 0002, a rule for paths that are not valid UTF-8 and for a
set cut at its cap, and an event on each card whenever one more file overlaps, which fills the timeline. Neither loses
data that a V1 screen shows. (a) is the smaller change and leaves the three other documents as they are.

Other choice: The store keeps the shared paths of the last event beside the cards, and a change of the paths alone
records an event on each card.

On the wire or in the schema: none. No member, event or column changes. The rule of lifecycle.md for how often
`lock_conflict` is recorded is narrowed to what the store and the card of M1-21 already do.

### XR-8 · blocking, default

The store keeps what each runner declared for each session: two nullable columns in `sessions`, `declared_agent_id`
and `declared_agent_role`. The read model takes the harness, the agent id and the agent role from the session that
SE-5 picks, and from `tasks` only for a card without an attached session. A null `agentId` or `agentRole` in an upsert
leaves what the same client key declared before, and a new session of a client key starts with the values of the
session before it.

Why: Weighed three. (a) Two columns in `sessions`: SE-5, spec.md line 932 and D-06 as the card of M1-08 states it all
say that the latest session supplies the agent. Migration 0002 is not built yet, so the columns cost nothing now and
cannot be added to that migration later. (b) Keep the schema and let SE-5 say that id and role are those of the last
report: no column, but the card can show the id of a runner that has ended beside the harness of a live one, and one
runner's declaration overwrites another's and is lost. (c) Keep the values on `tasks` as a cache that the writers
maintain: it needs the same values per session to rebuild the cache when a session ends, and more write rules. (a)
keeps the screen truthful and the declared data whole. The null rule follows the client key, so 'Null leaves the
stored value' stays true for one runner and no longer means the value of another.

Other choice: No new column: SE-5 says that `agentId` and `agentRole` are those of the last upsert on the card,
whichever session supplies the harness.

On the wire or in the schema: Schema: two nullable TEXT columns in `sessions`, in migration 0002, which is not built
yet. Wire: no member, type or enum changes, so the counts in spec.md line 44 and the examples of section 15 stay. The
meaning of a null `agentId` or `agentRole` in `TaskUpsertRequest` changes from the stored value of the card to the
value that the same client key declared before.

### XR-9 · important

The store spec follows the wire contract. `FreezeState.sequence` changes only at a hold change. `Control.sequence`
also takes the value of the counter when a card is created under a repo or fleet hold, together with
`control_requested_at`, in one transaction with the command that M2-14 queues. The row `Control` of 7.4 and a
follow-up row for M2-14 say who writes it.

On the wire or in the schema: none. The store follows section 7.4 of the wire contract; no column changes.

### XR-10 · important

The store spec says what the column is compared for: a merge, a close, a reopening and a pull request that is new to
the card are each sent once. `pull_request_opened` for a card that is not finished follows the stored stage.

### XR-11 · important

The list of the steps of an escalation gets one more step, moving the pin of an open merge review, which writes
`expected_head_sha`.

### XR-12 · important, default

Default: a `toolCallId` needs a `harnessSessionId`. Without one the open is refused with the validation error that
names `harnessSessionId`. spec.md says so at both members and in its list of defaults. The store spec says that its
check therefore refuses no valid request.

Why: The product spec and the cards are silent on a tool call without a session. Refusing keeps stored data whole and
needs nothing else. The other reading, null means the session of the runner's client key, stores a session that the
runner did not name. The key of an open is also not the client key of the upsert, so that reading needs the credential
rules that M2-01 has not written yet.

Other choice: A null `harnessSessionId` beside a `toolCallId` means the session that the runner's client key named
last, as in a heartbeat.

On the wire or in the schema: A new validation rule for `EscalationOpenRequest`: a `toolCallId` without a
`harnessSessionId` is `VALIDATION_FAILED` on `harnessSessionId`. No member, type, code or count changes, and the
example in spec.md section 15 stays valid.

### XR-13 · nit

The opening sentence says at once which refusals it covers, a request that names something with the form of an id, and
that the key is stored only where the request has one. The paragraph after the table says that an acknowledgement has
no key.

### XR-14 · nit

The sentence is limited to a command that names a hold. An acknowledgement of a `resume` without a hold writes the
`control_*` columns alone.

## What changed on the wire and in the schema

- `TaskCard.inTaskList`, a new derived boolean (XS-1). The contract has 67 types with 424 fields, 312 of them new. The
  guarded lists of the upsert and of the heartbeat have 28 and 30 members.
- `sessions.declared_agent_id` and `sessions.declared_agent_role`, two new columns of migration 0002 that can be null
  (XR-8). No other line of the SQL changed.
- Each error code with extra members has a type of its own, named after the code (XR-5).
- New behaviour without a new shape. A `task` event with `inTaskList` false removes the card at the client, and the
  end of a listing period publishes one (XS-1). A hook event that moves only times is published like a heartbeat
  (XS-4). A hold of scope `repo` or `fleet` records one timeline event for each covered task and none of its own scope
  (XS-3). `TaskCard.pullRequest` keeps its last value while the GitHub collector fails (XS-10). An upsert with the
  credential of a client key and the id of another task gets `FORBIDDEN` (XR-1). An open awaiting-input item does not
  refuse "mark done" (XR-4). A merge review of a card whose worktree is gone answers `HEAD_UNREADABLE` to an approval
  and to an override (XR-6). A change of the shared paths alone records no `lock_conflict` (XR-7). An escalation open
  with a `toolCallId` and no `harnessSessionId` is a validation error (XR-12).
- Nothing else was added: 37 routes, 26 error codes and 47 enums, as before.
- `routes.md` section 8 lists seven settings that no V1 route changes, where it listed four (XS-13).
- The lists of defaults now: `spec.md` section 13.2 has 31 rows (28 before), `routes.md` section 9 has 29 (28),
  `stream.md` section 6 has 12 (10), `lifecycle.md` section 12 has 22 (21), and section 9.2 of the store spec has 35
  (34).

## Checks

2026-12-27 02:05 PST, on the files of this branch. The scripts are in the session's scratch directory, as for the
tasks that wrote them.

| Check | Result |
|---|---|
| The script of M0-10, on the contract | 29 of 29 checks pass; 67 types, 424 fields, 47 enums, 108 spec fields |
| The script of M0-11, on the routes and the stream | 21 of 21 checks pass; 37 routes, 26 codes, 11 own types |
| The script of M0-12, on the lifecycle tables, in a copy that looks up a cited section of `routes.md` in `routes.md` | 15 of 15. The original gives 14 of 15, because it reads "`routes.md` section 2.2" as a section of `lifecycle.md`. |
| The four scripts of M0-13, on the store. They load the SQL in SQLite 3.54.1. The fourth compares every code block with `2c7a4e1`, and its copy expects the two new columns and nothing else. | 21 of 21, 14 of 14, 8 of 8 and 9 of 9. The original fourth gives 8 of 9. |
| A script of this round: each citation of a section of one of the five documents names a heading that exists | 127 citations, 0 without a heading |
| The four checks of `docs/adr/README.md` | Print nothing |
| Links, and a scan for paths of a machine, addresses and tokens, over 42 files: each spec, each task note and each decision record | No link is broken, and nothing was found in a line of this change. See ruling 4. |
| `git diff --check` | Prints nothing |
| The second checker's own script: the 97 decided edits applied to the files of `1d4a1ab` and compared with the files of the branch | 85 quotes replaced and 12 insertions found once each. What remained outside them was named and read: one row of section 6.3 of the store spec, and the texts of the closing step. |
| `make fmt-check`, `make test`, `make test-nocgo` | Exit 0; no Go file changed |

## Rulings of the orchestrating session

1. **Notes of earlier tasks stay as dated records.** The first check found that the editors had also changed three
   task notes. The closing step took those changes back, except for what a decision or a check script names: in
   `tasks/M0-11/todo.md` the list of settings for the gate (seven, XS-13), and in `tasks/M0-13/todo.md` one dated
   paragraph and the count of the defaults of section 9.2, which a check script compares with the spec. So three
   earlier notes describe the documents as they were on their date. `tasks/M0-10/todo.md` counts 423 fields and 28
   defaults. `tasks/M0-11/todo.md` says in the table of its final verification that a card which drops out of the list
   gets no event and stays until the next snapshot, and below it that a link to such a card shows "Task not found";
   XS-1 replaces both. The follow-up table of `tasks/M0-13/todo.md` lacks what section 12 of the store spec gained for
   M1-06, M1-08, M1-09 with M1-30, M2-06 and M2-14.
2. **D-2, applied.** Section 1.2 of the store spec now names M1-49, which takes steps 4 and 6 of the write path
   (section 7.3). The second checker worded the sentence.
3. **The decision record of the stream.** Decision 3 of ADR-0005 now says that a client removes a card that says that
   the task list leaves it out. The first checker worded the line, and the closing step had left it as optional. The
   record keeps 80 lines. Decision 7 is unchanged: it limits heartbeat and spend changes to one per second.
   `stream.md` section 2.4 now limits a third kind of write too, a hook event that moves only times, which the
   verifier read as a heartbeat in the sense of the record (open point 8).
4. **D-1, the scan.** The scan for values that must not be committed reports six lines of section 15 of `spec.md`,
   before this change and after it: five example paths in the home directory of a user `dev`, and one address in the
   domain `example.com`. No machine and no person has these values, and none of the lines is in the diff. The scan now
   counts such values as examples: a home directory of the user `dev`, and an address in a domain that is reserved for
   examples. It still reports every other path and address. Over all 42 files it shows seven older hits on five lines,
   which were read and accepted: temporary paths in `tasks/foundation-ci/spec.md` and in the notes of M0-01, M0-45 and
   M1-13. Two of the lines name the scratch directory of the session that ran the task.
5. **D-3, the counts for the gate card.** The follow-ups of the decisions give each count after one group alone. The
   list below has the counts after both groups.
6. **Two check scripts were copied and changed.** The lifecycle script looks up "`routes.md` section N" in
   `routes.md`. The fourth store script expects the SQL of `2c7a4e1` with the two columns of XR-8. The session read
   both differences line by line. Neither copy accepts anything that its original refuses, apart from those two
   decided changes.

## Open points

Found by the verifiers while they read, and outside their findings. They are given in the verifiers' words, so "I" is
a verifier. No document was changed for them. Line numbers are those of `1d4a1ab`. The second round takes them up.

1. spec.md line 734 ('`merged` ... `not_applicable` for a repository in local-only mode') against card M1-29 line 13
   ('A repo without a GitHub identity reports "not applicable" for the merge figures. While `gh` is unavailable
   (M1-25) ... they are unknown') and spec.md 875, where local-only means that `github.state` is not `ok`.
   'Local-only' is used in two senses. No finding of this group names it.
2. Store spec 1457-1460 and its default row at line 1666 ('A repeated `repo add` writes path, default branch and
   GitHub identity again, and nothing else') against card M1-17 line 4 ('a repeat changes nothing'), routes.md 243
   ('answers 200 with the existing `Repo` and adds no row'), lifecycle.md 89 (RI-1, 'adds no row and returns the
   existing repository') and spec.md 778 ('detected at registration'). The row that XS-6 adds to stream.md assumes
   that the store default stands; it goes if the owner decides that a repeat changes nothing.
3. spec.md lines 2261-2262 ('The card has the default title, and no step or action, because a hook session reports
   none.') against card M2-46 line 13 ('PostToolUse and PostToolUseFailure update the card's current step, last action
   and touched paths through ingest') and product spec L312. The new row of XS-4 says 'where the hook reports them'
   and holds under both.
4. stream.md 2.5 (lines 77-80): the figure 601 counts 200 tasks that are not finished. No document says whether a repo
   or fleet hold covers, and so changes, a finished card. If it does, each finished card that the list still holds
   adds a `task` event, and a store with many such cards can pass 1024 at a fleet freeze.
5. lifecycle.md 450 (turn table, the row `heartbeat` gives `running`) with stream.md 125 and 126: a heartbeat that
   changes the turn matches the coalesced heartbeat row and the lifecycle row that goes out at once. stream.md does
   not say which applies.
6. routes.md 228: the escalation list holds those 'closed in the last 24 hours'. Such an escalation can name a task
   whose card the list leaves out, so its row in the Inbox can have no card in the store. No document says what the
   row shows then.
7. stream.md 277 ('"No cap" when no repository has a daily cap') against stream.md 279 (an unknown figure is shown
   'with the reason of the server') and spec.md 722 (`dailyCap` is `unknown` when every budget is null). Which of the
   two the header shows is not said. The new row of XS-13 repeats 'No cap' from line 277.
8. ADR-0005 decision 7, line 38 ('Heartbeat and spend changes of one task go out at most once per second. Every other
   change goes out at once.'). After XS-4, stream.md 2.4 names three kinds of coalesced write. I read a hook event
   that only moves `lastHeartbeatAt` as a heartbeat change in the sense of the record and left the line, also because
   the record has exactly 80 lines. The owner may want the line to name hook events.
9. The check script of M0-12 cannot check a reference from lifecycle.md to a section of stream.md: it reads every
   'section N' without a `spec.md` before it as a section of lifecycle.md. So the two new sentences of lifecycle.md
   (XS-1 and XS-4) name `stream.md` without a section number. If the script is changed, they can name sections 3.3 and
   3.2.
10. tasks/wire-contract-v1/routes.md line 254 (row `POST /tasks/{id}/merge-review`): '`HEAD_UNREADABLE` is the last
    refusal, as on the resolve route.' Line 253, the resolve route, puts two refusals after it: '`HEAD_UNREADABLE`,
    HEAD against the pin, and last `MERGE_GATE_BLOCKED`'. No finding names this.
11. tasks/wire-contract-v1/routes.md lines 51-52 (step 9): 'The task match, when the task is known only now: from the
    body (`/tasks/upsert`, `/escalations`)'. With a null `taskId` (rows 2 and 6 of lifecycle.md section 3.2) the body
    names no task, and no document says what the match compares then. Card M2-06 says only: 'A repeat with the same
    client key must present it and is refused without it', and names no code for that refusal.
12. tasks/wire-contract-v1/lifecycle.md line 179 (SE-5): 'When every session has moved away, the card keeps the values
    of the last one. The agent is null and the harness `unmanaged` only when none ever attached.' Card M1-08
    (tasks/v1-plan/cards-M1.md): 'A card for a task with no session has a null agent'. A task whose sessions all moved
    away has no session row, so the two give different cards. XR-8 follows SE-5. No document says how the read model
    knows that a session ever attached.
13. tasks/wire-contract-v1/spec.md line 1108: a task created under a repo or fleet hold takes 'the value of the
    counter at its creation'. Store spec lines 1179-1181: each start raises the counter above every earlier value, and
    `FreezeState.sequence` changes only at a hold change. After a restart a new card under a standing hold therefore
    has a `Control.sequence` far above `FreezeState.sequence`. This is not a contradiction by itself; I did not check
    which requests compare the two.
14. tasks/store-schema-v1/spec.md lines 902 and 918: M2-10 stores the audit row of a refusal whose target does not
    exist, and the audit of the fourth case 'is for the control-plane spec (M2-01) to define'. No document says that a
    refused acknowledgement, an ingest route of card M2-16, passes through M2-10 or is audited at all. XR-13 keeps the
    words of the store spec on the audit row and settles only the key.
15. tasks/wire-contract-v1/spec.md line 1548 (`EscalationOpenRequest.harnessSessionId`, 'The session that asks.'): no
    document says what an open does when it names a session that no upsert and no hook event recorded. lifecycle.md
    SE-8 (line 182) settles this for the heartbeat only.
16. tasks/wire-contract-v1/routes.md line 288: 'One function writes the envelope (M0-28), and one table holds the
    status of each code (M1-03).' Card M1-03: 'one writer per shape'. With one type per code (XR-5) the two can be
    read as one generic writer or as twelve. No finding names it.
17. tasks/wire-contract-v1/routes.md line 254, the merge review of a repository without GitHub: I did not look at
    whether such a review, and its card, survive the removal of the worktree. The default of XR-6 speaks of a card in
    review (lifecycle.md line 367).

## Not checked

- Nobody read all five documents from start to end after the change. Each verifier read the parts that its findings
  touch, and the second checker read the changed places and applied the 97 edits again with a script of its own.
- The product spec beyond the lines that the decisions cite: L312, L344, L351, L360, L406, L415, L437 and L460.
- The plan cards beyond the ones that the decisions name. No full pass looked for a test name that asserts the
  opposite of a decision. The card follow-ups have no test: they are sentences for the plan upkeep.
- The change against the collectors spec and the security baseline, apart from keyword searches. That is the second
  round.
- The SQL ran only in the `sqlite3` command line tool, through the four store scripts. There is no Go code to run it.
- Decision records other than ADR-0004 and ADR-0005. ADR-0006 and ADR-0007 were searched for a few words. ADR-0007 was
  not read for what it says about approving a review after the worktree is removed (XR-6).
- XR-8: that every hook event which attaches a session also writes the agent report of the card. It was taken from the
  table of the store spec and not checked against the cards of M2-45 and M2-46.
- XR-5: the codes with extra members come from the member table of `routes.md` section 5.1. The rows of
  `VALIDATION_FAILED` and `PAYLOAD_TOO_LARGE` were not read again in that step.
- Not settled by reading: whether the simulator sets a daily budget, which members a hook event reports (spike S1),
  and whether M3-10 adds a way to set the daily budget.
- The check scripts as a whole. They were read in the parts that this change depends on.
- The rendered Markdown was not viewed.
- The two lines that the orchestrating session changed after the second check (rulings 2 and 3) were read by no second
  agent. Every check above ran after them, and the second round reads both files again.

## Follow-ups for the plan cards

Nothing under `tasks/v1-plan/` was changed. Each line names its task first and the decision it comes from last. The
sentences are the verifiers'.

- M1-01: add `inTaskList` (boolean) as the last member of `TaskCard` in the Go types, the TypeScript types and the
  golden fixtures; the guard lists of `TaskUpsertRequest` and `HeartbeatRequest` have 28 and 30 members. (XS-1)
- M1-08: the read model sets `inTaskList` by the list rule of `lifecycle.md` section 9.2 on the injected clock; the
  snapshot and the task list hold only cards with true. (XS-1)
- M1-27: `GET /api/v1/tasks/{id}` returns a stored card that the list leaves out, with `inTaskList` false; add a test
  for it. (XS-1)
- M1-49, line 13: 'The last change of a card that drops out is still published, and so is a card that comes back.'
  becomes 'The change that takes a card out is published with `inTaskList` false, and a card that comes back with
  true.' Add: one publish through the commit function, on the injected clock, when the listing period of a finished
  card ends, with a test. Line 30 loses 'apart from a card that the list has left out meanwhile (`stream.md`, section
  3.3)'. (XS-1)
- M0-38 and M1-34: a `task` event whose card has `inTaskList` false removes the card with that id from the store and
  adds none; add a test. (XS-1)
- M1-38: a card fetched by its id with `inTaskList` false is not put into the store; the drawer shows it with the time
  of the read and a note that the task list leaves it out, and no control. When a later `task` event adds the card to
  the store, the drawer shows the card of the store. (XS-1)
- M2-31, M2-32, M2-71: no control is offered on a card that the drawer read by its id while the task list leaves it
  out. (XS-1)
- M2-26, M2-29: a pending control ends when its card arrives with `inTaskList` false. (XS-1)
- M2-62: its question whether `stream.md` defines removals is answered by section 3.3: a card that leaves the list is
  sent once more, and a purge ends the streams. (XS-1)
- M1-08: a hold of scope `repo` or `fleet` does not list a card on the default branch; only a hold of scope `task` on
  it does. Add a case to the test of the list query. (XS-2)
- M1-01, line 36: 'A fleet freeze needs an event with no task.' becomes 'The shape allows an event with no task. V1
  records none of scope `fleet`: a freeze is recorded for each covered task (M2-14).' (XS-3)
- M2-14: say that the timeline events of `Apply` and `Release` have scope `task`, and that no event of scope `repo` or
  `fleet` is recorded. (XS-3)
- M2-45 and M2-46: a hook event that changes nothing on its card but times and activity is handed to the commit
  function as a heartbeat, so that it is coalesced (`stream.md` section 2.4). (XS-4)
- M2-51, line 14: 'the card is published only when the value changes' speaks of the badge; add that the hook event
  itself is published like a heartbeat (`stream.md` section 3.2). (XS-4)
- M0-30: the coalescing rule covers three kinds of write: a heartbeat, a spend report, and a hook event that only
  moves times and activity. (XS-4)
- M1-49: the publish table has a new row for hook events, and the session row excludes a change of `lastEventAt`
  alone. (XS-4)
- M2-45: a session that moves to another card names both cards to the commit function, the card it left first; add a
  test that both are published. (XS-5)
- M1-18: the same for a worktree that changes its branch (TI-6). (XS-5)
- M1-17: a repeated `repo add` that changes the default branch names every task of the repository to the commit
  function. Its risk line 'a repeat changes nothing' waits for the decision named in the open point. (XS-6)
- M1-49: the publish table has the new row. (XS-6)
- M0-32: its sentence 'publishes the events that function returned' stays as the M0 form; add that M1-49 changes what
  the function takes from the caller: the names of the changed entities and of the affected tasks. (XS-7)
- M1-49, line 13: 'So the publisher reads before the write whether each affected card is listed.' becomes 'So the
  publisher reads on the reader handle, before the commit, whether each affected card was listed (store spec section
  7.3, step 4).' (XS-7)
- M1-29, line 15: 'It also computes again when the broker delivers a merge, spend or repo event' becomes 'It also
  computes again when the broker delivers a merge, spend, repo, repo health or escalation event'. (XS-9)
- M2-13: add a test that resolving a merge review leads to a `metrics` event. (XS-9)
- M1-36 or M1-39: the card and the proof tab mark the pull request as last known while `RepoHealth.localOnly` of its
  repository is true. (XS-10)
- M1-29: with `repoId` the route computes every figure over that repository alone and returns only its rows in
  `repoDays`; add a test. (XS-12)
- M2-06: a repeated upsert whose body names another task than the card of its client key gets `FORBIDDEN` from the
  task match; the validation error of row 3 (`lifecycle.md` section 3.2) is tested at the ingest service, for a
  request that passes the task match. (XR-1)
- M2-05: the table test of the task match covers the upsert row with a known client key and the id of another task in
  the body. (XR-1)
- M0-21: `ErrorEnvelope` has `error` and `message` only; each code with extra members has a registered type of its
  own, named as `routes.md` section 4 says (for example `HeadShaMismatchError`), with the two members and its own.
  (XR-5)
- M1-03: one registered type and one writer for each code with extra members; the table test asserts that an answer
  has every member of its code and no member of another code. (XR-5)
- M0-28: the answer for a payload that is too large has the type of its code (`PayloadTooLargeError`); it still
  decodes as `ErrorEnvelope` for the two members. (XR-5)
- M2-01: the area spec says whether a merge review of a card whose worktree is gone still offers `approve` and
  `override`, which answer `HEAD_UNREADABLE` (`routes.md` section 3.4). (XR-6)
- M2-11: a test for a card in review whose worktree is gone, for example
  `should_refuse_and_record_no_resolution_when_the_worktree_is_gone`. (XR-6)
- M1-21: the conflict set of a task is the set of conflicting task ids; a pass in which only the shared paths changed
  records no event. Test: `should_record_no_timeline_event_when_only_the_shared_paths_change`. (XR-7)
- M1-06: the `sessions` table has `declared_agent_id` and `declared_agent_role` (store spec section 5.4). (XR-8)
- M1-08: the harness, the agent id and the agent role of a card come from the session that SE-5 picks, and from
  `tasks` only when no session is attached. Test: a live older runner session beside an ended newer one shows the
  harness, id and role of the live one. (XR-8)
- M1-09: `UpsertSession` takes the declared agent id and role of a session. (XR-8)
- M1-30: the simulator gives each of its sessions a declared agent id and role; without them its cards show no agent
  id. (XR-8)
- M2-06: an upsert writes `agentId` and `agentRole` to the session it names; a new session of the client key starts
  with the values of the session before it; a null never takes the value of another runner. Test with two runners on
  one card. (XR-8)
- M2-14: `should_queue_a_command_when_a_task_is_created_under_a_fleet_hold` also asserts that the new card has the
  value of the control counter as its `Control.sequence` and the time of its creation as `Control.requestedAt`. (XR-9)
- M1-02: the validation of `EscalationOpenRequest` refuses a `toolCallId` without a `harnessSessionId` and names
  `harnessSessionId`. Test: `should_reject_escalation_open_when_tool_call_id_has_no_session_id`. (XR-12)
- M2-07: an open that names a tool call and no session never reaches the store; the route test expects the validation
  error. (XR-12)
- M2-16: an acknowledgement of a `resume` command without a hold writes the `control_*` columns of the task and no row
  in `hold_acks`. (XR-14)

For the card of gate M0-18, seven follow-ups in one, with the counts after both groups:

- `tasks/wire-contract-v1/spec.md` rests on 31 defaults (its section 13.2). Three are new: `TaskCard.inTaskList`
  (XS-1), the pull request that a card keeps while the GitHub collector fails (XS-10), and that a tool call id needs
  its session (XR-12).
- The bullet from M0-11 names the 29 defaults in section 9 of `routes.md` and the 12 in section 6 of `stream.md`, and
  the seven settings that no V1 route changes (section 8 of `routes.md`): the operator's GitHub logins, a repository's
  own required checks, its daily budget, the thresholds for stale and offline, the window of the enforcement badge,
  the display name of a repository, and removing a repository.
- The bullet from M0-12 names two more defaults beside ADR-0007: a change of the shared paths alone records no
  `lock_conflict` (XR-7, `lifecycle.md` section 12, now 22 rows), and while the worktree of a card in review is gone,
  its merge review cannot be approved or overridden (XR-6, `routes.md` section 9).
- A bullet for M0-13 names the 35 defaults of section 9.2 of the store spec. One is new: what a runner declares as its
  agent id and role is stored for each session, and the card shows the identity of the session that SE-5 picks (XR-8).
- Among the defaults that change what a person meets, the gate text names `TaskCard.inTaskList` and the kept pull
  request.

## Last verified state

2026-12-27 02:05 PST, on the files of this branch: the table under "Checks". Not verified: everything under "Not
checked". No test exists for a statement of these documents beyond the scripts named there, and no Go or TypeScript
code reads them yet.

## Open decisions

For the owner at gate M0-18:

- XS-1. A card says with `inTaskList` whether the task list holds it, and a card that leaves the list is sent once
  more with the value false. Other choice: a removal event.
- XS-2. Only a hold of scope `task` lists a card on the default branch. Other choice: every hold in force over the
  card lists it.
- XS-4. A hook event that moves only times is published like a heartbeat, at most one card a second for a task. Other
  choice: publish nothing for it.
- XS-10. A card keeps its last pull request while the GitHub collector fails, and the client marks it as last known.
  Other choice: the member is null in local-only mode.
- XR-6. While the worktree of a card in review is gone, its merge review cannot be approved or overridden. Other
  choice: an approval against the pull request head alone.
- XR-7. A change of the shared paths alone records no `lock_conflict`. Other choice: the store keeps the paths of the
  last event, and each change of them records one.
- XR-8. What a runner declares as its agent id and role is stored for each session. Other choice: no new column, and
  the card shows the values of the last upsert.
- XR-12. An escalation open that names a tool call must name its session. Other choice: a missing session means the
  session that the runner's client key named last.

Two open points ask for a decision and not for a wording: what `RepoDayMetrics.merged` says while `gh` fails (point
1), and what a repeated `repo add` writes (point 2). The second round proposes a default for each.

## Next action

The merge into `develop` by the orchestrating session. Then the second round, after the security baseline is merged.
It reads the security baseline and the collectors spec against these five documents, the examples of section 15 of
`spec.md` against the types and the store, the SQL against the values of section 14 of `lifecycle.md`, the client
rules of `stream.md`, and each decision record against its spec. It takes up the open points above. The plan upkeep
carries the follow-ups into the cards.
