# M0-16 · Gate: track the agent rules and the plan in git

Risk: high. Agent policy files and the V1 plan come under version control. The spec is
[`spec.md`](spec.md); it was written before the plan files were added.

## State before editing

- 2026-12-26. Branch `chore/track-agent-setup`, cut from `develop` at `6d27daf`, in the linked worktree
  `.claude/worktrees/M0-16`. `git status --short --branch` printed `## chore/track-agent-setup` and nothing else.
- `develop` holds the twelve rule files since `79d014f` and seven finished tasks. `main` is at `46673dd`.
  Nothing is pushed.

## Mode and authority

Unattended. The owner wrote on 2026-12-26: "Accept this as my blanket approval for this project. Continue till
completion of all of the work". The session reads this as the explicit request that this task needs. That
reading is the session's own. It does not reach a push, a pull request or a merge into `main`.

## Plan

1. Commit this file and the spec.
2. Add the eight plan files under `tasks/v1-plan/` in a commit that holds nothing else.
3. Run the checks of the spec and record them here.
4. Have the branch reviewed independently, then merge it into `develop`.

## Checks

Recorded in a later commit, after the plan files are added.
