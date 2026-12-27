# M0-21 · Implement the skeleton wire types, the error envelope and golden fixtures

Risk: high. Public interface: these types and fixtures are the wire contract that the UI and every client are tested
against. A later change is a change of the contract. No data can be lost: the package reads and writes no file and no
table, and only a test with `-update` writes fixtures.

Branch: `feat/wire-skeleton-types`, created from `develop` at `06af46f`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## feat/wire-skeleton-types` and nothing else.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `06af46f`. It approves the
  area specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of
  the specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them. `git diff 0800fa5
  HEAD -- tasks/wire-contract-v1` prints nothing, so this task read the approved text.
- Area spec: [`spec.md`](../wire-contract-v1/spec.md) sections 3, 6 and 7,
  [`routes.md`](../wire-contract-v1/routes.md) sections 4 to 6 and [`stream.md`](../wire-contract-v1/stream.md)
  sections 2.2, 2.3 and 3.1. Decision record: [ADR-0004](../../docs/adr/0004-contract-source-of-truth.md), status
  Proposed.
- Task spec: [`spec.md`](spec.md). Card: M0-21 in `tasks/v1-plan/cards-M0.md`.

## Goal

`internal/domain` holds the wire types that the M0 slice needs, a registry of every wire type and enum, and golden
JSON fixtures that a Go test writes. The generator (M0-22), the server (M0-28), the store (M0-31) and the UI tests
(M0-38) then work from one checked definition of the contract.

## Scope

- `Date`, `ServerMeta`, `Repo` and `TaskCard` with their first members, `AgentIdentity`, `Cost`, `Snapshot`.
- The stream event envelope with its names, and `KeepAlive`.
- `ErrorCode`, `ErrorEnvelope` and `PayloadTooLargeError`.
- The registry with its samples, the golden fixtures, and the contract tests over both.

## Out of scope

The other members and types of the read model (M1-01), request types and validation (M1-02), the other ten error types
and the status of each code (M1-03), the freeze (M1-05), TypeScript (M0-22, M0-38), HTTP (M0-28, M0-33), the broker
(M0-30), tables (M0-31). The full list with owners is in `spec.md`.

## Plan

- [x] Read the brief, the card, the area spec, ADR-0004, the notes of the gate and of M0-20
- [x] Record the branch and `git status`; write this file
- [x] Task spec, committed alone
- [x] Part 1, the read types with the registry: fixtures written from the tables, stubs, tests, red run
- [x] Part 1: implementation, green run, checks, commit
- [x] Part 2, the envelopes: fixtures, stubs, tests, red run
- [x] Part 2: implementation, green run
- [x] The trials that the card asks for, each with its red run
- [x] Member names and values compared with the approved tables by a script
- [x] Project checks; self-review; staged diff inspected; commit
- [x] Independent review; its findings fixed or deferred, see "Review"
- [x] Verification
- [ ] Delivery into `develop` in two merges with one push, by the orchestrating session

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- The defaults of the area spec apply: among them the code strings, and the four identity values inside `agent`.
- D-06 at its default (a): a repository has an opaque id and a display name, never a path as its identity.

## Red run

Go 1.27.5 on linux/amd64. Each red run is `go test -race -count=1 ./internal/domain` in a copy of the module, in which
parts of the code are turned into stubs that compile. The stubs were made from code that was already written, so these
runs show that the tests fail without the behavior. They do not show that every test was written before its code.

The fixtures do not come from the Go code. Scripts outside the repository wrote them: for the read types from values
typed in from the type tables, for the error codes from the table in `routes.md`. So the tests compare the Go types
with something that the Go types did not make.

Part 1, stub 1: the check functions of the tests find nothing, and `Date` has a decoder that accepts everything. Exit
1. Among the failing tests:

- `should_reject_date_when_text_is_not_a_real_day_in_the_one_form`: `"2026-02-30": error = <nil>, want a ValueError`
- `should_fail_when_a_golden_file_matches_no_registered_sample`: `orphans = [], <nil>, want ["Known.old.json"
  "Removed.shown.json"]`
- `should_fail_and_leave_the_file_unchanged_when_output_differs_and_update_is_not_set`: `error = <nil>, want one that
  names` the file; `should_write_the_file_when_update_is_set`: the file holds the old text
