# M0-20 · Implement the wire primitives: ids, timestamps, money and token counts

Risk: high. Public interface: these types fix how every id, time, amount and token count looks in API responses,
stream events and stored rows. A later change is a change of the wire contract. No data can be lost: the package
reads and writes no file and no table.

Branch: `feat/wire-primitives`, created from `develop` at `cf6c0ce`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## feat/wire-primitives` and nothing else.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `cf6c0ce`, opens this task.
  It approves the area specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It
  names the commit of the specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them.
  `git diff 0800fa5 HEAD -- tasks/wire-contract-v1` prints nothing, so this task read the approved text.
- Area spec: [`tasks/wire-contract-v1/spec.md`](../wire-contract-v1/spec.md), sections 2.3, 3.1 to 3.6 and 7.3.
  Decision record: [ADR-0016](../../docs/adr/0016-wire-conventions.md), status Proposed.
- Task spec: [`spec.md`](spec.md). Card: M0-20 in `tasks/v1-plan/cards-M0.md`.

## Goal

`internal/domain` holds the typed ids with their generator, `Timestamp`, `MicroUSD` and `TokenCounts`. Each has one
JSON form and one storage form, so no later type, handler or table carries an id as a bare string, a time as a bound
`time.Time` or money as a floating-point number.

## Scope

- Eight id types with a parser and a decoder that validates, and the one generator that makes ids.
- `Timestamp`, `MicroUSD`, `TokenCounts`, and one error type for a value that breaks its rule.
- Unit tests beside them.

## Out of scope

Entity types, the registry and golden fixtures (M0-21), TypeScript (M0-22), tables (M0-31), the simulator's seed
(M0-34), the mode that sets the marker (M0-35), request validation (M1-02), budget arithmetic (M2-20). The full list
with owners is in `spec.md`.

## Plan

- [x] Read the brief, the card, the area spec, ADR-0016, the notes of the gate and `internal/clock`
- [x] Record the branch and `git status`; write this file
- [x] Task spec, committed alone
- [x] Stubs, tests, red run
- [x] Implementation, green run
- [x] Rules broken one at a time in a copy, to show that a test notices
- [x] Project checks; self-review; staged diff inspected; commit
- [x] Findings of the independent review fixed, see "Review"

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- The single generator, the counter and the marker `sim-` are defaults of the area spec (its section 13.2). They
  apply until the owner says otherwise.
- `ParseTaskID` and its siblings, `IDGenerator`, `NewIDGenerator`, the `New...ID` methods, `NewTimestamp` and
  `ValueError` are names this task chose, because the area spec names only the wire types. M0-21 keeps a list of
  exported types that are not on the wire: `IDGenerator` and `ValueError` belong on it.

## Red run

Go 1.27.5 on linux/amd64. `go test -race -count=1 ./internal/domain`, exit 1, against stubs that compile: the parsers
accept everything, the generator returns `""`, a timestamp and money encode as `null`, and `TokenCounts` has no JSON
names. 26 of the 30 subtests fail on their assertions. For example:

- `should_reject_id_when_prefix_does_not_match_its_type`: `error = <nil>, want a ValueError`
- `should_sort_ids_by_creation_time_when_generated_with_the_manual_clock`: `id 0 is "" and id 1 is "", want them in
  ascending order`
- `should_write_the_layout_of_the_wire_spec_when_time_and_random_bytes_are_known`: `id = "", want
  "repo_01a2b32f-2d92-7000-8000-000000000001"`
- `should_return_distinct_ids_when_generated_concurrently_at_one_clock_instant`: `1 distinct ids, want 800`
- `should_round_trip_timestamp_as_utc_milliseconds_when_input_has_an_offset`: `comes back as null, want
  "2026-12-26T08:00:00.123Z"`
- `should_marshal_money_as_integer_micro_usd_when_value_is_a_fractional_dollar`: `encoded = null, want 1250000`
- `should_reject_negative_token_count_when_decoding`: `-1: error = <nil>, want a ValueError`

