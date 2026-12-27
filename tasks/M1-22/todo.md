# M1-22 · Build the fake `gh` helper and the `gh` runner

Risk: high. The package starts an external program that holds the operator's GitHub credentials. A wrong argument could
ask for another repository or renew the credential, and a careless error text could carry a token into a log.

The contract is [`spec.md`](spec.md).

Branch: `feat/gh-runner`, created from `develop` at `3292098`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/gh-runner` and nothing else.

The card also has the lists of pull requests and the required checks. They are M1-52 on `feat/gh-pull-lists` and M1-53
on `feat/gh-required-checks`, each stacked on the one before. The orchestrating session split them off on 2026-12-27,
after the review, under the plan's rule for a task that goes over 400 lines of production code. The implementation, the
review and its fixes were done on the whole.

Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md`, as it is on `develop`, approves the area specs under the
owner's standing approval and not in the owner's own words. It approves them as they are on `develop` at `0800fa5`; the
last commit that changed one of them is `1282665`. `tasks/collectors/spec.md` has not changed since.

## Goal

One package starts `gh`, with fixed arguments that name the pinned repository, and says whether GitHub data is
available. Every test replaces `gh` with a fake that holds no credential.

## Scope

- `internal/collectors/ghrun`: the identity of a repository, the runner core, the probe and the rate budget
- `internal/testutil/fakegh`: the fake program and its canned answers, those for M1-52 and M1-53 included
- `internal/testutil/toolscan`: the source scan for call sites of `gh`, in a form that M1-16 can use for git
- A short section in `docs/testing.md`

Out of scope: section 5 of the spec names the owner of each item.

## Plan

- [x] Read the card, the area spec, the notes of M1-14 and M1-51
- [x] Record the branch and `git status`; write this file
- [x] Spec, before any code
- [x] The fake: stub, tests, red run, code, green run
- [x] Core and probe: stub, tests, red run, code, green run
- [x] Lists and queries: now with M1-52 and M1-53
- [x] `docs/testing.md`
- [x] Break each rule in a copy; the marker run; project checks
- [x] Independent review and its fixes
- [x] Move the lists to M1-52 and the required checks to M1-53; run everything on what is left
- [x] Verification of the three parts, by an agent that wrote none of them: three important findings and three nits
- [x] The fixes of these findings
- [x] Second verification: a look at the fixes, by an agent that wrote none of them. Two important findings and two nits
- [x] The changes for these four, each on the branch that it belongs to
- [ ] Merge into `develop`, directly followed by M1-52 and M1-53

## Acceptance criteria

Those of section 7 of the spec.

## Assumptions

- A name of a repository or an owner that begins with a dash is refused, as the orchestrating session asked. Whether
  GitHub allows one for a repository was not looked up.
- `hosts` null is an answer that cannot be read. The area spec speaks of an empty `hosts` only.
- GitHub's refusal because of a rate limit has the words "rate limit" on standard error of `gh`. This was not seen on a
  real answer. Without the words the call is still a failed one, and only the kind differs.
- An Enterprise host whose limits are off says "Rate limiting is not enabled". The review found the sentence in two
  public reports. With another sentence the kind would be "rate limited" again if it holds the words "rate limit".

## Red run

Go 1.27.5 on linux/amd64. The stubs compile and return zero values. No run ended in a compile error.

1. The fake, commit `0c7e17b`: `go test -count=1 -tags=integration ./internal/testutil/fakegh/`, exit 1. All tests fail.
   A guard in them keeps them from starting another `gh`:
   - `should_run_with_cleared_token_variables_when_tests_use_fake_gh`: `gh is <a path outside the temporary directory>,
     want the fake: it is not started`
   - `should_fail_the_test_when_a_call_breaks_a_rule/pr_without_a_repository`: `complaint = "", exit code 0; want one
     about "--repo" and a failure`
