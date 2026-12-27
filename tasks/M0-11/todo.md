# M0-11 · Draft wire contract v1: routes, error codes and the stream protocol

Task notes and hand-off record. The deliverables are `tasks/wire-contract-v1/routes.md`,
`tasks/wire-contract-v1/stream.md` and `docs/adr/0005-snapshot-first-event-stream.md`, with one correction to
`tasks/wire-contract-v1/spec.md`.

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
their code; links; no machine path; marked defaults are listed; the correction in `spec.md`.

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

## Corrections to `spec.md`

The card lists five. Four were already in the text that M0-10 merged; I checked them and changed nothing. The fifth is the
commit `docs(spec): allow a reason beside a known audit value`: `AuditValue.reason` may stand beside a known value. Sections
5.3 and 15 and the counts line are untouched.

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

## Last verified state

The three documents, the record and the correction exist on `docs/spec-wire-routes`, in two commits. The runs above are my own.
An independent review and verification follow, and whoever fixes their findings or orchestrates the plan records the results
here. Nothing is pushed.

## Open decisions

For the owner at gate M0-18:

1. The defaults in section 9 of `routes.md` and section 6 of `stream.md`.
2. The four settings that no v1 route changes (`routes.md` section 8): the operator's GitHub logins, the repository's own
   required checks, the thresholds for stale and offline, and removing a repository.
3. The status of ADR-0005.

For later specs: `routes.md` section 10 lists what M0-14, M0-12, M2-01 and M2-39 have to settle, `SCOPE_FROZEN` among them.

## Next action

Independent review of the diff against `develop`. After it, M0-14 and M0-12 can build on the documents, and gate M0-18 decides.
