# M0-10 · Draft wire contract v1: conventions, entities and field ownership

Task notes and hand-off record. The deliverables are `tasks/wire-contract-v1/spec.md`, `docs/adr/0004-contract-source-of-truth.md` and `docs/adr/0016-wire-conventions.md`.

## Risk

Routine. Reason: documentation only. No code, schema, dependency, CI file or settings file changes. The contract becomes binding only when the owner approves it at gate M0-18, and the high-risk tasks that implement it (M0-20 to M0-22, M1-01, M1-02 and the others listed in the spec) start after that gate.

## Branch and git status recorded before editing

- Worktree: `.claude/worktrees/M0-10` (a linked worktree of the repository).
- Branch: `docs/spec-wire-entities`, created from `main`.
- `git status --short --branch` printed `## docs/spec-wire-entities` and nothing else (clean).
- `git log --oneline -5` printed `46673dd first commit`.
- The worktree held only `signalbox-spec.md` and `assets/`. There is no `go.mod`, no Go code, no `Makefile`, no `docs/` and no `tasks/` on this branch.

## Goal

Write the first of the four documents of the wire contract v1 area spec: the conventions, every wire type with its fields, and which sender may set each field. Later tasks implement Go types, fixtures, the TypeScript generator, the store and the UI from it without asking a question.

## Scope

1. `tasks/wire-contract-v1/spec.md` with scope, acceptance criteria, verification steps and the tasks it covers.
2. The wire conventions: prefixed UUIDv7 ids, RFC 3339 UTC on the wire and Unix milliseconds in storage, integer micro-USD, four token classes, nullable instead of optional, no null arrays, unknown-enum tolerance.
3. The three layers: request types, stored rows, read model.
4. One table per wire type: the types of product spec section 3 and the added ones (ServerMeta, FreezeState, FleetMetrics, RepoHealth, Session, Hold, the `control` object with desired and observed state, cost provenance, audit values with source and time, check source and the `unknown` status, escalation reason, request, gate, deadline and resolution channel).
5. A field-ownership table that names the one sender that may set each field.
6. Every difference from product spec section 3, listed as a proposed spec amendment.
7. ADR-0004 (contract source of truth and TypeScript generation) and ADR-0016 (wire conventions).

## Out of scope

- Routes, the error code table, the stream protocol and the snapshot payload: M0-11 (`routes.md`, `stream.md`).
- Identity rules, the lifecycle transition table, the stage-to-column mapping and the attention rules: M0-12 (`lifecycle.md`).
- Table definitions, indexes and migrations: M0-13 (`tasks/store-schema-v1/spec.md`).
- Redaction patterns, decoding policy detail and text limits policy: M0-14 (`tasks/security-baseline/spec.md`).
- Check mapping, metric formulas and git or `gh` commands: M0-15 (`tasks/collectors/spec.md`).
- The resolution matrix, the pin table, hold precedence, the capability matrix and deadlines: M2-01 (`tasks/control-plane/spec.md`).
- The hook output contract: M2-39 (`tasks/claude-hook/spec.md`).
- `docs/adr/README.md` and `docs/adr/template.md`: M0-02 created them on its own branch, which is merged to `develop` and not to this branch. This task adds only the two numbered records and does not touch the index.
- Any Go, TypeScript, SQL or CI file. Editing `signalbox-spec.md`: the amendments are proposals for the owner.

## Resumed on 2026-12-26

The first implementer was stopped by a usage limit. It had written this file and `tasks/wire-contract-v1/spec.md` (1,611 lines, sections 1 to 12) and had committed nothing. A second implementer continued from that state.

- State found: `git status --short --branch` printed `## docs/spec-wire-entities` and `?? tasks/`; `git log --oneline -5` printed `46673dd first commit`. No `docs/adr/` existed.
- Left open in `spec.md`: the ownership table of section 5.3 and the end of the document (two placeholder comments), the counts line of section 1 (all zeros), sections 13 and 14 (cited but not written), acceptance criteria, verification steps, every JSON example, and both decision records.
- What was verified of the earlier work, and how: see "Verification of the earlier work" below. The red run of the resumed state is under "Red run".

## Verification of the earlier work

The earlier work was not taken on trust. What was done with it, in order:

| Step | Result |
|---|---|
| Read `spec.md` (1,611 lines) and this file in full. | Sections 1 to 12 existed. The parts listed under "Resumed" were missing. |
| Ran the 13 checks of the first implementer on the state found. | 5 of 13 pass: `type-tables-well-formed`, check 1, check 1b, check 3 and check 4. The other 8 fail on the missing parts. |
| Ran the two fact programs of the first implementer again (`exp/facts`, `exp/facts2`, go1.27.5). | The output equals the table "Facts checked on this machine", line for line. |
| Read `go doc uuid`, `go doc uuid.NewV7` and `go doc uuid.UUID` again. | As recorded: `NewV7()` takes no argument; `UUID` is `[16]byte`. |
| Looked up every task id (63) and finding id (33) the draft cites in the plan outline and the review. | All exist. This is now a check of the script. |
| Read every product spec line the draft cites outside section 3. | Two line numbers were wrong and are corrected: the header strip is L388 (was L387), the advisory text L360 (was L359). |
| Compared the types with the outline blocks and cards of the tasks that consume them: M0-20, M0-21, M0-22, M0-32 to M0-34, M1-01, M1-02, M1-04, M1-12, M1-17, M1-31, M2-05 to M2-10, M2-12 to M2-16, M2-19 to M2-21, M2-35, M2-45, M2-47, M2-48, M2-51. | The type design follows the plan. Seven statements did not, and are corrected (next table). |

Corrections to the earlier text:

