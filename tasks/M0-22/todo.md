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
- [x] Independent review; its five findings are fixed
- [x] Verification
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

After the review, `fillAndRename` first dropped the three errors, as a stub. Not committed. Two tests fail:

- `should_keep_the_old_file_when_the_temporary_file_cannot_be_written`: `error = nil, want one`, and `api.ts` is empty
- `should_report_each_error_when_the_temporary_file_is_closed`: `error = nil, want one`

`TestBinary` checks code that was there, so its red runs are on a copy with a wrong `main`, with `-tags=integration`:

- The status is ignored: `should_exit_1_when_the_file_is_out_of_date` with `exit status 0, want 1`
- The registry is empty: `should_exit_0_when_the_file_is_up_to_date` with `exit status 1` and `the file has "export type
  TaskStage =", the Go types give no such line`

## Green run

The same command, exit 0: 18 tests at `5c8e5d0`, 23 at `b1edce2`, 24 at `8ec758b`, 26 at `15ae200`, and 28 there with
`-tags=integration`. No test of the unit tier takes more than 10 ms; `TestBinary` takes half a second, for the build.
Statement coverage of the unit tier is 96.9 % at `15ae200`.

## Trials

A script outside the repository changed one thing at a time in a copy and ran the tests of the package: 74 changes on
the code of `8ec758b`, and 85 on that of `4210071` with both tiers. In the last run of each, at least one test failed
for each change, and the unchanged control passed.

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
| The error of the write, the mode or the closing dropped, one at a time or all | `should_keep_the_old_file_when_the_temporary_file_cannot_be_written`, `should_report_each_error_when_the_temporary_file_is_closed` |
| Another name for the temporary file | `should_leave_no_temporary_file_when_the_path_cannot_be_replaced` |
| A `main` that ignores the status, has an empty registry, drops the message or passes wrong arguments | The two tests of `TestBinary` |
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

The reviewer ran TypeScript 6.0.3, which another project on the machine already had, with `--noEmit` on copies of
`api.ts`, and reports that it accepts the file. Nothing was installed, and the run was not repeated here. Unverified
until M0-36: that TypeScript 7.1.2 accepts it.

## Checks

All exit 0 in the worktree at `15ae200`: `make ci`, which runs `fmt-check`, `mod-check`, `adr-check`, `vet`, `test` with
both tiers under the race detector, `build` and `test-nocgo`; `make gen-check`; and `make gen`, after which `git status`
shows no change.

- `go list -deps ./cmd/signalbox | grep internal/tools` prints nothing.
- `git diff --stat develop...HEAD -- go.mod go.sum` prints nothing. No dependency was added.
- `develop` has moved on since the branch began. `git merge-tree` finds no conflict with it at `468d9c4`. No check was
  run on a merged tree here. The reviewer merged `develop` at `d2b7df1` in a copy, where `gen-check`, `vet`, both tiers,
  `fmt-check` and `mod-check` passed.

Not checked: macOS, another release of Go, and the hosted CI. A push is not given.

## Differences from the card

None in what was built. More is refused than the card lists, because each of these would give a file that is wrong or
does not compile: a pointer to a slice, a slice of pointers or of slices, an integer other than `int64`, a `json` tag
that is missing or has an option, a type name that is not exported or is generic, two types with one name, an enum
without values or with a value that needs an escape, a primitive of another JSON kind, and a registered struct that is
none.

The card has tests with temporary files in the unit tier, and `docs/testing.md` allowed them only for the golden files.
It names the tests of `gents` as the second exception now. The test of the built program, which the review led to, is in
the integration tier.

## Deviations

- Size: 311 lines of Go by `wc -l` with comments and blank lines, and 11 added lines in the `Makefile`: 322, below the
  limit of 400. So one merge is enough. The card estimates 200.
- Not counted toward the limit: 680 lines of tests, 267 generated lines in `api.ts`, and Markdown.
- The tests of the package fail at `e4464df` and `19b3042`, which hold the red state. A `git bisect` has to skip them.
- The tests of a failed write call `fillAndRename` with a file that is open for reading or closed. No test fills a disk.
- Without a test: the recipes of the `Makefile`, and that the pattern in `.gitignore` matches. A test only holds the
  name of the temporary file to the form that the pattern has.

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
- M0-41: the acceptance row EX-M0-5 of `tasks/foundation-ci/spec.md` names `gents_test.go`. Its test is in
  `internal/tools/gents/files_test.go` now.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.

## Review

An independent review of `11c7f25` against `develop` had five findings, none of them blocking. All five are fixed.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: no test notices that the error of writing the temporary file is lost | IMPORTANT | Fixed in `ead52b5`. The code was right. Writing, mode, closing and rename are the function `fillAndRename` now, which takes the open file. | Before: with any of the three errors dropped, all 24 tests passed. After: each of the three fails a test. The built program under a file size limit of 1 KiB exits 1, `api.ts` keeps its text, and no other file is left. |
| R-2: no test runs `main` | NIT | Fixed in `4210071`: `TestBinary`, in the integration tier | Before: all tests passed with a `main` that ignores the status, and `make gen-check` exited 0 on a changed file; an empty registry in `main` passed too. After: both fail `TestBinary`. |
| R-3: a symbolic link at the path is replaced by a plain file | NIT | Fixed in `f272d39`: a row in the table of other cases of `spec.md`. No code. | Run: `-out` exits 0, the link is a plain file then, and the file it led to has the old text. `-check` reads through the link. |
| R-4: the temporary file of a killed run is not ignored | NIT | Fixed in `15ae200`: a pattern in `.gitignore`, and a sentence in `docs/testing.md` | A copy of the program that kills itself before the rename left `.api.ts.3135939022.tmp` and a whole `api.ts`. `git check-ignore` matches that name now and did not before; it does not match `api.ts`. A test fails when the program gives the file another name. |
| R-5: long test functions, and a test file of 578 lines | NIT | Fixed in `7c65296` and `ead52b5`: the tests of `files.go` are in `files_test.go`, and the failures of `TestOut` are a function of their own | The names of the tests and subtests were the same before and after the move. The files have 399 and 228 lines. `TestMembers`, `TestUnsupportedMembers`, `TestBadNames` and `TestCheck` stay longer than 40 lines: each is a list of named subtests, and a split would not read better. |

## Verification

An Opus agent that wrote no part of the task and did not review it verified the branch at `e1158b0` on 2026-12-27. Verdict:
pass, 25 of 26 criteria. The open one is that TypeScript 7.1.2 accepts `api.ts`, which M0-36 checks. Its own comparison of
`api.ts` with the Go registry and the area spec, 90 values and members, found no difference. On a trial merge onto `develop`
at `468d9c4`, `make ci`, `make test-nocgo` and `make gen-check` exit 0. Two minor points: the file name for M0-41, now under
"Notes for later tasks", and a commit without a body, which stays because history is not rewritten.

## Last verified state

`15ae200`, the last commit that changes a file outside this directory: every check above and the 85 trials, run by the
agent that fixed the findings. The runs in a clone, under "Trials", are from `8ec758b` and were not repeated. The
verification read `e1158b0`; only this file changed after that.

## Next action

The merge into `develop`. M0-36, M0-38 and M1-05
build on it.
