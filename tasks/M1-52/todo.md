# M1-52 · The lists of pull requests and one by its number

Risk: high. The contract is [`spec.md`](spec.md). The orchestrating session split this task off M1-22 on 2026-12-27,
under the plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card,
and lets M1-23 depend on this task in place of M1-22.

Branch: `feat/gh-pull-lists`, stacked on `feat/gh-runner` at `f1015dd`, in a linked worktree. `git status` was clean
before the first edit.

## Plan

- [x] Spec first, in a commit of its own
- [x] Bring the code and its tests back with `git revert` of `d91cff2`, which only took this part out
- [x] Green run, the lists of broken rules, project checks
- [x] Verification together with M1-22 and M1-53, by an agent that wrote none of them: one nit about this part
- [x] The fixes of the verification
- [ ] A look at the fixes, by an agent that wrote none of them
- [ ] Merge into `develop` directly after M1-22 and before M1-53

## Size

By `wc -l`, against `feat/gh-runner`: 282 lines of production code more, from 396 to 678. `pulls.go` has 272; the others
are the two options in `runner.go` and the members that may be null in `decode.go`. Tests: 344 lines more, from 1,367 to
1,711. The canned answers came with M1-22.

## Red run

Go 1.27.5 on linux/amd64. This is the work on M1-22 before the split. The stubs compile and return zero values.

Commit `2ddbd88`, with the lists and the required checks: `go test -count=1 -tags=integration
./internal/collectors/ghrun/`, exit 1. A first run ended in a panic of a test that read a check from an empty list; the
test looks at the length now. In the second run every test and row for the new methods fails, but for the two named
below:

- `should_reject_pull_request_number_when_it_is_not_an_integer`: `OpenPullRequests: number "text" is taken as []`
- `should_return_empty_list_when_pull_request_has_no_checks`: `list = [], <nil>; want three pull requests`

`should_return_an_empty_list_when_there_is_no_pull_request` expects an empty list, so it passed on the stubs. So did
`should_accept_null_when_a_pull_request_has_no_such_thing`, which expects no error. Changes to a copy made both of them
fail.

For the review, commit `86eee07` against the code before `ee582f2`, exit 1:

- `should_return_an_error_when_a_check_cannot_be_told`: `check {"__typename":"CheckRun","name":"x","conclusion":"",
  "startedAt":null} gives no error`, and seven more rows
- `should_return_an_error_when_a_member_is_missing/OpenPullRequests`: `no error without the member "status"`, and the
  same for `conclusion`, `startedAt` and `state`

Where only the test was missing, it ran against a copy with the change that the review describes, exit 1:
`should_return_an_error_when_the_answer_is_about_another_pull_request` fails when only a lower number is refused, and
when only a higher one is.

## Green run

The same command with `-race`, exit 0, after `68d66d1`, after `ee582f2` and on this branch, there also with `-count=15`.

## Each rule broken in a copy

The notes of M1-22 describe the script and its four lists. On this branch, after the fixes of the verification, the
changes to `pulls.go`, `decode.go` and `runner.go`:

| List | Changes that apply here | A test fails |
|---|---|---|
| Implementer | 66 | 66 |
| Reviewer | 7 | 6 |
| First fixer | 14 | 14 |
| Second fixer | 2 | 2 |

The one that goes unnoticed is about the core, and `tasks/M1-22/todo.md` says why it stays. `tasks/M1-53/todo.md` has the
run on the whole.

## Review

The findings of the review of M1-22 that are about this part. The others are in `tasks/M1-22/todo.md` and
`tasks/M1-53/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-5, first half: an answer about a higher number is not covered | important | the test asks for 11 and for 13 when the answer is about 12 | The code was right. Fails on both changed copies. |
| R-7: a check without a status, a conclusion or a state is accepted | nit | fixed: `status`, `conclusion` and `startedAt` of a check run and `state` of a commit status have to be there. `conclusion` and `startedAt` may be null. | Red run above |

## Verification

The findings of the verification that are about this part. The others are in `tasks/M1-22/todo.md` and
`tasks/M1-53/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-5: the open list can hold a cut list of checks without a sign | nit | said in the comment of `Checks`, in the goal and section 4 of `spec.md`, and below for M1-24 | The query text inside the program file of `gh` 2.106.0 has `contexts(first:100`. It was read as a file and not run. |

- The reader of an answer gets the exit code of `gh` now (M1-22), and the three readers here leave it out. An answer from a
  `gh` that ended with a failure stays one, by section 6.1 of the area spec. The search for M1-53 found that an empty list
  of checks in such an answer proves nothing, and `spec.md` says so in section 4.
- The merge commit that brought the fixes of the core in also changes the three readers, because the package does not
  compile without that.

## Checks

On this branch, at `c52e772`, all exit 0: `go build ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make
ci`, which has `make test` in it, `make test-nocgo`, and `GOOS=darwin GOARCH=arm64 go vet -tags=integration` for the
three packages. They ran with a program first on the `PATH` that is named `gh` and writes a
marker: no marker.

These print nothing: `gofmt -l cmd internal tools`, `git diff --stat develop...HEAD -- go.mod go.sum`, and `git diff
c94f97f e498e1b -- '*.go'`: the code of that commit is the one from before the split.

Not checked: macOS beyond `go vet`, a release of Go other than 1.27.5, and a real `gh`.

## Deviations

- There is no second red run on this branch. The tests of this part do not compile without its code, and the red runs
  above are the ones of M1-22, against stubs or against the code before a fix.
- `118559a` left `pulls.go` as `gofmt` does not write it, so `make ci` fails there. `c52e772` puts that right.
- No dependency was added.

## Notes for later tasks

- M1-23: compare the length of a list with its limit, because the runner does not say that a list is full. Links and
  branch names are as GitHub sent them.
- M1-24: a list of 100 checks in H3 or H5 can be a cut one, because `gh` asks for the first 100 and does not say that there
  are more. Take it for cut, so that it deletes no proof, and do not read it as "no check has failed". This is open point
  5 of the card. An empty list says "no check" only as far as `gh` could look: never let it pass anything.
- M1-24: check names, states and links are as GitHub sent them. `Status` and `State` can be empty, and so can
  `Conclusion` while a run goes on. `StartedAt` is the zero time for a run that has not started. The names of the members
  of a check were written by hand and never compared with a real answer: with a wrong one of the four that are asked for,
  every list with a check is unreadable; with a wrong one of the others the link, the workflow or the end is empty,
  and a commit status has no start, which section 7.2 of the area spec needs to find the newest one of a name.
- M1-47: compare with a real `gh` the names of the members in `statusCheckRollup`: `status`, `conclusion`, `startedAt`,
  `completedAt`, `detailsUrl` and `workflowName` of a check run, `state`, `startedAt` and `targetUrl` of a commit status.
  They were never compared.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.
- One pull request or check that cannot be read makes the whole list unreadable, so a new type of check at GitHub would
  stop the polling of a repository, with a health entry, until Signalbox knows it. The other choice is to show such a
  check as unknown, which M1-24 could decide.

## Last verified state

`c52e772`: every check above. The commit after it changes this file only.

## Next action

A look at the fixes of the verification. Then the orchestrating session merges this branch directly after M1-22. M1-53 is stacked on it.
