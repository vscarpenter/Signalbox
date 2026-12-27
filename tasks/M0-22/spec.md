# M0-22 · TypeScript type generator and drift check

Risk: high. Public interface: the generated file is the contract that the UI compiles against, and the drift check
becomes a merge gate in CI (M0-41).

Area spec: [`tasks/wire-contract-v1/spec.md`](../wire-contract-v1/spec.md), sections 2.6 (row 6), 3 and 6. The Makefile
targets are in [`tasks/foundation-ci/spec.md`](../foundation-ci/spec.md), section 5.1. Both win where this file and they
differ. Decision record: [ADR-0004](../../docs/adr/0004-contract-source-of-truth.md), decisions 3 to 5, status Proposed.
Gate: "Gate M0-18 record" in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area specs as they are on
`develop` at `0800fa5`, under the owner's standing approval and not in the owner's own words.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

## Goal

`web/src/types/api.ts` is generated from the Go registry by a small program of this repository, and `make gen-check`
fails when the committed file differs from the Go source, so that the UI can never compile against types that the daemon
does not send.

## Inputs / Outputs

Input: `domain.WireContract()`, the registry of [M0-21](../M0-21/spec.md). The generator reads it by reflection and does
not change `internal/domain`.

### The program

`internal/tools/gents`, a Go program on the standard library and `internal/domain`. Exactly one flag is given:

| Call | Effect |
|---|---|
| `gents -out <path>` | Generates, then replaces the file through a temporary file beside it and a rename. The directory has to exist. |
| `gents -check <path>` | Does what `-out` does, into a temporary directory, and compares the two files byte for byte. It never writes to `<path>`. |

Exit status: 0 when the file was written or is up to date, 1 for everything else, a wrong call included. Messages go to
the standard error. The one for a difference has the path, the number of the first line that differs, that line in both
files, and `run "make gen"`.

### The generated file

| Part | Form |
|---|---|
| Header | Two comment lines: that `internal/tools/gents` generated the file and nobody edits it, and that `make gen` writes it again. No date and no path of a machine. |
| Order | The enums, then the structs, each in registry order. |
| Enum `TaskStage` | `export type TaskStage`, a union of string literals, then `export const taskStageValues`, an array of the same values, `as const`. |
| Struct `TaskCard` | `export interface TaskCard`, its members in Go field order under their JSON names, then `export const taskCardFields`, an array of these names, `as const`. |
| Primitive | No declaration. A member of that type is `string` or `number`, as the registry says. |
| Bytes | UTF-8, `\n` line ends, one newline at the end. |

The name of an array is the name of the type with its first letter in lower case, and `Values` or `Fields`. A type name
starts with an upper-case letter, so an array and a type never share a name.

| Go type of a member | TypeScript |
|---|---|
| An id, `Timestamp` or `Date` (a primitive that is a JSON string), `string` | `string` |
| `MicroUSD` (a primitive that is a JSON number), `int64`, which every count is | `number` |
| `bool` | `boolean` |
| A registered enum or struct | Its name |
| A pointer to one of these | `T \| null` |
| A slice of one of these | `T[]`, never null |

No member is optional and none has the type `any`.

### Makefile and repository

- `gen`: `go run ./internal/tools/gents -out web/src/types/api.ts`.
- `gen-check`: `go run ./internal/tools/gents -check web/src/types/api.ts`.
- `web/src/types/api.ts`, committed. It is the first file under `web/`; the task adds no `package.json`.
- `docs/testing.md` says how to write the file again, and that these tests of the unit tier use files.
- `.gitignore` has the name of the temporary file of `-out`, for one that a kill leaves behind.

## Constraints

- Standard library only. `go.mod` does not change. Neither target needs Node.
- Nothing is written before the whole output exists, so a registry that cannot be generated leaves every file alone.
- The product does not link the generator: `go list -deps ./cmd/signalbox` does not name it.
- Two runs on the same registry give the same bytes.
- The output holds only names and values of a plain form, so nothing in it needs an escape.
- `go test ./...` compares the committed file with the registry too, with the function that `-check` uses.

