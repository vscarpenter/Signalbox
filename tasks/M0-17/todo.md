# M0-17 · Gate: approve the dependency baseline

The gate is high-risk: dependencies need explicit approval and vetting. This file holds the notes for the gate. The
gate's own branch, `docs/gate-dependency-approval`, may hold only the record in `tasks/v1-plan/todo.md` and the status
of ADR-0013, so these notes come in with the correction below, on a branch of their own.

## Step 1: one correction to the sheet, before the record

Risk: routine. One row and one list item of a document change. No dependency is added, removed or changed.

- 2026-12-26. Branch `docs/deps-baseline-git-floor`, cut from `develop` at `3bc7f12`, in a linked worktree.
  `git status --short --branch` printed `## docs/deps-baseline-git-floor` and nothing else.
- What changed in `tasks/deps-baseline/spec.md`: the `git` row of section 10.3 says "2.45.0 or newer" where it said
  "Unverified", and item 11 of section 17 no longer lists `git` among the tools whose floor is unknown.
- Why: the review of the plan found that the collectors pass `--no-lazy-fetch` on every git call (task M1-16), and that
  no task set a minimum version. The plan's card for this gate asks for the correction before the record is written.

Evidence, gathered on 2026-12-26:

| Fact | Source | Result |
|---|---|---|
| git 2.45.0 introduced the option | `Documentation/RelNotes/2.45.0.adoc` in the git repository, read from `raw.githubusercontent.com/git/git/master` | Line 120: `"git --no-lazy-fetch cmd" allows to run "cmd" while disabling lazy fetching of objects from the promisor remote` |
| The notes of 2.46.0 do not introduce it | The same directory, `2.46.0.adoc` | Its one line with "lazy" is about `promisor.quiet` |
| git refuses a global option it does not know | `git --no-such-option version` on git 2.56.1 | Usage text and exit status 129 |
| The option works on the installed git | `git --no-lazy-fetch version` | `git version 2.56.1`, exit status 0 |

Not checked: the notes of 2.44.0 (the server answered 503), so "introduced in 2.45.0" rests on the 2.45.0 notes
alone. No run on git 2.45.0 itself: the machine has 2.56.1. The sheet says so in item 11, and names M0-19 for it.

Checks: the link from item 11 to section 10.3 resolves, and both tables keep their column counts
(`awk -F'|' 'NR==772 || NR==1000 {print NF}'` prints 6 and 5, as for their neighbours).

## Step 2: the record (not on this branch)

Planned on `docs/gate-dependency-approval`, after gate M0-16 is merged: the record under "Gate M0-17 record" in
`tasks/v1-plan/todo.md`, one line for each of the 51 rows of the sheet and one for each of its eight questions, then
the status of ADR-0013 in a commit of its own. An independent review reads that branch before it is merged.

What the standing approval of 2026-12-26 covers there, and what it does not, is written in the gate's card
(`tasks/v1-plan/cards-M0.md`) and repeated in the record. In short: the rows that the plan named when the approval was
given count as approved; rows and choices that the sheet added later are listed with the default that applies
meanwhile, and wait for the owner's own words.

## Last verified state

2026-12-26, this branch at the commit that adds this file. Nothing is pushed.

## Next action

Merge this branch into `develop`. Then step 2.
