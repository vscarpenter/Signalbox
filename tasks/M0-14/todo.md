# M0-14 · Draft the security baseline area spec

Task notes and hand-off record. The deliverables are `tasks/security-baseline/spec.md`,
`docs/adr/0010-loopback-threat-model-and-operator-session.md` and
`docs/adr/0011-redaction-guarantee-and-decoding-policy.md`, with small corrections to
`tasks/wire-contract-v1/spec.md`, each in a commit of its own.

## Risk

Routine. Reason: documentation only. No code, schema, dependency, CI file or settings file changes. The spec sets the floor
for authentication, secrets handling and redaction. It binds nothing until the owner approves it at gate M0-18, and the
high-risk tasks that build on it (M0-27, M0-29, M0-32, M1-04, M2-03 to M2-05, M2-07) start after that gate.

## Branch and git status recorded before editing

- Worktree: `.claude/worktrees/M0-14` (a linked worktree of the repository).
- Branch: `docs/spec-security-baseline`, cut from `develop` at `d9ffdbe`.
- `git status --short --branch` printed `## docs/spec-security-baseline` and nothing else (clean), on 2026-12-26.

## Goal

Write one document that says what Signalbox defends against and what it never claims, which checks a request must pass, how
the operator session and the local socket work, and how text is redacted, decoded and limited. The redaction package
(M0-27), the middleware (M0-29), ingest (M0-32), the decoders (M1-04) and the session and socket work of M2 build on it.

## Scope

1. `tasks/security-baseline/spec.md`: scope, acceptance criteria, verification steps and the tasks it covers; the threat
   model and the never-claim list; the access classes; the request floor; the operator session; the socket; the ingest
   credential; the redaction guarantee, the pattern families and the class of every string field; the decoding policy; the
   limits on text; the defaults for the owner; the open decisions.
2. ADR-0010 and ADR-0011, both `Proposed`, for gate M0-18.
3. Corrections to `tasks/wire-contract-v1/spec.md`, only for the link rule, the numbers of its section 3.9 and the stored
   tool input of a pinned call.

## Out of scope

- The route table and the error codes (M0-11), the fields (M0-10), the file modes of the data directory (M0-13), the
  environment of subprocesses and git safety (M0-15).
- Go code: M0-27, M0-29, M1-04, M2-03, M2-04, M2-05.
- LAN mode, `--lan`, `--bind`, bearer tokens and scopes (M3-05). The tool-risk policy (M2-01, M2-47). The wording an operator
  reads (M2-66).
- `tasks/wire-contract-v1/routes.md`, `stream.md` and `lifecycle.md`: what this spec needs from them stands under its open
  decisions, with the text.
- The plan (`tasks/v1-plan/`), `AGENTS.md`, `CLAUDE.md`, `.claude/`, the index of `docs/adr/README.md`.

## Plan

- [x] Read the card, the brief, the wire contract, the plan sections it cites and the cards of the tasks that use the spec.
- [x] Write these notes.
- [x] Write the check script in the session's scratch directory and see it fail.
- [x] Check the statements about the Go standard library with small programs.
- [x] Write the spec and the two records.
- [x] Correct `tasks/wire-contract-v1/spec.md`, run its checks after each correction, commit each alone.
- [x] Run the check script, the commands of the card, the record checks, the checks of the wire contract and the Go checks.
- [x] Commit, and write the review material.

## Acceptance criteria

1. The spec opens with scope, acceptance criteria, verification steps and the covered tasks.
2. Every access class of `routes.md` has its checks, and every refusal has a code from the table of `routes.md`.
3. The never-claim list has every item the card names, the runtime limits included.
4. The request floor states the hosts, the fetch metadata and `Origin` rules, the content type, the headers, the order and
   the one development exception, and why `http.CrossOriginProtection` alone is not enough.