## Edge cases

Generation stops with an error that names the type, and the field where there is one, for each of these:

| Case | Why |
|---|---|
| A member that is a map, an interface value, a float, `time.Time`, a channel or a function | ADR-0004, decision 5 |
| A member whose struct or enum is not in the registry | The file would use a name that it does not declare. |
| A pointer to a slice, a slice of pointers, a slice of slices, an integer type other than `int64` | The contract has none, and an array is never null (area spec, section 3.7). |
| A field without a `json` name, with `-`, or with an option such as `omitzero` | The member would have another name, or could be absent, and no generated member is optional (area spec, section 3.6). |
| An embedded struct | It has no `json` name of its own. |
| A registered type whose name does not start with an upper-case letter or holds more than letters and digits | The file would export a lower-case interface, which is where every reserved word of TypeScript is, or one of a generic Go type, which is no TypeScript name. |
| Two enums or structs with one name | TypeScript would merge two interfaces of one name into one. |
| An enum without values, or with a value that is not letters, digits and underscores | An empty union does not compile. The contract has snake_case values and upper-case codes. |
| A primitive with a JSON kind other than string and number | The registry allows no other. |
| A registered struct that is no struct | It has no fields to walk. |

| Other case | Behavior |
|---|---|
| A type name that is also a global of the browser, such as `Date` | Not refused: the file would compile, because a module's own declaration wins. The registry has one such name today, `Date`, and a primitive is never declared. |
| Two members of a struct with one JSON name, or a field that is not exported and has a `json` tag | Not checked here. `encoding/json/v2` refuses to encode such a struct, so the golden test of `internal/domain` fails. |
| `-check` with a file that is missing | An error that names the file, not a difference. |
| The committed file is shorter or longer than the output, lacks the last newline or has `\r\n` line ends | A difference; the message shows the line in quotes, or says that there is no such line. |
| `-out` on a path that cannot be replaced, such as a directory | An error. The temporary file is removed. |
| `-out` on a symbolic link | The link is replaced by a plain file, and the file it led to keeps its text. `-check` follows a link. The tracked file is not a link. |
| `-out` or `-check` interrupted by a signal | A temporary file can stay behind, and it can be deleted. Git ignores the one of `-out`. The file at `<path>` is whole. |
| Two runs of `-out` at once | Each has a temporary file of its own. The last rename wins, and both write the same bytes. |

Rollback: revert the merge. Nothing uses the file before M0-36.

## Out of scope

| Item | Owner |
|---|---|
| Compiling the file with TypeScript | M0-36, whose `make typecheck` does it first |
| The TypeScript half of the fixture test, and the client code that uses the types | M0-38 |
| The CI job `gen-check` and its place in `make ci` | M0-41 |
| The types that the registry does not have yet | M1-01, M1-02 |
| The route document that `make gen` writes later | M1-03 |
| Complete label maps for the enums, and the freeze | M1-05 |
| A declaration for `StreamEvent`, which is not in the registry because it is no JSON value; the UI has `StreamEventName` and `streamEventNameValues` | M0-38 |
| A list of all types or all enums in the generated file, comments from the Go source, and run-time validators | Nobody: no card asks for one |
| Editing the command list of `AGENTS.md` | M0-41 drafts it, gate M0-43 decides |

## Data-loss recovery

Not applicable. The program writes one tracked file whose source is in the repository.

## Acceptance criteria and verification steps

All tests are in `internal/tools/gents`. Only the tests of rows 12 and 17 use the real registry; the others build a small
one. The tests of row 17 are in the integration tier, all others in the unit tier.

