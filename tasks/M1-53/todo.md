# M1-53 · The query for the required checks

Risk: high. The contract is [`spec.md`](spec.md). The orchestrating session split this task off M1-22 on 2026-12-27,
under the plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card,
and lets M1-24 depend on it.

Branch: `feat/gh-required-checks`, stacked on `feat/gh-pull-lists`, cut at `e498e1b`, with `6d0b0eb` merged in by
`0e76748` and `f75b927` by `3d87f13`, in a linked worktree. `git status` was clean before the first edit.

## Plan

- [x] Spec first, in a commit of its own
- [x] Bring the code and its tests back with `git revert` of `c94f97f`, which only took this part out
- [x] Green run, the lists of broken rules on the whole, project checks
- [x] Verification together with M1-22 and M1-52, by an agent that wrote none of them: two findings about this part
- [x] The fixes of the verification, and one more search for an answer that reads as "nothing is required"
- [x] Second verification: a look at the fixes, by an agent that wrote none of them. One nit about these notes
- [x] The changes for it, and the merge of the two branches below with theirs
- [ ] Merge into `develop` directly after M1-52

## Size

By `wc -l`, against `feat/gh-pull-lists`: 233 lines of production code more, from 707 to 940. All of them are
`required.go`, and the option in `runner.go` takes no line more. Tests: 301 lines more, from 1,794 to 2,095. The
canned answers came with M1-22. Before the second verification the whole had 911 lines; the 29 since then are in M1-52.

## Red run

Go 1.27.5 on linux/amd64. This is the work on M1-22 before the split. The stubs compile and return zero values.

Commit `2ddbd88`: `go test -count=1 -tags=integration ./internal/collectors/ghrun/`, exit 1. Every test and row for the
new method fails, among them:

- `should_return_empty_list_when_pull_request_has_no_required_checks`: `answer = {RetryAfter:0s Pulls:map[]}, <nil>;
  want [{Name:unit-tests Required:false}]`

For the review, commit `86eee07` against the code before `ee582f2`, exit 1:

- `should_leave_out_a_pull_request_when_an_error_stands_beside_its_missing_checks`: `answer = {RetryAfter:0s
  Pulls:map[7:{HeadCommit:abab... Checks:[]} 8:{...}]}, <nil>`, want an answer without 7
- `..._beside_its_missing_commit`, `..._beside_its_empty_list`, `should_leave_out_a_pull_request_when_the_error_names_
  only_another_one` and `..._when_the_error_says_nothing`: the same
- `should_return_an_error_when_a_part_of_the_answer_is_not_there`: `no error for ...`, with an object as `errors`

`should_return_no_check_when_the_list_of_errors_is_empty` passed before the fix, because it says what the fix must leave
alone. A copy in which "no check" always means unknown fails it.

For the verification, commit `9ffd473` against the code before `7ad1bc2`, the same command, exit 1, ten rows and lists:

- the eight rows `should_leave_out_a_pull_request_without_checks_when_...`, for the status 403, 502, 206 and 403 beside
  exit code 0, a first line without a status, one that is no status line, exit code 1, and a signal: `answer =
  {RetryAfter:0s Pulls:map[7:{HeadCommit:abab... Checks:[]} 8:{HeadCommit:abab... Checks:[]} 9:{...}]}, <nil>`, want an
  answer with 9 alone
- `should_leave_out_a_pull_request_when_it_has_no_commit`: the same for 7, want an answer with 8 alone
- `should_return_an_error_when_a_part_of_the_answer_is_not_there`: `no error for ...`, twice, for a list of two commits

The other two rows of `TestNoCheckOfAFailedCall` passed before the fix, because they say what it must leave alone: status
200 in two versions of the protocol.

Commit `a1dafb7` adds one more row for a rule that was right and had no test:
`should_leave_out_a_pull_request_without_checks_when_200_is_not_the_status` fails on a copy that looks for 200 anywhere in
the status line.

Where only the test was missing, it ran against a copy with the change that the review describes, exit 1:
`should_leave_out_a_pull_request_when_its_page_is_empty_and_there_are_more` fails when an empty page counts as the whole
list.

## Green run

The same command with `-race`, exit 0, after `68d66d1`, after `ee582f2`, after `7ad1bc2` and on this branch, there also with
`-count=10`.

## Each rule broken in a copy

