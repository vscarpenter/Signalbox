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

Run on 2026-12-26 in the linked worktree, on the tracking commit `af34a63`. The numbers are the criteria of the spec.

| # | Check | Result |
|---|---|---|
| 1 | `git ls-files AGENTS.md CLAUDE.md .claude` and `git ls-files tasks/v1-plan` | 12 rule files and 8 plan files |
| 2 | `git diff --cached --name-status` before the commit, `git show --stat` after it | Eight `A` lines, all under `tasks/v1-plan/`; 8 files changed, 11468 insertions |
| 3 | `git diff --stat 79d014f HEAD -- AGENTS.md CLAUDE.md .claude` | Prints nothing |
| 4 | `git check-ignore --no-index AGENTS.md CLAUDE.md .claude/settings.json tasks/v1-plan/todo.md` | Prints nothing |
| 5 | The plan tool on the drafts and on the assembled files | 0 errors: 180 cards for 180 tasks, 508 requirements mapped (465 to tasks, 43 deferred with a reason), every dependency named on both sides, one task outside the closure of the last gate (M0-46, named with its reason in `plan.md` section 8) |
| 6 | A search of the eight files for home paths, temporary paths, mail addresses, key patterns and session links | Nothing found. The same search finds all five faults in a test file made for it |
| 7 | Relative Markdown links | The eight files have none outside code. Each plan file that they name exists, except `tasks/v1-plan/size-actuals.md`, which task M0-46 creates |
| 8 | "Gate M0-16 record" in `tasks/v1-plan/todo.md` | Has the date, the owner's sentence, the note on whose reading it is, the D-02 answer, the worktrees with the unguarded one named, and the open check |
| 9 | The line of M0-16 in the checklist | `[~]`, with the check written as a Needs decision note in the record |
| 10 | `git rev-parse --short main`; no push command was run | `46673dd`, as before |

The hooks in a linked worktree, checked without a Claude Code session. The two hook command lines of
`.claude/settings.json` were run from this worktree with a prepared tool call on standard input:

| Tool call given to the guard | Exit status | Output |
|---|---|---|
| A commit with `git -C` aimed at a clone where `main` is checked out | 2 | `Blocked: Direct commit to protected branch (main). Ask a human for explicit confirmation (AGENTS.md, Protected actions).` |
| A commit with `git -C` aimed at this worktree, on the task branch | 0 | none |
| The session-start hook | 0 | the list of task notes |

No commit was attempted in these runs: the guard only reads the command text. A worktree of a branch cut from `main`
(`M0-10`) has no `.claude/` directory at all.

## Deviations

- The branch has one commit more than the spec lists. `develop` moved while the plan was finished, and the checklist
  names the tasks merged meanwhile, so `develop` at `3bc7f12` was merged into this branch before the plan was added
  (`69911f1`). No rebase.
- The plan was assembled outside the repository by a script from drafts. The drafts and the script are not tracked. A
  later change to the plan is made in the files under `tasks/v1-plan/`.
- `tasks/v1-plan/todo.md` has 281 lines. The format note that the drafts followed, which is not tracked, aims at 150
  to 270 lines for it. The gate record accounts for the difference, and each later gate adds its record.

## Open decisions

- Needs decision, for a person with a Claude Code login: the linked-worktree check, written out in "Gate M0-16 record".
  Until it is done the checklist line stays `[~]`.
- The standing approval is read by the session as the explicit request for this task. The owner has not confirmed that
  reading in separate words.
- The plan names two gaps of its own under "Resuming From Here": no task builds the control "Pause live updates", and
  the follow-ups of three finished tasks are not on the cards yet.

## Last verified state

2026-12-26, branch `chore/track-agent-setup` at the commit that adds this text, on top of `af34a63`. The checks above
ran on `af34a63`; only this file changed after them. An independent review of the branch has not run yet. Nothing is
pushed.

## Next action

The independent review of the branch, then the merge into `develop`.
