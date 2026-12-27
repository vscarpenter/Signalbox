# M1-15 · Prove the git execution strategy against planted vectors

Risk: routine. Test code and the section "Result" of one decision record. No product package changes. git runs only in
temporary repositories, and the planted programs only append their name to a file beside them. The way it could hurt is a
planted program or setting that reaches a real repository or the configuration of this machine, so everything is planted
through `gitfix`, below `t.TempDir()`.

Branch: `test/git-strategy-spike`, created from `develop` at `3292098`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## test/git-strategy-spike` and nothing else.

## Gate and specs

- Gate: "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read at `3292098`. It approves the area specs under the owner's
  standing approval of 2026-12-26, not in the owner's own words. It names the commit of the specs: `develop` at
  `0800fa5`. `git diff 0800fa5 HEAD -- tasks/collectors` prints nothing, so this task read the approved text.
- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), sections 2.2 and 3.1 to 3.9. Decision record:
  [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md), status Proposed.
- Design of the experiment: [`spec.md`](spec.md). Card: M1-15 in `tasks/v1-plan/cards-M1.md`.

## Goal

ADR-0014 names the git execution strategy on evidence: the richest candidate under which git runs no program that the
repository configured and creates no lock file in the user's repository. The fixtures stay as a regression suite.

## Scope

- `internal/testutil/gitvectors`: one fixture for each vector V1 to V15 of the area spec, and the watch for lock files.
- The two candidate runners and the assertions, as integration tests of that package.
- The section "Result" of ADR-0014: table, measurements, strategy, what it costs.

## Out of scope

The product runner, its typed methods and the path policy (M1-16). Edits to the area spec, `internal/proc` or any product
code. Options B and C of D-08. macOS.

## Plan

- [x] Read the card, the area spec, ADR-0014, the notes of M1-13, M1-14 and M1-51, and the code
- [x] Record the branch and `git status`; write this file and `spec.md`
- [ ] Fixtures: stub, controls, red run, vectors, green run
- [ ] Runners: stub, assertions, red run, the two command sets, green run
- [ ] Measure: the table, 200 rounds of the racy vector, a repository of some thousand files
- [ ] Break the rules of the code on purpose, in a copy
- [ ] ADR-0014, project checks, notes

## Acceptance criteria

1. Under the chosen strategy no marker, no new lock file and an unchanged real index on every vector (T2 to T4).
2. Each vector is shown live by a plain command, or ADR-0014 calls it unproven (T1, C2).
3. ADR-0014 has the result table with one row for each vector and candidate, the version of git, the measurements, the
   chosen strategy, every program that never runs, and what the strategy does not see (C1).
4. No file is created outside the temporary directories of the tests.
5. If neither candidate passes, a Needs decision note stands here and M1-16 has not started.

## Assumptions

None is confirmed by the owner.
