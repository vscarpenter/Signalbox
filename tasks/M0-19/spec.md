# M0-19 · Add the Go CI workflows

| Field | Value |
|---|---|
| Risk | High: CI behavior, and two GitHub Actions |
| Area specs | [`tasks/foundation-ci/spec.md`](../foundation-ci/spec.md), sections 5, 6 and 16, and [`tasks/deps-baseline/spec.md`](../deps-baseline/spec.md), section 9 |
| Owner request | Gate M0-18 (`tasks/v1-plan/todo.md`, "Gate M0-18 record") requests M0-19 under the owner's standing approval, not in the owner's own words. It approves the area specs as they are on `develop` at `0800fa5`; `1282665` is the last commit that changed any of them. |

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the change.

The area specs hold the reasons. This file says what the task builds from them, and settles two points they leave to it:
the cache of the integration tier, and the source of git 2.45.0.

## Goal

GitHub runs the Go checks on every change in the jobs `go`, `nocgo` and `fresh-clone`, `make ci` runs the same steps on a
developer machine, and a unit test fails when a workflow breaks a rule about pins, permissions, secrets or the Go version.

## Inputs / Outputs

| File | Change |
|---|---|
| `.github/workflows/ci.yml` | New. The three jobs of section 6.1 of the foundation spec, by the rules of 6.2, with the script of 6.3. |
| `Makefile` | New targets `mod-check`, `adr-check` and `ci` (section 5.1). `-count=1` in `test-integration` and `test-nocgo`. |
| `internal/tools/repocheck/workflows.go` | New package, standard library only: the scan. |
| `internal/tools/repocheck/workflows_test.go`, `testdata/` | Its tests and fixtures. |

**The workflow.** It starts on `pull_request`, and on `push` to `main` or `develop`. Each job checks out with
`persist-credentials: false`, and sets up Go with `go-version: '1.27'`, `check-latest: true` and `cache: false`.

| Job | Steps after the setup |
|---|---|
| `go` | `make fmt-check`, `make mod-check`, `make adr-check`, `make vet`, `make test` |
| `nocgo` | `make build`, `make test-nocgo` |
| `fresh-clone` | One step: the script of section 6.3, word for word |

**`make ci`.** One `$(MAKE) <target>` line for each step, in this order: `fmt-check`, `mod-check`, `adr-check`, `vet`,
`test`, `build`, `test-nocgo`.

**The scan.** `CheckWorkflows(repo fs.FS) ([]string, error)` reads `.github/workflows/*.yml` and `*.yaml`, and the `go`
line of `go.mod`. It returns one line for each problem, as `file:line: problem`. A problem of the whole directory names
the directory and no line. An error means that `go.mod` or a workflow could not be read. It reports:

1. a `uses:` line without a 40-hex commit SHA;
2. out of scope here: the comparison with the dependency sheet. The number stays free, so that the others keep theirs;
3. a file whose `permissions` is not one top-level block with the single entry `contents: read`, and every
   `permissions` key after the first, an identical one included;
4. the word `secrets` on any line, comments included, because GitHub also fills in an expression in a shell comment, and
   `toJSON(secrets)` has no dot;
5. a job that does not set up Go, or a setup whose `with:` block does not start with `go-version` in the major and minor
   version of `go.mod`, followed by `check-latest: true`;
6. no job `fresh-clone`, or one whose script lacks either of two parts of section 6.3, word for word. The line
   `if command -v node || command -v npm; then` decides on the stubs. The block from
   `if node --version || npm --version; then` to its `fi`, with the `exit 1`, fails the job when either program still runs;
7. no `uses:` line in any workflow;
8. a YAML form that can hide a key from rules 1 and 3:
   - a character outside printable ASCII on any line, comments included, because YAML can end a line at a carriage return
     or at U+0085, U+2028 or U+2029;
   - a line that starts, after its list dashes, with anything but a letter, a digit, `_`, `$`, `.`, `/` or `-`. So no key
     is quoted, explicit (`? uses`), an alias (`*k :`), or behind an anchor or a tag;
   - a flow collection, `{...}` or `[...]`.

Points 5, 6 and 8 go further than the list in section 6.2: a job without Go, the block that ends the job, and the YAML
forms. Section 6.2 already requires the first two of the workflow.

## Decisions