The notes of M1-22 describe the script and its four lists. On this branch, on the whole of the three parts, with the
code of `7ad1bc2`, each list ran again. The one entry of the second fixer that got past there runs with `a1dafb7`:

| List | Changes | Apply to this code | A test fails |
|---|---|---|---|
| Implementer | 190 | 188 | 187 |
| Reviewer | 18 | 18 | 17 |
| First fixer | 67 | 67 | 66 |
| Second fixer | 41 | 41 | 40 |

- Two changes of the implementer were about a check that is gone from the code.
- Five changes did not compile at first, which proves nothing. They were written in another form and ran again.
- Entries whose text the fixes moved were rewritten to the text that has the same rule now.
- Of the reviewer's list 13 were noticed before the fixes of the review. The two rules of R-5 are now, and so is the
  commit list that has not exactly one entry, since V-4.
- The changes that no test notices are in `tasks/M1-22/todo.md`, but for the one of the implementer about this part: it
  returns other values beside an error, and the caller drops them.

## Review

The findings of the review of M1-22 that are about this part. The others are in `tasks/M1-22/todo.md` and
`tasks/M1-52/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: a check list that GitHub could not give reads as "no check is required" | important | fixed: `errors` is decoded, and beside an entry a pull request without checks is left out of `Pulls`. An empty list of checks counts as one without checks too, which goes a step further than the finding. | Red run above |
| R-5, second half: a page that says there are more checks and holds none | important | a row with an empty map as the wanted result | The code was right. Fails on the changed copy. |

## Verification

The findings of the verification that are about this part, and one that came up while they were fixed. The others are in
`tasks/M1-22/todo.md` and `tasks/M1-52/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-3: a failed call without `errors` reads as "nothing is required" | important | fixed: an empty or missing list of checks counts only with status 200, exit code 0 and no `errors`. Both the status and the exit code are taken, and there was room for both: the core has 396 lines. | Red run above |
| V-4: a commit list with more than one entry is read by its first | nit | fixed: unreadable, with a rule in section 4 of `spec.md` and two entries in the row | Red run above |
| Own finding: a pull request without a commit, beside a valid head commit, reads as "nothing is required" | important | fixed: unknown. The row that wanted "no check" wants the pull request to be missing now, and so do section 4 and criterion 3. | Red run above |

### The search for another such answer

A test in a scratch copy, on the code of `7ad1bc2`, gave the fake 61 answers for H6 and 25 each for H3 and H5, and printed
what the caller gets. It is not part of the repository.

| Tried, for H6 | Result |
|---|---|
| Status 201, 204, 206, 304, 401, 403, 429, 502, `2000`, `0200`, `-200`, an empty first line, one in lower case | Unknown |
| Exit code 1 or 4, or a signal, beside status 200 | Unknown |
| `errors` with an entry, `{}` or a text in it, also before `data` | Unknown |
| `errors` as a text or `false`, twice; `data` or a pull request twice; a second block of headers | Unreadable |
| Rollup missing, `false`, `{}` or `[]`; its list or page flag missing or null | Unreadable |
| A check that is null, of an unknown type, or with a flag that is null, missing, a text or 0 | Unreadable |
| A next page beside no check, or beside checks that are not required | Unknown |
| One name with the flag and without it | Both are given, so the caller sees the required one |
| Checks that are not required, beside a failure | Given: GitHub sent the flag of each |
| A complaint on standard error, `Retry-After`, a rate budget of 0, `X-GitHub-SSO`, a member `error` or `message` beside `data`, `errors` as null or inside `data`, all with status 200 and exit code 0 | "No check". Section 4 of `spec.md` says why it stays. |
| One number asked for twice, with checks first and null second | The second answer counts. The caller asks for each number once. |

| Tried, for H3 and H5 | Result |
|---|---|
| Checks that are null or `[]`, with exit code 0 | "No check". It blocks only with `requireCiForMerge` on; off, the row "CI" is a warning (section 7.1 of the area spec). |
| The same with exit code 1, also with the words of a rate limit | "No check" at that time. Since `5834a9b` a failed or rate limited call, by section 6.1 of the area spec. |
| 100 and 101 checks | All are given. `gh` prints no more than 100. |
| Checks as an object, `false` or a text; a null entry; a member missing, twice or in another case; a status that is null; an unknown type; no name | Unreadable |
| A conclusion that is null, empty or unknown | Given as it is. A null one is empty then, and the area spec has no pass for that. |

## Second verification