2. The core, commit `dfe6d58`: `go test -count=1 -tags=integration ./internal/collectors/ghrun/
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

For the review, against the code before each fix, exit 1:

1. R-2, commit `86eee07`: `should_report_a_failed_call_when_the_host_has_no_rate_limit`: `error = ... Kind:"rate limited"
   ..., want an Error of the kind "failed" with a method`
2. R-4, commit `815bc0a`: eight rows of `TestCallSites`, among them
   `should_report_the_line_when_another_file_of_the_package_has_the_import`: `call sites = [], want
   ["internal/a/use.go:3"]`, and `should_report_the_conversion_when_the_name_comes_from_another_package`: `call sites =
   [], want ["internal/a/a.go:5"]`
3. R-6, commit `7aa8506`: 41 rows of `should_fail_the_test_when_a_call_breaks_a_rule` (its message says 39; two were
   added before the commit). Among them `repository_without_a_host`: `complaint = "", reason "", exit code 0; want a
   reason about "--repo" and a failure`

For the verification, against the code before each fix, exit 1:

1. V-1, commit `7a978ca`: 22 rows of `TestCallSites`, among them
   `should_report_the_parameter_when_another_package_gives_the_name`: `call sites = [], want ["internal/a/a.go:5"]`, and
   the same for a field and for an alias of `proc.Spec`
2. V-2, commit `81b9c7d`: four rows of `should_fail_the_test_when_a_call_breaks_a_rule`, among them `query_from_a_file`:
   `complaint = "", reason "", exit code 0; want a reason about "=@" and a failure`
3. V-6 (c), commit `cef0db6`: `should_report_a_failed_call_when_the_probe_has_no_clear_answer`: `error = <nil> (<nil>),
   want an Error of the kind "unreadable" with a method`. With it the exit code that M1-53 needs, against a stub that says
   0: `should_give_the_exit_code_to_the_reader_when_gh_has_ended`: `exit code = 0, <nil>; want 1`

For the second verification, commit `a9fa50e` against the code before `2dea9ad`, exit 1: three rows of `TestCallSites`,
among them `should_report_nothing_when_a_member_has_the_name_of_the_constant`: `call sites = ["a.go:5" "a.go:7" "a.go:9"
"a.go:11"], want []`. The two rows for the constant as the key of a map passed, because they say what the fix has to
leave alone.

## Green run

The same commands with `-race`, exit 0:

1. `ok github.com/vscarpenter/Signalbox/internal/testutil/fakegh 1.606s`
2. `ok .../internal/collectors/ghrun 6.479s` and `ok .../internal/testutil/toolscan 1.019s`. A row that was
   added with the code showed a mistake first: the host was lowered before its check, and the Kelvin sign became a `k`.
   The check comes first now. A test of a large answer wrote 8 MiB and took two seconds for each method; it now sets a
   small cap.
3. After each fix of the review and of the two verifications: `ok` for all three packages, both tiers.

## Each rule broken in a copy

A script outside the repository changed one rule at a time in a copy of the module and ran both tiers of the three
packages, each run with a temporary directory of its own. The unchanged copy passed first. The PATH of the runs held Go
and the marker program below, and no real `gh`. There are four lists: 190 changes of the implementer, 18 of the reviewer,
67 of the first fixer, and those of the second one to what the fixes of the verification added. On this part alone, with the
code of `98cb2d6`:

| List | Changes that apply here | A test fails |
|---|---|---|
| Implementer | 114 | 114 |
| Reviewer | 11 | 10 |
| First fixer | 49, one of them only for the core: a null member is accepted | 48 |
| Second fixer | 23 | 22 |

The others are about files of M1-52 and M1-53, or the text they change is gone. 15 entries of the first three
lists were rewritten to the text that has the same rule now. `tasks/M1-53/todo.md` has the run on the
whole. These three go unnoticed and stay:

| Change | Why it stays |
|---|---|
| Reviewer: the words of a rate limit count only beside a non-zero exit code | No rule says which kind an unreadable answer with exit code 0 and such words has |
| First fixer: the scan leaves out a directory that it cannot read | The walk reads the same directory again and gives the error itself |
| Second fixer: a call with a literal and more arguments counts as a conversion | A conversion has one argument, so no such code compiles |

- 12 of the implementer's changes got past the tests at first. Commit `be6387f` adds what was missing for them. 5 of the
  fixer's did, and `37f6dfd` adds a row for each. The same changes then failed a test.
- The change "an end by a signal counts as no answer" of the reviewer went unnoticed until the verification. The spec has a
  rule for it now, and a test. One of the second fixer's changes got past too, and `98cb2d6` adds a row for it.
- The reviewer's finding R-5 named two more, which are with the parts that they belong to.

## Review

An independent agent reviewed the whole at `68991a0` on 2026-12-27: 5 important findings and 3 nits, none blocking. The
orchestrating session took all of them up. R-1 and a part of R-5 are in `tasks/M1-53/todo.md`, R-7 and the other part of
R-5 in `tasks/M1-52/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-2: a host without rate limits is reported as "rate limited" | important | fixed in `ee582f2`: the sentence "rate limiting is not enabled" does not count | Red run above. A complaint that names both still gives "rate limited" (test). |
| R-3: 874 lines need a split, and the core fits only after moves | important | split as described above; `flag` is in `pulls.go`, and each option of a list or query comes with its part | Size, below |
| R-4: the scan misses a call site when the name and the import are in different files | important | fixed in `053ce85`: it decides per directory and reports a conversion of anything but a literal. A directory below the runner is looked at too, which the finding did not ask for. | Red run above. `spec.md` and the comment name four forms that still get past. |
| R-6: the fake accepts calls that name no repository or host | nit | fixed in `be6c770`: a table of the commands, flags and fields of section 6.3; everything else is refused | Red run above. `docs/testing.md` says what is not checked. |
| R-8: the spec leaves the configuration of `gh` out | nit | fixed in `spec.md` section 1, and the package comment. Sections 2.2 and 6 of the area spec claim no more than they should and were left alone. | `gh config --help`, read with an empty configuration, lists `api_host` and `http_unix_socket` |