- `should_fail_when_an_exported_wire_type_is_missing_from_the_registry`: `problems = [], want ["Both is in the
  registry and on the list of types off the wire" "Forgotten is neither in the registry nor on ...`
- `should_list_every_enum_value_when_registry_is_enumerated`: `problems = [], want ["badStage: the constant for
  \"added\" is not in the registry" ...`
- `should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it`: `problems = [], want ["badCard.Flags
  with a value is in no fixture" ...`
- `should_fail_when_a_wire_field_has_no_json_name_or_uses_an_omit_option`: `problems = [], want ["badTags.NoTag: the
  json tag is \"\" ...`
- `should_emit_empty_array_not_null_when_a_list_field_is_empty`: `problems = [], want ["badCard.flags: a list that is
  empty encodes as null, want []" ...`

Part 1, stub 2: the checks are real, and the types have no `json` tags. Exit 1. Among the failing tests:

- `should_match_golden_file_when_each_registered_type_is_marshalled`, 18 of 19 files:
  `testdata/golden/Repo.registered.json differs from the output, and only -update changes it`, with `"ID"` for `"id"`
- `should_decode_golden_file_back_to_an_equal_value_when_round_tripped`, the same 18: `cannot unmarshal JSON string
  into Go domain.Repo: unknown object member name "id"`
- `should_fail_when_a_wire_field_has_no_json_name_or_uses_an_omit_option`: `ServerMeta.Version: the json tag is "",
  want a camelCase name without an option`, and one line for each other field

Part 2, first run: `NewStreamEvent` returns an empty event, and nothing new is registered. Exit 1:

- `should_name_the_event_after_its_data_when_a_stream_event_is_made`: `domain.Repo has the event name "", want "repo"`
- `should_fail_when_a_golden_file_matches_no_registered_sample`: `testdata/golden/ErrorEnvelope.not_found.json belongs
  to no registered sample: remove the file`, and one line for each of the other 16 new files
- `should_fail_when_an_exported_wire_type_is_missing_from_the_registry`: `ErrorCode is neither in the registry nor on
  the list of types off the wire`, and one line for each of the other six new types

Part 2, second run, in the worktree with everything registered and no list of values that cannot be in a fixture. Exit
1:

- `should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it`: `StreamEventName snapshot is in no
  fixture`, 19 lines: the nine event names and the ten codes whose type M1-03 registers

Five tests passed in these runs, because a stub also accepts what is right or because they had no stub. The trials
below make each of them fail:

- `should_pass_when_the_file_holds_the_output`
- `should_keep_the_value_when_an_enum_value_is_unknown`
- `should_encode_as_the_registered_kind_when_a_primitive_is_marshalled`
- `should_refuse_to_encode_when_the_event_itself_is_marshalled`
- `should_give_code_and_message_when_an_error_with_extra_members_is_read_as_the_envelope`

## Green run

The same command in the worktree, exit 0, for each part. All 36 fixtures of the scripts passed on the first run and
without `-update`. `go test ./internal/domain/ -update` then changed no byte of them. Statement coverage is 100 %, and
`go test -count=30 ./internal/domain` passes.

## Trials

A script outside the repository changed one thing at a time in a copy and ran the tests: 39 changes. At least one test
failed for each, and the unchanged control passed. Every test of this task failed in a trial or in a red run. The
first five changes are those that the card asks for:

| Change | Failing test and key line |
|---|---|
| One byte of `Repo.registered.json` | `should_match_golden_file_when_each_registered_type_is_marshalled`: `testdata/golden/Repo.registered.json differs from the output, and only -update changes it`; the round trip fails too |
| `type Extra struct{}` | `should_fail_when_an_exported_wire_type_is_missing_from_the_registry`: `Extra is neither in the registry nor on the list of types off the wire` |
| A constant `TaskStagePaused` | `should_list_every_enum_value_when_registry_is_enumerated`: `TaskStage: the constant for "paused" is not in the registry` |
| The same constant, registered, without a sample | `should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it`: `TaskStage paused is in no fixture` |
| `Note *string` on `Repo` without a sample | The same test: `Repo.Note with a value is in no fixture`; both golden tests fail too |

The other 34 break the types, the registry, the fixtures, `Date`, the events and the check functions. One of them did
not compile in the first run of the script. It was corrected, two were added, and the whole script ran again. After the
fixes of the review it ran once more: 39 changes, a failing test for each.

