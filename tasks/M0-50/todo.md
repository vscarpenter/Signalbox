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
- [x] Independent review; four findings
- [x] Fix them: spec, tests with a red run, code; compare, measure and break on purpose again
- [x] Independent verification; six findings, all taken up

## Acceptance criteria

The criteria of `spec.md`, section 7, which has the test or the check of each. One is met with an exception: not every text
that was tried settles within five passes. See "Passes" below.

## Assumptions

None confirmed by the owner. They are in `spec.md`, section 3.4.

## Red and green

On 2026-12-27, with Go 1.27. The first four by the implementer, the next three by the fixer, the last two by the second
fixer.

| Run | Result |
|---|---|
| `go test -count=1 ./internal/redact/` at `259f2bc`: the new tests, the old code | exit 1. 12 tests fail on their assertions, and with them 31 seeds of `FuzzRedact` and 24 of `FuzzJSON`. Typical line: `report = {Counts:map[] RanOut:false}, want the counts map[assignment:1]` |
| The same at `53679c0`: the code | exit 0, 100 % of the statements covered |
| The same at `8e761b1`: more cases, one of them for a fault that a broken copy brought up | exit 1: `should_redact_value_when_quotes_are_escaped`, `report = {Counts:map[assignment:2] RanOut:false}, want the counts map[assignment:1]` |
| The same at `6a0daee`: the fix | exit 0, 100 % |
| After the review, at `4242333`: the new tests, the code of `6244ad0` | exit 1. 11 tests fail on their assertions, and with them 4 seeds of `FuzzRedact` and 3 of `FuzzJSON`. Typical lines: `the filtered text of 10 bytes is not the expected one of 103 bytes`, `ran out true, error <nil>, want only the second line to be the marker` |
| `TestShellStrings` at `d6bc4eb`: one expected text corrected, one case more, still the code of `6244ad0` | exit 1: `the filtered text of 43 bytes is not the expected one of 22 bytes` |
| The whole package at `3e1bc11`: the code | exit 0, 100 % |
| After the verification, at `20cd097`: the new cases, the code of `3e1bc11` | exit 1, `should_keep_a_command_visible_when_it_stands_behind_a_value_that_ends_with_a_backslash`: `the filtered text of 22 bytes is not the expected one of 63 bytes` |
| The same at `bdbc0e7`: the code | exit 0, 100 % |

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

Two tests of the review pass before and after the code, because they prove a claim about the rules and not a change:
`should_match_no_line_feed_when_a_row_runs_on_single_lines` and
`should_give_the_same_text_and_counts_when_the_text_is_filtered_as_a_whole`.

## Tests that pinned the old behaviour

- `should_redact_value_when_json_member_name_is_secret_like` had a line that let `["two words"]` under a `token` array stay.
  The line is gone. The new test for arrays has the opposite.
- The count of the patterns in `corpus_test.go` is 16 where it was 14.

No other test changed what it expects. `shortcut_test.go` follows the two new fields of a rule.

## Checks

Before the review, by the implementer at `8e761b1` to `6f3a92a`:

| Check | Result |
|---|---|
| Old rules against new, 1,200,000 built texts | No character that the old rules replace is kept, except backslashes in front of a quote. 0 faults. |
| Old walker against new, 300,000 built JSON documents | Valid JSON, numbers and shape unchanged, a second walk changes nothing. 0 faults. |
| A second filter against the code: the verifier of M0-27 wrote it from the words of section 9, the implementer added the new rules to it | 200,000 built texts, 0 differ. It does not know the changes of the review. |
| The probes of the review and the verification of M0-27 | Every form of points 1 and 2 is replaced and counted, except the members of an object and the pair of `name` and `value` (spec, 3.3) |

After the review, by the fixer at `43e6b3a`. The code is the one of `3e1bc11`, where the comparisons and the measurements
ran; after it only tests and Markdown changed.

| Check | Result |
|---|---|
| `make ci`, `make test-nocgo` | exit 0 each |
| `go test -race -count=1 ./internal/redact/...` | exit 0, 10.9 s |
| `FuzzRedact`, `FuzzJSON`, 60 s each | exit 0, 12,976 and 123,215 executions. The first target also filters each text without the shortcuts, and as a whole. |
| Old rules against new, line by line against the whole text | "Review" below: 0 faults |
| The patterns in the table of section 9.4 against the code | All 16 are the same, by a program that reads the table |
| The reviewer's encoders: random values through `encoding/json`, `strconv.Quote` and shell quotes, up to three times | 0 letters of a value in one level of single quotes stay, whatever apostrophes it holds. What stays has the forms that section 9.8 names. |
| 120 changes to the code, each made on purpose in a copy: the 85 of the implementer, brought up to date, and 35 new ones | 114 make a test fail. 6 change no result, see below. |
| Search for token-shaped text and machine paths in the changed files | nothing found |

