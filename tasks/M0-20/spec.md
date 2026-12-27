# M0-20 · Wire primitives: ids, timestamps, money and token counts

Risk: high. Public interface: every later wire type, handler and table is built from these types.

Area spec: [`tasks/wire-contract-v1/spec.md`](../wire-contract-v1/spec.md). It wins where this file and it differ.
Gate: "Gate M0-18 record" in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area spec as it is on
`develop` at `0800fa5`, under the owner's standing approval and not in the owner's own words.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

## Goal

`internal/domain` gets the primitive wire types, each with one JSON form and one storage form, so that no later type
carries an id as a bare string, a time as a bound `time.Time` or money as a floating-point number.

## Inputs / Outputs

Input: sections 3.1 to 3.6 and the type table of `TokenCounts` in section 7.3 of the area spec,
[ADR-0016](../../docs/adr/0016-wire-conventions.md), and `internal/clock`.

Output: the new package `internal/domain`. Names in the first column are fixed by the area spec, except those marked
"new", which it leaves open.

| Exported | What it is | JSON form | Storage form |
|---|---|---|---|
| `RepoID`, `TaskID`, `SessionID`, `CheckID`, `EscalationID`, `HoldID`, `EventID`, `CommandID` | One string type per entity, with the prefixes `repo`, `task`, `ses`, `chk`, `esc`, `hold`, `evt`, `cmd` | The id as a string | The same text |
| `ParseRepoID` and one parser for each other id type (new) | Checks a string from outside, for example a path parameter | - | - |
| `IDGenerator`, `NewIDGenerator(clock, random, simulated)`, and one method per id type such as `NewRepoID()` (new) | The only maker of ids | - | - |
| `Timestamp` | An instant with millisecond precision | `YYYY-MM-DDTHH:MM:SS.sssZ` | `UnixMilli()`, `TimestampFromUnixMilli(ms)` |
| `NewTimestamp(t)`, `Timestamp.String()` (new) | From a clock reading; the JSON form as text | - | - |
| `MicroUSD` | `int64`, millionths of a US dollar | Integer | The same integer |
| `TokenCounts` | `Input`, `Output`, `CacheRead`, `CacheWrite`, each `int64` | `input`, `output`, `cacheRead`, `cacheWrite` | Four integers |
| `ValueError` (new) | The error of every parser and decoder here: `Type` is the type name, `Problem` the rule that was broken | - | - |

### Ids

- Grammar, layout, counter and marker are those of section 3.2 of the area spec. `uuid.NewV7()` is not called: it
  takes no argument, so its ids can neither follow the injected clock nor repeat from a seed.
- The generator writes 48 bits of Unix milliseconds, the version, the 12-bit counter, the variant and 62 random bits
  into the standard `uuid.UUID`. It reads 8 bytes from the random source for each id and overwrites the top two bits.
- `NewIDGenerator` takes the clock, an `io.Reader` and the marker flag. A nil reader means `crypto/rand`, the
  convention of `crypto/tls`. A deterministic reader is the caller's to pass.
- One mutex covers the clock reading, the random source, the last millisecond and the counter. So a source that is
  not safe for concurrent use is fine, and the same seed and clock readings give the same ids.
- There is no package-level function that makes an id.

### Decoding

- All JSON goes through `encoding/json/v2`. The area spec's encoder settings are the defaults of that package, so
  this package exports no options value.
- A decoder refuses a value of the wrong JSON kind, `null` included. A nullable field is a pointer, and the JSON
  package sets it to nil without calling the decoder.
- A syntax error keeps its type (`jsontext.SyntacticError`), so M1-04 can tell `INVALID_JSON` from
  `VALIDATION_FAILED`. A broken rule is a `ValueError`, which `errors.As` finds inside the JSON error.
- A decoder reads a value of the wrong kind to its end before it refuses it. So JSON that breaks inside that value is
  a syntax error too, and so is a duplicate member or invalid UTF-8 there. One case cannot be seen: a body that is cut
  behind a complete value, such as the first digits of a longer number, gives the `ValueError` for that value.
- `ValueError` never repeats the input. An id field can hold anything a sender puts there, and errors reach logs.

## Constraints

- Standard library and `internal/clock` only. `go.mod` does not change, and there is no `go.sum`.
- No production file uses a clock function of the `time` package (the scan of `internal/clock` checks it).
- No production file mentions a floating-point type. No accessor returns a `time.Time`.
- Works with cgo off. No test needs a file, a socket, a subprocess or a build tag.

