# M0-08 · Draft the dependency baseline sheet

Risk: routine. Documentation only. This task installs nothing, adds no manifest and no lockfile, and
changes no code, schema, CI workflow or agent rule. The sheet proposes third-party code; adding any of it
is the work of later high-risk tasks, after gate M0-17.

Branch: `docs/deps-baseline`, created from `main` at `46673dd`, checked out in the linked worktree
`.claude/worktrees/M0-08`.
Baseline, recorded before editing on 2026-12-26: `git status --short --branch` printed
`## docs/deps-baseline` and nothing else. `git log --oneline -5` printed `46673dd first commit`. The
worktree held `signalbox-spec.md` and `assets/` only: no Go code, no manifest, no `docs/`, no `tasks/`.

Resumed on 2026-12-26 after a usage limit stopped the first implementer. At that point `git status` showed
`docs/` and `tasks/` as untracked and nothing was committed. What was checked of the earlier work is under
"Resumed work".

## Goal

Give the owner one document to approve or strike row by row at gate M0-17, so that no later task stops at
an unapproved dependency. The document is also the oracle that later tasks test against: M0-19 compares
workflow files with the commit SHAs in it, and M0-36 compares `web/package.json` with its package rows.

## Scope

- `tasks/deps-baseline/spec.md`: the area spec. Scope, acceptance criteria, verification steps, the tasks
  it covers, and one row per third-party Go module, npm package, browser download, GitHub Action and
  external tool, with exact version, licence, purpose, runtime or development use, alternative considered,
  first task, and how it is installed and audited.
- In the same file: the Node policy (`engines.node`, npm with a committed lockfile), the browser floor,
  the commit SHA of each GitHub Action resolved with a read-only `git ls-remote`, and the list of what is
  deliberately not adopted.
- In the same file: whether `@types/node` (needed by the Playwright setup of M0-40) and the browser binary
  (needed by the full check of M0-41) are in the baseline, and why.
- `docs/adr/0013-package-manager-node-policy-and-frontend-stack.md`: ADR-0013.
- `tasks/M0-08/todo.md`: this file.

## Out of scope

- Installing anything, and writing `go.mod`, `go.sum`, `web/package.json`, `web/package-lock.json`,
  `web/.npmrc` or a workflow file. Those belong to M0-24, M0-36, M0-40, M0-41, M0-19 and M1-45.
- Recording the approval. That is gate M0-17, on its own branch.
- `docs/adr/README.md` and `docs/adr/template.md`. They belong to M0-02, which runs on another branch.
- `AGENTS.md`, `CLAUDE.md` and `.claude/`.

## Plan

- [x] Orient: brief, plan sections 1 to 6 and 9, the outline, the two review findings, the product spec
- [x] Write this file
- [x] Write the checks first and record the red run
- [x] Verify every fact against its registry: Go module proxy, npm registry, `git ls-remote`, licence files
- [x] Write `tasks/deps-baseline/spec.md`
- [x] Write ADR-0013
- [x] After the resumption: check the earlier work, compare it with the task card, settle `@types/node` and
      the browser binary
- [x] Record the green run
- [x] Self-review against the brief; inspect the staged diff; commit
- [x] Independent review; fix its findings, checks first (see "Review")

## Acceptance criteria

Derived from the scope and tests lines of the outline block, which is the source of truth for this task,
and from the task card.

1. `tasks/deps-baseline/spec.md` has a scope, acceptance criteria, verification steps, a statement on data
   loss, and the list of tasks it covers: M0-19, M0-24, M0-36, M0-40, M0-41 and M1-45.
2. Every dependency named in any task's `deps-added` line of the plan outline has a row.
3. Every tool in the plan's list of tools that are used and not vendored has a row: the Go toolchain, the C
   compiler, Node with npm, git and `gh`.
4. Every row has an exact version, a licence and a first task, and also a purpose, a runtime or
   development use, an alternative considered, and how it is installed and audited. The name and the version
   stand alone in their cells. No table cell is empty.
5. Every GitHub Action row has a 40-hex commit SHA, resolved with a read-only `git ls-remote`, with the tag
   it was resolved from.
6. The sheet records the Node policy: the `engines.node` range, npm with a committed lockfile, exact
   versions, install scripts disabled, and the audit commands. It says which audit command blocks a task.
7. The sheet records the browser floor and where it comes from.
8. The sheet lists what is deliberately not adopted, with a reason each, and that list covers a router, a
   state library, a linter suite, a glob library, a UUID library, a syntax highlighter, a virtual list and
   a file watcher.
9. ADR-0013 exists with the seven fields of the playbook (Date, Status, Deciders, Context, Decision,
   Consequences, Alternatives) and covers the package manager, the Node policy and the frontend stack.
