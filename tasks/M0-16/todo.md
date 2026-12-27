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
reading is the session's own. It does not reach a push, a pull request or a merge into `main`. The owner confirmed the
reading on 2026-12-26, after this was written (see "Open decisions" below).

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
| R-3 | important | Card M0-17 counted `@axe-core/playwright` and `actions/setup-node` as covered. Both entered the plan after the sentence. | Card M0-17 and `plan.md` section 4 corrected: 17 rows of the sheet are not covered (18 after the second check, below). The drafted record of M0-17 lists the two as open. |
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
| V-6 | minor, not on this branch | `TestLeftovers` of the git fixture fails when the caller's environment sets `GOTMPDIR`. | Not changed here. It was corrected on a branch of its own (`aa340e9`), merged into `develop` with `4c75ecf`. |

One change is the session's own, not asked by the review: card M0-17 now leaves ADR-0013 `Proposed` at its gate, because
the decision of that record includes parts that wait for the owner's own answer: questions 3, 4 and 7 of the sheet
and the row of `@axe-core/playwright`. The second check read it with the rest.

After the corrections the plan tool reports 0 errors again (180 cards, 21 card files, closure, outline), and the search for
private details and machine paths finds nothing in the eight files.

## Second check

An independent agent read the corrections at `4a4a4d9` on 2026-12-26 and passed them: nothing blocking, four
important points and fourteen smaller ones. It tested each statement of the new paragraph on the approval against
the session record and found each true. Its findings and what was done:

| Id | Severity | Finding | Done |
|---|---|---|---|
| N-1 | important | Card M1-45 still called `@axe-core/playwright` approved and said the approval covers both gates. | The card and its outline entry are corrected. |
| N-2 | important | "three values that D-03 does not name" was false: D-03 names the release-age window since it was revised. | Card M0-17, `plan.md` section 3 and the Review section above are corrected. The notes of gate M0-17 follow with the next upkeep. |
| N-3 | important | The pointer to the notes of M0-06 named the wrong section. | Corrected in "Resuming From Here". |
| N-4 | important | The outline named no C compiler when the sentence was written, so `gcc` fails the plan's own rule. | The strict fix: 18 rows are not covered, and `gcc` is one of them. Card M0-17 now sorts the tool rows. |
| N-5 | minor | The list that defines the reading had no exception. | Replaced by the text of the check. |
| N-6 | minor | D-10 changed after the sentence too. | Named. |
| N-7 | minor | The reply also named local commits, a branch for each task and a local `develop`. | Added, after the session read the reply again. |
| N-8 | minor | The record counted the verifier's sixth finding as corrected on this branch. | Reworded: the test was corrected on a branch of its own (`aa340e9`). |
| N-9 | minor | The reason given for GNU Make was inexact. "Striking one strikes the driver" holds by the tidy check, not for the compiler. | Section 4 of `plan.md` is reworded. |
| N-10 | minor | "default accepted" read as an act of the owner. | The heading of the checklist, three cards and one outline entry are reworded. |
| N-11 | minor | Card M0-08 said the approval covers the whole of gate M0-17. | Reworded. The card now says that ADR-0013 was built `Proposed`. |
| N-12 | minor | "the questions of the sheet" are questions 3 to 8. | Corrected. |
| N-13 | minor | Six tasks add rows, and the gate table called four of them "the tasks that add a dependency". | Reworded. |
| N-14 | minor | The Review section above cited the record of M0-17, which is a draft. | Corrected. |
| N-15 | minor | `tasks/M0-17/todo.md` still plans a status change of ADR-0013 on the gate's branch. | Not on this branch: with the next upkeep. "Resuming From Here" says so. |
| N-16 | minor | Card M0-24 did not name the 13 modules. | Added. |
| N-17 | minor | Nothing said on what the plan goes on while rows are open. | Section 4 of `plan.md` states it. See below. |
| N-18 | minor | One sentence of card M0-19 repeated `mod-check`. | Reworded. |

Two changes of this round are the session's own, and no reviewer asked for them in this form:

