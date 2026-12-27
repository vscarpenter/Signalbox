# M0-11 · Draft wire contract v1: routes, error codes and the stream protocol

Task notes and hand-off record. The deliverables are `tasks/wire-contract-v1/routes.md`,
`tasks/wire-contract-v1/stream.md` and `docs/adr/0005-snapshot-first-event-stream.md`, with four corrections to
`tasks/wire-contract-v1/spec.md` (section "Corrections" below).

## Risk

Routine. Reason: documentation only. No code, schema, dependency, CI file or settings file changes. The contract
becomes binding only when the owner approves it at gate M0-18, and the high-risk tasks that implement it (M0-21, M0-28,
M0-29, M0-33, M1-03 and the handler tasks) start after that gate.

## Branch and git status recorded before editing

- Worktree: `.claude/worktrees/M0-11` (a linked worktree of the repository).
- Branch: `docs/spec-wire-routes`, cut from `develop` at `7bdd08f`.
- `git status --short --branch` printed `## docs/spec-wire-routes` and nothing else (clean), on 2026-12-26 at 20:42 PST.

## Goal

Write the second and third document of the wire contract v1 area spec: every v1 route with its access class, types, error
codes and body limit, one error envelope with one code table, and the event stream protocol with the states each view has
to show. The security spec (M0-14), the server (M0-28, M0-30, M0-33, M1-03) and the client (M0-38) work from them.

## Scope

1. `routes.md`: route table, access classes, envelope, error code table, list and page types, `Snapshot`, query
   parameters, body limits, the amendments to section 4.2 of the product spec, the defaults, and the note on settings that
   no route changes.
2. `stream.md`: the snapshot-first protocol, event names, keep-alive, the table "stored change, entities published again",
   coalescing, the buffer, the client rules and the UI state inventory.
3. ADR-0005, `Proposed`, for gate M0-18.
4. Corrections to `spec.md`, in a commit of their own.

## Out of scope

- The fields of the request and response types: M0-10. The checks behind each access class, the operator session and the
  socket: M0-14. Resolution rules, pins and hold semantics: M2-01. The answer format of the hook: M2-39.
- `internal/api/routes.go` and `docs/api/routes.md`: M0-28 and M1-03. The broker and the stream client: M0-30, M0-38.
- `POST /api/v1/locks/check` (M3-02), a transcript read (M3-08), an audit run on demand (M3-09).
- The plan (`tasks/v1-plan/`), `AGENTS.md`, `CLAUDE.md`, `.claude/`, the index of `docs/adr/README.md`.

## Plan

- [x] Read the card, the brief, the area spec, sections 4 to 6 of the product spec and the cards of the tasks that use
      these documents.
- [x] Write these notes.
- [x] Write the check script in the session's scratch directory and see it fail.
- [x] Correct `spec.md`, run its checks, commit alone.
- [x] Write `routes.md`, `stream.md` and ADR-0005.
- [x] Run the check script, the commands of the card, the commands of spec section 2.7, the record checks and the Go
      checks.
- [x] Commit, and write the review material.

## Acceptance criteria

1. The route table has every row the card names, with method, path, access class, milestone, request type, response type,
   error codes and body limit.
2. Each of the eight endpoints of product spec section 4.2 (L337 to L344) has its v1 shape or a stated replacement.
3. Every read the UI needs has a row: snapshot, tasks, one task, escalations, repos, metrics, control state, timeline,
   diff, meta.
4. Every error code has one status, a trigger and a named test. The fifteen codes of finding V2-06 are there, and each
   later refusal the card lists has a row or a note.
5. The rules of the card about the hook over TCP, the diff group, the unavailable diff, the write deadline, the standing
   hold, simulate mode and unclean paths are stated.
6. `stream.md` states the protocol of the card, and the state inventory covers the five views and the states of V2-01.
7. Every type a row names exists in `spec.md`, `routes.md` or `stream.md`.
8. The corrections to `spec.md` are made, and its own checks still pass.
9. ADR-0005 passes the four checks of `docs/adr/README.md`.
10. The diff holds no Go or TypeScript file.

## Assumptions

