# Wire contract v1: conventions, entities and field ownership

- Status: Proposed. The owner approves or changes it at gate M0-18. It freezes at M1-05.
- Written by: task M0-10, on 2026-12-26.
- Decision records: [ADR-0004](../../docs/adr/0004-contract-source-of-truth.md) (source of truth and TypeScript
  generation) and [ADR-0016](../../docs/adr/0016-wire-conventions.md) (wire conventions).

## 1. How to read this document

The wire contract is every JSON value that crosses the HTTP boundary of the Signalbox daemon. This document
defines the conventions, the types and who may set each field. It is the first of four documents of the area
spec `tasks/wire-contract-v1/`:

| Document | Content | Written by |
|---|---|---|
| `spec.md` (this file) | Conventions, layers, every wire type, field ownership, differences from the product spec | M0-10 |
| `routes.md` | Route table, error envelope, error codes, list and page types, `Snapshot`, body limits | M0-11 |
| `stream.md` | Stream protocol, the stream event envelope, keep-alive, reconnect rules | M0-11 |
| `lifecycle.md` | Repository and task identity, the stage transition table, turn state, attention rules | M0-12 |

Terms used below:

| Term | Meaning |
|---|---|
| product spec | `signalbox-spec.md` in the repository root. `L<n>` is line `n` of that file. "Spec 3" is its section 3. |
| review | The verified spec review of the V1 plan. A finding has an id such as `V2-11`. |
| plan | The V1 implementation plan. A task has an id such as `M1-02`; a decision has an id such as `D-06`. |
| daemon, server | The `signalbox serve` process. It is the only writer of the database. |
| runner | A program that drives an agent and calls the ingest routes. |
| hook | The `signalbox hook <event>` process that Claude Code starts. It sends each payload to the daemon. |
| V1 | The release the plan builds (milestones M0 to M2). "v1" in lower case is this contract version. |

Each type has one table with these columns:

| Column | Content |
|---|---|
| Field | The JSON member name, in camelCase. |
| Type | A scalar of section 3, an enum of section 6 or another type. `T[]` is an array of `T`. |
| Null | `yes` if the value may be JSON `null`. An array is never null (section 3.7). |
| Owner | The one sender class that may set the field (section 5). |
| Spec 3 | `kept`: same member name, JSON type and nullability as in Spec 3. `changed`: renamed, moved, retyped or nullability changed. `new`: not in Spec 3. Section 10 gives the reason for every Spec 3 field. |
| Meaning | What the value is, its unit, its limit and its default. |

Counts: 108 spec section 3 fields (48 kept, 56 changed, 4 dropped); 67 v1 types with 425 fields (313 new); 47 enums.

A statement marked **unverified** was not checked in this task. Section 14 lists each one with the spike or
task that settles it. A value marked **default** was chosen by this document or by the plan and waits for the
owner; section 13 lists each one with what changes under the other choice.

Where this document and a task card disagree, this document wins once it is approved, and the card is
corrected. Section 16 lists the points the sibling documents and the later area specs still have to settle.

## 2. Scope, acceptance and verification

### 2.1 Scope

1. The wire conventions: identifiers, timestamps, money, token counts, null instead of absent, arrays,
   enumerations and unknown values, strings and limits (section 3).
2. The three layers: request types, stored rows and the read model (section 4).
3. Field ownership: the sender classes, the rules and one ownership table (section 5).
4. Every enumeration (section 6) and one table per wire type: the read model (section 7) and the request and
   response bodies (section 8).
5. The derivation table for escalation kind, reason, urgency and risk level (section 9).
6. The disposition of every field of Spec 3 (section 10) and the proposed spec amendments (section 11).
7. The defaults this contract rests on (section 13), what is unverified (section 14), examples that the
   type tables were checked against (section 15) and the hand-over to the other documents (section 16).

### 2.2 Out of scope

| Topic | Owner |
|---|---|
| Routes, methods, paths, query parameters, status codes, the error envelope and its codes, body size limits, list and page types, `Snapshot` | `routes.md`, M0-11 |
| The stream protocol and the stream event envelope | `stream.md`, M0-11 |
| Identity rules, the stage transition table, the stage-to-column mapping, turn state transitions, attention rules, the overlap definition | `lifecycle.md`, M0-12 |
| Table definitions, indexes, migrations, retention | `tasks/store-schema-v1/spec.md`, M0-13 |
| Threat model, request checks, redaction patterns, the final limits on agent-authored text | `tasks/security-baseline/spec.md`, M0-14 |
| Git and `gh` commands, the check mapping table, audit value rules, metric formulas, collector caps | `tasks/collectors/spec.md`, M0-15 |
| The resolution matrix, the pin table, hold precedence, the capability matrix, deadlines, the policy engine | `tasks/control-plane/spec.md`, M2-01 |
| The hook output contract, the risk policy table, the transcript cost source | `tasks/claude-hook/spec.md`, M2-39 |
| Any Go, TypeScript, SQL or CI file. Any edit to `signalbox-spec.md`: section 11 holds proposals only. | later tasks; the owner |

This document fixes the wire shape of the features those specs describe, because the contract freezes at M1-05,
before M2-01 and M2-39 are written. Where a later spec owns a rule, the type table names that spec.

### 2.3 Tasks this spec covers

The area spec `tasks/wire-contract-v1/` covers the high-risk tasks M0-20 to M0-22, M0-28, M0-33, M1-01 to M1-03,
M1-05, M1-17, M1-27 to M1-29, M1-31, M1-48, M1-49, M2-54, M2-70 and M2-71. This document is the input of these:

| Task | What it takes from this document |
|---|---|
| M0-20 | Section 3: typed ids and the id generator, `Timestamp`, `MicroUSD`, `TokenCounts`, the JSON encoder settings. |
| M0-21 | Sections 6 and 7: `ServerMeta`, the repo summary, the first subset of `TaskCard`, the registry of types and enums. |
| M0-22 | Sections 3.6 to 3.8 and ADR-0004: the kinds the generator must emit. |
| M0-32, M0-34 | Section 3.2: the id generator is handed to the ingest service; simulated ids carry the marker and come from a seed. |
| M1-01 | Sections 6 and 7: every read-model type. Section 10: the test that no Spec 3 field is lost. |
| M1-02 | Section 8: every request and response body, with its limits (section 3.9). |
| M1-04 | Section 3.8: decoding per sender class. |
| M1-05 | The whole document: the frozen contract and its change rule (section 3.8). |
| M1-06, M1-07 | Sections 4.2 and 4.4: what a stored row must hold, and which values no row holds. |
| M1-08 | Sections 4.3 and 4.4: how the card is composed, and which values are derived or kept in memory. |
| M1-48, M1-49 | Section 5: the owners behind the field-scoped updates. Sections 4.3 and 4.4: the card that is composed and published after a write. |
| M2-06, M2-07 | Section 5: the ownership table and the guarded members the ingest routes enforce. Section 9: the derivation table. |
| M2-13, M2-71 | Section 8: `OperatorActionRequest` and what each of its two routes answers. |
| M2-15 | Section 7.4 and section 8.3: the control sequence on `Control` and `FreezeState`, and `seenSequence` in the hold requests. |
| M2-54, M2-70 | Section 3.8: the change rule for an addition after the freeze. v1 already holds two of the values these tasks name: `ServerMeta.priceTableDate` (section 7.1), and the label of the risk policy row, which is `BlastRadius.basis` of a gated tool call (section 9.2). |

### 2.4 Recovery plan

Not applicable to this document. It changes no code, schema or data, so nothing can be lost. The tasks that
persist these types work under `tasks/store-schema-v1/spec.md` (M0-13), which holds the recovery plan for stored
data. A wrong statement in this document is corrected by a new commit before M1-05, and by a spec amendment
with a changelog entry after it.

### 2.5 Inputs

| Input | Use |
|---|---|
| `signalbox-spec.md`, section 3 (L97 to L296) and section 4.2 (L334 to L344) | The types this contract starts from. |
| Review findings V2-01, V2-09, V2-11, V2-14, V2-20, V3-02, V3-09, V4-07 | Resolved here. Section 12 maps each to a section. |
| Decisions D-06, D-09, D-13, D-15 | Assumed at their plan defaults. Section 13 says what changes otherwise. |
| The cards of the consuming tasks (section 2.3) in the plan, `tasks/v1-plan/` | Field lists and test names the types must satisfy. |
| go1.27.5 and git 2.56.1 on this machine | Section 3 facts, checked with `go doc`, `git` and three scratch programs. ADR-0016 lists the facts; `tasks/M0-10/todo.md` lists how each was checked. |

### 2.6 Acceptance criteria

The contract is met when every row holds. The tests are named in the card of the task that writes them.

| # | Criterion | Proved by |
|---|---|---|
| 1 | An id has the grammar of section 3.2. The parser rejects a wrong prefix and every other spelling. Ids of one generator sort in the order they were made, and the same seed and clock steps give the same ids. | M0-20: `should_reject_id_when_prefix_does_not_match_its_type`, `should_sort_ids_by_creation_time_when_generated_with_the_manual_clock`. M0-34: `should_emit_identical_event_sequence_when_seed_and_base_time_repeat`, `should_mark_every_entity_with_simulator_source_and_sim_id`. |
| 2 | A timestamp leaves the daemon in UTC with three fraction digits and is stored as Unix milliseconds. Money is an integer count of micro-USD. A token count is one of four non-negative classes. | M0-20: `should_round_trip_timestamp_as_utc_milliseconds_when_input_has_an_offset`, `should_marshal_money_as_integer_micro_usd_when_value_is_a_fractional_dollar`, `should_reject_negative_token_count_when_decoding`. |
| 3 | Every type of sections 7 and 8 exists in `internal/domain` with the members, types and nullability of its table, is registered, and has a golden fixture. | M0-21: `should_match_golden_file_when_each_registered_type_is_marshalled`, `should_fail_when_an_exported_wire_type_is_missing_from_the_registry`. M1-01: `should_match_golden_file_when_each_read_model_type_is_marshalled`. M1-02: `should_match_golden_file_when_each_request_type_is_marshalled`. |
| 4 | No response omits a member and no array is null. | M0-21: `should_emit_empty_array_not_null_when_a_list_field_is_empty`. M1-01: `should_emit_null_not_omit_when_agent_branch_or_heartbeat_is_absent`, `should_list_open_escalation_ids_as_empty_array_when_task_has_none`. |
| 5 | Every field of Spec 3 is present, or listed as dropped in section 10. | M1-01: `should_fail_when_a_spec_section_3_field_is_neither_present_nor_listed_as_dropped`. |
| 6 | `web/src/types/api.ts` is generated from the Go types, and a difference fails CI (ADR-0004). | M0-22: `should_fail_gen_check_when_a_go_field_is_added_without_regenerating`, and `make gen-check`. |
| 7 | A sender changes only fields it owns (section 5). A runner cannot set a guarded member, lower a counter of its own session, or name the actor or the time. | M2-06: `should_reject_upsert_when_runner_sets_a_server_owned_field`, `should_reject_heartbeat_when_a_cumulative_counter_decreases`. M2-05: `should_set_actor_from_principal_when_body_supplies_another_actor`, `should_reject_request_when_body_contains_actor_or_timestamp_fields`. |
| 8 | The server derives urgency, risk level and the merge gate (section 9). | M2-07: `should_derive_urgency_and_risk_from_reason_when_caller_supplies_others`. M2-12: `should_block_approval_with_blocker_list_when_required_check_is_failing_running_or_missing`. |
| 9 | Decoding follows section 3.8 for each sender, and a client keeps an unknown value. | M1-04: `should_reject_operator_request_when_it_has_an_unknown_field`, `should_accept_ingest_request_and_count_field_when_it_is_unknown`. M0-38: `should_ignore_event_when_its_name_is_unknown`. M1-05: `should_fail_to_type_check_when_an_enum_value_has_no_label`. |
| 10 | The budget thresholds of section 3.4 hold at exactly 80 % and 100 %. | M2-20: `should_record_one_warning_when_spend_crosses_80_percent`, `should_pause_flag_and_open_exactly_one_escalation_when_spend_reaches_cap`. |
| 11 | After the freeze, a change of the contract has a changelog entry (section 3.8). | M1-05: `should_fail_when_golden_fixture_changes_without_a_changelog_entry`. |
| 12 | This document agrees with itself and with the product spec. | The checks of section 2.7. |

### 2.7 Verification steps

For the implementation: the tests of section 2.6 pass under `make ci`, and `make gen-check` exits 0 on the
merged tree (M1-05).

For this document, run from the repository root. Each command exits 0. They need `go`, `python3` and the
standard text tools; they were run with go1.27.5, Python 3.15.3 and GNU awk and grep on Linux.