5. The operator session, the socket and the ingest credential are exact enough to build M2-03, M2-04 and M2-06 from.
6. Every string field of the wire contract has a class, compared field by field with the type tables.
7. Every pattern family has a binding pattern, a construction rule as its positive example and a negative example. The three
   forms of finding V1-21 are in the list or named as a gap.
8. The decoding policy and the body limit are stated per sender class, checked against the local toolchain.
9. The limits on agent-authored text, the list of refused code points and the link rule are stated, and agree with
   section 3.9 of `tasks/wire-contract-v1/spec.md`.
10. `--lan` and `--bind` are rejected in V1.
11. Each unverified statement says so and names the task that settles it.
12. Every default stands in one table with its source and what changes otherwise.
13. No token-shaped literal stands in any file or commit message of this task.
14. ADR-0010 and ADR-0011 pass the four checks of `docs/adr/README.md`.
15. The checks of the wire contract documents still pass, and the diff holds no Go or TypeScript file.

## Assumptions

- The defaults of the owner decisions hold: D-04 (a), LAN mode is not in V1, and D-09 (a), a cooperative agent, the request
  floor from the first endpoint, the operator session on every bind from M2, decoding per sender, an explicit pattern list.
- A choice that the plan, the review and the product spec leave open is made in the spec and listed there as a default, for
  the owner to approve or change at gate M0-18.
- Since this branch was cut, two more area specs were merged on the local branch `develop`: that of M0-13 (the store) as
  `dab204b` on 2026-12-26 and that of M0-15 (the collectors) as `4e02977` on 2026-12-27. The branch is not rebased, so it holds
  neither text; the spec names their paths and does not depend on them. The verifier of round 3 compared the baseline with the
  store spec: socket name, session file, file modes, actor and channel of an audit row, and the table for the ingest
  credential. It found no contradiction. Nobody has compared the baseline with the collectors spec yet. A read across all area
  specs follows this task.

## The checks

A Python script in the session's scratch directory reads the spec, the two records, the wire contract and the plan. It is not
in the repository. It had 27 checks before the review and has 39 now (section Review). The ones the orchestrating session
asked for:

| Asked for | What the script does |
|---|---|
| Every access class of `routes.md` has its checks | Reads the class names from `routes.md`, wants one filled row for each |
| Every string field of the wire contract has a class | Reads all 136 fields of type `string` or `string[]` from the type tables and compares type and field by name, in both directions, without duplicates; recounts the totals of the text |
| Each pattern family has a positive and a negative example | Wants both cells for all nine kinds. The patterns, with the name lists put in, have to be the ones the scratch program ran, character for character |
| The never-claim list covers the items of the card | Wants a phrase for each item, and the five runtime triggers |
| `--lan` and `--bind` are rejected | Wants the sentence in the section about the address |
| No token-shaped literal | Searches the spec, the records and these notes for the shapes of the pattern list; the shapes are put together at run time |

The others compare codes and statuses with `routes.md`, limits with section 3.9 of the contract, defaults and unverified
statements with their tables, every section, task, finding, decision and test name with its source, and the form of the text.

## Red run

2026-12-26 22:44 PST, before the spec, the records and the corrections of the contract existed: exit 1,
`3 of 27 checks pass; 136 string fields in the contract`. The three that passed (`no_literals`, `references`, `hygiene`) had
no text to look at yet. First messages: `a deliverable is missing`, then one failure for each of the other 23 checks.

While the text was written, seven details of the script were changed because the script was wrong and not the text: the name
placeholders of the patterns, the smallest size of a rule cell (`key`), a constant of the platform that is not an error code,
the spelling of `SessionLink.expiresAt`, the row of the contract that holds the link rule, a reference to an RFC, and the
line length (128 where 125 stood; `routes.md` has lines of 126).

The first form of the corrections of the contract cited section numbers of the new spec, and the checks of the contract refused
that (28 of 29). The corrections name headings instead.

## Green run

2026-12-26 22:54 PST, after the text was written, and again on the committed text: `27 of 27 checks pass; 136 string fields in the contract`.