- The defaults of the owner decisions hold, D-09 (a) above all: every route has an access class, the request checks apply
  from the first endpoint, and the operator session arrives in M2.
- A choice that the plan, the review and the product spec leave open is made here and listed as a default, for the owner to
  approve or change at gate M0-18. The lists are section 9 of `routes.md` and section 6 of `stream.md`.

## The checks

A Python script in the session's scratch directory, not part of the repository. It has 21 checks: the rows the card
requires; the form of each row; every named type exists; every request type of `spec.md` section 8 is bound to a row with
the answer that section states; the reads of the UI; the eight product endpoints against the text of their spec lines; one
status, a trigger, a test and typed extra members for each code, and the test name is in the card of its task; the types and
events; the table of stored changes; the state inventory; phrases for the rules of the card; amendment numbers that follow
`spec.md`; every cited task, finding, decision, record, line, section and test exists; examples parse and have the members of
their code; links; no machine path; marked defaults are listed; the correction in `spec.md`. After the review the check of
the defaults also counts them: a section may not have more marks than rows in the list.

What it cannot show: whether a statement is right. I compared the statements with the entity spec and the task cards by
reading. That was my own reading and no independent review.

## Red run

2026-12-26 20:54 PST, before any of the three documents existed and before the correction of `spec.md`: exit 1, `6 of 21
checks pass; 0 routes, 0 codes, 0 own types`. The 15 failures named the missing files, rows, codes, events, views, amendments
and the correction. The 6 passes said nothing yet, because there was no text to check.

First run on the written documents: 15 of 21. Of the six failures, two were the record that was not written yet and the
link to it. The other four were defects of the script: a pattern that ran across line breaks, "product spec section 4.2" read as a section of this document, a
comparison that depended on upper case, and the section that explains the word "default". I corrected the script, not the
documents.

## Green run

2026-12-26 21:02 PST, on the text of the second commit:

| Command | Result |
|---|---|
| The check script | exit 0, `21 of 21 checks pass; 37 routes, 26 codes, 11 own types` |
| The same script on 13 copies, each with one planted fault | 13 of 13 caught. In the first try 12: the check of the defaults did not see the form `**Default.**`. Corrected; it then passed on the documents without a change to them. It looks at whole sections, so I also compared each mark with the tables by hand. |
| The verification commands of the card | All as the card expects: files present, no path missing, 0 rows without a class, 0 without a milestone, `HEAD_SHA_MISMATCH` with 409, `hookOutput` 0 times, `answered_in_terminal` 2 times in `spec.md` |
| The checks of `spec.md` (script of M0-10) | `29 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |
| The eight commands of `spec.md` section 2.7 | each exit 0 |
| The checks of `docs/adr/README.md` | no output |
| `gofmt -l cmd internal tools` | no output |
| `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` | exit 0 each |
| `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` | exit 0 |
| `make fmt-check`, `vet`, `test-unit`, `test-integration`, `test-nocgo` | exit 0 each |

The Go checks also passed on the unmodified branch before the first edit. This task changes no Go file.

After the review fixes, 2026-12-26 21:17 PST, on the text that is committed with these notes:

| Command | Result |
|---|---|
| The check script | exit 0, `21 of 21 checks pass; 37 routes, 26 codes, 11 own types` |
| The check script for the findings | exit 0, `14 of 14 finding checks pass` |
| The 13 copies with a planted fault | 13 of 13 caught. In the first try 12: the planted default now stood in a section that has a listed one, and the check looked at whole sections. It counts since then. |
| The verification commands of the card | As in the table above |
| The checks of `spec.md` (script of M0-10) | `29 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |
| The eight commands of `spec.md` section 2.7, and the checks of `docs/adr/README.md` | exit 0 each; no output from the second |
| `gofmt -l`, `go vet`, `go build`, `go test -race -count=1`, the build without cgo, and the five `make` targets above | no output from the first, exit 0 each |

After the fixes of the verification, 2026-12-26 21:51 PST, on `519fdbd` and the notes that follow it:

| Command | Result |
|---|---|
| The check script | exit 0, `21 of 21 checks pass; 37 routes, 26 codes, 11 own types` |
| The check script for the findings of the review | exit 0, `14 of 14 finding checks pass` |
| The check script for the findings of the verification | exit 0, `5 of 5 finding checks pass`; V-2 passes because it is recorded, not because it is corrected |
| The 13 copies with a planted fault, and two more: each new default taken out of the list | 13 of 13 and 2 of 2 caught |
| The checks of `spec.md` (script of M0-10) | `29 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |
| The eight commands of `spec.md` section 2.7, and the checks of `docs/adr/README.md` | exit 0 each; no output from the second |
| `gofmt -l`, `go vet`, `go build`, `go test -race -count=1`, the build without cgo, and the five `make` targets above | no output from the first, exit 0 each; run at 21:48 on `519fdbd` |

After the five points of the final verification, 2026-12-26 22:21 PST, on `a4e1f6f`; the document checks ran again on the text of
these notes:

| Command | Last line |
|---|---|
| The check script | `21 of 21 checks pass; 37 routes, 26 codes, 11 own types` |
| The check script for the findings of the review | `14 of 14 finding checks pass` |
| The check script for the findings of the verification | `5 of 5 finding checks pass`; V-2 now passes because the example is corrected |
| A new script with one check for each of the five points | `5 of 5 point checks pass`; on `6a3e8b5`, before the first edit, `0 of 5 point checks pass` |
| The 13 copies with a planted fault | `13 of 13 caught` |
| The checks of `spec.md` (script of M0-10) | `29 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |
| The eight commands of `spec.md` section 2.7 | exit 0 each |
| The checks of `docs/adr/README.md` | no output |
| The link check on `routes.md`, `stream.md` and these notes | `PROBLEMS (0)` |

No check script was changed for this round. The Go checks did not run again: the round changes Markdown only.

## Corrections to `spec.md`

The card lists five. Four were already in the text that M0-10 merged; I checked them and changed nothing. The fifth is the
commit `docs(spec): allow a reason beside a known audit value`: `AuditValue.reason` may stand beside a known value. That commit
leaves sections 5.3 and 15 and the counts line untouched.

The review needed two more, each of one sentence or cell, in a commit of their own:

- `ControlPollResponse.commands` (section 8.1): commands that are "neither acknowledged nor expired", where it said "that have
  not expired" (R-1).
- Section 8.3: the sentence about stored refusals points to `routes.md` section 2.4 for the answers that are not stored (R-4).

The final verification needed one more line, in a commit of its own (`db9038a`): in the `Repo` example of section 15.1 the reason
of `personalLoginMergesDetected` names the period looked at (V-2). The orchestrating session lifted the rule against editing
section 15 for this one line, and changed the script that writes the examples in the same way.

## Deviations

1. `SCOPE_FROZEN` is in the code table, as V2-06 and the card ask, but no v1 route sends it. The plan answers a hold with a
   state on every route (`routes.md` section 5.3).
2. The keep-alive is a named event and not the comment line that V2-02 recommends. The card asks for the event; ADR-0005
   gives the reason.
3. No stream event for a check. The card of M1-49 names check entities; here checks arrive inside the `task` event
   (`stream.md` section 3.1).
4. The hook route always answers 200 with a `HookExchangeResponse`. The card of M2-45 speaks of an empty body; `spec.md`
   section 8.2 has the value `empty` for that case.
5. A purge ends every open stream. The card of M2-62 publishes removals only if `stream.md` defines them, and it does not.
   M2-62 has to call the stream drop of M1-31.
6. The timeline route returns events of scope `task` only. The card of M1-41 shows a label for the scope of an event; events
   of scope `repo` and `fleet` reach a page on the stream alone.
7. Without GitHub the pin of a merge review follows the local HEAD. The card of M2-13 moves a pin for a pull request only
   (`routes.md` section 3.4).
