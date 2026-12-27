# M0-50 · Close the gaps of the redaction rules

Risk: high. Secrets handling: the rules decide what reaches the database, the logs and the screen. A rule that misses stores a
credential. A rule that is too broad destroys text for good, because the original is kept nowhere.

Branch: `feat/redaction-rules`, created from `develop` at `468d9c4`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/redaction-rules` and nothing else.

Approval: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area specs under the owner's standing approval of
2026-12-26, not in the owner's own words. It names their commit: as on `develop` at `0800fa5`, last changed in `1282665`. The
area spec of this task is `tasks/security-baseline/spec.md`, section 9. This task changes rules that were approved there. The
owner was told so on 2026-12-27 and has not answered. The spec of this task is [`spec.md`](spec.md).

## Goal

The rules of section 9 hide the forms of a secret that the review and the verification of M0-27 found open, and the corpus and
`internal/redact` follow the changed rules, so that M0-32, the first task that stores text, stores none of them.

## Scope

The points under "For the security baseline" in `tasks/M0-27/todo.md`:

1. Values in escaped quotes, and an unquoted value that ends at a backslash (R-3).
2. Strings in an array under a secret-like member name (R-4).
3. A match that takes the name or the quote of the next assignment (R-5): text only.
4. The shortcut `lastName` (R-8): text only.
5. The two further forms that the verification found.

Also the prefixes `ABIA` and `ACCA`, and new measurements of the passes and of the time.

## Out of scope

- Tokens of vendors that are not in the approved list, and a rule by entropy.
- Chunked input: M3-08. Calling the filter: M0-32, M1-10, M1-11, M1-28, M2-48.
- The class of each field: section 10 of the security baseline.
- Every other area spec, `README.md`, `AGENTS.md`, `CLAUDE.md`, `.claude/` and `tasks/v1-plan/`.

## Plan

- [x] Read the brief, the card, section 9, the gate record, the notes of M0-27 and M0-49, the probes
- [x] Record the branch and `git status`; write this file
- [x] Spec, committed alone
- [x] The rules in the security baseline, in a commit of their own
- [x] Corpus and tests; red run; commit
- [x] Code; green run; commit
- [x] Compare old and new rules on at least 1,000,000 built texts; compare with and without the shortcuts
- [x] Break each rule on purpose in a copy
- [x] Measure passes and time; write the numbers into sections 9.2, 9.3, 9.6 and 9.7
- [x] Fuzz both targets for 60 seconds; project checks

## Acceptance criteria

The criteria of `spec.md`, section 7, which has the test or the check of each. One is met with an exception: not every text
that was tried settles within five passes. See "Passes" below.

## Assumptions

None confirmed by the owner. They are in `spec.md`, section 3.4.

## Red and green

All by the implementer on 2026-12-27, with Go 1.27.

| Run | Result |
|---|---|
| `go test -count=1 ./internal/redact/` at `259f2bc`: the new tests, the old code | exit 1. 12 tests fail on their assertions, and with them 31 seeds of `FuzzRedact` and 24 of `FuzzJSON`. Typical line: `report = {Counts:map[] RanOut:false}, want the counts map[assignment:1]` |
| The same at `53679c0`: the code | exit 0, 100 % of the statements covered |
| The same at `8e761b1`: more cases, one of them for a fault that a broken copy brought up | exit 1: `should_redact_value_when_quotes_are_escaped`, `report = {Counts:map[assignment:2] RanOut:false}, want the counts map[assignment:1]` |
| The same at `6a0daee`: the fix | exit 0, 100 % |

The 12 tests of the first run:

- New: `should_redact_value_when_quotes_are_escaped`, `should_change_only_the_value_when_a_document_is_encoded_again`,
  `should_redact_the_whole_value_when_it_holds_an_escaped_quote`, `should_keep_the_backslashes_when_they_belong_to_a_quote`,
  `should_redact_every_string_when_an_array_stands_under_a_secret_like_name`,
  `should_redact_the_front_of_a_value_when_a_token_stands_inside_it`,
  `should_keep_an_assignment_hidden_when_a_new_row_could_take_its_name`
- Older ones that read the longer corpus: `should_have_a_positive_and_a_negative_case_when_a_kind_is_in_the_list`
  (`the list has 14 patterns, want the 16 of the area spec`),
  `should_redact_each_pattern_family_when_secret_appears_inside_a_json_string`,
  `should_report_counts_by_kind_when_several_secrets_are_redacted`,
  `should_give_identical_results_when_one_redactor_is_used_from_many_goroutines`,
  `should_give_identical_results_when_one_redactor_walks_for_many_goroutines`

Two new tests say that something stays, so they pass on the old code: `should_keep_harmless_text_when_quotes_are_escaped` and
`should_keep_strings_when_the_name_of_an_array_is_harmless_or_typed`. In a copy whose filter returns the marker for every
text, both fail.

## Tests that pinned the old behaviour

- `should_redact_value_when_json_member_name_is_secret_like` had a line that let `["two words"]` under a `token` array stay.
  The line is gone. The new test for arrays has the opposite.
- The count of the patterns in `corpus_test.go` is 16 where it was 14.

No other test changed what it expects. `shortcut_test.go` follows the two new fields of a rule.

## Checks

| Check | Result |
|---|---|
| `make ci`, `make test-nocgo` | exit 0 each |
| `go test -race -count=1 ./internal/redact` | exit 0, 19.8 s |
| `FuzzRedact`, `FuzzJSON`, 60 s each | exit 0, 16,461 and 116,385 executions. The code of `develop` came to 30,006 for the first on the same busy machine. That target also runs the filter without its shortcuts. |
| Old rules against new, 1,200,000 built texts | No character that the old rules replace is kept, except backslashes in front of a quote. A second filtering changes and counts nothing. With and without the shortcuts: the same text and the same result about the passes. 0 faults. |
| Old walker against new, 300,000 built JSON documents | Valid JSON, numbers and shape unchanged, a second walk changes nothing. 0 faults. |
| The patterns in the table of section 9.4 against the code | All 16 are the same, by a program that reads the table |
| A second filter against the code: the verifier of M0-27 wrote it from the words of section 9, the implementer added the new rules to it | 200,000 built texts, 0 differ |
| The probes of the review and the verification of M0-27 | Every form of points 1 and 2 is replaced and counted, except the members of an object and the pair of `name` and `value` (spec, 3.3) |
| 85 changes to the new code, each made on purpose in a copy | 82 make a test fail. 3 change no result, see below. |
| Search for token-shaped text and machine paths in the changed files | nothing found |

The first run of the changes found 22 that no test noticed. The cases of `8e761b1` catch 19 of them (its message says 20).
The three that remain:

- The mark "runs last" of the last row: the row in front of it has the mark too and ends the pass already.
- `\b` in front of the name: the name takes in every character of a word in front of it, so the value is the same.
- The name that an object in an array would take over: each member sets its own name before its value is read.

## Passes

| Built texts | Passes that replace something, at most | Run out |
|---|---|---|
| 2,205,000 with two forms in one another | 3 | none |
| 999,996 with three to six forms | 5 | 3 |
| 1,200,000 of the comparison, those of family C left out | not counted | 2 |

With the old rules none of these run out. A text that runs out becomes the marker as a whole, so nothing is shown, and more
than needed is hidden. The limit stays at 5: section 9.3 of the area spec has the reason.

## Time

In sections 9.2 and 9.7. In short: one pass over 1 MiB went from 1.6 to 1.9 s, the slowest text of 131072 bytes from 2.1 to
2.5 s, and the slowest payload of 26 MiB from 2.1 to 2.8 s. On a busy machine all of them can take twice as long.

## Harmless text that is newly hidden

What the new rules hide and the old ones kept. Real text to compare with: 11,270 files of the Go source tree, each line
filtered as it is, as a JSON string and as a JSON string in a JSON string. Of about 3.2 million lines, 1, 55 and 62 lose more
than before. The one in plain text is a password. Of the encoded ones the old rules hide 53 and 60 when the line is not
encoded. The two that remain in each are the same password and one line of harmless code, the fifth form below.

| Form | Example in words |
|---|---|
| The type or the example value in an escaped schema | `\"token\": \"string\"`: the word `string` is hidden. As plain JSON the old rules hide it too. |
| A word with a digit in front of an escape that is written as two characters | `token: version2beta\n`, with the backslash and the `n`: the word is hidden |
| A string of 6 characters or more in an array whose member name is secret-like | `"next_token": [["page two"]]`: `page two` is hidden |
| Text behind a quoted value that ends with one backslash | `password="C:\dir one\" and more text "x"`: `and more text` goes with the path |
| Text behind a string that ends with a name and a colon or an equals sign, if all of it stands in another string | `println(\"previous token:\", err.Error(), \"next\")`: the code between the two strings is hidden. A comma or a bracket alone stays. |
| A path or a second name glued to the front of a value that is hidden already | `token: v1beta2/PASSWORD=` and a value: `v1beta2/PASSWORD=` is hidden with it |