| Found | Correction |
|---|---|
| Section 3.2 took ids from `uuid.NewV7()`. That function reads the system clock and its own random source, so ids could neither follow the manual clock (M0-20) nor repeat from the simulator seed (M0-34), and the draft had no marker for simulated ids. | Section 3.2 now defines one generator on the injected clock, a 12-bit counter, a seeded random source in simulate mode and the marker `sim-`. A scratch program (`exp/idgen`) ran the layout. |
| The draft refused every unknown member of an upsert. The M2-07 test accepts a caller-supplied urgency and derives its own; the M2-06 test refuses a server-owned field. | Sections 4.1 and 8.1: only a guarded member is refused, which is a `TaskCard` member that `ingest` does not own and the request type lacks (27 names for the upsert, 29 for the heartbeat). Every other unknown member is counted. |
| Section 4.2 listed "the full tool input" as stored only. M2-48 stores the redacted input and a hash, and nothing else. | The row is removed and the sentence says what is stored. |
| `HookExchangeRequest` had a member `eventName`. In M2-45 the event is the last segment of the route. | The member is removed. The contract has 423 fields, not 424. |
| One sentence called every Claude Code payload field unverified. The review verifies `tool_use_id` (V2-08), `agent_id` (V2-10), `permission_mode` (V1-11) and `model` from 2.1.345 (V4-07). | Section 7.3 says what the review states and what waits for spike S1. |
| Caps and ranges the plan does not give (20 sessions, 50 paths, 5 links, 1 to 50 checks, `loopThreshold` 2 to 100, `advanceMs`) stood as facts. | Each is marked as a default and listed in section 13.2. |
| The control sequence was a field without a rule. | Section 7.4 defines the counter (one per daemon database, never falls) and section 8.3 the comparison (M2-15). |

Not verified again: the facts of the review about Claude Code and GitHub. The brief gives the review as verified input, and this machine cannot check them without starting a Claude Code session, which this task must not do. The spec marks nine statements as unverified and names the spike or task for each (section 14).

## Plan

- [x] Read the brief, the plan frame, the product spec and the verified review. Record branch and status.
- [x] Write this file.
- [x] Check the facts that can be checked on this machine (Go version, the standard `uuid` and `encoding/json/v2` packages, nil-slice encoding, timestamp format) and record how.
- [x] Write the check script in the scratch directory and record the red run.
- [x] Resume: read the earlier work in full, re-run the fact programs, run each check on what exists.
- [x] Resume: add eight checks for the parts still to write and record the red run of the resumed state.
- [x] Correct what the verification found in sections 1 to 12 of `spec.md`.
- [x] Write the missing parts of `spec.md`: section 5.3, sections 2.6 and 2.7, sections 13 to 16, the examples.
- [x] Write `docs/adr/0004-contract-source-of-truth.md` and `docs/adr/0016-wire-conventions.md`.
- [x] Run the checks and record the green run.
- [x] Self-review against the acceptance criteria, then commit on `docs/spec-wire-entities`.
- [x] Write `diff.patch` and `diffstat.txt` to the scratch directory (after the commit; the files are not in the repository).
- [x] Review: check each of the 14 findings against the files and the plan, and reproduce what can be reproduced.
- [x] Review: add eight checks and one stricter rule to the check script, and record the red run on the reviewed commit.
- [x] Review: correct `spec.md`, record the green run, commit, and write `diff.patch` and `diffstat.txt` again.

## Acceptance criteria

Derived from the scope and tests lines of the outline block. There is no task card.

1. `tasks/wire-contract-v1/spec.md` exists and contains scope, out of scope, acceptance criteria, verification steps, the list of tasks it covers and a statement on recovery.
2. The conventions section defines each of the seven conventions with an exact rule and a valid example: prefixed UUIDv7 ids; RFC 3339 UTC on the wire and Unix milliseconds in storage; integer micro-USD; four token classes; nullable instead of optional; no null arrays; unknown-enum tolerance.
3. The three layers are defined, with the document or task that owns each.
4. Every wire type has one table. The set covers all 8 enums and all 10 entities of product spec section 3, and the added types named in the scope.
5. Every field of every product spec section 3 type appears in a table as kept, changed or dropped, with a reason. (tests line, check 1)
6. The field-ownership table gives every field exactly one owner. (tests line, check 2)
7. Each hook-needed field of finding V4-07 is present: sessions, enforcement evidence, cost provenance and escalation expiry. (tests line, check 3)
8. No table uses a floating-point money field or an optional array. (tests line, check 4)
9. Every difference from product spec section 3 is listed as a numbered proposed amendment with the spec lines it changes.
10. ADR-0004 and ADR-0016 exist in `docs/adr/` in the form of `docs/adr/README.md`: the title line of the index, the lines Date, Status and Deciders, the sections Context, Decision, Consequences and Alternatives, on one page.
11. Each of the findings V2-01, V2-11, V2-14, V2-09, V2-20, V3-02, V3-09 and V4-07 and each of the decisions D-06, D-09, D-13 and D-15 is addressed, and a table names the section that addresses it.
12. Every JSON example parses. Every relative link resolves on this branch. Every command quoted in the text runs on this machine. A statement that could not be verified says "unverified" and names the spike or task that settles it.
13. The documents stay inside the scope: no route table, no error code table, no stream protocol, no lifecycle table, no table definitions.
14. Added on resume, from the brief of the resumed task: the id grammar says how server-made ids coexist with ids the simulator repeats from a seed, with a marker for simulated ids; the table that derives urgency and risk level is in the spec; `Control` and `FreezeState` carry the control sequence.

## Assumptions

- The four decision defaults hold until the owner answers at the gates: D-06 (a), D-09 (a), D-13 (A), D-15 (a). Section 13.1 of the spec states what changes under the other options.
- Related defaults the contract also rests on: D-07 (`needs_you` means an open escalation), D-11 (a lapsed gate denies), D-12 (stop turn or hold; Kill is a lock-out), D-14 (absence is `missing`; runner checks do not satisfy the gate). They are answered at M0-18, M2-02 and M2-41.
- Go 1.27 is the toolchain floor (D-03), so the standard `uuid` and `encoding/json/v2` packages are available.
- Facts about Claude Code and GitHub come from the verified review. Anything this task could not check on this machine is marked "unverified" in the spec.
- The records follow `docs/adr/README.md` as it stands on `develop` at `ae0d089` (last changed by `2292a22`). That file is not on this branch. Its rule: where a task says something else about the form of a record, follow the README and report the difference (see "Deviations").
- The orchestrator ticks `tasks/v1-plan/todo.md`. This task does not.