The first run of these changes found two that no test noticed: a search that goes on over a carriage return between single
quotes, and one that takes an apostrophe of a shell between escaped quotes for a part of the value. The cases of `6562314`
catch both. The six that remain change no result:

- The mark "runs last" of the last row: the row in front of it has the mark too and ends the pass already.
- `\b` in front of the name: the name takes in every character of a word in front of it, so the value is the same.
- The name that an object in an array would take over: each member sets its own name before its value is read.
- The row for key blocks in the lines as well, no second look at the words of a line, and no short way for a text without
  any of the words. These three only cost time.

## Passes

Each of these texts is one line, so the numbers are those of a line:

| Built texts | Passes that replace something, at most | Run out |
|---|---|---|
| 3,085,128 with two forms in one another | 3 | none |
| 1,000,000 with three to six forms | 5 | 2 |

A line that runs out becomes the marker, so nothing in it is shown, and more than needed is hidden. The lines beside it
stay. The limit stays at 5: section 9.3 of the area spec has the reason.

## Time

In sections 9.2, 9.6 and 9.7. In short:

- A text in one line takes as long as before the review: 0.2 s for 131072 bytes without a match, 2.2 s for the slowest one.
  1 MiB takes 2.0 and 16.8 s, a payload of 26 MiB 0.4 and 2.8 s.
- 1 MiB in lines of code took 1.9 to 6.8 s before the review and takes 0.03 s now. The 206 source and Markdown files of this
  repository went from 11.2 to 1.0 s. None got slower by more than a fifth. One seemed to, at 0.6 ms; measured again, in
  turns with the older code, it took 0.9 times as long.
- The time grows with the number of lines and not with its square: 40,000 lines of two letters took 0.02 s, 160,000 took
  0.08 s.

Measured by the fixer on 2026-12-27 as processor time of one thread, with no other program of this task running, while other
work used the machine: load average 2 to 10 on 12 cores for the numbers in the area spec.

## Review

An independent agent reviewed `6244ad0` on 2026-12-27 and found no blocking fault: three important points and one minor one.
The fixer reproduced each one with the reviewer's programs before changing anything. The orchestrating session decided what
to do about each.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: three lines that have nothing to do with each other use up the five passes, and the whole file becomes the marker | important | fixed: each line has passes of its own, and only a line that runs out becomes the marker | Red: `the filtered text of 10 bytes is not the expected one of 103 bytes`. Green: `should_settle_each_line_when_unrelated_lines_need_many_passes`, `should_replace_only_the_line_when_its_passes_run_out`. The proof is in section 9.3 of the area spec, "Lines", and below. |
| R-2: a value in single quotes that ends with a backslash hides a command substitution behind it | important | fixed: behind a `\'` in such a value the search stops at a `$` and a backtick. Section 9.8 says that other commands can still be hidden there. | Red and green: `should_keep_a_command_visible_when_it_stands_behind_a_value_that_ends_with_a_backslash` |
| R-3: four forms of a value in quotes stay, whole or in part, and section 9.8 does not name them | important | form 1, the apostrophe of a shell, fixed. Forms 2 to 4 are in section 9.8, and the sentence with `n + a` in 9.3 is limited to strings that escape the quote. | Red and green: four cases in the corpus and `should_redact_the_whole_value_when_a_shell_writes_an_apostrophe_in_it`. The examples of 9.8 were run. |
| R-4: two sentences about a backslash behind an unquoted value are not exact | minor | fixed in sections 9.4 and 9.8 | The reviewer's program gives what the sentences now say |

**Proof for R-1.** The session asked to stop if the reviewer's claim were false for a row. It holds for all 15:

- A program read the compiled patterns. Only `private_key` can match a line feed. Beside their match the others look at a
  word boundary only.
- No replacement makes a key block appear or disappear: a begin line cannot hold a bracket, and the marker has one at each
  end.