A second script planted 30 faults, one at a time, in a copy of the documents. The first run caught 26. Of the four misses,
one fault was planted wrongly, and three checks were too weak (`lan`, `decoding`, `references`) and were made stricter.
Then: `30 of 30 planted faults caught`, and the real documents still passed 27 of 27.

| Check | Result |
|---|---|
| The commands of the card, with the search for literals extended to AWS key ids | The three files are listed; nothing else is printed |
| The four checks of `docs/adr/README.md` | Nothing is printed |
| The checks of `tasks/wire-contract-v1/spec.md`, after each of the two corrections | 29 of 29 |
| The checks of `routes.md` and `stream.md` | 21 of 21 |
| The checks of `lifecycle.md` | 15 of 15 |
| `gofmt -l cmd internal tools`, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, the build without cgo, and `make fmt-check vet test-unit test-integration test-nocgo` | All exit 0; `gofmt` prints nothing |

## What the scratch programs showed

go1.27.5, linux/amd64, `GOFLAGS=-mod=mod`, standard library only, listeners on `127.0.0.1` or on a socket in a temporary
directory. Section 11.2, 4.6, 7.1 and 9.4 of the spec use these.

- `encoding/json/v2` and `encoding/json/jsontext` build without a setting. `go env GOEXPERIMENT` is empty; the toolchain has the
  experiment on by default (`internal/buildcfg`). With `GOEXPERIMENT=nojsonv2` the build fails.
- v2 with `RejectUnknownMembers(true)` refuses an unknown, duplicate or wrong-case member, a second value, trailing text,
  invalid UTF-8 and a lone surrogate. It accepts white space at the end, a member that is `null`, and the body `null`. After an
  error the target can hold part of the body. The classic decoder with `DisallowUnknownFields` accepted a duplicate, a wrong case,
  trailing data and invalid UTF-8.
- `http.MaxBytesReader` passes a body of exactly the limit. Over it, `errors.As` finds the `*http.MaxBytesError` through v2.
- `http.CrossOriginProtection` passes a cross-site `GET`, a `POST` whose foreign `Origin` equals a foreign `Host`, a `POST` with
  neither header, and a `POST` with `Sec-Fetch-Site: same-origin` and a foreign `Origin`.
- A Unix socket gets its mode from the umask (0777 with umask 0). The peer's user comes from `syscall.GetsockoptUcred`. A path
  of 107 bytes works, one of 108 fails. For darwin the function is not in `syscall`; that was a build only, nothing ran there.
- The pattern list: 43 positive and 48 negative texts pass, each with a second pass; 54,763 dictionary words after "Basic", none
  replaced; 40 seconds of fuzzing without a failure.
- Not run: any browser, any other platform, any real token. The JSON walker of section 9.5 ran only after the review, as a
  scratch model (section Review).

## Deviations

- Links are `https` only. The card would allow `http` on loopback; the wire contract and the card of M2-07 do not.
- `Origin` is compared with its scheme. The card names host and port.
- Every answer under `/api` has a fourth header, `Cache-Control: no-store`. The card names three.
- The pattern list goes beyond the start list of the card: URL passwords, JSON web tokens, `Basic` and the prefix `ASIA`.
- The stored input of a pinned call needed no correction in `tasks/wire-contract-v1/spec.md`: its section 4.2 already says it.
- No line that a script writes was changed (section 5.3, section 15 and the counts line of that file).
- The stored answer of an idempotency key is not filtered. The card of M2-10 filters it (finding R-6).
- A patch is cut before the filter and a tool input after it, with a bound on what the filter reads (finding R-2).
- Section 3.9 of `tasks/wire-contract-v1/spec.md` has a third changed row, beside "Final numbers" and "Links": "Forbidden
  characters" (`61c01df`). "Direction-override characters" became "direction characters", with a pointer to the heading "Refused
  characters", because the list has all 12 characters of `Bidi_Control` and not only the overrides. Scope item 3 does not name it.