8. The branch is larger than 400 lines: 1,288 insertions and 7 deletions at `a4e1f6f`
   (`git diff --shortstat 7bdd08f...a4e1f6f`), all Markdown, none generated. `routes.md` has 596 lines, `stream.md` 321,
   ADR-0005 80 and these notes 284; seven lines of `spec.md` are replaced. The commit after it changes these notes only and
   brings them to 335 lines. The card estimates about 700 lines for the two documents and the record, "reported and not
   counted"; they have 997. Reason: the branch has no production code and no test, and the plan counts only production code
   toward the limit (D-01). The route table has 37 rows and the code table 26 codes, each code with its trigger and its test.
   The first version had 1,090 lines (`1cb24b8`), and the fixes of the review added 182 and removed 49 (`34ce810`).

## Review

Three rounds: a review of the first version (R-1 to R-14), the verification of the whole branch (V-1 to V-5), and the final
verification (five points).

### Round 1: review

An independent reviewer read the first two commits and reported 14 findings: 11 IMPORTANT and 3 NIT, none BLOCKING. I checked
each one against the documents, the cards it cites and the draft of the store spec. All 14 were valid and all are fixed. None
was declined or deferred.

A second script in the session's scratch directory has one check for each finding.

- Red, 2026-12-26 21:13 PST, on the reviewed text: exit 1, `0 of 14 finding checks pass`. The first script still passed with 21
  of 21, so it had not seen any of the findings.
- Green, 2026-12-26 21:17 PST: exit 0, `14 of 14 finding checks pass`.

These checks look for rows, codes, their order and phrases. That a rule is right, I checked by reading it against the cards.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: the poll cursor against "returned until it is acknowledged" | IMPORTANT | Fixed | `routes.md` 3.4: the cursor never passes a live command, acknowledged commands are not returned, delivery is at least once. A-30 and `spec.md` `commands` say the same. |
| R-2: runtime changes without a row | IMPORTANT | Fixed | `stream.md` 3.2: rows for `waiterAttached` and for the badge, `repo_health` at registration, the wrong sentence replaced. The waiters add 200 events to the burst of a freeze (2.5): 601, still under the buffer of 1024. |
| R-3: "not live" left out `connecting` | IMPORTANT | Fixed | `stream.md` 5: every state except `live`. `connecting` shows no banner; `unauthenticated` is placed. |
| R-4: refusal order against `prepare`, and a stored 503 | IMPORTANT | Fixed | `routes.md` 3.4: an unreadable HEAD is a value that `prepare` hands on, so the order holds. 2.4: an answer of 500 or above is not stored under the key. `spec.md` 8.3 points there. |
| R-5: no route named its decoder | IMPORTANT | Fixed | `routes.md` 2.7: a table by class, with the session exchange and the hook envelope named. |
| R-6: no code for an unknown `optionId` | IMPORTANT | Fixed | `routes.md` 3.4: `VALIDATION_FAILED` on `optionId`, second in the order. 2.1 now covers entity ids only. |
| R-7: the acknowledgement by hold id lacked its rules | IMPORTANT | Fixed | `routes.md` 3.4: the values of `observed`, and the answers for a released hold, a live command, a repeat and several holds. They fit the table `hold_acks` in the draft of the store spec. |
| R-8: `WAITER_ATTACHED` on the hook route | IMPORTANT | Fixed | The code left the hook row. A second exchange is answered `pending` at once. The pause between exchanges is handed to M2-39. |
| R-9: no re-pin without GitHub | IMPORTANT | Fixed | `routes.md` 3.4: the pin follows the local HEAD that the git collector sees. 5.2: one recovery for each comparison. |
| R-10: cross-task access | IMPORTANT | Fixed | `routes.md` 2.2: the task match is a step of its own, before or after decoding. 2.6 and the wait row name the codes. |
| R-11: two answers for a hold that is gone | IMPORTANT | Fixed | `routes.md` 3.4: one order for each hold route, with a stale sequence before a hold that is gone. Section 9 says the same. |
| R-12: section 3.5 left out the session link | NIT | Fixed | The route is in the bullet. `backup` and `purge` work in simulate mode. |
| R-13: `head` can be null | NIT | Fixed | A worktree without a commit answers `available: false`, so a list with files always has a `headSha`. |
| R-14: defaults missing from the lists | NIT | Fixed | Section 9 of `routes.md` and section 6 of `stream.md` have the statuses and the other choices, those of this review included. |

