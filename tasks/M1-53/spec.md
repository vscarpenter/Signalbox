# M1-53 · The query for the required checks

Risk: high. The answer decides which checks block a merge review. "Nothing is required" where GitHub did not say so
would let a failed required check pass.

- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), sections 5.1, 6.1, 6.3 (H6), 6.7 and 6.8. It wins
  where this file and it differ.
- The runner that this part extends: [`tasks/M1-22/spec.md`](../M1-22/spec.md). Its constraints (section 3), its edge
  cases of every call (section 4) and its fake hold here too and are not repeated. The kinds of a check come from
  [`tasks/M1-52/spec.md`](../M1-52/spec.md).
- Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area spec, as it is on `develop` at `0800fa5`,
  under the owner's standing approval and not in the owner's own words. It opens M1-22. This task is a part of M1-22,
  split off on 2026-12-27 because the package had more than 400 lines of production code.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with M1-22,
  before the fixes of that review.
- Findings: V3-05, V3-16. Decision: D-14, default (a).

## 1. Goal

M1-24 learns for each pull request it asks about which checks GitHub requires, or that nobody knows it. "No check is
required" is only said when GitHub said it: with status 200, from a `gh` that ended with exit code 0, in an answer
without `errors`.

## 2. Inputs and outputs

In `internal/collectors/ghrun`.

| Name | Contract |
|---|---|
| `Options.RequiredQueryPulls` | The value of section 5.1 of the area spec, 10 |
| `Runner.RequiredChecks(ctx, repo, numbers)` | H6, one query for at most `RequiredQueryPulls` pull requests |
| `RequiredAnswer.Pulls` | By number: the head commit, and each check with its name and whether it is required. A pull request that is missing here is unknown. |
| `RequiredAnswer.RetryAfter` | The header `Retry-After` of the answer, or 0. It is set beside an error too. |

## 3. Constraints

Beside those of M1-22:

| Point | How |
|---|---|
| Query | The text of section 6.7 of the area spec, fixed but for the count of pull requests. Owner, name and numbers travel as variables, the owner and the name with `--raw-field=`, so that `gh` converts nothing in them. |
| Host | `--hostname=<host>` from the `Identity` |
| Headers | `--include` prints them before the body. Only the status and `Retry-After` are read, and no error repeats a header. |
| Exit code | By section 6.1 of the area spec the JSON decides whether there is an answer. The exit code only takes away the trust in an empty or missing list of checks. |
| Names | A check name is given as GitHub sent it. The caller applies section 9 of the area spec. |
| Dependencies | None |

## 4. Edge cases

| Case | Result |
|---|---|
| One pull request is null, or has more than 100 checks | It is missing from the result, and its last known set holds. The others are returned: one large pull request would otherwise hide the required checks of every other. |
| A page says that there are more checks and holds none | The same: more than one page |
| The answer has an entry in `errors`, and a pull request in it has no commit, a null rollup or an empty list of checks | That pull request is missing from the result, so unknown. GraphQL gives null and an entry in `errors` for a field that it could not read, and that null looks like "no check". |
| An entry in `errors` names another pull request, or nothing | The same. The path in an error is not trusted, so any error makes every "no check" of the answer unknown. |
| An entry in `errors` beside a pull request with checks | That pull request is returned. A check or a flag that GitHub could not read is null there, which is unreadable. |
| `errors` is an empty list or null | No error |
| The status is not 200, the first line is no status line, or `gh` ended with another exit code than 0 or by a signal, and a pull request has a null rollup or an empty list of checks | That pull request is missing from the result, so unknown. A pull request with checks is returned. |
| A null rollup or an empty list of checks, with status 200, exit code 0 and no entry in `errors` | An empty list: GitHub knows no check on the commit, so nothing on it is required. A required check that has not reported may not be in it (section 6.7 of the area spec). |
| No commit | Missing from the result, so unknown: the pull request has a head commit, and nobody looked at its checks |
| More than one commit | Unreadable. The query asks for `commits(last: 1)`, and which of them is the last is not said. |
| The repository is null, or a member is missing or null where the query cannot give null | Unreadable |
| A check of an unknown type, without a name or without the flag | Unreadable: it could be a required one |
| `Retry-After` beside a failure | Returned with the error. A value that is no whole number of seconds counts as none, and so does one over 2,147,483,647. |
| No numbers, more than `RequiredQueryPulls`, or one below 1 | Refused, and nothing starts |