Four subtests pass on the stubs, because a stub also accepts what is valid:
`should_return_the_same_text_when_id_is_canonical`, `should_leave_a_nullable_field_nil_when_json_is_null`,
`should_keep_the_syntax_error_when_json_is_cut_off` and
`should_follow_the_options_of_the_caller_when_token_counts_have_an_unknown_member`. The changes under
"Rules broken on purpose" make the first, the third and the fourth fail. That section says why not the second.

## Green run

The same command, exit 0, all 30 subtests. `-count=30` passes too. Statement coverage is 100 %.

## Rules broken on purpose

A script outside the repository broke one rule at a time in a copy of the package and ran the same command: 59
changes, among them no lock, a lock that stays held after a panic, a counter that does not rise, is full one id early
or never, a time that follows the clock back, each check of the id text left out, rounding in place of cutting off,
and an error that repeats the input. A test failed for all 59, and the unchanged control passed.

The first round found three gaps, and the tests were made stricter for them: nothing checked the message for an id
that is not a JSON string, a loss of two random bits, or an error of a timestamp that repeats its text.

No change of the 59 makes `should_leave_a_nullable_field_nil_when_json_is_null` the first test to fail. It pins what
the JSON package does with a nil pointer, which this package relies on and does not implement.

## Differences between the card and the area spec

The area spec was followed in each.

- Range. The card refuses a fraction, an exponent and quotes for money, and a negative token count. The area spec
  (3.1, 3.4) also refuses negative money, and both above 9007199254740991.
- Token classes. The card does not speak of an absent class. Section 3.6 of the area spec makes an absent member that
  is not nullable an error that names it.
- Timestamps. A test of the card says "not RFC 3339". The area spec (3.3) names `time.Parse(time.RFC3339, s)`, which
  on go1.27.5 also accepts a comma before the fraction, an hour of one digit, and an offset with the hour 24 or the
  minute 60.
- Section 2.3 of the area spec also gives this task "the JSON encoder settings". They are the defaults of
  `encoding/json/v2`, so there is no code for them. `Date` and `CommitSHA` are in its section 3 and not in that row, so
  they are not built here.

## Checks

All exit 0 in the worktree, on the tree with the review fixes: `gofmt -l cmd internal tools` (prints
nothing), `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make fmt-check`, `make vet`, `make test`, `make test-nocgo`,
`go mod tidy -diff`. The scan of `internal/clock` for the real clock passes with the new package.

- `go list -deps ./internal/domain`: the standard library, `internal/clock` and the package itself.
- The search for floating-point types in the production files prints nothing, and so does
  `git diff --stat develop...HEAD -- go.mod go.sum`.

Not checked: a release of Go other than 1.27.5, and macOS.

## Deviations

- Size: 400 lines of production code, 272 without comments and blank lines. That is the limit, so this task has no room
  for another line. Before the review fixes it was 397. The card estimates about 220. The rest is one line per id type
  for the prefix, the parser, the generator method and the decoder, the presence check of the token classes, and the
  error type. Not counted toward the limit: 737 lines of tests, and the Markdown of this folder.
- No dependency was added.

## Notes for later tasks

- M1-02, M1-04: a decoder stops at the first bad value, and `VALIDATION_FAILED` lists every invalid field. A request
  type that wants the full list has to hold the text and call the parsers itself. `errors.As` finds the `ValueError`,
  and the `json.SemanticError` around it holds the JSON pointer of the field.
- M1-02, M1-04: the pointer has one exception. For a token class that is absent or `null` it names the object, as in
  `/tokens`, and only the text of `ValueError.Problem` names the class. For `"cacheRead":-1` it is `/tokens/cacheRead`.
- M1-04: a bad value in front of a later syntax error, as in `{"cost":-1,`, still gives the `ValueError`, because the
  decoder stops there. If `INVALID_JSON` must win, check the whole body first. `jsontext.Value(body).IsValid()` with
  default options also refuses a duplicate member, invalid UTF-8, an empty body and data after the value.
- M1-04: a `ValueError` does not repeat the input, but a syntax error of the JSON package can. For a duplicate member
  it prints the member name.