- The branch is larger than 400 lines: 1,534 insertions and 2 deletions at `335ae25`, 1,536 and 2 at `0cc16f2`
  (`git diff --shortstat develop...HEAD`), all Markdown, none generated or recorded: 0 lines of production code and 0 lines of
  tests. At `0cc16f2` the spec has 1,144 lines where the card estimates 610, ADR-0010 has 75 and ADR-0011 73 where it estimates
  140 for both, these notes have 241, and `tasks/wire-contract-v1/spec.md` gains 3 lines and loses 2. The commit after it changes
  these notes only and brings them to 279 lines. Reason: the plan counts production code toward the limit (D-01), and there is
  none. The spec is nearly twice the estimate because three parts are tables that later tasks copy from: the class of each of
  the 136 string fields (section 10, 135 lines), the patterns with their examples, limits and gaps (section 9, 209 lines), and
  the defaults, open decisions and hand-over (sections 14, 16 and 17, 106 lines). The first version had 1,012 lines (`5d4b8eb`);
  the fixes of the review added 192 and removed 62 (`5572c00`). Round 3 brings the branch to 1,662 insertions and 2 deletions
  at `650c31c`, and the spec to 1,230 lines, of which section 9 has 285.
- Three changes of round 3 go beyond its five findings, because a run showed that a sentence did not hold: the second look of
  the rule for member names (9.5), the sentence on the copy without the bound (9.7), and two gaps (9.8).

## Review

Four rounds: a review of the first version (R-1 to R-14), a verification of the whole branch (V-1 to V-3), a second
verification (V-4 to V-8) and a third (V-9 to V-12).

### Round 1: review

An independent reviewer examined the branch on 2026-12-26: no BLOCKING finding, 11 IMPORTANT, 3 NIT. All 14 were valid and are
fixed in the spec and, for R-1, R-2, R-3 and R-6, in the two records.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 | IMPORTANT | Fixed: 7.3, 9.2, 12.2 | Filter, then remove: a token with one of four characters at three of four places was stored whole. Remove, then filter: none |
| R-2 | IMPORTANT | Fixed: 9.2, 9.6, 9.7 | 4 MiB took 6.3 s. With the bound 0.26 s, and a payload of 26 MiB about 0.5 s in all |
| R-3 | IMPORTANT | Fixed: 2.5, 4.1, 4.2, 4.5 | `OPTIONS *` with a foreign host: 200 without the floor; with the option set, 403 from the floor |
| R-4 | IMPORTANT | Fixed: 4.3 | The card of M2-09 has the wait route write the expiry as well as the delivery; the text names both |
| R-5 | IMPORTANT | Fixed: 9.2, 10.1, 10.4 | `routes.md` 5.1 and `internal/glob` read. `%q` escapes every refused character (run) |
| R-6 | IMPORTANT | Fixed: 9.2, 9.5 | The script finds the names with two classes: `agentId`, `label`, `reason` |
| R-7 | IMPORTANT | Fixed: 9.5, 9.6, 9.8 | 19 texts confirm the listed gaps; a JSON member with `$` is replaced now; the end line of a key withholds a patch |
| R-8 | IMPORTANT | Fixed: 5.2 | The values of `Actor` in the table are compared with the contract |
| R-9 | IMPORTANT | Fixed: 12.3 | The cards of M1-23 and M1-24 read |
| R-10 | IMPORTANT | Fixed: 5.1, 8, 16 | `routes.md` 2.2 read; the text for it is proposed |
| R-11 | IMPORTANT | Fixed: 11.1, 11.2, 16 | `null` decoded without an error, `[]` and a string without a member; the check of the first token refuses all |
| R-12 | NIT | Fixed: 9.2 | A URL password of one character is replaced |
| R-13 | NIT | Fixed: 12.2, 14 | Three marks, three rows |
| R-14 | NIT | Fixed: 8 | `HeartbeatRequest` in the contract read |