An independent agent looked at the fixes on 2026-12-27. All seven earlier points are fixed, the three of this part
among them, and no answer that it tried reads as "nothing is required" after a failure. Four points were open, and
`tasks/M1-22/todo.md` has the table of them. This part has W-4, a nit about these notes:

- The table above said of H3 and H5 that "no check" blocks. That is only so with `requireCiForMerge` on. The row is
  corrected, and M1-52 no longer believes such an answer from a `gh` that failed.
- "Last verified state" spoke of one commit after `1a15246`, and there were two, `e107c52` and `1a15de7`. Both changed
  only the two documents of this task.

There is no red run for it, because no code of this part changed. On this branch 27 changes to the new rules of M1-22 and
M1-52 were made in a copy, one at a time: a test fails for each. The four lists above did not run again.

## The real `gh` never starts

All checks below and all runs above had a program first on the `PATH` that is named `gh` and writes a marker. None of
the checks wrote one. The lists did only through the change "the fake does not replace the PATH", which shows that the
marker works.

## Checks

On this branch, at `3d87f13`, all exit 0: `go build ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`,
`make ci`, which has `make test` in it, `make test-nocgo`, `go vet ./...` with and without `-tags=integration`, `go test
-race -count=1 -tags=integration` for the three packages, and `GOOS=darwin GOARCH=arm64 go vet -tags=integration` for
them. The tests of the package reach 100 % of its statements, and none is skipped.

These print nothing: `gofmt -l cmd internal tools`, `git diff --stat develop...HEAD -- go.mod go.sum`, and `git diff
b65f17f fe0298d -- '*.go'`: before the verification, the code of the three parts was the one from before the split.

Not checked: macOS beyond `go vet`, a release of Go other than 1.27.5, and a real `gh`.

## The merges, tried in a scratch clone

Into `develop` at `feffe39`, each with `--no-ff`, in this order. None has a conflict, and `make ci` exits 0 after each:

| Merge | Tip | Production lines of `ghrun` after it |
|---|---|---|
| `feat/gh-runner` | `aea4600` | 396 |
| `feat/gh-pull-lists` | `f75b927` | 707 |
| `feat/gh-required-checks` | `3d87f13` | 940 |

After the last one `make test-nocgo` exits 0 too, and the Go files of the three packages are those of this branch. The
reviewer's own probes ran on the merges of an earlier round and not again.

## Deviations

- `feat/gh-pull-lists` is merged into this branch, because the fixes of the verification need the exit code that the
  core passes on now. `0e76748` also changes the reader in `required.go`, which does not compile without that.
- The merge commit `86b0aae` below it has the type `merge:` in its subject, which is not one of the allowed types. It stays,
  because no commit is rewritten.
- A pull request without a commit is unknown now. The review had left it as "nothing is required", and the verification
  did not name it.
- The red runs of the work before the split are the ones of M1-22, against stubs or against the code before a fix. The
  one for the verification ran on this branch.
- No dependency was added.

## Assumptions

- An answer for a pull request that GitHub does not find leaves that one out and is no error of the call.
- GitHub gives null and an entry in `errors` for a rollup that it could not read. The review found public reports; no
  real answer was seen.

## Notes for later tasks

- M1-24: a pull request that is missing from `RequiredAnswer.Pulls` is unknown and keeps its last set. An empty list of
  checks there is an answer: GitHub knows no check on the commit. It does not say that no check will ever be required.
  Beside any failure of the call, or an error in the answer, a pull request without checks is missing too, so with a
  token that may not read checks the first good answer never comes, and the row "Required checks" stays `unknown`.
  Check names are as GitHub sent them.
- M1-24: pass each number once. Of a number that is there twice the last answer counts.
- M1-25: `RetryAfter` can be set beside an error and has no upper limit here.
- M1-25: an answer of H6 with `data`, exit code 1 and the words of a rate limit on standard error gives no error. The
  pull requests without checks are missing from it, and only `RetryAfter` tells the host to wait. The lists report a
  rate limit when their answer does not count.
- M1-47: run the query on a real GitHub. Compare the names of its members, the form of `gh api --include` and the exit
  codes, which were never compared with a real answer. Look at the answer for a token that may not read checks.

## Open decisions

- Owed: one more verification, by Fable, before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

`3d87f13`: every check above, and the merges. The commit after it changes this file only.

## Next action

The merge: the orchestrating session merges this branch directly after M1-52. M1-23 and M1-24 come next.