## Edge cases

| Case | Behavior |
|---|---|
| Clock stands still or moves back | The remembered millisecond stays and the counter rises. Order holds. |
| 4,096 ids in one millisecond, and one more | The remembered millisecond rises by one and the counter starts at 0. |
| Clock before 1970 | Read as millisecond 0. The 48-bit field holds no negative number, and the order would break at 1970. |
| Many goroutines at one instant | Distinct ids, no data race, also with a random source that is not safe for concurrent use. |
| The random source fails | The method panics and makes no id. `crypto/rand` never returns an error, and an id without randomness must not get out. The lock is released, so a later call works. |
| `sim-sim-task_…`, `task_sim-…`, `SIM-task_…` | Refused. One marker, in front, in lower case. |
| Upper case, braces, `urn:uuid:`, no hyphens, a version other than 7, another variant, white space around the id | Refused. |
| An id of the other mode | Accepted. The lookup finds nothing (area spec, section 3.2). |
| Timestamp with an offset, or finer than a millisecond | Converted to UTC; the finer digits are cut off, not rounded. |
| Timestamp whose UTC year is not 0 to 9999 | Refused when decoding and an error when encoding: the wire form has four year digits. An offset can cause it, as in `9999-12-31T23:59:59-01:00`. |
| Timestamp text that `time.Parse` accepts although RFC 3339 does not | Accepted, because section 3.3 of the area spec names `time.Parse(time.RFC3339, s)` as the parser. Seen on go1.27.5: a comma before the fraction, an hour of one digit, and an offset with the hour 24 or the minute 60, for example `+24:00`, `+24:01` and `+23:60`. It comes out in the one wire form. No v1 request carries a timestamp. |
| Money or a token count that is negative, above 9007199254740991, a fraction (`1.0` too), has an exponent, or is quoted | Refused. Sections 3.1 and 3.4 of the area spec set the range. |
| Money or a token count of `-0` | Accepted and read as 0. It is not negative, and it comes out as `0`. |
| Encoding money or a count out of range | Not checked. Only a sum can get there, and an error would take the whole response with it. Decoding and the columns keep single values in range. |
| Encoding an id that was never set | Not checked: it is written as `""`. Decoding refuses it. |
| Encoding a `Timestamp` that was never set | Not checked: it is written as `1970-01-01T00:00:00.000Z`, which looks like a real time. A time that can be unknown is a `*Timestamp`. |
| A token class that is absent or `null` | Refused, and the error names the member. Section 3.6 of the area spec reads an absent member as `null`, and none of the four is nullable. After decoding nobody could tell it from 0. |
| An unknown member beside the four classes | The caller's options decide: ignored by default, refused with `RejectUnknownMembers(true)`. |
| A failed decode | The target keeps its value. |

Rollback: revert the commits. Nothing outside the package uses it yet.

## Out of scope

| Item | Owner |
|---|---|
| Entity types, `ServerMeta`, `Snapshot`, the envelopes, the type registry, golden fixtures | M0-21 |
| `Date` and `CommitSHA`, which section 2.3 of the area spec does not give to this task | The first task whose type needs one: M0-21 (`ServerMeta.priceTableDate`) and M1-01 |
| TypeScript output | M0-22 |
| Writing the values to SQLite | M0-31 |
| The seeded random source, and the simulator's use of the marker | M0-34 |
| Which mode sets the marker; handing the one generator to its users | M0-35, M0-32 |
| Remaining read-model types; request types and validation, with the list of every invalid field | M1-01; M1-02, M1-04 |
| Counters that must not fall; sums over sessions | M1-07, M1-09 |
| Ages computed from server time | M1-34 |
| Budget thresholds; converting a dollar figure that a person typed | M2-20; M2-35 |

## Data-loss recovery

Not applicable. The package has no I/O and touches no stored data.

## Acceptance criteria and verification steps

All tests are unit tests in `internal/domain`.