Runs for the review, 2026-12-26 PST:

| Run | Red | Green |
|---|---|---|
| Scratch tests of the rules (order, bound, half secrets, member names, patches, floor, top-level value) | 23:07, the rules as reviewed: six of the seven fail for the stated reason. The seventh, half secrets, needs the bound: with the bound and without rule 3 of section 9.7, five kinds of secret leave a part | 23:15: all pass |
| The script of this task, with 12 new checks | 23:18, the text as reviewed: 27 of 39 | 23:21: 39 of 39. 15 of 15 new planted faults are caught, and the 30 old ones |

Three things came out of the scratch model itself:

- My first model lost its output when the walker stopped early, so one test passed on an empty text. The test now asks for
  text that has to stay.
- With the tail of a cut value only dropped, nothing could be left of it. So the marker stands in its place.
- After `json.UnmarshalDecode` an empty body is `io.EOF` and no syntax error.

The bound holds for secrets of up to 4096 bytes; section 9.8 names the rest. The times are from one machine.

### Round 2: verification

An independent verifier examined the branch at `335ae25` and did not pass it: one BLOCKING finding, two NIT. All three were valid.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| V-1 | BLOCKING | Fixed: Deviations | The size stood nowhere in these notes. Measured again with `git diff --shortstat` and `--numstat`; the numbers of the finding are right |
| V-2 | NIT | Fixed: Deviations | `git show 61c01df` changes the row "Forbidden characters". The contract is right and stays |
| V-3 | NIT | Fixed: 9.8 (`0cc16f2`) | The scratch model with 13 kinds of long secret, each cut at five places. See below |

V-3 was wider than reported. Cut 5500 to 5503 bytes behind their start, six kinds leave 1404 to 1407 bytes: a password in double
quotes, in single quotes and in a URL, a JSON web token cut before its second dot, an unquoted value whose first digit stands
behind the cut, and `Basic` credentials at one of the four places, where the part is no valid base64. Seven leave nothing: a
token cut behind its second dot, an unquoted value with a digit, a shell assignment, a Bearer value, a `ghs_` token with dots, an
`sk-` key and a key block. Cut at 4090 bytes, none leaves anything. The rule of section 9.7 did not change.

| Run, 2026-12-26 PST | Red | Green |
|---|---|---|
| The script of this task; its check of the gaps now wants all of these kinds | 23:52, the text as verified: 38 of 39 | 23:52, the new text: 39 of 39 |

V-1 and V-2 concern these notes only and have no test.

### Round 3: second verification

Another independent verifier examined the branch at `73325a4` and did not pass it: one IMPORTANT finding, four NIT. All five
were valid.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| V-4 | IMPORTANT | Fixed: 9.1 to 9.7, 14, 17, ADR-0011 (`650c31c`) | "A second pass changes nothing" was false for six built texts. The pattern list now repeats, at most 5 times, and fails closed. Runs below |
| V-5 | NIT | Fixed: 16, 17 (`650c31c`) | The words of `inputTruncated` are proposed for the contract. An input of 39,014 bytes gave a cut copy of 65536 bytes (run) |
| V-6 | NIT | Fixed: 3.5 (`650c31c`) | Both places of `tasks/foundation-ci/spec.md` read: 8.2 has the refusal, 8.3 the message and exit 1 |
| V-7 | NIT | Fixed: Assumptions | `git log` on `develop`: `dab204b` and `4e02977` |
| V-8 | NIT | Fixed: 6.1, 9.4, 11.3 (`650c31c`) | Each row of section 15 now has its mark at the first place it names |

The orchestrating session chose for V-4 to make the sentence true and not to weaken it, because several sinks filter a text that
was filtered before. The owner sees that choice as a default (section 14 of the spec, row 9.3).