| # | Criterion | Proved by |
|---|---|---|
| 1 | An enum is an exported union of its values and an exported array of them, in the same order. | `should_emit_union_and_value_array_when_type_is_a_string_enum` |
| 2 | A pointer field is `T \| null`. | `should_emit_nullable_union_when_field_is_a_pointer` |
| 3 | A slice field is `T[]` and has no null. | `should_emit_non_null_array_when_field_is_a_slice` |
| 4 | Ids, timestamps and dates are `string`, money and counts `number`, a `bool` is `boolean`. | `should_map_ids_and_timestamps_to_string_and_money_and_counts_to_number` |
| 5 | Every interface has an exported list of its JSON names, in field order. | `should_export_field_list_with_json_names_when_type_is_a_struct` |
| 6 | The file is the header, the enums and the structs in registry order, with `\n` line ends and one at the end. | `should_emit_header_enums_and_interfaces_in_registry_order_when_registry_has_both` |
| 7 | Two runs give the same bytes, and the output has no date. | `should_emit_stable_output_when_run_twice_on_the_same_registry` |
| 8 | Each case of the first table of "Edge cases" is an error that names the culprit, and gives no output. | `should_fail_when_a_wire_type_uses_an_unsupported_kind`, `should_fail_when_a_member_has_no_plain_json_name`, `should_fail_when_a_type_name_is_no_exported_plain_name`, `should_fail_when_two_types_share_a_name`, `should_fail_when_an_enum_value_is_missing_or_not_plain`, `should_fail_when_a_primitive_is_neither_string_nor_number`, `should_fail_when_a_registered_struct_is_no_struct` |
| 9 | `-out` replaces the file by a rename of one beside it. The new one is readable for everyone, and no other file is left. | `should_replace_the_file_when_out_is_given`, `should_keep_the_old_text_for_a_reader_when_the_file_is_replaced` |
| 10 | When generation, a write to the temporary file, its mode, its closing or the rename fails, the program reports it, the old content stays and no temporary file remains. | `should_leave_existing_file_unchanged_when_generation_fails`, `should_leave_no_temporary_file_when_the_path_cannot_be_replaced`, `should_keep_the_old_file_when_the_temporary_file_cannot_be_written`, `should_report_each_error_when_the_temporary_file_is_closed` |
| 11 | A field that is added without `make gen` fails the check. The message names `make gen`, the path and the first line that differs, and the file keeps its bytes. | `should_fail_gen_check_when_a_go_field_is_added_without_regenerating`, `should_name_the_first_differing_line_when_files_differ`, `should_fail_gen_check_when_the_file_is_missing`, `should_leave_no_temporary_file_when_the_check_ends` |
| 12 | The committed file is what the real registry gives. | `should_report_no_drift_when_committed_file_matches_the_real_registry` |
| 13 | A call without a flag, with both, with another argument or with an unknown flag exits 1 and writes nothing. | `should_exit_1_and_write_nothing_when_the_call_is_wrong` |
| 14 | `make gen` changes nothing on the committed tree. After a field is added to a domain type, `make gen-check` exits non-zero and names `make gen`. | Tried once; recorded in `todo.md`. |
| 15 | The product does not link the generator, `go.mod` is unchanged, and both targets and the tests pass without Node on the `PATH`. | The commands below, and a run without Node that is recorded in `todo.md`. |
| 16 | `todo.md` reports `make gen` and `make gen-check` for the command list of `AGENTS.md`. | Read `todo.md`. |
| 17 | The built program with `-check` exits 0 on a copy of the committed file, and 1 on a changed copy. | `should_exit_0_when_the_file_is_up_to_date`, `should_exit_1_when_the_file_is_out_of_date` |

Checks, from the repository root. The four that are marked print nothing, and the others exit 0:

```sh
go test -race -tags=integration ./internal/tools/gents/...
make gen
git status --porcelain web/src/types/api.ts            # nothing
make gen-check
grep -nE '\?:|\bany\b' web/src/types/api.ts            # nothing
go list -deps ./cmd/signalbox | grep internal/tools/gents    # nothing
git diff --stat develop...HEAD -- go.mod go.sum        # nothing
make test
make test-nocgo
make fmt-check
make vet
```

The check of `git status` holds on a committed tree.

Unverified until M0-36: that TypeScript 7.1.2 accepts the file. TypeScript is not installed for this task. If M0-36
finds an error, the generator is changed on a branch of its own, never `api.ts` by hand.
