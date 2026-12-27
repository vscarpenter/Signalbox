# M0-19 · Add the Go CI workflows

Risk: high. The task creates CI behavior and brings in two GitHub Actions. A wrong pin or a wide permission would run
foreign code with access to the repository, and a job that skips tests in silence would make every later review weaker.

Branch: `ci/go-workflows`, created from `develop` at `cf6c0ce`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## ci/go-workflows` and nothing else.

Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md` on `develop` opens this task. It approves the area specs under
the owner's standing approval, not in the owner's own words, as they are at `0800fa5`; `1282665` is the last commit that
changed any of them. It also reads the standing approval as the explicit request that a CI change needs.

The contract is [`spec.md`](spec.md), under [`tasks/foundation-ci/spec.md`](../foundation-ci/spec.md) and
[`tasks/deps-baseline/spec.md`](../deps-baseline/spec.md).

## Goal

GitHub runs the Go checks in the jobs `go`, `nocgo` and `fresh-clone`, `make ci` runs the same steps locally, and a unit
test fails when a workflow breaks a rule about pins, permissions, secrets or the Go version.

## Scope

- `.github/workflows/ci.yml` with the three jobs.
- `Makefile`: `mod-check`, `adr-check`, `ci`, and `-count=1` in the two targets that run the integration tier.
- `internal/tools/repocheck`: the scan of the workflow files, with its tests and its fixture.
- `spec.md` and this file.

## Out of scope

The web, code generation and browser jobs and the coverage gates (M0-41), the cross-builds and the macOS job (M2-65),
branch protection and `AGENTS.md` (M0-43), and any Go linter.

The comparison of the pins with the dependency sheet: a follow-up task brings it back at once, on a branch stacked on this
one: M0-48, on the branch `ci/workflow-pins`. "Needs decision 3" has the reason.

## Plan

- [x] Read the brief, the card, the two area specs, the gate record and the notes of the earlier tasks
- [x] Record the branch and `git status`; write this file
- [x] Vet the two actions: tags resolved again, inputs read at the pinned commits
- [x] `spec.md`, committed alone
- [x] `Makefile` targets, before and after
- [x] Scan: stub, tests, red run
- [x] Workflow and implementation, green run
- [x] `make ci`, and once with a planted failure
- [x] The fresh-clone script in a new clone, on both branches
- [x] Rules broken one at a time in a copy
- [x] Project checks; self-review; staged diff inspected; commit
- [x] Independent review: seven findings, all fixed, see "Review"
- [x] The comparison with the dependency sheet removed in one commit, `cbbeaf6`, and its revert tried in a clone
- [x] The run on git 2.45.0, see "Needs decision 2"
- [x] The first hosted run: after the merge into `develop` and its push, see "Needs decision 1"

## Acceptance criteria

The numbers are those of `spec.md`, which has the full text.

| # | Criterion | State |
|---|---|---|
| 1, 3 to 6, 13 | The scan fails on each broken rule and passes on the real workflows | Met: green run, and the rules broken on purpose |
| 2 | A pin that differs from the dependency sheet fails the test run | Out of scope: the follow-up task has it |
| 7 | `make ci` runs seven steps in order, exits 0, and stops at a failing step | Met |
| 8 | `make mod-check` and `make adr-check` fail when they should | Met |
| 9 | The fresh-clone script passes with and without Node in a system directory | Met |
| 10 | Three jobs on `ubuntu-24.04`, one `permissions` block, pinned actions, no secret | Met |
| 11 | The integration tier runs with `-count=1` | Met |
| 12 | The first hosted run is green | Open: follows the push of `develop` |

## Dependencies

Two GitHub Actions, both rows of the dependency sheet, section 9. On 2026-12-27 `git ls-remote --tags` gave the SHA of
the sheet for both tags, so neither has moved.

| Action | Tag | Commit SHA | Licence in the sheet | Inputs used, found in `action.yml` at that SHA |
|---|---|---|---|---|
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` | MIT | `persist-credentials` |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | MIT | `go-version`, `check-latest`, `cache` |

The licence files were not read again. `go list -m all` still prints this module alone.

## Red run

- `make mod-check`, `make adr-check` and `make ci` on `develop`: `No rule to make target`, exit 2 each. There was no
  `.github/` and no `internal/tools/`.