| Run, 2026-12-27 PST | Red | Green |
|---|---|---|
| The six forms of the finding, filtered twice | 00:43, one pass as in the reviewed text: the second filtering changes six of six, in the author's model and in the one of the verifier | 00:44, the list repeats: none of six; each needs three passes. The model of the verifier with the rule, 01:21: the same |
| A JSON document walked twice, with a member name that is secret-like | 01:08, the list repeats and the rule for names looks once: 9,872 of 50,000 documents change | 01:11, the rule looks at the filtered text too: 0 of 200,000 |
| The script of this task, with five new checks for V-4 to V-8 | 01:45, the text of `73325a4`: 39 of 44 | The new text and these notes: 44 of 44 |

How the number 5 was found:

- Every pair of 14 forms with a hole, with a choice of characters on each side: 16,134,720 texts, two passes that replace something at
  most. Three to six forms in one another at random: 6,000,000 texts, also two at most. 72 climbs of 60,000 steps each towards
  more passes: three at most.
- One construction has no end: short URLs and shell assignments in one another need one pass more for each 15 bytes, and 2000
  bytes ask for 133. So no number is enough for every text, and the case that the passes run out is a real one.
- It fails closed: the whole value becomes the marker, for a patch nothing is shown. 400,000 built texts, of which 49,267 ran
  out, and 60 seconds of fuzzing: the second filtering changed nothing and counted nothing, and each pass that replaced
  something left fewer bytes outside of markers, or as many and fewer markers. The marker alone and 199,999 texts of markers and
  words come back unchanged. The model of the verifier: 150,000 texts, 31,936 ran out, the same result.
- The corpus with the rule: 43 positive and 48 negative texts, 54,763 dictionary words, 90 seconds of fuzzing for a secret that
  stays: no failure. The tests of the rules from round 1, except the one of the request floor, which does not touch the filter
  and was not run, and those of the long secrets from round 2 pass without a change.

What the rule costs, on one core of the development machine; medians of three runs, the slower of two series where there were two:

| Text | Passes | 131072 bytes | 512 KiB | 1 MiB |
|---|---|---|---|---|
| Code without a match | 1 | 0.21 s | 0.77 s | 1.59 s |
| Code with one match | 2 | 0.45 s | 1.55 s | 3.12 s |
| Code with a text of family A | 3 | 0.64 s | 2.24 s | 4.75 s |
| Code and passes that run out | 5 | 1.04 s | 3.83 s | 7.85 s |
| URLs with a password of one character and passes that run out | 5 | 2.10 s | 7.42 s | 14.87 s |

- A payload of 26 MiB from the envelope to the stored copy: 0.52 s without a match, 0.75 s with one, 0.92 s with a text of family
  A, 1.24 s when the passes run out, 2.13 s for the last row of the table. The last one is over the 2 s that the card of M2-44
  starts with; the spec hands that to M2-39.
- Reading only the changed lines from the second pass on gave the same text, counts and passes for 200,000 texts, and 0.21 s for
  131072 bytes with a text of family A. The spec allows it to M0-27.
- The bound of section 9.7 holds. The sentence that the copy is the one without the bound did not hold for a long input: with
  passes that run out behind the bound the copies have 65536 and 24 bytes. The new sentence speaks of inputs up to the bound: 600
  of them, 584 with a cut copy, gave the same copy both ways.
- `maxPatchBytes` still bounds the work. One number was looked up in the collectors spec on `develop`: it sets 512 KiB. That is no
  comparison of the two documents.

Two gaps came up on the way, both older than the rule, and section 9.8 names them now: a quoted value of 3,214 bytes whose
filtered text is longer than 4096 bytes leaves its start at the bound; and a value in quotes stays if an unclosed quote in front
of it takes its opening quote.

### Round 4: third verification

