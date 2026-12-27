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
these notes planned the status change on the gate's branch; the card is right. Since 2026-12-26 that row has its answer
(step 3), so the status waits for the three questions only.

An independent read built the list of rows from the sheet's tables on its own and compared it with the record: 51 rows,
none missing, none invented, none with a wrong version, commit or decision. It passed the record and named four points
in the notes under the table, which the second commit of the branch applies (`708a723`).

What the standing approval of 2026-12-26 covers, and what it does not, is written in `tasks/v1-plan/plan.md` (sections 1
and 4), in the gate's card and in the record. In short: 19 rows count as approved as the session reads the owner's
sentence, 14 more were pinned by the sheet after it, and 18 are open, because the plan did not name them when the
sentence was written. The plan goes on with sixteen of the open rows by the session's own choice. The other two,
`@axe-core/playwright` and `actions/setup-node`, are not added before the owner answers. The owner answered on these two
on 2026-12-26 (step 3), so 16 rows were open then. Since 2026-12-27 it is 17 (step 4).

## Step 3: the owner's answer of 2026-12-26

Written on the branch `docs/owner-answer-1`, cut from `develop` at `1d4a1ab`.

- The question. The session sent the plan to the owner and asked, most recently shortly before 23:05 local time: "Do you
  confirm my reading of your approval as written in `plan.md` section 1, and may I add `@axe-core/playwright` to the web
  workspace's development dependencies and `actions/setup-node` to the CI workflow when their tasks come up?"
- The answer. The owner wrote at about 23:05 local time, in one word: "Confirmed". The word repeats the verb of the
  first half of the question, and the owner named neither row. That it answers the second half too is the session's
  reading, and the owner can correct it.
- What changed in the record. The reading of the standing approval is confirmed as `plan.md` section 1 has it, with its
  limits. The rows `@axe-core/playwright` and `actions/setup-node` are approved. Of the 51 rows, 19 are approved, 14 are
  approved and were pinned after the approval was given, 2 are approved in answer to the session's question, and 16 are
  open.
- What stays open. Questions 3 to 8 of the sheet, the 16 open rows, and the counting rule of D-01 (gate M0-18) were not
  part of the question. Nothing under "Not given" or "Cannot be given in advance" in `plan.md` section 1 is lifted, and
  no recovery plan is confirmed.
- M1-45 and M0-41 may add their rows, each at the pin of the sheet and vetted as the sheet says. Nothing was installed
  with this step.
- How it was checked. Two independent readers read the change on 2026-12-26. One compared every changed sentence with
  the owner's exact words, which it took from the session's transcript, and looked for anything overstated. The other
  looked for sentences left stale and for places that now disagree. They raised 19 findings, 2 of them blocking: a
  sentence that said the owner had read the paragraph, and a line of the checklist that still counted 18 open rows. An
  editor answered the findings, a third reader checked that round, and the session closed what was left, most of it in
  the checklist, which only it edits. A fourth reader read that round on 2026-12-27 and found one fault: a sentence
  said that the session had told the owner how the one word is read, and the session's transcript holds that note
  only as a progress note, not as a message. The sentence was taken out, and telling the owner in a message became the
  next action; it is done (step 4). The plan tool reports 0 errors. The paragraph of `plan.md` section 1 that the
  question named, with its five bullets, is unchanged byte for byte.

## Step 4: a 52nd row and a question on two cells (2026-12-27)

Written on the branch `docs/plan-upkeep-2`, cut from `develop` at `8966f4a`.

- What happened. The second read across the area specs (`tasks/cross-review-2/todo.md`) changed the dependency sheet,
  on a branch of its own as section 15 of the sheet asks (`docs/deps-sheet-round-2`, commit `5188d98`, on `develop`
  since `30ee4ae`). The sheet gained a 52nd row, the command-line program `sqlite3` 3.54.1 (decision YF-4), and a
  question to the owner about the Purpose cells of the rows `actions/setup-go` and `actions/setup-node` (decision
  YF-5, ruling O-2).
