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

`internal/redact` gives every sink one filter with an explicit, tested pattern list, so that secrets in agent-supplied text
are replaced before anything is stored, streamed or logged, while SHAs, ids and ordinary words pass unchanged.

## Scope

- `internal/redact`: the pattern list, the passes and the report, for plain text (`redact.go`, `patterns.go`).
- Its corpus, unit tests and the fuzz target `FuzzRedact`. Every token-shaped text is put together at run time.

## Out of scope

- The JSON walker and the bounded walk of a tool input, with their tests and the fuzz target `FuzzJSON`: M0-49, on a branch
  stacked on this one. Deviation 1 has the reason.
- The changes to the approved rules under "For the security baseline": M0-50.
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

The criteria of `tasks/M0-27/spec.md`, section 8, which has the test of each and says which ones went to M0-49. Criterion
18, the package comment, is for the reviewer to read. The others have a run below.

## Assumptions

One, not confirmed by the owner. It is in `tasks/M0-27/spec.md`, section 5, "Choices of this task".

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
  password of one character, then passes that run out.
- Cost of a tool input of 26 MiB, corrected after the review: 2.7 s at most. That is a first value which is the slowest text
  found (2.2 s) and an array of numbers behind the bound (0.4 s), which the walker reads to find out whether the document is
  malformed. The 0.45 s that stood here was measured without such a value in front. A member name of 26 MiB, all of it raw
  refused characters, took 1.3 s, and 3.9 s behind that value. Since the fix of R-6 it takes 0.2 s and 2.5 s. Each number is
  the best of three runs, while other tasks used the machine.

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

## Review

An independent agent reviewed `21f11be` on 2026-12-27 and found no blocking fault: four important points and four minor ones.
The fixer reproduced each one in a scratch clone before changing anything.

| Finding | Severity | Action | Evidence |
| --- | --- | --- | --- |
| R-1: no test sees when the 4096-byte tail is measured on the unfiltered part | important | fixed: a second case in `should_leave_no_half_secret_when_the_bound_cuts_a_value` | The code was right, so the case was green from the start. With the length of the unfiltered part, every older test passes and the new case fails. |
| R-2: part 1 does not stand alone | important | fixed: `Report.merge`, the walks of the concurrency test and a fuzz target `FuzzJSON` stand beside the walker. The split follows (deviation 1). | The tests of the plain filter use nothing of the walker. |
| R-3: a value in escaped quotes stays | important | deferred to M0-50 | Six forms with escaped quotes and two with a backslash behind the value stay with an empty report. |
| R-4: strings in an array under a secret-like name stay | important | deferred to M0-50 | The array, the members of an object, and the pair of name and value stay. |
| R-5: a match takes the name of the next assignment | minor | deferred to M0-50 | Both forms stay. The two controls, with a space and with an unquoted value, are hidden. |
| R-6: a whole member name is written before the limit is looked at | minor | fixed: the loop stops once the end of a marker fits behind the limit | Red: `600003 bytes written, want at most 65552`. A name that holds the marker across the limit guards the place where the loop stops. |
| R-7: a zero `Redactor` lets every secret through | minor | fixed: every method panics | Red: 38 of 38 secrets of the corpus stayed, and there was no panic with a message that names `redact.New`, for a zero and for a nil `Redactor`. |
| R-8: section 9.2 does not name the second shortcut | minor | deferred to M0-50 | Text only. The code stays. |

The four deferred points change approved rules. Their forms are under "For the security baseline".

Eight changes to the fixes, one at a time in a copy: seven fail a test. The one that passes lets the loop stop two bytes
earlier, where the end of a marker still fits.

The whole package after the fixes, at `4852db3`: every check under "Project checks" and the scan exit 0, every statement is
covered, and nothing but the standard library is used. `FuzzRedact` ran for 60 seconds, exit 0, 39,154 executions, and
`FuzzJSON` for 60 seconds, exit 0, 95,466 executions.

## Deviations

1. Size, and a split. The package had 587 lines of production code by `wc -l` in four files, over the limit of 400. The
   card names the split point: the JSON walker with its tests and the fuzz test move to a follow-up task. That is M0-49, on a
   branch stacked on this one. One commit here removes `json.go`, `toolinput.go`, their tests and two sentences about
   documents in the comments of `redact.go`. It changes nothing else, and M0-49 starts by reverting it. A fuzz target for plain text stays here, so that each part has one. The orchestrating session
   merges both into the local `develop`, one directly after the other, and pushes once. So no pushed state lacks the walker.
2. A shortcut that section 9.2 of the security baseline does not name: after an unquoted value that stays, the search goes
   on at the last name in it. Without it `token=` repeated to 32 KiB took 5 to 6 s, four times as long for each doubling;
   with it 131072 bytes take 0.15 s. Text and counts are the same (criterion 15).
3. Under the race detector some tests take longer than 100 ms, the longest 0.7 s, because the limit of 131072 bytes is
   tested at its real size. Without it none does.
