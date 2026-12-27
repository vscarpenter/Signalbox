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

## Review

A reviewer and then a verifier, both independent of the author, read the branch at `303c8e5` on 2026-12-26. Verdict: fail,
for one blocking finding. All ten criteria of the spec held. The findings, and what was done about each:

| Finding | Rated | What it said | What was done |
|---|---|---|---|
| R-1 | blocking | `plan.md` section 1 said that the approval came "after the gates above were drafted", and that the session "said so to the owner in its reply". The first was false for four of the nine gates, for the gate table, and for sections 2 and 4. The second held for a part of the reading only. | The paragraph is replaced by the order of events: the time of the sentence, the message it followed, what the plan held then, that the owner had seen none of it, and what the reply named. The session checked the three quotes against its own record. |
| R-2 | minor | Card M0-18 said the approval "already covers" the default of D-01, which the session changed later. | Card M0-18 corrected. Section 1 now says that section 2 was revised later the same day. |
| R-3 | important | Card M0-17 counted `@axe-core/playwright` and `actions/setup-node` as covered. Both entered the plan after the sentence. | Card M0-17 and `plan.md` section 4 corrected: 17 rows of the sheet are not covered. The record of M0-17 lists the two as open. |
| R-4 | important | The lists of what waits for the owner left out the 13 further Go modules, and no default was written for them. | Added to `plan.md` (section 1 and section 4), to `todo.md` and to card M0-17. A default is written and put to the owner: they come with the driver. |
| R-5 | important | Two texts named the wrong settings file for sessions in a worktree. | `plan.md` section 8 and card M0-07 corrected. |
| R-6 | important | The resume notes called five blocked tasks startable. | "Resuming From Here" rewritten from git. |
| R-7 | important | Follow-ups of finished tasks were promised without a place. | The resume notes name the task notes that hold them, and the two points that are in none of them. The cards are corrected at the next upkeep of the plan. |
| R-8 | minor | Two times were later than the commit that holds them. | Rewritten. Times are read from the clock now, not written from memory. |
| R-9 | minor | The state of the branches moved during the review. | `develop` merged again (`3b3e028`), and the state rewritten. |
| R-10 | minor | Card M0-19 was behind the merged CI spec. | Corrected. |
| R-11 | minor | One late note was missing on its card, and card M0-03 named a task that needs no clock. | Cards M0-41 and M0-03 corrected. |
| V-1 | minor | `plan.md` gave 517 lines for the product spec. It has 516. | Corrected. |
| V-2 | minor | The gate table put D-11, D-12 and D-15 at one gate each. The cards put them at both. | Corrected. |
| V-3 | minor | The sentence on the installer was looser than the cards. | Corrected. |
| V-4 | minor | The card files said that three of their fields are generated from the outline, which is not tracked. | The first lines of the four card files and three rows of the traceability table corrected. |
| V-5 | minor | "D-02: default accepted" did not say by whom. | The gate record corrected. |
| V-6 | minor, not on this branch | `TestLeftovers` of the git fixture fails when the caller's environment sets `GOTMPDIR`. | Not changed here. The resume notes name it for a later fix. |

One change is the session's own, not asked by the review: card M0-17 now leaves ADR-0013 `Proposed` at its gate, because
the decision of that record includes three values that D-03 does not name. The second check reads it with the rest.

After the corrections the plan tool reports 0 errors again (180 cards, 21 card files, closure, outline), and the search for
private details and machine paths finds nothing in the eight files.

## Deviations

- The branch has more commits than the three that the spec lists. `develop` moved twice, and the checklist names the
  state of `develop`, so it was merged into this branch before the plan was added (`69911f1`) and again after the
  review (`3b3e028`). The corrections after the review are two more commits. No rebase.
- The plan was assembled outside the repository by a script from drafts. The drafts and the script are not tracked. A
  later change to the plan is made in the files under `tasks/v1-plan/`.
- `tasks/v1-plan/todo.md` has 283 lines. The format note that the drafts followed, which is not tracked, aims at 150
  to 270 lines for it. The gate record accounts for the difference, and each later gate adds its record.

## Open decisions

- Needs decision, for a person with a Claude Code login: the linked-worktree check, written out in "Gate M0-16 record".
  Until it is done the checklist line stays `[~]`.
- The standing approval is read by the session as the explicit request for this task. The owner has not confirmed that
  reading in separate words.
- The plan names two gaps of its own under "Resuming From Here": no task builds the control "Pause live updates", and
  the follow-ups of three finished tasks are not on the cards yet.

## Last verified state

2026-12-26, 20:38. Branch `chore/track-agent-setup`: the plan as corrected after the review, and this file. The ten
checks above ran on `af34a63`. After the corrections the session ran again: the plan tool (0 errors), the comparison
of the eight files with the assembly (no difference), and the search for links, private details and machine paths
(nothing found). An independent second check of the corrections has not run yet. Nothing is pushed.

## Next action

The second check of the corrections, then the merge into `develop`. After the merge the plan is sent to the owner,
with section 1 of `plan.md` pointed out: it says what the standing approval was given on.
