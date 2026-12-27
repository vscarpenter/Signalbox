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

The check script is `/tmp/claude-1000/s/785748654726/scratchpad/impl/M0-10/check_spec.py` (Python standard library only, run with `python3 -I`). It was written before any deliverable. The red run was recorded after part 1 of `spec.md` had been written, so it was taken twice: on an export of `main`, which is the state before this task, and on the worktree as it stood.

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

None exist to run. This worktree has no `go.mod`, no Go code, no `Makefile`, no frontend manifest and no CI file, so `go test`, `go build`, lint and typecheck were not run and cannot be. The checks above are the checks of this task.

## Deviations

1. Form of the decision records. The task text names the record fields in general terms; the records follow `docs/adr/README.md` of M0-02 instead, as that file requires: first line `# ADR-NNNN: <title of the index>`, then `- Date:`, `- Status: Proposed`, `- Deciders: Repository owner, at gate M0-18`, then Context, Decision, Consequences, Alternatives. Both are `Proposed`, because a record written with an area spec stays so until the gate.
2. ADR-0016 is 93 lines. 80 of them are outside its table of measurements, which README rule 3 does not count. ADR-0004 is 80 lines.
3. The check script and its helpers are in the scratch directory, not in the repository. The branch has no test runner to hold them, and the brief asks for documents only. M1-01 turns check 1 into a Go test (`should_fail_when_a_spec_section_3_field_is_neither_present_nor_listed_as_dropped`).
4. The spec sets 22 defaults the plan and the review leave open, among them the single id generator, the counter, the `sim-` marker, the guard rule and the text limits. Each is marked in the text and listed in section 13.2 with its source and what changes otherwise. They are proposals for gate M0-18, not decisions.
5. One finding is resolved only in part. V2-01 lists an ingest path for tool-failure summaries; no plan task builds one, so the contract has no request type for it (section 13.2).
6. The spec is 2,510 lines. About 530 of them are the examples of section 15.

## Proposed lessons

None. `tasks/lessons.md` is not changed.

## Last verified state

2026-12-26. `tasks/wire-contract-v1/spec.md` (2,510 lines: 67 types, 423 fields, 47 enums, 24 proposed amendments, 16 examples), `docs/adr/0004-contract-source-of-truth.md` and `docs/adr/0016-wire-conventions.md` are written and committed on `docs/spec-wire-entities` together with this file. The green run above was taken on exactly those files. Nothing is pushed, and no pull request is open.

## Open decisions

For the owner, at gate M0-18:

1. The defaults of spec section 13.2, and the options of section 13.1.
2. Needs decision: `requiredChecks`. D-14 (a) counts a check as required when GitHub requires it or the repository's own list names it. No V1 task lets the operator edit that list (M2-21 and M2-35 leave it out), so it is empty in V1 and a repository without GitHub has no required check. Either a task adds the member to `RepoPolicyRequest` before the freeze at M1-05, or the plan records that the list arrives later.

For the sibling tasks, listed in spec section 16:

3. M0-11: the error codes this document names by meaning only (stale `seenSequence`, head mismatch, reused key, register first, real ingestion in simulate mode); the method of the policy route, since M2-21 names PATCH and the body is the complete set; the body limit that bounds `HookExchangeRequest.payload`.
4. M0-12: whether `ReportedStage` keeps `working`; which of `taskId`, `clientKey` and `worktreePath` wins in an upsert; the signal behind `waiting_background`.
5. M2-39: what the daemon answers when `harnessSessionId`, `toolCallId` or `toolName` of a hook payload exceeds its limit; the source of `cliVersion`.

For the plan:

6. The outline of M0-38 states that typed JSON imports fail under TypeScript 7.1.2. The review tested 6.0.3 only. M0-36 or M0-38 should record the result for 7.1.2.

## Next action

Independent review of the commit on `docs/spec-wire-entities`. After that M0-11 (`routes.md`, `stream.md`) and M0-12 (`lifecycle.md`) build on this document, and the owner approves or changes the area spec at gate M0-18.