### Round 2: verification

An independent verifier read the branch at `34ce810` and reported 5 findings: 1 BLOCKING, 1 IMPORTANT and 3 NIT. All 5 are
valid. Four were fixed in this round. V-2 was deferred and is fixed since round 3. A third script in the session's scratch
directory has one check for each.

- Red, 2026-12-26 21:47 PST, on `34ce810`: exit 1, `0 of 5 finding checks pass`. The first two scripts still passed.
- Green: the table under "Green run".

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-1: the size of the branch is not recorded | BLOCKING | Fixed | Item 8 under "Deviations". The check compares its count with git. |
| V-2: the `Repo` example contradicts the corrected rule of `AuditValue.reason` | IMPORTANT | Fixed in round 3 | Reproduced: `value` was false and `reason` null in section 15.1. Deferred in this round, because the task was told not to edit section 15. `db9038a` sets the reason that was tried on a copy here. |
| V-3: two defaults without a mark | NIT | Fixed | `routes.md` 2.5 and 3.4 mark them and section 9 has a row for each. The cards of M2-62 and M1-28 do not name these cases. |
| V-4: two answers for `GET /api/v1/tasks/upsert` | NIT | Fixed | `routes.md` 2.1: the router decides, so it is `VALIDATION_FAILED`, and `Allow` names `HEAD` beside `GET`. A run on Go 1.27.5 over all 37 rows and five methods found no other listed path that matches the row of another path. It showed `Allow: GET, HEAD` for a `GET` row. |
| V-5: these notes: the count of corrections, and four missing follow-ups | NIT | Fixed | The first paragraph, and the rows for M1-29, M1-49, M1-41 and M2-62 below. |

### Round 3: final verification

An independent verifier read the branch at `6a3e8b5` and left five points open: 2 IMPORTANT and 3 NIT. All five are closed.
Point 2 needs `lifecycle.md` (M0-12), which reached `develop` after this branch was cut. I read it from `develop`;
`develop` was not merged into this branch, so the documents refer to that file by name and section.

- Red, 2026-12-26 22:20 PST, on `6a3e8b5`: exit 1, `0 of 5 point checks pass`. The older scripts all passed.
- Green: the last table under "Green run".

| Point | Severity | Action | Evidence |
|---|---|---|---|
| 1: V-2, the `Repo` example | IMPORTANT | Fixed | `spec.md` 15.1, one line (`db9038a`). |
| 2: the list rule of `lifecycle.md` section 9.2 | IMPORTANT | Fixed | `routes.md` 3.3 (Tasks) and 6 (`Snapshot.tasks`) refer to the listed cards. The open row in `routes.md` 10 is gone. `stream.md` 3.3: a card that drops out of the list gets no event for that, and a connected client keeps it until its next snapshot. Compared with section 9.2: the same cases, a purge as the one deletion, and no number of days here, because the period is a default of `lifecycle.md`. |
| 3: a second registration of a repository | NIT | Fixed | `routes.md` 3.4, `POST /repos`: 200 with the existing `Repo`, no new row, as RI-1 says. |
| 4: a second merge-review request | NIT | Fixed | `routes.md` 3.4 marks the answer as a default, and section 9 has a row for it. The section has 28 rows now; neither document stated a count. |
| 5: these notes | NIT | Fixed | Item 8 under "Deviations", this record, and the last three sections. |

For point 2 I searched both documents for "every card", "all cards" and "each card"; no such statement about a list or a snapshot
is left. These places come close and are unchanged:

- `stream.md` 1 and `routes.md` 7.1 (A-32) say "full snapshot". That is the opposite of a delta; section 6 of `routes.md` says
  what it holds.
- `stream.md` 4.1: an entity that a new snapshot lacks is gone. That is how a card that the list leaves out goes away on a page.
- `stream.md` 5.2, "one card for each task": the view shows the `tasks` of the store and not every card row.
- `stream.md` 5.3, "Task not found": the card of M1-38 shows it for a task the store does not hold. A link to a card that the list
  leaves out shows it too, although the row still exists.
