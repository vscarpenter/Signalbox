# M1-22 · The `gh` runner and the fake `gh`

- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), sections 2, 5.1, 5.3, 5.4, 6 and 9. Decision record:
  [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md), decision 1. The wrapper:
  [`tasks/M1-14/spec.md`](../M1-14/spec.md) with its section 10. This file adds the shape of the Go package and the tests,
  and changes no rule of these.
- Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md` approves the area spec, as it is on `develop` at `0800fa5`
  (last changed by `1282665`), under the owner's standing approval and not in the owner's own words.
- Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.
- Split: the package has more than 400 lines of production code. This task has the identity, the runner core, the probe,
  the rate budget, the fake and the scan. M1-52 adds the lists of pull requests and the pull request by number (H3 to H5),
  M1-53 the required checks (H6). Each has a spec of its own, and the constraints of section 3 here hold for both. The
  review read all three as one change. They merge in the order M1-22, M1-52, M1-53. Nothing calls the package before
  M1-23, so each part is safe without the next.
- Card: M1-22 in `tasks/v1-plan/cards-M1.md`. Findings: V3-05, V3-16, V4-06, V2-19. Requirements: RA-027, RA-054, RA-144,
  RA-217, RA-223, RB-173. Decision: D-14, default (a).

## 1. Goal

One package starts `gh`, with fixed arguments that always name the pinned repository, and tells its callers whether
GitHub data is available, so that no working directory, no `GH_REPO` or `GH_HOST` and no name can point `gh` at another
repository and no token passes through Signalbox.

The operator's own configuration of `gh` stays in force, because section 2.2 of the area spec passes `HOME`,
`XDG_CONFIG_HOME` and `GH_CONFIG_DIR`. Two of its settings, `api_host` and `http_unix_socket`, can send a call for the
pinned host to another place (`gh config --help`). This is accepted, because they are the operator's own settings.

## 2. Inputs and outputs

### 2.1 Package `internal/collectors/ghrun`

Standard library and `internal/proc` only. Nothing calls it before M1-23.

| Name | Contract |
|---|---|
| `NewIdentity(host, owner, name)` | The pinned identity of a repository, or an error. Its fields are not exported, so there is no unchecked one. No method starts `gh` for the zero value: each refuses it, but a probe that finds no `gh` answers `absent` first. `Host()`, `Owner()` and `Name()` give the parts, the host in lower case. |
| `Options`, `DefaultOptions(dir)` | The data directory, and the values of section 5.1 of the area spec that each `gh` call needs: `GitHubTimeout`, `MaxGitHubOutputBytes`, `MaxErrorBytes`. M1-52 and M1-53 add their own. |
| `New(pool, options)` | A `Runner`. The pool is `Pools.GitHub` of `internal/proc`. |
| `Runner.Probe(ctx, repo)` | H1. A `Status`: the state `absent`, `unauthenticated` or `ready`, and the login of the active account. |
| `Runner.Budget(ctx, repo)` | H2. `Limit`, `Remaining` and `Reset` of the GraphQL budget. |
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
package can forget to call it, which would run the whole test binary again for each call. A refused call fails the test
at its end, also when the code under test swallowed the error. The fake refuses:

- every command, flag and JSON field that section 6.3 of the area spec does not have, so `--method`, `--show-token` and
  every command that writes
- a `gh pr` call without exactly one `--repo=` or `-R` with host, owner and name, and a `gh api` or `gh auth` call
  without exactly one `--hostname=` with a value
- a call that lacks what its answer stands for: `--json=`, `--include` for H6, one positive number for H5
- a probe without `--no-refresh`, a placeholder of `gh api`, and a text with "mutation" in it
- a text with `=@` in it: `gh api` reads the value of `--field=<name>=@<file>` from the file, or from standard input for
  `@-`, so a mutation or a stored token could travel unseen. By the help pages no other flag that the fake takes does so.
- any call with a token variable

It does not judge the value of another flag, such as `--limit=0`. The test of criterion 2 compares the exact arguments.

## 3. Constraints

The rules are those of section 6.1 of the area spec. How the package keeps them:

| Point | How |
|---|---|
| Commands | One exported method per command of section 6.3 of the area spec, here H1 and H2. No method takes an argument, a flag, a path or a query. No command writes. |
| Repository | From the `Identity` alone. `gh` runs in the data directory, and `GH_REPO` and `GH_HOST` are not passed to it. |
| Identity | Host: labels of letters, digits and inner dashes, 253 bytes at most. Owner and name: letters, digits, `.`, `-` and `_`, 100 at most, no leading dash, and neither `.` nor `..`. So no value has a slash, a colon, white space or a control character. |
| Values | `--flag=value`. H1 and H2 have no bare value. |
| Path of `gh` | Each probe looks it up. The path holds for every call until the next probe. Before the first probe, and after one that found nothing, a call is refused. |
| Answer | Exit code 0 or not, the JSON decides. It has to be one whole JSON value with every member that was asked for. A member that was not asked for is ignored; one that is there twice makes the answer unreadable, because two readers could take two values from it. Every other failure of the call (timeout, cancel, cut output) is an error, whatever was printed. A signal that did not come from `internal/proc` counts as an exit code: when `gh` had printed its whole answer before, the answer is read, and one that was cut is never a whole object or list. |
| Exit code | The reader of an answer gets it, for an answer that says "there is none". M1-52 and M1-53 need it. |
| Errors | The text has the method, the kind, words of this package and the text of a `*proc.Error`. It never has output, an argument or the message of the JSON decoder, which quotes its input. Standard error of `gh` could hold a token: it is searched for the words "rate limit" and then dropped. The sentence "rate limiting is not enabled" does not count. |
| Tokens | No token variable is passed (`internal/proc`). `--show-token` and `gh auth token` are not used. The members `tokenSource` and `scopes` of the probe are not read. |
| Logins | Control and direction characters are removed and a login over 100 characters counts as unknown, as section 9 of the area spec says. An unknown login is empty. |
| Dependencies | None. |

## 4. Edge cases

| Case | Result |
|---|---|
| `gh` goes away between the lookup and the start of a probe | Absent |
| The state `timeout` of the probe | A failed call. `errors.Is` finds `context.DeadlineExceeded` in it, as in a timeout of the call itself. |
| Another state, no JSON, `hosts` null, null for the host, no active account among those of the host | A failed or unreadable call, never "unauthenticated" |
| A `gh` too old for `--no-refresh`, `--active` or `--json=hosts` | It ends with a non-zero code and a message without JSON. The probe is a failed call with that exit code, neither absent nor unauthenticated. The kind does not say that the cause is the age. |
| A command fails because of a rate limit | The kind "rate limited", for M1-25 |
| An Enterprise host whose limits are off answers H2 with 404 and "Rate limiting is not enabled." | The kind "failed". The host has no limit and refused nothing, so polling goes on (section 6.8 of the area spec). The sentence is from public reports and was not seen on a host (U-9). |
| A member that was asked for is null | Unreadable. M1-52 has members that may be null. |
| H2: the limit is below 1, the rest below 0, the time of the reset below 1, or one of them is no whole number | Unreadable |
| The answer is over 8 MiB | A failed call with the `*proc.Error` of the kind "truncated" |
| Two probes at once | The later one decides which path holds |

## 5. Out of scope

| Subject | Owner |
|---|---|
| Parsing the origin into an identity, which hosts count as GitHub, storing it | M1-17. It has to make the value with `NewIdentity`, store what `Host()`, `Owner()` and `Name()` return, and store a null identity when it gives an error. |
| Building the identity again from the stored row, matching, links, the covered period of merges | M1-23, also with `NewIdentity` |
| The lists of pull requests and one by its number, H3 to H5 | M1-52, in `tasks/M1-52/spec.md` of its branch |
| The required checks, H6 | M1-53, in `tasks/M1-53/spec.md` of its branch |
| Meaning of check states, the kept required set, cut lists of checks in H3 and H5 | M1-24 |
| The record per host, the schedule, the reserve, waiting, health reasons | M1-25 |
| Storing the login as the operator's | M1-26 |
| The scan for git call sites | M1-16, with the package `internal/testutil/toolscan` |
| Comparing the canned answers with a real `gh` | The owner, at gate M1-47 |

## 6. Data-loss recovery

Not applicable: the package writes nothing, and no command of it changes anything on GitHub. Nothing calls it before
M1-23, so a revert of the merge undoes everything.

Rollback: revert the merge of M1-53, then the one of M1-52, then this one.

## 7. Acceptance criteria

"Unit" tests start no process.

| # | Criterion | Tests |
|---|---|---|
| 1 | The probe tells absent, unauthenticated and ready apart, and a failed call from all three | `should_report_absent_when_gh_is_not_on_path`, `should_report_unauthenticated_when_auth_status_fails`, `should_pass_no_refresh_when_probe_runs`, `should_find_gh_again_when_it_appears`, `should_report_a_failed_call_when_gh_is_too_old` (integration); `should_report_a_failed_call_when_the_probe_has_no_clear_answer` (unit) |
| 2 | Each command has the arguments of section 6.3 of the area spec and names the pinned host, an Enterprise host too. A new method without a row fails the test | `should_add_repo_flag_from_pinned_identity_when_any_command_runs` (integration) |
| 3 | A bad identity starts nothing | `should_refuse_an_identity_when_a_part_is_not_valid`, `should_start_nothing_when_the_identity_is_the_zero_value`, `should_report_absent_when_there_is_no_gh_and_no_identity` (unit) |
| 4 | The JSON decides, not the exit code. A cut, invalid or incomplete answer is a typed error and no partial result | `should_parse_output_when_exit_code_is_non_zero_but_json_is_valid` (integration); `should_return_typed_error_when_output_is_truncated_or_not_json`, `should_return_an_error_when_a_member_is_missing`, `should_return_an_error_when_a_member_is_there_twice`, `should_ignore_a_member_when_it_was_not_asked_for`, `should_read_the_answer_when_a_signal_ended_gh`, `should_give_the_exit_code_to_the_reader_when_gh_has_ended` (unit) |
| 5 | No token variable reaches `gh`, and no error holds what `gh` printed | `should_not_forward_token_variables_when_daemon_environment_has_them` (integration); `should_hold_no_output_when_a_call_fails` (unit) |
| 6 | A `gh` that hangs is ended at its deadline | `should_return_timeout_error_when_gh_exceeds_its_deadline` (integration) |
| 7 | A host without a rate limit is not taken for one that refuses | `should_report_a_failed_call_when_the_host_has_no_rate_limit`, `should_report_a_rate_limit_when_the_complaint_names_both` (unit) |
| 8 | The fake isolates a test, refuses what section 2.2 says and reports it | `should_run_with_cleared_token_variables_when_tests_use_fake_gh`, `should_fail_the_test_when_a_call_breaks_a_rule` (integration, `internal/testutil/fakegh`) |
| 9 | Outside `internal/collectors/ghrun` no code that is not a test starts `gh` or lets another package name it, but for the forms named below. The scan for git reports nothing here | `should_fail_when_a_gh_call_site_exists_outside_ghrun`, `should_not_find_this_package_when_git_is_scanned` (unit), and the tables of `internal/testutil/toolscan` |
| 10 | The scans of `internal/proc`, `internal/clock` and `internal/testutil/homeguard` still pass | `make test` |

The scan decides per directory. When one file there that is no test imports `internal/proc`, it looks at all files that
are no tests, because Go accepts a plain `"gh"` for a `proc.Tool` also in a file without the import. A directory below
the runner is another package and is looked at. The scan reports:

- the constant `GitHubCLI` of `internal/proc`, whatever the import is called there, and the literal `"gh"`. A field, a
  method or a constant of another package with the same name is not reported: for git the name is `Git`, and the wire
  contract has a member that is called so. Beside a dot import a key with this name is reported, because it can be the
  key of a map.
- the type `proc.Tool` in every place, whichever tool it is for: a parameter, a result, a field, a variable, a list,
  another name for it, a conversion. A package without the import can give `"gh"` to such a parameter or field, and a
  conversion takes any text. Only the conversion of a literal, such as `proc.Tool("git")`, is left out.
- a type that is declared as `proc.Spec`, or as a pointer, list or map of it: a package that knows its name can write a
  `Spec` without the import

A `proc.Spec` as a parameter, a field or a result is not reported, because every runner needs one. The runner of
another tool, which names only its own, is not reported either.

These forms still get past it, and a reviewer has to see them. The comment of `toolscan.CallSites` has the same list, and
each has a row in `should_miss_...` that fails when the scan finds it one day:

- a name that is put together, as in `proc.Spec{Tool: "g" + "h"}`
- a constant of a package that does not import `internal/proc`
- `internal/proc` itself, which has no such import: a helper there can name `gh`
- in such a package, a `proc.Tool` that it reaches without the name of a type: the field of a `Spec` that it gets from a
  function, a variable or a struct of another package, or the parameter of a function that is handed on, as in
  `var Find = proc.Find`
- a type parameter: a conversion to one, and a generic type of `proc.Spec`
- a `Tool` that reflection writes, as `encoding/json` does
- a `Tool` that is written through a pointer, as in `*(*string)(&spec.Tool) = name`
- a `Spec` of another tool that starts `gh` all the same, by its `Path` or because that program does
- a package in a directory `testdata`, which another one can import
- a package in a directory that begins with a dot, for the same reason

## 8. Verification steps

From the repository root:

1. `go test -race -count=1 ./internal/collectors/ghrun/ ./internal/testutil/...`, then the same with `-tags=integration`
2. The same with a program named `gh` first on the `PATH` that writes a marker: no marker appears.
3. `make test`, `make test-nocgo`, `make ci`
4. Each rule of section 3 and 4 broken on purpose in a copy: a test fails.
5. An independent review of the diff against this file, before the merge into `develop`