- The new row is open: neither approved nor struck. The owner's sentence of 2026-12-26 and the owner's answer of that
  day are both older than the row, so neither covers it. The plan does not go on with it. No task installs the
  program, and until the owner approves the row a task that tries the restore of the store uses the way without the
  program (`tasks/store-schema-v1/spec.md`, section 8.3) and says so in its notes. M0-25 is the first task whose card
  needs the program.
- The two cells are unchanged, word for word. Both rows are approved in the record, and a change to an approved row
  needs the owner's own words. The sheet says what is behind in them (its section 9, rule 6, and its section 18).
- What changed in the record. Its table has 52 lines. 17 rows are open: the 16 of 2026-12-26 and `sqlite3`. The 51
  lines of 2026-12-26 are unchanged. Section 4 of `plan.md` has the program in its table of tools and a paragraph on
  the new row. In section 1 of `plan.md` the table of the lines marked `[~]` counts 17 open rows, and the paragraph on
  the owner's answer says when the owner was told how the one word is read. The record says the same.
- What the owner was told, each time in the final reply of a turn, which the session's transcript keeps as a message.
  On 2026-12-27 at about 00:34 local time: how the one word of 2026-12-26 is read, with the request to say if only the
  first half of the question was meant. This was the next action of step 3. On 2026-12-27 at about 05:50 local time:
  the new row, that it stays open until the owner approves or strikes it, and the question on the two cells. The
  owner's next message came at about 06:14 local time: "Commit and merge. Then proceed". It answered the session's
  list of next steps and names no row and no cell. So the owner has not corrected the reading of the one word, and has
  not answered on the row or on the cells.
- How it was checked. An independent reader, which did not write the edits, read them before the merge: the four edits
  to `plan.md`, the record, the checklist's status and resume text, this file and the account of the upkeep in
  `tasks/M0-16/todo.md`. It read them against the sheet, the record of the second read, the store spec, git and the
  entries of the session's transcript that hold the messages to the owner. It found nothing that blocks, eleven
  important points and seven on wording, in the checklist and in the notes of gates M0-16 and M0-17. Of the eleven,
  six were sentences that the edits had made stale, two were wrong counts, and three were wrong statements in the new
  text. The session put in the reader's own text for all 18 by script, and the reader read the result again. It then
  raised four more points, three of them important and one of those a fault in its own text; the session put in its
  text for these too.

## Last verified state

2026-12-26, `develop` at `104c693`: the record is merged, and the line of M0-17 in the checklist is marked `[~]`. Nothing
was installed for this gate. Nothing is pushed.

2026-12-27, branch `docs/owner-answer-1`: this branch adds the owner's answer to the record, and the line of M0-17 stays
`[~]`. Nothing was installed for this gate. Nothing is pushed.

2026-12-27, branch `docs/plan-upkeep-2`: this branch adds the 52nd line and the count of 17 open rows to the record,
and the line of M0-17 stays `[~]`. Nothing was installed for this gate. Nothing is pushed.

## Open decisions

For the owner: questions 3 to 8 of the sheet and the 17 open rows, as the record lists them, and whether the Purpose
cells of the rows `actions/setup-go` and `actions/setup-node` change. The session told the owner on 2026-12-26 that
the questions and the 16 rows of that day wait for an answer, and on 2026-12-27 about the row `sqlite3` and the two
cells (step 4). The owner's answer of 2026-12-26 settles none of them.

## Next action

Nothing for the session until the owner answers on the open questions, the open rows or the two cells. The step that
stood here, telling the owner how the one word is read, is done (step 4). When an answer comes: write it into the
record with its date and the owner's words, and change the status of ADR-0013 when questions 3, 4 and 7 are answered.
If the owner approves the row `sqlite3`, the cards that try the restore of the store are changed to say so. If the
owner changes a Purpose cell, the sheet changes on a branch of its own (its section 15). M0-41 and M1-45 no longer
wait for a row: their cards say that the owner approved it.