- `stream.md` 3.2, "every task of the repository" and "every task in the scope": these are events and neither a list nor a
  snapshot, and section 9.2 does not speak about them. Item 4 under "Open decisions" has the question they leave.

## Follow-ups

Nothing here blocks this task. Each item is a rule of these documents that the card of a later task does not have.

| Task | What it has to take in |
|---|---|
| M2-10, M2-11 | `Execute` needs a refusal that is audited and not stored under the key, for `HEAD_UNREADABLE` (`routes.md` 2.4). A failed HEAD read is a value for `fn` and not a failed `prepare`. |
| M2-13 | Without GitHub, a new local HEAD moves the pin. The card re-pins for a new pull request head only. |
| M2-30 | In a repository without GitHub, HEAD and the pin differ until the next pass of the collector. The text "differs from the pull request" does not fit there. |
| M2-08 | A change of `waiterAttached` alone publishes the escalation. The card names `resolvable` only. |
| M2-48, M2-39 | A second exchange for one escalation is answered `pending` at once, so the hook needs a pause between two exchanges. |
| M2-16, M2-49 | The rules of the acknowledgement by hold id (`routes.md` 3.4). |
| M1-17 | Registration publishes `repo` and then `repo_health`. |
| M1-28 | A worktree without a commit answers `available: false`, and so does a git call that fails or takes too long (`routes.md` 3.4). |
| M1-29 | It also puts `metrics` into the snapshot (`routes.md` 6). The card names the route and the event only. |
| M1-49 | It also puts `freeze` into the snapshot (`routes.md` 6), with an empty hold list until M2-14. The card lists repo, check, escalation, timeline and repo health; checks travel in the card, and the timeline is not in the snapshot. |
| M1-41 | An open Timeline tab loads its first page again after each snapshot (`stream.md` 4.1). The card merges stream events by id only, so events of a gap would be missing. |
| M2-62 | The backup route clears the default write deadline while it copies, and sets a new one before it answers (`routes.md` 2.5). |
| M1-04 | The decoder of each row comes from `routes.md` 2.7. |

## Last verified state

2026-12-26 22:22 PST: the three documents and the corrections exist on `docs/spec-wire-routes`. The 14 findings of the review,
the 5 findings of the verification and the 5 points of the final verification are fixed. The runs on `a4e1f6f` and on these notes
were the fixer's own. The orchestrating session then read the three commits of round 3 against the five points and ran every
check again, with the same results, and added the rule of open decision 4. Nothing is pushed.

## Open decisions

For the owner at gate M0-18:

1. The defaults in section 9 of `routes.md` and section 6 of `stream.md`.
2. The seven settings that no v1 route changes (`routes.md` section 8): the operator's GitHub logins, the repository's own
   required checks, its daily budget, the thresholds for stale and offline, the window of the enforcement badge, the display
   name of a repository, and removing a repository.
3. The status of ADR-0005.

Settled by the orchestrating session after round 3, as a default for the gate:

4. Which cards does a change publish? `stream.md` section 3.2 published `task` for every task of a repository after a change of
   its policy, and for every task in the scope of a repo or fleet hold. Read as written, that included the cards that the list
   leaves out, and the same held for any single change of such a card, for example a new HEAD of the default branch. A client
   adds a card it does not know (section 4.1), so such a card came back on an open page. Section 3.2 now has the rule, marked
   as a default: a `task` event only for a card that the list holds before the change or after it. Section 6 has its row.
   Follow-up for M1-49 and M0-32: the publisher has to know whether a card was listed before the write.

For later specs: `routes.md` section 10 lists what M0-14, M0-13, M2-01 and M2-39 have to settle, `SCOPE_FROZEN` among them.

## Next action

The orchestrating session read the diff `6a3e8b5..61a7de0` against the five points of the final verification, found each
closed, ran the checks again and added the rule of open decision 4 in a commit of its own. That last commit was read by
nobody else: the review of all area specs before gate M0-18 covers it. Next: merge the branch into `develop`. After that
M0-14 can build on the documents, and gate M0-18 decides.