- 1,040,000 built texts of one to 30 lines, filtered line by line and as a whole, each with as many passes as it needs: the
  same text and the same counts, 0 differ. They have 16.3 million lines, 2,136,715 of them empty. 741,489 texts have parts
  of a key block, 260,067 have `\r\n`, 519,940 have no line feed at the end. With five passes 303,016 of them would run out
  as a whole, and 239,229 have a line that does.

**Never shown again.** The rules of `468d9c4` against the new ones, on 520,000 built texts and 104,000 JSON documents:
nothing that was hidden is shown, except backslashes in front of a quote. A second filtering changes and counts nothing.
Counted apart: the passes of the old rules ran out for 9,969 texts and for 3,451 strings in the documents. There the good
lines are kept now. What is kept of the texts was compared with what the old rules hide if they may use 400 passes: nothing
of that is shown.

**Harmless text.** The reviewer's list of project lines, filtered again in its four forms: 65,892 lines of this repository,
as they are, as a JSON string, as a JSON string in a JSON string and in shell quotes. Compared with `6244ad0` the fixes
change none of them. Nor do 3,112,928 lines of the Go source tree.

**A correction of a test.** The first commit of the tests expected that a command stays visible behind `\'` and then an
apostrophe of a shell. The next two commits took that back, because the shell is then inside a string again. That was wrong
inside double quotes, which none of the 340 commands had that bash read for it. The verification found it (V-1).

## Verification

An independent agent verified `9a06798` on 2026-12-27 and did not pass it: three important findings and three small ones. The
second fixer reproduced the first three with the verifier's programs. The orchestrating session decided to take up all six.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-1: a command behind an apostrophe of a shell is hidden, and a shell runs it inside double quotes | important | Form 1, behind a value that ends with a backslash, fixed. Forms 2 and 3, a `$()` between single quotes inside double quotes or a here-document, are in 9.3 and 9.8. The wrong sentences are corrected. | Red and green: `should_keep_a_command_visible_when_it_stands_behind_a_value_that_ends_with_a_backslash` |
| V-2: 9.8 names one way in which a command that runs is hidden, and there are more | important | Text: the three ways with examples | Each example was filtered |
| V-3: 9.8 leaves out usual forms of a secret in source code | important | Text: one item in 9.8. `spec.md` no longer says that 9.8 has them all. | Each example was filtered |
| V-4: a name in capitals with a space behind the equals sign | small | Text of 9.8 | `X_TOKEN= ` and nine letters stays |
| V-5: three commit subjects are too long | small | Deviation 9 | |
| V-6: deviation 1 names the wrong section | small | Deviation 1 corrected | |

**The fix of V-1 is longer than the finding says.** To drop `stops = inString` is not enough. The first pass then ends the
value in front of the apostrophe, the marker takes the place of the `\'`, and the next pass goes on over the command as
before. So the value ends at the last `\'` if a `$` or a backtick stops the search. Otherwise it ends as before: with the
`\'` in every case, the letters of `'a\'bcdefg\'\''` would stay.

**Checks at `bdbc0e7`**, by the second fixer. After it only these notes changed.

| Check | Result |
|---|---|
| `make ci`, `make test-nocgo` | exit 0 each |
| `FuzzRedact`, `FuzzJSON`, 60 s each | exit 0, 11,738 and 113,207 executions |
| The rules of `develop` at `8a858e4` against the new ones, with the verifier's programs | 299,998 built texts, 3,145,728 sequences of five pieces, 115,072 JSON documents and 22,120 cut key blocks: nothing that `develop` hides is shown, except backslashes in front of a quote. Where the passes of `develop` ran out, it was compared with what it hides in 400. A second filtering changes nothing. |
| All 262,144 sequences of six out of eight pieces (quotes, backslashes, apostrophes, a command, letters) behind a name and a single quote | Nothing that `develop` hides is shown. Against `9a06798` 134 texts show more, each of them because a command stands in it, and none shows less. |
| 60,000 built commands that bash read | Of the `$()` that run and that `develop` shows, 499 are hidden. For 496 the single quote in front stands inside double quotes or a here-document (forms 2 and 3 of V-1). For 3 a value stands inside another one. |
| The table of section 9.4 against the code | All 16 rows are the same |
| 13 changes to the lines of the fix, each made on purpose in a copy | Each makes a test fail |
| The merge into `develop` at `8a858e4`, in a scratch clone | no conflict, `make ci` exit 0 |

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
| Text behind a string that ends with two quotes with a backslash in front, as in JavaScript | `password = 'abcdef\'\'' + x + 'y'`: the text up to the next quote is hidden, because these quotes look like the apostrophe of a shell |
| A path or a second name glued to the front of a value that is hidden already | `token: v1beta2/PASSWORD=` and a value: `v1beta2/PASSWORD=` is hidden with it |

