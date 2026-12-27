# M0-21 · Skeleton wire types, error envelope and golden fixtures

Risk: high. Public interface: the UI and every client are tested against these types and fixtures.

Area spec: [`tasks/wire-contract-v1/`](../wire-contract-v1/spec.md), with the entity tables in `spec.md`, the error
codes in [`routes.md`](../wire-contract-v1/routes.md) and the stream envelope in
[`stream.md`](../wire-contract-v1/stream.md). It wins where this file and it differ.
Gate: "Gate M0-18 record" in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area spec as it is on
`develop` at `0800fa5`, under the owner's standing approval and not in the owner's own words.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

## Goal

`internal/domain` holds the wire types of the M0 slice, one registry of every wire type and enum, and golden JSON
fixtures written by a Go test, so that the generator, the server, the store and the UI tests share one checked
definition of the contract.

## Inputs / Outputs

Input: `spec.md` sections 3, 6, 7.1 to 7.3 and 15, `routes.md` sections 4 to 6 and `stream.md` sections 2 and 3.1 of the
area spec, [ADR-0004](../../docs/adr/0004-contract-source-of-truth.md), and the primitives of
[M0-20](../M0-20/spec.md).

### Types

Members have the names, the order, the types and the nullability of the approved tables. "Complete" means every row of
the table. A subset leaves out rows that M1-01 adds; the rows it has are final.

| Type | Members in this task | Extent |
|---|---|---|
| `Date` | A string `YYYY-MM-DD` (`spec.md` 3.3) | Complete |
| `ServerMeta` | `version`, `buildId`, `mode`, `contractVersion`, `serverTime`, `sessionRequired`, `priceTableDate` or null | Complete |
| `Repo` | `id`, `displayName` | Subset |
| `TaskCard` | `id`, `repoId`, `branch` or null, `agent` or null, `title`, `stage`, `lastHeartbeatAt` or null, `cost` | Subset |
| `AgentIdentity` | The seven members, each nullable | Complete |
| `Cost` | `source`; `costMicroUsd`, `tokens`, `reason`, `updatedAt`, each nullable | Complete |
| `Snapshot` | `server`, `repos`, `tasks` | Subset (`routes.md` 6 names M0-21 for these three) |
| `KeepAlive` | `serverTime` | Complete |
| `ErrorEnvelope` | `error`, `message` | Complete |
| `PayloadTooLargeError` | `error`, `message`, `limitBytes` | Complete |

`AgentIdentity` and `Cost` are complete because every member that the skeleton cannot fill is nullable. `Repo`,
`TaskCard` and `Snapshot` are subsets because some of their other members cannot be null and nothing fills them yet.

`KeepAlive` is here because M0-33 sends it and is no writer of `internal/domain`.

### Enums

`TaskStage` (7 values), `ServerMode` (2), `CostSource` (4), `StreamEventName` (9) and `ErrorCode` (26), each a string
type with one constant per value, in the order of its table. The name of a constant is the type name and the value:
`TaskStageNeedsYou`, `ErrorCodeNotFound`. So two enums that share a value never collide, as `CostSource` and the later
`Source` share `simulator`.

An enum has no decoder of its own. A client keeps a value it does not know, and a request refuses it (`spec.md` 3.8), so
the decision belongs to the caller: M1-02 and M1-04 check requests against the registry's values.

### Error types

This task registers `PayloadTooLargeError` alone, because M0-28 writes it. M1-03 registers the types of the other ten
codes with extra members: `VALIDATION_FAILED`, `HEAD_SHA_MISMATCH`, `ESCALATION_NOT_OPEN`,
`ESCALATION_NOT_RESOLVABLE`, `MERGE_GATE_BLOCKED`, `SCOPE_FROZEN`, `CONTROL_SEQUENCE_STALE`, `ACTION_NOT_SUPPORTED`,
`PRECONDITION_REFUSED` and `REPO_NOT_REGISTERED`. Their members need types that do not exist yet.

An error type writes out its two common members and embeds nothing, so that a walk over the fields of a struct finds
every member (M0-22).

### Stream event envelope

`StreamEvent` is the pair of name and data (`stream.md` 2.2). It is not a JSON value: the name goes into the `event:`
line and the data into the `data:` line. `NewStreamEvent(data)` takes the name from the type of the data, so a pair
that does not match cannot be made. The interface `StreamData` lists the types that have an event: here `Snapshot`,
`Repo`, `TaskCard` and `KeepAlive`. M1-01 adds a method to each new one. The data is a value, never a pointer or nil.
Nothing checks this, so the comment of the function says it.

### Registry

`WireContract()` returns a `WireRegistry` with three lists. The names in this section are new; the area spec leaves them
open.

| List | Entry | Content |
|---|---|---|
| `Primitives` | `WirePrimitive{Type, Kind}` | The eight ids, `Timestamp`, `Date` (JSON string) and `MicroUSD` (JSON number) |
| `Enums` | `WireEnum{Type, Values}` | Every enum, its values in table order |
| `Structs` | `WireStruct{Type, Samples}` | Every wire struct, `TokenCounts` too, with named sample values |