## Facts checked on this machine

Checked on 2026-12-26. The scratch programs are not in the repository; ADR-0016 repeats the facts the contract rests on.

| Fact | How it was checked | Result |
|---|---|---|
| Toolchain | `go version` | `go version go1.27.5 linux/amd64` |
| Standard `uuid` package | `go doc -all uuid` | `NewV7` exists; no constructor takes a time; `String` is lower-case hex with hyphens |
| `uuid.NewV7` | `go doc uuid.NewV7` | `func NewV7() UUID`; "NewV7 always returns UUIDs which sort in increasing order, except when the system clock moves backwards." |
| `uuid.Parse` is lenient | scratch program, `uuid.Parse` on five spellings | accepts upper case, no hyphens, braces and `urn:uuid:` |
| UUID version 7 layout | scratch program | 36 characters; version digit `7` at index 14; an id made later sorts later as a string |
| The generator of spec section 3.2 | scratch program `exp/idgen` on the standard `uuid.UUID` type | Unix millisecond 1798302543250, counter 0, random value 1 print as `01a2b32f-2d92-7000-8000-000000000001`; counter 4095 with all random bits set prints as `01a2b32f-2d92-7fff-bfff-ffffffffffff`; `uuid.Parse` reads each back; 10,000 ids on a clock that stands still are distinct and sorted; ids stay sorted when the clock moves back; the same seed gives the same ids and another seed gives others |
| `encoding/json/v2` needs no experiment flag | `go doc encoding/json/v2` | documented and importable with go1.27.5 |
| Nil slice | scratch program, classic and v2 encoders | classic `null`; v2 `[]`. A nil map is `{}` in v2 |
| Unknown member | scratch program | v2 ignores it by default; `RejectUnknownMembers(true)` gives `unknown object member name` |
| Duplicate member | scratch program | v2 rejects it by default; the classic decoder keeps the last value |
| Member names | scratch program | v2 matches case-sensitively |
| `null` into a non-pointer field | scratch program | v2 sets the zero value and returns no error |
| Integer decoding | scratch program | v2 rejects `1.5`, `1.0`, `1e3` and `"5"` for an `int64`; it accepts a negative number and 9007199254740993 |
| Default `time.Time` form in v2 | scratch program | `2026-12-26T16:29:03.250999999-05:00`: local offset and nanoseconds |
| Layout `2006-01-02T15:04:05.000Z` | scratch program | always three fraction digits |
| `time.Parse(time.RFC3339, ...)` | scratch program | accepts an offset and a comma before the fraction; rejects a missing zone, `:60`, lower-case `t` and `z`, and `+0530` |
| SHA-256 repositories | `git init --object-format=sha256` in a scratch directory, git 2.56.1 | `git rev-parse HEAD` prints 64 characters |
| Checker runtime | `python3 --version` | Python 3.15.3 |

Not checked: TypeScript 7.1.2. No Node package was installed for this task. The outline of M0-38 says typed JSON imports fail under 7.1.2; the review ran its probe on 6.0.3 only. ADR-0004 and section 14 of the spec mark this as unverified.

## Red run

The check script is `check_spec.py` in the session's scratch directory, outside the repository (Python standard library only, run with `python3 -I`). It was written before any deliverable. The red run was recorded after part 1 of `spec.md` had been written, so it was taken twice: on an export of `main`, which is the state before this task, and on the worktree as it stood.

| Run | Command | Result |
|---|---|---|
| A, export of `main` at `46673dd` | `git archive main` piped to `tar -x -C <scratch>/red-tree`, then `python3 -I check_spec.py <scratch>/red-tree` | exit 1, `0 of 13 checks pass` |
| B, worktree with part 1 of `spec.md` | `python3 -I check_spec.py <worktree>` | exit 1, `0 of 13 checks pass` |
| C, the resumed state, 21 checks | `python3 -I check_spec.py <worktree>` | exit 1, `0 of 21 checks pass`: the script stops when a document is missing, and both records were |
| D, the resumed state, each check on what exists | `python3 -I check_spec.py <worktree> --partial` | exit 1, `8 of 21 checks pass; 67 types, 424 fields, 47 enums, 108 spec fields` |

Failing checks in runs A and B: `type-tables-well-formed`, `check-1-spec3-fields-kept-changed-or-dropped`, `check-1b-spec3-enum-members-covered`, `check-2-exactly-one-owner-per-field`, `check-3-hook-needed-fields-present`, `check-4-no-float-money-no-optional-array`, `json-examples-parse-and-match-tables`, `relative-links-resolve`, `findings-and-decisions-mapped`, `stated-counts-match-tables`, `decision-records-have-seven-fields`, `commands-in-the-text-run`, `scope-and-required-headings`.

Key output line of run A: `cannot run: missing tasks/wire-contract-v1/spec.md, docs/adr/0004-*.md and docs/adr/0016-*.md`.

Run D was taken before the second implementer changed `spec.md`. Failing in run D (13): `check-2-exactly-one-owner-per-field`, `json-examples-parse-and-match-tables`, `relative-links-resolve`, `findings-and-decisions-mapped`, `stated-counts-match-tables`, `decision-records-have-seven-fields`, `commands-in-the-text-run`, `scope-and-required-headings`, `no-placeholder-left`, `section-references-resolve`, `guarded-members-match-task-card`, `defaults-and-unverified-are-listed`, `limits-name-existing-fields`. Passing in run D (8): the five that passed with 13 checks, and `cited-ids-exist-in-plan-and-review`, `request-types-have-one-sender`, `derivation-tables-use-and-cover-enums`. Three of the new checks were therefore never seen red on the documents themselves. Run E closes that gap.

| Run | Command | Result |
|---|---|---|
| E, one defect per case in a copy of the final documents | `python3 -I mutation_run.py <worktree> <empty scratch directory>` | exit 0, `25 of 25 defects detected; 21 of 21 checks shown to fail` |

