# M0-21 · Implement the skeleton wire types, the error envelope and golden fixtures

Risk: high. Public interface: these types and fixtures are the wire contract that the UI and every client are tested
against. A later change is a change of the contract. No data can be lost: the package reads and writes no file and no
table, and only a test with `-update` writes fixtures.

Branch: `feat/wire-skeleton-types`, created from `develop` at `06af46f`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## feat/wire-skeleton-types` and nothing else.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `06af46f`. It approves the area
  specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of the
  specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them.
  `git diff 0800fa5 HEAD -- tasks/wire-contract-v1` prints nothing, so this task read the approved text.
- Area spec: [`spec.md`](../wire-contract-v1/spec.md) sections 3, 6 and 7,
  [`routes.md`](../wire-contract-v1/routes.md) sections 4 to 6 and [`stream.md`](../wire-contract-v1/stream.md)
  sections 2.2, 2.3 and 3.1. Decision record: [ADR-0004](../../docs/adr/0004-contract-source-of-truth.md), status
  Proposed.
- Task spec: [`spec.md`](spec.md). Card: M0-21 in `tasks/v1-plan/cards-M0.md`.

## Goal

`internal/domain` holds the wire types that the M0 slice needs, a registry of every wire type and enum, and golden JSON
fixtures that a Go test writes. The generator (M0-22), the server (M0-28), the store (M0-31) and the UI tests (M0-38)
then work from one checked definition of the contract.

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
- [ ] Part 2, the envelopes: fixtures, stubs, tests, red run
- [ ] Part 2: implementation, green run
- [ ] The trials that the card asks for, each with its red run
- [ ] Member names and values compared with the approved tables by a script
- [ ] Project checks; self-review; staged diff inspected; commit

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- The defaults of the area spec apply: among them the code strings, and the four identity values inside `agent`.
- D-06 at its default (a): a repository has an opaque id and a display name, never a path as its identity.

## Red run

Go 1.27.5 on linux/amd64. The fixtures were there first: a script outside the repository wrote them from the type
tables, so the tests compare the Go types with something that the Go types did not make. Each red run is
`go test -race -count=1 ./internal/domain` in a copy of the module whose code is turned into stubs that compile.

Part 1, stub 1: the check functions of the tests find nothing, and `Date` has a decoder that accepts everything. Exit 1.
Among the failing tests:

- `should_reject_date_when_text_is_not_a_real_day_in_the_one_form`: `"2026-02-30": error = <nil>, want a ValueError`
- `should_fail_when_a_golden_file_matches_no_registered_sample`: `orphans = [], <nil>, want ["Known.old.json"
  "Removed.shown.json"]`
- `should_fail_and_leave_the_file_unchanged_when_output_differs_and_update_is_not_set`: `error = <nil>, want one that
  names` the file; `should_write_the_file_when_update_is_set`: the file holds the old text
- `should_fail_when_an_exported_wire_type_is_missing_from_the_registry`: `problems = [], want ["Both is in the registry
  and on the list of types off the wire" "Forgotten is neither in the registry nor on ...`
- `should_list_every_enum_value_when_registry_is_enumerated`: `problems = [], want ["badStage: the constant for \"added\"
  is not in the registry" ...`
- `should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it`: `problems = [], want ["badCard.Flags with
  a value is in no fixture" ...`
- `should_fail_when_a_wire_field_has_no_json_name_or_uses_an_omit_option`: `problems = [], want ["badTags.NoTag: the json
  tag is \"\" ...`
- `should_emit_empty_array_not_null_when_a_list_field_is_empty`: `problems = [], want ["badCard.flags: a list that is
  empty encodes as null, want []" ...`

Part 1, stub 2: the checks are real, and the types have no `json` tags. Exit 1. Among the failing tests:

- `should_match_golden_file_when_each_registered_type_is_marshalled`, 18 of 19 files:
  `testdata/golden/Repo.registered.json differs from the output, and only -update changes it`, with `"ID"` for `"id"`
- `should_decode_golden_file_back_to_an_equal_value_when_round_tripped`, the same 18: `cannot unmarshal JSON string into Go
  domain.Repo: unknown object member name "id"`
- `should_fail_when_a_wire_field_has_no_json_name_or_uses_an_omit_option`: `ServerMeta.Version: the json tag is "", want a
  camelCase name without an option`, and one line for each other field

## Green run

Part 1, the same command in the worktree, exit 0. The fixtures of the script passed on the first run and without
`-update`. `go test ./internal/domain/ -update` then changed no byte of them.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.

## Last verified state

Nothing is built yet.

## Next action

Commit `spec.md`, then build part 1.