`Type` is a `reflect.Type`, whose name is the name on the wire side as well. `Kind` is a `jsontext.Kind`.

Types that are exported and not on the wire are on a list in the test, each with its reason: `IDGenerator`, `ValueError`,
`StreamEvent`, `StreamData` and the four registry types.

### Fixtures

One file per sample: `internal/domain/testdata/golden/<TypeName>.<sample>.json`, indented by two spaces, with a newline
at the end. ADR-0004 fixes no other layout. The test writes them only with `go test ./internal/domain/ -update`. Sample
values use fixed ids and times. A text in a sample shows a form and is not a ruling on wording. `docs/testing.md` says
how to run and to change them.

A sample card without an agent is never `queued`. `lifecycle.md` starts every card at `working` (section 3.1), and only
a runner's upsert, which has a session, gives `queued` (SE-7 and the grid in section 6.2). A test holds every sample to
this, also a card inside another sample.

Two groups of enum values cannot be in a fixture yet. The test lists them with the reason, and fails when an entry of
the list is in a fixture after all, or names a value that no enum has. So a value that no fixture shows cannot be
deleted unnoticed either:

- All of `StreamEventName`: the name stands in the `event:` line and never in JSON.
- The ten error codes whose type M1-03 registers. An `ErrorEnvelope` with such a code would break `routes.md` section 4.

### Split point and delivery

Part 1: `Date`, the read types, the registry, their fixtures and all checks. Part 2: the stream envelope, the error codes
and the error types with their fixtures. Part 1 builds and passes its tests alone.

The production code of the task passes 400 lines. So the branch goes into `develop` in two merges, back to back and with
one push: first the commit of part 1, `d23b5c6`, then the tip of the branch, which adds part 2 and the fixes of the
independent review. Each merge brings at most 400 lines of production code. What the review found in part 1 is thus on
`develop` only between the two merges.

## Constraints

- Standard library and `internal/clock` only. `go.mod` does not change.
- JSON through `encoding/json/v2` with its default options; the fixtures add only the indent.
- Every field has an explicit `json` name in camelCase and no option. A nullable field is a pointer. A list is a slice
  and never a pointer to one.
- The generator can walk every type: no map, interface value, float, `time.Time` or embedded struct in a wire struct.
  The type of a member is in the registry, or it is `string`, `bool` or `int64`, or a pointer to one of these or a list
  of them. No type is in the registry twice.
- Works with cgo off. The tests read files of their own package, need no build tag, and take less than 100 ms each.
- No fixture holds a machine path, the address of a person or a text in the form of a token.

## Edge cases

| Case | Behavior |
|---|---|
| A nil list | Encodes as `[]`. |
| A nullable field that is nil | Encodes as `null`; the member is there. |
| `Date` text that is not a real day in the form `YYYY-MM-DD`: `2026-02-30`, `2026-1-2`, a time, a number, `null` | Refused with a `ValueError` that does not repeat the input. The target keeps its value. |
| Encoding a `Date` that was never set | Not checked: it is written as `""`, as an id is. A date that can be unknown is a `*Date`. |
| A body with an enum value that this version does not know | Decodes, and keeps the value. |
| A body with an unknown member | The caller's options decide, as for every type of the package. |
| A body with `null` in a member that is not nullable | An id, a `Timestamp`, a `Date`, a `MicroUSD` and `TokenCounts` refuse it. In a member of another type it gives the zero value without an error. |
| `PayloadTooLargeError` read as `ErrorEnvelope` | Gives the two common members. |
| A fixture that is missing, or differs by one byte | The test fails, names the file and leaves it as it is. |
| A fixture without a sample, as after a type was removed | The test fails and names the file. `-update` does not delete it. |
| An exported type, an enum constant or a nullable field without its entry or sample | The test fails and names it. |
| An enum value that is deleted from the code and the registry | The test fails: a fixture or the list of values without one still names it. |
| A type that is registered twice, or a member whose type is not registered | The test fails and names it. |
| A sample name used twice for one type | Not possible: the samples of a type are a map, and a key that stands twice in its literal does not compile. |
| Encoding a `StreamEvent` itself | An error, because it has no exported field. Only its data is JSON. |

Rollback: revert the two merges, the later one first. Nothing outside the package uses the new types yet.

## Out of scope