Run E copies the three documents and the product spec to a scratch tree, puts one defect into the copy (for example a nullable array, a money field of type `number`, a Spec 3 field without a row, an owner that differs from the ownership table, a guarded list without one member) and runs the checks. Each of the 21 checks reports FAIL for a defect aimed at it. The worktree is not changed by the run.

The script changed between run D and the green run, and each change made it stricter or brought it in line with a rule: the guarded lists are compared with the `TaskCard` members that `ingest` does not own, in table order and with the stated count; a test name cited beside a task must be a test of that task in the plan outline; the counts line must stand on a line of its own; the page limit of a record leaves out table rows, as `docs/adr/README.md` rule 3 does for a table of measured behaviour.

## Green run

This is the run on the first commit, `b3cff5f`. The run on the files as they are now is under "Review".

Recorded on 2026-12-26 on the documents as committed. Their SHA-256 values at the time of the run begin `b1bd3952` (`spec.md`), `09bfba0d` (ADR-0004) and `e8b5698c` (ADR-0016). Run E under "Red run" was taken on the same files.

| Check | Command | Result |
|---|---|---|
| The 21 checks | `python3 -I check_spec.py <worktree>` | exit 0, `21 of 21 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |
| The commands of spec section 2.7, one by one | `python3 -I run_spec_commands.py <worktree>` | `8 of 8 commands exit 0`; `go version` printed `go version go1.27.5 linux/amd64` |
| The four checks of `docs/adr/README.md` | `python3 -I adr_readme_checks.py <worktree> <main checkout> <empty scratch directory>` | `4 of 4 README checks print nothing` |
| Generated parts are current | `python3 -I finalize.py <worktree>`, then `sha256sum` of the three documents against the values recorded with the green run | the script rewrote the same text: the checksums are equal |

The README checks need the index and the template, which are on `develop` and not on this branch. The script copies `docs/adr/` of the main checkout (`develop` at `ae0d089`: `README.md`, `template.md`, `0003-standard-library-router.md`), the two records of this task and the two files they link to into a scratch tree, and runs every `sh` block of the README there. Nothing in the main checkout is changed.

Three parts of `spec.md` are written by `finalize.py` from the type tables, so that they cannot drift: the ownership table of section 5.3, section 15 (16 examples, each validated against its type table before it is written) and the counts line of section 1. To change one of them, change the type table or `examples.py` and run the script again.

## Project checks

None exist to run. This worktree has no `go.mod`, no Go code, no `Makefile`, no frontend manifest and no CI file, so `go test`, `go build`, lint and typecheck were not run and cannot be. The checks above are the checks of this task. The same holds after the review: the branch gained no code and no manifest.

## Review

An independent reviewer examined commit `b3cff5f` and reported 14 findings: 3 blocking, 10 important and 1 nit. Each was checked against the files, the plan and, where possible, a run on this machine before anything was changed. Thirteen are corrected in `tasks/wire-contract-v1/spec.md` by commit `d050d18`. One is declined as a change of shape and recorded as a default for the owner. The two decision records are unchanged. Commit `d1a8606` closes three gaps that a second pass over the corrections found ("Second pass" below).

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: section 4.4 called control, freeze state and enforcement derived and "not stored" | BLOCKING | Fixed | Confirmed in the text of `b3cff5f`: 4.4 listed `TaskCard.control`, `FreezeState` and `TaskCard.enforcement` as derived, while `Control.observed` has the owner `ingest` and M2-15 compares the sequence. Section 4.4 now has three tables that name members, not objects: derived, stored and runtime state. Stored: `observed`, `ackAt`, `ackVia`, `requestedAt`, both sequences, `FreezeState.updatedAt`, `changedOutsideGate`, `healthFlags` and the two versions of the evidence (M1-06 has columns for them). Runtime state: `waiterAttached` and the other four evidence members. Derived: `resolutionChannel` and `unresolvableReason`, among others. Section 4.2 lost its exception sentence. Check `layer-classes-name-members`. |
| R-2: the mode and badge rules contradicted M2-51 and M2-17 | BLOCKING | Fixed | Confirmed from the text: a card without a session had mode `advisory_only` and therefore badge `advisory`, so `observed_only` could not occur, against `should_show_observed_only_when_only_the_collectors_see_the_card` (M2-51). `mode` is now `enforced_hook` while a live hook session is attached (M2-17). That is a stored fact, so the mode is the same before and after a restart. A table in section 7.3 gives mode and badge for a card with no live session, with runner sessions only, and with a hook session. The badge of a hook session before M2-51 exists, and how a simulated session counts, are a default (section 13.2). Check `enforcement-table-covers-modes-and-badges`. |
| R-3: the merge gate could not carry the two worktree warnings | BLOCKING | Fixed | Confirmed: `GateBlockerKind` had five members, and M2-12 requires the warnings "unpushed commits" and "uncommitted changes" (`should_warn_when_worktree_has_unpushed_or_uncommitted_work`). Added `unpushed_commits` and `uncommitted_changes`, which occur only in `MergeGate.warnings`. `checkName` is null for the three kinds that concern no check. A-16 names the change. Check `review-shape-rulings-hold`. See deviation 7. |
| R-4: counters per task locked out a second or restarted runner session | IMPORTANT | Fixed | Confirmed from the text: counters were "cumulative for the task", a lower value was a validation error, and no response returns the stored total. Counters are now cumulative per session (sections 3.4, 3.5, 5.2 and 8.1), and a decrease is refused only within one session. The card carries the sum over its sessions and names the weakest source (section 7.3; a default in 13.2). A runner that starts again from 0 names a new session first. Sections 3.4 and 16 say what the budget breaker compares. Check `review-text-rulings-hold`. |
| R-5: identity values that the daemon reads are hidden while `agent` is null | IMPORTANT | Declined | The behaviour is as the finding says, and the plan specifies it. The card of M1-26 says: "These identity values are members of the agent identity on the card. A card without a session has a null agent (M1-18), so its values are stored now and shown once a session attaches (M2-45). Add no wire field for them after the freeze." M1-08 and M1-36 test the null agent (`should_compose_card_with_null_agent_when_task_has_no_session`, `should_show_unmanaged_and_no_login_marker_when_agent_is_null`). The personal-login result still reaches the UI for a repository through `RepoAudit.personalLoginMergesDetected` (M1-26, M1-43). Moving the fields would contradict these cards, so the shape is unchanged. What changed: section 7.3 states the consequence, section 13.2 lists it as a default with what a move would change, and A-12 names it. Open decision 3. |
| R-6: resolving through an option left three rules open | IMPORTANT | Fixed | Confirmed from the text. Section 8.3 now has one rule for a built-in action and for an option: the action the resolution gets must be in `allowedActions` (M2-11). A table gives the three forms of the request with the note rule: a note is required for a built-in `override` or `reply`, and for a `reply` option without a payload. Section 7.6 has a table from each `OptionEffect` to the option the server writes and its action (a default, 13.2), and an option with an effect is shown without a verb. Check `option-effects-have-an-action`. |
| R-7: a request with a missing member removed the cap | IMPORTANT | Fixed | Confirmed from sections 3.6, 3.7 and 8.3 of `b3cff5f`: an absent `taskBudgetMicroUsd` read as null, and "Null removes the cap". In `RepoPolicyRequest` and `TaskBudgetRequest` every member must now be present. An absent member or a null list is a validation error, and only an explicit null removes a cap. A new member of a replace-all request is a breaking change (section 3.8). Two saves apply in the order they arrive; a precondition is the alternative (13.2). Check `review-text-rulings-hold`. |
| R-8: the "requested" rule marked every idle card as pending | IMPORTANT | Fixed | Confirmed with the `TaskCard` example of section 15: `desired` is `running` and `observed` is null, which the old sentence showed as "requested". Section 7.4 now has a table over `desired`, `Enforcement.mode` and `observed`. It says what the UI shows and which count of the freeze banner (M2-33) the card adds to. Check `control-display-covers-states`. |
| R-9: hook waiting, `resolvable` and a terminal answer differed from the plan | IMPORTANT | Fixed | Confirmed against the plan: M2-48 answers the first exchange `pending` and holds a repeated one open, M2-08 has a grace period, and M2-59 names an answer in the terminal. `EscalationWaitResponse.hookOutput` is removed, `pending` means "send the same exchange again", `resolvable` is true while a waiter is attached or its grace period runs, and `ExpiryOutcome` has `answered_in_terminal`. New amendment A-25. `grep -n 'hookOutput' tasks/wire-contract-v1/spec.md` prints nothing. Checks `review-shape-rulings-hold` and `review-text-rulings-hold`. See deviation 7. |
| R-10: `FleetMetrics` could not mark an estimate and held one day | IMPORTANT | Fixed | Confirmed: `MetricMoney` had an amount, a state and a reason, and `repoDays` held "the same window". Added `MetricMoney.source` (`CostSource`, nullable), which names the weakest source that contributes. `repoDays` has one row per repository and day, newest day first. The number of days is not fixed here, because the plan gives none: the collectors spec names the days (M0-15; spec section 16). Check `review-shape-rulings-hold`. |
| R-11: `DiffFile` had no value for "unknown" | IMPORTANT | Fixed | Reproduced on git 2.56.1 (probe below): the commands the plan gives M1-19 print no status letter, an untracked file is in neither output, and `--numstat` prints `-` for both counts of a binary file. `DiffFile.status` is nullable. Null counts mean binary or not counted, with `binary` false in the second case. Section 7.5 has a table of the four cases, and sections 14 and 16 hand the command to M0-15. Check `review-shape-rulings-hold`. |
| R-12: section 11 did not list every difference | IMPORTANT | Fixed | Confirmed. A-18 now has the kill restriction and the note rules, and A-17 has `claimedPaths`. The finding names L269; the product spec has the action union at L265 and the note comment at L268, and the amendment cites these. The comparison the finding asks for was made: the comment of every field and enum member of L97 to L296 against the Meaning column. It extended A-05, A-07, A-09, A-12, A-13, A-14, A-15, A-16 and A-22 and added A-25. The intro of section 11 no longer says "every difference"; it says how the list was made. Check `review-text-rulings-hold`. |
| R-13: some inputs had no stated result and some requests no stated answer | IMPORTANT | Fixed | Reproduced by the stricter derivation check: `awaiting_input` had neither a trigger row for a runner nor a refusal. A runner that sends it is now refused (section 9.2). An upsert that names any of the three reserved harness values is refused (sections 3.2 and 8.1; a default). Section 8 has a table with the answer of every request: a type, or no body (a default). Checks `derivation-tables-use-and-cover-enums` and `every-request-states-its-answer`. |
| R-14: five loose statements | NIT | Fixed | All five confirmed. (1) The plan names `working` (M2-06, M1-12), so it is no default: the note is corrected and its row of 13.2 removed. (2) Section 2.3 lists M1-48, M1-49, M2-54, M2-70 and M2-71, and a check compares the list with the plan. (3) The sentence on simulated ids says "with the same UUID" and that these are two ids. (4) `isPersonalAccount` follows the pull request author and the merging login (M1-26). (5) `Control.sequence` of a task created under a hold of scope `repo` or `fleet` is the value of the counter at its creation. Checks `covered-tasks-match-the-plan` and `review-text-rulings-hold`. |

### Red run of the review checks

Eight checks and one stricter rule were added to `check_spec.py` before `spec.md` was changed. The script has 29 checks now.

| Check | What it requires |
|---|---|
| `layer-classes-name-members` | Section 4.4 has a derived, a stored and a runtime table that name members. No member is in two classes, a derived member has the owner `server` or `nested`, no derived entry holds a stored one, and the members the review named are in the class it named. |
| `enforcement-table-covers-modes-and-badges` | The table of section 7.3 has one mode per row and uses all five badges and both modes that V1 emits. |
| `control-display-covers-states` | The table of section 7.4 covers `running`, `paused` and `stopped` under both modes, and each of the three coverage counts is in exactly one row. |
| `option-effects-have-an-action` | One row per `OptionEffect`; every row but `none` names one `OptionAction` and the task that carries it out. |
| `every-request-states-its-answer` | Every request type of section 8 is in the answers table exactly once, every response type is named there, and an answer is a type or "No body". |
| `covered-tasks-match-the-plan` | The tasks section 2.3 lists equal the tasks whose risk line in the plan names this spec. |
| `review-shape-rulings-hold` | The three new enum members, `MetricMoney.source`, the nullable `DiffFile.status`, the `checkName` rule, and no `EscalationWaitResponse.hookOutput`. |
| `review-text-rulings-hold` | 23 statements of the first version are gone, 12 statements are present, and six amendments cite the product spec lines they change. |
| `derivation-tables-use-and-cover-enums` (stricter) | A reason without a trigger row for a runner must be refused by name or through its kind. |

| Run | Command | Result |
|---|---|---|
| F, the reviewed commit | `git archive HEAD`, with `HEAD` at `b3cff5f`, piped to `tar -x -C <scratch>/red-tree-head`, then `python3 -I check_spec.py <scratch>/red-tree-head` | exit 1, `20 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |

Run F was taken twice with the same output: on the worktree before `spec.md` was changed, and on the export with the script as it is now. The 20 checks that pass are the 21 of the first version without the derivation check. Failing (9), each for the reason it was written for:

- `derivation-tables-use-and-cover-enums`: `reason awaiting_input: a runner has no trigger row for it and the refusal sentence does not name it`.
- `layer-classes-name-members`: no stored table and no runtime table; 15 members not in the class the review named, for example `Control.observed: must be in the stored table`.
- `enforcement-table-covers-modes-and-badges`, `control-display-covers-states`, `option-effects-have-an-action`, `every-request-states-its-answer`: `no table with the header ...`.
- `covered-tasks-match-the-plan`: M1-48, M1-49, M2-54, M2-70 and M2-71 work under this spec in the plan and were not listed.
- `review-shape-rulings-hold`: `GateBlockerKind lacks unpushed_commits`, `GateBlockerKind lacks uncommitted_changes`, `ExpiryOutcome lacks answered_in_terminal`, `MetricMoney.source: missing`, `DiffFile.status: must be FileStatus with Null yes`, `EscalationWaitResponse.hookOutput: must be removed`.
- `review-text-rulings-hold`: 23 statements still present, for example `still says: Spend is cumulative per task`, and the statements to add missing.