10. The sheet says that approval is gate M0-17 and that nothing is installed before it. This task leaves no
    manifest, lockfile or package in the repository.
11. Every version, licence, date and SHA in the sheet was read from its registry while the sheet was
    written, and the sheet says how and on which date. A fact that could not be checked is marked
    "unverified" with the task that settles it.
12. Each id in the brief is addressed in a named section: findings V2-30 and V4-08, requirement RA-034 and
    decision D-03.
13. Every relative link in the two documents resolves, every JSON example parses, and every command shown
    as run was run.
14. The sheet says whether `@types/node` and the browser binary are in the baseline, and why.

## Assumptions

- Decision D-03, default (a): Go 1.27, one Go module, npm with a lockfile, 14 npm packages, no router and
  no state library, Biome, `gofmt` and `go vet`, Vitest in a Node environment and Playwright on Chromium.
  The owner answers it at gate M0-17. The sheet states what each other option would change.
- The plan's dependency list (plan section 4) fixes the set and the versions. This task verifies them and
  adds what that list leaves to the sheet: licences, install and audit commands, the version of
  `@vitest/coverage-v8`, the Chromium build, and the commit SHAs.
- The plan files are tracked on the integration branch `develop` under `tasks/v1-plan/`, not on this
  branch. The two documents therefore state each reason themselves and name plan files as plain paths, not
  as links.

## Resumed work

What the first implementer left: the sheet and the record as complete drafts, a checker with saved registry
answers in a scratch directory, and this file without its red and green runs. Checked again on 2026-12-26
before anything was built on it:

| Part of the earlier work | How it was checked again | Result |
|---|---|---|
| 14 npm rows: version, licence, publish time, engines, provenance, install scripts | Recomputed from the saved registry documents | Equal to the sheet |
| Lockfile figures: 147 entries, 78 optional, 3 in production, licence counts, entries per direct package | Recomputed from the saved lockfile | Equal to the sheet |
| `engines.node` range against every lockfile entry | npm's own `semver` module, eight Node versions | As the sheet says; only three optional fallbacks reject 22.12.0 |
| 25 Go modules | `go list -m all`, `go mod verify`, `go mod tidy -diff` in the scratch module with `GOPROXY=off` | Same 25; `all modules verified`; no diff, exit 0 |
| Go licences | First lines of the 25 licence files | Equal to the sheet |
| 8 linked modules on Linux, 10 on macOS; no cgo file in a third-party package | `go version -m` on the four scratch binaries; `go list -deps` with cgo off and on | Equal to the sheet |
| Advisories for the Go modules | The saved OSV answer | Two control queries return 38 each; the 25 modules return none |
| Action SHAs | A fresh `git ls-remote` of the three tags; the saved commit documents for date and signature | Equal to the sheet |
| Tool versions | `--version` of the seven tools | Equal to the sheet |
| Quoted lines of the product spec | Read | Equal |

Taken over without a second look: the licence texts inside the browser archives, the 83 packages bundled in
Vite, the runs of `min-release-age` and `engine-strict`, and the quotes from web pages other than
Playwright's.

New facts, all read on 2026-12-26 Pacific time (01:49 to 02:00 UTC on 2026-12-27):

- `@types/node` 26.6.12: MIT, published 2026-12-10T11:38:42Z, one dependency (`undici-types` 8.9.0, MIT), no
  scripts. A lockfile-only resolution in scratch adds exactly these two entries; `npm audit` finds 0.
- TypeScript 7.1.2 on a setup file that uses Node APIs, beside the unpacked Playwright 1.66.1 packages: exit
  2 with `TS2591` without the types, exit 0 with them and `types: ["node"]`. A test file that uses no Node
  API passes without them when `skipLibCheck` is true. The compiler was already on this machine in another
  project's cache; it was run, not installed.
- The headless shell of revision 1260, already in this machine's Playwright cache, starts here: `--dump-dom`
  exits 0 and the page reports `HeadlessChrome/161.0.8219.4`.
- `npx playwright install` deletes cached browsers that no installation on disk refers to, unless
  `PLAYWRIGHT_SKIP_BROWSER_GC` is set (source of `playwright-core` 1.66.1). The sheet's command for a
  developer machine sets it.

## Differences from the task card

The card was written after the first draft. The draft was changed to follow it:

| Card | The draft had | Now |
|---|---|---|
| The exact name alone in the first cell, the exact version in the second | Both in backticks, so the card's row check found none of its 19 names | Bare values in the seven dependency tables |
| Scope, acceptance criteria, verification steps, then the tables | Acceptance criteria and verification steps as sections 14 and 15 | Sections 3 and 4; the sections after them are renumbered |
| No cell is empty | 8 table lines with an empty cell | None |
| The not-adopted list with a reason each | What is done instead, without a reason in most rows | A column "Why not" |
| Say which audit command blocks a task, and how `npm audit --omit=dev` relates to it | Two sentences | A table in section 7.4 |
| Note newer versions that a registry shows | Nothing on the indirect Go modules | A row in section 6.3. The 14 npm packages and the driver are the newest. |

Where the documents still differ from the card, on purpose:

- ADR-0013 stays `Proposed`. The card allows `Accepted` on the basis of the D-03 default. The outline says
  that approval is gate M0-17, and the record holds values that D-03 does not name (the seven-day window, the
  headless shell, the Node line in CI). A `Proposed` record can still be edited at the gate, which then
  changes only its Status line.
- The Go rows are 25 and not only the driver, libc and what the driver's `go.mod` requires: `go.sum` names
  all 25, and each is downloaded. GNU Make has a row because the plan uses it and its list leaves it out.
- The card expected about 280 lines. See "Deviations".

Two places where the plan disagrees with itself, found while comparing:

- The audit step in CI: M0-36's card gives it to M0-41, M0-41's card rules it out, and M0-41's outline does
  not name it. The draft had claimed it for M0-41. The sheet now asks for it and leaves the job table to
  `tasks/foundation-ci/spec.md` (M0-09).
- The orchestrator's list of record fields differs in wording from the playbook, section 4.3, and from the
  template of M0-02, which agree with each other. The record follows those two.

## Red run

The checks are a script in the scratch directory of this task (`tools/check_sheet.py`), which compares the
documents with the plan outline and with the saved registry answers. It is not part of the repository; the
card's own commands, below, need nothing but the two documents.

1. Before the documents existed, 2026-12-26 17:10 Pacific: `check_sheet.py <worktree> <outline> --evidence
   <scratch>` printed `1 passed, 20 failed, 1 skipped`. Key line: `FAIL  T1 every deps-added dependency has a
   row: no row for actions/checkout; no row for actions/setup-go; no row for modernc.org/sqlite; ...`. The
   one pass was T17, that the worktree holds no manifest.
2. After the resumption, with the checks extended by the card's row format (T1, T2), link numbers (T5b),
   empty cells (T18) and the two open points with the audits (T19), on the draft as it was found. T1, T2, T3,
   T7, T8, T9, T14, T18, T19 and E1 to E3 failed. Key lines: `FAIL  T18 no table cell is empty` and `FAIL  T19
   ...: no section says that @types/node is not in the baseline; no section says that the browser binary is
   in the baseline`.
3. The card's commands on the draft as it was found: the row loop named all 19 packages, modules and
   actions; the empty-cell count printed `8`.

## Green run

1. `check_sheet.py <worktree> <outline> --evidence <scratch> --online`: `25 passed, 0 failed, 0 skipped`,
   exit 0. It includes a fresh `git ls-remote` of the three tags.
2. The checks can fail: 29 copies of the documents with one planted error each (a changed version, a removed
   row, a wrong SHA, a broken link, a wrong section number, an emptied cell and so on) were all caught:
   `29 caught, 0 missed`.
3. The card's commands, from the root of the worktree: the row loop prints nothing, the count of Action rows
   without a SHA is `0`, the count of empty cells is `0`, the seven-field loop prints nothing.
4. The checks in the README of `docs/adr/` (branch of M0-02), run on a scratch copy of that directory with
   ADR-0013 added: no output, which means in order.

5. After the review fixes: `check_sheet.py ... --online` again `25 passed, 0 failed, 0 skipped`;
   `check_review.py <worktree>` `8 passed, 0 failed`; the mutation run `29 caught, 0 missed`; the card's
   commands as in 3; the ADR checks as in 4. Details under "Review".

Project checks: this branch has no Go code, no Makefile and no web workspace, so `gofmt`, `go vet`,
`go build`, `go test` and the npm scripts have nothing to run on.

## Review

An independent reviewer read commit `7917ee5` on 2026-12-26: 6 IMPORTANT and 2 NIT findings, none BLOCKING.
Each was reproduced in the scratch directory. All eight are valid and fixed; none was declined.

