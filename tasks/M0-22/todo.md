# M0-22 · Build the TypeScript type generator and the drift check

Risk: high. Public interface: the generated file is the contract that the UI compiles against, and the drift check
becomes a merge gate in CI (M0-41). No data can be lost: the program writes one tracked file whose source is in the
repository.

Branch: `feat/ts-type-generator`, created from `develop` at `3d6abcf`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## feat/ts-type-generator` and nothing else.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `3d6abcf`. It approves the area
  specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of the
  specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them. `git diff 0800fa5 HEAD --
  tasks/wire-contract-v1 tasks/foundation-ci docs/adr` printed nothing, so this task read the approved text.
- Area specs: [`tasks/wire-contract-v1/spec.md`](../wire-contract-v1/spec.md) sections 2.6, 3 and 6, and
  [`tasks/foundation-ci/spec.md`](../foundation-ci/spec.md) section 5.1. Decision record:
  [ADR-0004](../../docs/adr/0004-contract-source-of-truth.md), status Proposed.
- Task spec: [`spec.md`](spec.md). Card: M0-22 in `tasks/v1-plan/cards-M0.md`.

## Goal

`web/src/types/api.ts` is generated from the Go registry, and `make gen-check` fails when the committed file differs
from the Go source.

## Scope

- `internal/tools/gents` with `-out` and `-check`, on the standard library.
- `make gen` and `make gen-check`.
- The first `web/src/types/api.ts`.
- A section in `docs/testing.md`.

## Out of scope

Compiling the file (M0-36), the TypeScript half of the fixture test (M0-38), the CI job and `make ci` (M0-41), new wire
types (M1-01, M1-02), the route document (M1-03), label maps and the freeze (M1-05). `spec.md` has the whole list.

## Plan

- [x] Read the brief, the card, the area specs, ADR-0004, the notes of M0-21
- [x] Record the branch and `git status`; write this file
- [x] Task spec, committed alone
- [x] Part 1, the generator with `-out` and `make gen`: stubs, tests, red run, commit
- [x] Part 1: implementation, green run, the generated file, commit
- [x] Part 2, `-check` and `make gen-check`: stubs, tests, red run, commit
- [x] Part 2: implementation, green run, commit
- [x] The trials of the acceptance criteria, and one trial for each rule of the code
- [x] Project checks; self-review; staged diff inspected; commit
- [ ] Independent review and verification
- [ ] Merge into `develop`, by the orchestrating session

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- D-03 at its default (a): no code-generation module and no npm package.
- The names `taskStageValues` and `taskCardFields` are a choice of this task. No document names the arrays.

## New commands for the list in AGENTS.md

Both work from the repository root and need only Go. `AGENTS.md` is not edited here: M0-41 drafts the edit, and gate
M0-43 decides it.

- `make gen` writes `web/src/types/api.ts` from the Go wire types. Run it after a change of a type in `internal/domain`.
- `make gen-check` fails when that file is not what `make gen` would write.

## Red run

Go 1.27.5 on linux/amd64. The command is `go test -race -count=1 ./internal/tools/gents`. Each part has a commit with
the tests and stubs that compile, in front of the commit with the code, so both runs can be repeated.

Part 1, commit `e4464df`, exit 1. `typeScript` returns nothing and `run` returns 0. All 18 tests fail on their
assertions, among them:

- `should_emit_union_and_value_array_when_type_is_a_string_enum` and
  `should_emit_nullable_union_when_field_is_a_pointer`: an empty `output:`, then `want a part` and the text
- `should_fail_when_a_wire_type_uses_an_unsupported_kind`, 14 cases: `output "", error <nil>, want none and one that
  holds "Float.Bad has the type float64,"`
- `should_leave_existing_file_unchanged_when_generation_fails`: `exit status 0, message "", want 1 and one that names
  Priced.Price`

Part 2, commit `19b3042`, exit 1. `check` and `compare` find nothing. Five tests fail:

- `should_fail_gen_check_when_a_go_field_is_added_without_regenerating`: `after: exit status 0, want 1`, and `want a
  part` with `run "make gen"`
- `should_name_the_first_differing_line_when_files_differ`: `changed: error <nil>, want one that holds at line 2: the
  file has "b", the Go types give "x"`
- `should_fail_gen_check_when_the_file_is_missing`: `exit status 0, message "", want 1 and one that names` the path
- `should_leave_no_temporary_file_when_the_check_ends`: `error = nil, want one`
- `should_exit_1_and_write_nothing_when_the_call_is_wrong`, with both flags: `exit status 0`

`should_report_no_drift_when_committed_file_matches_the_real_registry` passed on the stub, because a stub also accepts
what is right. The trials below make it fail.

## Green run

The same command, exit 0: 18 tests at `5c8e5d0`, 23 at `b1edce2`, 24 at `8ec758b`. No test takes more than 10 ms.
Statement coverage was 96.1 % at `b1edce2`.

## Trials

A script outside the repository changed one thing at a time in a copy and ran the tests of the package: 74 changes. In
the last run, on the code of `8ec758b`, at least one test failed for each, and the unchanged control passed.

The first run, at `b1edce2`, found two rules without a test: writing the file in place, and making the temporary file
in another directory. `should_keep_the_old_text_for_a_reader_when_the_file_is_replaced` was written for them after the
code. It fails for each of the two changes. Four other changes did not compile in the first run and were corrected.

