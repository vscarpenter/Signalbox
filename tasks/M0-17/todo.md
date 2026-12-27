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
on 2026-12-26 (step 3), so 16 rows are open now.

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
  only as a progress note, not as a message. The sentence was taken out, and telling the owner in a message is now the
  next action below. The plan tool reports 0 errors. The paragraph of `plan.md` section 1 that the question named, with
  its five bullets, is unchanged byte for byte.

## Last verified state

2026-12-26, `develop` at `104c693`: the record is merged, and the line of M0-17 in the checklist is marked `[~]`. Nothing
was installed for this gate. Nothing is pushed.

2026-12-27, branch `docs/owner-answer-1`: this branch adds the owner's answer to the record, and the line of M0-17 stays
`[~]`. Nothing was installed for this gate. Nothing is pushed.

## Open decisions

For the owner: questions 3 to 8 of the sheet and the 16 open rows, as the record lists them. The session told the owner
on 2026-12-26 that these wait for an answer. The owner's answer of that day settles none of them.

## Next action

Tell the owner how the one word is read: the session takes "Confirmed" as an answer to both halves of its question,
and the owner can say if only the first half was meant. Say it in the final reply of a turn, which the transcript keeps
as a message, and check there that it did. Then write the time of that message into step 3 and into the record.
After that there is nothing for the session until the owner answers on the open questions and rows. Then: write each
answer into the record with its date and the owner's words, and change the status of ADR-0013 when questions 3, 4 and 7
are answered. M0-41 and M1-45 no longer wait for a row: their cards say that the owner approved it.