- `go test -race -count=1 -v ./internal/tools/repocheck/`, with the final tests against a stub that reports nothing:
  exit 1. All 42 changes to the fixture fail on their assertion, for example `got []`, want
  `.github/workflows/ci.yml:14: not pinned to a 40-hex commit SHA: actions/checkout@v7.0.1`. The failing tests:
  - `should_fail_when_a_workflow_action_is_not_pinned_to_a_40_hex_sha`
  - `should_fail_when_a_pinned_sha_differs_from_the_dependency_sheet`
  - `should_fail_when_a_workflow_omits_read_only_permissions_or_names_a_secret`
  - `should_fail_when_workflow_go_version_differs_from_go_mod`
  - `should_fail_when_fresh_clone_job_has_no_node_absence_check`
  - `should_check_a_workflow_when_its_name_ends_in_yaml`, `should_fail_when_no_workflow_uses_an_action`,
    `should_report_every_action_when_the_sheet_has_no_action_row` and three tests that want an error
- The three tests that expect no problem pass on the stub, `should_report_no_problem_when_the_repository_workflows_are_scanned`
  among them. The next section but one shows that this one can fail.
- The first red run came before the implementation. Two things in the tests changed after it: rule 5 names the line of
  the job and not of the step, and one expected line number was miscounted (40, where the fixture has 41). So the red
  run was repeated in a copy with the final tests, and that is the run above.
- The review added tests. The same command ran in a clone with those tests and the scan as it was at `7787806`: exit 1,
  36 of 66 changes fail. In 22 of them the old scan reports nothing (`got []`), for example an explicit key, `exit 1`
  removed, or the Go inputs under `env:`. In the other 14 the old scan reports the fault, but in fewer or other words.
- The tests of the comparison with the dependency sheet are part of both runs above. They left this branch in `cbbeaf6`:
  seven changes to the fixture, and the test of a sheet without an action row.

## Green run

- The same command with the implementation: exit 0, no failure. The slowest test takes 0.01 s without the race detector.
- The same command at `4098b2b`, after the review: exit 0, all 66 changes to the fixture pass.
- The same command at `cbbeaf6`, without the comparison: exit 0, the remaining 59 pass.
- `make mod-check`, `make adr-check` and `make ci`: exit 0.

## Rules broken on purpose

A script outside the repository broke one thing at a time in a copy: 27 changes to the scan, 8 to `ci.yml`, one to a SHA
in the sheet and one to the `go` line of `go.mod`. A test failed for all 37, and the unchanged control passed. The first
round had one survivor, a check that the `permissions` line has no value. It was redundant, because a line with a value
has no entries below it, so it was removed.

The script ran again at `4098b2b` with cases for the new code: 57 changes to the scan, 13 to `ci.yml`, one to the sheet
and one to `go.mod`. A test failed for all 72, and the control passed. The first round had two survivors. Two tests now
hold them: a second setup step without inputs, and a `command -v` line inside another condition.

It ran once more at `cbbeaf6`, without the seven cases of the comparison: 52 changes to the scan, 12 to `ci.yml` and one
to `go.mod`. A test failed for all 65, and the control passed.

The Makefile targets, in a scratch copy unless noted:

| Change | Result |
|---|---|
| An unformatted Go file under `internal/`, in the worktree, then removed | `make ci` names the file and stops at `fmt-check`, exit 2 |
| An unused requirement in `go.mod`, with a local `replace` so that nothing is downloaded | `make mod-check` prints the diff, exit 2 |
| A decision record with a wrong status | `make adr-check` names the record, exit 2 |
| The index without the heading "Checks", or no index | `make adr-check`: `no checks found`, exit 2 |

## The fresh-clone script

Ruby's YAML parser took the script out of `ci.yml`. It is word for word the one of section 6.3 of the foundation spec.
It ran with `bash -e` in a new clone of this branch at `2d79424`. The first case ran again at `00a180f`, `4098b2b` and
`cbbeaf6`, and the script is the same at all four:

| Case | Result |
|---|---|
| `/usr/bin/node` and `/usr/bin/npm` exist | Both stubs answer, the three Go commands pass, exit 0, no temporary directory is left |
| Neither exists: a mount namespace with an overlay on `/usr/bin` that hides them | `node: command not found`, the three Go commands pass, exit 0 |
| The line that puts the stubs on the `PATH` is taken out | `fresh-clone: node or npm still runs`, exit 1 |

