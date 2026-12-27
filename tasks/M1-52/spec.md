# M1-52 · The lists of pull requests and one by its number

Risk: high. The answers drive the stage of a card and the proof of its checks. A pull request that is left out reads as
closed, and a check that is left out could be the failed one.

- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), sections 5.1, 6.1, 6.3 (H3 to H5), 6.6, 7.1 and 9. It
  wins where this file and it differ.
- The runner that this part extends: [`tasks/M1-22/spec.md`](../M1-22/spec.md). Its constraints (section 3), its edge
  cases of every call (section 4) and its fake hold here too and are not repeated.
- Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area spec, as it is on `develop` at `0800fa5`,
  under the owner's standing approval and not in the owner's own words. It opens M1-22. This task is a part of M1-22,
  split off on 2026-12-27 because the package had more than 400 lines of production code.
- Change of the area spec: this task adds one sentence to the row "Answer" of section 6.1, about what an answer says is
  not there. The second verification asked for it, and the orchestrating session took it on 2026-12-27 under the owner's
  standing approval of the plan.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with M1-22,
  before the fixes of that review.
- Findings: V3-05, V3-16. Decision: D-14, default (a).

## 1. Goal

M1-23 and M1-24 get the open, the merged and one single pull request of the pinned repository as typed values, or an
error, and never a list of pull requests that is shorter than what GitHub said without a sign of it. The checks of one
pull request are the exception: `gh` cuts them at 100, and only the length shows it (section 4).

That something is not there is only said when `gh` ended with exit code 0: no pull request, no check, or no merge beyond
a merged list that is below its limit.

## 2. Inputs and outputs

In `internal/collectors/ghrun`. The package also uses `internal/gitparse` now, for the form of an object id.

| Name | Contract |
|---|---|
| `Options.OpenListLimit`, `Options.MergedListLimit` | The values of section 5.1 of the area spec, 100 each |
| `Runner.OpenPullRequests(ctx, repo)` | H3. Pull requests with their checks. |
| `Runner.MergedPullRequests(ctx, repo)` | H4. Pull requests with the time of the last update, the time of the merge and the merging login. |
| `Runner.PullRequest(ctx, repo, number)` | H5. One pull request with its state and its checks. |
| `Check` | A check run or a commit status, with the texts of its state as GitHub sent them |

## 3. Constraints

Beside those of M1-22:

| Point | How |
|---|---|
| Repository | `--repo=<host>/<owner>/<name>` from the `Identity` on each call |
| Values | The number of H5 is the only bare value, and it is positive |
| Members | Every member that a command asks for has to be in the answer, and not null but where section 4 says so |
| Exit code | The JSON decides whether there is an answer. The exit code only takes away the trust in what the answer says is not there (section 4). |
| Texts | Branch, link, check name, workflow and state are given as GitHub sent them. The caller applies the rules of section 9 of the area spec before it stores, logs or shows one. Logins follow the rule of M1-22. No title or body is asked for. |
| Dependencies | None |

## 4. Edge cases