| Change | Failing test |
|---|---|
| A field on `domain.Repo`, a value on `ServerMode`, a member of the type `float64`, or one changed word in `api.ts` | `should_report_no_drift_when_committed_file_matches_the_real_registry` |
| Each of the three name patterns loosened: its start, its end, an empty text, one more character | The test for that kind of name |
| Each check of the generator removed alone | The `should_fail_when_...` test named after it |
| A pointer without `null`, a slice with it, an optional member, a list without `as const` or in another order | The test for that form |
| The temporary file or directory left behind, the file written before the error is seen, the mode 600 | The tests of `-out` and `-check` |
| The line counted from 0, the sides swapped, no quotes, a message without the path or `make gen` | `should_name_the_first_differing_line_when_files_differ`, `should_fail_gen_check_when_a_go_field_is_added_without_regenerating` |

By hand, in a clone of the branch at `8ec758b`:

- A member `slug` added to `domain.Repo`, without `make gen`. `make gen-check` exits 2, the status of make for a
  failed recipe: `gents: web/src/types/api.ts differs from the Go types at line 148: the file has "}", the Go types
  give "  slug: string;"; run "make gen" and commit the file`. With the member taken out again it exits 0.
- `make gen` twice: `git status --porcelain web/src/types/api.ts` prints nothing after each run.
- With a `PATH` on which neither `node` nor `npm` is found, no `web/node_modules` and cgo off: `make gen-check`, `make
  gen` and `go test -count=1 ./...` exit 0.

## The generated file

- 5 enums and 10 interfaces, 15 arrays. `grep -nE '\?:|\bany\b' web/src/types/api.ts` prints nothing.
- Node 26.15.1 loads a file of TypeScript by removing the types. That parses the file and checks no type. A script
  outside the repository loaded `api.ts` this way: each array equals the members or the values that stand beside it,
  and the members of each of the 37 golden fixtures equal the list of their type, in order.
- Names. The type names of the registry, and all 114 names of enums and read types and requests in sections 6 to 8 of
  the area spec, were compared with the global names in the type files of a TypeScript 6.0.3 that was already on the
  machine. Only `Date` is one. It is a primitive, and the file declares no primitive. No word that TypeScript reserves
  can be a type name, because all of them start with a lower-case letter and the generator refuses such a name.

Unverified until M0-36: that TypeScript 7.1.2 accepts the file. TypeScript is not installed for this task, and no
compiler has read the file.

## Checks

All exit 0 in the worktree at `8ec758b`: `make ci`, which runs `fmt-check`, `mod-check`, `adr-check`, `vet`, `test` with
both tiers under the race detector, `build` and `test-nocgo`; and `make gen-check`.

- `go list -deps ./cmd/signalbox | grep internal/tools` prints nothing.
- `git diff --stat develop...HEAD -- go.mod go.sum` prints nothing. No dependency was added.

Not checked: macOS, another release of Go, and the hosted CI. A push is not given.

## Differences from the card

None in what was built. More is refused than the card lists, because each of these would give a file that is wrong or
does not compile: a pointer to a slice, a slice of pointers or of slices, an integer other than `int64`, a `json` tag
that is missing or has an option, a type name that is not exported or is generic, two types with one name, an enum
without values or with a value that needs an escape, a primitive of another JSON kind, and a registered struct that is
none.

The card has tests with temporary files in the unit tier, and `docs/testing.md` allowed them only for the golden files.
It names the tests of `gents` as the second exception now.

## Deviations

- Size: 304 lines of Go by `wc -l` with comments and blank lines, and 11 added lines in the `Makefile`: 315, below the
  limit of 400. So one merge is enough. The card estimates 200.
- Not counted toward the limit: 578 lines of tests, 267 generated lines in `api.ts`, and Markdown.
- The tests of the package fail at `e4464df` and `19b3042`, which hold the red state. A `git bisect` has to skip them.
- Without a test: that an error of writing, of the mode or of closing the temporary file is returned, and the function
  `main`, which only the two make targets run. No test runs the recipes of the `Makefile`.

## Notes for later tasks

- M0-36: `make typecheck` is the first compiler that reads `api.ts`. An error there is fixed in
  `internal/tools/gents/typescript.go` on a branch of its own, never in `api.ts`. Biome must leave the file alone.
- M0-38: the list for `TaskCard.unmanaged.json` is `taskCardFields`: the type name with its first letter in lower
  case, and `Fields`. The arrays are `as const`, so `includes` takes only a known value; widen the array to `readonly
  string[]` to look up a text from the wire. Which event has which data is not in the file, because `StreamEvent` is
  not in the registry; `StreamEventName` and `streamEventNameValues` are.
- M0-41: the CI job and the step of `make ci`. Until then `go test ./...` finds drift too.
- M1-01, M1-02: run `make gen` in the same commit as the change of a type, or the unit tier fails. A registered type
  that is not exported stops the generator now, which the notes of M0-21 leave open.
- M1-03: the recipes stay as they are, and `-out` and `-check` take the path of `api.ts` alone. So the program has to
  find the path of `docs/api/routes.md` itself.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.

## Last verified state

`8ec758b`, the last commit of the implementation that changes a file outside this directory: every check and trial
above, run by the implementer. An independent review and a verification follow; whoever does the fixes, or the
orchestrating session, records their results here.

## Next action

The independent review of `git diff develop...feat/ts-type-generator`, then the verification, then the merge into
`develop`. M0-36, M0-38 and M1-05 build on it.
