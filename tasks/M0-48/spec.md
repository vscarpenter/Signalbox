# M0-48 · Compare the workflow pins with the dependency sheet

Risk: high. The check decides which foreign code the CI jobs may run. If it passes a wrong SHA in silence, a review relies
on a check that is not there.

Approval: standing approval from the owner of 2026-12-26 (plan section 1), as a part of M0-19, which gate M0-18 opened.
Not in the owner's own words.

## Problem

M0-19 brought a scan of the workflow files and went over the limit of 400 lines of production code. The orchestrating
session therefore moved one of its rules to this task: the comparison of each action with its row in the dependency
sheet. Without it, the scan accepts any 40-hex SHA, whether or not the owner approved that action and that commit.

The task brings back the code that the commit `cbbeaf6` removed from the branch of M0-19, with its tests and its fixture.
It changes nothing in that code.

## Requirements

`CheckWorkflows` in `internal/tools/repocheck` also reads the rows of `tasks/deps-baseline/spec.md` whose Install cell is
`action-sha`. It reports a `uses:` line that is not `owner/action@<SHA> # <tag>` with the SHA and the tag of the row of
that action. This is rule 2 of `tasks/M0-19/spec.md`, where the number was kept free, and section 6.2 of
`tasks/foundation-ci/spec.md` asks for it.

An error means that the sheet, `go.mod` or a workflow could not be read. A missing sheet never counts as a pass.

## Edge cases

| Case | Expected |
|---|---|
| An action without a row in the sheet | Reported: no row in the dependency sheet |
| A sub-directory of an action that has a row | Reported in the same way, because the name differs |
| The SHA or the tag of another version, or of another action | Reported, with the value that the sheet has |
| No tag comment behind the SHA | Reported |
| A row with a SHA whose Install cell is not `action-sha` | The row does not count |
| The table in the sheet changes its form | No row is found, so every `uses:` line is reported |
| The sheet is missing | An error that names the file |

## Out of scope

Every other rule of the scan, the workflow and the `Makefile` (M0-19). Whether a pinned commit is safe: the sheet records
that, and a person approves its rows. The jobs of M0-41 and M2-65, whose actions have rows already.

## Acceptance criteria and tests

| # | Criterion | Test |
|---|---|---|
| 1 | Each case of the table above but the last two is reported or ignored as it says. | `should_fail_when_a_pinned_sha_differs_from_the_dependency_sheet` |
| 2 | A sheet without a matching row makes every `uses:` line a problem. | `should_report_every_action_when_the_sheet_has_no_action_row` |
| 3 | A missing sheet is an error that names it. | `should_return_an_error_when_the_sheet_or_go_mod_is_missing` |
| 4 | The workflow of this repository has no problem. | The test of the scan on the repository itself |
| 5 | The two code files and the fixture equal their state at `7057305`, before the removal. | `git diff 7057305 -- internal/tools/repocheck` prints nothing |

## Verification

```sh
go test -race -count=1 ./internal/tools/repocheck/
make ci
git diff 7057305 -- internal/tools/repocheck .github Makefile
```

The tests first run on the code without the comparison, where they have to fail.