- Section 4 of `plan.md` now splits the 18 open rows. The plan goes on with sixteen that are in use already or come
  with a covered row: GNU Make, `gcc`, `ffmpeg` and the 13 modules. Two that are added on their own wait for the
  owner's own words: `@axe-core/playwright` (M1-45) and `actions/setup-node` (M0-41). The check left the choice
  between going on and stopping to the session and the owner. This is the more careful of the two for the rows that
  stand alone, and it costs nothing now: neither task can start before 2026-12-31.
- "Resuming From Here" was read from git again, because `develop` moved while the check ran.

A narrow third read then checked that round (`818a341`) and the split of the open rows. It passed with nothing
blocking and nine points, all corrected in the commit after `818a341`:

| Id | Severity | Finding | Done |
|---|---|---|---|
| P-1 | important | Card M0-41 still called the row of `actions/setup-node` approved. | Corrected. |
| P-2 | important | Card M1-45 stopped where section 4 says a task does the rest of its work, and the plan did not say what waits. | The card names the parts that need no package. Section 4 names what waits: gate M0-43, M1-45, and with it M2-36 and the gates M1-47 and M2-68. |
| P-3 | important | The stated basis for going on was circular: it cited section 1, which excludes these rows. | Section 4 now says that going on with the sixteen is the session's choice. |
| P-4 | important | Section 1 gave the D-03 default whole. | Two parts are excepted: the package `@axe-core/playwright` and the release-age window. |
| P-5 | important | The short list at the top of the checklist had no exception. | Corrected. |
| P-6 | important | Card M2-65 used `actions/setup-node` without the condition. | Corrected. |
| P-7 | important | Three rows of the state table said "being drafted" for branches that were already reviewed. | The table was read from git again. |
| P-8 | important | "Last verified state" and "Next action" of this file were stale. | Rewritten below. |
| P-9 | minor | Five wordings in the cards of M0-17, M0-40 and M1-45, in `plan.md` section 7 and in the gate record. | Corrected. |

## Deviations

- The branch has more commits than the three that the spec lists. `develop` moved twice, and the checklist names the
  state of `develop`, so it was merged into this branch before the plan was added (`69911f1`) and again after the
  review (`3b3e028`). The corrections after the review and after the second check are five more commits. No rebase.
- The plan was assembled outside the repository by a script from drafts. The drafts and the script are not tracked. A
  later change to the plan is made in the files under `tasks/v1-plan/`.
- `tasks/v1-plan/todo.md` has 285 lines. The format note that the drafts followed, which is not tracked, aims at 150
  to 270 lines for it. The gate record accounts for the difference, and each later gate adds its record.

## Plan upkeep 1

2026-12-26. Branch `docs/plan-upkeep-1`, cut from `develop` at `104c693` with a clean tree. Risk: routine. The change is
planning documents: the files of `tasks/v1-plan/`, and single sentences in six other documents that it made untrue or
found untrue. No code, no dependency, and no task's risk rating changes.

What changed in the plan:

- A new task, M1-50, builds the control "Pause live updates" that ADR-0025 requires. M1-45 depends on it and checks each
  route while updates are paused, M2-30 and M2-33 read their alerts past the pause, and M2-36 extends the check to the
  Inbox. The plan has 181 tasks now, 167 of them before M3.
- The cards of the built tasks M0-06, M0-07, M0-09, M0-12 and M1-13 say what was built, with the measured sizes.
- The follow-ups of M0-06, M0-07, M0-09, M0-10, M0-12 and M1-13 are on the cards they name, and those of M0-11 in part.
  The widest: M1-18 keeps a card across a detached HEAD and a moved branch, and answers "unknown" when a worktree list
  fails; M2-45 and M2-06 run that list on demand under the single flight of M1-20; the hook endpoint always answers 200
  with an outcome; M2-39 and M2-47 gate a write to a path that cannot be made repository-relative; M2-20 reads the cost
  of a card as a sum of increases; M2-62 ends every open stream after a purge.