| Case | Result |
|---|---|
| `statusCheckRollup` is null or empty, and `gh` ended with exit code 0 | An empty list of checks |
| `statusCheckRollup` has 100 checks | Given as it is. The query text inside `gh` 2.106.0 asks for the first 100 checks of a pull request, so the list can be a cut one, and a failed check after it would not show. The caller has to take 100 checks for a cut list (M1-24). |
| `gh` ends with a failure and prints a whole list or pull request | An answer, by section 6.1 of the area spec, but not for what it says is not there. The call is a failed or rate limited one, with the exit code, when the open list is empty or an entry in it has no checks, when the merged list is below its limit, and when the one pull request has no checks. An entry without checks is not left out alone, because the rest would say that it is closed. No real answer of this form is known. |
| The same, and the open list is below its limit, but each entry has a check | An answer. Nothing follows from a pull request that it lacks: by section 6.6 of the area spec an attached one is read by its number. One that is new is attached by a later pass. |
| A pull request in one of the lists lacks a member, or has a number below 1, a head that is no object id, no branch or no creation time | The whole answer is unreadable: a shorter list would look whole. |
| A pull request in the merged list has no time of its merge or update | The same |
| A member that was asked for is null | Unreadable, except for the owner of the head, the author, the merging login, `mergedAt` and `closedAt` of H5, and the checks: there null says that GitHub knows none. |
| A check of another type, or without a name | Unreadable: the check that is left out could be the failed one. |
| A check run without the member `status`, `conclusion` or `startedAt`, or a commit status without `state` | Unreadable. The names of the members were written by hand (U-4), and a wrong one would otherwise read as `unknown` for ever. |
| `status`, `conclusion` or `state` is an empty text | Given as it is. Section 7.1 of the area spec makes a state that is not in its table `unknown`, which never passes. |
| `conclusion` or `startedAt` is null | Accepted, as empty and as the zero time: a run that goes on has no conclusion, and one that has not started has no start. `status` and `state` are never null at GitHub, so null there is unreadable. |
| The link, the workflow or the end of a check is missing | Accepted, as empty. None of them decides the state of the check. |
| The start of a commit status is missing or null | Accepted, as the zero time. Section 7.2 of the area spec looks for the newest start of a name, so M1-24 has to expect it. |
| H5 answers with another number, higher or lower, with another state than `OPEN`, `CLOSED` and `MERGED`, or with a state that does not match `mergedAt` | Unreadable |
| A number that is no positive integer | As an argument the compiler refuses a text, and the method refuses 0 and below. In an answer it makes the answer unreadable. |
| A list is as long as its limit | Not said here. The caller compares the length. |

## 5. Out of scope

| Subject | Owner |
|---|---|
| Which checks are required, H6 | M1-53, on the branch after this one |
| Matching, links, the order and the covered period of merges | M1-23 |
| Meaning of check states, the newest run of a name, what a list of 100 checks means | M1-24 |
| Comparing the names of the members with a real answer | The owner, at gate M1-47 |

## 6. Data-loss recovery

Not applicable: nothing is written, here or on GitHub, and nothing calls the methods before M1-23.

Rollback: revert the merge of M1-53 first, then the one of this task.

## 7. Acceptance criteria

| # | Criterion | Tests |
|---|---|---|
| 1 | Each command has the arguments of section 6.3 of the area spec and names the pinned repository, an Enterprise host too | `should_add_repo_flag_from_pinned_identity_when_any_command_runs` (integration), `should_ask_for_the_limits_of_the_options_when_listing` (unit) |
| 2 | A good answer gives every field | `should_return_the_open_list_when_the_answer_is_good`, `should_return_the_merged_list_when_the_answer_is_good`, `should_return_one_pull_request_when_the_answer_is_good` (unit) |
| 3 | A pull request without checks is a good answer when `gh` ended with exit code 0 | `should_return_empty_list_when_pull_request_has_no_checks` (integration), `should_accept_null_when_a_pull_request_has_no_such_thing` (unit) |
| 4 | A bad number starts nothing, and an answer about another number is unreadable | `should_reject_pull_request_number_when_it_is_not_an_integer`, `should_reject_pull_request_number_when_it_is_not_positive`, `should_return_an_error_when_the_answer_is_about_another_pull_request` (unit) |
| 5 | One pull request or check that cannot be told makes the whole answer unreadable | `should_return_no_list_when_one_pull_request_is_not_valid`, `should_return_an_error_when_a_check_cannot_be_told`, `should_return_an_error_when_a_member_is_missing` (unit) |
| 6 | A check whose state is empty or not reached is accepted | `should_accept_a_check_when_a_state_is_empty_or_not_reached` (unit) |
| 7 | The criteria 3 to 6 of M1-22 hold for the three methods, but for what criterion 8 says | The tables `methods` and `arguments` have a row for each |
| 8 | What is not there is only believed from a `gh` that ended with exit code 0 | The nine rows of `TestNothingOfAFailedCall`, each with the exit codes 0, 1 and -1 and with a rate limit (unit) |

## 8. Verification steps

1. `git diff c94f97f e498e1b -- '*.go'` prints nothing: the revert brought back the code that was reviewed and fixed,
   without the part of M1-53. What came after it is in the notes under "Verification" and "Second verification".
2. The steps of section 8 of `tasks/M1-22/spec.md` pass on this branch.