The foundation spec says that the second case had not run yet. It has now, on this machine.

## The test cache and git

Why the two targets have `-count=1`. A wrapper named `git` stood first on the `PATH`, and
`go test -tags=integration ./internal/testutil/gitfix ./internal/gitparse` ran three times:

1. The wrapper starts the real git: `ok`, `ok`.
2. The wrapper is `exit 1`: `ok (cached)`, `ok (cached)`.
3. The same wrapper, with `-count=1`: `FAIL`.

## Checks

On `cbbeaf6`, all exit 0: `gofmt -l cmd internal tools` (prints nothing), `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`,
`go test -race ./internal/tools/repocheck/`, `make ci` and `make -j8 ci`.

- `go test -count=1 -cover ./internal/tools/repocheck/`: 99.1% of statements.
- `go list -deps ./cmd/signalbox` does not name `repocheck`, so the product does not contain it.
- `grep -n -E 'uses:|permissions:|runs-on:|secrets\.' .github/workflows/ci.yml`: one `permissions:` line, three
  `runs-on: ubuntu-24.04` lines, six pinned `uses:` lines, no `secrets.` line.
- `grep -n -E 'go-version|check-latest|command -v' .github/workflows/ci.yml`: both inputs in every job, and the absence
  check in `fresh-clone`.

Not verified, because nothing ran on GitHub: that GitHub accepts the file, that the three jobs are green, which Go patch
release they get, and where the image keeps Node. Both the hosted run and the run on git 2.45.0 came later; see "Open
decisions".

`make adr-check` with the shell and the awk of the runner: the verifier ran it in an Ubuntu 24.04 image that was already
on the machine, with dash 0.5.12 and mawk 1.3.4. It exits 0, and exits 2 for each of four faults.

## Size

Production code: 374 added lines by `wc -l`, below the limit of 400. That is 252 for the scan (209 without comments and
blank lines), 87 for the workflow and 35 for the Makefile. It was 385 before the review and 405 with the fixes. The
removal of the comparison took 31 lines. The card estimated 175. The scan is larger than its estimate of 90, because it
reads a whole step for the Go version and refuses other YAML forms. Tests: 279 lines of Go and 42 of fixture.

## Deviations

- `test-integration` and `test-nocgo` have `-count=1`, which section 5.1 of the foundation spec does not show. `spec.md`
  gives the reason. It settles open point 44 of the second read across the area specs.
- The scan checks three things beyond the list in section 6.2 of the foundation spec: a job that does not set up Go, the
  block of the fresh-clone script that ends the job, and YAML forms that can hide a key. `spec.md` says so.
- The scan does not compare a pin with its row in the dependency sheet, and does not look at the tag comment. Section 6.2
  of the foundation spec and the sheet give that check to M0-19. The follow-up task brings it, see "Needs decision 3".
- The card gives the `go` job without `make mod-check` and `make adr-check`. The foundation spec has both, and it is
  followed.

## Review

An independent review of `develop...7787806` had seven findings, three IMPORTANT and four NIT. Each one was reproduced in
a clone or against the text, and each one is fixed: the code in `4098b2b`, the spec in `8525928`, the notes in this file.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: a repeated `permissions` block is not reported | IMPORTANT | Fixed: every key after the first is a problem | The test change `second identical block` |
| R-2: unpinned `uses:` and job permissions pass in more YAML forms | IMPORTANT | Fixed: the scan refuses three classes of lines (rule 8 of `spec.md`). The package comment and the spec no longer claim a single gap. | 14 test changes. They cover the four forms of the finding, and also escapes, flow mappings and flow lists, which passed too. |
| R-3: the Node check can lose its `exit 1` | IMPORTANT | Fixed: the scan wants the block word for word, up to its `fi` | `exit 1 removed`, `exit 1 after the block`, `only in a comment behind a command` |
| R-4: the Go inputs count outside `with:` | NIT | Fixed: both inputs have to be the first lines under `with:` | `inputs under env`, `inputs under env below a with`, `inputs beside with` |
| R-5: no test holds the rule about `action-sha` rows | NIT | Fixed: a fixture row with a SHA and another Install value | `action whose row is not a pin`. It passes on the old scan too, and fails when the condition is cut from the pattern. It left with the comparison, and the follow-up brings it back. |
| R-6: this file refers to a text outside the repository | NIT | Fixed | "Deviations" |
| R-7: `make adr-check` on the runner is missing from the unverified points | NIT | Fixed | "Checks", last paragraph |