- New dependencies: M1-38 on M1-27; M1-45, M2-30 and M2-33 on M1-50; M2-06 on M1-18 and M1-20; M2-45 on M1-20; M2-62 on
  M1-31. No cycle. The heaviest chain still has 35 tasks and now runs through M1-20 to M2-06 (`plan.md` section 8).
- Gate cards: M0-18 lists the open points of M0-09 to M0-12 for the owner, and M0-42 names the four things that the
  owner sets before the first session.
- `plan.md` section 5 has the seven Makefile targets that `tasks/foundation-ci/spec.md` added.
- `todo.md`: the lines of M0-11 and M0-13 are ticked, gate M0-42 has a Needs decision note, and the text under "Resuming
  From Here" is new. The file has 384 lines; the three gate texts account for most of the growth.

Not changed: the approval paragraph of `plan.md` section 1 with its list, the paragraph on the 18 rows in section 4, and
the card and outline entry of M0-17. Each was compared byte for byte with its state before.

How it was made and checked:

- An editor worked from a brief of 121 points on the untracked drafts: 96 applied, 22 already there, 3 not applied.
- An independent verification failed the result with 14 findings, two of them blocking. Eleven were fixed. Of the other
  three, one was declined with a reason, one named no fault, and one was about the generated parts of `todo.md`, which
  the session writes last.
- A second independent verification failed it again with seven findings, none blocking. Six were fixed; the seventh was
  the generated parts again.
- The orchestrating session then read the whole change word by word against the drafts before. It corrected the
  sentence on the heaviest chain and three sentences on rule CW-7 of `lifecycle.md`, added a test to M1-20 for a caller
  that waits for a pass, and wrote the generated parts of `todo.md`. These last edits have no reader but the session.
- After each round the plan tool ran with 0 errors: the outline, the 21 card files, the closure, the assembly of 181
  cards and the plan check. The eight files were compared with the assembly (no difference), and the links of the
  changed files were checked (no problem).

Also on this branch, outside `tasks/v1-plan/`:

- The notes of gate M0-17 and the Deciders line of ADR-0013 (`d677faa`).
- `tasks/foundation-ci/spec.md` (sections 5, 12 and 19), ADR-0025 and `tasks/M0-09/todo.md` no longer say that the pause
  control has no task, and the spec no longer says that the plan lacks the seven Makefile targets. One saved review
  check of M0-09 looked for the words "no task" in the row of V3-28; it no longer applies, because the task exists.
- One sentence under Deviations in `tasks/M0-07/todo.md`, and the line count of `lifecycle.md` in `tasks/M0-12/todo.md`
  (742, not 732).

Deviation from the note above: this upkeep was again made on the untracked drafts and assembled by the script, because
the checklist and the cards have to agree. The tracked files are the result, and they are what a reader should trust.

## Plan upkeep 2

2026-12-27. Branch `docs/plan-upkeep-2`, cut from `develop` at `8966f4a` with a clean tree. Risk: routine. The change is
planning documents: the files of `tasks/v1-plan/`, and the notes of gates M0-16 and M0-17. No code and no third-party
dependency changes, and no task's risk rating, kind, size class or branch.

What changed in the plan:

- 107 of the 181 cards changed: 22 in M0, 40 in M1 and 45 in M2. The outline gained 98 test names and lost none. No
  task was added or removed.
- The cards of the built tasks M0-11, M0-13, M0-14 and M0-15 say what was built, with the measured sizes.
- The follow-ups of those four tasks, the late notes of their reviews and the follow-ups of the two reads across the
  area specs (`tasks/cross-review-1/todo.md`, `tasks/cross-review-2/todo.md`) are on the cards they name, except nine
  items. Eight are for tasks that are built (M0-08, M0-13, M0-14, M0-15 and M1-13), and one is a note for M0-19 on
  secret scanning. Those nine went into the untracked notes for implementers and not onto the card of the task. The
  sources of the eight are tracked: the record of the second read for M0-08, and the hand-over tables of the specs.