## Verification

An independent agent verified the three parts on 2026-12-27, at `f1015dd`, `94b92e3` and `fe0298d`. The orchestrating
session decided how each finding is settled.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-1: a tool or a `Spec` that a second package takes, and that a third one names, gets past the scan | important | fixed: every use of the type `proc.Tool` is reported but the conversion of a literal, and each type that is declared as `proc.Spec` or as a pointer, list or map of it. A directory named like a test file is looked at too. | Red run above. A scratch copy with the reported and the missed forms compiled, and the scan gave what `spec.md` says. The scan for git reports nothing in `ghrun`. |
| V-2: the fake answers a value that `gh` reads from a file | important | fixed: `=@` is refused in every argument | Red run above. The help pages of `gh api`, `gh pr list`, `gh pr view` and `gh auth status` name a file, among the flags that the fake takes, for `--field` alone. |
| V-3: a failed call without `errors` reads as "nothing is required" | important | fixed in M1-53; the exit code reaches the reader here | `tasks/M1-53/todo.md` |
| V-4: a commit list with more than one entry | nit | fixed in M1-53 | `tasks/M1-53/todo.md` |
| V-5: a list of 100 checks can be a cut one | nit | said in M1-52 where a caller reads it | `tasks/M1-52/todo.md` |
| V-6 (a): `Probe` does not refuse the zero identity when there is no `gh` | nit | the comment and section 2.1 say what happens | `should_report_absent_when_there_is_no_gh_and_no_identity` |
| V-6 (b): a signal after a whole answer | nit | the comment and section 3 say that it counts as an exit code | `should_read_the_answer_when_a_signal_ended_gh` |
| V-6 (c): null for a host reads as a logout | nit | fixed: unreadable, like null for `hosts` | Red run above |