## Comparison with the approved tables

A script outside the repository reads the Markdown tables of the area spec and compares: the constants of the five
enums with the rows, in order; the members of all 70 objects in the 37 fixtures with the 42 members of the 10 types,
in order, with their JSON types; the Go type of each field; and that each nullable member is in the fixtures both as
null and with a value. It prints `no difference`, also after the fixes of the review, which these numbers are from. With
one member and one code renamed in a copy it names both.

## Differences between the card and the area spec

The area spec was followed in each.

- Error codes. The card counts fifteen, from finding V2-06. `routes.md` has 26, and each has a constant.
- `ServerMeta`. The card names five members. The table has two more, `sessionRequired` and `priceTableDate`, so `Date`
  is built here.
- "Spend" on the task card is the member `cost`, an object of the type `Cost`. "Heartbeat time" is `lastHeartbeatAt`,
  and "repo" is `repoId`. The repo summary is the type `Repo`.
- "Together they show every enum value". `stream.md` puts an event name into the `event:` line and never into JSON,
  and an `ErrorEnvelope` with a code that has members of its own breaks `routes.md` section 4. The test lists these 19
  values with the reason, and an entry must go when a fixture shows its value.
- `KeepAlive` is not on the card. `stream.md` defines it, M0-33 sends it, and M0-33 is no writer of `internal/domain`.

## Checks

All exit 0 in the worktree, on the code of the last code commit, the fixes of the review included: `gofmt -l cmd
internal tools` (prints nothing), `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go
build -o /dev/null ./cmd/signalbox`, `make fmt-check`, `make vet`, `make test`, `make test-nocgo`, `go mod tidy -diff`.

- `go list -deps ./internal/domain`: the standard library, `internal/clock` and the package itself. `go.mod` is
  unchanged.
- No test of the package takes 100 ms, under the race detector too.
- After the last code commit, `go test ./internal/domain/ -update` left `git status --porcelain
  internal/domain/testdata` empty.
- Both steps of the delivery merge into `develop` at `00f3739` without a conflict (`git merge-tree`). In a copy of each
  merged tree `gofmt`, `go vet ./...` and `go test -race -count=1 ./...` passed. For the second step the integration
  tier passed as well.
- Part 1 alone: `gofmt`, `go vet`, `go build`, `go test -race` and `make test-nocgo` passed on its tree before the
  commit.

Not checked: a release of Go other than 1.27.5, and macOS. Nothing has generated or compiled TypeScript from the
registry yet (M0-22, M0-36).

## Deviations

- Size: 516 lines of production code by `wc -l`, over the limit of 400. So the branch is delivered in two merges, back
  to back and with one push, as `spec.md` says: first `d23b5c6` with 347 lines, then the tip with 169 more, which is
  part 2 (158) and the fixes of the review (11, all of them comments). Each step is below 400.
- The card estimates 210 lines. The rest is the 26 codes and nine event names, which stand once as constants and once in
  the registry, the samples (166 lines), and the complete tables of `ServerMeta`, `AgentIdentity` and `Cost`.
- Not counted toward the limit: 970 lines of tests, 448 lines in 37 fixtures, and Markdown.
- The code of both parts was written before the stubs, see "Red run". The tests of the fixes were written before the
  fixes, see "Review".
- `docs/testing.md` said that no test has a golden file yet. It now says how to change them.
- No dependency was added.

## Review