A third independent verifier examined the branch at `7ddd759` on 2026-12-27 and passed it, with four NIT. All four were
valid.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| V-9 | NIT | Fixed: 9.3, 9.4, 9.5, 17 (`6c53865`) | The pattern table left three points open: where the search goes on after a value that is not replaced, the padding of `Basic` credentials, and the marker under a secret-like member name. The spec now states the reading of the reference filter, with four built texts for the corpus. Runs below |
| V-10 | NIT | Fixed: 16, 17 (`6c53865`) | The row `available` of `FilePatch` in the contract read: it names two cases, and section 9.6 has three more. New words are proposed. The question whether a person is told why a whole value is the marker is an open decision without a text |
| V-11 | NIT | Fixed: ADR-0011 (`6c53865`) | Two consequences are extended, and one pass over the list is a rejected alternative. The record has 78 lines |
| V-12 | NIT | No figure changed | The series behind the figures for 1 MiB (1.59, 3.12, 4.75 and 7.85 s) was not saved. Three later series on the same machine lie 2 to 6 percent lower: 1.519, 3.001, 4.511 and 7.458 s, the saved log of this task; 1.489, 3.065, 4.516 and 7.502 s, the same test run again by the verifier; 1.50, 2.99, 4.53 and 7.45 s, the verifier's own model. The figures of the spec err on the slow side and say "about" |

What the verifier reported, from its own runs:

- Its own model, read from the table of the spec: with one pass, a second pass replaces more in six of six forms. With
  the rule, each form takes three passes.
- 400,000 built texts, 3,496,500 texts of a pair matrix and 135 seconds of fuzzing: no text that a second filtering
  changes, and no text whose passes ran out and that is not the marker alone. No pair of table rows needs more than two
  replacing passes.
- The reference filter and its own model differ on 31 of 300,000 built texts. That is V-9.
- It ran the runs of this task again, with the same results. The checks gave 39 of 39 and 44 of 44. A trial of the merge
  with `develop` on scratch copies had no conflict.

The runs of this task for the four points:

| Run, 2026-12-27 PST | Red | Green |
|---|---|---|
| The two search texts and the padding, in the model of the verifier and in the reference filter | 03:26, the text as verified: both filters replace the last part when it stands alone. In the whole text the value stays in the model of the verifier, and the reference filter replaces it. A `Basic` credential of 18 characters with one padding character: replaced by the reference filter, not by strict decoding | 03:29, a copy of that model with the new words of 9.3 and 9.4: it replaces all of them too |
| 300,000 built texts in both | 03:29, the text as verified: 31 differ | 03:29, the copy with the new words: none differs |
| The four built texts, put together from the words of 9.4, on the reference filter | None: the filter did not change | 03:31: 20,000 texts for each of the first three, with other characters each time. Each has one replacement and takes two passes, and a second filtering changes nothing and counts nothing. The document comes back unchanged from two walks |
| Family C with four levels (section 16) | None | 03:31: 73 bytes, and the passes run out; three levels settle. As a string value of a tool input, alone or inside a longer one, it leaves the marker alone |
| The script of this task, with three new checks for V-9 to V-11 | 03:31, the text of `7ddd759`: 44 of 47 | The new text and these notes: 47 of 47 |
| The character behind an unquoted value: space, tab, line feed, form feed, vertical tab (see below) | 03:37, the text of `322d637`: the model of the verifier replaces the value in front of a form feed or a vertical tab, the reference filter does not | 03:37, a copy of that model with the new words: both agree for all five, and for each of the 256 code points up to U+00FF. 03:39: none of the 300,000 built texts differs |
| The script of this task, with one more check for that row | 03:37, the text of `322d637`: 47 of 48 | The new text and these notes: 48 of 48 |

The words for V-9 (search and padding) explain all 31 texts. The third point, the marker under a member name, concerns
the JSON walker, which that comparison does not run. V-12 concerns these notes only and has no test. With `6c53865` the
branch has 1,777 insertions and 2 deletions, and the spec has 1,257 lines.

