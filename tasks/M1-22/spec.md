# M1-22 · The `gh` runner and the fake `gh`

- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), sections 2, 5.1, 5.3, 5.4, 6 and 9. Decision record:
  [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md), decision 1. The wrapper:
  [`tasks/M1-14/spec.md`](../M1-14/spec.md) with its section 10. This file adds the shape of the Go package and the tests,
  and changes no rule of these.
- Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area spec, as it is on `develop` at `0800fa5`
  (last changed by `1282665`), under the owner's standing approval and not in the owner's own words.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.
- Card: M1-22 in `tasks/v1-plan/cards-M1.md`. Findings: V3-05, V3-16, V4-06, V2-19. Requirements: RA-027, RA-054, RA-144,
  RA-217, RA-223, RB-173. Decision: D-14, default (a).

## 1. Goal

One package starts `gh`, with fixed arguments that always name the pinned repository, and tells its callers whether GitHub
data is available, so that no working directory, no `GH_REPO` or `GH_HOST` and no name can point `gh` at another
repository and no token passes through Signalbox.

The operator's own configuration of `gh` stays in force, because section 2.2 of the area spec passes `HOME`,
`XDG_CONFIG_HOME` and `GH_CONFIG_DIR`. Two of its settings, `api_host` and `http_unix_socket`, can send a call for the
pinned host to another place (`gh config --help`). This is accepted: whoever can write that file already has the login.

## 2. Inputs and outputs

### 2.1 Package `internal/collectors/ghrun`

Standard library, `internal/proc` and `internal/gitparse` only. Nothing calls it before M1-23.

| Name | Contract |
|---|---|
| `NewIdentity(host, owner, name)` | The pinned identity of a repository, or an error. Its fields are not exported, so there is no unchecked one; the zero value is refused by every method. `Host()`, `Owner()` and `Name()` give the parts, the host in lower case. |
| `Options`, `DefaultOptions(dir)` | The data directory, and the values of section 5.1 of the area spec that a `gh` call needs: `GitHubTimeout`, `MaxGitHubOutputBytes`, `MaxErrorBytes`, `OpenListLimit`, `MergedListLimit`, `RequiredQueryPulls`. |
| `New(pool, options)` | A `Runner`. The pool is `Pools.GitHub` of `internal/proc`. |
| `Runner.Probe(ctx, repo)` | H1. A `Status`: the state `absent`, `unauthenticated` or `ready`, and the login of the active account. |
| `Runner.Budget(ctx, repo)` | H2. `Limit`, `Remaining` and `Reset` of the GraphQL budget. |
| `Runner.OpenPullRequests(ctx, repo)` | H3. Pull requests with their checks. |
| `Runner.MergedPullRequests(ctx, repo)` | H4. Pull requests with the time of the last update, the time of the merge and the merging login. |
| `Runner.PullRequest(ctx, repo, number)` | H5. One pull request with its state and its checks. |
| `Runner.RequiredChecks(ctx, repo, numbers)` | H6. Per pull request the head commit and each check with its name and whether it is required, and the `Retry-After` of the answer. |
| `Error` | `Method` and `Kind`: refused, failed, unreadable, rate limited. |

Each method takes the identity. H1 and H2 use only its host.

### 2.2 Package `internal/testutil/fakegh`

Only tests import it.

| Name | Contract |
|---|---|
| `New(t)` | Puts an executable named `gh` into a temporary directory that becomes the whole `PATH`. `HOME`, `XDG_CONFIG_HOME` and `GH_CONFIG_DIR` lie in the temporary directory of the test. The four token variables of `gh`, `GH_HOST`, `GH_REPO`, `XDG_RUNTIME_DIR` and `DBUS_SESSION_BUS_ADDRESS` are unset. All of it ends with the test. |
| `Fake.Answer(answer, words...)` | The answer to a call that has all these words among its arguments. The newest one that fits counts. Without any, each command of section 6.3 of the area spec has a healthy one. |
| `Fake.Calls()` | Each call: its arguments, the names of its environment variables, its directory. |
| `Fake.Remove()`, `Fake.Install()` | Take `gh` off the `PATH`, and put it back. |
| `Canned(name)` | A canned answer. They are written by hand from sections 6 and 7 of the area spec, with invented owners and repositories. None is a recording. |

The fake is the test binary itself, under the name `gh`. The package looks at that name in its `init`, so no test
package can forget to call it, which would run the whole test binary again for each call. A refused call fails the test at
its end, also when the code under test swallowed the error. The fake refuses:

- every command, flag and JSON field that section 6.3 of the area spec does not have, so `--method`, `--show-token` and
  every command that writes
- a `gh pr` call without exactly one `--repo=` or `-R` with host, owner and name, and a `gh api` or `gh auth` call without
  exactly one `--hostname=` with a value
- a call that lacks what its answer stands for: `--json=`, `--include` for H6, one positive number for H5
- a probe without `--no-refresh`, a placeholder of `gh api`, and a text with "mutation" in it
- any call with a token variable