Whether GitHub answers with a null rollup and an error was not tried on a real one. The review found public reports of
it for tokens with few rights. M1-47 can settle it.

Believed, because nothing in the answer says otherwise: a complaint on standard error, `Retry-After` or a used-up rate
budget, or the header `X-GitHub-SSO`, beside status 200 and exit code 0; a member beside `data` that is not `errors`, such as `message`. No answer of
GitHub is known that has one of these and a list of checks that is wrong.

## 5. Out of scope

| Subject | Owner |
|---|---|
| Which pull requests are asked for, the kept set, the synthetic rows | M1-24 |
| Waiting for `Retry-After`, and an upper limit for it | M1-25 |
| Trying the query on a real GitHub | The owner, at gate M1-47 |

## 6. Data-loss recovery

Not applicable: nothing is written, here or on GitHub, and nothing calls the method before M1-24.

Rollback: revert the merge of this task. M1-52 and M1-22 do not need it.

## 7. Acceptance criteria

| # | Criterion | Tests |
|---|---|---|
| 1 | The query is the one of section 6.7 of the area spec, and no value is in its text | `should_be_the_query_of_the_collectors_spec_when_it_is_for_one_pull_request`, `should_have_an_alias_and_a_variable_for_each_when_there_are_several`, `should_pass_each_number_as_a_variable_when_there_are_several` (unit), `should_add_repo_flag_from_pinned_identity_when_any_command_runs` (integration) |
| 2 | A good answer gives name and flag by number | `should_return_name_and_flag_when_the_answer_is_good`, `should_return_each_by_its_number_when_there_are_several` (unit) |
| 3 | "No check" is only said when GitHub said it | `should_return_empty_list_when_pull_request_has_no_required_checks` (integration); `should_return_no_check_when_the_list_is_empty`, `should_return_no_check_when_the_list_of_errors_is_empty`, `should_leave_out_a_pull_request_when_it_has_no_commit`, the five rows `should_leave_out_a_pull_request_when_an_error_stands_beside_...` and `..._when_the_error_...`, the eleven rows of `TestNoCheckOfAFailedCall` (unit) |
| 4 | A pull request with more checks than a page is unknown | `should_leave_out_a_pull_request_when_it_has_more_checks_than_one_page`, `should_leave_out_a_pull_request_when_its_page_is_empty_and_there_are_more` (unit) |
| 5 | An answer that lacks a part is unreadable | `should_return_an_error_when_a_part_of_the_answer_is_not_there`, `should_return_an_error_when_a_member_is_missing` (unit) |
| 6 | The wait that GitHub asks for reaches the caller, also beside an error | `should_return_the_wait_when_github_asks_for_one`, `should_return_the_wait_beside_the_error_when_github_refuses` (unit) |
| 7 | Bad numbers start nothing | `should_start_nothing_when_the_numbers_are_not_valid` (unit) |
| 8 | The criteria 3 to 6 of M1-22 hold for the method | The tables `methods` and `arguments` have a row for it |

## 8. Verification steps

1. `git diff b65f17f fe0298d -- '*.go'` prints nothing: the reverts brought back the code that the fixes of the review
   ended with. What came after it is in the notes under "Verification".
2. The steps of section 8 of `tasks/M1-22/spec.md` pass on this branch.
3. In a scratch clone the three branches merge into `develop` in their order without a conflict, and `make ci` exits 0
   after each merge.