An independent reviewer read the change at `a5cbec8`: no blocking finding, two important ones and nine nits. Nine are
fixed in new commits and two are deferred, by a decision of the orchestrating session.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1 A value that no fixture shows can be deleted unnoticed | IMPORTANT | Fixed | An entry of `valuesNotInJSON` that is in no enum is a problem now. `HEAD_SHA_MISMATCH`, `SCOPE_FROZEN` or five event names deleted: exit 0 before, now a failure that names each. |
| R-2 The unmanaged card is `queued` without an agent | IMPORTANT | Fixed | Confirmed by TI-2, SE-7 and the grid in `lifecycle.md`. The card is `working`, `TaskCard.queued.json` has an agent, and `queuedProblems` holds every sample to the rule. |
| R-3 No test compares names and order with the approved tables | NIT | Deferred to M1-01, before the freeze at M1-05 | No difference exists today, see "Comparison with the approved tables". |
| R-4 No test notices when `-update` is on by default | NIT | Fixed | `should_only_compare_when_the_update_flag_is_not_given` |
| R-5 The comment on `TaskCard.Branch` | NIT | Fixed | It follows TI-4 and TI-5 now: only a card that is keyed by its path has no branch. |
| R-6 `NewStreamEvent` takes a pointer | NIT | Fixed | The comment of the function says it. A probe confirmed both: a pointer is skipped by the type switch, nil panics. |
| R-7 The package comment is out of date | NIT | Fixed | It names dates, enums and structs, and says which types refuse null. Probed for an enum, a string, a struct, `int64`, `bool`, an id and a token count. |
| R-8 The tier table in `docs/testing.md` | NIT | Fixed | The unit row points to the section on golden files, which names both tests that write to a temporary directory. |
| R-9 Members of unknown types, and types registered twice | NIT | Fixed | `should_fail_when_a_member_has_a_type_the_generator_cannot_find`, `should_fail_when_a_type_is_registered_twice` |
| R-10 Bad inputs for `coverageProblems` and `roundTrip` | NIT | Fixed | One test for a value behind a pointer and in a list, and one for each of the three checks of `roundTrip`. |
| R-11 Long and deeply nested test functions | NIT | Deferred to M1-01 | `TestRegistryIsComplete` got more cases, so it was split now. Nothing was added to the others that are too long. |

### Red and green runs of the fixes

Here each test ran before its fix. The command is `go test -race -count=1 ./internal/domain`.

1. The new tests in the worktree, with the two new checks as stubs that find nothing and everything else as it was
   reviewed. Exit 1:
   - `should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it`: the problems lack `badStage gone is on
     the list of values that cannot be in a fixture and is in no enum`
   - `should_fail_when_a_sample_card_is_queued_without_an_agent`: `problems = [], want ["Snapshot.wrong has a card that
     is queued without an agent"]`
   - `should_fail_when_a_type_is_registered_twice`: `problems = [], want ["Known is in the registry twice" "badStage is
     in the registry twice"]`
   - `should_fail_when_a_member_has_a_type_the_generator_cannot_find`: `problems = [], want ["badMembers.Price has the
     type float64, want a registered type ...`
2. The checks written, the samples unchanged. Exit 1, and the new rule finds the two wrong golden files:
   - `should_fail_when_a_sample_card_is_queued_without_an_agent`: `TaskCard.unmanaged has a card that is queued without
     an agent`, `Snapshot.two_tasks has a card that is queued without an agent`
3. The three golden files changed by a script and not by `-update`, the samples unchanged. Exit 1:
   - `should_match_golden_file_when_each_registered_type_is_marshalled`: `testdata/golden/TaskCard.unmanaged.json
     differs from the output, and only -update changes it`, and the same for `Snapshot.two_tasks.json`
   - `should_fail_when_a_golden_file_matches_no_registered_sample`: `testdata/golden/TaskCard.queued.json belongs to no
     registered sample: remove the file`
4. The samples corrected: exit 0. `-update` then changed no byte.

The other five new tests are for code that was right already, so they passed at once. For them and for the rest, a
script outside the repository made 18 changes in a copy, one at a time, on the reviewed commit and again after the
fixes. Among them are all changes that the reviewer reported as unnoticed for the findings that are fixed. On the
reviewed commit 17 of the 18 passed all tests; only a member that is a map was caught. After the fixes a test fails for
each of the 18:

- `-update` on by default: `-update is true by default, want false`
- The pointer case or the list case of the walk emptied: `badStage queued is in no fixture`, or `badStage working is in
  no fixture` and `badStage done is in no fixture`
- Each check of `roundTrip` removed alone: the test named after it. `error = <nil>` for another value and another form;
  for an unknown member the error of a different check.
- A member of the type `float64`, of an unexported struct and of an unexported enum: `Repo.Extra has the type float64,
  want a registered type ...`, and the same with the other types
- `Repo` or `Date` registered twice: `Repo is in the registry twice`, `Date is in the registry twice`

## Notes for later tasks

- M0-22: walk `WireContract()`. The type of a field is a registered type, `string`, `bool` or `int64`, or a pointer to
  one of these or a slice of them. No type is registered twice. `memberProblems` and `typeProblems` in
  `wirecheck_test.go` hold both, so the generator can stop with an error at anything else. `Type.Name()` is the name of
  the type and the `json` tag is the name of the member, without options. `StreamEvent` is not in the registry, because
  its data is an interface value.
