# M1-15 · Design of the experiment

A spike of routine risk. This file says what is asked and how it is judged, written before the code. The evidence is in
[`todo.md`](todo.md) and the result in
[ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md).

Basis: "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read at `3292098`. It approves the area specs under the owner's
standing approval of 2026-12-26, not in the owner's own words, as they are on `develop` at `0800fa5`. The area spec is
[`tasks/collectors/spec.md`](../collectors/spec.md), sections 2.2 and 3.1 to 3.9.

## Question

Which strategy gives the git collector its data while git starts no program that the repository names and takes no lock
in the user's repository? The candidates are A, a shadow git directory for each worktree, and D, names-only plumbing in
place with a private copy of the index.

## Experiment

1. One fixture for each vector of section 3.8 of the area spec. Its programs append their name to a marker file and do
   nothing else.
2. Each vector is shown live with a plain git command in the same fixture. One that cannot be shown live is reported as
   unproven, not as safe.
3. Each candidate runs its whole command set of section 3.3 through `proc.Run`, on the main worktree and on a linked
   one. Both hold commits, staged work, unstaged work and an untracked file, so that every command has something to read.
4. After the run the plain command of step 2 runs in the same repository and has to leave its marker. So the vector was
   live while the candidate ran.

## What is recorded for each vector and candidate

| Value | How |
|---|---|
| Programs that ran | The marker file |
| Lock files | Every directory of the repository and of its worktrees gets a fixed old time before the run. A file that is made or removed changes the time of its directory, so a lock that is gone again is seen too |
| Change of the real index | Content and time of every file, before and after |
| Time | Wall time of the whole set |
| Disk use | Size of the shadow directory, or of the copies of the index |

## Judgement

The choice rule of section 3.6 of the area spec: the richest strategy for which no program runs on any vector and no
lock file appears. If A fails and D passes, D. If both fail, a Needs decision note, and no strategy.

A filter in the operator's own global configuration has a row of its own and decides nothing.