### The git probe behind R-11

Run on 2026-12-26 with git 2.56.1 in a scratch repository outside the worktree. The base commit holds `kept.txt`, `gone.txt` and `renamed-from.txt`. The head commit adds `added.txt` and the binary `blob.bin`, changes `kept.txt`, removes `gone.txt` and renames the third file. After it the working tree has an unstaged change of `kept.txt`, a staged new file `staged.txt` and an untracked `untracked.txt`. A NUL in the output is written as `\0` here, and a tab as a space. The records of the first command follow each other without a gap; each is shown as its own code span.

| Command | Output |
|---|---|
| `git diff-tree -r -M --numstat -z <base> HEAD` | `1 0 added.txt\0` `- - blob.bin\0` `0 1 gone.txt\0` `1 0 kept.txt\0` `0 0 \0renamed-from.txt\0renamed-to.txt\0` |
| `git diff-files --name-only -z` | `kept.txt\0` |
| `git diff-index --cached --name-only -z HEAD` | `staged.txt\0` |
| `git ls-files --others --exclude-standard -z` | `untracked.txt\0` |
| For comparison, a form the plan does not list: `git diff-tree -r -M --name-status -z <base> HEAD` | `A\0added.txt\0A\0blob.bin\0D\0gone.txt\0M\0kept.txt\0R100\0renamed-from.txt\0renamed-to.txt\0` |

So the two forms the plan names, `--name-only -z` and `-r -M --numstat -z`, print no status letter; an untracked file is in neither; and a binary file has `-` for both counts. Not checked: any other git release, and the minimum release 2.45.0 that the collectors spec is to name.

### Green run after the review

Recorded on 2026-12-26 on the files of commit `d1a8606`. SHA-256 values begin `3ae4fe5c` (`spec.md`), `09bfba0d` (ADR-0004) and `e8b5698c` (ADR-0016); the two records are unchanged. The same five rows were run before on the files of `d050d18` (`spec.md` then began `64ce8289`), with the same results.

| Check | Command | Result |
|---|---|---|
| The 29 checks | `python3 -I check_spec.py <worktree>` | exit 0, `29 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields` |
| Run G, one defect per case in a copy of the documents | `python3 -I mutation_run.py <worktree> <empty scratch directory>` | exit 0, `39 of 39 defects detected; 29 of 29 checks shown to fail` |
| The commands of spec section 2.7, one by one | `python3 -I run_spec_commands.py <worktree>` | `8 of 8 commands exit 0` |
| The four checks of `docs/adr/README.md` | `python3 -I adr_readme_checks.py <worktree> <main checkout> <empty scratch directory>` | `4 of 4 README checks print nothing`, with `develop` at `08d08f7` |
| Generated parts are current | `python3 -I finalize.py <worktree>` twice, with `sha256sum` after each run | the second run rewrote the same text: the checksums are equal |

Run G has the 25 cases of run E and 14 new ones, at least one for each new check and one for the stricter rule: for example a whole object listed as derived, an acknowledged state that no row holds, a badge no card can have, two display rows that add to the same coverage count, an option effect without an action, a request without a stated answer, a non-nullable file status and an amendment that no longer cites its line.

Two earlier runs of the README checks in this session ended with `3 of 4 README checks print nothing`, and the cause both times was the scratch tree, not the two records of this task. `develop` gained records of other tasks while this task ran (0001, 0012, 0013 and 0025), and they link to files of their own checkout (`tasks/deps-baseline/spec.md`, `docs/testing.md`) that the helper did not copy. The link check of the README printed `broken link` for 0013 in the first of these runs and for 0012 in the second. The helper now copies every Markdown file under `docs/` and `tasks/` of the main checkout before it adds the two records and the spec of this task. The `sh` blocks of the README run unchanged.