In the rows of the scan where one file only brings the import, that file has another declaration now, one that is not
reported itself. So each row still shows one rule, and no expected value of an earlier row changed.

## Second verification

An independent agent looked at the fixes on 2026-12-27, at `110b9b6`, `6d0b0eb` and `1a15de7`. All seven earlier points
are fixed: the six above and the one that `tasks/M1-53/todo.md` calls its own finding. Four points were open, and the
orchestrating session took all of them up:

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| W-1: the scan reports every identifier with the name of the constant. For git that is `Git`, so a health entry with a member `git` or a call of `gitfix.Fixture.Git` would fail the scan of M1-16 | important | fixed in `2dea9ad`: the constant counts only as the import names it | Red run above. The scan for git on the tree of M1-15, `215f330`, gave 22 places, 21 of them wrong. It gives one now, a real `proc.Find(proc.Git)`. |
| W-2: an empty or short answer of a `gh` that failed is believed by the three lists | important | fixed in M1-52, with a sentence in section 6.1 of the area spec. Section 3 of `spec.md` here says that M1-52 needs the exit code too. | `tasks/M1-52/todo.md` |
| W-3: three more forms get past the scan, and neither text names them | nit | named in `1319789`, in the comment of `CallSites` and in section 7 of `spec.md` | A row in `should_miss_...` for each. The pointer and the directory were tried with `go run`. |
| W-4: two sentences in the notes of M1-53 are not right | nit | corrected in M1-53 | `tasks/M1-53/todo.md` |

- The change that the verifier proposed for W-1 was not taken as it was. With it the scan no longer saw the constant as
  the key of a map beside a dot import, as in `map[any]string{GitHubCLI: "x"}`, which it had seen before.
  `should_report_the_line_when_the_constant_is_a_key_beside_a_dot_import` fails with that change. The price is a false
  report for a member of that name that is set beside a dot import.
- Eight rules of the new code were broken in a copy, one at a time, and a test failed each time. The four lists above
  did not run again.

## The real `gh` never starts

- The implementer did not run the real program, neither in a test nor by hand. The reviewer, the verifier and the fixers
  read its help pages, with an empty configuration directory and no token variable.
- A program named `gh` that writes a marker file and ends with 97 was put first on the `PATH`. Called by hand it wrote the
  marker. Then `go test -race -count=1 -tags=integration ./...` ran for the whole module with that `PATH`: exit 0 and no
  marker.
- The proof can fail: with the change "the fake does not replace the PATH" in the copy, the marker was written 67 times.
- On this part alone, at `d91cff2`, at `98cb2d6` and at `426d9bc`, every check below ran with such a program first on
  the `PATH`: no marker. With the change above it was written 37 times.

## Checks

On this part alone, at `426d9bc`, on linux/amd64, all exit 0: `go build ./...`, `CGO_ENABLED=0 go build -o /dev/null
./cmd/signalbox`, `go vet ./...` with and without `-tags=integration`, `make ci`, which has `make test` in it, `make
test-nocgo`, `go test -race -count=1 -tags=integration` for the three packages, and `GOOS=darwin GOARCH=arm64 go vet
-tags=integration` for them. At `98cb2d6` the tests of the three packages also ran with `-count=10`. After the first
removal, `c94f97f`, `go build`, `go vet` and both tiers of the three packages under the race detector exit 0 too.

These print nothing: `gofmt -l cmd internal tools`, `git diff --stat develop...HEAD -- go.mod go.sum`, `git diff --check
develop...HEAD`, `git status --porcelain`.

Statements covered in `ghrun`: 100 %. The fake runs as a process of its own, which the count does not see.

Not checked: macOS, where only `go vet` was run for it, a release of Go other than 1.27.5, and a real `gh`.

## Size

By `wc -l`, with comments and blank lines, against `develop`:

| Part | Lines |
|---|---|
| Production code: `decode.go` 36, `error.go` 40, `host.go` 175, `identity.go` 48, `runner.go` 97 | 396 |
| Only tests import it: `fakegh.go` 190, `program.go` 258, `toolscan.go` 241 | 689 |
| Canned answers, those for M1-52 and M1-53 included | 163 |
| Tests | 1,384 |
| `docs/testing.md` | 24 |

## Deviations

- Size, and the split above. The whole had 893 lines of production code by `wc -l` after the fixes of the review, 874
  before them. `tasks/M1-52/todo.md` and `tasks/M1-53/todo.md` have the count of their parts.
- The reader of an answer has one more parameter, the exit code. It is for M1-52 and M1-53, and the core itself does
  not use it.
- The first commit holds this file beside the spec, not the spec alone.
- The tests in `be6387f` came after the code they check. A broken copy showed each of them failing. The same holds for
  the five rows that the fixer added last.
- No dependency was added.

## Where the card and the area spec differ

The area spec was followed.

- The card writes `-R`; section 6.1 of the area spec writes `--repo=`. The fake accepts both.
- The card counts about 220 lines of production code.

## For later tasks

- M1-16: `toolscan.CallSites(toolscan.Repository(t), toolscan.Tool{Constant: "Git", Program: "git", Runner: ...})`, as in
  `scan_test.go` of `ghrun`. It exempts only the directory of the runner, not those below it, and tests. Helpers under
  `internal/testutil` count. In a package that imports `internal/proc` every literal `"git"` is reported, also one that
  is no program, and so is each use of the type `proc.Tool` but the conversion of a literal. A runner needs none: it
  takes a `proc.Spec` in its fields and parameters, which is not reported. A type that is declared as `proc.Spec` is. The
  scan for `gh` looks at the git runner too, and the other way round.
- M1-16: `internal/testutil/gitvectors` of M1-15 starts git by `proc.Find(proc.Git)` and is no test file, so the scan
  for git reports it. Decide there whether a helper for tests is exempt.
- M1-16, M1-20: a plain `"git"` as the source of an event or of a health entry is reported too, when its package imports
  `internal/proc`. A constant from a package without that import avoids it. A member with the name `Git` is not
  reported.
- M1-17: make the identity with `ghrun.NewIdentity`, store what `Host()`, `Owner()` and `Name()` return, and store no
  identity when it gives an error. The error names the part and never its value, so it can be logged.
- M1-23: depends on M1-52 in place of this task. Build the identity from the stored row with `NewIdentity` too.
- M1-24: depends on M1-53.
- M1-25: a canceled call is a failed one with the `*proc.Error` of the kind "canceled", which is no failure of the
  repository. Call `Probe` first: until it has found `gh`, every other method refuses. When `Budget` fails with the kind
  "failed", the host may have no rate limit at all, as an Enterprise host whose limits are off: polling goes on without a
  budget. Only the kind "rate limited" makes the host wait.
- M1-26: `Status.Login` is empty when the login is unknown or over 100 characters.
- M1-47: compare with a real `gh` the names of the members in `hosts`, the words of a rate limit, and, on an Enterprise
  host whose limits are off, the answer to `gh api rate_limit`.
- A test that needs another command, flag or field adds it to the table `commands` in `program.go` of `fakegh`.
- A test that needs both git and the fake builds its git fixture before `fakegh.New`.

## Open decisions

- Owed: one more verification, by Fable, before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.
- A `gh` that is too old for `--no-refresh`, `--active` or `--json=hosts` gives a failed call with its exit code. The area
  spec has no health reason for it and names no oldest version of `gh`. M1-25 needs one of the two, or shows a failure
  that does not say what to do.

## Last verified state

`426d9bc`: every check above. The commit after it changes this file only.

## Next action

The merge: the orchestrating session merges this branch, `feat/gh-pull-lists` and `feat/gh-required-checks` into
`develop`, in this order. M1-23 comes next.
