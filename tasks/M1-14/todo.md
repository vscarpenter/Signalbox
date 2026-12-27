# M1-14 · Implement the subprocess wrapper

Risk: high. The package starts external programs on the user's machine with the rights of the daemon. A fault can leave
a program running, block a collector, or hand a secret of the daemon's environment to a child. `spec.md` in this
directory was written before any code.

Branch: `feat/subprocess-wrapper`, created from `develop` at `cf6c0ce`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## feat/subprocess-wrapper` and nothing else.

Approval: the record of gate M0-18 (`tasks/v1-plan/todo.md`, "Gate M0-18 record", on `develop`). It approves the area
specs under the owner's standing approval of 2026-12-26 and not in the owner's own words. It names the specs as they
are on `develop` at `0800fa5`; the last commit that changed any of them is `1282665`. It lists M1-14 among the tasks it
opens.

## Goal

One package starts every external program with a required deadline, bounded output, a scrubbed environment and a kill
that reaches the whole process group, so that a hung or hostile `git` or `gh` cannot stall a collector, inherit the
daemon's environment or outlive its call.

This task delivers what decides about a call before it starts. M1-51 starts the child, waits for it and limits how many
run.

## Scope

- `internal/proc`: `Spec` with its refusals, `Find`, the environment of a child, typed errors.
- A source scan that fails when another package imports `os/exec` outside a test file or `internal/testutil/`.

## Out of scope

- M1-51: `Run`, the wait for a child, the kill of its group, the three pools and the back-off helper. Section 10 of
  `spec.md` is its part of the spec.
- Each with its owner in `spec.md`: git flags and the command list, the `gh` probe, one pass per repository, the planted
  vectors, the hook command. Also `README.md`, `AGENTS.md`, `CLAUDE.md`, `.claude/` and `tasks/v1-plan/`.

## The split

The whole package was written, reviewed and fixed on this branch. With the fixes it has 557 lines of production code by
`wc -l`, over the limit of 400. The card's cut, `Run` with all it needs, would have 456. So the orchestrating session
chose the cut before the start of a child: 218 lines here and 339 in M1-51.

- One commit on this branch, `951b308`, removes the files of M1-51 and changes nothing else.
- The branch of M1-51 starts at the last commit of this one and reverts that commit first. Tried once in a clone with
  `git revert --no-commit 951b308`: no conflict, `internal/` is the same as before the removal, and `make test`,
  `make test-nocgo` and the vet for macOS pass there.
- The orchestrating session merges both into the local `develop` one right after the other and pushes once. So no pushed
  state has this part without M1-51.
- The runs, deviations and notes for M1-51 go into its own `todo.md`.
- Until M1-51, `check` and `environment` have no caller outside the tests. The comments of the package already describe
  `Run` and the pools.

## Plan

- [x] Read the card, sections 2, 3, 5.1 to 5.4 and 6.1 of the collectors spec, ADR-0014, the notes of M0-01 and M0-03
- [x] Record the branch and `git status`; write this file
- [x] `spec.md`, committed alone
- [x] Stubs, tests, red run
- [x] Implementation, green run
- [x] Changes to a scratch copy that show what each test catches
- [x] Project checks, self-review, staged diff, commits
- [x] Fixes of the independent review: `spec.md` first, then red run, code, green run, changes to a copy, checks
- [x] The scope of the other part moved to M1-51 in `spec.md` and here
- [x] One commit that removes its files, then all checks on this part alone and a trial of the revert

## Acceptance criteria

Numbered as in `spec.md`, which pairs each with its tests. The others are those of M1-51.

3. The list has no variable beside those of the area spec. No error holds output or an environment value.
5. A bad `Spec` is refused. A missing tool is a typed error. Nothing panics.
8. Outside test files `os/exec` is imported only under `internal/proc` and `internal/testutil/`.

## Assumptions

None is confirmed by the owner. The choices that the area spec leaves open are in `spec.md`, "Choices".

## Red run

Go 1.27.5 on linux/amd64, git 2.56.1. The stubs compile and return zero values.

1. `go test -count=1 ./internal/proc/`, exit 1. All tests fail on their assertions, except the eight rows of
   `TestExecImportScan` that expect no finding (see "Changes to a copy"). Of this part:
   - `should_refuse_to_run_when_spec_has_no_deadline` and the other 11 refusals. They called `Run` then.
   - `should_return_tool_absent_error_when_tool_is_not_installed`: `error = <nil>, want one of the kind "tool missing"`
   - `should_fail_when_another_package_imports_os_exec`: `imports = [], want ["internal/a/a.go:3"]`
2. `go test -count=1 -tags=integration ./internal/proc/`, limited to the integration tests, exit 1. All 22 fail, of this
   part `should_return_absolute_path_when_a_relative_entry_comes_first`.

After the review the refusals are tested on `check`, and M1-51 tests that `Run` and the pools ask it.
`should_refuse_to_run_when_stderr_has_no_cap` was added then. The code was right, so it passed at once.

## Green run

On this part alone, exit 0:

- `go test -race -count=1 ./internal/proc/`
- `go test -race -count=1 -tags=integration ./internal/proc/`: 37 named tests, nothing skipped, 100 percent of the
  statements

## Changes to a copy

Each change was made alone in a copy of the module without the files of M1-51, and both tiers ran against it. All are
caught.

