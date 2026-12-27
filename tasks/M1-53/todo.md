# M1-53 · The query for the required checks

Risk: high. The contract is [`spec.md`](spec.md). The orchestrating session split this task off M1-22 on 2026-12-27,
under the plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card,
and lets M1-24 depend on it.

Branch: `feat/gh-required-checks`, stacked on `feat/gh-pull-lists` at `e498e1b`, in a linked worktree. `git status` was
clean before the first edit.

## Plan

- [x] Spec first, in a commit of its own
- [x] Bring the code and its tests back with `git revert` of `c94f97f`, which only took this part out
- [x] Green run, the lists of broken rules on the whole, project checks
- [ ] Verification together with M1-22 and M1-52, by an agent that wrote none of them
- [ ] Merge into `develop` directly after M1-52

## Size

By `wc -l`, against `feat/gh-pull-lists`: 223 lines of production code more, from 670 to 893. All of them are
`required.go`; `runner.go` gets the option and stays at 99. Tests: 258 lines more, from 1,534 to 1,792. The canned
answers came with M1-22.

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

Where only the test was missing, it ran against a copy with the change that the review describes, exit 1:
`should_leave_out_a_pull_request_when_its_page_is_empty_and_there_are_more` fails when an empty page counts as the whole
list.

## Green run

The same command with `-race`, exit 0, after `68d66d1`, after `ee582f2` and on this branch, there also with `-count=15`.

## Each rule broken in a copy

The notes of M1-22 describe the script and its three lists. On this branch, on the whole of the three parts, each list
ran again:

| List | Changes | Apply to this code | A test fails |
|---|---|---|---|
| Implementer | 190 | 188 | 187 |
| Reviewer | 18 | 18 | 15 |
| Fixer | 67 | 67 | 66 |

- Two changes of the implementer were about a check that is gone from the code. The one that goes unnoticed returns
  other values beside an error, and the caller drops them.
- 15 entries of the first two lists were rewritten to the text that the fixes gave the same rule.
- Of the reviewer's list 13 were noticed before the fixes. The two rules of R-5 are now.
- The changes that no test notices are in `tasks/M1-22/todo.md`, but for one of this part, by the reviewer: a commit list
  that has not exactly one entry counts as "no commit". The query asks for `commits(last: 1)`, so GitHub sends one or
  none.

## Review

The findings of the review of M1-22 that are about this part. The others are in `tasks/M1-22/todo.md` and
`tasks/M1-52/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: a check list that GitHub could not give reads as "no check is required" | important | fixed: `errors` is decoded, and beside an entry a pull request without checks is left out of `Pulls`. An empty list of checks counts as one without checks too, which goes a step further than the finding. | Red run above |
| R-5, second half: a page that says there are more checks and holds none | important | a row with an empty map as the wanted result | The code was right. Fails on the changed copy. |

## The real `gh` never starts

All checks below and all runs above had a program first on the `PATH` that is named `gh` and writes a marker. None of
the checks wrote one. The lists did only through the change "the fake does not replace the PATH", which shows that the
marker works.

## Checks

On this branch, with the code of the commit that adds this file, all exit 0: `go build ./...`, `CGO_ENABLED=0 go build -o
/dev/null ./cmd/signalbox`, `make ci`, `make test`, `make test-nocgo`, and `GOOS=darwin GOARCH=arm64 go vet
-tags=integration` for the three packages.

These print nothing: `gofmt -l cmd internal tools`, `git diff --stat develop...HEAD -- go.mod go.sum`, and `git diff
b65f17f HEAD -- '*.go'`: the code of the three parts is the one from before the split, comments included.

Not checked: macOS beyond `go vet`, a release of Go other than 1.27.5, and a real `gh`.

## The merges, tried in a scratch clone

Into `develop` at `ce3aa26`, each with `--no-ff`, in this order. None has a conflict, and `make ci` exits 0 after each:

| Merge | Tip | Production lines of `ghrun` after it |
|---|---|---|
| `feat/gh-runner` | `f1015dd` | 391 |
| `feat/gh-pull-lists` | `94b92e3` | 670 |
| `feat/gh-required-checks` | `35dfe8e` | 893 |

After the last one `make test-nocgo` exits 0 too, and the Go files of the three packages are those of this branch. The
reviewer's own probes ran there once more: a null rollup beside an error gives no entry for the pull request, a host
without rate limiting gives "failed", the four checks without a state are unreadable, the 18 calls that the fake has to
refuse are refused, and the scan reports the three call sites that it had missed.

## Deviations

- `feat/gh-pull-lists` got one more commit after this branch was cut from it, `94b92e3`. It changes only the two
  documents of M1-52, so this branch does not have it, and the merges above bring it in.
- There is no second red run on this branch. The tests of this part do not compile without its code, and the red runs
  above are the ones of M1-22, against stubs or against the code before a fix.
- No dependency was added.

## Assumptions

- An answer for a pull request that GitHub does not find leaves that one out and is no error of the call.
- GitHub gives null and an entry in `errors` for a rollup that it could not read. The review found public reports; no
  real answer was seen.

## Notes for later tasks

- M1-24: a pull request that is missing from `RequiredAnswer.Pulls` is unknown and keeps its last set. An empty list of
  checks there is an answer. Beside any error in the answer a pull request without checks is missing too, so with a
  token that may not read checks the first good answer never comes, and the row "Required checks" stays `unknown`.
  Check names are as GitHub sent them.
- M1-25: `RetryAfter` can be set beside an error and has no upper limit here.
- M1-47: run the query on a real GitHub. Compare the names of its members and the form of `gh api --include`, which were
  never compared with a real answer. Look at the answer for a token that may not read checks.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

`35dfe8e`: every check above, and the merges. The commit after it changes this file only.

## Next action

The verification of the three parts. Then the orchestrating session merges this branch directly after M1-52. M1-23 and
M1-24 come next.