| # | Criterion | Proved by |
|---|---|---|
| 1 | An id of one type is refused by the parser and the decoder of every other type, and the error names the expected prefix. | `should_reject_id_when_prefix_does_not_match_its_type` |
| 2 | Only the canonical spelling of a version 7 UUID is accepted behind the prefix. | `should_reject_id_when_uuid_part_is_not_canonical` |
| 3 | Ids of one generator sort as strings in the order they were made: over advancing times, inside one millisecond, past a full counter, and when the clock moves back or is before 1970. | `should_sort_ids_by_creation_time_when_generated_with_the_manual_clock`, `should_keep_creation_order_when_the_counter_is_full`, `should_keep_creation_order_when_the_counter_is_full_and_the_clock_is_behind`, `should_keep_creation_order_when_the_clock_moves_back`, `should_keep_creation_order_when_the_clock_is_before_1970` |
| 4 | Unix millisecond 1798302543250, counter 0 and random value 1 give `repo_01a2b32f-2d92-7000-8000-000000000001`, the example of the area spec. | `should_write_the_layout_of_the_wire_spec_when_time_and_random_bytes_are_known` |
| 5 | Every id of a generator with the marker starts with `sim-`; the parser accepts both forms, and they are two values. | `should_put_sim_marker_on_every_id_when_generator_is_built_for_simulate_mode` |
| 6 | Ids are distinct under concurrency; they repeat with the same random bytes and clock readings; without a source they are random. | `should_return_distinct_ids_when_generated_concurrently_at_one_clock_instant`, `should_repeat_ids_when_random_bytes_and_clock_readings_repeat`, `should_make_random_ids_when_no_random_source_is_given` |
| 7 | A failing random source gives no id and does not block the generator. | `should_panic_and_stay_usable_when_the_random_source_fails` |
| 8 | `"2026-12-26T10:00:00.123+02:00"` decodes and encodes as `"2026-12-26T08:00:00.123Z"`; a whole second prints `.000`; finer digits are cut off. | `should_round_trip_timestamp_as_utc_milliseconds_when_input_has_an_offset` |
| 9 | Text without a zone, a date alone, a number, an empty string and `null` are refused. | `should_reject_timestamp_when_text_is_not_rfc_3339` |
| 10 | A year that four digits cannot hold is refused in both directions. | `should_reject_timestamp_when_its_utc_year_has_no_four_digit_form` |
| 11 | An instant survives storage as Unix milliseconds, also one with a monotonic reading. | `should_return_the_same_instant_when_timestamp_round_trips_through_unix_milliseconds` |
| 12 | 1.25 dollars is `MicroUSD(1250000)` and encodes as `1250000`. | `should_marshal_money_as_integer_micro_usd_when_value_is_a_fractional_dollar` |
| 13 | Money that is not an integer in range is refused; both ends of the range pass, and `-0` is 0. | `should_reject_money_when_json_number_has_a_fraction_or_is_quoted`, `should_reject_money_when_it_is_out_of_range`, `should_return_the_same_amount_when_it_is_at_an_end_of_the_range`, `should_read_zero_when_the_integer_is_minus_zero` |
| 14 | A token count that is negative, not an integer, absent or `null` is refused, and the error names the member. | `should_reject_negative_token_count_when_decoding`, `should_reject_token_counts_when_a_class_is_missing_or_not_an_integer` |
| 15 | The four classes keep their values and member names in a round trip. | `should_round_trip_token_counts_when_every_class_differs` |
| 16 | Unknown members of the token counts follow the caller's options. | `should_follow_the_options_of_the_caller_when_token_counts_have_an_unknown_member` |
| 17 | Every refusal in the tables is a `ValueError` that names the type and does not repeat the input, and the target keeps its value. | Asserted in each rejection test by one helper |
| 18 | `null` in a pointer field of each primitive gives nil without an error. | `should_leave_a_nullable_field_nil_when_json_is_null` |
| 19 | JSON that is cut off or malformed at or inside the value of a primitive stays a syntax error, whatever kind the value has, except behind a complete value such as the digits of a cut number. | `should_keep_the_syntax_error_when_json_is_cut_off`, `should_keep_the_syntax_error_when_json_is_malformed` |
| 20 | The JSON pointer of a refusal names the member. For an absent or `null` token class it names the object around it. | `should_point_at_the_member_when_its_value_is_refused` |
| 21 | An id whose JSON text has an escape is read as the text it stands for. | `should_read_the_id_when_its_json_text_has_an_escape` |

Checks, from the repository root. Each exits 0, and the last two print nothing:

```sh
go test -race ./internal/domain/...
make test
make test-nocgo
make fmt-check
make vet
go list -deps ./internal/domain
! grep -rnE 'float(32|64)' internal/domain --include='*.go' --exclude='*_test.go'
git diff --stat develop...HEAD -- go.mod go.sum
```

`go list -deps` names only packages of the standard library and of this module.
