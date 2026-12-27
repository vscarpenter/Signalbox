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
- `internal/tools/repocheck`: the scan of the workflow files, with its tests and fixtures.
- `spec.md` and this file.

## Out of scope

The web, code generation and browser jobs and the coverage gates (M0-41), the cross-builds and the macOS job (M2-65),
branch protection and `AGENTS.md` (M0-43), and any Go linter.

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
- [ ] The run on git 2.45.0: stopped, see "Needs decision"
- [ ] The first hosted run: waits for a push, see "Needs decision"

## Acceptance criteria

The numbers are those of `spec.md`, which has the full text.

| # | Criterion | State |
|---|---|---|
| 1 to 6 | The scan fails on each broken rule and passes on the real workflows | Met: green run, and the rules broken on purpose |
| 7 | `make ci` runs seven steps in order, exits 0, and stops at a failing step | Met |
| 8 | `make mod-check` and `make adr-check` fail when they should | Met |
| 9 | The fresh-clone script passes with and without Node in a system directory | Met |
| 10 | Three jobs on `ubuntu-24.04`, one `permissions` block, pinned actions, no secret | Met |
| 11 | The integration tier runs with `-count=1` | Met |
| 12 | The first hosted run is green | Open: needs a push |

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

## Green run

- The same command with the implementation: exit 0, no failure. The slowest test takes 0.01 s without the race detector.
- `make mod-check`, `make adr-check` and `make ci`: exit 0.

## Rules broken on purpose

A script outside the repository broke one thing at a time in a copy: 27 changes to the scan, 8 to `ci.yml`, one to a SHA
in the sheet and one to the `go` line of `go.mod`. A test failed for all 37, and the unchanged control passed. The first
round had one survivor, a check that the `permissions` line has no value. It was redundant, because a line with a value
has no entries below it, so it was removed.

The Makefile targets, in a scratch copy unless noted:

| Change | Result |
|---|---|
| An unformatted Go file under `internal/`, in the worktree, then removed | `make ci` names the file and stops at `fmt-check`, exit 2 |
| An unused requirement in `go.mod`, with a local `replace` so that nothing is downloaded | `make mod-check` prints the diff, exit 2 |
| A decision record with a wrong status | `make adr-check` names the record, exit 2 |
| The index without the heading "Checks", or no index | `make adr-check`: `no checks found`, exit 2 |

## The fresh-clone script

Ruby's YAML parser took the script out of `ci.yml`. It is word for word the one of section 6.3 of the foundation spec.
It ran with `bash -e` in a new clone of this branch at `2d79424`, and the first case again at `00a180f`, which changed only
a comment and the spec:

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

On `00a180f`, all exit 0: `gofmt -l cmd internal tools` (prints nothing), `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`,
`go test -race ./internal/tools/repocheck/`, `make ci` and `make -j8 ci`.

- `go test -count=1 -cover ./internal/tools/repocheck/`: 99.2% of statements.
- `go list -deps ./cmd/signalbox` does not name `repocheck`, so the product does not contain it.
- `grep -n -E 'uses:|permissions:|runs-on:|secrets\.' .github/workflows/ci.yml`: one `permissions:` line, three
  `runs-on: ubuntu-24.04` lines, six pinned `uses:` lines, no `secrets.` line.
- `grep -n -E 'go-version|check-latest|command -v' .github/workflows/ci.yml`: both inputs in every job, and the absence
  check in `fresh-clone`.

Not verified, because nothing ran on GitHub: that GitHub accepts the file, that the three jobs are green, which Go patch
release they get, and where the image keeps Node. The integration tier has not run on git 2.45.0.

## Size

Production code: 385 added lines, below the limit of 400. That is 265 for the scan (223 without comments and blank
lines), 85 for the workflow and 35 for the Makefile. The card estimated 175. The scan is larger than its estimate of 90,
because it reads a whole step for the Go version and refuses other YAML forms of `uses` and `permissions`. Tests: 264
lines of Go and 56 of fixtures.

## Deviations

- `test-integration` and `test-nocgo` have `-count=1`, which section 5.1 of the foundation spec does not show. `spec.md`
  gives the reason. It settles open point 44 of the second read across the area specs.
- The scan checks three things beyond the list in section 6.2 of the foundation spec: the tag in the comment, a job that
  does not set up Go, and the two `--version` calls of the fresh-clone script. `spec.md` says so.
- The card and the outline of the task give the `go` job without `make mod-check` and `make adr-check`. The foundation
  spec has both, and it is followed.

## Follow-ups

- `tasks/foundation-ci/spec.md`: add `-count=1` to the two commands in section 5.1, and say in 6.3 that both cases of the
  script have run. This task did not edit the approved text.
- M0-41: each new job has to set up Go with the two inputs, or the scan fails. That includes `gen-check`.
- M2-65: the scan reads `macos.yml` too, with the same rules, and asks for no `fresh-clone` job there.

Proposed edit to `AGENTS.md`, not made here because it needs an explicit request: the command list can name `make ci`,
`make mod-check` and `make adr-check` as working from the repository root. M0-41 writes the full proposal.

## Last verified state

2026-12-27, at `00a180f`: `make ci` exits 0 in this worktree, and the fresh-clone script exits 0 in a new clone. The
implementer verified this. An independent review and a verification follow; the fixer or the orchestrating session records
their results here. Nothing is pushed, and no GitHub setting was read or changed.

## Open decisions

Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.

**Needs decision 1: the first hosted run.** It needs a push, which the standing approval does not give. The workflow starts
on a pull request, or on a push to `develop` or `main`. A push of `ci/go-workflows` alone starts nothing. So the owner
either allows a push of `develop`, or a push of this branch with a pull request. Until the owner confirms a green run, the
line of this task in the plan can be `[~]` at most. That opens M0-41. Gate M0-43 waits for the run. The date and the
owner's words go into this file.

**Needs decision 2: a source for git 2.45.0.** The integration tier has to run once by hand on that version, the oldest the
dependency sheet accepts:

```sh
go test -race -count=1 -tags=integration ./...
```

The row `git` of the sheet names the system's package manager, which has 2.56.1 here, and no row names a source for 2.45.0.
Nothing was downloaded or built. The choices:

- (a) The owner approves a row for one source, such as the source archive of the git project, built in a scratch directory
  for this run only. Recommended, because M1-15 has to try the git commands of the collectors on the same version.
- (b) The run waits for M1-15, which needs the same answer.
- (c) The sheet raises its oldest accepted version to one that can be tested.

Until then, row 9 of section 17 of the foundation spec stays open.

## Next action

The independent review of `git diff develop...ci/go-workflows` against `spec.md`. After it, the merge into the local
`develop`, and the two decisions above for the owner.