- Of the 46 open points of the second read, 42 stand on their cards as questions, with the task that answers each.
  Points 16, 19 and 22 were answered on `develop` before this upkeep: the cards of M1-06, M1-08 and M1-20 carry the
  answers to the first two, and the third needs no card. Point 45 names no task and is on the card of gate M0-18 for
  the owner, beside points 4 and 12.
- The card of gate M0-18 lists the points for the owner from M0-09 to M0-15, from the two reads and from the
  dependency sheet. Each number on it was counted on `develop`. Its first Verify command got the flag `-w`, so that an
  id such as `CD-12` in the record does not count as a decision of the plan.
- The 21 test names that the security baseline marks "(new)", which there means not on a card yet, are on their
  cards now. The spec keeps the marks, which are of the day it was written.
- Decision D-08 names its fall-back as the collectors spec has it: names-only plumbing on a private copy of the index,
  which misses an edit that keeps the size of a file within the second in which git recorded it.
- New dependencies, the only ones: M2-29, M2-32 and M2-34 on M1-50. The first two read through its live read path, and
  M1-50 records the answer to open point 41, which M2-34 builds. No cycle. The heaviest chains of `plan.md` section 8
  were computed again from the outline and are the same four, the longest with 35 tasks.
- Among the widest changes to a task: M0-25 writes a backup under a `.partial` name first, the refusal of M0-24 names
  the newest finished backup, and `signalbox backup` (M2-62) takes the same steps; M1-06 gives `audit_log` three
  triggers; M1-15 builds the two git fixtures that were missing, a submodule and a racily clean index; M1-17 says what
  a repeated `repo add` stores; M1-48 writes six more columns and sets a seventh to null; M2-40 adds the row of
  `check-ignore` to the collectors spec, and gate M2-41 has the owner approve it; gate M1-47 takes five more unverified
  statements of the collectors spec.
- `plan.md` section 4 has the program `sqlite3` in its table of tools and a paragraph on the 52nd row of the
  dependency sheet, which is open. Section 1 counts 17 open rows and says when the owner was told how the one word of
  2026-12-26 is read.
- `todo.md`: the lines of M0-14 and M0-15 are ticked (17 of 181), the record of gate M0-17 has a 52nd line and the
  count of 17 open rows, and the text under "Resuming From Here" is new.

Not changed: the card and the outline entry of M0-17, and the paragraph of `plan.md` section 4 on the 18 rows; the
paragraph on the 52nd row stands after it. In `plan.md` section 1 the only changes are the two that the bullet on
`plan.md` names; the session made them itself, and they were read independently (below).

How it was made and checked:

- A script built six work lists: 473 items for 108 tasks, from 385 source lines. Of these lines 317 are in tracked
  files: the follow-ups of the two reads, the hand-over tables of the specs and the open points of the second read.
  The other 68 are late notes, which the session keeps outside the repository. Nine more lines went to the session.
- Six editors, one for each share of the cards, worked on copies of the untracked drafts: 494 entries, of which 419
  applied, 70 already there and 5 not applied, each with a reason. A three-way merge joined the copies without a
  conflict.
- Five independent verifiers checked the joined drafts share by share. Each failed its share: 48 findings, 2 of them
  blocking, 23 important and 23 on wording. They confirmed 468 of the 473 items. The two blocking findings were one
  fault: M2-29 and M2-32 used what M1-50 builds without depending on it.
- The session added the three dependencies by script and ruled on eight points for the fix. One fixer closed all 48
  findings. A second independent verifier found all 48 closed and nothing blocking or important. It raised four points
  of wording, which the session closed by script with the verifier's own text.
- The session's own edits are the three dependencies, one sentence on the card of M0-15, the four points of wording,
  the edits to `plan.md` sections 1 and 4 and to the record of gate M0-17, and the status and resume text of the
  checklist. An independent reader, which did not write them, read them before the merge (`tasks/M0-17/todo.md`, step
  4). It found nothing that blocks, eleven important points and seven on wording, in the checklist and in the notes of
  gates M0-16 and M0-17. Of the eleven, six were sentences that the edits had made stale, two were wrong counts, and
  three were wrong statements in the new text: on the worktree `trial`, on where nine follow-ups stand, and on the
  sources of the work lists. The session put in the reader's own text for all 18 by script, and the reader read the
  result again. It then raised four more points, three of them important and one of those a fault in its own text;
  the session put in its text for these too.
