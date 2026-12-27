# ADR-0016: Wire conventions

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

Section 3 of the product spec ([`signalbox-spec.md`](../../signalbox-spec.md)) leaves the format of its
values open. The spec review found (findings V2-14, V2-11 and V2-09):

- Every id is a bare `string` (lines 188, 208, 230) and every timestamp a `string` without format or zone
  (lines 196, 243 to 245, 270). An age such as "waiting 6m" (line 400) then depends on the viewer's clock.
- Money is a floating-point `number` (lines 149 to 150, 255 to 256) that is compared with thresholds at
  80 % and 100 % (line 366). Sums of floating-point spend give edge errors there.
- Only `tokensIn` and `tokensOut` exist (lines 253 to 254), while the hook computes cache tokens (line 312).
  Without the cache classes a stored record cannot reproduce its cost.
- Optional (`prUrl?`) and nullable (`headSha: string | null`) members are mixed. The UI reads
  `conflictingTaskIds.length` (line 415), and the classic Go encoder writes a nil slice as `null`.
- The SQLite driver, `modernc.org/sqlite`, writes a bound `time.Time` in Go's default text form, which neither
  sorts nor parses back reliably (V2-14, from the driver's documentation at v1.64.0).

The plan makes Go 1.27 the floor (D-03), so the standard `uuid` and `encoding/json/v2` packages are there.
Its frame rules: "Time comes from `internal/clock`. No production code reads the time, sleeps or starts a
timer through the `time` package". The table lists what this task measured on 2026-12-26 with go1.27.5 on
linux/amd64 and git 2.56.1. `tasks/M0-10/todo.md` records how; the scratch programs are not in the repository.

| Measured | Result | Leads to |
|---|---|---|
| `go doc uuid.NewV7` | No parameter. "NewV7 always returns UUIDs which sort in increasing order, except when the system clock moves backwards." | Decision 2 |
| The layout of decision 2, built by hand into a `uuid.UUID` | Unix millisecond 1798302543250, counter 0 and random value 1 print as `01a2b32f-2d92-7000-8000-000000000001`, and `uuid.Parse` reads it back. 10,000 ids on a clock that stands still are distinct and sorted. They stay sorted when the clock moves back. The same seed gives the same ids. | Decision 2 |
| `uuid.Parse` on five spellings of one UUID | Also accepts upper case, braces, `urn:uuid:` and the form without hyphens. | The id parser compares with `String()` |
| `encoding/json/v2`, nil slice | `[]`. The classic encoder writes `null`. | Decisions 6 and 8 |
| v2, unknown member | Ignored by default. With `RejectUnknownMembers(true)`: error "unknown object member name". | Decision 7 |
| v2, duplicate member; member names | A duplicate is rejected by default. Names match case-sensitively. | Decision 8 |
| v2, `null` into a field that is not a pointer | The zero value, and no error. | Request types record presence |
| v2, `int64` from `1.5`, `1.0`, `1e3` and `"5"` | Rejected. A negative number and 9007199254740993 are accepted. | Decision 8: the range is validated |
| v2, default form of `time.Time` | `2026-12-26T16:29:03.250999999-05:00`: local offset and nanoseconds. | Decision 3: a fixed layout |
| `time.Parse(time.RFC3339, s)` | Accepts an offset. Rejects a missing zone. | Decision 3 |
| `git init --object-format=sha256` | `git rev-parse HEAD` prints 64 characters. | A commit id is 40 characters; such a repository is refused |

## Decision

The rules, with every limit and example, are section 3 of
[`tasks/wire-contract-v1/spec.md`](../../tasks/wire-contract-v1/spec.md). In short:

1. **Ids.** An id is a type prefix, an underscore and a UUID version 7, for example
   `task_01a2b32f-2d92-7000-8000-000000000002`. Only the server makes ids. A client treats one as opaque.
2. **One generator.** Every id of a daemon comes from one generator built from the injected clock, a source
   of random bytes and a marker flag. It writes the version 7 layout itself: 48 bits of Unix milliseconds, a
   12-bit counter that keeps the order inside one millisecond, and 62 random bits. `uuid.NewV7()` is not
   called. In simulate mode the random source is seeded, and every id carries the marker `sim-` in front.
3. **Time.** A `Timestamp` is RFC 3339 in UTC with exactly three fraction digits and `Z`. Storage holds
   integer Unix milliseconds, and no query binds a `time.Time`. The server stamps every time; no request
   carries one. A client computes ages from the server time of the snapshot and the keep-alive.
4. **Money.** `MicroUSD` is an integer count of millionths of a dollar. Thresholds use integer arithmetic.
5. **Tokens.** Four cumulative classes: input, output, cache read, cache write.
6. **Null and arrays.** Every member is present in every response; unknown is `null`. No array is `null`.
7. **Enums and unknown members.** An enum is a string, and a client keeps a value it does not know. Operator
   requests are decoded strictly. Runner requests tolerate unknown members, except the guarded members of the
   two card requests.
8. **Encoding.** `encoding/json/v2` on every route. A number is a non-negative integer up to 2^53 - 1.

## Consequences

Easier: ids sort in creation order and name their type, so an id in the wrong field is a validation error.
Budget arithmetic is exact. A test with the manual clock gets ids it can predict, and a simulator run
repeats id for id.

Harder: the daemon owns an id generator where one library call would do: about 35 lines in the scratch
program, without locking, the prefix and the parser. Time is converted at every boundary. A request type
needs pointer fields to tell `null` from zero. The single generator, the counter and the marker are defaults
that wait for the owner; section 13 of the area spec says what changes otherwise.

Out of scope: the routes and the error envelope (`routes.md`, M0-11), the stream (ADR-0005), redaction and
the final text limits (ADR-0011), the seed of the simulator (ADR-0015), the column types (the store spec).

## Alternatives

- **Call `uuid.NewV7()`.** Rejected: it has no parameter, so ids could not follow the manual clock or repeat
  from a seed (M0-20, M0-34). Calling it in live mode only would leave the live path without such a test.
- **UUID version 4, a bare UUID, or integer row ids.** Rejected: version 4 does not sort by creation, a bare
  UUID parses in a field of another type, and an integer names another entity in the simulate database.
- **A third-party id library, such as a ULID package.** Rejected: a dependency that needs approval, for a
  layout the standard `uuid.UUID` type already prints and parses.
- **A `simulated` flag on entities in place of the id marker.** Rejected: an id is copied into logs and bug
  reports without its entity. Review V3-21 proposes the `sim-` prefix.
- **Unix milliseconds, or the default v2 form of `time.Time`, on the wire.** Rejected: the first is unreadable
  in logs, and the review recommends RFC 3339. The second carries the host offset and does not sort as text.
- **Floating-point dollars, decimal strings, or integer cents.** Rejected: floating-point sums drift (V2-14);
  a decimal string needs a decimal type on both sides; cents cannot carry a report of less than a cent.
- **Optional members and nullable arrays.** Rejected: each gives two ways to say "nothing", which Go and
  TypeScript must then agree on field by field (V2-11, V2-09).