**The integration tier runs with `-count=1`, in the Makefile targets** `test-integration` and `test-nocgo`. This settles
open point 44 of `tasks/cross-review-2/todo.md`. Go's test cache does not look at programs outside the module. Tried on
2026-12-27 with a wrapper named `git` first on the `PATH`: after the wrapper was changed to `exit 1`, the git tests still
printed `ok (cached)`, and with `-count=1` they failed. A git that the system's package manager replaces is the same
case. Without a cached result the two targets took 6.8 and 1.2 seconds, so the flag costs little. The job needs no flag
of its own, because it calls the targets. Section 5.1 of the foundation spec gives both commands without the flag.
They differ from it in this one word, and the hand-over notes report that.

**git 2.45.0 is not supplied by this task.** The card asks for one run of the integration tier on that version, from a
source with a row in the dependency sheet. The row `git` has the install profile `system-tool`: the system's package
manager, which has 2.56.1 here. No row names a source for 2.45.0. So the step stops with a Needs decision note in
`todo.md`, and row 9 of section 17 of the foundation spec stays open. The task downloads and builds no git. Since then the
owner has allowed a source, and the session has made the run: decision 2 in `todo.md`.

**The comparison with the dependency sheet is a follow-up task.** With it the production code came to 405 lines, over the
limit of 400. So the orchestrating session used the split point that the plan sets for this task. The follow-up brings the
comparison back at once, on a branch stacked on this one, and the session gives it its number. The session merges both
into the local `develop` one after the other, before anything is pushed. On this branch alone, a pin with a wrong SHA
passes the tests. The table below shows that both pins matched the sheet on 2026-12-27.

## Constraints

- Only `actions/checkout` and `actions/setup-go`, at the SHAs of the sheet. No Go module and no npm package.
- Nothing is pushed, and no GitHub setting is read or changed. A person sets the required checks at gate M0-43.
- The job names are exactly `go`, `nocgo` and `fresh-clone`, with no `name:`, `if:`, `needs:` or matrix (section 6.2).
- Only `fresh-clone` calls a bare `go vet` or `go test`. No job sets `TMPDIR` or `GOTMPDIR`.
- No YAML parser is approved, so the scan reads lines. Rule 8 refuses whole classes of lines, because that is simpler
  than parsing them. It also refuses harmless lines, such as `branches: [main, develop]` or a script line that starts with
  a quote. Each has another spelling: a block list, or a make target.
- The scan does not tell a YAML line from text inside a value. So text can pass for a key or a step, for example in a
  quoted value of several lines. The scan catches slips. The review still reads every change to a workflow.
- A unit test takes less than 100 ms and starts no subprocess.
- Production code stays below 400 lines.

Vetting of the two actions, 2026-12-27:

| Check | `actions/checkout` v7.0.1 | `actions/setup-go` v7.1.0 |
|---|---|---|
| `git ls-remote --tags` gives the SHA of the sheet | Yes, `3d3c42e5aac5ba805825da76410c181273ba90b1` | Yes, `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| Licence in the sheet | MIT | MIT |
| Inputs used, read in `action.yml` at that SHA | `persist-credentials` (default `true`) | `go-version`, `check-latest` (default `false`), `cache` (default `true`) |

## Edge Cases

| Case | Expected |
|---|---|
| The workflow directory is missing or empty | The scan reports that it found no `uses:` line and no job `fresh-clone` |
| A tag, a branch, a short SHA, a local action or a container image after `uses:` | Rule 1 |
| An action without a row in the sheet, a SHA that differs from its row, or no tag comment | Passes here. The follow-up reports it. |
| `- {uses: ...}`, a quoted key or a quoted value | Reported, because the line does not have the one accepted form |
| `"\x75ses": ...`, `- ? uses`, or `*k : ...` after `name: &k uses` | Rule 8 |
| A comment, a bare carriage return, then `- uses: ...` | Rule 8. The same holds for a file with CRLF line ends. |
| `permissions: read-all`, `write-all` or `{contents: read}` | Rule 3 |
| The same `permissions` block twice at the top | Rule 3 |
| `go-version: 1.27` without quotes | Reported: YAML reads `1.30` without quotes as `1.3` |
| `go-version` and `check-latest` under `env:` | Rule 5: the action gets neither |
| A commented-out line in the script of `fresh-clone`, or its text in a comment behind another command | Does not count as present |
| A second workflow file, such as `macos.yml` | Rules 1 to 5 apply to it. Rule 6 asks for one `fresh-clone` job in the whole directory. |
| `make ci` under `make -j` | The lines of the recipe still run in order |
| A step of `make ci` fails | The run stops there with a non-zero status |

A wrong target or workflow is undone by reverting its commit. No data is stored, so no recovery plan applies.

## Out of Scope

| Subject | Owner |
|---|---|
| The comparison of each `uses:` line with its row in the dependency sheet, SHA and tag comment, with its parser, fixture and tests | The follow-up task on the stacked branch, see "Decisions" |
| The jobs `web`, `gen-check` and `e2e`, the coverage gates, `actions/setup-node`, more steps in `make ci` | M0-41 |
| The jobs `cross` and `macos`, and the release check | M2-65 |
| Branch protection, required checks, and the edit of `AGENTS.md` | M0-43; M0-41 proposes the text |
| A Go linter beyond `gofmt` and `go vet` | D-03, default (a) |
| A scan for triggers, time limits, job names, `cache` and `persist-credentials` | Nobody. The review reads them; section 6.2 does not ask the scan for them. |

## Acceptance Criteria

1. A workflow action that is not pinned to a 40-hex SHA fails the test run.
2. Out of scope here: a pin that differs from the dependency sheet fails it. The follow-up task has this criterion.
3. Missing, wider or repeated permissions, or a named secret, fail it.
4. A Go version that differs from `go.mod`, or a setup without `check-latest: true`, fails it.
5. A `fresh-clone` job without the check for Node, or with a check that does not end the job, fails it.
6. The real workflows have no problem, and an empty workflow directory has one.
7. `make ci` runs the seven steps in order and exits 0. It exits non-zero when a step fails.
8. `make mod-check` fails when `go.mod` has an unused requirement. `make adr-check` fails when a record breaks a rule or
   when it finds no check to run.
9. The script of `fresh-clone`, taken from `ci.yml`, passes in a new clone, with and without a `node` in `/usr/bin`.
10. `ci.yml` has three `runs-on: ubuntu-24.04` lines, one `permissions` block, only pinned `uses:` lines and no secret.
11. The two integration targets run with `-count=1`.
12. The first hosted run is green. It follows the merge into `develop` and its push, so it stays open here.
13. A YAML form that can hide a key from the scan fails the test run.

## Verification Steps

| Criterion | Test in `internal/tools/repocheck/workflows_test.go`, or check |
|---|---|
| 1 | `should_fail_when_a_workflow_action_is_not_pinned_to_a_40_hex_sha`: a tag, a branch, a short SHA |
| 2 | None here. The follow-up brings back `should_fail_when_a_pinned_sha_differs_from_the_dependency_sheet`. |
| 3 | `should_fail_when_a_workflow_omits_read_only_permissions_or_names_a_secret`: no block, `contents: write`, a second entry, a second block, a block in a job, a secret |
| 4 | `should_fail_when_workflow_go_version_differs_from_go_mod`: `1.26`, no quotes, no `check-latest`, both inputs under `env:`, a job without Go |
| 5 | `should_fail_when_fresh_clone_job_has_no_node_absence_check`: no such job, no `command -v`, no `--version`, no `exit 1`, a commented-out line |
| 6 | `should_report_no_problem_when_the_repository_workflows_are_scanned`, `should_fail_when_no_workflow_uses_an_action` |
| 7 | `make ci`; once with an unformatted Go file under `internal/`, which is then removed |
| 8 | `make mod-check` and `make adr-check` here, and once each in a scratch copy that breaks the rule |
| 9 | The script, extracted from `ci.yml`, run with `bash -e` in a new clone; once more in a mount namespace that hides `node` and `npm` |
| 10 | `grep -n -E 'uses:\|permissions:\|runs-on:\|secrets\.' .github/workflows/ci.yml` and `grep -n -E 'go-version\|check-latest\|command -v' .github/workflows/ci.yml` |
| 11 | `make -n test-integration test-nocgo` |
| 12 | The owner reads the result on GitHub after the push of `develop` |
| 13 | `should_fail_when_a_workflow_line_has_a_yaml_form_that_can_hide_a_key`: each form of rule 8 |

The scan is written first as a stub that reports nothing. The tests of criteria 1 to 5 then fail on their assertions, and
`todo.md` records that run and the green one.