The fixer changed the real `ci.yml` in a clone in 18 ways, those of the review among them. Before the fixes the scan
missed 17 of the 18, and now it misses one. That one is a quoted value over several lines at the top of the file, whose
text looks like a `permissions` block. `spec.md` names this limit under "Constraints". How GitHub reads any of these forms
was not tried. At `cbbeaf6` the same 18 changes give the same result.

## Follow-ups

- The follow-up task M0-48, on a branch stacked on this one: `git revert cbbeaf6` brings the comparison back. Tried in a clone
  with `--no-commit`: it applies without a conflict, and every file outside `tasks/` is then the one of `7057305`.
  `go vet ./...` and `go test -race -count=1 ./...` pass there, with all 66 changes to the fixture.
- `tasks/foundation-ci/spec.md`: add `-count=1` to the two commands in section 5.1, and say in 6.3 that both cases of the
  script have run. This task did not edit the approved text.
- M0-41: each new job has to set up Go with the two inputs, or the scan fails. That includes `gen-check`. The two inputs
  come first under `with:`.
- M2-65: the scan reads `macos.yml` too, with the same rules, and asks for no `fresh-clone` job there.
- M0-41 and M2-65: write lists in block form, without `[...]` or `{...}`, and in printable ASCII. A script line starts with
  a letter, a digit, `_`, `$`, `.`, `/` or `-`. A longer script belongs in a make target.

Proposed edit to `AGENTS.md`, not made here because it needs an explicit request: the command list can name `make ci`,
`make mod-check` and `make adr-check` as working from the repository root. M0-41 writes the full proposal.

## Last verified state

2026-12-27, at `cbbeaf6`: `make ci` exits 0 in this worktree, and the fresh-clone script exits 0 in a new clone. The fixer
verified this after the independent review. The commits after it change only this file.

Verification, 2026-12-27: an Opus agent that wrote no part of the task verified `e4faa97` together with M0-48 at
`465a8c8`. Verdict: pass, with nothing blocking, nothing important and two minor points, both about M0-48. Two of its 29
criteria are unverified: the first hosted run and the run on git 2.45.0. A trial merge of both branches onto `develop`
passes `make ci`. `make test-nocgo` also passes on git 2.43.0 in that Ubuntu image; this is not the run that
decision 2 asks for. The agents of this task pushed nothing, and read or
changed no GitHub setting.

## Open decisions

Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.

**Needs decision 1, answered: the first hosted run.** It needs a push, and on 2026-12-27 the owner allowed the push of
`develop`. The orchestrating session passed on the owner's words: "push develop, or this branch with a pull request if
needed", and later "yes - keep pushing develop after each verified merge".

The run: on 2026-12-27 at 17:46 UTC the session pushed `develop` at `00f3739`, the merge of M0-48, and the push started
the workflow `ci`, run 52147295925. All three jobs passed: `nocgo` in 19 s, `fresh-clone` in 24 s, `go` in 46 s. The log
has no failed and no skipped test and no warning. `actions/setup-go` gave Go 1.27.5, on the image `ubuntu-24.04` of
2026-11-29. In `fresh-clone`, `node` and `npm` were not on the short path, so the job needed no stubs: the shell answered
`node: command not found` and `npm: command not found`. The `pull_request` trigger has not run yet.

The line of this task in the plan is `[~]` until the owner confirms the green run (section 6.4 of the foundation spec).
That opens M0-41. Gate M0-43 is a person's.

**Needs decision 2, answered: a source for git 2.45.0.** The integration tier had to run once by hand on that version, the
oldest the dependency sheet accepts:

```sh
go test -race -count=1 -tags=integration ./...
```

The row `git` of the sheet names the system's package manager, which has 2.56.1 here, and no row names a source for 2.45.0.
At that time nothing was downloaded or built. The choices were:

- (a) The owner approves a row for one source, such as the source archive of the git project, built in a scratch directory
  for this run only. Recommended, because M1-15 has to try the git commands of the collectors on the same version.
- (b) The run waits for M1-15, which needs the same answer.
- (c) The sheet raises its oldest accepted version to one that can be tested.