A person who approves a call sees the marker in these places. Typed fields are never touched.

## Size

| Files | Added | Removed |
|---|---|---|
| Production code: `patterns.go`, `redact.go`, `json.go` | 134 | 15 |
| Tests: four files, one of them new | 248 | 6 |
| Markdown: `tasks/security-baseline/spec.md`, `tasks/M0-50/spec.md`, this file | about 520 | 42 |

## Deviations

1. The card names sections 9.2, 9.4, 9.5, 9.7 and 9.8. Sections 9.3 and 9.6, the list of tasks in section 2 and the test
   names in section 14 changed too, because they repeat the rules or the numbers.
2. The card estimates 60 lines of production code. It took 149 changed lines, because the end of a value in escaped quotes
   depends on the number of backslashes, and Go's patterns cannot count. The limit is 400. With tests and Markdown the change
   is over 400 lines.
3. The new rules are two rows that run last. The old rows did not get wider patterns: a wider one could take the name of an
   assignment that the old rules find.
4. "A backslash ends an unquoted value" holds after a name in small letters only. After a name in capitals or a flag the value
   runs on, as approved, because ending it there would show text that is hidden today.
5. 5 built texts out of 4.4 million, texts of family C left out, do not settle within five passes ("Passes" above).
6. That the time does not grow with the square of the length is measured and not a unit test. A test would have to compare
   times, and would fail on a busy machine.