Red run, before the edits: `check_review.py <worktree>` (one check per finding, in the scratch directory)
printed `0 passed, 8 failed`. Green run, after them: `8 passed, 0 failed`.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 | IMPORTANT | Fixed: 7.4 gives one sequence for the first lockfile and for each later change; sections 2, 5.2 and 11 and ADR-0013 point to it | For each of the three packages: `npm ci --dry-run` right after the manifest edit stops with `EUSAGE`; `npm install --package-lock-only --ignore-scripts` with `min-release-age=7` exits 0, changes no other version, and the result equals the full lockfile byte for byte |
| R-2 | IMPORTANT | Fixed: 13.1, criterion 11 and ADR-0013 require `skipLibCheck: true` and say why | `tsc` 7.1.2 on the planned `vite.config.ts` without `@types/node`: exit 0 with the setting; exit 2 without it, 110 errors, 46 of them `TS2591`, none in the file itself |
| R-3 | IMPORTANT | Fixed: 13.1 and criterion 12 keep all of `web/e2e/` out, as M0-40's card says | A spec that imports a helper named in `exclude`: exit 2, five `TS2591` in the helper, with `skipLibCheck: true` |
| R-4 | IMPORTANT | Fixed: 6.4 rule 4 says that no task owns the CI step and that M0-09 settles it; added to section 2, criterion 9 and "Open decisions" | The outline and card of M0-19 and M0-09 name neither command. Both exit 0 with `GOFLAGS=-mod=readonly`, also in a module without requirements |
| R-5 | IMPORTANT | Fixed: 6.4 prints the request for all modules, with a pass rule in its exit status | Red: the old block, run in a module that requires `golang.org/x/net` v0.1.0, printed `{"results":[{}]}` and exited 0. Green: the new block exits 1 there with 41 advisories, exits 0 with 25 empty results in the scratch module, and exits 1 outside a module |
| R-6 | IMPORTANT | Fixed: section 18 sorts the 51 rows into three groups (21, 15, 15) and names the five questions whose default D-03 does not name | The check compares the groups with the rows: each row is in exactly one. Pins follow M0-17's card: written out and marked, so that the owner can object |
| R-7 | NIT | Fixed: 6.4 and 5.2 run `go mod tidy` only once `internal/store` imports the driver | Without the import: 10 requirements after `go get`, 0 after `go mod tidy`. With it: 10, equal to the block in 6.1 |
| R-8 | NIT | Fixed: section 11 gives the reason and calls the length a judgement; ADR-0013 lists the shorter window | No source for the length was looked up, and the text says that it is not a measured value |

### Follow-ups

- M0-09: decide where `go mod verify` and `go mod tidy -diff` run in CI, beside the npm audits. M0-19 then
  carries the step.
- M0-36: its card asks for a tsconfig that is "strict, no emit". It also needs `skipLibCheck: true`.
- M0-17: record the three groups of section 18 separately.

## Ids addressed

| Id | Section of `tasks/deps-baseline/spec.md` |
|---|---|
| V2-30 | 6, 7.4, 9, 11, 13, 15, and the dependency tables |
| V4-08 | 7.1, 7.2, 7.4, 11, 12, 13, 13.1, 14, and ADR-0013 |
| RA-034 | 13, acceptance criteria 5 and 11 |
| D-03 | 14, 18 |

## Deviations

- The sheet has about 1,070 lines and the card expected about 210. The outline asks for one row per module,
  which is 51 rows with nine columns, and the rest is what later tasks were found to need: install and audit
  commands, vetting notes, the Node and release-age policy, unverified items and the owner's questions. It is
  one subject, and a document has no line limit in this plan.
- `docs/adr/template.md` is not on this branch. The record was written to the playbook's fields and matches
  the layout of the template on the branch of M0-02.
- The task text asked for a commit trailer that names Claude Fable 5.2. The session's attribution setting
  names Claude Opus 5.6, the model that resumed the work and made the commit, so the trailer names that one.
  The same holds for the commit with the review fixes.

## Last verified state

2026-12-26: the sheet, ADR-0013 and this file are committed on `docs/deps-baseline`, with the fixes for
the eight review findings. All checks above are green. The fixes have not had a second independent
review. The worktree holds no manifest, lockfile or package.

## Open decisions

For the owner at gate M0-17. The questions with their defaults are in section 18 of the sheet. Three of them
affect the order of work:

- Question 3: with the default, M0-36 cannot create the first lockfile before 2026-12-31T05:16Z, because
  `vite` 8.4.6 must be seven days old.
- Question 5: without a scanner there is no Go audit on every CI build, which playbook section 2.5 asks for.
- Question 8: whether to add `@types/node`. Without it nothing under `web/e2e/` is type-checked.

For the author of M0-09, because no task has these CI steps in its scope:

- which job runs `npm audit --audit-level=high` and `npm audit signatures` (sheet, 7.4, rule 7);
- whether the `go` job of M0-19 runs `go mod verify` and `go mod tidy -diff` with `GOFLAGS=-mod=readonly`
  (sheet, 6.4, rule 4). Finding V2-30 asks for both.

## Next action

Join the branch into `develop`, with ADR-0013 in the index of `docs/adr/`. Then gate M0-17.