| Change | Test that fails |
|---|---|
| A relative path is taken; a call without a deadline; a cap of 0 for standard error; a `GitEnv` value for `gh` | The row of the refusal in `TestRefusal` |
| `GH_TOKEN` or the parent's `GIT_DIR` on the list | `should_build_environment_of_the_tool_when_parent_environment_is_full` |
| `GIT_DIR` of the `Spec` is not passed | `should_pass_the_git_variables_of_the_spec_when_they_are_set` |
| `Find` takes relative entries | `should_return_absolute_path_when_a_relative_entry_comes_first` |
| The text of an error lacks the signal | `should_name_method_and_code_when_a_call_fails` |
| The scan exempts nothing; it leaves out every file; `internal/glob` imports `os/exec` | The `should_pass_...` rows of the scan; `should_find_no_import_of_os_exec_when_the_repository_is_scanned` |

## Checks

All from the repository root on linux/amd64:

- `make fmt-check`, `make test`, `make test-nocgo`, `go build ./...`,
  `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`: exit 0
- `grep -rl '"os/exec"' --include='*.go' . | grep -v '_test\.go'` lists `internal/proc/env.go` and
  `internal/testutil/gitfix/gitfix.go`
- `GOOS=darwin go vet ./internal/proc/` for amd64 and arm64, without and with the integration tag: exit 0. Nothing ran
  on macOS.
- `make ci`, which the card names, is on `develop` since `00f3739` and not on this branch. It runs after the merge.

## Review

One independent review of `develop...feat/subprocess-wrapper` at `5ac47f0`, before the split: 6 findings of the severity
IMPORTANT and 4 of the severity NIT, none BLOCKING. All are fixed. The evidence for the code of M1-51 is in its own
`todo.md`.

| Id | Severity | Finding | Fix | Part |
|---|---|---|---|---|
| R-1 | IMPORTANT | The kill of the group came after the child was collected, and could hit another group | The wrapper waits for the end without collecting the child, kills the group and collects last | M1-51 |
| R-2 | IMPORTANT | No test noticed a SIGTERM in place of SIGKILL | The helper processes ignore SIGTERM | M1-51 |
| R-3 | IMPORTANT | No test noticed swapped caps | The two caps differ in the test | M1-51 |
| R-4 | IMPORTANT | No test noticed that the wait for a place does not count | A test in a `synctest` bubble | M1-51 |
| R-5 | IMPORTANT | Five more changes survived | A test or an assertion for each. The cap of 0 for standard error is a row in `TestRefusal`. | Both |
| R-6 | IMPORTANT | An exit code hid an output that did not end | "Timed out" whatever the exit code; `Result.ExitCode` keeps it | M1-51 |
| R-7 | NIT | The callers do not learn of the kind "canceled" | A line in "For later tasks". The orchestrating session adds the kind to section 2.1 of the area spec. | M1-14 |
| R-8 | NIT | The package example showed a git call without the fixed flags | It shows `git version`, the one call that needs none | M1-14 |
| R-9 | NIT | `/proc/<id of the daemon>/environ` was no known limit | Added to section 5 of `spec.md`; the goal says "inherit" and not "read" | M1-14 |
| R-10 | NIT | The first part brought no record of its verification | This file comes with it, and both parts reach `develop` together | M1-14 |

## Deviations

- Size. 218 lines of production Go, 146 without comments and blank lines. Beside it: 409 lines of tests. "The split" has
  the reason for M1-51.
- A seventh kind of error, "canceled", beside the six of section 2.1 of the area spec (`spec.md`, section 4).
- The planted tree of the import scan is in memory, as in `internal/clock`, and not in `testdata` as in the card.
- The card gives one list of variables. The area spec gives one for each tool, and the code follows the area spec: git
  gets no `GH_` variable and `gh` no `GIT_` variable.

## For later tasks

- M1-16, M1-22: `Spec.Dir` is required, also for `git version`.
- M1-16: `GIT_CEILING_DIRECTORIES` is a list that git splits at each `:`. For a worktree below a directory with a `:` in
  its name the variable does not hold, and the check of the G2 answer has to.
- M1-20, M1-25: an error of the kind "canceled" is no failure of the repository. The caller ended the call itself, as the
  daemon does when it stops. It gives no health entry and no back-off.

## Last verified state

2026-12-27, at `951b308`: all checks above pass on this part alone, on linux/amd64. The whole package passed them at
`bed2c82`.

Verification, 2026-12-27: an Opus agent that wrote no part of the task verified this branch at `9322f6f` together with
M1-51 at `7292335`. Verdict: pass, with nothing blocking, nothing important and five minor points, all about M1-51. Both
trial merges onto `develop` at `3d6abcf` are clean, and `make ci` and `make test-nocgo` pass there. One claim stays
unverified: what Apple's kernel source says, because the verifier downloads nothing. After it, only section 10 of
`spec.md` and this file changed here. The same agent read these changes at `44f98cb` and found two rows and one list in
section 10 that said too much or too little. A third reading, at `b53270c`, found one sentence that is untrue on macOS and one
more row for the list. All are corrected; M1-51 has the account.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
- The orchestrating session adds the kind "canceled" to section 2.1 of the area spec. This task does not edit that file.

## Next action

The orchestrating session merges this branch and the one of M1-51 into `develop`, one right after the other, with one push.
