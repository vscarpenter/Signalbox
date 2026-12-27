# M1-22 · Build the fake `gh` helper and the `gh` runner

Risk: high. The package starts an external program that holds the operator's GitHub credentials. A wrong argument could
ask for another repository or renew the credential, and a careless error text could carry a token into a log.

The contract is [`spec.md`](spec.md).

Branch: `feat/gh-runner`, created from `develop` at `3292098`, checked out in a linked worktree. Recorded before the first
edit: `git status --short --branch` printed `## feat/gh-runner` and nothing else.

Gate: the record of gate M0-18 in `tasks/v1-plan/todo.md`, as it is on `develop`, approves the area specs under the owner's
standing approval and not in the owner's own words. It approves them as they are on `develop` at `0800fa5`; the last
commit that changed one of them is `1282665`. `tasks/collectors/spec.md` has not changed since.

## Goal

One package starts `gh`, with fixed arguments that name the pinned repository, and says whether GitHub data is available.
Every test replaces `gh` with a fake that holds no credential.

## Scope

- `internal/collectors/ghrun`: the identity of a repository, the probe, the rate budget, the two lists of pull requests, one
  pull request by number, and the required checks.
- `internal/testutil/fakegh`: the fake program and its canned answers.
- The source scan for call sites of `gh`, in a form that M1-16 can use for git.
- A short section in `docs/testing.md`.

## Out of scope

Section 5 of the spec names the owner of each item.

## Plan

- [x] Read the card, the area spec, the notes of M1-14 and M1-51
- [x] Record the branch and `git status`; write this file
- [ ] Spec, in a commit of its own
- [ ] The fake: stub, tests, red run, code, green run
- [ ] Part 1, core and probe: stub, tests, red run, code, green run
- [ ] Part 2, lists and queries: stub, tests, red run, code, green run
- [ ] `docs/testing.md`
- [ ] Break each rule in a copy; the marker run; project checks

## Acceptance criteria

Those of section 7 of the spec.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.