- M0-28: `PayloadTooLargeError` is its own type and embeds nothing. Set its `Error` to `ErrorCodePayloadTooLarge`; the
  type does not do it.
- M0-30, M0-33: make an event with `NewStreamEvent(card)` from a value and not from a pointer. Both compile, and a
  type switch on `Data()` for `TaskCard` does not match a `*TaskCard`. `Name()` is the `event:` line and the JSON of
  `Data()` the `data:` line.
- M0-31, M0-33, M0-34, M0-38: the card of an unmanaged worktree starts at `working` and has a null agent, as in
  `TaskCard.unmanaged.json`. Only a card with an agent is `queued`. So M0-34, which picks the stages of the start-up
  cards, gives a queued card a harness other than `unmanaged`.
- M3-14: the launcher creates a card at `queued` before a session attaches. Its spec has to change section 3.1 of
  `lifecycle.md`, and `queuedProblems` with it.
- M0-31, M0-33: a card without spend has the source `none`, a null cost and a reason. A cost without tokens has null
  tokens, as in `Cost.simulator.json`.
- M0-33: there is no constant for the contract version. The table says 1.
- M1-01: add the other members of `Repo`, `TaskCard` and `Snapshot` in table order. `AgentIdentity` and `Cost` are
  complete. Each new type with an event needs a method `streamEventName`.
- M1-01: `should_reject_escalation_status_overridden_when_decoding`,
  `should_accept_check_status_unknown_and_reject_an_unlisted_status_when_decoding` and the acceptance line "decoding an
  escalation that carries it returns an error" of its card want a decoder that refuses an unlisted enum value
  (`EscalationStatus`, `CheckStatus`).
  The enums here have none, because section 3.8 of the contract makes a client keep an unknown value, and a Go client
  such as the CLI decodes the same types.
- M1-03: with each new error type, remove its code from `valuesNotInJSON` in `registry_test.go`. The test fails until
  then.

### Follow-ups

Two findings of the review are deferred:

- M1-01, before the freeze at M1-05 (R-3): make the comparison of the Go types with the Markdown tables of the area spec
  a Go test. Until then no test in the repository notices a member or a code with a wrong name once `-update` has run,
  or two enum values that are swapped in the constants and in the registry. Only the reader of the diff does. It
  compares names, order, type, null and enum values with sections 6 and 7 of `spec.md`, sections 5, 5.1 and 6 of
  `routes.md` and sections 2.3 and 3.1 of `stream.md`. The entity tables have a fixed form. The error types do not:
  `ErrorEnvelope` has no table, and one table by code has the extra members of all of them. The types that are a subset
  of their table are a short list: `Repo`, `TaskCard` and `Snapshot`.
- M1-01: `typeProblems` accepts a registered type that is not exported, and M0-22 would then write an interface with a
  lower-case name. Report a registered type that is missing from `source.types` too.
- M1-01: a sample holds an empty list and not a nil one. With nil the round trip fails, and its message shows `[]` on
  both sides.
- M1-01 (R-11): when it adds to one of these, split it. Over 40 lines are `TestGoldenFiles` (48), `TestWireForm` (43)
  and `TestCheckGolden` (41). `listProblems` and `coverageProblems` nest four levels deep.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- For the plan, before the freeze at M1-05: no card names the task that builds `TaskList`, `RepoList`,
  `EscalationList` and `TimelinePage` of `routes.md` section 6. Nothing here waits for it.
- For M1-01: whether an enum of the read model refuses an unlisted value when Go decodes it, see the notes above.

## Last verified state

`d685111`, the last commit of this branch that changes a Go file: every check above, run by the fixer after the review.
The commits after it change only this file.

Verification, 2026-12-27: an Opus agent that wrote no part of the task verified `c4db76e`. Verdict: pass, with nothing
blocking, nothing important and four minor points. Both trial merges onto `develop` at `00f3739` are clean, and
`make ci` and `make test-nocgo` pass after the second. The production lines are 347 and 169. The orchestrating session
then put the four points into the notes above. No code changed after the verification.

## Next action

The orchestrating session merges the branch into `develop` in two steps, back to back and with one push: first `d23b5c6`, then the tip. M0-22, M0-28, M0-30 and M0-31
build on it.