Counts after the review: `spec.md` has 2,760 lines, 67 types, 423 fields, 47 enums, 25 proposed amendments, 28 defaults, 9 unverified statements and 16 examples. One field was added (`MetricMoney.source`) and one removed (`EscalationWaitResponse.hookOutput`). Three enum members were added (`unpushed_commits`, `uncommitted_changes`, `answered_in_terminal`).

### Second pass

After `d050d18` the corrected text was read once more against the enums and against its own interim rules. Three statements were loose, and `d1a8606` corrects them. No check failed on them; the 29 checks and run G were run again afterwards (table above).

| Found | Correction |
|---|---|
| The cost of a card is a sum over sessions, and the text gave no result for a session that reports tokens and never a cost. | `Cost.costMicroUsd` is null when a part of the sum is not known: a model without a price, as before, or such a session. `reason` says which. |
| `CostSource` has the member `simulator`, and the rule for the weakest source named only the other two. | `Cost.source` and `MetricMoney.source` say that all spend has the source `simulator` in simulate mode. |
| The runtime table of section 4.4 gave the badge `gate_offline` after a daemon start without the limit that section 7.3 sets. | It now says: once M2-51 derives the badge; before that the badge is `unverified` throughout. |

## Follow-ups

No finding is deferred as a whole. Parts of the corrections belong to later tasks. Each is also in spec section 16 or 13.2.

| Task | What it has to do | From |
|---|---|---|
| M0-11 (`routes.md`, `stream.md`) | Its card lists five corrections to this document. Four are made now: the repeated hook exchange, the grace period behind `resolvable`, `answered_in_terminal` and the two gate warnings. M0-11 verifies them instead of making them; its two `grep` checks pass on the corrected document. The fifth is still to make: an audit value that carries a reason beside a known value. New for M0-11: the status code of an answer without a body. | R-3, R-9, R-13 |
| M0-12 (`lifecycle.md`) | What a heartbeat does when it names a session that no upsert recorded. Whether `working` stays is no longer open. | R-4, R-14 |
| M0-13 (store schema spec) | A key for spend events that keeps the sessions of one task apart, with the guard against a decrease inside one session. Columns for the stored members of section 4.4 and none for a derived or a runtime member. Whether `EnforcementEvidence.failMode` gets a column. | R-1, R-4 |
| M0-15 (collectors spec) | The git command that yields a status for each changed file and the mapping to `FileStatus`. Which files have null counts. The days that `FleetMetrics.repoDays` holds. | R-10, R-11 |
| M2-01 (control-plane spec) | The resolution matrix has to allow `approve` and `reject` on the items the policy engine opens, and say what a built-in action without an option does there. The length of the grace period, and whether it starts again at a daemon start. The cost source of the budget breaker has to give the sum over the sessions of a task; the plan words it for M2-20 as the latest spend row of the task. | R-4, R-6, R-9 |
| M2-39 (hook spec) | The window, the CLI versions and the session that decide the badge of a card with a live hook session. The deadline of the hook and the pause between two exchanges. The text of `HookExchangeResponse.stdout`. | R-2, R-9 |
| M2-70 | It adds `policyLabel` with the values enforced, heuristic and observed to a permission escalation. `RiskBasis` already has these three members, and `BlastRadius.basis` of a gated tool call carries the label of the matched policy row (spec section 9.2). The hook spec should say whether the second field is still needed. Seen while section 2.3 was corrected; no finding asked for it. | R-14 |
| The cards of M1-26, M1-08 and M1-36 | A change only if the owner moves the four identity values out of `agent` (open decision 3). | R-5 |

## Deviations

1. Form of the decision records. The task text names the record fields in general terms; the records follow `docs/adr/README.md` of M0-02 instead, as that file requires: first line `# ADR-NNNN: <title of the index>`, then `- Date:`, `- Status: Proposed`, `- Deciders: Repository owner, at gate M0-18`, then Context, Decision, Consequences, Alternatives. Both are `Proposed`, because a record written with an area spec stays so until the gate.
2. ADR-0016 is 93 lines. 80 of them are outside its table of measurements, which README rule 3 does not count. ADR-0004 is 80 lines.
3. The check script and its helpers are in the scratch directory, not in the repository. The branch has no test runner to hold them, and the brief asks for documents only. M1-01 turns check 1 into a Go test (`should_fail_when_a_spec_section_3_field_is_neither_present_nor_listed_as_dropped`). Sections 5.3 and 15 and the counts line of `spec.md` were written by a script (`finalize.py`, from the type tables and `examples.py`). The scripts are not in the repository; the orchestrating session keeps a copy outside it. A later task that edits those parts without the scripts edits them by hand and checks them with the commands of spec section 2.7. Those commands parse the examples. No command there covers the ownership table or the counts line, so these two are compared with the type tables by hand.
4. The spec sets 28 defaults the plan and the review leave open, among them the single id generator, the counter, the `sim-` marker, the guard rule and the text limits. The first version had 22; the corrections after its review removed one (`working`) and added seven. Each is marked in the text and listed in section 13.2 with its source and what changes otherwise. They are proposals for gate M0-18, not decisions.
5. One finding is resolved only in part. V2-01 lists an ingest path for tool-failure summaries; no plan task builds one, so the contract has no request type for it (section 13.2).
6. The spec is 2,760 lines. About 580 of them are the examples of section 15. The branch adds 3,286 lines (`git diff --stat develop...HEAD` at `06a4ffb`), all Markdown and no code: the deliverable is the document, and the plan counts only production code toward its limit of 400 lines per change and asks for the Markdown lines to be reported.
7. Two review findings are corrected here although the plan's notes for implementers give the corrections to M0-11, "in a commit of their own": the gate warnings (R-3) and the hook wait, the grace period and `answered_in_terminal` (R-9). The review rated the first as blocking and called the others binding if M0-11 missed them, and the fixer's job is to correct a valid finding in this document. M0-11 now verifies these four points (Follow-ups).
8. One review finding is declined as a change of shape (R-5). The document now states the behaviour and lists it as a default for the owner, which neither of the two changes the finding proposes does.
9. The corrections go beyond the text of some findings where a fix opened a question next to it: the rule for a runner that starts its counters again and the null cost of a sum with an unknown part (R-4), the badge of a hook session before M2-51 and of a simulated session (R-2), the order of two policy saves (R-7), and a table with the answer of every request, not only of the six the finding names (R-13).
10. The check script has 29 checks and 39 defect cases. It is still in the scratch directory and not in the repository, as in deviation 3.

