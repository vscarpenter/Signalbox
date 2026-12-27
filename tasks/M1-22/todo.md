# M1-22 · Build the fake `gh` helper and the `gh` runner

Risk: high. The package starts an external program that holds the operator's GitHub credentials. A wrong argument could
ask for another repository or renew the credential, and a careless error text could carry a token into a log.

The contract is [`spec.md`](spec.md).

Branch: `feat/gh-runner`, created from `develop` at `3292098`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/gh-runner` and nothing else.

Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md`, as it is on `develop`, approves the area specs under the
owner's standing approval and not in the owner's own words. It approves them as they are on `develop` at `0800fa5`; the
last commit that changed one of them is `1282665`. `tasks/collectors/spec.md` has not changed since.

## Goal

One package starts `gh`, with fixed arguments that name the pinned repository, and says whether GitHub data is
available. Every test replaces `gh` with a fake that holds no credential.

## Scope

- `internal/collectors/ghrun`: the identity of a repository, the probe, the rate budget, the two lists of pull requests,
  one pull request by number, and the required checks.
- `internal/testutil/fakegh`: the fake program and its canned answers.
- `internal/testutil/toolscan`: the source scan for call sites of `gh`, in a form that M1-16 can use for git.
- A short section in `docs/testing.md`.

## Out of scope

Section 5 of the spec names the owner of each item.

## Plan

- [x] Read the card, the area spec, the notes of M1-14 and M1-51
- [x] Record the branch and `git status`; write this file
- [x] Spec, before any code
- [x] The fake: stub, tests, red run, code, green run
- [x] Part 1, core and probe: stub, tests, red run, code, green run
- [x] Part 2, lists and queries: stub, tests, red run, code, green run
- [x] `docs/testing.md`
- [x] Break each rule in a copy; the marker run; project checks
- [ ] Independent review, fixes, verification, merge into `develop`: not part of the implementation

## Acceptance criteria

Those of section 7 of the spec.

## Assumptions

- A name of a repository or an owner that begins with a dash is refused, as the orchestrating session asked. Whether
  GitHub allows one for a repository was not looked up.
- `hosts` null is an answer that cannot be read. The area spec speaks of an empty `hosts` only.
- An answer to H6 for a pull request that GitHub does not find leaves that one out and is no error of the call.
- GitHub's refusal because of a rate limit has the words "rate limit" on standard error of `gh`. This was not seen on a
  real answer. Without the words the call is still a failed one, and only the kind differs.

## Red run

Go 1.27.5 on linux/amd64. The stubs compile and return zero values. No run ended in a compile error.

1. The fake, commit `0c7e17b`: `go test -count=1 -tags=integration ./internal/testutil/fakegh/`, exit 1. All tests fail.
   A guard in them keeps them from starting another `gh`:
   - `should_run_with_cleared_token_variables_when_tests_use_fake_gh`: `gh is <a path outside the temporary directory>,
     want the fake: it is not started`
   - `should_fail_the_test_when_a_call_breaks_a_rule/pr_without_a_repository`: `complaint = "", exit code 0; want one
     about "--repo" and a failure`
2. Part 1, commit `dfe6d58`: `go test -count=1 -tags=integration ./internal/collectors/ghrun/
   ./internal/testutil/toolscan/`, exit 1. Among others:
   - `should_report_absent_when_gh_is_not_on_path`: `probe = {State: Login:}, <nil>; want {State:absent Login:}`
   - `should_report_unauthenticated_when_auth_status_fails/error`: `probe = {State: Login:}, <nil>; want
     {State:unauthenticated Login:}`
   - `should_pass_no_refresh_when_probe_runs`, `should_add_repo_flag_from_pinned_identity_when_any_command_runs`,
     `should_parse_output_when_exit_code_is_non_zero_but_json_is_valid`,
     `should_not_forward_token_variables_when_daemon_environment_has_them`,
     `should_return_timeout_error_when_gh_exceeds_its_deadline`
   - `should_return_typed_error_when_output_is_truncated_or_not_json/Budget`: `error = <nil> (<nil>), want an Error of
     the kind "unreadable" with a method`
   - `should_fail_when_a_gh_call_site_exists_outside_ghrun`: `call sites = [], error <nil>; want the planted one`

   These passed on the stubs, because they expect that nothing is found:
   `should_have_a_row_when_the_runner_has_a_method`, `should_find_no_gh_call_site_when_the_repository_is_scanned` and the
   seven rows `should_report_nothing_...` of `TestCallSites`. Changes to a copy made each of them fail (below).
3. Part 2, commit `2ddbd88`: `go test -count=1 -tags=integration ./internal/collectors/ghrun/`, exit 1. A first run
   ended in a panic of a test that read a check from an empty list; the test looks at the length now. In the second run
   every test and row for the four new methods fails, but for the two named below:
   - `should_reject_pull_request_number_when_it_is_not_an_integer`: `OpenPullRequests: number "text" is taken as []`
   - `should_return_empty_list_when_pull_request_has_no_checks`: `list = [], <nil>; want three pull requests`
   - `should_return_empty_list_when_pull_request_has_no_required_checks`: `answer = {RetryAfter:0s Pulls:map[]}, <nil>;
     want [{Name:unit-tests Required:false}]`

   `should_return_an_empty_list_when_there_is_no_pull_request` expects an empty list, so it passed on the stubs. So did
   `should_accept_null_when_a_pull_request_has_no_such_thing`, which expects no error. Changes to a copy made both
   of them fail.

## Green run

The same commands with `-race`, exit 0:

1. `ok github.com/vscarpenter/Signalbox/internal/testutil/fakegh 1.606s`
2. `ok .../internal/collectors/ghrun 6.479s` and `ok .../internal/testutil/toolscan 1.019s`. A row that was
   added with the code showed a mistake first: the host was lowered before its check, and the Kelvin sign became a `k`.
   The check comes first now. A test of a large answer wrote 8 MiB and took two seconds for each method; it now sets a
   small cap.
3. `ok .../internal/collectors/ghrun 3.812s`

## Each rule broken in a copy

A script changed one rule at a time in a copy of the module and ran both tiers of the three packages, 225 runs in four
batches, each run with a temporary directory of its own. The PATH of these runs held Go and the marker program below, and
no real `gh`. Of 189 changes:

| Package | Changes that a test noticed |
|---|---|
| `ghrun` | 148, among them a method without a row in the tables |
| `fakegh` | 27 |
| `toolscan` | 10, and a second package that names `gh` |

- 12 changes got past the tests at first. Commit `be6387f` adds what was missing for them: the message of a decoder in an
  error, the message about a header in an error, the path of `gh` after a probe that found none, the cause of a rate limit
  error, the zero time in the merged list, a null `closedAt`, and the variables that the fake clears. The same changes
  then failed a test.
- Two of the 189 removed a check that no input can reach on its own. The checks are gone from the code.
- One changes no behaviour: it returns other values beside an error, and the caller drops them.

## The real `gh` never starts

- The implementer did not run the real program, neither in a test nor by hand.
- A program named `gh` that writes a marker file and ends with 97 was put first on the `PATH`. Called by hand it wrote the
  marker. Then `go test -race -count=1 -tags=integration ./...` ran for the whole module with that `PATH`: exit 0 and no
  marker.
- The proof can fail: with the change "the fake does not replace the PATH" in the copy, the marker was written 67 times.

## Other checks

On linux/amd64, at the commit before the one that completes this file:

- `gofmt -l cmd internal tools` prints nothing. `go vet ./...` and `go build ./...` exit 0.
- `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` exits 0.
- `make test`, `make test-nocgo` and `make ci` exit 0. `make test` holds `go test -race ./...`.
- `GOOS=darwin GOARCH=arm64 go vet -tags=integration` for the new packages exits 0. Nothing ran on macOS.
- Statements covered: `ghrun` 100 %, `toolscan` 90 %, `fakegh` 32 %. The fake runs as a process of its own, which the
  count does not see.

## Size

Counted with `wc -l`, with comments and blank lines:

| Part | Lines |
|---|---|
| Part 1: `decode.go`, `error.go`, `host.go`, `identity.go`, `runner.go` | 400, and 388 in the commit of part 1 |
| Part 2: `pulls.go`, `required.go` | 474 |
| Only tests import it: `fakegh.go`, `program.go`, `toolscan.go` | 474 |
| Tests | 1,577 |
| Canned answers | 163 |
| `docs/testing.md` | 18 |

## Deviations

- Production code is 874 lines, over the limit of 400. It is committed in the two parts of the card's split point, and
  part 2 alone is over the limit too. The answers of six commands are decoded into types of their own. 202 of the
  lines are comments or blank.
- The first commit holds this file beside the spec, not the spec alone.
- The spec was completed after the code of part 2 (`cecc6ae`): which members can be null, a check of an unknown type, and
  a state that does not match the time of the merge. The tests for these were written before the code.
- The tests in `be6387f` came after the code they check. A broken copy showed each of them failing.

## Where the card and the area spec differ

The area spec was followed.

- The card writes `-R`; section 6.1 of the area spec writes `--repo=`. The fake accepts both.
- The card counts about 220 lines of production code.

## For later tasks

- M1-16: `toolscan.CallSites(toolscan.Repository(t), toolscan.Tool{Constant: "Git", Program: "git", Runner: ...})`, as in
  `scan_test.go` of `ghrun`. It exempts only the directory of the runner and tests. Helpers under `internal/testutil` count.
- M1-17: make the identity with `ghrun.NewIdentity`, store what `Host()`, `Owner()` and `Name()` return, and store no
  identity when it gives an error. The error names the part and never its value, so it can be logged.
- M1-23: build the identity from the stored row with `NewIdentity` too. Compare the length of a list with its limit: the
  runner does not say that a list is full. Links and branch names are as GitHub sent them.
- M1-24: a pull request that is missing from `RequiredAnswer.Pulls` is unknown and keeps its last set. An empty list of
  checks there is an answer. Check names are as GitHub sent them.
- M1-25: `RetryAfter` can be set beside an error and has no upper limit here. A canceled call is a failed one with the
  `*proc.Error` of the kind "canceled", which is no failure of the repository. Call `Probe` first: until it has found
  `gh`, every other method refuses.
- M1-26: `Status.Login` is empty when the login is unknown or over 100 characters.
- M1-47: compare the canned answers with a real `gh`: the names of the members in `hosts` and `statusCheckRollup`, the
  form of `gh api --include`, and the words of a rate limit.
- A test that needs both git and the fake builds its git fixture before `fakegh.New`.

## Last verified state

The implementer ran everything above on the commits up to `be6387f`. The later commit changes this file only. An
independent review and a verification follow; the fixer or the orchestrating session records their results here.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- A `gh` that is too old for `--no-refresh`, `--active` or `--json=hosts` gives a failed call with its exit code. The area
  spec has no health reason for it and names no oldest version of `gh`. M1-25 needs one of the two, or shows a failure
  that does not say what to do.
- One pull request or check that cannot be read makes the whole list unreadable, so a new type of check at GitHub would
  stop the polling of a repository, with a health entry, until Signalbox knows it. The other choice is to show such a
  check as unknown, which M1-24 could decide.

## Next action

An independent review of `develop...feat/gh-runner` against `spec.md`.