- M1-04: look for `http.MaxBytesError` before `jsontext.SyntacticError`. When the body limit is hit inside an array or
  object that is given for a primitive, the error is both, and `PAYLOAD_TOO_LARGE` would turn into `INVALID_JSON`.
- M0-21: a `Timestamp` that was never set encodes as `1970-01-01T00:00:00.000Z`. A time that can be unknown has to be a
  `*Timestamp`, or a forgotten field looks like a real time.
- M0-31: a `Timestamp` is a struct without exported fields, so a query takes `UnixMilli()`.
- M1-09, M2-20: encoding does not check the range of a sum.

## Review

An independent reviewer read the commit `cd6f5de` and reported five findings: two IMPORTANT, three NIT, none
BLOCKING. The fixer reproduced each one. All five are valid and fixed. The verifier below has read the fixes.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1. Broken JSON inside a value of the wrong kind came back as a `ValueError` | IMPORTANT | Fixed. `decodeString` reads the whole value, and `TokenCounts` skips a value that is no object before it refuses it. | Red and green run below |
| R-2. No test noticed a full counter that moves on from the clock | IMPORTANT | Fixed with a test. The code was correct. | With `now+1` in place of `g.milli+1`, the tests of `cd6f5de` pass and the new test fails |
| R-3. For an absent or `null` token class the pointer names the object | NIT | Fixed: stated in the notes for M1-02 and M1-04, and pinned by a test. | `should_point_at_the_member_when_its_value_is_refused` |
| R-4. The list of offsets beyond RFC 3339 was too short | NIT | Fixed in `spec.md` and here. | See below |
| R-5. `-0` and a `Timestamp` that was never set were not in the table | NIT | Fixed: two rows, a test for `-0`, a note for M0-21. | `should_read_zero_when_the_integer_is_minus_zero`; a probe prints `1970-01-01T00:00:00.000Z` for the time |

Red run for R-1, `go test -race -count=1 ./internal/domain` with the new tests on the old code, exit 1. 23 of the 56
bodies of the two syntax-error tests fail, among them the six of the finding (one with other letters). For example:

- `{"id":{"a`: `cannot unmarshal into Go domain.TaskID within "/id": invalid TaskID: must be a string, want a syntax
  error and no ValueError`
- `{"tokens":tru}`: `cannot unmarshal into Go domain.TokenCounts within "/tokens": invalid TokenCounts: must be an
  object, want a syntax error and no ValueError`

Green run: the same command with the fix, exit 0, all 35 subtests. `-count=30` passes too. Statement coverage is
100 %. The tests for R-2, R-3 and R-5 passed on the old code as well, because they pin behavior that was right.

Rules broken on purpose, again on the fixed code: 67 changes. 59 are the ones from before, three of them adapted to the
new code, and eight are new. A test failed for all 67, and the unchanged control passed. One of the eight, a string
whose escapes are not decoded, passed at first. `should_read_the_id_when_its_json_text_has_an_escape` closes that gap.

For R-4 a probe tried every offset from `-99:99` to `+99:99`, and two million texts at one or two edits from a valid
time. Beyond RFC 3339 `time.Parse` accepted only the three kinds that `spec.md` names, and mixtures of them.

## Last verified state

The commit "fix(domain): keep syntax errors in values of the wrong kind" on `feat/wire-primitives`: every check above,
run by the fixer.

Verification, 2026-12-27: an Opus agent that wrote no part of the task verified `9444a6e`. Verdict: pass, with nothing
blocking, nothing important and two points on wording. All 21 criteria of `spec.md` hold, the red run of the fix
repeats on the old code, and 12 of 12 rules that the verifier broke in a copy were caught. The orchestrating session
then put the two points on wording into `spec.md` and the notes for M1-04. No code changed after the verification.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- For the owner of the area spec, before a request carries a `Timestamp`: whether its decoder should refuse what
  `time.Parse` accepts and RFC 3339 does not. That is a comma before the fraction, an hour of one digit, and an offset
  with the hour 24 or the minute 60. No v1 request carries a `Timestamp`, so nothing waits for it.

## Next action

The merge into `develop`. After it, M0-21 builds on the package.