4. In the fuzz target a line feed stands between the fuzzed text and an assignment, not any separator. The reason is the
   first point of the next section.

## For the security baseline

This task builds the approved rules of section 9 as they stand and changes neither the patterns nor the naming rule of the
walker. The follow-up task M0-50 takes the points below. It changes the rules, the corpus and the code together and measures
the passes again, and it merges before M0-32, the first task that uses the package. The forms are in words here, so that no
text in this file looks like a secret. "Value" is a value of ten letters and digits. Each form was run on 2026-12-27.

1. **A value in escaped quotes stays** (review finding R-3; sections 9.4 and 9.8). A backslash in front of a quote breaks the
   part between name and value, and the quoted value, in all four assignment patterns. The report is empty. These stay:
   - a JSON body in a shell string in double quotes, as behind `curl -d`: name and value each stand between two quotes with
     a backslash in front;
   - inside a double-quoted argument of `ssh`, `sh -c` or `bash -c`: `export`, a name in capitals or in small letters, an
     equals sign, and the value between two quotes with a backslash in front; the same behind a flag with two dashes;
   - the first form with single quotes that have a backslash in front;
   - JSON that was encoded twice, with three backslashes in front of each quote;
   - without quotes: a name in small letters, an equals sign or a colon and a space, the value, and a backslash behind it, as
     in a `printf` string that ends with a backslash and an `n`.

   Not affected: the JSON body in a shell string in single quotes, and a name in capitals with an unquoted value and a
   backslash behind it. The reviewer judges this form likelier in the shell commands of an agent than points 2 and 3; that is
   a judgement, not a measurement. Suggestion: allow backslashes in front of the quotes, and a backslash as the end of an
   unquoted value, with corpus cases and a new run of the pass and idempotence checks; or list the form in section 9.8.
2. **A string in an array under a secret-like name stays** (R-4; section 9.5). The rule for member names is for a string
   directly under the name. These stay, unless the value itself matches a pattern:
   - an array of strings as the value of a member such as `X-Api-Key`: Go writes HTTP headers as JSON in this form;
   - the members of an object under a name such as `secret`;
   - a pair of members, `name` with the name of a variable and `value` with its value, as in lists of environment variables.

   Suggestion: a string in an array counts as standing under the name of the member that holds the array. In the walker the
   level of an array then takes the name of the level around it, and one test pins the present behaviour,
   `should_redact_value_when_json_member_name_is_secret_like`. For objects and pairs: a line in section 9.8 and no change to
   the code, because the rule would also destroy harmless members, such as the type of a secret.
3. **A match takes the name or the quote of the next assignment** (R-5; section 9.8, which has only the opening quote). The
   first assignment pattern takes everything up to white space, a quote, a backtick, a round or angle bracket, or one of `;`,
   `&`, `|` and `$`. These stay:
   - `TOKEN`, an equals sign, some letters, a comma, `api_key`, a colon, a space and the value. The letters, the comma and
     the second name are taken as the value of `TOKEN`;
   - `--token`, an equals sign, some letters, a comma, `password`, an equals sign and the value in double quotes. The first
     value ends at the opening quote.

   Both values are hidden if a space stands behind the comma, or if the second assignment is an equals sign and an unquoted
   value. Suggestion: change the text, not the code. Section 9.8 should say that a match in front can take the name or the
   opening quote of an assignment. Leaving commas out of the value would let passwords with a comma through.
4. **Section 9.2 allows two shortcuts, and the code has one that it does not name** (R-8). After an unquoted value that
   stays, the search goes on at the last name in it (deviation 2). It changes no result: the characters of the value are
   matched greedily, so every candidate that begins in the same run ends where the run ends, with the same character behind
   it and no digit either. The reviewer compared 1,000,000 built texts with a version without shortcuts: same text, same
   counts. Suggestion: name it in section 9.2, no change to the code. The 2.1 s that section 9.2 has as the slowest text
   found needs this shortcut.

Not findings of the review, and for M0-50 to look at as well: the prefixes `ABIA` and `ACCA` (see "The patterns against the
documents of the issuers"), and the 2.1 s that section 9.7 has for the slowest payload of 26 MiB. Here it took up to 2.7 s
(see "Other checks"). M2-39 sets a time limit from that number.

## For the tasks that use the package

- All: make one `Redactor` with `New` and pass it on. The zero value and nil panic.
- M1-28: `Report.Counts[KindPrivateKey]` and `Report.RanOut` say when to withhold a patch. The check for an end line alone is
  not here.
- M1-09, M1-11, M2-42 and M2-48 use the walker. The notes for them are with M0-49.

## Resuming From Here

- Last verified state: 2026-12-27, branch `feat/redaction`, on top of `b6f96a2`. The author ran every check above on the
  committed code. An independent review and a verification follow; the fixer or the orchestrating session records their
  results here. Nothing is pushed.
- Open decisions:
  - Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
  - The points under "For the security baseline" go to M0-50, which has to merge before M0-32.
- Next action: the independent review of `git diff develop...feat/redaction`.
