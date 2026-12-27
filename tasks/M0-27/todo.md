# M0-27 · Implement the redaction package with its corpus

Risk: high. Secrets handling: a pattern that misses stores a credential, and a pattern that is too broad rewrites text
for good, because the original is kept nowhere. A SHA or an id that is rewritten would also defeat the pinning of the
merge gate (finding V1-21).

Branch: `feat/redaction`, created from `develop` at `cf6c0ce`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/redaction` and nothing else.

Approval: the record of gate M0-18 in `tasks/v1-plan/todo.md` (as on `develop` at `cf6c0ce`) opens this task. It approves
the area specs under the owner's standing approval of 2026-12-26, not in the owner's own words, and names their commit:
as on `develop` at `0800fa5`, last changed in `1282665`. The area spec of this task is
`tasks/security-baseline/spec.md`, section 9. The spec of this task is `tasks/M0-27/spec.md`.

## Goal

`internal/redact` gives every sink one filter with an explicit, tested pattern list and a JSON walker that keeps the
structure, so that secrets in agent-supplied text are replaced before anything is stored, streamed or logged, while
SHAs, ids and ordinary words pass unchanged.

## Scope

- `internal/redact`: the pattern list, the passes, the report, the JSON walker and the bounded walk of a tool input.
- Its corpus, unit tests and fuzz target. Every token-shaped text is put together at run time.

## Out of scope

- Calling the filter: M0-32 (ingest), M1-10 (audit rows), M1-11 (logs), M1-28 (patches), M2-48 (tool input).
- The class of each field: section 10 of the security baseline, applied by M0-32 and M1-09.
- Chunked input: M3-08. Tokens of other vendors and an entropy rule: not in the approved list.
- `AGENTS.md`, `CLAUDE.md`, `.claude/`, `README.md`, `tasks/v1-plan/` and `tasks/security-baseline/`.

## Plan

- [x] Read the brief, the card, section 9 of the security baseline, the gate record
- [x] Record the branch and `git status`; write this file
- [x] Spec, committed alone (`b6f96a2`)
- [x] Stub, corpus and tests; red run
- [x] Patterns, passes, walker, bounded walk; green run
- [x] Fuzz run of 60 seconds; the corpus test with a case removed; the scan for literals
- [x] Compare with two other implementations; break rules on purpose
- [x] Project checks and notes

## Acceptance criteria

The 19 criteria of `tasks/M0-27/spec.md`, section 8, which has the test of each. Criterion 18, the package comment, is
for the reviewer to read. The others have a run below.

## Assumptions

None is confirmed by the owner. They are in `tasks/M0-27/spec.md`, section 5, "Choices of this task".

## Red run

Go 1.27.5 on linux/amd64. `go test -count=1 ./internal/redact/` against a stub that compiles and returns its input,
exit 1. 34 of the 38 named tests and all 54 seeds of `FuzzRedact` failed on their assertions. For example:

- `should_redact_multi_line_private_key_block_when_embedded_in_tool_output`: `the filtered text of 295 bytes is not the
  expected one of 69 bytes`
- `should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long`: `truncated false, counts map[], want true and
  map[sk_key:2]`
- `should_judge_a_chain_of_names_once_when_no_value_is_replaced`: `0 values judged and 0 replaced, want 1 and 0`

The other four say that something stays, so a stub that changes nothing passes them:
`should_not_redact_when_text_only_resembles_a_prefix`, `should_change_nothing_when_a_filtered_document_is_walked_again`,
`should_keep_command_substitution_visible_when_it_is_assigned_to_a_secret_like_name` and
`should_equal_the_unbounded_walk_when_a_tool_input_is_small`. They failed against a second stub, which returns the
marker for every text and puts a space in front of every document. For example: `the filtered text of 10 bytes is not the
expected one of 40 bytes`.

Three tests were added after the code, when changes to it went unnoticed (see "Rules broken on purpose"):
`should_replace_the_secret_when_it_has_just_what_the_pattern_asks_for`,
`should_leave_the_text_when_one_part_of_the_pattern_is_missing` and
`should_find_the_name_when_it_has_another_form_of_its_letters`. They were green from the start; each fails against the
changes that it was written for.

## Green run

- `go test -count=1 ./internal/redact/`, exit 0, and `go test -race -count=1 ./internal/redact/...`, exit 0. Every
  statement is covered.
- `go test -fuzz=FuzzRedact -fuzztime=60s ./internal/redact/`, exit 0: `elapsed: 1m1s, execs: 47475`, `PASS`. Go spends
  much of such a run on making new inputs shorter, and counts no executions meanwhile.
- The same for 300 seconds with `-fuzzminimizetime=10x`, exit 0: `elapsed: 5m0s, execs: 969116`, `PASS`. No failing
  input was saved.

Each fuzzed text is filtered as a text and in a document, twice each, and compared with a filter without the shortcuts.

## Other checks

- The corpus test, in a copy: without the positive case of `jwt` it fails with `kind jwt: positive case false, negative
  case true, want both`, and it also fails when the negative case is removed.
- The scan of the card for token-shaped literals prints nothing.
- `go list -deps ./internal/redact` names the standard library and this package. No dependency is added.
- In a scratch program: the 14 patterns, their kinds and their order are the rows of the table in section 9.4, read from
  the file, and the name list is the one there. 60,000 built texts gave the text and the counts of the two programs that
  M0-14 and its verifier wrote for section 9. 15,000 built tool inputs, 297 of them cut, gave the copy of the walker of
  M0-14. One difference was seen before and taken out of the comparison: that walker writes a carriage return as `\r`,
  this one as `\u000d`, as the text of section 9.5 says.
- Cost at 131072 bytes, 33 shapes of text: none took more than the 2.1 s of section 9.2. The slowest took 1.8 s: URLs with a
  password of one character, then passes that run out. A tool input of 26 MiB took at most 0.45 s, for an array of numbers:
  the walker reads the rest of the document behind the bound, to find out whether it is malformed.

### The patterns against the documents of the issuers

Section 15 of the security baseline leaves this to M0-27. Read on 2026-12-27; no real token was used.

| Kind | Source | Result |
| --- | --- | --- |
| `github_token` | GitHub Docs, "About authentication to GitHub"; GitHub blog, "Behind GitHub's new authentication token formats" | The six prefixes are the ones in the list. The form `ghs_APPID_JWT` is in the corpus. The random part is Base62, in tokens of 40 characters. The number of characters behind `github_pat_` is in neither text. |
| `aws_access_key_id` | IAM User Guide, "IAM identifiers" | `AKIA` and `ASIA` are the prefixes of access keys. The table there also has `ABIA` (STS service bearer token) and `ACCA` (context-specific credential). They are not in the approved list, so they stay. |
| `sk_key` and the others | not opened | Still unverified |

### Rules broken on purpose

A script outside the repository made one change at a time in a copy: 143 changes to the patterns, the search, the passes,
the walker and the limits. The first round found 35 that no test noticed, most of them lengths and character classes, and
two that showed code without an effect, which was removed. The tests named above, and more cases in the older ones, now
catch them. In the last round 138 fail a test, one does not compile, and four pass because they change no result:

- the search goes on one character earlier, at the `=` in front of the last name;
- behind a marker that stays, the search goes on at its end, not at its start: no match begins inside it;
- an object under a typed name starts as typed: each name in it sets that anew;
- the window for a marker at the cut is one character wider: a marker that begins at the cut is not inside it.

The unchanged control passed.

### Project checks

All exit 0: `gofmt -l cmd internal tools` (prints nothing), `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`,
`make fmt-check`, `make vet`, `make test`, `make test-nocgo`.

## Deviations

1. Size. The four non-test files have 569 lines, 380 without comments and blank lines. The limit is 400 lines of
   production code and the card names the walker as the split point. It was not split: M0-32 needs both parts, the fuzz
   target tests both, and the count without comments is under the limit. The card estimates 245. Not counted: 991 lines of
   tests, and the Markdown of this folder.
2. A shortcut that section 9.2 of the security baseline does not name: after an unquoted value that stays, the search goes
   on at the last name in it. Without it `token=` repeated to 32 KiB took 5 to 6 s, four times as long for each doubling;
   with it 131072 bytes take 0.15 s. Text and counts are the same (criterion 15).
3. Under the race detector some tests take longer than 100 ms, the longest 0.7 s, because the limit of 131072 bytes is
   tested at its real size. Without it none does.
4. In the fuzz target a line feed stands between the fuzzed text and an assignment, not any separator. The reason is the
   first point of the next section.

## For the security baseline

Found here, not changed there:

1. Section 9.8 lists the case that a match in front of a value took its opening quote. A match can also take the name. In
   `TOKEN=x,api_key: ` and a value, the first pattern for assignments takes `x,api_key:` as the value of `TOKEN`, and the
   value of `api_key` stays.
2. Section 9.5 replaces a string value directly under a secret-like member name. The strings of an array or an object under
   such a name are only filtered as text, so `{"api_key": ["..."]}` keeps a value without a known shape. Section 9.8 does not
   say so.
3. Section 9.2 calls 2.1 s the slowest text found. With the search of section 9.3 taken word for word that is not so
   (deviation 2).
4. The prefixes `ABIA` and `ACCA` (table above).

## For the tasks that use the package

- M1-11: the rule for member names and the cut at 131072 bytes are here, unexported (`member`, `cut`, `maxRead`, `maxTail`).
  Export what the log handler needs, so that there is one copy of the rule.
- M1-09: `isRefused` has the characters of section 12.2, unexported.
- M1-28: `Report.Counts[KindPrivateKey]` and `Report.RanOut` say when to withhold a patch. The check for an end line alone is
  not here.
- M2-42: a typed name covers a string and the strings of an array, not the members of an object.
- M2-48: `ToolInput` takes the raw input. The hash is taken before, by the caller.

## Resuming From Here

- Last verified state: 2026-12-27, branch `feat/redaction`, on top of `b6f96a2`. The author ran every check above on the
  committed code. An independent review and a verification follow; the fixer or the orchestrating session records their
  results here. Nothing is pushed.
- Open decisions:
  - Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
  - The four points under "For the security baseline" are for the next change of that document. None blocks a task.
- Next action: the independent review of `git diff develop...feat/redaction`.