On 2026-12-27 the session asked: "May I download the git 2.45.0 source from the git project and build it in a temporary
folder for the tests, and should I drop `SIGNALBOX_ADDR` from version 1?" The owner answered "Yes". The session reads
this as choice (a) without the row: the owner allowed the source for this one version and for test runs, and the sheet
still has no row for it. Row 9 of section 17 of the foundation spec is closed on that basis. Nothing was installed, and
the git of the system stays 2.56.1.

- Source: `git-2.45.0.tar.xz` from the release directory of the git project on kernel.org. Its SHA-256 is
  `0aac200bd06476e7df1ff026eb123c6827bc10fe69d2823b4bf2ebebe5953429`, as `sha256sums.asc` in the same directory says. The
  signature of that file, by the RSA key `B8868C80BA62A1FFFAF5FDA9632D3A06589DA6B1`, was not checked, because the public
  key is not on the machine. So the sum shows a whole download and not who made it.
- Built with gcc and `-std=gnu17`, without curl, OpenSSL, expat, gettext, perl, python and Tcl, into a temporary folder.
- `git version` answers `git version 2.45.0`.

The run, by the orchestrating session on `develop` at `3292098`, on linux/amd64: the command above, in three parts side by
side (`internal/proc`; the packages under `internal/testutil` and `internal/tools`; the rest). All three exit 0:

```text
ok  internal/proc  5.127s
ok  internal/testutil/gitfix  3.489s
ok  internal/testutil/homeguard  1.205s
ok  internal/tools/gents  2.364s
ok  internal/tools/repocheck  1.932s
ok  cmd/signalbox  2.110s
ok  internal/cli  1.115s
ok  internal/clock  1.281s
ok  internal/datadir  2.278s
ok  internal/domain  1.271s
ok  internal/gitparse  2.211s
ok  internal/glob  1.069s
ok  internal/redact  5.906s
ok  internal/stream  1.181s
ok  tools/hookrecorder  6.926s
```

A small script first on the `PATH` counted 418 calls of git and handed each to 2.45.0. About 382 of them came from the
tests, the others from the `go` command and the script itself. An independent reader derived that split from a second run,
with `-v`: 15 packages `ok` again, and no skipped test. Three packages name git in their tests: `internal/gitparse`,
`internal/proc` and `internal/testutil/gitfix`.

M1-15 can use the same build while the folder exists. That the answer covers it is the session's reading.

Open for the next change of the dependency sheet: item 11 of its section 17 and the row `git` of its section 10.3 still say
that the fixtures have not run on 2.45.0. They have; the commands of the collectors are open (M1-15). Closed on
2026-12-27 with the change to 2.45.1, below.

**Later on 2026-12-27: git 2.45.1.** M1-15 found that 2.45.0 fetches missing content in a diff in spite of
`--no-lazy-fetch`. The session asked whether it may raise the oldest accepted version, and download and build 2.45.1.
The owner wrote: "raise the oldest git version Signalbox accepts from 2.45.0 to 2.45.1, and download the git 2.45.1
source from the git project and build it in a temporary folder to run the tests on it". Nothing was installed.

- Source: `git-2.45.1.tar.xz` from the same directory on kernel.org. Its SHA-256 is
  `e64d340a8e627ae22cfb8bcc651cca0b497cf1e9fdf523735544ff4a732f12bf`, as `sha256sums.asc` there says. The signature of
  that file was not checked, for the reason above.
- Built with the same settings as 2.45.0, into a temporary folder of its own.
- `git version` answers `git version 2.45.1`.
- The run, by the orchestrating session on linux/amd64, on `develop` at `feffe39` with the branch of M1-15 at `215f330`
  merged in a scratch clone: the command above, in four parts side by side. All 17 packages with tests are `ok`; 16 of
  them ran a second time with `-v`, and in the output of all 17 no test failed and none was skipped.
- What 2.45.1 does with the commands of the collectors is in `tasks/M1-15/todo.md`.

**Needs decision 3, closed: production code over the limit.** The review fixes brought it to 405 lines, and the limit is
400. On 2026-12-27 the orchestrating session decided to use the split point of the card. The decision is the session's,
under the plan's rule for a task that goes over 400 lines, and not the owner's. The comparison with the dependency sheet
leaves this branch, with its parser, its fixture and its tests. A follow-up task brings it back at once, on a branch
stacked on this one. It is M0-48. The session merges both into the local `develop` one after the other,
before anything is pushed. So no pushed state lacks the comparison.

## Next action

None. The owner can read the run on GitHub.