| Item | Owner |
|---|---|
| The other members of `Repo`, `TaskCard` and `Snapshot`, and every other read-model type | M1-01 |
| Request types and their validation | M1-02 |
| The other ten error types with `CommitSHA`, `FieldError`, `ShaComparison` and `PreconditionReason`; the status of each code | M1-03, after M1-01 for the types that both use |
| Writing an error over HTTP; the first statuses | M0-28 |
| Refusing an unknown enum value in a request | M1-02, M1-04 |
| `TaskList`, `RepoList`, `EscalationList` and `TimelinePage` (`routes.md` section 6) | No card names them. They are due before the freeze (M1-05). |
| The freeze, the changelog rule and the final contract version | M1-05 |
| TypeScript types; the TypeScript half of the fixture test | M0-22; M0-38 |
| The broker; server-sent events, the meta, snapshot and stream routes | M0-30; M0-33 |
| Tables for repositories and tasks | M0-31 |
| Making a `Date` from a clock reading or a price table | M1-29; M2-54 |

## Data-loss recovery

Not applicable. The package has no I/O and touches no stored data. `-update` overwrites fixtures, which are tracked in
Git.

## Acceptance criteria and verification steps

All tests are in `internal/domain`. Each check of rows 2, 4 to 10, 17 and 18 is a function that a small bad input shows
to work and that then runs on the real package.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Each sample encodes to the bytes of its golden file. | `should_match_golden_file_when_each_registered_type_is_marshalled` |
| 2 | Each golden file decodes, with unknown members refused, to a value equal to its sample, and encodes to the same bytes again. | `should_decode_golden_file_back_to_an_equal_value_when_round_tripped`, `should_fail_when_the_text_has_an_unknown_member`, `should_fail_when_the_text_holds_another_value`, `should_fail_when_the_text_has_another_form` |
| 3 | A primitive encodes as the JSON kind that the registry gives. | `should_encode_as_the_registered_kind_when_a_primitive_is_marshalled` |
| 4 | A list of any registered struct is `[]`, whether it is nil or empty. | `should_emit_empty_array_not_null_when_a_list_field_is_empty` |
| 5 | Every exported type is in the registry or on the list of types off the wire, and that list has no stale entry. No type is in the registry twice. | `should_fail_when_an_exported_wire_type_is_missing_from_the_registry`, `should_fail_when_a_type_is_registered_twice` |
| 6 | The constants of each enum in the source are its values in the registry, in the same order. No exported constant lacks a type. | `should_list_every_enum_value_when_registry_is_enumerated` |
| 7 | The fixtures show every nullable field as null and set, and every enum value but the two listed groups, also inside a nested value. The list of these groups has no stale entry. | `should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it`, `should_find_a_value_when_it_is_behind_a_pointer_or_in_a_list` |
| 8 | Every field of a wire struct has a camelCase `json` name and no option. | `should_fail_when_a_wire_field_has_no_json_name_or_uses_an_omit_option` |
| 9 | Without `-update`, which is off by default, a difference is an error that names the file, and the file keeps its bytes. With it the file is written. | `should_only_compare_when_the_update_flag_is_not_given`, `should_fail_and_leave_the_file_unchanged_when_output_differs_and_update_is_not_set`, `should_fail_and_write_nothing_when_the_file_is_missing_and_update_is_not_set`, `should_pass_when_the_file_holds_the_output`, `should_write_the_file_when_update_is_set` |
| 10 | A file in the golden directory that belongs to no sample is an error that names it. | `should_fail_when_a_golden_file_matches_no_registered_sample` |
| 11 | A `Date` that is not a real day in the one form is refused; a real one comes back as it was. | `should_reject_date_when_text_is_not_a_real_day_in_the_one_form`, `should_return_the_same_text_when_date_is_a_real_day` |
| 12 | An event has the name that `stream.md` 3.1 gives to its data, and is no JSON value itself. | `should_name_the_event_after_its_data_when_a_stream_event_is_made`, `should_refuse_to_encode_when_the_event_itself_is_marshalled` |
| 13 | The answer for a payload that is too large decodes as `ErrorEnvelope`. | `should_give_code_and_message_when_an_error_with_extra_members_is_read_as_the_envelope` |
| 14 | An enum value that this version does not know survives a round trip. | `should_keep_the_value_when_an_enum_value_is_unknown` |
| 15 | Every member name, its order and nullability, and every enum value equal the approved tables. | A script outside the repository compares the fixtures and the constants with the Markdown tables; the run is recorded in `todo.md`. |
| 16 | One changed byte in a fixture, a new exported type, a new enum value and a new nullable field without a sample each make the suite fail and name the culprit. | Tried once each; the red runs are in `todo.md`. |
| 17 | The type of each member of a wire struct is one that the generator finds, as "Constraints" says. | `should_fail_when_a_member_has_a_type_the_generator_cannot_find` |
| 18 | No card in a sample is `queued` without an agent. | `should_fail_when_a_sample_card_is_queued_without_an_agent` |

Checks, from the repository root. Each exits 0, and the last two print nothing:

```sh
go test -race ./internal/domain/...
make test
make test-nocgo
make fmt-check
make vet
go list -deps ./internal/domain
go test ./internal/domain/ -update
git status --porcelain internal/domain/testdata
git diff --stat develop...HEAD -- go.mod go.sum
```

`go list -deps` names only packages of the standard library and of this module. The check of `git status` holds on a
committed tree.