- After each round the plan tool ran with 0 errors: the outline, the 21 card files, the closure, the assembly of 181
  cards and the plan check. The eight files were compared with the assembly (no difference), and the links of the
  changed files were checked (no problem).

Not done, and carried: the size estimates of the cards whose scope grew were not judged again.
`docs/manual/claude-code-spikes.md` has no step that tries added context of more than 10,000 characters; the card of
M0-42 asks the person to try it beside the checklist.

Deviation, as in the first upkeep: the change was made on the untracked drafts and assembled by the script, because
the checklist and the cards have to agree. The tracked files are the result, and they are what a reader should trust.

## Open decisions

- Needs decision, for a person with a Claude Code login: the linked-worktree check, written out in "Gate M0-16 record".
  Until it is done the checklist line stays `[~]`.
- Settled on 2026-12-26: the session reads the standing approval as the explicit request for this task, and the owner
  confirmed the reading in `plan.md` section 1 with one word, "Confirmed". The question also named the two rows below.
  That the word answers both halves of it is the session's reading (record of gate M0-17).
- Settled by plan upkeep 1: the two gaps that the plan named under "Resuming From Here". Task M1-50 builds the control
  "Pause live updates", and the follow-ups of the finished tasks are on the cards. Those of M0-11 (in part), M0-13,
  M0-14 and M0-15 waited for the second upkeep (below).
- Settled on 2026-12-26: the owner approved two rows of the dependency sheet, `@axe-core/playwright` and
  `actions/setup-node`, which were not to be added before that answer. The other 16 open rows still wait for the owner
  (record of gate M0-17).
- Settled by plan upkeep 2: the follow-ups of M0-11, M0-13, M0-14 and M0-15, which waited for it, are on the cards
  they name, and so are those of the two reads across the area specs, except the nine items that the section "Plan
  upkeep 2" names.
- Open since 2026-12-27: the row `sqlite3` of the dependency sheet, a seventeenth open row, and the question on two
  Purpose cells of that sheet (record of gate M0-17; `tasks/M0-17/todo.md`, step 4).

## Last verified state

2026-12-26, 21:56. Branch `chore/track-agent-setup`: the plan as corrected after the review, the second check and
the narrow third read, and this file. The ten checks above ran on `af34a63`. An independent second check passed at
`4a4a4d9`, and a narrow third read passed at `818a341`. After each round of corrections the session ran again: the
plan tool (0 errors), the comparison of the eight files with the assembly (no difference), and the search for links,
private details and machine paths (nothing found). The last round has no reader but the session: it applies the
texts that the third read gave. Nothing is pushed.

2026-12-26, 22:57. Branch `docs/plan-upkeep-1`: plan upkeep 1, as the section above describes it, checked as that
section says. `develop` is at `dab204b` and holds this gate's branch, the record of gate M0-17 and fifteen tasks.
Nothing is pushed.

2026-12-27, 07:42 for the state of git; the independent read and its corrections came after that. Branch
`docs/plan-upkeep-2`: plan upkeep 2, as the section above describes it, checked as that section says. `develop` is at
`8966f4a` and holds this gate's branch, the record of gate M0-17, the owner's answer of 2026-12-26, seventeen tasks
and the two reads across the area specs. Nothing is pushed.

## Next action

Done: the merge into `develop` (`7e36225`), the plan sent to the owner with section 1 of `plan.md` pointed out, the
record of gate M0-17 (`104c693`), the merge of `docs/plan-upkeep-1` into `develop` (`1d4a1ab`), the merges of M0-15
(`4e02977`) and M0-14 (`bfc4eef`), and two reads across the area specs (`6af6c6e` and `8966f4a`). Next: the merge of
`docs/plan-upkeep-2` into `develop`, then the record of gate M0-18.
