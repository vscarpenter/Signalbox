# M0-16 · Gate: track the agent rules and the plan in git

Risk: high. The task puts agent policy and the V1 plan under version control. The repository rules ask for an
explicit owner request before agent policy is touched, and the plan decides how every later task is done.

## Goal

Every linked worktree made from `develop` holds the agent rules, the guard hook and the V1 plan, so each task
is done under the same rules and from the same plan.

## Inputs / Outputs

Inputs:

- The twelve rule files, already tracked since commit `79d014f`: `AGENTS.md`, `CLAUDE.md` and ten files under
  `.claude/`. This task does not change them.
- The V1 plan, assembled outside the repository from drafts that eight independent reviewers and one verifier
  checked: eight Markdown files.

Outputs, on branch `chore/track-agent-setup`, cut from `develop`:

| Commit | Content |
|---|---|
| 1 | `tasks/M0-16/spec.md` and `tasks/M0-16/todo.md` |
| 2, the tracking commit | The eight files of `tasks/v1-plan/` and nothing else: `plan.md`, `todo.md`, `cards-M0.md`, `cards-M1.md`, `cards-M2.md`, `cards-M3.md`, `traceability.md`, `spec-review.md` |
| 3 | The verification evidence in `tasks/M0-16/todo.md` |

`tasks/v1-plan/todo.md` carries the record of this gate under the heading "Gate M0-16 record".

After the merge into `develop`, the files under `tasks/v1-plan/` are the only source of the plan. A later
change to the plan is made there, on a branch.

## Constraints

- No content change to a rule file, a hook or a skill. `git diff --stat 79d014f HEAD -- AGENTS.md CLAUDE.md .claude`
  prints nothing.
- The plan files hold no credential, no private detail of a person, and no path outside the repository.
- Commits are made in the linked worktree with `git -C`. Nothing is pushed. `main` stays unchanged.
- The owner's request is the standing approval of 2026-12-26. The record quotes it and says that the reading
  of it is the session's own.

## Edge Cases

- A worktree on a branch that was cut from `main` has no `.claude/settings.json`. The record names each such
  worktree as unguarded.
- A plan file names a file that a later task creates. Such a name is not a broken link. A link between two
  plan files must resolve.
- The plan changes while tasks run. The checklist is edited only by the orchestrating session or by a gate
  branch, so two branches never edit it at once.
- The person's check is not run by an agent. Until a person has run it, the checklist line is `[~]`, and the
  record says that the line opens M0-18.

## Out of Scope

- A Stop hook (decision D-02: none now), branch protection on `main` (M0-43), and any edit to `AGENTS.md`
  (M0-43 or M2-68).
- Pushing, a pull request, or a merge into `main`. They wait for the owner's word.
- Copying Signalbox's product hooks into `.claude/settings.json`. That is never done.
- Changing the plan's content. This task adds the plan as it was assembled.

## Data-Loss Recovery

Not applicable. The task adds files and changes none. To undo it, revert the merge commit on `develop`.

## Acceptance Criteria & Verification Steps

| # | Criterion | Check |
|---|---|---|
| 1 | The rule files and the plan are tracked on `develop` | `git ls-files AGENTS.md CLAUDE.md .claude tasks/v1-plan` lists twelve rule files and eight plan files |
| 2 | The tracking commit holds only the plan | `git show --stat --format= <tracking commit>` lists eight added files under `tasks/v1-plan/` |
| 3 | No rule file changed | `git diff --stat 79d014f HEAD -- AGENTS.md CLAUDE.md .claude` prints nothing |
| 4 | No plan file is ignored | `git check-ignore --no-index AGENTS.md CLAUDE.md .claude/settings.json tasks/v1-plan/todo.md` prints nothing |
| 5 | The plan is whole | The plan tool reports 0 errors for the assembled files: 180 cards, each requirement mapped, every dependency named on both sides |
| 6 | No credential, private detail or outside path | A search of the eight files for home paths, temporary paths, mail addresses and key patterns finds nothing |
| 7 | Links between plan files resolve | Every relative Markdown link in the eight files points at an existing file |
| 8 | The record is complete | "Gate M0-16 record" has the date, the owner's sentence, the note that the reading is the session's, the D-02 answer, the output of `git worktree list` with unguarded worktrees named, and the open person's check |
| 9 | The person's check stays open | The line of M0-16 is `[~]`, and a Needs decision note describes the check |
| 10 | Nothing left the machine | `git rev-parse main` is `46673dd…` as before, and no push was made |