A person who approves a call sees the marker in these places. Typed fields are never touched.

## Size

Against the base `468d9c4`:

| Files | Added | Removed |
|---|---|---|
| Production code: `patterns.go`, `redact.go`, `json.go` | 190 | 27 |
| Tests: 7 files, one of them new | 433 | 11 |

By `wc -l` the four production files of the package have 750 lines, and 587 at the base.

## Deviations

1. The card names sections 9.2, 9.4, 9.5, 9.7 and 9.8. Sections 9.3 and 9.6 changed too, and with them the list of tasks in
   section 2, the test names in 2.5, the defaults in 14 and the open decision in 16, because they repeat the rules or the
   numbers. Section 14 has three new defaults.
2. The card estimates 60 lines of production code. It took 209 changed lines. The end of a value in escaped quotes depends
   on the number of backslashes, and Go's patterns cannot count. And each line now settles on its own. The limit is 400.
   With tests and Markdown the change is over 400 lines.
3. The new rules are two rows that run last. The old rows did not get wider patterns: a wider one could take the name of an
   assignment that the old rules find.
4. "A backslash ends an unquoted value" holds after a name in small letters, and after one in capitals or a flag without an
   equals sign directly behind it. With the equals sign the value runs on, as approved, because ending it there would show
   text that is hidden today.
5. A few built lines with three or more forms in one another do not settle within five passes ("Passes" above).
6. That the time does not grow with the square of the length is measured and not a unit test. A test would have to compare
   times, and would fail on a busy machine.
7. Each line has its own passes. The approved rules counted them for the whole text and replaced the whole value when they
   ran out. The orchestrating session decided this after the review (R-1). It shows lines that the approved rules would have
   hidden, and only in that case. When this was written, the owner had not been told.
8. `should_replace_the_whole_value_when_the_passes_run_out` keeps its name, because cards of the plan name it. Its text has
   one line, so the line is the whole value.
9. Three commit subjects have more than 72 characters: `ffed520` (74), `4242333` (74) and `43e6b3a` (75). Commits of this
   branch are not amended.

## For other tasks

- M2-39 and M2-44: the slowest payload takes about 2.8 s, 3.1 s by calculation, and up to twice that on a busy machine, if a
  string value is one long line. In lines of code it takes under 0.1 s. The first answer of M2-44 starts with 2 s.
- M0-15: a patch of 1 MiB costs under 0.1 s in lines of code, 2 s in one line without a match and up to 17 s.
- `docs/adr/0011-redaction-guarantee-and-decoding-policy.md` still has the old time (1.6 s for one pass over 1 MiB) and says
  that the whole value becomes the marker when the passes run out. So do cards of M0, M1 and M2 in `tasks/v1-plan/`. This
  task may not change them.
- M1-28: `Report.RanOut` still means that no patch is sent, also if only one line ran out.
- M2-42: an array under a secret-like name loses its strings. A typed name covers them.

## Follow-ups

- Proposed by the session on 2026-12-27, not decided: the person who approves a call should see that a hidden part can itself
  be a command. Report would say whether a replaced value held white space, a quote or one of ; & | < > ( ) or a line end,
  and the approval view would show a note at that marker. It belongs before M1-05, and it goes with the open question of
  section 16 of the area spec on a flag.

## Last verified state

`bdbc0e7`, by the second fixer on 2026-12-27, with the checks under "Verification". The review read `6244ad0`, and the
verification read `9a06798`. Nobody but the second fixer has read the commits after it.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification
  until Fable is available again on 2027-01-01.
- The owner has not answered to the change of approved rules, and still has to be told that each line now has its own passes
  (deviation 7). Apart from that the rules only hide more. If the owner wants the old ones, revert the commits of this
  branch.
- `ABIA` and `ACCA`: open until someone reads the issuer's page about them. Section 9.8 says so.
- A value that a shell puts together from both kinds of quotes (a single, a double, a single, a double and a single one)
  stays. Section 9.8 names it. A rule for it was not asked for.

## Next action

The verification of the commits after `9a06798`. Findings go into this file.