## For other tasks

- M2-39 and M2-44: the slowest payload takes about 2.8 s, 3.1 s by calculation, and up to twice that on a busy machine. The
  first answer of M2-44 starts with 2 s.
- M0-15: a patch of 1 MiB costs 1.9 s without a match and up to 18.5 s.
- The old numbers still stand in `docs/adr/0011-redaction-guarantee-and-decoding-policy.md` (1.6 s for one pass over 1 MiB)
  and in the cards of M1 and M2 in `tasks/v1-plan/`, which this task may not change.
- M2-42: an array under a secret-like name loses its strings. A typed name covers them.

## Last verified state

`db76a1e`, by the implementer on 2026-12-27. `make ci` and `make test-nocgo` ran at `6f3a92a`; after it only sentences of the
area spec changed. No independent review and no verification has read this branch.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification
  until Fable is available again on 2027-01-01.
- The owner has not answered to the change of approved rules. The rules only hide more. If the owner wants the old ones,
  revert the commits of this branch.
- `ABIA` and `ACCA`: open until someone reads the issuer's page about them. Section 9.8 says so.
- A value that a shell puts together from both kinds of quotes (a single, a double, a single, a double and a single one)
  stays. Section 9.8 names it. A rule for it was not asked for.

## Next action

An independent review of the branch against `spec.md` and section 9 of the area spec, then the verification. Findings go into
this file.