```sh
go version
go doc uuid.NewV7
go doc encoding/json/v2.RejectUnknownMembers
python3 -I -c 'import json,re,sys; f=chr(96)*3; [json.loads(b) for b in re.findall(f+"json\n(.*?)"+f, open(sys.argv[1]).read(), re.S)]' tasks/wire-contract-v1/spec.md
test "$(awk '/^### 10\.1 /{f=1} /^### 10\.2 /{f=0} f && /^\| `/' tasks/wire-contract-v1/spec.md | wc -l)" = 108
! grep -n -E '^\| `[A-Za-z]+` \| `[A-Za-z]+\[\]` \| yes \|' tasks/wire-contract-v1/spec.md
! grep -n -E '^\| `[A-Za-z]+` \| `(number|float|float64|double)(\[\])?` \|' tasks/wire-contract-v1/spec.md
test -f docs/adr/0004-contract-source-of-truth.md -a -f docs/adr/0016-wire-conventions.md
```

In order they show: the toolchain; that `NewV7` takes no time; that strict decoding is an option of the
decoder; that every JSON example parses; that section 10.1 has one row for each of the 108 fields of Spec 3;
that no array is nullable; that no field has a floating-point type; that both decision records exist.

Task M0-10 ran 29 mechanical checks with a script that is not part of the repository: 21 on the first version
and 8 more after its review. `tasks/M0-10/todo.md` records the commands, the runs that failed before the text
was written and the runs that passed. The checks:

| Check | What it asserts |
|---|---|
| Type tables | Every type table is well formed: camelCase names, known types, `yes` or `no`, one owner, a Spec 3 status, a meaning. |
| Spec 3 fields | Each of the 108 fields has one row in section 10.1 with `kept`, `changed` or `dropped` and a reason, and the status equals the "Spec 3" column of the v1 field it names. |
| Spec 3 enums | Every member of every enum and inline union of Spec 3 is carried over or named as not carried over. |
| One owner | Every field of every type appears in exactly one cell of the ownership table, under the owner its type table gives. |
| Hook fields | Each item of review V4-07 has a row in section 10.3 and every field it names exists. |
| Money and arrays | No floating-point type; a `MicroUSD` field name ends in `MicroUsd`; no array is nullable; no optional marker. |
| Examples | Every JSON block parses. Each example of section 15 has exactly the members of its type, with valid ids, timestamps, enums and nullability. |
| Links, sections, ids | Every relative link resolves; every section cited exists; every task, finding, decision and record id cited exists in the plan or the review; every test named beside a task is a test of that task in the plan; every `L` line number is inside the product spec. |
| Findings and decisions | Each of the eight findings and four decisions of the task has a row in section 12 that names a section. |
| Counts | The counts line of section 1 equals the tables. |
| Decision records | Both records have the seven fields in the form of the record template, on at most 80 lines outside the table of measurements. |
| Commands | Every command in a `sh` block of the three documents exits 0. |
| Scope | No route table and no table definition; the headings an area spec needs are present; no placeholder is left. |
| Guarded members | Each list of section 8.1 equals the `TaskCard` members that `ingest` does not own and the request type lacks, in table order, with the count the text states. |
| Request types | Every type of section 8 has one sender and carries no timestamp. |
| Derivation | Every kind has its reasons, every reason has one kind and a trigger row, and every trigger row uses enum members only. A reason without a trigger row for a runner is refused by name. |
| Defaults and unverified | Every section that marks a default or an unverified statement is listed in section 13 or 14. |
| Limits | Every field the limits table of section 3.9 names exists. |
| Layer classes | Section 4.4 names members, not whole objects. No member is in two classes, no derived value has a sender as owner, and no derived entry holds a stored one. |
| Enforcement | The table of section 7.3 uses every badge and both modes that V1 emits. |
| Control display | The table of section 7.4 covers every desired state under both modes and keeps the three coverage counts apart. |
| Option effects | Every `OptionEffect` has one row with the action its option carries. |
| Answers | Every request type of section 8 has one row that states its answer. |
| Tasks covered | The list of section 2.3 equals the tasks the plan places under this spec. |
| Review rulings | The enum members, fields and statements that the review of the first version settled are present, and the statements it refuted are gone. |

## 3. Wire conventions

ADR-0016 records why each convention was chosen. This section is the rule set.

### 3.1 JSON encoding

| Rule | Value |
|---|---|
| Media type | `application/json`, UTF-8, no byte order mark. |
| Member names | camelCase, ASCII letters and digits, matched case-sensitively. An acronym is one word: `prUrl`, `headSha`, `costMicroUsd`. |
| Encoder and decoder | `encoding/json/v2` of the Go standard library, for every request and response. The classic `encoding/json` is not used on the wire. |
| Duplicate member names | Rejected for every sender class. `encoding/json/v2` rejects them by default. |
| Numbers | Integers only, non-negative, at most 9007199254740991 (2^53 - 1). No fraction, no exponent, no number inside a string. A ratio is two integers. |
| Top-level value | Always an object, wherever a body exists. A list response wraps its array in an object (`routes.md`). A successful answer that carries nothing has no body; section 8 says which requests get one. |
| Member order | Not significant. Golden fixtures use the order of the type table. |

### 3.2 Identifiers

An id the daemon makes is an optional marker, a text prefix, an underscore and a UUID version 7:

```text
id      = [ "sim-" ] prefix "_" uuid
prefix  = "repo" / "task" / "ses" / "chk" / "esc" / "hold" / "evt" / "cmd"
uuid    = 8hex "-" 4hex "-" "7" 3hex "-" variant 3hex "-" 12hex      ; lower-case hexadecimal only
variant = "8" / "9" / "a" / "b"
```

The marker `sim-` is on every id a daemon in simulate mode makes, and on no other id. With the same UUID, a
repository id reads `repo_01a2b32f-2d92-7000-8000-000000000001` from a daemon in live mode and
`sim-repo_01a2b32f-2d92-7000-8000-000000000001` from a daemon in simulate mode. These are two ids, not two
spellings of one.

| Id type | Prefix | Entity | Example |
|---|---|---|---|
| `RepoID` | `repo` | Registered repository | `repo_01a2b32f-2d92-7000-8000-000000000001` |
| `TaskID` | `task` | Task card | `task_01a2b32f-2d92-7000-8000-000000000002` |
| `SessionID` | `ses` | Agent session | `ses_01a2b32f-2d92-7000-8000-000000000003` |
| `CheckID` | `chk` | Check proof | `chk_01a2b32f-2d92-7000-8000-000000000004` |
| `EscalationID` | `esc` | Escalation | `esc_01a2b32f-2d92-7000-8000-000000000005` |
| `HoldID` | `hold` | Hold | `hold_01a2b32f-2d92-7000-8000-000000000006` |
| `EventID` | `evt` | Timeline event | `evt_01a2b32f-2d92-7000-8000-000000000007` |
| `CommandID` | `cmd` | Control command | `cmd_01a2b32f-2d92-7000-8000-000000000008` |

| Rule | Value |
|---|---|
| Who makes an id | The server only. No request creates an entity under an id the client chose. |
| Opaque | A client compares ids for equality and nothing else. It does not parse the marker, the prefix or the time. |
| Length | Prefix, underscore and 36 characters: at most 41 characters, or 45 with the marker. |
| One generator | Every id of a daemon comes from one generator value (M0-20). It is built from three things: the injected clock, a source of random bytes and the marker flag. The command that starts the daemon builds it for the mode (M0-35) and hands it to the ingest service and to every other maker of entities (M0-32). No package-level function makes an id. The generator is safe for concurrent use. |
| `uuid.NewV7()` is not called | It takes no argument: it reads the system clock and its own random source (`go doc uuid.NewV7`). Its ids cannot follow the injected clock and cannot be repeated from a seed. The generator writes the same layout into the standard type `uuid.UUID`, which is an array of 16 bytes. |
| Layout | Bits 0 to 47: Unix time in milliseconds, most significant byte first. Bits 48 to 51: the version, `0111`. Bits 52 to 63: a counter. Bits 64 and 65: the variant, `10`. Bits 66 to 127: 62 bits from the random source. This is the version 7 layout of RFC 9562, which the standard package documents as "a timestamp in the most significant 48 bits, and at least 62 bits of random data". |
| Time and counter | The generator remembers the millisecond `T` of its last id and a counter. For a new id it reads the clock as `t`, in milliseconds. If it is the first id, or `t` is greater than `T`, then `T` becomes `t` and the counter 0. Otherwise the counter rises by one; if it was 4095, `T` rises by one instead and the counter becomes 0. The id carries `T` and the counter. `T` never falls, also when the clock stands still or moves back. |
| Order | Ids of one type from one generator sort as strings in the order they were made, also inside one millisecond. A daemon that restarts starts a new generator: its ids sort after the earlier ones unless the clock moved back in between. A list is still ordered by its documented key, not by id. |
| Random source | Live mode: `crypto/rand`. Simulate mode and tests: a deterministic source seeded from the simulator seed (M0-34; ADR-0015 fixes the seed and its default). The same seed and the same clock readings give the same ids in the same order. |
| Simulated ids | A daemon in simulate mode builds its generator with the marker on. Every id it makes starts with `sim-`: all eight id types, whoever caused the entity. A daemon in live mode never makes a marked id. The marker is part of the id: `sim-task_X` and `task_X` are two ids. |
| Parsing | The parser of an id type removes one leading `sim-` if present, requires the prefix of that type and the underscore, and requires the rest to be a version 7 UUID in the form `String()` prints: it parses the rest with `uuid.Parse` and compares it with `String()` of the result. `uuid.Parse` alone also accepts upper case, braces, `urn:uuid:` and the form without hyphens, and two different strings must never name one id. Anything else is a validation error that names the field. |
| Marker and mode | The parser accepts both forms in both modes. Simulate mode has its own database (ADR-0015), so an id of the other mode names nothing there: the lookup finds no entity, and the route answers as for any unknown id (`routes.md`). |
| Reserved prefix | `aud` for audit rows. They are stored rows and have no wire type in v1. |

The marker, the counter and the single generator are **default** rulings of this document (section 13). They
answer three task cards: M0-20 needs ids that follow the manual clock, M0-34 needs ids that repeat for a seed
and carry a marker, and both need one grammar. The layout was run in a scratch program on go1.27.5: Unix
millisecond 1798302543250 (`2026-12-26T16:29:03.250Z`), counter 0 and random value 1 give the UUID of the
`RepoID` example above; `uuid.Parse` reads it back unchanged; 10,000 ids on a clock that stands still are
distinct and sorted.

Values that are not ids of this form. The formats in this table are a **default** of this document (section
13):

| Value | Form | Made by |
|---|---|---|
| `EscalationOption.id` | 1 to 32 characters: lower-case letters, digits, `_` and `-`, starting with a letter or digit. Unique within one escalation. | The opener of the escalation. |
| `idempotencyKey`, `clientKey` | 16 to 64 characters: ASCII letters, digits, `_` and `-`. | The client. One key per user intent, reused on retry. |
| `harnessSessionId`, `toolCallId` | 1 to 200 code points, taken as given. | The harness, for example Claude Code. |
| `harness` | 1 to 32 characters: lower-case letters, digits and `-`. Three values are reserved, and an upsert that sends one is refused (section 8.1): `claude-code` is set only by the hook route (M2-45), `simulator` only by the simulator, and `unmanaged` only by the server, for a card that no session ever attached to. | The runner. For a reserved value, the daemon. |
| `PullRequest.number` | Integer. | GitHub. |
| `ingestCredential` | Opaque secret text. Never logged, never in a fixture as a real value. | The server (`tasks/control-plane/spec.md`, M2-05). |

### 3.3 Timestamps

| Rule | Value |
|---|---|
| Wire type | `Timestamp`: a string `YYYY-MM-DDTHH:MM:SS.sssZ`. Always UTC, always three fraction digits, always `Z`. Example: `2026-12-26T16:29:03.250Z`. |
| Go layout | `2006-01-02T15:04:05.000Z` applied to the UTC time. The default `encoding/json/v2` form of `time.Time` is not used: it keeps the local offset and nanoseconds. |
| Decoding | The decoder of the type parses with `time.Parse(time.RFC3339, s)`, converts to UTC and cuts off what is finer than a millisecond. An input with an offset is accepted; an input without a zone is rejected. No v1 request carries a `Timestamp`, so only tests and later versions use the decoder (M0-20). |
| Storage | Integer Unix milliseconds. No handler or query passes a `time.Time` to the database driver. |
| Who stamps | The server, from its injected clock. No v1 request type carries a `Timestamp`. A client never supplies the time of an event. |
| Field names | A `Timestamp` field name ends in `At`. The three exceptions are `serverTime`, `windowStart` and `windowEnd`. |
| Calendar dates | `Date`: a string `YYYY-MM-DD`. Used for a day window and for the price table date. |
| Ages | A client computes "waiting 6m" from `serverTime` of the snapshot and of the stream keep-alive (`stream.md`), never from its own clock. |
| Day windows | Returned as two instants with the name of the daemon's time zone (`FleetMetrics`). The day boundary is the host time zone. |
| Durations | Integer milliseconds. The field name ends in `Ms`. |

### 3.4 Money

| Rule | Value |
|---|---|
| Wire type | `MicroUSD`: a JSON integer. 1 USD is 1,000,000. Example: 1.42 USD is `1420000`. |
| Range | 0 to 9007199254740991. That is 9,007,199,254 USD, far above any budget, and exact in a JavaScript number. |
| Field names | Every `MicroUSD` field name ends in `MicroUsd`. No field carries dollars as a fraction or as text. |
| Storage | The same integer. |
| Counters | A reported cost is cumulative per session: what that session has cost since it started. A report that lowers the value of its own session is rejected (section 8.1). Another session of the same task starts its own count, and the cost of a card is the sum over its sessions (section 7.3). |
| Thresholds | Integer arithmetic only. The 80 % warning holds when `spent * 5 >= cap * 4`. The 100 % breach holds when `spent >= cap`. `spent` is the cost of the card, which is the sum over its sessions (section 7.3), and `cap` is its effective cap. |
| Display | The UI converts to dollars for display and from dollars on input without floating-point arithmetic (M2-35). |

### 3.5 Token counts

`TokenCounts` has four classes, each a non-negative integer. A report is cumulative per session, as cost is
(section 3.4), and a report that lowers any class of its own session is rejected. The type table is in section
7.3. A source that cannot tell cache tokens apart reports 0 for both cache classes.

### 3.6 Null instead of absent

| Rule | Value |
|---|---|
| Responses | Every member of a type is present in every response. A value that is unknown or does not apply is `null`. No member is omitted. |
| Requests | A member that is absent is read as `null`. If the field is not nullable, that is a validation error that names the field. The two replace-all requests are stricter: every member must be present (section 8.3). |
| TypeScript | A nullable field is `T \| null`. No generated field is optional (`?`) or `undefined`. |
| Meaning of null | Stated per field. `null` never means "false", "zero" or "empty". |

`encoding/json/v2` decodes JSON `null` into the zero value of a field that is not a pointer, without an error.
A request type therefore uses pointer fields, or records presence, so that validation can tell `null` from `0`.

### 3.7 Arrays

| Rule | Value |
|---|---|
| Never null | An array field is never `null` and never absent. "None" is `[]`. |
| Unknown | Where "unknown" must differ from "none", a separate field carries the state. Example: `RepoAudit.ungatedBotsDetected` beside `RepoAudit.ungatedBots`. |
| Encoder | `encoding/json/v2` writes a nil slice as `[]`. A Go test asserts that no array field of any registered type encodes as `null`. |
| Requests | An array member that is absent or `null` in a request is read as `[]`. In the two replace-all requests it is a validation error instead (section 8.3). |
| Maps | No wire type has a map. A set of named values is an object with fixed members or an array of objects. |

### 3.8 Enumerations, unknown values and contract change

An enum is a JSON string from a fixed list in snake_case (section 6).

| Direction | Unknown enum value | Unknown member |
|---|---|---|
| Server to client | The client keeps the entity, shows the raw value with the fallback row of the status table (M1-32), and never treats it as a known member. A test covers one unknown value per enum field the UI branches on. | Ignored. |
| Operator request | Validation error naming the field. | Validation error. Decoding is strict (`RejectUnknownMembers`). |
| Runner ingest request | Validation error naming the field. | Accepted, counted and without effect (M1-04). The one exception is a guarded member of the two card requests, which is a validation error (sections 4.1 and 8.1). |
| Claude Code hook payload | Kept as text; the hook spec says what the daemon does with it. | Kept (M1-04). |

Reserved members: `EnforcementMode` keeps `webhook` and `process_signal` as reserved names. The server never
emits them in V1 and rejects a request that names them.

Change rule after the freeze (M1-05):

| Change | Class |
|---|---|
| A new type; a new member in a response type; a new enum member; a new nullable member in a request that is read as `null` when absent | Additive. Needs a `CHANGELOG.md` entry and regenerated fixtures and types. |
| Removing or renaming a member; changing a type or nullability; removing an enum member; a new member a request must carry, which includes every new member of a replace-all request (section 8.3) | Breaking. Needs a spec amendment approved by the owner and a new `contractVersion`. |

### 3.9 Strings, limits and paths

A string is Unicode text in UTF-8. A limit counts Unicode code points unless the table says bytes. A request
that exceeds a limit is rejected with a validation error that names the field; the server never truncates text
a runner or the operator sent. A limit binds a value as it was sent or read, before redaction. The table names
the member. A read-model member of that name holds the value after redaction: `CheckReport.summary` is checked
as sent, and `CheckProof.summary` returns what was stored. A marker can be longer than the text it replaces, so
a returned value can be longer than its limit. No client may rely on a limit for a text it receives:
`tasks/security-baseline/spec.md` (heading "Where the filter runs").

| Class | Limit | Applies to |
|---|---|---|
| Short label | 60 | `EscalationOption.label`, `EscalationOptionInput.label`, `EscalationLink.label` |
| Name | 100 | `CheckProof.name`, `CheckReport.name`, `displayName`, `AgentIdentity.agentId`, `TaskUpsertRequest.agentId`, `agentRole` |
| Harness value | 200 | `harnessSessionId`, `toolCallId`, `toolName`, `model`, `permissionMode`, `agentType`, `Session.agentId`, `hookVersion`, `cliVersion` |
| Line | 200 | `title`, `currentStep`, `lastAction`, and every string the server writes into a `reason`, a `label`, `unavailableReason`, `unresolvableReason`, `unassessedReason`, `advisoryText` or `heldLabel` |
| Summary | 300 | `summary`, `GateBlocker.message` |
| Text | 2000 | `promptForHuman`, `suggestedReply`, `EscalationOption.payload`, `EscalationOptionInput.payload`, `EscalationWaitResponse.payload`, `note` |
| URL | 2000, and the scheme must be HTTPS | `url` |
| Path | 4096 bytes | `worktreePath`, `localPath`, `cwd`, `path`, `oldPath` |
| Policy list | 200 entries of at most 200 each | `PolicyList.value`, `protectedGlobs`, `overlapIgnoreGlobs` |
| Tool input | 65536 bytes | `EscalationRequest.input`, `EscalationRequestInput.input` |
| Patch | `maxPatchBytes` bytes | `FilePatch.patch` |

Not in the table: the key and id formats of section 3.2; `HookExchangeRequest.payload`, which is bounded by the
body limit of its route (`routes.md`); `HookExchangeResponse.stdout`, whose limits are in
`tasks/security-baseline/spec.md` (heading "The clients"); and the strings a collector reads from git and
GitHub, such as branch names, author names and logins, whose caps are set by the collectors spec (M0-15).

| Rule | Value |
|---|---|
| Final numbers | **Default.** `tasks/security-baseline/spec.md` (M0-14) owns the limits on agent-authored text. It confirms every number of the table above (heading "The numbers"), for the owner to approve at M0-18. |
| Values from a Claude Code payload | **Default.** The daemon cannot refuse a hook payload for a long value, because the hook must get its answer. A value of the class "Harness value", or a `cwd`, that exceeds its limit is stored as null where the field is nullable, and the event is counted. The stored copy of `EscalationRequest.input` is cut at 65536 bytes, after redaction, and flagged with `inputTruncated`. Three values have no null to fall back on, because a gate cannot do without them: `harnessSessionId`, `toolCallId` and `toolName`. What the daemon answers when one of them exceeds its limit is set by the hook spec (M2-39). |
| Forbidden characters | Control characters other than line feed and tab, and Unicode direction characters, are rejected in every string of a runner's request (M2-07). A Claude Code payload cannot be refused: in its free text they are removed, and its tool input keeps them as escapes. The list of code points, and the rule for an operator's own text, are in `tasks/security-baseline/spec.md` (heading "Refused characters"). |
| Links | Every `url` follows the one link rule of `tasks/security-baseline/spec.md` (heading "Links"): `https` only, also for a loopback address, with a host, and without a user name or a password. |
| Rendering | Every string is plain text. No field carries HTML or Markdown that a client renders. |
| Blank | A required string must contain a character that is not white space. |
| Server-written text | A `reason`, `label`, `message` or `advisoryText` is one English sentence the server writes. A client shows it and does not branch on it; it branches on the enum beside it. |
| Values the server composes | **Default.** The server cuts no value that it composes from a name it read. A default `title` or `displayName` is the whole branch or directory name, and a `reason` quotes a name whole. Such a value can be longer than the limit of its class. A cut of such a value would need a flag, as `inputTruncated` is one, and a cut name can read as another name. |
| Absolute paths | `worktreePath`, `localPath` and `cwd` are absolute, canonical paths on the daemon's host. They are display values. No path in a request chooses where the daemon runs git or reads a file (review V2-07); the daemon looks the path up among the worktrees it enumerated. |
| Repository paths | A file path inside a repository is relative to the worktree root, with `/` as separator, no leading `./` and no `..` segment. |
| Glob patterns | The dialect of `internal/glob` (M0-04): gitignore-style `**`, `*`, `?` and a trailing slash, on repository paths. A pattern that does not compile is a validation error. |

### 3.10 Commit ids

`CommitSHA` is a string of exactly 40 lower-case hexadecimal characters: a full SHA-1 object name. An abbreviated
name is never sent. A repository that uses SHA-256 object names has 64-character names (checked on this machine
with `git init --object-format=sha256`, git 2.56.1); v1 does not support it, and repository registration is
where such a repository is refused (**default**; M1-17 implements the check).

## 4. The three layers

Spec 3 uses one card type as request body, stored row and UI model (review V2-11). v1 separates them.

| Layer | What it is | Defined in | Implemented by | Fixtures |
|---|---|---|---|---|
| Request types | What a sender may send: only fields that sender owns, plus a client key. | Section 8 | M1-02, in `internal/domain` | One valid and one invalid example per type |
| Stored rows | What the daemon persists. Never sent as they are. | `tasks/store-schema-v1/spec.md` (M0-13) | M0-23, M1-06, M1-07, in `internal/store` | Store tests |
| Read model | What a client reads: composed by the daemon from stored rows and derived values. | Section 7 | M0-21, M1-01, in `internal/domain`; composed by M1-08 | One golden file per type, covering every enum member and every nullable field as null and as a value |

### 4.1 Request types

A request type contains no field the sender does not own. A runner cannot send control state, health, checks
with source `github`, a budget cap or an enforcement claim, because no request type has a member for them.

The ingest decoder accepts and counts an unknown member (section 3.8), with one exception. The two requests
that report on a card, `TaskUpsertRequest` and `HeartbeatRequest`, refuse a guarded member: a member with the
name of a `TaskCard` field that `ingest` does not own. Such a body is a runner that tries to set a field of
the daemon, of a collector or of the operator, for example by sending the whole card as in Spec 3. It gets a
validation error that names the member, and nothing is stored (M2-06). Section 8.1 lists the guarded members of
both types.

Every other unknown member is counted and changes nothing. That includes a Spec 3 name that v1 renamed, such
as `controlState` or `costUsd`, and a caller-supplied `urgency`, `blastRadius`, `expectedHeadSha` or `required`
in the check and escalation requests, where the server's own value wins (M2-07). Where to refuse and where to
count is a **default** ruling of this document (section 13).

### 4.2 Stored rows

The store spec owns the tables. This contract requires that stored rows can reproduce, after a restart, every
read-model field that section 4.4 classes neither as derived nor as runtime state. These values are stored
and never leave the daemon:

| Stored only | Why it is not on the wire |
|---|---|
| The transcript path of a session | A local file path of the agent; the UI has no use for it in V1. |
| The hash of an ingest credential or of the operator session secret | A secret. |
| The request hash and stored response of an idempotency key | Internal to replay. |
| The audit log | Append-only record; no read route in V1. |
| Spend events | The card carries the sum of what its sessions spent on it (section 7.3); metrics are computed from the events. |
| Recorded merges | Metrics are computed from them. |

The tool input of a pinned call is not in this list: the daemon stores the redacted copy and the hash that the
wire carries, and nothing else of it (M2-48).

### 4.3 Read model

The daemon composes a `TaskCard` from the task row, the sessions of the task, its checks and its open
escalations (M1-08). A card exists before any session attaches: `agent` is then null and `sessions` is empty.
A card whose sessions have all moved away keeps its agent and its harness (`lifecycle.md`, rule SE-5). `cost`
is added up from the spend events recorded for the task (section 7.3). The same composition feeds the snapshot,
the stream and the read routes, so the three never differ.

### 4.4 Stored, derived and runtime values

Every field of the read model is in one of three classes. The class decides what the store spec (M0-13) has
to keep for the field, and what a client reads after the daemon restarts.

| Class | What it is | After a restart |
|---|---|---|
| Stored | Stored rows reproduce it. Every field that the tables below do not name as derived or as runtime state is stored. | Unchanged. |
| Derived | Computed when the read model is built, from stored values and, where the table says so, from runtime state. No row holds it and no sender can set it. | Computed again. |
| Runtime state | Kept in the memory of the daemon and never stored. | Lost. The table says what a client reads until the value is known again. |

The tables name members, not whole objects: `Control`, `FreezeState`, `Enforcement`, `EnforcementEvidence` and
`Escalation` each mix the classes.

| Derived field | Computed from |
|---|---|
| `TaskCard.healthState` | The first member of `healthFlags` in the order `budget_exceeded`, `loop_suspected`, `offline`, `stale`; `healthy` if the set is empty. |
| `TaskCard.conflictingTaskIds` | Overlap of changed paths between tasks of one repository (M1-21). |
| `TaskCard.effectiveCapMicroUsd` | `budgetCapMicroUsd` if not null, else the repository's `policy.taskBudget.valueMicroUsd`. |
| `TaskCard.openEscalationIds` | The task's escalations with status `open`, oldest first. |
| `TaskCard.stage` value `needs_you` | At least one open escalation (D-07; `lifecycle.md`). |
| `TaskCard.turnState` | The live sessions of the task (`lifecycle.md`). |
| `Control.desired`, `Control.holds` | The hold rows in force over the task (M2-14). |
| `Control.advisoryText`, `Control.heldLabel` | `Control.desired` and `Enforcement.mode` (M2-17). |
| `FreezeState.fleetFrozen`, `FreezeState.holds` | The hold rows of scope `repo` and `fleet` in force (M2-14). |
| `Enforcement.mode` | Whether a live hook session is attached to the card (section 7.3; M2-17). A session and its end are stored. |
| `Enforcement.badge`, `Enforcement.lastCheckedAt` | The mode, and the evidence of the live sessions, which is runtime state (M2-51). |
| `TaskCard.capabilities` | The live sessions and the capability matrix (M2-17). |
| `TaskCard.blastRadius` | The collected diff and the repository's protected globs (section 9.3). |
| `BlastRadius.unassessedReason` | Whether `riskLevel` is null. V1 has one sentence for it (section 9.3), so no row holds it. |
| `TaskCard.inTaskList` | The list rule of `lifecycle.md` section 9.2, read on the daemon's clock. |
| `CheckProof.matchesHead` | `commitSha` equals the task's `headSha`. |
| `Escalation.gate` | The merge gate, evaluated on the checks and on the pinned commit (M2-12). |
| `Escalation.resolvable`, `Escalation.allowedActions`, `Escalation.unresolvableReason`, `Escalation.resolutionChannel` | The resolution matrix, and the waiter registry, which is runtime state (M2-08). |
| `RepoHealth.localOnly` | `github.state` is not `ok`. |
| Every `FleetMetrics` figure | Recorded merges, spend events, the daily budgets of the repositories and the resolved merge reviews. Whether a merge figure is known follows from the GitHub identity of the repository, the state of its GitHub collector and the period that its merge listing covers (M1-29, M2-13). |

These members are stored, although they sit beside derived ones. Each records something that happened, and
the rows in force do not give it:

| Stored field | Why a row must hold it |
|---|---|
| `Control.observed`, `Control.ackAt`, `Control.ackVia` | An acknowledgement set them (M2-16, M2-49). A restart under a freeze must not lose who confirmed it. |
| `Control.requestedAt`, `Control.sequence` | They record the last change of the holds over the task. That change may be a release, and then no hold in force carries it. |
| `FreezeState.sequence`, `FreezeState.updatedAt` | The same, for the holds of scope `repo` and `fleet`. M2-15 compares the sequence, so it must not start again after a restart. |
| `Enforcement.changedOutsideGate` | A flag that M2-52 sets. No other stored value gives it. |
| `TaskCard.healthFlags` | Written through the health-flag update of M1-48. Only `healthState` is derived from it. |
| `EnforcementEvidence.hookVersion`, `EnforcementEvidence.cliVersion` | Kept with the session row (M1-06, M2-45), unlike the rest of the evidence. |

| Runtime field | Kept in | What a client reads after a daemon start |
|---|---|---|
| `Escalation.waiterAttached` | The waiter registry (M2-08) | `false` for an open escalation that has a waiter by design, until a hook or a runner attaches again; null where it is null by design. `resolvable`, `allowedActions`, `unresolvableReason` and `resolutionChannel` follow it through the matrix. |
| `EnforcementEvidence.lastHookEventAt`, `EnforcementEvidence.lastGateEventAt`, `EnforcementEvidence.gateRoundTripSeen`, `EnforcementEvidence.failMode` | The evidence of the session (M2-51) | Null, null, `false` and null until the next hook event of the session. Once M2-51 derives the badge, the badge of its card is `gate_offline` until then; before M2-51 it is `unverified` throughout (section 7.3). |

`failMode` is the one runtime member that a sender reports: every hook exchange carries it again (section 8.2).
The plan gives the session row no column for it (M1-06). If the store spec adds one, `failMode` moves to the
stored table.

## 5. Field ownership

### 5.1 Sender classes

Every field has exactly one owner: the one sender class whose data may set it. The server enforces this by
construction: a request type has members only for fields its sender owns (section 4.1).

| Owner | Who it is | How its data arrives | Trust |
|---|---|---|---|
| `operator` | The person at the UI or the CLI. Principals `operator` (session cookie) and `cli` (local socket). | Operator requests (section 8.3) | Decides. Every change is audited with a server-set actor and time. |
| `ingest` | The agent side: a runner, the Claude Code hook payloads, and the transcript those payloads name. | Ingest requests (section 8.1) and the hook exchange (section 8.2) | A claim. It never satisfies a gate by itself (D-14) and never sets control, health or enforcement. |
| `collector` | The daemon's own reading of git and of GitHub through `gh`. | Collector passes inside the daemon | Observed by the daemon, in a worktree the daemon enumerated. |
| `server` | The daemon: ids, times, actor, state machines, policy and every derived value. | Computed | The daemon's own state. |
| `by source` | One of the classes above, chosen per instance by a field of the instance (section 5.2). | As for that class | As for that class. |
| `nested` | The field holds another type whose members have different owners. The server assembles the container; each member is owned as its own table says. | Composition | Per member. |

The simulator is not a sender class. In simulate mode it stands in for `ingest` and `collector` through the same
ingest service, and every entity it makes carries the source `simulator`.

### 5.2 Rules

1. A request can change a field only if the request's sender class owns the field. Otherwise no member for it
   exists in the request type, and a card request that names one is refused (section 4.1).
2. Where a field has no value from its owner yet, the server applies the default its table names. The default
   is not a second owner.
3. An `ingest` value never overwrites a `collector` value. `headSha`, `branch`, `worktreePath`, the diff and
   the pull request come from the collectors only. The heartbeat of v1 has no `headSha` member (section 11,
   amendment A-22).
4. The server stamps every time and every actor. A request that carries a time or an actor is rejected by the
   operator decoder; the ingest decoder counts the member and the server's value stands (M0-32, M2-05).
5. A cumulative counter (`costMicroUsd`, each class of `TokenCounts`) never decreases within one session. A
   lower report for the same session is rejected with a validation error. Another session of the same task
   starts its own counters (section 3.4).
6. An owner is a class, not a route. The operator sets `EscalationResolution.action` through the resolve
   request and `PolicyMoney.valueMicroUsd` through the policy request; `routes.md` binds each request type to
   its route and access class.

Fields marked `by source` take their owner from this table:

| Type | Field that decides | Owner per value |
|---|---|---|
| `CheckProof` | `source` | `github`: collector. `runner`: ingest. `signalbox`: server. |
| `Escalation`, `EscalationOption`, `EscalationLink`, `EscalationRequest`, `ToolCallPin` | `Escalation.origin` | `runner`, `hook`: ingest. `policy`, `collector`, `operator`: server. |
| `Cost` | `source` | `runner_reported`: ingest. `transcript_estimate`: server, from ingest token counts and the price table. `none`: the field is null and has no owner yet. |
| `Hold` | `reason` | `operator`, `kill`: operator. `budget_task`, `budget_repo_day`: server. |

Where the deciding field reads `simulator`, the simulator made the instance in place of the class that makes it
in live mode: `ingest` for a session, a runner check, a spend report or an agent's escalation, and `collector`
for a GitHub check. It adds no owner.

### 5.3 Ownership table

One row per type. A cell lists the fields that owner sets; `all` means every field of the type; `-` means none.
Each field of each type table appears in exactly one cell.

| Type | operator | ingest | collector | server | by source | nested |
|---|---|---|---|---|---|---|
| `ServerMeta` | - | - | - | all | - | - |
| `FleetMetrics` | - | - | - | all | - | - |
| `RepoDayMetrics` | - | - | - | all | - | - |
| `MetricCount` | - | - | - | all | - | - |
| `MetricMoney` | - | - | - | all | - | - |
| `MetricRatio` | - | - | - | all | - | - |
| `Repo` | `displayName` | - | `localPath`, `defaultBranch`, `github` | `id`, `registeredAt` | - | `policy`, `audit` |
| `RepoGitHub` | - | - | all | - | - | - |
| `RepoPolicy` | - | - | - | `dailyBudgetEnforced`, `identityPolicy` | - | `taskBudget`, `dailyBudget`, `protectedGlobs`, `requireCiForMerge`, `requiredChecks`, `loopThreshold`, `overlapIgnoreGlobs` |
| `PolicyMoney` | `valueMicroUsd` | - | - | `source`, `changedAt` | - | - |
| `PolicyFlag` | `value` | - | - | `source`, `changedAt` | - | - |
| `PolicyCount` | `value` | - | - | `source`, `changedAt` | - | - |
| `PolicyList` | `value` | - | - | `source`, `changedAt` | - | - |
| `RepoAudit` | - | - | all | - | - | - |
| `AuditValue` | - | - | all | - | - | - |
| `RepoHealth` | - | - | `git`, `github` | `repoId`, `localOnly`, `updatedAt` | - | - |
| `CollectorHealth` | - | - | all | - | - | - |
| `TaskCard` | `budgetCapMicroUsd` | `harness`, `title`, `currentStep`, `lastAction` | `branch`, `worktreePath`, `headSha`, `diffStat`, `pullRequest` | `id`, `repoId`, `source`, `stage`, `turnState`, `healthState`, `healthFlags`, `enforcement`, `capabilities`, `lastActionAt`, `lastHeartbeatAt`, `startedAt`, `completedAt`, `blastRadius`, `openEscalationIds`, `effectiveCapMicroUsd`, `claimedPaths`, `conflictingTaskIds`, `inTaskList` | - | `agent`, `sessions`, `control`, `checks`, `cost` |
| `AgentIdentity` | - | `agentId`, `agentRole` | `gitAuthorName`, `gitAuthorEmail`, `githubActor`, `isPersonalAccount` | `tokenScopeSummary` | - | - |
| `Session` | - | `harness`, `harnessSessionId`, `agentId`, `agentType`, `cwd`, `permissionMode`, `model` | - | `id`, `taskId`, `repoId`, `source`, `parentSessionId`, `turnState`, `startedAt`, `lastEventAt`, `endedAt` | - | `evidence` |
| `EnforcementEvidence` | - | `hookVersion`, `cliVersion`, `failMode` | - | `lastHookEventAt`, `lastGateEventAt`, `gateRoundTripSeen` | - | - |
| `Enforcement` | - | - | - | all | - | - |
| `Capability` | - | - | - | all | - | - |
| `PullRequest` | - | - | all | - | - | - |
| `Cost` | - | `tokens` | - | `source`, `reason`, `updatedAt` | `costMicroUsd` | - |
| `TokenCounts` | - | all | - | - | - | - |
| `Control` | - | `observed` | - | `desired`, `requestedAt`, `ackAt`, `ackVia`, `sequence`, `advisoryText`, `heldLabel` | - | `holds` |
| `Hold` | - | - | - | `id`, `reason`, `stopMeaning`, `actor`, `createdAt` | `scope`, `repoId`, `taskId`, `note` | - |
| `FreezeState` | - | - | - | `sequence`, `fleetFrozen`, `updatedAt` | - | `holds` |
| `ControlCommand` | - | - | - | all | - | - |
| `CheckProof` | - | - | - | `id`, `taskId`, `source`, `required`, `matchesHead`, `updatedAt` | `name`, `category`, `status`, `commitSha`, `url`, `summary` | - |
| `DiffStat` | - | - | all | - | - | - |
| `DiffFile` | - | - | all | - | - | - |
| `BlastRadius` | - | - | - | all | - | - |
| `TaskDiff` | - | - | `basis`, `baseSha`, `headSha`, `committed`, `uncommitted`, `truncated` | `taskId`, `available`, `unavailableReason`, `maxFiles`, `maxPatchBytes` | - | - |
| `FilePatch` | - | - | `path`, `group`, `baseSha`, `headSha`, `binary`, `patch`, `truncated` | `taskId`, `available`, `unavailableReason` | - | - |
| `Escalation` | - | - | - | `id`, `scope`, `origin`, `urgency`, `blastRadius`, `expectedHeadSha`, `gate`, `gateDeadlineAt`, `waiterAttached`, `resolvable`, `allowedActions`, `unresolvableReason`, `resolutionChannel`, `status`, `expiryOutcome`, `createdAt`, `resolvedAt`, `expiredAt` | `taskId`, `repoId`, `kind`, `reason`, `title`, `promptForHuman`, `options`, `suggestedReply`, `links`, `request` | `toolCallPin`, `resolution` |
| `EscalationOption` | - | - | - | `effect`, `budgetCapMicroUsd` | `id`, `label`, `action`, `payload`, `style` | - |
| `EscalationLink` | - | - | - | - | all | - |
| `EscalationRequest` | - | - | - | `inputTruncated` | `toolName`, `input`, `cwd` | - |
| `ToolCallPin` | - | - | - | `sessionId`, `inputHash` | `toolCallId` | - |
| `MergeGate` | - | - | - | all | - | - |
| `GateBlocker` | - | - | - | all | - | - |
| `EscalationResolution` | `action`, `optionId`, `note`, `reviewedHeadSha` | - | - | `actor`, `deliveredAt` | - | - |
| `TimelineEvent` | - | - | - | all | - | - |
| `TaskUpsertRequest` | - | all | - | - | - | - |
| `TaskUpsertResponse` | - | - | - | all | - | - |
| `HeartbeatRequest` | - | all | - | - | - | - |
| `CheckReportRequest` | - | all | - | - | - | - |
| `CheckReport` | - | all | - | - | - | - |
| `EscalationOpenRequest` | - | all | - | - | - | - |
| `EscalationOptionInput` | - | all | - | - | - | - |
| `EscalationRequestInput` | - | all | - | - | - | - |
| `EscalationWaitResponse` | - | - | - | all | - | - |
| `ControlPollResponse` | - | - | - | `taskId`, `desired`, `commands`, `cursor`, `serverTime` | - | `holds`, `freeze` |
| `CommandAckRequest` | - | all | - | - | - | - |
| `HookExchangeRequest` | - | all | - | - | - | - |
| `HookExchangeResponse` | - | - | - | all | - | - |
| `ResolveEscalationRequest` | all | - | - | - | - | - |
| `HoldRequest` | all | - | - | - | - | - |
| `HoldReleaseRequest` | all | - | - | - | - | - |
| `RepoRegisterRequest` | all | - | - | - | - | - |
| `RepoPolicyRequest` | all | - | - | - | - | - |
| `TaskBudgetRequest` | all | - | - | - | - | - |
| `OperatorActionRequest` | all | - | - | - | - | - |
| `SimClockRequest` | all | - | - | - | - | - |
| `SimTriggerRequest` | all | - | - | - | - | - |

## 6. Enumerations

Every enum is a string. The order below is the order of the exported value array. "Spec 3" says how the enum
relates to an enum or an inline union of Spec 3; section 10.2 gives the reasons.

| Enum | Values | Spec 3 | Notes |
|---|---|---|---|
| `TaskStage` | `queued`, `working`, `needs_you`, `in_review`, `done`, `failed`, `canceled` | kept | Set only by the lifecycle reducer. Transitions are in `lifecycle.md`. |
| `ReportedStage` | `queued`, `working`, `failed` | new | The stages a runner may report. The plan names all three (M2-06, M1-12). |
| `TurnState` | `none`, `running`, `idle`, `waiting_background` | new | No live session; a turn is in progress; the turn ended; the turn ended while background work runs (review V3-01). The signal behind `waiting_background` is **unverified** (section 14). |
| `ControlState` | `running`, `paused`, `stopped` | kept | `stopped` means locked out by a kill hold. It is not a stage. |
| `HealthState` | `healthy`, `stale`, `offline`, `loop_suspected`, `budget_exceeded` | kept | `healthy` is never a member of `healthFlags`. |
| `EnforcementMode` | `enforced_hook`, `process_signal`, `webhook`, `advisory_only` | kept | `process_signal` and `webhook` are reserved (section 3.8). |
| `EnforcementBadge` | `enforced`, `observed_only`, `unverified`, `gate_offline`, `advisory` | new | What the UI may claim (M2-51). The table of section 7.3 says which card has which badge. |
| `FailMode` | `open`, `closed` | new | The fail mode a hook was started with (D-11). |
| `Source` | `git`, `hook`, `api`, `simulator` | new | Which path created an entity: the worktree watcher, a Claude Code hook, a runner over HTTP, the simulator. |
| `ServerMode` | `live`, `simulate` | new | |
| `Scope` | `task`, `repo`, `fleet` | changed | Replaces `agent`, `repo`, `fleet`. |
| `Actor` | `operator`, `cli`, `policy`, `simulator` | new | The principal the server recorded. `policy` is the daemon's policy engine. |
| `EscalationKind` | `permission`, `decision`, `blocked`, `merge_review` | kept | Decides the Inbox section. |
| `EscalationReason` | `tool_permission`, `question`, `awaiting_input`, `ci_failed`, `stuck_loop`, `budget_cap`, `merge_conflict`, `missing_context`, `merge_gate` | new | Decides the badge. Allowed pairs are in section 9.1. |
| `EscalationOrigin` | `hook`, `runner`, `policy`, `collector`, `operator`, `simulator` | new | Who opened the escalation. |
| `EscalationStatus` | `open`, `resolved`, `expired` | changed | `overridden` is a resolution action, not a status. |
| `Urgency` | `normal`, `high`, `critical` | kept | Set by the server (section 9). |
| `RiskLevel` | `low`, `medium`, `high`, `critical` | kept | Set by the server (section 9). |
| `RiskBasis` | `enforced`, `heuristic`, `observed`, `reason`, `diff` | new | How the risk level was reached. The first three are the labels of the risk policy rows (M2-39, M2-47). `diff` is for a level that is derived from a diff; V1 produces none (section 9.3). |
| `OptionAction` | `approve`, `reject`, `reply` | kept | |
| `OptionStyle` | `primary`, `danger`, `neutral` | kept | A hint from the opener. Danger styling comes from `riskLevel`, never from this. |
| `OptionEffect` | `none`, `set_budget`, `pause`, `kill`, `not_a_loop` | new | A control effect the server attaches to an option it wrote. |
| `ResolutionAction` | `approve`, `reject`, `reply`, `override` | kept | |
| `ResolutionChannel` | `hook_gate`, `runner_wait`, `server`, `none` | new | How a resolution takes effect: a waiting hook prints it; a runner's wait call returns it; the daemon applies it; no channel exists. |
| `ExpiryOutcome` | `timeout`, `waiter_gone`, `session_ended`, `superseded`, `frozen`, `answered_in_terminal` | new | Why an escalation expired (M2-08). `answered_in_terminal`: the person answered the prompt in the terminal before an operator did (M2-59). A second operator who answered first is not an expiry: the escalation is resolved. |
| `WaitState` | `resolved`, `pending`, `paused`, `expired` | new | The answer of the wait call (M2-09). |
| `GateBlockerKind` | `check_failing`, `check_running`, `check_missing`, `check_unknown`, `head_moved`, `unpushed_commits`, `uncommitted_changes` | new | Why the merge gate blocks, or what it warns about (M2-12). The last two inform and block nothing: they occur only in `MergeGate.warnings`, never in `blockers`. |
| `CheckCategory` | `build`, `test`, `lint`, `security`, `custom` | kept | |
| `CheckStatus` | `pass`, `fail`, `running`, `missing`, `skipped`, `unknown` | changed | `missing`: observed absent. `unknown`: could not be observed. Neither is ever shown as `pass`. |
| `CheckSource` | `github`, `runner`, `signalbox`, `simulator` | new | `signalbox` marks a row the server synthesised, such as a required check that never reported. |
| `DiffBasis` | `working_tree`, `committed`, `unknown` | new | Includes uncommitted work; committed work only; no base could be found. |
| `DiffGroup` | `committed`, `uncommitted` | new | The two groups of the diff routes. |
| `FileStatus` | `added`, `modified`, `deleted`, `renamed`, `copied`, `type_changed`, `unmerged`, `untracked` | new | From the status letters of `git diff`, plus untracked files. Which git command yields the letters, and the mapping from letters to members, are **unverified** here and belong to the collectors spec (section 14). A file whose status was not established has a null `DiffFile.status`, never a guessed member (section 7.5). |
| `CostSource` | `none`, `runner_reported`, `transcript_estimate`, `simulator` | new | Cost provenance (D-15). That the transcript is the cost source of V1 is **unverified** until spike S5; another source would add a member (section 14). |
| `PolicySource` | `default`, `operator`, `simulator` | new | Where a policy value came from. |
| `IdentityPolicy` | `warn` | new | One member in V1 (D-07). |
| `AuditSource` | `not_checked`, `check_runs`, `merge_history`, `simulator` | new | How an audit value was established. M3-09 adds members for the live GitHub audit. |
| `CollectorState` | `ok`, `failing`, `unavailable` | new | `failing`: the last pass failed and will be retried, or it worked and could not establish a fact, such as the base ref; `reason` says which (the collectors spec, M0-15). `unavailable`: it cannot work until something changes, for example `gh` is not installed. |
| `MetricState` | `ok`, `unknown`, `not_applicable` | new | |
| `HoldReason` | `operator`, `budget_task`, `budget_repo_day`, `kill` | new | `budget_repo_day` is not produced in V1 (M3-10). |
| `StopMeaning` | `stop_turn`, `hold` | new | The two stop semantics of D-12. The control-plane spec defines them. |
| `ControlIntent` | `pause`, `resume`, `kill` | changed | The control members of the Spec 3 action union. |
| `AckChannel` | `hook`, `runner`, `simulator` | new | Who confirmed that a hold took effect. |
| `CapabilityAction` | `pause`, `resume`, `kill`, `reply` | new | |
| `TimelineEventType` | `stage_changed`, `check_updated`, `escalation_opened`, `escalation_resolved`, `escalation_expired`, `control_action`, `budget_warning`, `loop_detected`, `lock_conflict`, `milestone` | changed | `escalation_expired` is added. |
| `HookOutcome` | `output`, `empty`, `pending` | new | What the hook process does with the daemon's answer: print it, print nothing, or send the same exchange again (section 8.2). |
| `SimTrigger` | `check_flip`, `head_sha_drift`, `critical_escalation`, `stream_drop`, `gate_expiry`, `resolved_elsewhere` | new | Simulate-only. The last two arrive in M2. |

## 7. Read-model types

These are the types a client reads. Every member is always present (section 3.6).

### 7.1 Server and fleet

#### ServerMeta

Returned by the meta route without a credential, and sent with every snapshot.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `version` | `string` | no | server | new | Daemon version: a semantic version, or `dev` for a build without one. |
| `buildId` | `string` | no | server | new | Identifies the build. A page that sees a new value after a reconnect knows the daemon was replaced. M0-33 sets its source unless `routes.md` rules otherwise; its card proposes the main module version the Go toolchain writes into the binary, and `dev` without one. |
| `mode` | `ServerMode` | no | server | new | `simulate` when started with `--simulate`. |
| `contractVersion` | `integer` | no | server | new | `1` for this contract (M1-05). |
| `serverTime` | `Timestamp` | no | server | new | The daemon's clock when the response was built. |
| `sessionRequired` | `boolean` | no | server | new | True when operator routes need the operator session. False in simulate mode, and in every mode until M2-03 ships. |
| `priceTableDate` | `Date` | yes | server | new | Date of the price table behind cost estimates (M2-54). Null until a price table is loaded. |

#### FleetMetrics

The five figures of the header strip (L388) and the per-repository rows of the Guardrails view (L436). The
formulas are in the collectors spec (M0-15); this table fixes the shape. A figure is never a bare number: it
says whether it is known, and a money figure also says where its cost comes from (`MetricMoney.source`), so
that a client can show an estimate as estimated (D-15). The metrics route takes a `repoId`
(`routes.md` section 3.3). With it, every figure is computed over that repository alone, and `repoDays`
holds its rows only (M1-29). The snapshot and the `metrics` event always carry the figures over all
repositories.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `day` | `Date` | no | server | new | The calendar day of the window, in the daemon's time zone. |
| `timeZone` | `string` | no | server | new | Name of the daemon's time zone as Go reports it, for example `America/Chicago` or `Local`. Display only. |
| `windowStart` | `Timestamp` | no | server | new | Start of the day window, inclusive. |
| `windowEnd` | `Timestamp` | no | server | new | End of the day window, exclusive. |
| `mergedToday` | `MetricCount` | no | server | new | Pull requests merged inside the window. |
| `medianTimeToMergeMs` | `MetricCount` | no | server | new | Median of created-to-merged, in milliseconds, over the merges of the window. |
| `spendToday` | `MetricMoney` | no | server | new | Spend recorded inside the window, over all repositories. |
| `dailyCap` | `MetricMoney` | no | server | new | Sum of the repositories' daily budgets that are not null. `unknown` when every one is null. |
| `costPerMergedTask` | `MetricMoney` | no | server | new | Average cost of the tasks merged in the window. `unknown` with a reason until M2 supplies cost. |
| `reviewerPassRate` | `MetricRatio` | no | server | new | Merge reviews approved, over merge reviews resolved. `unknown` with a reason until M2 supplies resolutions. |
| `repoDays` | `RepoDayMetrics[]` | no | server | new | The table "by repo and day" of L436: one row per repository and day, for the days that the metric table of the collectors spec names (M0-15; M1-29). The day of the window is always among them, and a client groups the rows by `day` and assumes no number of days. Ordered by day, newest first, then by repository display name. |
| `updatedAt` | `Timestamp` | no | server | new | When the figures were last computed. |

#### RepoDayMetrics

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `repoId` | `RepoID` | no | server | new | The repository. |
| `day` | `Date` | no | server | new | The calendar day of the row. |
| `merged` | `MetricCount` | no | server | new | Pull requests merged that day. `not_applicable` for a repository without a GitHub identity. For any other repository `unknown`, with the reason, while its GitHub collector is not `ok`, or when the period that its merge listing covers does not reach back to the start of the day (`tasks/collectors/spec.md` sections 8.2 and 8.3). |
| `medianTimeToMergeMs` | `MetricCount` | no | server | new | As in `FleetMetrics`, for this repository. |
| `spend` | `MetricMoney` | no | server | new | Spend recorded that day for the repository's tasks. |
| `costPerMergedTask` | `MetricMoney` | no | server | new | As in `FleetMetrics`, for this repository. |
| `reviewerPassRate` | `MetricRatio` | no | server | new | As in `FleetMetrics`, for this repository. |

#### MetricCount

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `value` | `integer` | yes | server | new | The figure. Null unless `state` is `ok`. |
| `state` | `MetricState` | no | server | new | `ok`, `unknown` or `not_applicable`. |
| `reason` | `string` | yes | server | new | Why the figure is not `ok`. Null when it is. |

#### MetricMoney

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `amountMicroUsd` | `MicroUSD` | yes | server | new | The amount. Null unless `state` is `ok`. |
| `state` | `MetricState` | no | server | new | `ok`, `unknown` or `not_applicable`. |
| `reason` | `string` | yes | server | new | Why the amount is not `ok`. Null when it is. |
| `source` | `CostSource` | yes | server | new | Where the spend behind the amount comes from. Null unless `state` is `ok`, and null for `dailyCap`, which is a cap and not a cost. `none` when no spend lies behind the amount, which is then 0. When spend of several sources contributes, the weakest is named: `transcript_estimate` if any of it is an estimate, else `runner_reported`. In simulate mode all spend has the source `simulator`. A client shows the amount as estimated when the value is `transcript_estimate` (M1-42). |

#### MetricRatio

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `numerator` | `integer` | yes | server | new | Null unless `state` is `ok`. |
| `denominator` | `integer` | yes | server | new | Null unless `state` is `ok`. When it is 0 the state is `unknown`. |
| `state` | `MetricState` | no | server | new | `ok`, `unknown` or `not_applicable`. |
| `reason` | `string` | yes | server | new | Why the ratio is not `ok`. Null when it is. |

### 7.2 Repository

#### Repo

Replaces `RepoConfig` (L143 to L160). A repository is one git common directory the operator registered (D-06;
`lifecycle.md`).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `RepoID` | no | server | changed | Opaque id. It is not `owner/name`: two clones of one GitHub repository are two repositories (review V2-13). |
| `displayName` | `string` | no | operator | kept | Shown in the UI. Default: the directory name of the main worktree. |
| `localPath` | `string` | no | collector | kept | Canonical absolute path of the main worktree, as git reports it at registration and at each later registration of the same repository. Display only. |
| `defaultBranch` | `string` | no | collector | kept | Short branch name, for example `main`, detected at registration and again at each later registration of the same repository. |
| `github` | `RepoGitHub` | yes | collector | new | The GitHub identity read from the remote. Null for a repository without one; it is then always in local-only mode. |
| `policy` | `RepoPolicy` | no | nested | new | The policy values with their sources. |
| `audit` | `RepoAudit` | no | nested | changed | The guardrail audit. Replaces `mergeQueueAudit`. |
| `registeredAt` | `Timestamp` | no | server | new | When the repository was registered. |

#### RepoGitHub

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `host` | `string` | no | collector | new | Host name, for example `github.com`. |
| `owner` | `string` | no | collector | new | Account or organisation. |
| `name` | `string` | no | collector | new | Repository name. |

#### RepoPolicy

Each editable value carries its source and the time of its last change (M1-43, M2-35).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `taskBudget` | `PolicyMoney` | no | nested | changed | Cap for one task of this repository. A null amount means no cap. Default: null. |
| `dailyBudget` | `PolicyMoney` | no | nested | changed | Daily cap for the repository. Stored and shown; no V1 request sets it. Default: null. |
| `dailyBudgetEnforced` | `boolean` | no | server | new | False in V1: the daily budget is not enforced (M3-10). The UI labels the value accordingly. |
| `protectedGlobs` | `PolicyList` | no | nested | changed | Glob patterns of sensitive paths (section 3.9). Default: empty. |
| `requireCiForMerge` | `PolicyFlag` | no | nested | changed | When true, missing CI blocks the merge gate; when false it is a warning (D-14). Default: true. |
| `requiredChecks` | `PolicyList` | no | nested | new | Check names this repository requires in addition to those GitHub marks as required (D-14). Default: empty. No V1 request sets it (section 13). |
| `loopThreshold` | `PolicyCount` | no | nested | new | Consecutive identical failures that flag a loop. Default: 3 (D-15). |
| `overlapIgnoreGlobs` | `PolicyList` | no | nested | new | Paths ignored by overlap detection. Default: the lockfile list of the collectors spec. |
| `identityPolicy` | `IdentityPolicy` | no | server | new | `warn` in V1; not editable. |

#### PolicyMoney

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `valueMicroUsd` | `MicroUSD` | yes | operator | new | The amount, or null for none. |
| `source` | `PolicySource` | no | server | new | `default` until an operator request changes the value. |
| `changedAt` | `Timestamp` | yes | server | new | When the value last changed. Null while `source` is `default`. |

#### PolicyFlag

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `value` | `boolean` | no | operator | new | The setting. |
| `source` | `PolicySource` | no | server | new | As in `PolicyMoney`. |
| `changedAt` | `Timestamp` | yes | server | new | As in `PolicyMoney`. |

#### PolicyCount

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `value` | `integer` | no | operator | new | The setting. `loopThreshold` accepts 2 to 100; the range is a **default** of this document. |
| `source` | `PolicySource` | no | server | new | As in `PolicyMoney`. |
| `changedAt` | `Timestamp` | yes | server | new | As in `PolicyMoney`. |

#### PolicyList

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `value` | `string[]` | no | operator | new | The entries, in the order saved. At most 200 entries of at most 200 code points each. |
| `source` | `PolicySource` | no | server | new | As in `PolicyMoney`. |
| `changedAt` | `Timestamp` | yes | server | new | As in `PolicyMoney`. |

#### RepoAudit

Replaces `mergeQueueAudit` (L152 to L159). Every value can say "unknown" (review V3-09). In V1
`hasBranchProtection`, `hasMergeQueue` and `ungatedBotsDetected` are always null with source `not_checked`; the
live audit is M3-09, and what a read-only credential can see of these settings is **unverified** (section 14).
`ciConfigured` comes from observed check runs and `personalLoginMergesDetected` from recorded merges (M1-26).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `hasBranchProtection` | `AuditValue` | no | collector | changed | Whether the default branch is protected. |
| `hasMergeQueue` | `AuditValue` | no | collector | changed | Whether a merge queue is enabled. |
| `ciConfigured` | `AuditValue` | no | collector | changed | Whether check runs have been observed for the repository. |
| `ungatedBotsDetected` | `AuditValue` | no | collector | changed | Whether a bot merged pull requests, judged from observed merge history (D-14; review V3-09, option A). |
| `ungatedBots` | `string[]` | no | collector | changed | The bot logins behind a true `ungatedBotsDetected`. Empty when the value is false or null: empty does not mean "none found". |
| `personalLoginMergesDetected` | `AuditValue` | no | collector | changed | Whether a recorded merge was made by an operator login (M1-26). |

#### AuditValue

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `value` | `boolean` | yes | collector | new | True, false, or null for unknown. A client shows null as "unknown", in amber, never as safe. |
| `source` | `AuditSource` | no | collector | new | How the value was established. `not_checked` when no collector looks at it in this version. |
| `checkedAt` | `Timestamp` | yes | collector | changed | When a collector last looked. Null when none ever did, as with source `not_checked`. A null value can have a time: the collector looked and could not tell. Replaces the single `lastAuditedAt`. |
| `reason` | `string` | yes | collector | new | What the reader has to know about the value. For a null value it says why, for example "Not checked in this version", and is never null. It may also stand beside a known value and say what that value rests on: when no personal merge was seen, it names the period looked at (M1-26). Null when there is nothing to add to a known value. |

#### RepoHealth

The state of the collectors for one repository. It is its own entity, keyed by `repoId`, with its own stream
event, so a failing collector does not rewrite the repository.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `repoId` | `RepoID` | no | server | new | The repository. |
| `git` | `CollectorHealth` | no | collector | new | The git collector. |
| `github` | `CollectorHealth` | no | collector | new | The GitHub collector. `unavailable` for a repository without a GitHub identity. |
| `localOnly` | `boolean` | no | server | new | Derived: true when `github.state` is not `ok`. Remote checks then show as `missing`, never as `pass`: the GitHub collector stores them so (M1-24). That is a change of the checks, so the cards are published (`stream.md` section 3.2). No member of a card is derived from `localOnly`. |
| `updatedAt` | `Timestamp` | no | server | new | When this entity last changed. |

#### CollectorHealth

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `state` | `CollectorState` | no | collector | new | `ok`, `failing` or `unavailable`. |
| `reason` | `string` | yes | collector | new | Why the state is not `ok`, for example "gh is not logged in to github.com". Null when it is `ok`. |
| `lastSuccessAt` | `Timestamp` | yes | collector | new | End of the last pass that worked, as the collector knew it when the entry was last written. Null if none has. |
| `lastAttemptAt` | `Timestamp` | yes | collector | new | End of the pass that last wrote the entry. An entry is written when `state` or `reason` changes, not at every pass (M1-20), so this says since when the entry reads as it does. Null before the first pass. |

### 7.3 Task card

#### TaskCard

Replaces `AgentTaskCard` (L229 to L259). It is a read model: no request has this shape. One card exists per
registered repository, worktree and branch (D-06; `lifecycle.md`).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `TaskID` | no | server | kept | Made by the server when the card is created. |
| `repoId` | `RepoID` | no | server | kept | The repository of the worktree. |
| `source` | `Source` | no | server | new | Which path created the card. A card the watcher created keeps `git` after a session attaches. |
| `branch` | `string` | yes | collector | changed | Short branch name. Null for a card that is keyed by its path, which is a detached worktree. A card keeps its branch name while its worktree is detached, for example during a rebase (`lifecycle.md` section 3.1). |
| `worktreePath` | `string` | no | collector | kept | Canonical absolute path of the worktree. Display only. |
| `headSha` | `CommitSHA` | yes | collector | kept | HEAD of the worktree as the daemon last read it. Null before the first read, and while HEAD names no commit: a branch without a commit, or a damaged worktree. A read that fails leaves the last value, because only a complete worktree list changes a card (`lifecycle.md`); the health of the repository shows the failure (section 7.2). |
| `harness` | `string` | no | ingest | changed | The harness of the latest session (section 3.2). `unmanaged` until a session attaches. Moved here from `AgentIdentity`. |
| `agent` | `AgentIdentity` | yes | nested | changed | Null when no session ever attached: an unmanaged worktree. The UI shows "No agent attached". The identity values that the daemon collects itself are not shown while it is null (see `AgentIdentity`). |
| `sessions` | `Session[]` | no | nested | new | Sessions of the task that have not ended, newest `startedAt` first. **Default.** At most the 20 newest are listed; `turnState` and `enforcement` are still computed over every live session. |
| `title` | `string` | no | ingest | kept | Default: the branch name, or the worktree directory name for a card without a branch. |
| `stage` | `TaskStage` | no | server | kept | Set by the lifecycle reducer. A runner reports events, not stages (section 8.1). |
| `turnState` | `TurnState` | no | server | new | Derived from the live sessions: `running` if any is running, else `waiting_background`, else `idle`, else `none`. |
| `control` | `Control` | no | nested | new | Desired and observed control state. Replaces `controlState`. |
| `healthState` | `HealthState` | no | server | kept | The primary health value, derived from `healthFlags` (section 4.4). |
| `healthFlags` | `HealthState[]` | no | server | new | Every health condition that holds, without `healthy`. Empty for a healthy task and for a card without a session: stale and offline apply only to cards with a session. |
| `enforcement` | `Enforcement` | no | server | new | The enforcement claim and its evidence. Replaces `enforcementMode`. |
| `capabilities` | `Capability[]` | no | server | new | One entry per `CapabilityAction` the server knows, in enum order. |
| `currentStep` | `string` | yes | ingest | changed | What the agent says it is doing. Null when never reported. |
| `lastAction` | `string` | yes | ingest | changed | The last action the agent reported. Null when never reported. |
| `lastActionAt` | `Timestamp` | yes | server | changed | Server time when `lastAction` last changed. Null with it. |
| `lastHeartbeatAt` | `Timestamp` | yes | server | changed | Server time of the last heartbeat or hook event. Null for a card without a session. |
| `startedAt` | `Timestamp` | no | server | kept | When the card was created. |
| `completedAt` | `Timestamp` | yes | server | changed | Set by the reducer when the stage becomes `done`, `failed` or `canceled`. Null before. |
| `checks` | `CheckProof[]` | no | nested | kept | The check proofs of the task, required ones first, then by name. |
| `diffStat` | `DiffStat` | no | collector | kept | Statistics of the change against the base. |
| `blastRadius` | `BlastRadius` | yes | server | changed | Derived from the diff (section 9.3). Null while `diffStat.basis` is `unknown`. |
| `openEscalationIds` | `EscalationID[]` | no | server | changed | The open escalations of the task, oldest first. Replaces `activeEscalationId`. |
| `pullRequest` | `PullRequest` | yes | collector | new | The open or last pull request of the branch. Null when none is known, as for a repository without a GitHub identity. **Default.** While the GitHub collector fails, the card keeps the last pull request it read (M1-23), and a client marks it as last known while `RepoHealth.localOnly` of its repository is true. |
| `cost` | `Cost` | no | nested | new | Tokens and cost of the task, added up over its sessions, with their provenance. |
| `budgetCapMicroUsd` | `MicroUSD` | yes | operator | changed | The cap of this task. Null means the repository's task budget applies. |
| `effectiveCapMicroUsd` | `MicroUSD` | yes | server | new | Derived (section 4.4). Null means no cap applies. |
| `claimedPaths` | `string[]` | no | server | kept | Always empty in V1: explicit claims arrive in M3-02. |
| `conflictingTaskIds` | `TaskID[]` | no | server | kept | Derived: tasks of the same repository that changed a path this task also changed. Ordered by id. |
| `inTaskList` | `boolean` | no | server | new | Derived: true while the snapshot and the task list hold the card (`lifecycle.md` section 9.2), so every card of `Snapshot.tasks` and `TaskList.tasks` has true. False stands only in a `task` event and in an answer that carries one card: the card has left the list, or it was read by its id while the list leaves it out. A client removes a card with false from its store (`stream.md` section 4.1). The member is a **default** of this document. |

#### AgentIdentity

Composed from the latest session of the task and from what the daemon reads itself. Every member can be
unknown, so every member is nullable.

Four members need no session: the daemon reads `gitAuthorName` and `gitAuthorEmail` from git, and
`githubActor` and `isPersonalAccount` from the pull request (M1-26). They are members of this type all the
same. A card that no session ever attached to has a null `agent`, so the four values are stored and are not
shown while it is null; they appear once a session attaches (M2-45). The plan chose this: the card of M1-26
says so, and the board shows no login marker on such a card (M1-36). Under the identity policy `warn` the
repository carries the warning, once, in `RepoAudit.personalLoginMergesDetected` (D-07; review V3-20). That
the four values stay inside `agent` is a **default** the owner can change before the freeze by moving them
to the card (section 13.2). After the freeze it is a breaking change (section 3.8).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `agentId` | `string` | yes | ingest | changed | The id a runner declared. Null for a Claude Code session, which has none; the UI then shows `harness`. |
| `agentRole` | `string` | yes | ingest | changed | The role a runner declared, for example `test-fixer`. |
| `gitAuthorName` | `string` | yes | collector | changed | `user.name` in effect in the worktree, read by the daemon (M1-26). |
| `gitAuthorEmail` | `string` | yes | collector | changed | `user.email` in effect in the worktree, read by the daemon. |
| `githubActor` | `string` | yes | collector | kept | Login of the pull request author. Null without a pull request. |
| `isPersonalAccount` | `boolean` | yes | collector | changed | True when the pull request author or the merging login is an operator login, false when it is another login, null when the login or the list of operator logins is unknown (M1-26). |
| `tokenScopeSummary` | `string` | yes | server | kept | Always null in V1. |

#### Session

One agent session attached to a task (review V2-10). Subagent sessions are sessions with a parent.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `SessionID` | no | server | new | Made by the server when the session is first seen. |
| `taskId` | `TaskID` | no | server | new | The task the session is attached to now. The server resolves it from `cwd` on every event. |
| `repoId` | `RepoID` | no | server | new | The repository of that task. |
| `harness` | `string` | no | ingest | new | For example `claude-code` (section 3.2). |
| `harnessSessionId` | `string` | no | ingest | new | The harness's own session id. For a runner that sends none, the server uses the `clientKey`. |
| `source` | `Source` | no | server | new | `hook`, `api` or `simulator`. Never `git`. It is not the start reason Claude Code reports. |
| `parentSessionId` | `SessionID` | yes | server | new | The parent session of a subagent session. Null for a top-level session. |
| `agentId` | `string` | yes | ingest | new | The harness's subagent id. Null for a top-level session. |
| `agentType` | `string` | yes | ingest | new | The harness's subagent type. Null for a top-level session. |
| `cwd` | `string` | yes | ingest | new | The working directory last reported. Display only (section 3.9). |
| `permissionMode` | `string` | yes | ingest | new | The permission mode the harness last reported, taken as given. |
| `model` | `string` | yes | ingest | new | The model the harness last reported, taken as given. |
| `turnState` | `TurnState` | no | server | new | The turn state of this session. Never `none`. |
| `startedAt` | `Timestamp` | no | server | new | Server time of the first event. |
| `lastEventAt` | `Timestamp` | no | server | new | Server time of the last event. |
| `endedAt` | `Timestamp` | yes | server | new | Server time of the end. Null while the session is live. |
| `evidence` | `EnforcementEvidence` | no | nested | new | What backs an enforcement claim for this session. |

The review names the Claude Code payload fields behind three of these members: `agent_id` on the tool calls
of a subagent (V2-10), `permission_mode` (V1-11), and `model`, which is present on tool events from Claude Code
2.1.345 (V4-07) and is therefore null on older versions. It names none for `agentType`. Which events carry
each field is **unverified** until spike S1 records the payloads (section 14).

#### EnforcementEvidence

What the daemon knows about the hook of one session. `hookVersion` and `cliVersion` are stored with the
session. The other four members are runtime state: the daemon keeps them in memory and rebuilds them from the
next hook event after a start (M2-51; section 4.4).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `lastHookEventAt` | `Timestamp` | yes | server | new | Server time of the last hook event of any kind. Null when none arrived since the daemon started. |
| `lastGateEventAt` | `Timestamp` | yes | server | new | Server time of the last event that can hold a tool call. Null when none arrived since the daemon started. |
| `gateRoundTripSeen` | `boolean` | no | server | new | True once a gate event was answered and the session went on. False again after a daemon start, until that is seen again. |
| `hookVersion` | `string` | yes | ingest | new | Version of the `signalbox` binary that ran the hook, from the hook exchange. |
| `cliVersion` | `string` | yes | ingest | new | Version of the harness CLI. Null when unknown. Its source is **unverified**: the review found no payload field that carries it (M2-45; section 14). |
| `failMode` | `FailMode` | yes | ingest | new | The fail mode the hook was started with, from the latest hook exchange. Null when no hook event arrived since the daemon started. |

#### Enforcement

The server derives `mode`, `badge` and `lastCheckedAt`, and it alone sets the stored flag `changedOutsideGate`
(review V1-11). A sender cannot claim enforcement.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `mode` | `EnforcementMode` | no | server | changed | `enforced_hook` while a live hook session is attached to the card, else `advisory_only` (M2-17). The table below gives the cases. Replaces the self-declared `enforcementMode`. |
| `badge` | `EnforcementBadge` | no | server | new | What the UI may claim, by the table below (M2-51). |
| `lastCheckedAt` | `Timestamp` | yes | server | new | The newest `lastGateEventAt` over the live sessions. Null when there is none, and so after a daemon start until the next gating event. The UI shows its age from server time. |
| `changedOutsideGate` | `boolean` | no | server | new | True when a protected path changed without a matching approved permission (M2-52). False before M2-52. |

A live session is one that has not ended. A hook session has `source` `hook`, and a runner session has
`source` `api`. A session and its end are stored, so the mode is the same before and after a restart.

| Live sessions of the card | Mode | Badge |
|---|---|---|
| None: only the collectors see the card | `advisory_only` | `observed_only` |
| At least one, and none of them is a hook session | `advisory_only` | `advisory` |
| At least one hook session | `enforced_hook` | `gate_offline` from a daemon start until the next hook event of the session; this value wins over the other two. Otherwise `enforced` while a gating event lies inside the window, and `unverified` when none does. |

The hook spec (M2-39) owns the rules of the third row, which M2-51 implements: the length of the window, the
CLI versions that may read `enforced`, and which session decides when several hook sessions are live. This
table fixes which values a card of each kind can show. A runner session never gives `enforced`.

Two rulings here are a **default** of this document (section 13.2). First, a hook session whose evidence
nobody derives yet has the badge `unverified`: that is every card of the third row until M2-51 lands. Hook
sessions attach from M2-45 on. The first two rows need no evidence and hold from the first read model on
(M1-08). Second, in simulate mode every session has `source` `simulator`; the simulator makes each one in
place of a hook session or of a runner session (section 5.2), and the table applies to the kind it stands for.

#### Capability

What the task can honour now. For `reply` the answer rests on a pending gate: whether a reply can reach a
session outside one is **unverified** until spike S3, and M2-59 then builds the relay or records that V1 has
none (section 14). Until then `reply` is available only while a gate of the task waits.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `action` | `CapabilityAction` | no | server | new | The action. |
| `available` | `boolean` | no | server | new | Whether the task can honour the action now, by the capability matrix (M2-17). False for every action before M2-17. |
| `label` | `string` | yes | server | new | Wording the UI must show with the action, for example "Locked out; process still running" for a kill that is a lock-out. Null when none. |
| `reason` | `string` | yes | server | new | Why the action is unavailable. Null when it is available. |

#### PullRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `number` | `integer` | no | collector | changed | Pull request number. Was `prNumber`. |
| `url` | `string` | no | collector | changed | `https` URL of the pull request. Accepted only if it belongs to the repository's GitHub identity (M1-23). Was `prUrl`. |
| `headSha` | `CommitSHA` | no | collector | new | Head commit of the pull request. |
| `draft` | `boolean` | no | collector | new | Whether it is a draft. |

#### Cost

Cost provenance (D-15; review V1-08). A client labels the figure by `source`: an estimate is shown as
estimated, and `none` as "cost unknown".

A sender reports counters that are cumulative per session (section 3.4), and several sessions attach to one
card over time (D-06). The card therefore carries a sum: `costMicroUsd` and each class of `tokens` add up what
each session, ended ones included, spent while it was attached to the task. That is the increase of its
counters over the spend events recorded for the task (`lifecycle.md` section 4.3). A session that moves to
another card leaves its earlier spend behind. A new session never lowers the figures of the card, and a
session that starts again at 0 is not refused. That the card carries this sum, and which `source` it then
names, is a **default** of this document (section 13.2). The store spec sets the key of a spend event (M0-13);
the plan already rules out the task alone as that key, for the same reason (M1-07).

Two sessions must not count the same tokens. A runner that drives a Claude Code session whose hooks report to
the same daemon leaves `tokens` and `costMicroUsd` null in its heartbeats, because the daemon already
estimates that session from its transcript (M2-54).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `source` | `CostSource` | no | server | new | Where the figures come from. `none` until a first spend event. When the sessions of the task have different sources, the weakest is named: `transcript_estimate` if any session is estimated, else `runner_reported`. In simulate mode the simulator makes every spend event, each with the source `simulator`. |
| `costMicroUsd` | `MicroUSD` | yes | by source | changed | Cost of the task: the sum over its sessions. Null when `source` is `none`. Null also when a part of the sum is not known, because a model that contributes has no price or a session reported tokens and never a cost; `reason` then says which, and the tokens are still shown when they are known. Was `costUsd`. |
| `tokens` | `TokenCounts` | yes | ingest | new | Tokens of the task: the sum over its sessions, per class. Null when `source` is `none`. Null also when a session reported a cost and never tokens, because the sum would leave a part out (**default**, section 13.2). A client then shows the tokens as unknown, never as 0. |
| `reason` | `string` | yes | server | new | Why `costMicroUsd` is null. Null when it is known. |
| `updatedAt` | `Timestamp` | yes | server | new | Server time of the last spend event. Null when there is none. |

#### TokenCounts

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `input` | `integer` | no | ingest | changed | Input tokens that were not read from a cache. Was `tokensIn`. |
| `output` | `integer` | no | ingest | changed | Output tokens. Was `tokensOut`. |
| `cacheRead` | `integer` | no | ingest | new | Input tokens read from a cache. |
| `cacheWrite` | `integer` | no | ingest | new | Input tokens written to a cache. |

### 7.4 Control

Control is modelled as what was asked for against what was confirmed (review V1-04). The rules of holds,
their precedence, the two stop meanings and command delivery are in `tasks/control-plane/spec.md` (M2-01);
this section fixes the shapes. Before the M2 control tasks land, every card has `desired` `running`,
`observed` null, `sequence` 0 and no holds.

The control sequence is the field M2-15 compares. One control counter exists per daemon database. It rises by
one with every hold applied and every hold released. Every start of the daemon also raises it to the clock in
Unix milliseconds, unless it is higher already, so that a restored backup cannot give out a value twice. It
never falls, and its values have gaps: on a new database the first hold change gets the start time in
milliseconds plus one, not 1. The store and control-plane specs say where it is kept. `Control.sequence` and
`FreezeState.sequence` carry its value at the last change that concerns them; a start alone changes neither.
An operator request sends the value it saw back as `seenSequence` (section 8.3), and the server compares it
for equality with the current value of the same member. The two members are never compared with each other:
a card created under a standing hold after a restart has a `Control.sequence` far above
`FreezeState.sequence`.

#### Control

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `desired` | `ControlState` | no | server | changed | Derived from the holds in force over the task: `stopped` if a kill hold applies, else `paused` if any hold applies, else `running`. Was `controlState`. |
| `observed` | `ControlState` | yes | ingest | new | The state a hook or a runner last confirmed. Null when nothing was confirmed since `requestedAt`, and on a card that was never held. A null value alone is not a pending request: the table below says what the UI shows. |
| `requestedAt` | `Timestamp` | yes | server | new | When the holds over the task last changed: a hold was applied or released over it, also when `desired` stayed the same. It changes together with `sequence`, and `observed` is null again from that moment. Null when no hold ever affected the task. For a task created while a hold covers it, the time of its creation. That every hold change moves it, and not only a change of `desired`, is a **default** of this document (section 13.2). |
| `ackAt` | `Timestamp` | yes | server | new | Server time of the confirmation behind `observed`. Null with it. |
| `ackVia` | `AckChannel` | yes | server | new | Who confirmed. Null with `observed`. |
| `sequence` | `integer` | no | server | new | Value of the daemon's control counter at the last hold change that affected this task: a hold applied or released over it. It changes together with `requestedAt`. For a task created while a hold of scope `repo` or `fleet` covers it, the value of the counter at its creation. 0 when no hold ever affected the task. |
| `holds` | `Hold[]` | no | nested | new | Every hold in force over the task, of task, repo and fleet scope, oldest first. A hold of scope `repo` or `fleet` is in force over every task of its scope, a finished one included, because a session can still work on a finished card (`lifecycle.md`, `session_start` on a finished card). This is a **default** of this document (section 13.2), and section 16 hands it to the control-plane spec (M2-01). |
| `advisoryText` | `string` | yes | server | new | Set while a hold applies to a task whose mode is `advisory_only`: "Advisory pause only — runner does not support remote stop; halt local process manually." (L360). Null otherwise. |
| `heldLabel` | `string` | yes | server | new | The label of the held state when it is not enforced: "held (advisory)" (M2-17). Null otherwise. |

What the UI shows for the control state of a card follows from `desired`, from `Enforcement.mode` and from
`observed`, in this order. The last column names the count of the freeze banner that the card adds to (M2-33);
`-` means none.

| Desired | Mode | Observed | The UI shows | Coverage count |
|---|---|---|---|---|
| `running` | any | any | No control label. A null `observed` here means that the card was never held, or that it was released and nothing confirmed the release; neither is a pending request. | - |
| `paused`, `stopped` | `enforced_hook` | Equal to `desired` | The confirmed state, with `ackAt` and `ackVia`. | acknowledged |
| `paused`, `stopped` | `enforced_hook` | Null, or another state | A request, not a stop: "pause requested" or "stop requested", with `requestedAt`. | not answered yet |
| `paused`, `stopped` | `advisory_only` | any | `heldLabel` with `advisoryText`. Never the confirmed state, whatever a runner acknowledged (M2-17). | advisory |

After a release `observed` is null until something confirms again, and it may stay null: the plan has the hook
acknowledge an enforcement, not a release (M2-49), while a runner acknowledges the `resume` command (M2-16).
The first row covers both. Every other hold change over a held task sets `observed` to null as well: a second
hold applied, or one of two holds released. A card of the mode `enforced_hook` then shows the request again
(third row) until something confirms once more, because nothing has confirmed the holds as they are now.

#### Hold

One reason a task, a repository or the fleet is held. Holds are rows; a task's state is the union of the holds
over it, and releasing one leaves the others in force (M2-14). `stopMeaning` names what the hold asks for, not
how the hook achieves it: which hook output ends a turn is **unverified** until spike S4, and the plan names a
fallback (M2-49). The two members stand in both cases (section 14).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `HoldID` | no | server | new | Made by the server. |
| `scope` | `Scope` | no | by source | new | `task`, `repo` or `fleet`. |
| `repoId` | `RepoID` | yes | by source | new | The repository for scope `repo`; the task's repository for scope `task`; null for scope `fleet`. |
| `taskId` | `TaskID` | yes | by source | new | The task for scope `task`; null otherwise. |
| `reason` | `HoldReason` | no | server | new | Why the hold exists. An operator pause has `operator`; an operator kill has `kill`. |
| `stopMeaning` | `StopMeaning` | no | server | new | Chosen by the server from scope and reason (D-12): `hold` for a single-task pause, `stop_turn` otherwise. |
| `actor` | `Actor` | no | server | new | Who applied it, from the authenticated principal. |
| `note` | `string` | yes | by source | new | The operator's reason text, or the server's text for a budget hold. Required and not blank for scope `repo` and `fleet`. |
| `createdAt` | `Timestamp` | no | server | new | When the hold was applied. |

#### FreezeState

The repository and fleet holds in force. The banner of L394 reads operator, reason and time from the fleet
hold in `holds`.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `sequence` | `integer` | no | server | new | Value of the control counter at the last change of a repo or fleet hold. 0 when there never was one. |
| `fleetFrozen` | `boolean` | no | server | new | Derived: true when a hold of scope `fleet` is in force. |
| `holds` | `Hold[]` | no | nested | new | Every hold of scope `repo` or `fleet` in force, oldest first. Task holds are on the cards. |
| `updatedAt` | `Timestamp` | no | server | new | When this state last changed. The daemon's start time when it never did. |

#### ControlCommand

What a runner reads from the control poll (M2-16). There is no reply command in V1.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `CommandID` | no | server | new | Made by the server. |
| `taskId` | `TaskID` | no | server | new | The task the command is for. |
| `sequence` | `integer` | no | server | new | Value of the control counter when the command was queued. Commands of one task have rising sequences. |
| `intent` | `ControlIntent` | no | server | new | What the runner must do. |
| `stopMeaning` | `StopMeaning` | yes | server | new | For `pause`: how to stop. Null for `resume` and `kill`. |
| `holdId` | `HoldID` | yes | server | new | The hold that caused the command. Null for a `resume` that follows the last release. |
| `createdAt` | `Timestamp` | no | server | new | When it was queued. |
| `expiresAt` | `Timestamp` | no | server | new | After this time the command is dropped. The length is set by the control-plane spec. |
| `ackAt` | `Timestamp` | yes | server | new | When it was acknowledged. Null before. |
| `ackVia` | `AckChannel` | yes | server | new | Who acknowledged it. Null before. |

### 7.5 Proof

#### CheckProof

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `CheckID` | no | server | kept | Made by the server. One proof exists per task, source and name. |
| `taskId` | `TaskID` | no | server | new | The task the proof belongs to. |
| `name` | `string` | no | by source | kept | For example `unit-tests`. |
| `category` | `CheckCategory` | no | by source | kept | For source `github` the collector infers it from the name (collectors spec). |
| `status` | `CheckStatus` | no | by source | kept | The enum gains `unknown`. A runner may report `pass`, `fail`, `running` and `skipped` only. |
| `source` | `CheckSource` | no | server | new | Who produced the proof (review V3-15). A proof with source `runner` is shown as self-reported and does not satisfy the merge gate (D-14). |
| `required` | `boolean` | no | server | kept | True when GitHub lists the check as required, when the repository's `requiredChecks` names it, or when the server made the row itself: a row of source `signalbox` is always required (the collectors spec, M0-15). Never taken from a runner. |
| `commitSha` | `CommitSHA` | yes | by source | kept | The commit the check ran on. Null only for a row with source `signalbox`. |
| `matchesHead` | `boolean` | no | server | new | Derived: `commitSha` equals the task's `headSha`. A proof for another commit does not count. |
| `url` | `string` | yes | by source | changed | `https` link to the run or its log. Null when none. Was optional. |
| `summary` | `string` | no | by source | kept | One line, for example "142 passed, 0 failed (18s)". Empty string when the source gave none. |
| `updatedAt` | `Timestamp` | no | server | kept | Server time when the proof last changed. |

#### DiffStat

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `basis` | `DiffBasis` | no | collector | new | What the numbers cover (M1-19). The UI shows it as a label next to them. |
| `baseRef` | `string` | yes | collector | new | The ref the merge base was taken against, for example `refs/remotes/origin/main`. Null when `basis` is `unknown`. |
| `baseSha` | `CommitSHA` | yes | collector | new | The merge base. Null when `basis` is `unknown`. |
| `filesChanged` | `integer` | yes | collector | changed | Null when `basis` is `unknown`. A lower bound when `truncated`. |
| `insertions` | `integer` | yes | collector | changed | As `filesChanged`. A file whose own `insertions` is null adds nothing: a binary file, or one whose lines were not counted. |
| `deletions` | `integer` | yes | collector | changed | As `insertions`. |
| `files` | `DiffFile[]` | no | collector | changed | The changed files, by path, up to the collector's cap. Replaces `changedFiles`. Empty when `basis` is `unknown`. |
| `truncated` | `boolean` | no | collector | new | True when the cap was hit: `files` is incomplete and the counts are lower bounds. |

#### DiffFile

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `path` | `string` | no | collector | new | Repository path (section 3.9). |
| `oldPath` | `string` | yes | collector | new | The former path of a renamed or copied file. Null otherwise. |
| `status` | `FileStatus` | yes | collector | new | What happened to the file. Null when the collector could not establish it, because the git commands in use report no status for the file. Never a guessed member. |
| `insertions` | `integer` | yes | collector | new | Lines added. Null for a binary file, and for a file whose lines the git commands in use do not count; `binary` is then false. Never 0 for "not counted". |
| `deletions` | `integer` | yes | collector | new | Lines removed. Null whenever `insertions` is null. |
| `binary` | `boolean` | no | collector | new | True when git reports the file as binary. False when git reported nothing about it. |

Null is needed because of what git prints. The plan's collector reads the changed paths with `--name-only -z`
and the statistics with `diff-tree -r -M --numstat -z` (M0-15, M1-19). Run on git 2.56.1 for this document,
neither command prints a status letter, an untracked file is in neither output, and `--numstat` prints `-` for
both counts of a binary file. Which command yields the status is a matter of the collectors spec (section 14).
Whatever it rules, the collector reports what it knows and nothing else:

| Case | `status` | `insertions`, `deletions` | `binary` |
|---|---|---|---|
| A binary file | As established, else null | Null | `true` |
| An untracked file | `untracked`: the collector lists these files itself | Null, unless the collector counts their lines | `false`, unless git reported it as binary |
| A file under the names-only fallback of D-08 | As established, else null | Null | `false` |
| Any other file | As established, else null | As counted | `false` |

#### BlastRadius

Every member is derived by the server. No request carries a blast radius (reviews V3-02, V3-16). Where no
level was assessed, `riskLevel` and `basis` are null and `unassessedReason` says why; such a blast radius is
never shown as `low`. In V1 that is every card and every merge review (sections 9.3 and 9.4). A diff that is
not known is a null `TaskCard.blastRadius`. The nullable level is a **default** (section 13): the collectors
spec (M0-15) and the card of M1-01 ask for it.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `riskLevel` | `RiskLevel` | yes | server | changed | From section 9. Null when no level was assessed. Danger styling follows the values `high` and `critical`. The second keypress of D-13 follows `high`, `critical` and null (M2-24). |
| `basis` | `RiskBasis` | yes | server | new | How the level was reached, so a heuristic is never shown as a guarantee. Null exactly when `riskLevel` is null. |
| `unassessedReason` | `string` | yes | server | new | Why no level was assessed: one line that the UI shows with "not assessed" (M1-39). Null exactly when `riskLevel` is set. |
| `summary` | `string` | no | server | kept | One line written by the server, for example "Modifies 4 files including auth middleware". |
| `sensitivePathsTouched` | `string[]` | no | server | kept | Repository paths that match a protected glob, by path. At most 50 are listed; the cap is a **default** of this document. |
| `externalSideEffects` | `string[]` | no | server | kept | Identifiers from the risk policy table (M2-47), for example `git_push`, `db_migration`, `package_install`. Empty on a card in V1. |

#### TaskDiff

The file list of the diff route (M1-28). The server finds the worktree from the task id.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `taskId` | `TaskID` | no | server | new | The task. |
| `available` | `boolean` | no | server | new | False when the diff cannot be produced. The lists are then empty. |
| `unavailableReason` | `string` | yes | server | new | Why not. Null when available. |
| `basis` | `DiffBasis` | no | collector | new | As in `DiffStat`. |
| `baseSha` | `CommitSHA` | yes | collector | new | The merge base. Null when unknown. |
| `headSha` | `CommitSHA` | yes | collector | new | HEAD when the list was built. A client that reviews the diff holds this value and sends it as `reviewedHeadSha`. |
| `committed` | `DiffFile[]` | no | collector | new | Files changed between the base and HEAD. |
| `uncommitted` | `DiffFile[]` | no | collector | new | Files changed in the working tree against HEAD, including untracked files. |
| `truncated` | `boolean` | no | collector | new | True when a list was cut at `maxFiles`. |
| `maxFiles` | `integer` | no | server | new | The file cap in force. |
| `maxPatchBytes` | `integer` | no | server | new | The cap of one file's patch in force. |

#### FilePatch

One file's patch (M1-28). The server serves a file only if it is in the list.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `taskId` | `TaskID` | no | server | new | The task. |
| `path` | `string` | no | collector | new | Repository path. |
| `group` | `DiffGroup` | no | collector | new | Which of the two groups the patch is for. |
| `baseSha` | `CommitSHA` | yes | collector | new | As in `TaskDiff`. |
| `headSha` | `CommitSHA` | yes | collector | new | As in `TaskDiff`. |
| `available` | `boolean` | no | server | new | False when no patch can be shown. `unavailableReason` says why. The cases are in `routes.md` (heading "Rules of single routes"), in the collectors spec (heading "Diff files and patches") and, for a patch that the filter withholds, in `tasks/security-baseline/spec.md` (heading "Diffs"). |
| `unavailableReason` | `string` | yes | server | new | Why not. Null when available. |
| `binary` | `boolean` | no | collector | new | True for a binary file. |
| `patch` | `string` | yes | collector | new | Unified diff text of the file. It is cut at `maxPatchBytes` bytes and then filtered, so it can be longer than that: the collectors spec (heading "Diff files and patches"). Null when not available. |
| `truncated` | `boolean` | no | collector | new | True when the patch was cut at the cap. |

### 7.6 Escalation

#### Escalation

One request for the operator's attention (L207 to L227). A task can have several open at once, and an
escalation can belong to a repository without a task (review V3-02).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `EscalationID` | no | server | kept | Made by the server. |
| `scope` | `Scope` | no | server | new | `task` or `repo`. Never `fleet` in v1. |
| `taskId` | `TaskID` | yes | by source | changed | The task. Null for scope `repo`. |
| `repoId` | `RepoID` | no | by source | kept | The repository. |
| `origin` | `EscalationOrigin` | no | server | new | Who opened it. Decides the owner of the `by source` fields (section 5.2). |
| `kind` | `EscalationKind` | no | by source | kept | Decides the Inbox section. |
| `reason` | `EscalationReason` | no | by source | new | Decides the badge. Must pair with `kind` (section 9.1). |
| `urgency` | `Urgency` | no | server | kept | From section 9. Never taken from the opener. |
| `title` | `string` | no | by source | kept | One line. |
| `promptForHuman` | `string` | no | by source | kept | The ask, as plain text. At most 2000 code points; the "500 preferred" of L214 is guidance. |
| `options` | `EscalationOption[]` | no | by source | kept | 0 to 5 options. The built-in actions are in `allowedActions`. |
| `suggestedReply` | `string` | yes | by source | changed | Text that pre-fills the reply box. Null when none. Was optional. |
| `links` | `EscalationLink[]` | no | by source | new | 0 to 5 links. The cap is a **default** of this document. |
| `request` | `EscalationRequest` | yes | by source | new | The exact tool call of a permission ask. Null when the ask is not a tool call. Never null for origin `hook` and kind `permission`. |
| `blastRadius` | `BlastRadius` | no | server | kept | From section 9. |
| `toolCallPin` | `ToolCallPin` | yes | nested | new | The tool call a hook permission is pinned to (D-13). Null for every other escalation. |
| `expectedHeadSha` | `CommitSHA` | yes | server | kept | The commit the escalation is pinned to: the pull request head, or the local HEAD, of a merge review; HEAD for a permission whose call publishes HEAD. Null when no commit pin applies. Read by the daemon, never sent by the opener. |
| `gate` | `MergeGate` | yes | server | new | The merge gate, evaluated by the server on every change. Null unless `kind` is `merge_review`. |
| `gateDeadlineAt` | `Timestamp` | yes | server | new | When the escalation expires if nobody answers. Null when it has no deadline. The UI counts down from server time. |
| `waiterAttached` | `boolean` | yes | server | new | Whether a hook or a runner is waiting for the answer now: a hook exchange that the daemon holds open, or a runner's wait call. Runtime state: `false` after a daemon start until one attaches again (section 4.4). Null when the escalation has no waiter by design (origins `policy`, `collector`, `operator`). |
| `resolvable` | `boolean` | no | server | new | True when a resolution would take effect now. False once the status is not `open`. For a hook permission it is true while a waiter is attached or its grace period runs, so it does not change between two exchanges of the hook. It is false when no waiter has attached since the daemon started, or when the grace period has ended (M2-08). |
| `allowedActions` | `ResolutionAction[]` | no | server | new | The actions the resolution matrix allows now. Empty when `resolvable` is false. The UI offers nothing else. |
| `unresolvableReason` | `string` | yes | server | new | What the UI shows instead of the actions, for example "Answer in the terminal". Null when `resolvable` is true. |
| `resolutionChannel` | `ResolutionChannel` | no | server | new | How a resolution reaches the agent (review V1-09). `none` when there is no channel. |
| `status` | `EscalationStatus` | no | server | kept | `open`, then `resolved` or `expired`. The enum loses `overridden`. |
| `expiryOutcome` | `ExpiryOutcome` | yes | server | new | Why it expired. Null unless `status` is `expired`. |
| `createdAt` | `Timestamp` | no | server | kept | When it was opened. Waiting time is measured from here. |
| `resolvedAt` | `Timestamp` | yes | server | changed | When it was resolved. Null unless `status` is `resolved`. Was optional. |
| `expiredAt` | `Timestamp` | yes | server | new | When it expired. Null unless `status` is `expired`. The UI shows "Gate lapsed" with this time and the outcome. |
| `resolution` | `EscalationResolution` | yes | nested | changed | The resolution. Null unless `status` is `resolved`. Was optional. |

#### EscalationOption

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `string` | no | by source | kept | Chosen by the opener; unique within the escalation (section 3.2). |
| `label` | `string` | no | by source | kept | The text of the option. When `effect` is `none`, the UI shows it after the verb it derives from `action`, for example "Approve: Use SQLite instead" (M2-29). When the option has an effect, the UI shows the label alone, so that no option reads "Approve: Kill". |
| `action` | `OptionAction` | no | by source | kept | What the option does to the ask. It is the `action` of the resolution when the option is chosen, and the option is refused unless that action is in `allowedActions` (section 8.3). |
| `payload` | `string` | yes | by source | changed | Text sent to the agent when the option is chosen. Always shown before sending. Null when none. Was optional. |
| `style` | `OptionStyle` | yes | by source | changed | A hint. Null when none. Was optional. |
| `effect` | `OptionEffect` | no | server | new | The control effect of an option the server wrote (M2-19, M2-20). `none` for every option of an `ingest` origin. |
| `budgetCapMicroUsd` | `MicroUSD` | yes | server | new | The cap a `set_budget` option proposes. The UI shows the amount with the label. Null for every other effect. |

Only the server writes an option with an effect. The plan names these options and their effects, but not the
`action` each carries, and `action` is not nullable. The actions below are a **default** of this document
(section 13.2): `approve` takes the remedy the server proposes, and `reject` dismisses its finding.

| Effect | Option the server writes | Action | Carried out by |
|---|---|---|---|
| `none` | No option with a control effect. Every option of a runner or a hook has this value. | As the opener set it | - |
| `pause` | "Pause", on a loop item (M2-19) | `approve` | The hold of M2-15 |
| `kill` | "Kill", on a loop item and on a budget item (M2-19, M2-20) | `approve` | The kill hold of M2-15, after the confirmation of D-12 |
| `set_budget` | "Raise to", on a budget item, with the proposed cap in `budgetCapMicroUsd` (M2-20) | `approve` | The budget change of M2-21 |
| `not_a_loop` | "Not a loop", on a loop item (M2-19) | `reject` | M2-19 |

Choosing such an option resolves the escalation with the action of the option and carries out the effect in the
same step. The resolution matrix of the control-plane spec must therefore allow `approve` and `reject` on the
items the policy engine opens (section 16).

#### EscalationLink

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `label` | `string` | no | by source | new | Link text. |
| `url` | `string` | no | by source | new | `https` only. A GitHub pull request URL must belong to the repository's GitHub identity (M2-07). |

#### EscalationRequest

The exact ask of a permission escalation (review V2-20): the operator sees the tool and its whole input, not
only the agent's description. The input is carried as JSON text, not as a JSON value. That is a **default** of
this document: the contract has no untyped member (ADR-0004), and a client shows the input as text.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `toolName` | `string` | no | by source | new | The tool, as the harness names it, for example `Bash`. |
| `input` | `string` | no | by source | new | The tool input as JSON text, after redaction. A client shows it as text and may parse it for display. |
| `inputTruncated` | `boolean` | no | server | new | True when the stored copy was cut. The UI says so. The pin hash covers the full input. An input of less than 65536 bytes can be cut too, because escapes and markers make the copy longer: `tasks/security-baseline/spec.md` (heading "The tool input of a pinned call"). Always false for the input of a runner, which is never cut. |
| `cwd` | `string` | yes | by source | new | The working directory of the call. Display only. |

#### ToolCallPin

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `sessionId` | `SessionID` | no | server | new | The session the call belongs to. |
| `toolCallId` | `string` | no | by source | new | The harness's id of the tool call. For Claude Code it is `tool_use_id` of the PreToolUse payload (review V2-08). |
| `inputHash` | `string` | no | server | new | SHA-256 of the tool input the daemon received, as 64 lower-case hexadecimal characters. An approval lets pass only a call with this hash. |

#### MergeGate

The server is the only evaluator of the merge gate (review V2-20). The UI enables Approve from `eligible` and
holds no copy of the rule.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `eligible` | `boolean` | no | server | new | True when nothing blocks approval. |
| `blockers` | `GateBlocker[]` | no | server | new | What blocks approval. Empty when `eligible`. |
| `warnings` | `GateBlocker[]` | no | server | new | What the operator should see but does not block: missing CI with `requireCiForMerge` off, unpushed commits, and uncommitted changes in the worktree (M2-12, M2-30). A warning never makes `eligible` false. |
| `evaluatedAt` | `Timestamp` | no | server | new | When the gate was last evaluated. |

#### GateBlocker

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `kind` | `GateBlockerKind` | no | server | new | The kind of blocker or warning. `unpushed_commits` and `uncommitted_changes` occur only as warnings. A client decides its display by this value, never by `message`. |
| `checkName` | `string` | yes | server | new | The check concerned. Null for `head_moved`, `unpushed_commits` and `uncommitted_changes`, which concern no check. |
| `message` | `string` | no | server | new | One line the UI shows: next to the disabled action for a blocker, in the amber notice for a warning. |

#### EscalationResolution

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `action` | `ResolutionAction` | no | operator | kept | What the operator decided. When an option was chosen, the action of that option. `override` is an action on a merge review whose gate blocks. |
| `optionId` | `string` | yes | operator | new | The option chosen. Null for a built-in action. |
| `note` | `string` | yes | operator | changed | The operator's text. Present for `override` and for a built-in `reply`, and for a chosen `reply` option that has no payload (section 8.3). Null when none was given. Was optional. |
| `actor` | `Actor` | no | server | changed | Who resolved it, from the authenticated principal. Was a free string from the client. |
| `reviewedHeadSha` | `CommitSHA` | yes | operator | new | The commit the operator reviewed and sent. Null for an escalation without a commit pin. |
| `deliveredAt` | `Timestamp` | yes | server | new | When the waiting hook or runner received the resolution. Null when not delivered, or when the channel is `server` or `none`. |

### 7.7 Timeline

#### TimelineEvent

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `EventID` | no | server | kept | Made by the server. |
| `scope` | `Scope` | no | server | new | `task`, `repo` or `fleet`. A hold of scope `repo` or `fleet` records one event of scope `task` for each covered task that is not finished, and so does its release (M2-14). It records no event of its own scope. No V1 task records an event of scope `fleet`; the value is kept for a later one. |
| `repoId` | `RepoID` | yes | server | changed | Null for scope `fleet`. |
| `taskId` | `TaskID` | yes | server | changed | Null for scope `repo` and `fleet`. |
| `type` | `TimelineEventType` | no | server | kept | The enum gains `escalation_expired`. |
| `summary` | `string` | no | server | kept | One line written by the server, after redaction. |
| `escalationId` | `EscalationID` | yes | server | new | The escalation the event is about. Null for other events. Replaces the untyped `metadata`. |
| `createdAt` | `Timestamp` | no | server | kept | When the event was recorded. The timeline is ordered by this value, then by id. |

## 8. Request and response types

A request type has members only for fields its sender owns (section 4.1). `routes.md` binds each type to a
route, a decoder and a body limit. In the tables below the Owner column of a request type names its sender,
and "Spec 3" is `new` unless the member continues a member of `SwarmControlAction` (L261 to L271).

**Default.** The plan names the answer of some requests only. This table states the body each request of this
section gets on success. `routes.md` owns the status codes and every error answer. "No body" means that a
successful answer carries no JSON value at all; the rule of section 3.1 concerns a body that exists.

| Request | Answer on success |
|---|---|
| `TaskUpsertRequest` | `TaskUpsertResponse` |
| `HeartbeatRequest` | No body |
| `CheckReportRequest` | No body |
| `EscalationOpenRequest` | `Escalation` |
| The wait call, which has no request body | `EscalationWaitResponse` |
| The control poll, which has no request body | `ControlPollResponse` |
| `CommandAckRequest` | No body |
| `HookExchangeRequest` | `HookExchangeResponse` |
| `ResolveEscalationRequest` | `Escalation` |
| `HoldRequest`, `HoldReleaseRequest` | `FreezeState` for a hold on a repository or on the fleet; `TaskCard` for a hold on a task |
| `RepoRegisterRequest`, `RepoPolicyRequest` | `Repo` |
| `TaskBudgetRequest` | `TaskCard` |
| `OperatorActionRequest` | `Escalation` when it opens a merge review (M2-13); `TaskCard` when it marks a task done (M2-71) |
| `SimClockRequest`, `SimTriggerRequest` | No body |

### 8.1 Runner ingest

Sent by a runner with the ingest credential of its task. Decoding tolerates unknown members (section 3.8),
except the guarded members of the two card requests (section 4.1). Spec 3 gave these calls the card itself as
body (L337); v1 gives each its own type. **Default.** v1 has no request for tool-failure summaries, which the
review lists under V2-01: no plan task builds one (section 13).

#### TaskUpsertRequest

Creates a task for a worktree, or attaches to the card the watcher already made for it, and updates what a
runner owns.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `taskId` | `TaskID` | yes | ingest | new | The id an earlier upsert returned. Null on the first call. |
| `clientKey` | `string` | no | ingest | new | The runner's key for this task (section 3.2). The same key always resolves to the same task, so a retry creates nothing twice. |
| `worktreePath` | `string` | yes | ingest | new | The runner's working directory. Required when `taskId` is null. It is a lookup key among the enumerated worktrees of registered repositories, never a place to run git (section 3.9). A path in no registered repository is refused with the code that tells the caller to register it. |
| `harness` | `string` | no | ingest | new | The runner's harness name (section 3.2). A reserved value is refused: `claude-code`, `simulator` or `unmanaged`. The refusal of the first two is a **default** of this document: the plan names no rule, and the resolution matrix reads the harness (M2-08). |
| `harnessSessionId` | `string` | yes | ingest | new | The runner's session id. Null means that the client key names the session: one session per client key. A runner that starts counting its spend again from 0 sends a new value here first (see `HeartbeatRequest`). |
| `agentId` | `string` | yes | ingest | new | Null leaves the value that the same client key declared before. It never takes over what another runner declared: the card shows the identity of one session (`lifecycle.md` SE-5). |
| `agentRole` | `string` | yes | ingest | new | Null leaves the value that the same client key declared before. It never takes over what another runner declared: the card shows the identity of one session (`lifecycle.md` SE-5). |
| `title` | `string` | yes | ingest | new | Null leaves the stored value or the default. |
| `stage` | `ReportedStage` | yes | ingest | new | A report to the lifecycle reducer, not an assignment. Null reports nothing. `lifecycle.md` says what each report does in each stage. |
| `enforcementMode` | `EnforcementMode` | yes | ingest | new | What the runner declares it supports. Only null and `advisory_only` are accepted. `webhook` and `process_signal` are reserved, and `enforced_hook` is never self-declared: each is a validation error (M2-06; review V1-11). |

Guarded members of `TaskUpsertRequest` (28; each is a validation error that names it): `id`, `repoId`,
`source`, `branch`, `headSha`, `agent`, `sessions`, `turnState`, `control`, `healthState`, `healthFlags`,
`enforcement`, `capabilities`, `lastActionAt`, `lastHeartbeatAt`, `startedAt`, `completedAt`, `checks`,
`diffStat`, `blastRadius`, `openEscalationIds`, `pullRequest`, `cost`, `budgetCapMicroUsd`,
`effectiveCapMicroUsd`, `claimedPaths`, `conflictingTaskIds`, `inTaskList`.

The list is every member of `TaskCard` that `ingest` does not own and that this type lacks. `currentStep` and
`lastAction` are `ingest` fields of the heartbeat; in an upsert they are unknown members, counted and without
effect.

#### TaskUpsertResponse

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `taskId` | `TaskID` | no | server | new | The task. |
| `created` | `boolean` | no | server | new | True when this call created the card. |
| `ingestCredential` | `string` | yes | server | new | The task's ingest credential, when this call issued one. Null otherwise. A secret (section 3.2); issuance is defined by the control-plane spec (M2-05). |

#### HeartbeatRequest

Liveness, progress and spend. The counters are cumulative per session: what the session of this heartbeat has
used since that session started (section 3.4). The daemon refuses a decrease only within one session, and the
card shows the sum over its sessions (section 7.3). Several sessions attach to one card over time (D-06), so
a second runner on the same worktree, with its own client key, counts from 0 and is accepted.

A runner that starts counting again from 0 under the same client key, for example after a restart, names a new
session first: it sends an upsert with a new `harnessSessionId`. Otherwise it keeps its totals. A heartbeat
that reports less than the same session reported before is refused as a whole.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `harnessSessionId` | `string` | yes | ingest | new | The session the heartbeat is for, as an upsert named it. Null means the session that the latest upsert of the same client key named. The credential tells the daemon which client key that is: the plan issues one per task and client key (M2-06). |
| `currentStep` | `string` | yes | ingest | new | Null leaves the stored value. |
| `lastAction` | `string` | yes | ingest | new | Null leaves the stored value. |
| `tokens` | `TokenCounts` | yes | ingest | new | Token counts of the session, cumulative since it started. Null reports none. A class lower than the newest value of the same session is a validation error; equal values are accepted. |
| `costMicroUsd` | `MicroUSD` | yes | ingest | new | Cost of the session, cumulative since it started. Null reports none. Lower than the newest value of the same session is a validation error. Stored as a spend event with provenance `runner_reported`. |

Guarded members of `HeartbeatRequest` (30; each is a validation error that names it): `id`, `repoId`,
`source`, `branch`, `worktreePath`, `headSha`, `agent`, `sessions`, `stage`, `turnState`, `control`,
`healthState`, `healthFlags`, `enforcement`, `capabilities`, `lastActionAt`, `lastHeartbeatAt`, `startedAt`,
`completedAt`, `checks`, `diffStat`, `blastRadius`, `openEscalationIds`, `pullRequest`, `cost`,
`budgetCapMicroUsd`, `effectiveCapMicroUsd`, `claimedPaths`, `conflictingTaskIds`, `inTaskList`.

The rule is the same as for the upsert. `headSha` is in the list: the heartbeat of Spec 3 carried it (L338),
and in v1 only the daemon reads HEAD (section 5.2, rule 3). Review V3-16 would still let a runner report it
for display; leaving it out is a **default** of this document (section 13).

#### CheckReportRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `checks` | `CheckReport[]` | no | ingest | new | 1 to 50 reports; the cap is a **default** of this document. Each replaces the task's proof of source `runner` with the same name. |

#### CheckReport

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `name` | `string` | no | ingest | new | The check name. |
| `category` | `CheckCategory` | no | ingest | new | The category. |
| `status` | `CheckStatus` | no | ingest | new | `pass`, `fail`, `running` or `skipped`. `missing` and `unknown` are a validation error: only the daemon states them. |
| `commitSha` | `CommitSHA` | no | ingest | new | The commit the check ran on. |
| `url` | `string` | yes | ingest | new | `https` only. |
| `summary` | `string` | no | ingest | new | One line. May be empty. |

#### EscalationOpenRequest

Opens an escalation, or returns the one that exists for the same key, whatever its status is now (`routes.md`
section 3.4). The server sets urgency, risk level and blast radius (section 9); the request has no member for
them.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `clientKey` | `string` | yes | ingest | new | Idempotency key of the open (section 3.2). Required unless both `harnessSessionId` and `toolCallId` are given; the pair is then the key. |
| `harnessSessionId` | `string` | yes | ingest | new | The session that asks. Required when `toolCallId` is given, also beside a `clientKey`: a tool call is known only within its session. Missing is then a validation error that names `harnessSessionId`. This rule is a **default** of this document (section 13.2). For a runner the session is looked up under the client key of its credential, which is another key than `clientKey` of this request. A session that no upsert of that client key named is refused with the same error (`lifecycle.md`, rule SE-8). |
| `toolCallId` | `string` | yes | ingest | new | The tool call the ask is about. It needs a `harnessSessionId`. |
| `taskId` | `TaskID` | yes | ingest | new | The task. Null opens an escalation of scope `repo`. |
| `repoId` | `RepoID` | yes | ingest | new | Required when `taskId` is null. Otherwise null or the task's repository. |
| `kind` | `EscalationKind` | no | ingest | new | `merge_review` is refused: the daemon opens merge reviews (D-13). |
| `reason` | `EscalationReason` | no | ingest | new | Must pair with `kind` (section 9.1). A reason that only the daemon opens is refused (section 9.2). |
| `title` | `string` | no | ingest | new | One line. |
| `promptForHuman` | `string` | no | ingest | new | The ask. |
| `options` | `EscalationOptionInput[]` | no | ingest | new | 0 to 5 options; a sixth is a validation error. |
| `suggestedReply` | `string` | yes | ingest | new | Text for the reply box. |
| `links` | `EscalationLink[]` | no | ingest | new | 0 to 5 links. |
| `request` | `EscalationRequestInput` | yes | ingest | new | The exact tool call, for a permission ask. |

The response is the `Escalation`.

#### EscalationOptionInput

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `id` | `string` | no | ingest | new | As `EscalationOption.id`. |
| `label` | `string` | no | ingest | new | As `EscalationOption.label`. |
| `action` | `OptionAction` | no | ingest | new | As `EscalationOption.action`. |
| `payload` | `string` | yes | ingest | new | As `EscalationOption.payload`. |
| `style` | `OptionStyle` | yes | ingest | new | As `EscalationOption.style`. |

#### EscalationRequestInput

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `toolName` | `string` | no | ingest | new | As `EscalationRequest.toolName`. |
| `input` | `string` | no | ingest | new | The tool input as JSON text. It must parse as JSON. Over 65536 bytes is a validation error for a runner. An accepted input is never cut, also where redaction makes the stored copy longer. |
| `cwd` | `string` | yes | ingest | new | As `EscalationRequest.cwd`. |

#### EscalationWaitResponse

The answer of the wait call (M2-09). The caller loops while `state` is `pending`. A runner makes this call.
The Claude Code hook does not: it repeats its exchange (section 8.2).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `state` | `WaitState` | no | server | new | `resolved`, `pending` (the server window ended), `paused` (a hold applies) or `expired`. |
| `action` | `ResolutionAction` | yes | server | new | The resolution. Null unless `state` is `resolved`. |
| `optionId` | `string` | yes | server | new | The option chosen. Null when none or not resolved. |
| `payload` | `string` | yes | server | new | The payload of the chosen option. Null when none. |
| `note` | `string` | yes | server | new | The operator's note or reply text. Null when none. |
| `actor` | `Actor` | yes | server | new | Who resolved it. Null unless `state` is `resolved`. |
| `expiryOutcome` | `ExpiryOutcome` | yes | server | new | Null unless `state` is `expired`. |

#### ControlPollResponse

The answer of the control poll (M2-16). The poll has no side effect.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `taskId` | `TaskID` | no | server | new | The task polled. |
| `desired` | `ControlState` | no | server | new | As `Control.desired`. |
| `holds` | `Hold[]` | no | nested | new | The holds in force over the task, as `Control.holds`. |
| `freeze` | `FreezeState` | no | nested | new | The repository and fleet holds. |
| `commands` | `ControlCommand[]` | no | server | new | Commands of the task after the cursor that are neither acknowledged nor expired, by sequence. |
| `cursor` | `string` | no | server | new | Opaque. The caller passes it to the next poll. |
| `serverTime` | `Timestamp` | no | server | new | The daemon's clock. |

#### CommandAckRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `observed` | `ControlState` | no | ingest | new | The state the runner is in after it honoured the command. It must fit the command: `paused` for `pause`, `running` for `resume`, `stopped` for `kill`. It becomes `Control.observed`. |

### 8.2 Claude Code hook exchange

The hook process sends each payload to the daemon and prints what the daemon answers (D-10). The transport,
the events, the output texts and the exit status are in `tasks/claude-hook/spec.md` (M2-39). The event is not a
member of the body: it is the last segment of the route (M2-45; `routes.md`).

#### HookExchangeRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `hookVersion` | `string` | no | ingest | new | Version of the `signalbox` binary that runs the hook. |
| `failMode` | `FailMode` | no | ingest | new | The fail mode the hook was started with, as the hook reports it (M2-51). |
| `payload` | `string` | no | ingest | new | The bytes Claude Code wrote to the hook's standard input, unchanged, as text. The daemon parses them tolerantly (section 3.8). |

#### HookExchangeResponse

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `outcome` | `HookOutcome` | no | server | new | `output`: the hook prints `stdout`. `empty`: it prints nothing. `pending`: a gate is open and has no answer yet; the hook sends the same exchange again, until it gets another outcome or reaches its own deadline (M2-44). |
| `stdout` | `string` | yes | server | new | The exact text to print: one JSON object. Null unless `outcome` is `output`. The daemon is the one place that maps a resolution or an expiry to this text; the hook spec (M2-39) defines it. |
| `escalationId` | `EscalationID` | yes | server | new | The escalation that the gate opened, for the log of the hook. The hook calls nothing with it. Null unless `outcome` is `pending`. |

The first exchange of a gated call is answered `pending` at once. The daemon holds a repeated exchange open
until an answer exists or its own window ends, and then answers `output` or `pending` again (M2-48). While it
holds one open, the escalation has a waiter (`Escalation.waiterAttached`). The gap between two exchanges does
not make the escalation unresolvable: its grace period covers it (section 7.6). The deadline of the hook, the
pause between two exchanges and what the hook prints when its deadline passes are in the hook spec (M2-39).

### 8.3 Operator requests

Sent by the UI with the operator session, or by the CLI over the local socket. Decoding is strict (section
3.8). Every type carries an `idempotencyKey`: the same key with the same body replays the stored answer; the
same key with another body is refused (M2-10). A refusal is stored and replayed like any other answer;
`routes.md` section 2.4 names the answers that are not stored. Until M2-10 lands, the key is validated for its
form and otherwise unused; the one operator request that exists before then, repository registration, is
idempotent by the git common directory (M1-17). The server sets actor and time (review V2-18).

#### ResolveEscalationRequest

One of the two shapes that replace `SwarmControlAction` (review V2-04). The escalation id is in the route.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | kept | Section 3.2. |
| `optionId` | `string` | yes | operator | new | The option chosen. Exactly one of `optionId` and `action` is not null. The resolution then has the `action` of that option. |
| `action` | `ResolutionAction` | yes | operator | changed | A built-in action. It must be in the escalation's `allowedActions`. |
| `note` | `string` | yes | operator | changed | The operator's text. When it is required is in the table below. |
| `reviewedHeadSha` | `CommitSHA` | yes | operator | changed | The commit the operator reviewed (D-13). Required when the escalation has an `expectedHeadSha` and the request approves or overrides, whether through `action` or through an option whose action is `approve`; missing is then a validation error. The server compares it with `expectedHeadSha` and with HEAD as it reads it at that moment. All three must be equal; otherwise it answers with the head-mismatch code, which carries the expected and the actual commit. With `reject` or `reply` on a pinned escalation the member may be sent; it is then recorded and not compared. It must be null for an escalation without an `expectedHeadSha`. Was `expectedHeadSha`. |
| `budgetCapMicroUsd` | `MicroUSD` | yes | operator | new | Only with an option whose effect is `set_budget`: the cap to set. Null takes the option's proposed cap. |

One rule holds for a built-in action and for an option: the action that the resolution gets must be in the
escalation's `allowedActions`, or the request is refused and nothing changes (M2-11).

| The request has | Action of the resolution | `note` | Refused when |
|---|---|---|---|
| `action`, and a null `optionId` | That action | Required and not blank for `override` and `reply`. Optional otherwise. | The action is not in `allowedActions`. |
| `optionId`, and a null `action` | The `action` of the option | Required and not blank only when the action of the option is `reply` and its `payload` is null: the reply then has no other text. Optional otherwise. | The escalation has no such option, or the action of the option is not in `allowedActions`. |
| Both, or neither | None | Not read | Always: a validation error. |

A note that comes with an option is stored, and the agent receives it beside the payload of the option
(`EscalationWaitResponse`). An option of the server with an effect follows the same rule (section 7.6).

The response is the `Escalation`.

#### HoldRequest

Applies a hold: the other shape that replaces `SwarmControlAction`.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | kept | Section 3.2. |
| `intent` | `ControlIntent` | no | operator | changed | `pause` or `kill`. `resume` is a validation error here. `kill` is accepted for scope `task` only; Spec 3 allows it for every scope (D-12; section 11, amendment A-18). |
| `scope` | `Scope` | no | operator | changed | `task`, `repo` or `fleet`. The Spec 3 value `agent` is a validation error. |
| `taskId` | `TaskID` | yes | operator | changed | Required for scope `task`; null otherwise. Was `targetId`. |
| `repoId` | `RepoID` | yes | operator | changed | Required for scope `repo`; null otherwise. Was `targetId`. |
| `note` | `string` | yes | operator | changed | The reason text. Required and not blank for scope `repo` and `fleet`. |
| `seenSequence` | `integer` | no | operator | new | The `sequence` the operator's view showed: `Control.sequence` of the task for scope `task`, `FreezeState.sequence` otherwise. It must equal the current value. Any other value is refused with a conflict and nothing changes, so a stale view cannot act the wrong way (M2-15). |

The response is the `FreezeState` for scope `repo` and `fleet`, and the `TaskCard` for scope `task`.

#### HoldReleaseRequest

Releases one hold. The hold id is in the route.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | kept | Section 3.2. |
| `intent` | `ControlIntent` | no | operator | changed | Must be `resume`. |
| `note` | `string` | yes | operator | changed | Optional text for the audit row. |
| `seenSequence` | `integer` | no | operator | new | As in `HoldRequest`, for the scope of the hold: `Control.sequence` of its task for a task hold, `FreezeState.sequence` for a repo or fleet hold. |

The response is as for `HoldRequest`, by the scope of the hold released.

#### RepoRegisterRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | new | Section 3.2. |
| `path` | `string` | no | operator | new | A path inside the repository to register. The daemon resolves the git common directory itself (M1-17). |
| `displayName` | `string` | yes | operator | new | Null takes the default. |

The response is the `Repo`.

#### RepoPolicyRequest

Replaces the editable policy values of one repository. **Default.** The request is a replace-all request: it
carries the complete set, because null is a legal value of the budget and so cannot also mean "unchanged". A
client sends back the values it does not change, as it read them (M2-35), for example `overlapIgnoreGlobs`,
which the form of M2-35 does not show. The server compares each member with the stored value; a member that
differs gets source `operator`, a new `changedAt` and an audit row with old and new value (M2-21).
`dailyBudget` and `requiredChecks` have no member: no V1 task edits them (section 13).

In a replace-all request every member must be present. This is the exception to sections 3.6 and 3.7, where an
absent member reads as null and an absent list as `[]`: here that reading would remove a cap, or clear the
protected paths, for a client that only forgot the member. An absent member is a validation error that names
it, and so is a null list. Only an explicit `null` removes the cap. For the same reason a new member of a
replace-all request is a breaking change and not an additive one (section 3.8): an older client does not send
it. A later task that makes another value editable, such as the daily budget, either makes that breaking
change or gives the value a request of its own.

The request carries no precondition. When two editors save, the two saves apply in the order they arrive, each
as a whole, and the later one decides every member in which they differ. Each change has its audit row with
the old and the new value, so nothing is lost without a trace. A member that carries what the form was loaded
with, so that a stale form gets a conflict answer, can be added before the freeze if the owner wants one
(section 13.2).

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | new | Section 3.2. |
| `taskBudgetMicroUsd` | `MicroUSD` | yes | operator | new | The task budget of the repository. An explicit `null` removes the cap; an absent member is a validation error. |
| `protectedGlobs` | `string[]` | no | operator | new | Each pattern must compile (section 3.9). `[]` clears the list; an absent or null member is a validation error. |
| `requireCiForMerge` | `boolean` | no | operator | new | The setting. |
| `loopThreshold` | `integer` | no | operator | new | 2 to 100. |
| `overlapIgnoreGlobs` | `string[]` | no | operator | new | Each pattern must compile. `[]` clears the list; an absent or null member is a validation error. |

The response is the `Repo`.

#### TaskBudgetRequest

The other replace-all request: its one value must be present, by the rule of `RepoPolicyRequest`.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | new | Section 3.2. |
| `budgetCapMicroUsd` | `MicroUSD` | yes | operator | new | The cap of the task. An explicit `null` removes the cap, so that the repository's task budget applies; an absent member is a validation error. A cap above the current cost releases the task's budget hold (D-15). |

The response is the `TaskCard`.

#### OperatorActionRequest

The body of an operator action that has no other parameter: opening a merge review for a task of a repository
without GitHub (M2-13), and marking a task done (D-07; M2-71). The first is answered with the `Escalation` it
opened, the second with the `TaskCard`.

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `idempotencyKey` | `string` | no | operator | new | Section 3.2. |
| `note` | `string` | yes | operator | new | Optional text for the audit row. |

### 8.4 Simulate-only requests

Accepted only in simulate mode (`routes.md`; ADR-0015, M0-34). The routes exist only then (M1-31). For
ownership these two types count as operator requests, and they are decoded strictly; `routes.md` sets their
access class. The third simulate-only route, reset to the seed state, has no body.

#### SimClockRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `advanceMs` | `integer` | no | operator | new | Milliseconds to move the clock of the simulation forward. 1 to 86400000, which is one day; the range is a **default** of this document. |

#### SimTriggerRequest

| Field | Type | Null | Owner | Spec 3 | Meaning |
|---|---|---|---|---|---|
| `trigger` | `SimTrigger` | no | operator | new | The event to cause. |
| `taskId` | `TaskID` | yes | operator | new | The task to cause it on. Null lets the simulator choose. |

## 9. Derivation of kind, reason, urgency and risk

Spec 3 does not say who sets `urgency` and `riskLevel` (review V3-02). In v1 the server sets both, for every
origin. The opener supplies `kind` and `reason` only.

### 9.1 Kind and reason pairs

| Kind | Inbox section | Allowed reasons | Badge of L400 |
|---|---|---|---|
| `permission` | Decisions | `tool_permission` | Permission |
| `decision` | Decisions | `question`, `awaiting_input` | Design Call (for `question`) |
| `merge_review` | Decisions | `merge_gate` | Merge Gate |
| `blocked` | Blocked | `ci_failed`, `stuck_loop`, `budget_cap`, `merge_conflict`, `missing_context` | CI Failed, Stuck Loop, Budget Cap (for the first three) |

A pair outside this table is a validation error. The Inbox section follows `kind` alone; the badge follows
`reason` alone. L400 names six badges; the labels of `awaiting_input`, `merge_conflict` and `missing_context`
are set in the status table of M1-32.

### 9.2 Trigger table

**Default.** The plan fixes that the server derives these values and where the triggers are built. The urgency
and risk values in this table are set by this document; neither the product spec nor the review gives them.
Changing a value changes this table and the unit tests of the task named, not a wire shape.

| Trigger | Origin | Kind | Reason | Urgency | Risk level | Risk basis | Built by |
|---|---|---|---|---|---|---|---|
| The risk policy holds a tool call | `hook` | `permission` | `tool_permission` | `critical` if the risk level is `critical`, else `high` | The level of the matched policy row | The label of the row: `enforced`, `heuristic` or `observed` | M2-47, M2-48 |
| A runner asks for permission | `runner` | `permission` | `tool_permission` | `high` | `high`: the daemon did not evaluate the call | `reason` | M2-07 |
| A runner asks a question | `runner` | `decision` | `question` | `normal` | `low` | `reason` | M2-07 |
| A session is idle for about 60 s after a turn | `policy` | `decision` | `awaiting_input` | `normal` | `low` | `reason` | M2-18 |
| A runner reports that CI failed | `runner` | `blocked` | `ci_failed` | `normal` | `low` | `reason` | M2-07 |
| A runner reports a merge conflict | `runner` | `blocked` | `merge_conflict` | `normal` | `low` | `reason` | M2-07 |
| A runner reports missing context | `runner` | `blocked` | `missing_context` | `normal` | `low` | `reason` | M2-07 |
| Loop detection flags a task | `policy` | `blocked` | `stuck_loop` | `high` | `medium` | `reason` | M2-19 |
| A runner reports that it is stuck | `runner` | `blocked` | `stuck_loop` | `high` | `medium` | `reason` | M2-07 |
| Cost reaches the effective cap | `policy` | `blocked` | `budget_cap` | `high` | `medium` | `reason` | M2-20 |
| A pull request is open, not a draft and pushed | `collector` | `merge_review` | `merge_gate` | `normal` | Null: not assessed (section 9.3) | Null | M2-13 |
| The operator opens a merge review for a repository without GitHub | `operator` | `merge_review` | `merge_gate` | `normal` | Null: not assessed (section 9.3) | Null | M2-13 |

A runner that sends `budget_cap` or `awaiting_input`, or any reason with kind `merge_review`, is refused: only
the daemon opens those, and the table has no row that gives a runner's item of such a reason an urgency or a
risk level. `awaiting_input` is the item of the policy engine for an idle session (M2-18); a runner that needs
an answer sends `question`. The simulator may open any row and sets origin `simulator`; it may also set
urgency `critical` directly for the trigger `critical_escalation`.

### 9.3 Blast radius of a card

**Default.** A card has no risk level in V1. V1 rates the risk of a tool call only (M2-47), and a level
guessed from file names would read as a guarantee. The rule is that of the collectors spec (M0-15). It
replaced the first rule of this document, which gave `high` when a protected path was touched or the diff was
truncated, and `low` otherwise. M1-21 defines `sensitivePathsTouched`.

| Member | Rule for `TaskCard.blastRadius` |
|---|---|
| The whole object | Null while `diffStat.basis` is `unknown`. |
| `sensitivePathsTouched` | The paths of `diffStat.files`, old paths of renames included, that match a pattern of `policy.protectedGlobs` (M1-21). |
| `riskLevel`, `basis` | Null. The UI shows "not assessed" (M1-39). |
| `unassessedReason` | One sentence, the same for every card in V1. The collectors spec (M0-15) has its words. |
| `summary` | Written by the server from the counts, for example "Changes 4 files; touches 1 protected path". |
| `externalSideEffects` | Empty. |

### 9.4 Blast radius of an escalation

**Default.** `Escalation.blastRadius` is never null, so every trigger row needs a rule. The plan defines the
content for a gated tool call (M2-47, M2-48) and for nothing else; the other rows are set by this document.

| Trigger rows of section 9.2 | `riskLevel` and `basis` | `summary` | `sensitivePathsTouched` | `externalSideEffects` |
|---|---|---|---|---|
| The risk policy holds a tool call | The level and the label the risk evaluator returns (M2-47) | As the evaluator returns it | As the evaluator returns them | The side-effect tags the evaluator returns, such as `git_push` |
| A merge review, from the collector or the operator | Null, with the `unassessedReason` of a card (section 9.3). The other members follow the card rule on the pinned commit | As in section 9.3 | As in section 9.3 | Empty |
| Every other row | The level of section 9.2, basis `reason` | One sentence the server writes from the reason, for example "Runner asked for permission; the daemon did not inspect the call" | Empty | Empty |

For the rows with basis `reason` the escalation says nothing about the diff. The UI shows the blast radius of
the task card beside it when the escalation has a task.

## 10. Coverage of product spec section 3

### 10.1 Every field

One row per field of the ten interfaces of Spec 3 (L143 to L290), nested members included. `kept`, `changed`
and `new` are defined in section 1. `dropped` means no v1 field carries the value.

| Spec 3 field | Status | v1 field | Reason |
|---|---|---|---|
| `RepoConfig.repoId` | changed | `Repo.id` | Opaque server-made id. The `org/repo` example of L144 collides for two clones, breaks URL paths and cannot name a repository without GitHub (review V2-13). |
| `RepoConfig.displayName` | kept | `Repo.displayName` | Unchanged. |
| `RepoConfig.localPath` | kept | `Repo.localPath` | Unchanged in shape. Now the canonical path the daemon resolved; display only. |
| `RepoConfig.defaultBranch` | kept | `Repo.defaultBranch` | Unchanged. |
| `RepoConfig.protectedGlobs` | changed | `RepoPolicy.protectedGlobs` | Moved into `policy` and wrapped with its source and last change (M1-43, M2-35). |
| `RepoConfig.dailyBudgetUsd` | changed | `RepoPolicy.dailyBudget` | Integer micro-USD instead of a float (review V2-14); wrapped with its source; stored but not enforced in V1 (M3-10). |
| `RepoConfig.taskBudgetUsd` | changed | `RepoPolicy.taskBudget` | Integer micro-USD instead of a float; wrapped with its source. |
| `RepoConfig.requireCiForMerge` | changed | `RepoPolicy.requireCiForMerge` | Moved into `policy` and wrapped with its source. |
| `RepoConfig.mergeQueueAudit` | changed | `Repo.audit` | Renamed: most of its values are not about the merge queue. |
| `RepoConfig.mergeQueueAudit.hasBranchProtection` | changed | `RepoAudit.hasBranchProtection` | An `AuditValue` with source, time and reason, so a 404 or a missing permission reads as unknown, not as false (review V3-09). |
| `RepoConfig.mergeQueueAudit.hasMergeQueue` | changed | `RepoAudit.hasMergeQueue` | As above. |
| `RepoConfig.mergeQueueAudit.ciConfigured` | changed | `RepoAudit.ciConfigured` | As above. |
| `RepoConfig.mergeQueueAudit.ungatedBotsDetected` | changed | `RepoAudit.ungatedBotsDetected`, `RepoAudit.ungatedBots` | A bare list cannot say "unknown": an unreadable repository would look clean. Split into an `AuditValue` and the list. Meaning changed to observed merge history (review V3-09, option A). |
| `RepoConfig.mergeQueueAudit.personalLoginMergesDetected` | changed | `RepoAudit.personalLoginMergesDetected` | A bare boolean cannot say "unknown". Now an `AuditValue`. |
| `RepoConfig.mergeQueueAudit.lastAuditedAt` | changed | `AuditValue.checkedAt` | One time per value: the values come from different sources at different times. |
| `AgentIdentity.agentId` | changed | `AgentIdentity.agentId` | Nullable: a Claude Code session declares no agent id (review V2-10). |
| `AgentIdentity.agentRole` | changed | `AgentIdentity.agentRole` | Nullable, for the same reason. |
| `AgentIdentity.harness` | changed | `TaskCard.harness` | Moved to the card, so a card with a null agent still names `unmanaged` (review V3-01). |
| `AgentIdentity.gitAuthorName` | changed | `AgentIdentity.gitAuthorName` | Nullable: read by the daemon and unknown until it is. |
| `AgentIdentity.gitAuthorEmail` | changed | `AgentIdentity.gitAuthorEmail` | Nullable, for the same reason. |
| `AgentIdentity.githubActor` | kept | `AgentIdentity.githubActor` | Unchanged in shape. Set by the collector, and narrowed to the author of the pull request: L168 says "PR/commit actor" (amendment A-12). |
| `AgentIdentity.isPersonalAccount` | changed | `AgentIdentity.isPersonalAccount` | Nullable: unknown without a login to compare, and a false would read as "checked and fine" (review V3-20). It follows the pull request author and the merging login (M1-26). |
| `AgentIdentity.tokenScopeSummary` | kept | `AgentIdentity.tokenScopeSummary` | Kept for a later version. Always null in V1: nothing reads token scopes. |
| `DiffStat.filesChanged` | changed | `DiffStat.filesChanged` | Nullable: unknown when no base exists (M1-19). |
| `DiffStat.insertions` | changed | `DiffStat.insertions` | Nullable, for the same reason. |
| `DiffStat.deletions` | changed | `DiffStat.deletions` | Nullable, for the same reason. |
| `DiffStat.changedFiles` | changed | `DiffStat.files` | Entries with status, counts and a binary flag instead of bare paths (review V3-30). |
| `BlastRadius.riskLevel` | changed | `BlastRadius.riskLevel` | Nullable: a card and a merge review have no level in V1, and a guessed one would read as a finding (section 9.3). Set by the server only (review V3-02). |
| `BlastRadius.summary` | kept | `BlastRadius.summary` | Unchanged in shape. Written by the server. |
| `BlastRadius.sensitivePathsTouched` | kept | `BlastRadius.sensitivePathsTouched` | Unchanged. |
| `BlastRadius.externalSideEffects` | kept | `BlastRadius.externalSideEffects` | Unchanged. Values come from the risk policy table. |
| `CheckProof.id` | kept | `CheckProof.id` | Unchanged in shape. A prefixed id. |
| `CheckProof.name` | kept | `CheckProof.name` | Unchanged. |
| `CheckProof.category` | kept | `CheckProof.category` | Unchanged. |
| `CheckProof.status` | kept | `CheckProof.status` | Unchanged in shape. The enum gains `unknown` (section 10.2). |
| `CheckProof.required` | kept | `CheckProof.required` | Unchanged in shape. Now derived by the server (review V3-15). |
| `CheckProof.commitSha` | kept | `CheckProof.commitSha` | Unchanged. A full 40-character name. |
| `CheckProof.url` | changed | `CheckProof.url` | Nullable instead of optional (section 3.6). |
| `CheckProof.summary` | kept | `CheckProof.summary` | Unchanged. |
| `CheckProof.updatedAt` | kept | `CheckProof.updatedAt` | Unchanged in shape. Server time in the format of section 3.3. |
| `EscalationOption.id` | kept | `EscalationOption.id` | Unchanged. Now sent back in the resolve request. |
| `EscalationOption.label` | kept | `EscalationOption.label` | Unchanged. At most 60 code points. |
| `EscalationOption.action` | kept | `EscalationOption.action` | Unchanged. |
| `EscalationOption.payload` | changed | `EscalationOption.payload` | Nullable instead of optional. |
| `EscalationOption.style` | changed | `EscalationOption.style` | Nullable instead of optional. A hint only (review V2-20). |
| `Escalation.id` | kept | `Escalation.id` | Unchanged in shape. A prefixed id. |
| `Escalation.taskId` | changed | `Escalation.taskId` | Nullable: an escalation can belong to a repository without a task (review V3-02). |
| `Escalation.repoId` | kept | `Escalation.repoId` | Unchanged in shape. |
| `Escalation.kind` | kept | `Escalation.kind` | Unchanged. |
| `Escalation.urgency` | kept | `Escalation.urgency` | Unchanged in shape. Now set by the server. |
| `Escalation.title` | kept | `Escalation.title` | Unchanged. |
| `Escalation.promptForHuman` | kept | `Escalation.promptForHuman` | Unchanged in shape. A hard limit replaces "preferred". |
| `Escalation.options` | kept | `Escalation.options` | Unchanged in shape. At most five. |
| `Escalation.suggestedReply` | changed | `Escalation.suggestedReply` | Nullable instead of optional. |
| `Escalation.blastRadius` | kept | `Escalation.blastRadius` | Unchanged in shape. Now set by the server. |
| `Escalation.expectedHeadSha` | kept | `Escalation.expectedHeadSha` | Unchanged in shape. Now read by the daemon, and only for the kinds the pin table pins to a commit (D-13). |
| `Escalation.status` | kept | `Escalation.status` | Unchanged in shape. The enum loses `overridden` (section 10.2). |
| `Escalation.createdAt` | kept | `Escalation.createdAt` | Unchanged in shape. |
| `Escalation.resolvedAt` | changed | `Escalation.resolvedAt` | Nullable instead of optional. |
| `Escalation.resolution` | changed | `Escalation.resolution` | Nullable instead of optional. |
| `Escalation.resolution.action` | kept | `EscalationResolution.action` | Unchanged. |
| `Escalation.resolution.note` | changed | `EscalationResolution.note` | Nullable instead of optional. |
| `Escalation.resolution.actor` | changed | `EscalationResolution.actor` | An enum the server sets from the authenticated principal, not a string from the client (review V2-18). |
| `AgentTaskCard.id` | kept | `TaskCard.id` | Unchanged in shape. Made by the server (review V2-10). |
| `AgentTaskCard.repoId` | kept | `TaskCard.repoId` | Unchanged in shape. |
| `AgentTaskCard.branch` | changed | `TaskCard.branch` | Nullable: a card keyed by its path has no branch. |
| `AgentTaskCard.worktreePath` | kept | `TaskCard.worktreePath` | Unchanged in shape. Read by the daemon; display only. |
| `AgentTaskCard.headSha` | kept | `TaskCard.headSha` | Unchanged in shape. Read by the daemon only (review V3-16). |
| `AgentTaskCard.agent` | changed | `TaskCard.agent` | Nullable: a card that no session ever attached to has no agent. |
| `AgentTaskCard.title` | kept | `TaskCard.title` | Unchanged. |
| `AgentTaskCard.stage` | kept | `TaskCard.stage` | Unchanged in shape. Set by the reducer (review V3-01). |
| `AgentTaskCard.controlState` | changed | `Control.desired` | One value cannot tell "pause requested" from "paused". Split into desired and observed (review V1-04). |
| `AgentTaskCard.healthState` | kept | `TaskCard.healthState` | Unchanged in shape. Now the primary value derived from `healthFlags` (review V3-03). |
| `AgentTaskCard.enforcementMode` | changed | `Enforcement.mode` | Moved into `enforcement` and derived by the server; a self-declared mode breaks rule 4 of L18 (review V1-11). |
| `AgentTaskCard.currentStep` | changed | `TaskCard.currentStep` | Nullable: unknown until reported. |
| `AgentTaskCard.lastAction` | changed | `TaskCard.lastAction` | Nullable, for the same reason. |
| `AgentTaskCard.lastActionAt` | changed | `TaskCard.lastActionAt` | Nullable, for the same reason. |
| `AgentTaskCard.lastHeartbeatAt` | changed | `TaskCard.lastHeartbeatAt` | Nullable: a card without a session has no heartbeat (review V2-10). |
| `AgentTaskCard.startedAt` | kept | `TaskCard.startedAt` | Unchanged in shape. |
| `AgentTaskCard.completedAt` | changed | `TaskCard.completedAt` | Nullable instead of optional. |
| `AgentTaskCard.checks` | kept | `TaskCard.checks` | Unchanged in shape. |
| `AgentTaskCard.diffStat` | kept | `TaskCard.diffStat` | Unchanged in shape. |
| `AgentTaskCard.blastRadius` | changed | `TaskCard.blastRadius` | Nullable: with an unknown diff nothing can be said, and a level would read as a finding. |
| `AgentTaskCard.activeEscalationId` | changed | `TaskCard.openEscalationIds` | A task can have several open escalations at once (reviews V1-01, V3-02). |
| `AgentTaskCard.prUrl` | changed | `PullRequest.url` | Moved into a nullable `pullRequest` object with head commit and draft state (M1-23). |
| `AgentTaskCard.prNumber` | changed | `PullRequest.number` | As above. |
| `AgentTaskCard.tokensIn` | changed | `TokenCounts.input` | Four token classes with provenance (review V2-14). |
| `AgentTaskCard.tokensOut` | changed | `TokenCounts.output` | As above. |
| `AgentTaskCard.costUsd` | changed | `Cost.costMicroUsd` | Integer micro-USD, nullable, with its source (review V1-08; D-15). |
| `AgentTaskCard.budgetCapUsd` | changed | `TaskCard.budgetCapMicroUsd` | Integer micro-USD. |
| `AgentTaskCard.claimedPaths` | kept | `TaskCard.claimedPaths` | Kept for M3-02. Always empty in V1, where L257 has explicit or inferred globs (amendment A-17). |
| `AgentTaskCard.conflictingTaskIds` | kept | `TaskCard.conflictingTaskIds` | Unchanged in shape. Derived, never stored. |
| `SwarmControlAction.idempotencyKey` | kept | `ResolveEscalationRequest.idempotencyKey`, `HoldRequest.idempotencyKey`, `HoldReleaseRequest.idempotencyKey` | Unchanged. Its replay rule is now defined (M2-10). |
| `SwarmControlAction.scope` | changed | `HoldRequest.scope` | `agent` becomes `task`: a hold targets a task, not an agent (review V2-04). Resolving an escalation needs no scope. |
| `SwarmControlAction.targetId` | changed | `HoldRequest.taskId`, `HoldRequest.repoId` | Two typed ids instead of one string that could also be the word "fleet". |
| `SwarmControlAction.action` | changed | `ResolveEscalationRequest.action`, `HoldRequest.intent`, `HoldReleaseRequest.intent` | One union served two unrelated requests. Split into resolution actions and control intents (review V2-04). `kill` is accepted for one task only, and `resume` releases one hold (amendment A-18). |
| `SwarmControlAction.escalationId` | dropped | none | The escalation id is the path parameter of the resolve route. |
| `SwarmControlAction.expectedHeadSha` | changed | `ResolveEscalationRequest.reviewedHeadSha` | Renamed to what it is: the commit the operator reviewed. Required where a commit pin applies, so it cannot be skipped by omission (review V3-13). |
| `SwarmControlAction.note` | changed | `ResolveEscalationRequest.note`, `HoldRequest.note`, `HoldReleaseRequest.note` | Nullable instead of optional. Required in more cases than L268 names: also for a reply and for a pause of a repository (amendment A-18). |
| `SwarmControlAction.actor` | dropped | none | The server sets the actor from the authenticated principal. A client-supplied actor would make the audit log forgeable (review V2-18). |
| `SwarmControlAction.timestamp` | dropped | none | The server sets the time from its own clock, for the same reason. |
| `TimelineEvent.id` | kept | `TimelineEvent.id` | Unchanged in shape. A prefixed id. |
| `TimelineEvent.repoId` | changed | `TimelineEvent.repoId` | Nullable: a fleet event has no repository. |
| `TimelineEvent.taskId` | changed | `TimelineEvent.taskId` | Nullable: a repository or fleet event has no task (review V2-11). |
| `TimelineEvent.type` | kept | `TimelineEvent.type` | Unchanged in shape. The enum gains `escalation_expired` (section 10.2). |
| `TimelineEvent.summary` | kept | `TimelineEvent.summary` | Unchanged. |
| `TimelineEvent.metadata` | dropped | none | An untyped map cannot be generated or checked for drift (ADR-0004) and is an unlisted place for agent text. `summary` carries the text and `escalationId` the one reference V1 needs. |
| `TimelineEvent.createdAt` | kept | `TimelineEvent.createdAt` | Unchanged in shape. |

### 10.2 Every enum and inline union

| Spec 3 enum or union | Status | v1 enum | Members not carried over | Reason |
|---|---|---|---|---|
| `TaskStage` | kept | `TaskStage` | - | Members unchanged. Producers and transitions are defined in `lifecycle.md`. |
| `ControlState` | kept | `ControlState` | - | Members unchanged. Used for both `desired` and `observed`. |
| `HealthState` | kept | `HealthState` | - | Members unchanged. Also the element type of `healthFlags`. |
| `EscalationKind` | kept | `EscalationKind` | - | Members unchanged. `EscalationReason` carries what L129 packed into `blocked`. |
| `RiskLevel` | kept | `RiskLevel` | - | Members unchanged. |
| `CheckCategory` | kept | `CheckCategory` | - | Members unchanged. |
| `CheckStatus` | changed | `CheckStatus` | - | `unknown` added: "could not observe" must differ from `missing`, "observed absent" (review V3-15). |
| `EnforcementMode` | kept | `EnforcementMode` | - | Members unchanged. Two are reserved and never emitted in V1 (reviews V1-12, V4-15). |
| `EscalationOption.action` | kept | `OptionAction` | - | Named. |
| `EscalationOption.style` | kept | `OptionStyle` | - | Named. |
| `Escalation.urgency` | kept | `Urgency` | - | Named. |
| `Escalation.status` | changed | `EscalationStatus` | `overridden` | An override is how an escalation was resolved, so it is a resolution action; as a status it hid the fact that the escalation is resolved (review V1-01). |
| `Escalation.resolution.action` | kept | `ResolutionAction` | - | Named. |
| `SwarmControlAction.scope` | changed | `Scope` | `agent` | Renamed to `task` (review V2-04). |
| `SwarmControlAction.action` | changed | `ResolutionAction`, `ControlIntent` | - | Split in two; every member lives on in one of them. |
| `TimelineEvent.type` | changed | `TimelineEventType` | - | `escalation_expired` added: `escalation_resolved` must not record an expiry. |

### 10.3 Fields the hook work needs

Review V4-07 asks that the first contract version carries the fields the hook milestone needs, even while they
stay empty, so that the frozen contract is not broken later.

| Hook-needed item (V4-07) | v1 fields |
|---|---|
| Sessions | `TaskCard.sessions`, `Session.id`, `Session.harnessSessionId`, `Session.parentSessionId`, `Session.cwd`, `Session.permissionMode`, `Session.model`, `Session.turnState`, `Session.endedAt` |
| Enforcement evidence | `Session.evidence`, `EnforcementEvidence.lastHookEventAt`, `EnforcementEvidence.lastGateEventAt`, `EnforcementEvidence.gateRoundTripSeen`, `EnforcementEvidence.hookVersion`, `EnforcementEvidence.cliVersion`, `EnforcementEvidence.failMode`, `TaskCard.enforcement`, `Enforcement.badge`, `Enforcement.lastCheckedAt`, `Enforcement.changedOutsideGate` |
| Cost provenance | `TaskCard.cost`, `Cost.source`, `Cost.costMicroUsd`, `Cost.tokens`, `Cost.reason`, `TokenCounts.cacheRead`, `TokenCounts.cacheWrite`, `ServerMeta.priceTableDate` |
| Escalation expiry | `Escalation.gateDeadlineAt`, `Escalation.expiryOutcome`, `Escalation.expiredAt`, `Escalation.waiterAttached`, `Escalation.resolvable`, `EscalationWaitResponse.expiryOutcome` |
| Several open escalations per task (L250) | `TaskCard.openEscalationIds` |
| Tool-call pin and exact ask | `Escalation.toolCallPin`, `ToolCallPin.inputHash`, `Escalation.request`, `EscalationRequest.input` |
| Desired and observed control | `TaskCard.control`, `Control.desired`, `Control.observed`, `Control.ackVia` |
| Hook exchange | `HookExchangeRequest.payload`, `HookExchangeResponse.outcome`, `HookExchangeResponse.stdout` |

## 11. Proposed spec amendments

The differences between this contract and the product spec, as a proposal for the owner. Nothing here edits
`signalbox-spec.md`. The list comes from two comparisons. The first is one of shape: every field, enum member
and inline union of L97 to L296 against section 10. The second was made after the review of the first version
of this document and is one of behaviour: the comment of every field and enum member of L97 to L296 against the
Meaning column of the v1 field. A difference of that kind shows in no shape, so its amendment names it after
the word "Behaviour". Amendments A-01 to A-21 are for section 3. A-22 to A-25 are outside section 3 and are
listed because a type change forces them; `routes.md` lists the remaining amendments of section 4.2. The lines
of A-24 were found by searching the product spec, outside L97 to L296, for the three type names v1 replaces
and for every member name v1 renames.

| Id | Spec lines | Proposed amendment | From |
|---|---|---|---|
| A-01 | L99 | Replace "mirror them in `web/src/types/api.ts` (verified via shared JSON fixture contract tests...)" with: the Go types of `internal/domain` are the source; `web/src/types/api.ts` is generated from them by an in-repository tool, and CI fails when regeneration changes the file. Fixtures are golden files written by Go tests and read by both sides. | V2-09, ADR-0004 |
| A-02 | L99 | Add a "wire conventions" paragraph: prefixed UUID version 7 ids made by the server, RFC 3339 UTC timestamps with milliseconds, integer micro-USD, four token classes, null instead of absent, no null arrays, tolerant readers. | V2-14, ADR-0016 |
| A-03 | L105 to L112 | `TaskStage`: say that only the lifecycle reducer sets a stage and point to the transition table. A runner reports `queued`, `working` or `failed`. | V3-01 |
| A-04 | L114 to L115, L238 | Replace the single `controlState` by `control` with `desired`, `observed`, the request and acknowledgement times, the channel, the holds in force and the advisory texts. State that `stopped` means locked out by a kill hold. | V1-04 |
| A-05 | L117 to L123, L239, L364, L365 | `HealthState`: the card carries the set `healthFlags` and the derived primary `healthState`, in the order budget, loop, offline, stale, healthy. Behaviour: `stale` and `offline` apply only to a card with a session, and only while a turn is running (M2-18), where L120, L121 and L364 name the age of the heartbeat alone. In V1 `loop_suspected` follows repeated identical failures only; the spend rule of L122 and L365 arrives with M3-10. `budget_exceeded` follows the cap of the task in USD; V1 has no token cap (L123). | V3-03, D-15 |
| A-06 | L125 to L130 | Add `EscalationReason` with nine members and the table of allowed kind and reason pairs. | V2-20, V3-02 |
| A-07 | L132, L180 to L185 | `RiskLevel` and `BlastRadius` are set by the server only. Add `basis` and `unassessedReason`. `riskLevel` is nullable, and so is the blast radius of a card. Behaviour: a card and a merge review have no level in V1, and the `externalSideEffects` of a card is empty; the tags of L184 appear on the escalation of a gated tool call (section 9). | V3-02, V3-16 |
| A-08 | L135 | Add `unknown` to `CheckStatus`. State that neither `missing` nor `unknown` is ever shown as `pass`. | V3-15 |
| A-09 | L137, L240 | `EnforcementMode` is derived by the server: `enforced_hook` while a live hook session is attached to the card, else `advisory_only`. No sender declares it. `webhook` and `process_signal` are reserved in V1. Replace `enforcementMode` by `enforcement` with mode, badge, last check time and the changed-outside-gate flag. | V1-11, V1-12, V4-15 |
| A-10 | L143 to L151 | `RepoConfig` becomes `Repo`: opaque `id`; `github` with host, owner and name, or null; a `policy` object whose values carry source and last change; `requiredChecks`, `loopThreshold`, `overlapIgnoreGlobs` and `identityPolicy` added; budgets in integer micro-USD; the daily budget stored but not enforced in V1; the glob dialect named. The transcript opt-in flag of the review arrives with M3-08 and has no v1 field. | V2-13, V2-14, V3-15, V3-19 |
| A-11 | L152 to L159 | `mergeQueueAudit` becomes `audit`. Every value is `{value, source, checkedAt, reason}` with a null value for unknown. `ungatedBotsDetected` is redefined as observed merge history and split from the list of logins. | V3-09 |
| A-12 | L162 to L171 | `AgentIdentity`: every member nullable; `harness` moves to the card; `isPersonalAccount` nullable. The card's `agent` is nullable. Behaviour: the daemon reads the git author and the two GitHub values itself, and no agent declares them. `githubActor` is the login of the pull request author only, where L168 says "PR/commit actor". `isPersonalAccount` follows the pull request author and the merging login, where L169 compares one handle. `harness` reads `unmanaged` until a session attaches, and three names are reserved. `tokenScopeSummary` is always null in V1. The four values the daemon reads are not shown on a card whose `agent` is null (section 7.3). | V2-10, V3-20 |
| A-13 | L173 to L178 | `DiffStat`: add `basis`, `baseRef`, `baseSha` and `truncated`; counts nullable; `changedFiles` becomes `files` with a nullable status, nullable counts, an old path and a binary flag. | V3-06, V3-30 |
| A-14 | L187 to L197 | `CheckProof`: add `source`, `taskId` and `matchesHead`; `url` nullable; `required` derived by the server. Behaviour: a proof that a runner reports is labelled as such and does not satisfy the merge gate. | V3-15, D-14 |
| A-15 | L199 to L205 | `EscalationOption`: add `effect` and `budgetCapMicroUsd`; `payload` and `style` nullable; `style` is a hint; at most five options. Behaviour: choosing an option resolves the escalation with the action of the option, which the escalation must allow (section 8.3). | V2-20, V3-17, V3-22 |
| A-16 | L207 to L227 | `Escalation`: add `reason`, `scope`, `origin`, `links`, `request`, `toolCallPin`, `gate`, `gateDeadlineAt`, `waiterAttached`, `resolvable`, `allowedActions`, `unresolvableReason`, `resolutionChannel`, `expiryOutcome` and `expiredAt`; `taskId`, `suggestedReply`, `resolvedAt` and `resolution` nullable; drop the status `overridden`; `urgency`, `blastRadius` and `expectedHeadSha` set by the server; hard limits on text (L214). The resolution gains `optionId`, `reviewedHeadSha` and `deliveredAt`, its `note` is nullable, and its `actor` is set by the server. Behaviour: L218 requires `expectedHeadSha` for every permission; in v1 a permission is pinned to its tool call, and carries a commit only when the call publishes HEAD (D-13). The merge gate reports its blockers and warnings by kind, with `unpushed_commits` and `uncommitted_changes` as warnings. An expired escalation names its outcome, with `answered_in_terminal` for a prompt answered in the terminal first. | V1-01, V1-09, V2-08, V2-20, V3-02, V3-22, V3-25, D-13 |
| A-17 | L229 to L259 | `AgentTaskCard` becomes `TaskCard`, a read model no request can send. Changes: A-04, A-05, A-09 and A-12; `branch`, `currentStep`, `lastAction`, `lastActionAt`, `lastHeartbeatAt` and `blastRadius` nullable; `source`, `sessions`, `turnState`, `capabilities`, `effectiveCapMicroUsd` and `inTaskList` added; `activeEscalationId` becomes `openEscalationIds`; `prUrl` and `prNumber` become `pullRequest`; `tokensIn`, `tokensOut` and `costUsd` become `cost` with four token classes and a source; `budgetCapUsd` becomes `budgetCapMicroUsd`; `completedAt` nullable. Behaviour: `claimedPaths` is always empty in V1, where L257 has explicit or inferred globs; explicit claims arrive with M3-02, and `conflictingTaskIds` is derived from the changed paths. `cost` is the sum over the sessions of the task. | V2-10, V2-11, V2-14, V1-08, V3-01 |
| A-18 | L261 to L271 | `SwarmControlAction` is replaced by two request types: resolve an escalation (option id or action, note, reviewed commit) and apply or release a hold (intent, scope `task`, `repo` or `fleet`, typed target, note, seen sequence). The server sets actor and time. Behaviour: `kill` is accepted for scope `task` only, where L265 allows it for every scope and L268 speaks of a fleet kill; V1 has no kill of a repository or of the fleet (D-12). `resume` releases one hold, named by its id, and a task runs again when no hold covers it. A note is required for `override`, for a built-in `reply`, and for a pause of scope `repo` or `fleet`; L268 names `override` and the fleet pause and kill only. A request whose `seenSequence` is stale is refused. | V2-04, V2-18, V3-13, D-12 |
| A-19 | L273 to L290 | `TimelineEvent`: add `scope`; `repoId` and `taskId` nullable; `metadata` replaced by the typed `escalationId`; add the type `escalation_expired`. | V2-11 |
| A-20 | L140 to L291 | Add the types of this contract that Spec 3 lacks: `Session`, `EnforcementEvidence`, `ServerMeta`, `FreezeState`, `Hold`, `ControlCommand`, `Capability`, `FleetMetrics`, `RepoDayMetrics`, `RepoHealth`, `TaskDiff`, `FilePatch` and the request and response types of section 8. | V2-01, V2-10, V2-11 |
| A-21 | L149 to L150, L255 to L256 | Money is an integer count of micro-USD everywhere; no floating-point money field remains. | V2-14 |
| A-22 | L337 to L338 | The upsert no longer takes a card: it takes `TaskUpsertRequest`. Progress and spend move to the heartbeat. The heartbeat loses `headSha` (the daemon reads HEAD itself) and carries four token classes and `costMicroUsd`. Behaviour: these counters are cumulative per session, which L338 does not say, and the card shows their sum over the sessions of the task. | V2-11, V3-16 |
| A-23 | L397, L400, L494 | Inbox sections follow `kind` alone; `loop_suspected` and `budget_exceeded` are health states, not kinds. Badges follow `reason`. L494 reads: "creates a `blocked` escalation with reason `budget_cap`". | V2-20, V3-02 |
| A-24 | L310, L312, L343, L356, L366, L401, L406, L437, L459 | Use the v1 names where these lines name a type or member this contract changes: `AgentTaskCard` and a self-declared `enforcementMode` (L310, L356); `tokensIn`, `tokensOut` and `costUsd` (L312); `SwarmControlAction` (L343, L459); `taskBudgetUsd` and `dailyBudgetUsd` (L366, L437, and L494 of A-23). L401 shows `repoId`, which is now opaque: show the repository's display name, and allow for a null `agent`. L406 has the UI compare `expectedHeadSha` with the task's head: the UI reads `gate.eligible` instead. | V1-11, V2-04, V2-11, V2-13, V2-14, V2-20 |
| A-25 | L341 to L342 | The wait call of L341 serves a runner. The Claude Code hook does not call it: it sends each payload to the hook route and sends the same exchange again while the answer is `pending` (section 8.2). The control poll of L342 carries `pause`, `resume` and `kill`; V1 has no `reply` directive, because a reply works only on a pending gate. | D-10, D-12 |

## 12. Findings and decisions addressed

| Id | Addressed in |
|---|---|
| V2-01 | The missing wire types are in section 7.1 (`ServerMeta`, `FleetMetrics`), section 7.2 (`RepoHealth`), section 7.4 (`FreezeState`) and section 7.5 (`TaskDiff`, `FilePatch`); the missing operator writes have types in section 8.3. An operator write without parameters, such as marking a task done, takes `OperatorActionRequest`; re-pinning a merge review needs no request, because the daemon re-pins on a new commit (M2-13). The review's "schema version" of the meta type is `contractVersion`; the version of the database schema is not on the wire in v1. The review also lists ingest for tool-failure summaries: v1 has no request type for it, because no plan task builds one (section 13). The routes are M0-11. |
| V2-11 | The three layers are section 4; ownership is section 5; request types are section 8; the nullable `taskId` and the scope of `TimelineEvent` are section 7.7; null instead of optional is section 3.6; cumulative counters are section 5.2. |
| V2-14 | Ids are section 3.2, timestamps section 3.3, money section 3.4, token classes section 3.5; server time for ages is section 3.3 and section 7.1. |
| V2-09 | The mechanism is ADR-0004; the rules the generator relies on are section 3.6, section 3.7 and section 3.8; fixtures per layer are section 4. |
| V2-20 | Reason, request, gate and option effect are section 7.6; the option id and the budget amount in the resolve request are section 8.3; server-set risk is section 9. |
| V3-02 | `EscalationReason` is section 6; the list of open escalations is section 7.3; the repo-scoped escalation is section 7.6; the derivation table is section 9. |
| V3-09 | `RepoAudit` and `AuditValue` are section 7.2. The plan default for the owner decision (option A) is recorded in section 13. |
| V4-07 | Section 10.3 lists every hook-needed field. The spike-dependent statements are in section 14. |
| D-06 | Default (a) is assumed: section 7.3 (`TaskCard`, `Session`), section 7.2 (`Repo.id`) and section 8.1 (`TaskUpsertRequest`). Section 13 says what changes otherwise. |
| D-09 | Default (a) is assumed: decoding per sender is section 3.8; the sender classes and server-set actor are section 5; text limits are section 3.9. Section 13 says what changes otherwise. |
| D-13 | Default (A) is assumed: `expectedHeadSha` and `toolCallPin` are section 7.6; `reviewedHeadSha` is section 8.3. Section 13 says what changes otherwise. |
| D-15 | Default (a) is assumed: `Cost` and `CostSource` are section 7.3 and section 6; the cap fields are section 7.3 and section 4.4; thresholds are section 3.4. Section 13 says what changes otherwise. |

Gaps that task cards of the plan, and the brief of this task, raised against this document:

| Raised by | Gap | Settled in |
|---|---|---|
| M0-20 | `uuid.NewV7()` takes no clock, so ids cannot follow the manual clock; the order inside one millisecond is open. | Section 3.2: one generator on the injected clock, with a counter. |
| M0-34 | Ids that repeat for a seed and carry a `sim` marker conflict with server-made UUID version 7 ids. | Section 3.2: the random source is seeded in simulate mode, and the marker is `sim-` before the prefix. |
| M2-07 | The table that derives urgency and risk level, which review V3-02 asks for. | Section 9. |
| M2-15 | The field that carries the control sequence on the control and freeze state objects. | Section 7.4 (`Control.sequence`, `FreezeState.sequence`) and section 8.3 (`seenSequence`). |
| M2-06, M2-07 | Whether a member the runner does not own is refused or ignored. | Section 4.1 and section 8.1. |
| M0-33 | No task defines the source of the build id. | Section 7.1: M0-33 sets it unless `routes.md` rules otherwise. |
| M2-03 | The meta type needs a field that says whether a credential is required. | Section 7.1: `ServerMeta.sessionRequired`. |

## 13. Defaults and owner decisions

### 13.1 Owner decisions this contract assumes

The plan gives each decision a default and a gate. This contract is written for the defaults.

| Decision | Assumed | Shows in | Under another option |
|---|---|---|---|
| D-06 | (a) One card per registered repository, worktree and branch; sessions attach to it; the repository id is opaque. Answered at M0-18. | `Repo.id` (section 7.2); `TaskCard` and `Session` (section 7.3); `TaskUpsertRequest` (section 8.1) | (b) One card per session: `TaskCard.sessions` and the nullable `agent` go, `Session` becomes the card, and sections 7.3 and 8.1 are rewritten. (c) Any repository a hook reports is registered: no shape changes; a `Repo` can then exist without a `RepoRegisterRequest`. |
| D-09 | (a) Decoding rules per sender, an operator session, and a cooperative-agent model. Answered at M0-18. | Section 3.8; section 5; `ServerMeta.sessionRequired` (section 7.1) | (d) Strict decoding everywhere: the unknown-member column of section 3.8 reads "validation error" in every row, and the guarded lists of section 8.1 are not needed. (c) No session on loopback: `sessionRequired` is false there. (b) An adversarial-agent model: the shapes stay; the trust column of section 5.1 and the security baseline change. |
| D-13 | (A) The client sends the commit it reviewed and the server reads HEAD again; a tool-call approval is pinned to the call; the daemon opens merge reviews. Answered at M2-02. | `Escalation.expectedHeadSha`, `ToolCallPin` and `EscalationResolution.reviewedHeadSha` (section 7.6); `TaskDiff.headSha` (section 7.5); `ResolveEscalationRequest.reviewedHeadSha` (section 8.3) | (B) A server re-pin call: `reviewedHeadSha` leaves the resolve request and a re-pin request type is added. (C) Signalbox merges with `gh`: approving gains a merge result, which needs a new type, and a write to GitHub, which the plan leaves for later because it needs its own authorisation model. |
| D-15 | (a) A labelled transcript estimate behind a cost source; the breaker may pause on an estimate and never on `none`; the cap is the task value, else the repository's; loop detection flags at 3 failures and does not pause. Answered at M2-02 and M2-41. | `CostSource` (section 6); `Cost`, `budgetCapMicroUsd` and `effectiveCapMicroUsd` (section 7.3); the derivation of the cap (section 4.4); the thresholds (section 3.4); `loopThreshold` (section 7.2) | (b) No automatic pause on an estimate: no shape changes; a `budget_task` hold then follows `runner_reported` cost only. (c) Loop detection also pauses: `HoldReason` gains a member, which is additive. |
| D-07 | (a) `needs_you` means at least one open escalation; the identity policy is `warn`. Answered at M0-18. | `TaskCard.stage` and `openEscalationIds` (section 7.3 and section 4.4); `IdentityPolicy` (section 6) | (b) Every Stop moves a card to Needs You: no shape changes; the `needs_you` row of section 4.4 goes. (c) Overlaps block: the gate needs a blocker kind for a conflict, which is additive. |
| D-11 | (a) A lapsed gate denies; the fail mode is open unless the installer chose closed. Answered at M2-02 and M2-41. | `ExpiryOutcome` and `FailMode` (section 6); `gateDeadlineAt` (section 7.6) | (b) A lapsed gate allows, or (c) closed by default: no shape changes. |
| D-12 | (a) Two stop meanings; Kill is a lock-out; a reply works only on a pending gate; no repo or fleet kill. Answered at M2-02 and M2-41. | `StopMeaning` and `ControlIntent` (section 6); `Capability.label` (section 7.3); `Hold` (section 7.4); `HoldRequest` (section 8.3) | (b) Kill signals a process: the reserved member `process_signal` of `EnforcementMode` comes into use. (c) Reply to an idle session: the control poll gains a reply command, which section 7.4 excludes today. |
| D-14 | (a) Absence is `missing`; a runner-reported check does not satisfy the gate; an audit value is true, false or unknown with a source; "bots" means observed merge history, which is option (A) of review V3-09. Answered at M2-02. | `CheckStatus`, `CheckSource`, `GateBlockerKind` and `AuditSource` (section 6); `RepoAudit` and `AuditValue` (section 7.2); `CheckProof.required` (section 7.5) | (b) A skipped required check blocks: `GateBlockerKind` gains a member. (c) Runner checks satisfy the gate: no shape changes. Option (B) of V3-09 keeps the permission-based meaning of `ungatedBotsDetected`: the shape stays, and the value is null unless the credential has admin rights. |

### 13.2 Defaults set by this document

Each row is a choice the plan and the review leave open. The owner approves it with this document at M0-18, or
changes it there.

| Default | Where | Source | What changes otherwise |
|---|---|---|---|
| One id generator on the injected clock; `uuid.NewV7()` is not called | 3.2 | The M0-20 card, which found that `NewV7` takes no clock, and the plan's rule that all time comes from `internal/clock` | Calling `NewV7` in live mode gives two code paths, and ids that a test with the manual clock cannot order. No wire change. |
| A 12-bit counter keeps the creation order inside one millisecond | 3.2 | This document. The M0-20 card leaves the order inside a millisecond to it. | With random bits in its place, ids of one millisecond sort in no fixed order; a list ordered "then by id" stays stable but is not in creation order. No wire change. |
| The marker is `sim-` before the prefix, on every id of a daemon in simulate mode | 3.2 | Review V3-21 proposes a `sim-` prefix; the M0-34 card asks this document for the form | A marker in another place changes the grammar and the parser. Marking only what the simulator itself creates needs two generators in one daemon. |
| The formats of keys and names: `idempotencyKey`, `clientKey`, the option id, the harness name and its reserved values | 3.2 | This document | Validation and fixtures change; no shape does. |
| The limits of the text classes | 3.9 | This document. The security baseline (M0-14) owns the final numbers. | A number changes validation and fixtures, not a shape. |
| An over-long value from a Claude Code payload is stored as null and counted | 3.9 | This document | If the hook spec cuts such a value instead, each field that can be cut needs a flag like `inputTruncated`, which is additive. |
| A value that the server composes from a name is not cut at the limit of its class | 3.9 | This document. A branch name may have 255 bytes (collectors spec), a `title` has a limit of 200 characters and a `displayName` one of 100. | If the server cuts such a value at its limit, with an ellipsis as its last character, the limits of these members hold on the wire for a default value, and two long names can read alike on a card. |
| A repository with SHA-256 object names is refused at registration | 3.10 | This document | Supporting it widens `CommitSHA` to 40 or 64 characters: a breaking change after the freeze. |
| A guarded member in the two card requests is refused; every other unknown member of an ingest request is counted | 4.1 | Two tests of the plan: M2-06 rejects an upsert that sets a server-owned field, and M2-07 accepts a caller-supplied urgency and derives its own | If every unknown member is tolerated, the M2-06 test cannot pass. If every one is refused, the M2-07 test and D-09 (a) cannot hold. |
| `loopThreshold` accepts 2 to 100 | 7.2 | This document. The default value 3 is from D-15. | A number. |
| `TaskCard.sessions` lists at most the 20 newest live sessions | 7.3 | This document | Another cap is a number. Without a cap a card has no size bound. |
| The four identity values the daemon reads stay inside `agent`, so a card that no session ever attached to does not show them | 7.3 | The card of M1-26 keeps them there and wants no new wire field after the freeze; the board of M1-36 shows no login marker on a card with a null agent. Review V3-20 puts the warning on the repository. | Moving `gitAuthorName`, `gitAuthorEmail`, `githubActor` and `isPersonalAccount` to the card, or the last two to `PullRequest`, shows them for an unmanaged worktree. That changes `AgentIdentity`, `TaskCard`, section 10.1, the card of M1-26 and the null-agent tests of M1-08 and M1-36, and it is breaking after the freeze. |
| A hook session whose evidence nobody derives yet has the badge `unverified`; a simulated session counts as the kind of session it stands for | 7.3 | This document. M2-17 and M2-51 give the rules of a live daemon; neither names the time before M2-51 or a simulated session. | Another interim badge changes fixtures and the unit tests of M2-51. No shape changes. |
| The cost of a card is the sum over its sessions of what each spent while it was attached to the card; `Cost.source` and `MetricMoney.source` name the weakest source that contributes | 7.3 | This document. The plan lets counters start again with a new session (M1-07) and leaves the key of a spend event to the store spec (M0-13). | With counters per task, a second or a restarted runner session on a card is refused; `TaskUpsertResponse` would then have to return the stored totals. |
| `Cost.tokens` is null when one session of the card reported a cost and never tokens | 7.3 | This document. `costMicroUsd` has the same rule for a session that reported tokens and never a cost. | A sum over the sessions that reported tokens looks like the whole and is a part of it. |
| `TaskCard.inTaskList` says whether the snapshot and the task list hold the card; the change that takes a card out of the list is sent with the value false | 7.3 | This document, from its review. `lifecycle.md` section 9.2 leaves cards out, and `stream.md` section 3.2 sends no event for a card that stays out. | Without the member an open page keeps a card that left the list and gets no further event for it. A removal event in its place is a new event name whose data is no whole entity (ADR-0005). |
| While the GitHub collector fails, a card keeps the last pull request it read, and a client marks it from `RepoHealth.localOnly` | 7.3 | The card of M1-23 keeps the attached facts when `gh` is unavailable, and the store spec leaves a value that a source could not read as it was. L351 speaks of checks only. | With null in local-only mode the member is derived: a change of `localOnly` publishes every card of the repository, and a card in review loses its link at each failed poll. |
| `Control.requestedAt` moves with `Control.sequence` at every hold applied or released over the task, also when `desired` stays the same, and `observed` is null again from then on | 7.4 | Section 4.4 pairs the two members. The card of M2-15 sets the requested time on each covered card, and M2-14 queues a new command at every hold change. | If only a change of `desired` moves the time, a card that confirmed its pause keeps the confirmed state through a second hold and through the release of one of two holds. The freeze banner then counts it as acknowledged although nothing confirmed the new hold. Section 4.4 and the card of M2-15 change with it. |
| A hold of scope `repo` or `fleet` is in force over every task of its scope, a finished one included | 7.4 | This document. The card of M2-14 derives the state of a task from every hold over it, and only leaves a finished task without a command and without a timeline event. `stream.md` section 3.2 sends the card of every task in the scope. | If such a hold covers a finished task only while it has a live session, a card changes its control state when a session starts or ends, without a hold change, and `Control.sequence` needs a rule for that. If it covers no finished task, a freeze does not stop a session that works on a finished card. |
| `sensitivePathsTouched` lists at most 50 paths | 7.5 | This document | A number. |
| `riskLevel` and `basis` are null where no level was assessed, and `unassessedReason` says why | 7.5 | The collectors spec (M0-15) and the cards of M1-01, M1-21 and M1-39. The first draft of this document had a level that was never null. | With a level that is never null `unassessedReason` goes, and a card and a merge review need a rule that gives them a level: the row for section 9.3. |
| An escalation has at most 5 links and carries the tool input as JSON text | 7.6 | This document. The cap of five options is from the review and M2-07. | Another cap is a number. An input as a JSON value needs an untyped member, which the generator of ADR-0004 refuses. |
| The action of each option the server writes: `approve` for "Pause", "Kill" and "Raise to", `reject` for "Not a loop". An option with an effect is shown without a verb. | 7.6 | This document. The plan names these options and their effects (M2-19, M2-20) and the verb before an agent's label (M2-29), not the action. | Another action changes the option table, the resolution matrix and the tests of M2-19 and M2-20. A nullable `action` is a shape change. |
| What each request is answered with: no body for the heartbeat, the check report, the command acknowledgement and the two simulate requests; an `Escalation` or a `TaskCard` for `OperatorActionRequest` | 8 | This document. The plan names the answer of the other requests only. | `routes.md` (M0-11) can give one of them a body before the freeze; M1-02 then builds one more response type. |
| An upsert that names a reserved harness is refused: `claude-code` and `simulator` as well as `unmanaged` | 8.1 | This document. The plan reserves no name, and the resolution matrix of M2-08 reads the harness. | If a runner may name `claude-code`, the matrix must not grant by name what only a hook session can do. |
| One check report carries 1 to 50 checks | 8.1 | This document | A number. |
| The heartbeat has no `headSha` | 8.1 | This document. It is stricter than review V3-16, which keeps a runner-reported value for display. | Keeping it adds a nullable member to `HeartbeatRequest` and a display-only field to the card, which is additive before or after the freeze. |
| No request type for tool-failure summaries | 8.1 | This document. Review V2-01 lists the ingest path; no plan task builds it. A Claude Code failure reaches the daemon through the hook exchange, and a runner reports a loop as a `blocked` escalation with reason `stuck_loop`. | A request type and a route are added, which is additive. |
| An escalation open that names a tool call names its session too: a `toolCallId` without a `harnessSessionId` is refused | 8.1 | This document. The store spec (M0-13) keeps a tool call only with its session, and the plan names the pair as the key (M2-07). | If null means the session that the runner's client key named last, as in a heartbeat, the open is stored with a session that the runner did not name. |
| `RepoPolicyRequest` carries the complete editable set and has no member for `dailyBudget` or `requiredChecks` | 8.3 | M2-21 and M2-35 name the editable values; section 3.6 leaves no way to say "unchanged" | A partial update needs a wrapper around each member. Editing `requiredChecks` or the daily budget needs a member here before the freeze, or a request type of its own later. |
| In the two replace-all requests an absent member is refused, and two saves apply in the order they arrive, without a precondition | 8.3 | This document. M2-35 sends untouched values as the store holds them at Save; the plan has no rule for an absent member or for two editors. | With a precondition, a stale form gets a conflict answer instead of overwriting. That needs a revision of the policy in `Repo` and the value the form saw in `RepoPolicyRequest`: additive before the freeze, breaking after it. |
| `advanceMs` accepts 1 to 86400000 | 8.4 | This document | A number. |
| The urgency and risk values of the trigger table, and that a runner cannot open `awaiting_input` | 9.2 | This document. The plan fixes only that the server derives the values, and which task builds each trigger; it opens `awaiting_input` from the policy engine alone (M2-18). | The table and the unit tests of the task named change; no shape does. A runner that may open `awaiting_input` needs a row with an urgency and a risk level. |
| A card and a merge review have no risk level in V1 | 9.3 | The collectors spec (M0-15), as its default CD-12. M1-21 defines the list of paths. | The first rule of this document: `high` when a protected path is touched or the diff is truncated, and `low` otherwise, with the basis `diff`. A level from file names can read as a guarantee. |
| The blast radius of an escalation that is neither a gated tool call nor a merge review | 9.4 | This document | The table of section 9.4 changes; no shape does. |

One row hides a gap in the plan that the owner should see at M0-18. D-14 (a) says a check is required when
GitHub requires it or the repository's own list names it. That list is `requiredChecks`, and no V1 task lets
the operator edit it: M2-21 and M2-35 leave it out. Until a task does, the list is empty in V1, and a
repository without GitHub has no required check: its merge gate rests on `requireCiForMerge` alone.

## 14. Unverified statements

Nothing below was checked in this task. Each statement is marked where it stands in the text.

| Unverified statement | Where | Settled by |
|---|---|---|
| Which hook events carry `agent_id`, `permission_mode` and `model`, and which payload field carries the subagent type | 7.3 | Spike S1 at gate M0-42; the hook spec (M2-39) then maps the fields. The four members are nullable, so the contract holds either way. |
| Where the version of the Claude Code CLI comes from | 7.3 | Spike S1 and the hook spec (M2-39). M2-45 records it as unknown when there is no source. If the hook has to send it, `HookExchangeRequest` gains a nullable member, which is additive. |
| Whether a reply can reach a session outside a pending gate | 7.3 | Spike S3; M2-59 builds the relay or records that V1 has none. |
| Which hook output ends a turn | 7.4 | Spike S4; M2-49 names the fallback. |
| The signal that sets `waiting_background` | 6 | `lifecycle.md` (M0-12) defines the transitions; spike S1 shows whether a payload reports background work. |
| Which git command yields a status for each changed file, and the mapping from its letters to `FileStatus` | 6 | The collectors spec (M0-15) names the command: the commands the plan gives M1-19 print no status letter (section 7.5). M1-16 adds the parser of the raw records, and M1-28 maps the letters on the diff route. On the card M1-19 runs no such command: a file there is `renamed`, `untracked` or without a status. Where no command reported a status, `DiffFile.status` is null. |
| That the transcript is a usable cost source | 6 | Spike S5; M2-54 builds the estimate. |
| What a read-only credential can see of branch protection and the merge queue | 7.2 | M3-09. V1 reports these values as not checked. |
| That TypeScript 7.1.2 compiles the generated file, and whether it rejects a typed JSON import as 6.0.3 does | ADR-0004 | M0-36 compiles the file; M0-38 loads the fixtures as text and compares them with the generated field lists, so it does not depend on the second answer. The review ran its probe on TypeScript 6.0.3 only. |

The Go facts of section 3 were checked on go1.27.5 and on no other release. ADR-0016 lists them with the
commands, so they can be run again when the toolchain changes. What git prints for the commands of section
7.5 was checked on git 2.56.1 and on no other release; `tasks/M0-10/todo.md` records the run.

## 15. Examples

The script of section 2.7 checked each example against its type table: it has exactly the members of the type,
in the order of the table, and every id, timestamp, enum value and null is valid. The line before a block names
its type. The ids follow the layout of section 3.2, so the first 48 bits of each are the creation time of its
entity. All examples but one are from a daemon in live mode.

An example shows a shape. Where another document decides a value, the value here is not a ruling: the actions
the resolution matrix allows, the row of the risk policy table, the length of the deadline, the title and
prompt the daemon writes for a hook escalation, and the default of `overlapIgnoreGlobs`.

### 15.1 Read model

`ServerMeta`. What the meta route answers in live mode, once the operator session exists.

<!-- example: ServerMeta -->
```json
{
  "version": "0.1.0",
  "buildId": "v0.1.0",
  "mode": "live",
  "contractVersion": 1,
  "serverTime": "2026-12-26T16:29:03.250Z",
  "sessionRequired": true,
  "priceTableDate": "2026-12-01"
}
```

`Repo`. A repository whose task budget and protected globs the operator set. Every other policy value is at
its default, and three audit values are not checked in V1.

<!-- example: Repo -->
```json
{
  "id": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
  "displayName": "checkout-service",
  "localPath": "/home/dev/src/checkout-service",
  "defaultBranch": "main",
  "github": {"host": "github.com", "owner": "acme", "name": "checkout-service"},
  "policy": {
    "taskBudget": {"valueMicroUsd": 5000000, "source": "operator", "changedAt": "2026-12-21T10:02:11.482Z"},
    "dailyBudget": {"valueMicroUsd": null, "source": "default", "changedAt": null},
    "dailyBudgetEnforced": false,
    "protectedGlobs": {
      "value": ["db/migrations/**", ".github/workflows/**"],
      "source": "operator",
      "changedAt": "2026-12-21T10:02:11.482Z"
    },
    "requireCiForMerge": {"value": true, "source": "default", "changedAt": null},
    "requiredChecks": {"value": [], "source": "default", "changedAt": null},
    "loopThreshold": {"value": 3, "source": "default", "changedAt": null},
    "overlapIgnoreGlobs": {"value": ["go.sum", "package-lock.json"], "source": "default", "changedAt": null},
    "identityPolicy": "warn"
  },
  "audit": {
    "hasBranchProtection": {
      "value": null,
      "source": "not_checked",
      "checkedAt": null,
      "reason": "Not checked in this version"
    },
    "hasMergeQueue": {
      "value": null,
      "source": "not_checked",
      "checkedAt": null,
      "reason": "Not checked in this version"
    },
    "ciConfigured": {
      "value": true,
      "source": "check_runs",
      "checkedAt": "2026-12-26T16:05:00.000Z",
      "reason": null
    },
    "ungatedBotsDetected": {
      "value": null,
      "source": "not_checked",
      "checkedAt": null,
      "reason": "Not checked in this version"
    },
    "ungatedBots": [],
    "personalLoginMergesDetected": {
      "value": false,
      "source": "merge_history",
      "checkedAt": "2026-12-26T16:05:00.000Z",
      "reason": "No merge by an operator login among the merges listed since 2026-09-27"
    }
  },
  "registeredAt": "2026-12-20T09:15:00.000Z"
}
```

`TaskCard`. A card the watcher created for a worktree. One Claude Code session is attached and one escalation
is open. The card has the default title, because a hook session reports none. Its step and its action are
those of the last tool call that ended before the gated one (M2-46). The hook spec (M2-39) fixes their
wording, so the two texts here show the form only. The failing check ran on the head of the pull request,
and the worktree has one more commit, so `matchesHead` is false. The pull request is a draft: the stored
stage is `in_review`, the card reads `needs_you` while the escalation is open, and no merge review is open
yet. The diff touches a protected path. A card has no risk level in V1, so `riskLevel` and `basis` are null
(section 9.3).

<!-- example: TaskCard -->
```json
{
  "id": "task_01a2b302-75f4-7000-ad26-1b95a68b93d3",
  "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
  "source": "git",
  "branch": "fix/flaky-payment-tests",
  "worktreePath": "/home/dev/src/checkout-service-wt/fix-flaky-payment-tests",
  "headSha": "3f2a9c1e5b7d4a60819c2e3f4a5b6c7d8e9f0a1b",
  "harness": "claude-code",
  "agent": {
    "agentId": null,
    "agentRole": null,
    "gitAuthorName": "Dev Example",
    "gitAuthorEmail": "dev@example.com",
    "githubActor": "acme-agent",
    "isPersonalAccount": false,
    "tokenScopeSummary": null
  },
  "sessions": [
    {
      "id": "ses_01a2b304-41a1-7000-b1ca-05b4d9e4b341",
      "taskId": "task_01a2b302-75f4-7000-ad26-1b95a68b93d3",
      "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
      "harness": "claude-code",
      "harnessSessionId": "0b9d6c1e-58a4-4c7e-9a53-2f6f1d0c7e11",
      "source": "hook",
      "parentSessionId": null,
      "agentId": null,
      "agentType": null,
      "cwd": "/home/dev/src/checkout-service-wt/fix-flaky-payment-tests",
      "permissionMode": "default",
      "model": "claude-fable-5-2",
      "turnState": "running",
      "startedAt": "2026-12-26T15:42:10.337Z",
      "lastEventAt": "2026-12-26T16:29:03.250Z",
      "endedAt": null,
      "evidence": {
        "lastHookEventAt": "2026-12-26T16:29:03.250Z",
        "lastGateEventAt": "2026-12-26T16:29:03.250Z",
        "gateRoundTripSeen": true,
        "hookVersion": "0.1.0",
        "cliVersion": null,
        "failMode": "open"
      }
    }
  ],
  "title": "fix/flaky-payment-tests",
  "stage": "needs_you",
  "turnState": "running",
  "control": {
    "desired": "running",
    "observed": null,
    "requestedAt": null,
    "ackAt": null,
    "ackVia": null,
    "sequence": 0,
    "holds": [],
    "advisoryText": null,
    "heldLabel": null
  },
  "healthState": "healthy",
  "healthFlags": [],
  "enforcement": {
    "mode": "enforced_hook",
    "badge": "enforced",
    "lastCheckedAt": "2026-12-26T16:29:03.250Z",
    "changedOutsideGate": false
  },
  "capabilities": [
    {"action": "pause", "available": true, "label": null, "reason": null},
    {"action": "resume", "available": false, "label": null, "reason": "The task is not held"},
    {"action": "kill", "available": true, "label": "Locked out; process still running", "reason": null},
    {"action": "reply", "available": true, "label": null, "reason": null}
  ],
  "currentStep": "Run the payment tests",
  "lastAction": "Bash: go test ./payments/...",
  "lastActionAt": "2026-12-26T16:28:47.512Z",
  "lastHeartbeatAt": "2026-12-26T16:29:03.250Z",
  "startedAt": "2026-12-26T15:40:12.660Z",
  "completedAt": null,
  "checks": [
    {
      "id": "chk_01a2b319-27e0-7000-8706-adc0ce530ed5",
      "taskId": "task_01a2b302-75f4-7000-ad26-1b95a68b93d3",
      "name": "unit-tests",
      "category": "test",
      "status": "fail",
      "source": "github",
      "required": true,
      "commitSha": "9b1d5f7a3c2e4b6d8f0a1c3e5b7d9f1a3c5e7b90",
      "matchesHead": false,
      "url": "https://github.com/acme/checkout-service/actions/runs/1234567890",
      "summary": "Failed after 2m 41s",
      "updatedAt": "2026-12-26T16:05:00.000Z"
    }
  ],
  "diffStat": {
    "basis": "working_tree",
    "baseRef": "refs/remotes/origin/main",
    "baseSha": "c4e8a1f03b5d7e92a6c0d4f8b2e6a0c4d8f2b6e0",
    "filesChanged": 3,
    "insertions": 41,
    "deletions": 12,
    "files": [
      {
        "path": "db/migrations/0042_add_retry_count.sql",
        "oldPath": null,
        "status": "added",
        "insertions": 7,
        "deletions": 0,
        "binary": false
      },
      {
        "path": "payments/retry.go",
        "oldPath": null,
        "status": "modified",
        "insertions": 18,
        "deletions": 9,
        "binary": false
      },
      {
        "path": "payments/retry_test.go",
        "oldPath": null,
        "status": "modified",
        "insertions": 16,
        "deletions": 3,
        "binary": false
      }
    ],
    "truncated": false
  },
  "blastRadius": {
    "riskLevel": null,
    "basis": null,
    "unassessedReason": "Signalbox rates the risk of single tool calls only",
    "summary": "Changes 3 files; touches 1 protected path",
    "sensitivePathsTouched": ["db/migrations/0042_add_retry_count.sql"],
    "externalSideEffects": []
  },
  "openEscalationIds": ["esc_01a2b32f-2d92-7000-a155-3253cce11b6e"],
  "pullRequest": {
    "number": 482,
    "url": "https://github.com/acme/checkout-service/pull/482",
    "headSha": "9b1d5f7a3c2e4b6d8f0a1c3e5b7d9f1a3c5e7b90",
    "draft": true
  },
  "cost": {
    "source": "transcript_estimate",
    "costMicroUsd": 1420000,
    "tokens": {"input": 48210, "output": 9120, "cacheRead": 310400, "cacheWrite": 22800},
    "reason": null,
    "updatedAt": "2026-12-26T16:28:51.904Z"
  },
  "budgetCapMicroUsd": null,
  "effectiveCapMicroUsd": 5000000,
  "claimedPaths": [],
  "conflictingTaskIds": [],
  "inTaskList": true
}
```

`TokenCounts`. The `cost.tokens` of that card on its own.

<!-- example: TokenCounts -->
```json
{
  "input": 48210,
  "output": 9120,
  "cacheRead": 310400,
  "cacheWrite": 22800
}
```

`Escalation`. The open escalation of that card. The hook holds a `git push`. The approval is pinned to the
tool call, and to HEAD because the call publishes it. `inputHash` is the SHA-256 of the input text shown.

<!-- example: Escalation -->
```json
{
  "id": "esc_01a2b32f-2d92-7000-a155-3253cce11b6e",
  "scope": "task",
  "taskId": "task_01a2b302-75f4-7000-ad26-1b95a68b93d3",
  "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
  "origin": "hook",
  "kind": "permission",
  "reason": "tool_permission",
  "urgency": "high",
  "title": "Bash: git push",
  "promptForHuman": "The agent wants to run a shell command that pushes commits to the remote.",
  "options": [],
  "suggestedReply": null,
  "links": [],
  "request": {
    "toolName": "Bash",
    "input": "{\"command\":\"git push origin fix/flaky-payment-tests\",\"description\":\"Push the fix\"}",
    "inputTruncated": false,
    "cwd": "/home/dev/src/checkout-service-wt/fix-flaky-payment-tests"
  },
  "blastRadius": {
    "riskLevel": "high",
    "basis": "heuristic",
    "unassessedReason": null,
    "summary": "Pushes commits to a remote",
    "sensitivePathsTouched": [],
    "externalSideEffects": ["git_push"]
  },
  "toolCallPin": {
    "sessionId": "ses_01a2b304-41a1-7000-b1ca-05b4d9e4b341",
    "toolCallId": "toolu_01EXAMPLE0000000000000001",
    "inputHash": "5a373ec06cafb5d67a9d4d992eb3dc9cbbb89ae7da5bf80d16a9ef637cde530a"
  },
  "expectedHeadSha": "3f2a9c1e5b7d4a60819c2e3f4a5b6c7d8e9f0a1b",
  "gate": null,
  "gateDeadlineAt": "2026-12-26T16:34:03.250Z",
  "waiterAttached": true,
  "resolvable": true,
  "allowedActions": ["approve", "reject"],
  "unresolvableReason": null,
  "resolutionChannel": "hook_gate",
  "status": "open",
  "expiryOutcome": null,
  "createdAt": "2026-12-26T16:29:03.250Z",
  "resolvedAt": null,
  "expiredAt": null,
  "resolution": null
}
```

`TimelineEvent`. The timeline event of that escalation. The generator made both ids in one millisecond, so the
id of the event carries counter 1 where the escalation has counter 0.

<!-- example: TimelineEvent -->
```json
{
  "id": "evt_01a2b32f-2d92-7001-a96e-c408f8cc73bc",
  "scope": "task",
  "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
  "taskId": "task_01a2b302-75f4-7000-ad26-1b95a68b93d3",
  "type": "escalation_opened",
  "summary": "Permission requested: Bash (git push)",
  "escalationId": "esc_01a2b32f-2d92-7000-a155-3253cce11b6e",
  "createdAt": "2026-12-26T16:29:03.250Z"
}
```

`TimelineEvent`. The same event as a daemon in simulate mode sends it: every id carries the marker.

<!-- example: TimelineEvent -->
```json
{
  "id": "sim-evt_01a2b32f-2d92-7001-a96e-c408f8cc73bc",
  "scope": "task",
  "repoId": "sim-repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
  "taskId": "sim-task_01a2b302-75f4-7000-ad26-1b95a68b93d3",
  "type": "escalation_opened",
  "summary": "Permission requested: Bash (git push)",
  "escalationId": "sim-esc_01a2b32f-2d92-7000-a155-3253cce11b6e",
  "createdAt": "2026-12-26T16:29:03.250Z"
}
```

`FreezeState`. The freeze state after the hold request of section 15.2 was applied. It was the first hold
change of this database. The daemon had started at 15:40:10 UTC, which set the control counter to
1798299610000, and the hold raised it by one.

<!-- example: FreezeState -->
```json
{
  "sequence": 1798299610001,
  "fleetFrozen": true,
  "holds": [
    {
      "id": "hold_01a2b331-1e4f-7000-84f8-43fb67de2704",
      "scope": "fleet",
      "repoId": null,
      "taskId": null,
      "reason": "operator",
      "stopMeaning": "stop_turn",
      "actor": "operator",
      "note": "Bad deploy in progress; stop all agents",
      "createdAt": "2026-12-26T16:31:10.415Z"
    }
  ],
  "updatedAt": "2026-12-26T16:31:10.415Z"
}
```

`RepoHealth`. The same repository later, after `gh` lost its login. The GitHub collector cannot work until the
operator logs in again, so the repository is in local-only mode.

<!-- example: RepoHealth -->
```json
{
  "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
  "git": {
    "state": "ok",
    "reason": null,
    "lastSuccessAt": "2026-12-26T17:02:10.903Z",
    "lastAttemptAt": "2026-12-26T17:02:10.903Z"
  },
  "github": {
    "state": "unavailable",
    "reason": "gh is not logged in to github.com",
    "lastSuccessAt": "2026-12-26T16:58:40.512Z",
    "lastAttemptAt": "2026-12-26T17:02:13.118Z"
  },
  "localOnly": true,
  "updatedAt": "2026-12-26T17:02:13.118Z"
}
```

`FleetMetrics`. The figures of one day in a daemon whose time zone is six hours behind UTC. No repository has
a daily budget, so `dailyCap` is unknown and says why; it is not a cost, so its `source` is null. Every other
money figure rests on transcript estimates and says so. `repoDays` has one row per repository and day, newest
day first; the collectors spec names the days a daemon serves.

<!-- example: FleetMetrics -->
```json
{
  "day": "2026-12-26",
  "timeZone": "America/Chicago",
  "windowStart": "2026-12-26T06:00:00.000Z",
  "windowEnd": "2026-12-27T06:00:00.000Z",
  "mergedToday": {"value": 4, "state": "ok", "reason": null},
  "medianTimeToMergeMs": {"value": 5400000, "state": "ok", "reason": null},
  "spendToday": {"amountMicroUsd": 18250000, "state": "ok", "reason": null, "source": "transcript_estimate"},
  "dailyCap": {
    "amountMicroUsd": null,
    "state": "unknown",
    "reason": "No daily cap is set",
    "source": null
  },
  "costPerMergedTask": {
    "amountMicroUsd": 3120000,
    "state": "ok",
    "reason": null,
    "source": "transcript_estimate"
  },
  "reviewerPassRate": {"numerator": 3, "denominator": 4, "state": "ok", "reason": null},
  "repoDays": [
    {
      "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
      "day": "2026-12-26",
      "merged": {"value": 4, "state": "ok", "reason": null},
      "medianTimeToMergeMs": {"value": 5400000, "state": "ok", "reason": null},
      "spend": {"amountMicroUsd": 18250000, "state": "ok", "reason": null, "source": "transcript_estimate"},
      "costPerMergedTask": {
        "amountMicroUsd": 3120000,
        "state": "ok",
        "reason": null,
        "source": "transcript_estimate"
      },
      "reviewerPassRate": {"numerator": 3, "denominator": 4, "state": "ok", "reason": null}
    },
    {
      "repoId": "repo_01a292bb-a220-7000-8a3e-a809f9f261dc",
      "day": "2026-12-25",
      "merged": {"value": 2, "state": "ok", "reason": null},
      "medianTimeToMergeMs": {"value": 7200000, "state": "ok", "reason": null},
      "spend": {"amountMicroUsd": 9800000, "state": "ok", "reason": null, "source": "transcript_estimate"},
      "costPerMergedTask": {
        "amountMicroUsd": 4100000,
        "state": "ok",
        "reason": null,
        "source": "transcript_estimate"
      },
      "reviewerPassRate": {"numerator": 2, "denominator": 2, "state": "ok", "reason": null}
    }
  ],
  "updatedAt": "2026-12-26T16:30:00.021Z"
}
```

### 15.2 Requests and responses

`TaskUpsertRequest`. A runner announces a task for a worktree. It sends no id: the server makes one and
returns it.

<!-- example: TaskUpsertRequest -->
```json
{
  "taskId": null,
  "clientKey": "runner-7f3c2a1b9d4e4f60",
  "worktreePath": "/home/dev/src/checkout-service-wt/docs-refresh",
  "harness": "custom-runner",
  "harnessSessionId": null,
  "agentId": "docs-writer-1",
  "agentRole": "docs-writer",
  "title": "Refresh the API docs",
  "stage": "queued",
  "enforcementMode": "advisory_only"
}
```

`HeartbeatRequest`. The same runner reports progress, and the tokens and the cost of its session since that
session started. `harnessSessionId` is null, so the session is the one its upsert named through the client
key. It cannot tell cache tokens apart, so both cache classes are 0.

<!-- example: HeartbeatRequest -->
```json
{
  "harnessSessionId": null,
  "currentStep": "Rewriting docs/api.md",
  "lastAction": "Edited 2 files",
  "tokens": {"input": 12040, "output": 3310, "cacheRead": 0, "cacheWrite": 0},
  "costMicroUsd": 310000
}
```

`EscalationOpenRequest`. The runner asks a question about the task the upsert returned, with two reply
options. It sends no urgency and no risk level.

<!-- example: EscalationOpenRequest -->
```json
{
  "clientKey": "runner-q-20261226-0001",
  "harnessSessionId": null,
  "toolCallId": null,
  "taskId": "task_01a2b31e-68cc-7000-932d-b88e6e2bbb9a",
  "repoId": null,
  "kind": "decision",
  "reason": "question",
  "title": "Keep the old endpoints in the docs?",
  "promptForHuman": "The API docs still describe the old endpoints. Keep them, marked as deprecated, or remove them?",
  "options": [
    {
      "id": "keep",
      "label": "Keep and mark as deprecated",
      "action": "reply",
      "payload": "Keep the old endpoints and mark them as deprecated.",
      "style": "primary"
    },
    {
      "id": "remove",
      "label": "Remove them",
      "action": "reply",
      "payload": "Remove the old endpoints from the docs.",
      "style": null
    }
  ],
  "suggestedReply": null,
  "links": [
    {"label": "The docs page", "url": "https://github.com/acme/checkout-service/blob/main/docs/api.md"}
  ],
  "request": null
}
```

`HookExchangeResponse`. The daemon tells the hook that a gate is open and has no answer yet. The hook sends
the same exchange again.

<!-- example: HookExchangeResponse -->
```json
{
  "outcome": "pending",
  "stdout": null,
  "escalationId": "esc_01a2b32f-2d92-7000-a155-3253cce11b6e"
}
```

`ResolveEscalationRequest`. The operator approves the push of section 15.1 and sends the commit that was on
screen.

<!-- example: ResolveEscalationRequest -->
```json
{
  "idempotencyKey": "op-7c9e6679-7425-40de-944b-e07fc1f90ae7",
  "optionId": null,
  "action": "approve",
  "note": "Looks right. Push it.",
  "reviewedHeadSha": "3f2a9c1e5b7d4a60819c2e3f4a5b6c7d8e9f0a1b",
  "budgetCapMicroUsd": null
}
```

`HoldRequest`. The operator freezes the fleet. `seenSequence` is the `FreezeState.sequence` the view showed.

<!-- example: HoldRequest -->
```json
{
  "idempotencyKey": "op-1b4e28ba-2fa1-11d2-883f-0016d3cca427",
  "intent": "pause",
  "scope": "fleet",
  "taskId": null,
  "repoId": null,
  "note": "Bad deploy in progress; stop all agents",
  "seenSequence": 0
}
```

## 16. Hand-over to the other documents

What this document leaves to a sibling document or a later area spec. Each owner is free to decide; the type
tables above already hold the fields the decision needs.

| Owner | Has to settle |
|---|---|
| `routes.md` and `stream.md` (M0-11) | The route, method, access class, decoder and body limit of every type of section 8, among them the limit that bounds `HookExchangeRequest.payload`. The error codes this document names only by meaning: the validation error with its field list, the conflict on a stale `seenSequence` (M2-15 answers 409), the head mismatch with expected and actual commit, the reused key, the register-first refusal of an upsert, and the refusal of real ingestion in simulate mode. `Snapshot` and the list and page types that wrap the types of section 7. How `serverTime` travels in the keep-alive. The reset route without a body. The status code of an answer without a body (section 8). The method of the policy route: M2-21 names PATCH, and the body is the complete set either way. The remaining amendments to L334 to L344. |
| `lifecycle.md` (M0-12) | Which of `taskId`, `clientKey` and `worktreePath` wins in an upsert, and what happens when they disagree. What each `ReportedStage` does in each stage. The transitions of `TurnState`. When a session counts as ended, and which session is the latest one for `TaskCard.agent` and `TaskCard.harness`. What a heartbeat or an escalation open does when it names a session that no upsert recorded. |
| `tasks/store-schema-v1/spec.md` (M0-13) | Rows that can reproduce every field of section 7 that section 4.4 classes as stored. Its stored table names the members that are easy to miss: the acknowledgement and the two sequences of `Control` and `FreezeState`, `changedOutsideGate` and the health flags. No column for a derived or a runtime member, and a ruling on whether `EnforcementEvidence.failMode` gets one. The stored-only values of section 4.2. A key for spend events that keeps the counters of two sessions of one task apart, with the guard against a decrease inside one session (section 7.3). Where the control counter of section 7.4 is kept so that it never falls. |
| `tasks/security-baseline/spec.md` (M0-14) | The final numbers of section 3.9. Which fields are redacted before they are stored, `EscalationRequest.input` among them. |
| `tasks/collectors/spec.md` (M0-15) | The git command that yields a status for each changed file, the mapping to `FileStatus`, and which files have null counts (section 7.5). How a GitHub check becomes a `CheckProof`, with its category. The caps behind `maxFiles`, `maxPatchBytes` and `DiffStat.files`, and the caps on strings read from git and GitHub. The default of `overlapIgnoreGlobs`. The metric formulas, and the days that `FleetMetrics.repoDays` holds. The rule of section 9.3, and the words of `BlastRadius.unassessedReason`. |
| `tasks/control-plane/spec.md` (M2-01) | The resolution matrix behind `allowedActions` and `resolvable`. It must allow the actions of the options the server writes on the items the policy engine opens (section 7.6), and say what a built-in action without an option does there. The length of the grace period behind `resolvable`, and whether it starts again at a daemon start. The pin table: which permission asks carry an `expectedHeadSha`. Hold precedence, and whether a release may lift a `kill` or a budget hold. Whether a hold of scope `repo` or `fleet` stays in force over a finished task, the default of section 7.4, and whether the freeze banner counts a finished card. The deadline behind `gateDeadlineAt` and the life of a `ControlCommand`. Which acknowledgement sets `Control.observed` when a later hold change has followed the command it names (section 7.4). When `ExpiryOutcome` is `frozen`. What each `OptionEffect` does. The cost source of the budget breaker (M2-20): it has to give the cost of the card as section 7.3 defines it, the sum over the sessions of the task, and not the newest spend event of the task alone. How the ingest credential is issued, and that it identifies the client key of its upsert: a heartbeat without a `harnessSessionId` finds its session through it (section 8.1). |
| `tasks/claude-hook/spec.md` (M2-39) | The event names of the hook route. The text of `HookExchangeResponse.stdout`, and the exit status. The deadline of the hook, the pause between two exchanges, and what the hook prints when its deadline passes. The rules that choose `enforced`, `unverified` or `gate_offline` for a card with a live hook session: the window, the CLI versions, and which session decides when several are live (section 7.3). The rows and labels of the risk policy table. The payload fields behind the members of `Session`, and the source of `cliVersion`. What the daemon answers when `harnessSessionId`, `toolCallId` or `toolName` exceeds its limit, or when the hook input is not valid UTF-8. |