## Proposed lessons

None. `tasks/lessons.md` is not changed.

## Last verified state

2026-12-26, 20:37 PST, after the final verification. `docs/spec-wire-entities` holds `b3cff5f` (the first version), `d050d18` and `d1a8606` (the corrections to `tasks/wire-contract-v1/spec.md`), `286ea6b` and `332f44a` (these notes), and `06a4ffb`, which merges `develop` at `08d08f7`. An independent verifier passed the task and left five points. The commit that adds this paragraph closes them: the size estimates in ADR-0004, the nullable members in amendment A-16, the four places in `spec.md` that named the plan outline, the size of the branch in deviation 6, and the scratch path and the note on the scripts in this file. `spec.md` still has 2,760 lines: 67 types, 423 fields, 47 enums, 25 proposed amendments, 28 defaults, 9 unverified statements and 16 examples. `docs/adr/0016-wire-conventions.md` is as in `b3cff5f`. Of the 14 review findings, 13 are corrected and 1 is declined with its evidence. Nothing is pushed, and no pull request is open.

Checks on these files:

| Check | Result |
|---|---|
| `check_spec.py`, unchanged, on a scratch copy that holds the documents of this task and the product spec | `29 of 29 checks pass; 67 types, 423 fields, 47 enums, 108 spec fields`. On the worktree itself it stops with `0 of 29 checks pass`: it accepts no record in `docs/adr/` beside the two of this task, and the merge brought five others. |
| `finalize.py` on the same copy | It rewrote the same text, so the generated parts are current. |
| The commands of spec section 2.7, on the worktree | `8 of 8 commands exit 0` |
| The four checks of `docs/adr/README.md`, on the worktree | They print nothing. |
| Relative links of the three changed documents | All resolve. |

Run G (one defect per case) was not repeated; its result under "Review" is for the files of `d1a8606`. Section 8.6 of `tasks/foundation-ci/spec.md` is aligned with this contract in the next commit; `tasks/M0-09/todo.md` records that.

Not verified: the facts of the review about Claude Code and GitHub, as before; what git prints on a release other than 2.56.1; and whether the later tasks named under "Follow-ups" take up their parts.

## Open decisions

For the owner, at gate M0-18:

1. The defaults of spec section 13.2, and the options of section 13.1. Seven defaults are new after the review. Four of them change what an operator or a runner meets, and are listed on their own as items 3 to 5. The other three are: the badge of a hook session before M2-51 and how a simulated session counts; the cost of a card as the sum over its sessions, with the weakest source named; and the answer of each request, with no body for five of them. One older default is extended: a runner cannot open `awaiting_input`.
2. Needs decision: `requiredChecks`. D-14 (a) counts a check as required when GitHub requires it or the repository's own list names it. No V1 task lets the operator edit that list (M2-21 and M2-35 leave it out), so it is empty in V1 and a repository without GitHub has no required check. Either a task adds the member to `RepoPolicyRequest` before the freeze at M1-05, or the plan records that the list arrives later.
3. Needs decision, from review finding R-5: where the four identity values that the daemon reads itself live (`gitAuthorName`, `gitAuthorEmail`, `githubActor`, `isPersonalAccount`). They are members of `agent`, as the card of M1-26 has them, so a card without a session does not show them, and the personal-login marker of the board appears only once a session attaches. The repository shows the warning either way (`RepoAudit.personalLoginMergesDetected`). Moving them to the card or to `PullRequest` shows them for an unmanaged worktree; it changes `AgentIdentity`, `TaskCard`, the cards of M1-26, M1-08 and M1-36, and it is a breaking change after the freeze at M1-05.
4. Needs decision, from review finding R-7: whether a policy save carries a precondition. Without one, two saves apply in the order they arrive and the later one wins, with an audit row for each change. With one, a stale form gets a conflict answer; that needs a revision of the policy in `Repo` and the value the form saw in `RepoPolicyRequest`.
5. Needs decision, from review findings R-6 and R-13: the action of each option the server writes (`approve` for "Pause", "Kill" and "Raise to", `reject` for "Not a loop"), and whether a runner may name the harness `claude-code` (refused here, with `simulator` and `unmanaged`).

For the sibling tasks, listed in spec section 16 and under "Follow-ups":

6. M0-11: the error codes this document names by meaning only (stale `seenSequence`, head mismatch, reused key, register first, real ingestion in simulate mode); the method of the policy route, since M2-21 names PATCH and the body is the complete set; the body limit that bounds `HookExchangeRequest.payload`; the status code of an answer without a body; the audit value with a reason beside a known value, which its card asks it to add to this document.
7. M0-12: which of `taskId`, `clientKey` and `worktreePath` wins in an upsert; the signal behind `waiting_background`; what a heartbeat does when it names a session that no upsert recorded.
8. M0-13, M0-15 and M2-01: the parts listed under "Follow-ups".
9. M2-39: what the daemon answers when `harnessSessionId`, `toolCallId` or `toolName` of a hook payload exceeds its limit; the source of `cliVersion`; the rules behind the three badges of a hook session.

For the plan:

10. The plan states for M0-38 that typed JSON imports fail under TypeScript 7.1.2. The review tested 6.0.3 only. M0-36 or M0-38 should record the result for 7.1.2.
11. The plan words the cost source of M2-20 as the latest spend row of the task. With counters per session it has to be the sum over the sessions of the task (spec sections 3.4 and 7.3).
12. M2-70 adds `policyLabel` to a permission escalation. v1 already carries the label of the matched policy row as `BlastRadius.basis` (spec section 9.2), so the plan or the hook spec should say whether the second field is still needed.

## Next action

The merge into `develop` by the orchestrating session. After that M0-11 (`routes.md`, `stream.md`) and M0-12 (`lifecycle.md`) build on this document, and the owner approves or changes the area spec at gate M0-18, with the open decisions above.