It does not judge the value of another flag, such as `--limit=0`. The test of criterion 2 compares the exact arguments.

## 3. Constraints

The rules are those of section 6.1 of the area spec. How the package keeps them:

| Point | How |
|---|---|
| Commands | One exported method per row of section 6.3 of the area spec. No method takes an argument, a flag, a path or a query. No command writes. |
| Repository | From the `Identity` alone. `gh` runs in the data directory, and `GH_REPO` and `GH_HOST` are not passed to it. |
| Identity | Host: labels of letters, digits and inner dashes, 253 bytes at most. Owner and name: letters, digits, `.`, `-` and `_`, 100 at most, no leading dash, and neither `.` nor `..`. So no value has a slash, a colon, white space or a control character. |
| Values | `--flag=value`. The number of H5 is the only bare value, and it is positive. The text of the query is fixed but for the count of pull requests; owner, name and numbers travel as variables. |
| Path of `gh` | Each probe looks it up. The path holds for every call until the next probe. Before the first probe, and after one that found nothing, a call is refused. |
| Answer | Exit code 0 or not, the JSON decides. It has to be one whole JSON value with every member that was asked for. A member that was not asked for is ignored; one that is there twice makes the answer unreadable, because two readers could take two values from it. Every other failure of the call (timeout, cancel, cut output) is an error, whatever was printed. |
| Errors | The text has the method, the kind, words of this package and the text of a `*proc.Error`. It never has output, an argument or the message of the JSON decoder, which quotes its input. Standard error of `gh` could hold a token: it is searched for the words "rate limit" and then dropped. The sentence "rate limiting is not enabled" does not count. |
| Tokens | No token variable is passed (`internal/proc`). `--show-token` and `gh auth token` are not used. The members `tokenSource` and `scopes` of the probe are not read. |
| Logins | Control and direction characters are removed and a login over 100 characters counts as unknown, as section 9 of the area spec says. An unknown login is empty. |
| Other texts | Branch, link, check name, workflow and state are given as GitHub sent them. The caller applies the rules of section 9 of the area spec before it stores, logs or shows one. No title or body is asked for. |
| Dependencies | None. |

## 4. Edge cases

| Case | Result |
|---|---|
| `gh` goes away between the lookup and the start of a probe | Absent |
| The state `timeout` of the probe | A failed call. `errors.Is` finds `context.DeadlineExceeded` in it, as in a timeout of the call itself. |
| Another state, no JSON, `hosts` null, no active account among those of the host | A failed or unreadable call, never "unauthenticated" |
| A `gh` too old for `--no-refresh`, `--active` or `--json=hosts` | It ends with a non-zero code and a message without JSON. The probe is a failed call with that exit code, neither absent nor unauthenticated. The kind does not say that the cause is the age. |
| A command fails because of a rate limit | The kind "rate limited", for M1-25 |
| An Enterprise host whose limits are off answers H2 with 404 and "Rate limiting is not enabled." | The kind "failed". The host has no limit and refused nothing, so polling goes on (section 6.8 of the area spec). The sentence is from public reports and was not seen on a host (U-9). |
| `statusCheckRollup` is null or empty | An empty list of checks |
| A pull request in one of the lists lacks a member, or has a number below 1, a head that is no object id, no branch or no creation time | The whole answer is unreadable: a shorter list would look whole. |
| A member that was asked for is null | Unreadable, except for the owner of the head, the author, the merging login, `mergedAt` and `closedAt` of H5, and the checks: there null says that GitHub knows none. The members of a check have a row of their own. |
| A check of another type, or without a name | Unreadable: the check that is left out could be the failed one. |
| A check run without the member `status`, `conclusion` or `startedAt`, or a commit status without `state` | Unreadable. The names of the members were written by hand (U-4); a wrong one would otherwise read as `unknown` for ever. Each may be empty, but an empty text is no time: section 7.1 of the area spec makes a state that is not in its table `unknown`. `conclusion` may be null too, as in a run that goes on, and so may `startedAt`, as in one that has not started. |
| H5 answers with another number, another state than `OPEN`, `CLOSED` and `MERGED`, or a state that does not match `mergedAt` | Unreadable |
| H6: one pull request is null, or has more than 100 checks | It is missing from the result, and its last known set holds. The others are returned: one large pull request would otherwise hide the required checks of every other. |
| H6: the answer has an entry in `errors`, and a pull request in it has no commit, a null rollup or an empty list | That pull request is missing from the result, so unknown. GitHub gives null and an error for a field that it could not read, and such a null looks like "no check". Which pull request the error is about does not matter: nothing vouches for its path. One with checks is returned. Whether GitHub answers like this was not tried. |
| H6: the repository is null, or a member is missing or null where the query cannot give null | Unreadable |
| H6: no commit, or no check on it, and no entry in `errors` | An empty list |
| `Retry-After` beside a failure of H6 | Returned with the error. A value that is no whole number of seconds counts as none. |
| More numbers than `RequiredQueryPulls`, or none | Refused |
| A number that is no positive integer | As an argument the compiler refuses a text, and the method refuses 0 and below. In an answer it makes the answer unreadable. |
| The answer is over 8 MiB | A failed call with the `*proc.Error` of the kind "truncated" |
| Two probes at once | The later one decides which path holds |