One more point came up on the way, and the verifier did not report it. The last `assignment` row of section 9.4 said
that "white space" may follow the value. The reference filter takes a space, a tab, a carriage return and a line feed
only. The row now names these four, as every figure was run with them, and section 9.8 names the two characters that are
left out.

## Follow-ups

- The 21 tests marked "(new)" in the spec are not in the cards of M0-27, M0-29, M1-04, M1-09, M1-24, M1-28, M2-03, M2-04, M2-07
  and M2-10. Their task specs take them from section 17 of the spec.
- M2-10: its card filters the text of the stored answer; the spec does not (section 9.2). The task spec of M2-10 follows the
  spec once gate M0-18 has approved it.
- M0-15: the value of `maxPatchBytes`, with the cost of the filter in mind (section 9.6), and the outcome for a collected link
  that breaks the rule (section 12.3).
- M0-28: `http.Server.DisableGeneralOptionsHandler` is not in its card (section 4.2).
- The card of M2-05 names an unreadable session file as a case for the internal-error code, and the card of M2-03 says that no
  session is valid then. The spec follows M2-03 (its section 17).
- The six texts proposed for `routes.md` and the two for `tasks/wire-contract-v1/spec.md` need a hand of the
  orchestrating session or of M0-18.
- M0-27: the rule that the list repeats, with the families A, B and C in its corpus (section 9.3 and 9.4). Its card says
  "second pass" for what the spec calls a second filtering. The four built texts of section 9.4 go into its corpus too.
  They fix three points: where the search goes on after a match that is not replaced, the padding of a `Basic`
  credential, and the marker under a secret-like member name.
- M2-39 and M2-44: the deadline of the first answer has to leave room for the slowest filtering, 2.1 s here (section 9.7).
- M2-28 and M2-31: their views show the marker in a tool input. Whether they can tell a value whose passes ran out from
  a secret that was replaced hangs on the open decision of section 16.

## Last verified state

On 2026-12-27 at 03:40 PST, after round 4, on the text of the commit behind `322d637`, which holds these notes: 39 of 39
of the script of this task, 44 of 44 with the checks of round 3 and 48 of 48 with those of round 4; 29 of 29, 21 of 21
and 15 of 15 for the wire contract; nothing printed by the record checks and by the four commands of section 2.6 of the
spec, except the three file names of the first; no problem in the link check. Not run in this round: the Go checks of
the repository and the planted faults, because no Go file changed since they ran on 2026-12-26 at 23:54 PST.

## Open decisions

Section 14 of the spec has the 41 defaults for the owner, section 16 the open decisions with the proposed text. None blocks this
task. The default that round 3 added is the first one to look at:

- The pattern list repeats while a pass replaces something, at most 5 times; then the whole value is replaced, or the patch
  withheld (section 9.3). The other choice is one pass and a weaker promise: a second filtering can replace more. The choice was
  made by the orchestrating session, the number and the way it fails by this task.

Those that change another document:

1. `routes.md`: `SessionLink.expiresAt` always has a value (15 minutes).
2. `routes.md`: the trigger of `UNSUPPORTED_MEDIA_TYPE` names four methods.
3. `routes.md`: the caching header under `/api`.
4. `routes.md`: a call without a credential on two rows is judged at step 9.
5. `routes.md`: `INVALID_JSON` covers a body that is no object.
6. `routes.md`: what `net/http` answers itself, now run.
7. `tasks/wire-contract-v1/spec.md`: `inputTruncated` is true when the stored copy was cut, whatever the size of the input.
8. `tasks/wire-contract-v1/spec.md`: `FilePatch.available` is false also when the filter withholds the patch.

One is for the owner and has no proposed text (section 16): should a person be told why a whole value is the marker,
because its passes ran out or because it was a secret? A flag for it would be a new member of `EscalationRequest`, to be
decided before the contract is frozen (M1-05).

## Next action

The merge into `develop` by the orchestrating session, then the owner's decision at gate M0-18.
