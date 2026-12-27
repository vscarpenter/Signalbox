# M0-17 · Gate: approve the dependency baseline

The gate is high-risk: dependencies need explicit approval and vetting. This file holds the notes for the gate. The
gate's own branch, `docs/gate-dependency-approval`, may hold only the record in `tasks/v1-plan/todo.md`, so these notes
came in with the correction below, on a branch of their own.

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

## Step 2: the record

Done on `docs/gate-dependency-approval`, which is merged into `develop` (`104c693`). The record is under "Gate M0-17
record" in `tasks/v1-plan/todo.md`: one line for each of the 51 rows of the sheet and one for each of its eight
questions. The branch changed that file only.

ADR-0013 stays `Proposed`. Its status changes in the commit that records the owner's answers to questions 3, 4 and 7 of
the sheet and to the row of `@axe-core/playwright` (card M0-17 in `tasks/v1-plan/cards-M0.md`). An earlier version of
these notes planned the status change on the gate's branch; the card is right.

An independent read built the list of rows from the sheet's tables on its own and compared it with the record: 51 rows,
none missing, none invented, none with a wrong version, commit or decision. It passed the record and named four points
in the notes under the table, which the second commit of the branch applies (`708a723`).

What the standing approval of 2026-12-26 covers, and what it does not, is written in `tasks/v1-plan/plan.md` (sections 1
and 4), in the gate's card and in the record. In short: 19 rows count as approved as the session reads the owner's
sentence, 14 more were pinned by the sheet after it, and 18 are open, because the plan did not name them when the
sentence was written. The plan goes on with sixteen of the open rows by the session's own choice. The other two,
`@axe-core/playwright` and `actions/setup-node`, are not added before the owner answers.

## Last verified state

2026-12-26, `develop` at `104c693`: the record is merged, and the line of M0-17 in the checklist is marked `[~]`. Nothing
was installed for this gate. Nothing is pushed.

## Open decisions

For the owner: questions 3 to 8 of the sheet and the 18 open rows, as the record lists them. The session told the owner
on 2026-12-26 that these wait for an answer.

## Next action

None for the session until the owner answers. Then: write each answer into the record with its date and the owner's
words, change the status of ADR-0013 when all four of its open parts are answered, and tell the tasks that wait for a
row (M0-41 and M1-45).