## 5. Out of scope

| Subject | Owner |
|---|---|
| Parsing the origin into an identity, which hosts count as GitHub, storing it | M1-17. It has to make the value with `NewIdentity`, store what `Host()`, `Owner()` and `Name()` return, and store a null identity when it gives an error. |
| Building the identity again from the stored row, matching, links, the covered period of merges | M1-23, also with `NewIdentity` |
| Meaning of check states, the kept required set, cut lists of checks in H3 and H5 | M1-24 |
| The record per host, the schedule, the reserve, waiting, health reasons | M1-25 |
| Storing the login as the operator's | M1-26 |
| The scan for git call sites | M1-16, with the package `internal/testutil/toolscan` |
| Comparing the canned answers with a real `gh` | The owner, at gate M1-47 |

## 6. Data-loss recovery

Not applicable: the package writes nothing, and no command of it changes anything on GitHub. Nothing calls it before M1-23,
so a revert of the merge undoes everything.

## 7. Acceptance criteria

"Unit" tests start no process.

| # | Criterion | Tests |
|---|---|---|
| 1 | The probe tells absent, unauthenticated and ready apart, and a failed call from all three | `should_report_absent_when_gh_is_not_on_path`, `should_report_unauthenticated_when_auth_status_fails`, `should_pass_no_refresh_when_probe_runs`, `should_find_gh_again_when_it_appears`, `should_report_a_failed_call_when_gh_is_too_old` (integration); `should_report_a_failed_call_when_the_probe_has_no_clear_answer` (unit) |
| 2 | Each command has the arguments of section 6.3 of the area spec and names the pinned repository, an Enterprise host too. A new method without a row fails the test | `should_add_repo_flag_from_pinned_identity_when_any_command_runs` (integration) |
| 3 | A bad identity, number or list of numbers starts nothing | `should_refuse_an_identity_when_a_part_is_not_valid`, `should_reject_pull_request_number_when_it_is_not_an_integer`, `should_start_nothing_when_the_identity_is_the_zero_value` (unit) |
| 4 | The JSON decides, not the exit code. A cut, invalid or incomplete answer is a typed error and no partial result | `should_parse_output_when_exit_code_is_non_zero_but_json_is_valid`, `should_return_empty_list_when_pull_request_has_no_checks` (integration); `should_return_typed_error_when_output_is_truncated_or_not_json`, `should_return_an_error_when_a_member_is_missing`, `should_return_an_error_when_a_member_is_there_twice`, `should_ignore_a_member_when_it_was_not_asked_for` (unit) |
| 5 | No token variable reaches `gh`, and no error holds what `gh` printed | `should_not_forward_token_variables_when_daemon_environment_has_them` (integration); `should_hold_no_output_when_a_call_fails` (unit) |
| 6 | A `gh` that hangs is ended at its deadline | `should_return_timeout_error_when_gh_exceeds_its_deadline` (integration) |
| 7 | The fake isolates a test, refuses what section 2.2 says and reports it | `should_run_with_cleared_token_variables_when_tests_use_fake_gh`, `should_fail_the_test_when_a_call_breaks_a_rule` (integration, `internal/testutil/fakegh`) |
| 8 | Outside `internal/collectors/ghrun` no code that is not a test starts `gh` | `should_fail_when_a_gh_call_site_exists_outside_ghrun` (unit) |
| 9 | The scans of `internal/proc`, `internal/clock` and `internal/testutil/homeguard` still pass | `make test` |

The scan decides per directory. When one file there that is no test imports `internal/proc`, it looks at all files that are
no tests, because Go accepts a plain `"gh"` for a `proc.Tool` also in a file without the import. It reports the name
`GitHubCLI`, the literal `"gh"`, and a conversion `proc.Tool(x)` of anything but a literal, whichever tool that gives. A
helper that takes the name as a text from another package is found by that conversion. A directory below the runner is
another package and is looked at.

Four forms still get past it, and a reviewer has to see them: a name that is put together without a conversion, as in
`proc.Spec{Tool: "g" + "h"}`; a constant of a package that does not import `internal/proc`; a conversion that calls the
type by another name; and a `Spec` whose `Path` is another program than its `Tool`.

## 8. Verification steps

From the repository root:

1. `go test -race -count=1 ./internal/collectors/ghrun/ ./internal/testutil/...`, then the same with `-tags=integration`
2. The same with a program named `gh` first on the `PATH` that writes a marker: no marker appears.
3. `make test`, `make test-nocgo`, `make ci`
4. Each rule of section 3 and 4 broken on purpose in a copy: a test fails.
5. An independent review of the diff against this file, before the merge into `develop`
