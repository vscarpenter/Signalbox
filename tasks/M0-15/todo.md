# M0-15 · Draft the collectors area spec

Card: `tasks/v1-plan/cards-M0.md`, task M0-15. The card is the working brief.

## Risk

Routine: documentation only. No code, schema, interface or dependency changes. The spec becomes binding at gate M0-18;
the subprocess and collector code that follows it is high-risk and waits for that gate.

## Branch and git status recorded before editing

- Branch `docs/spec-collectors`, a linked worktree, at `4634ae9` (the tip of `develop`).
- `git status --short --branch` on 2026-12-26 22:04 PST: `## docs/spec-collectors`, no changes.

## Goal

`tasks/collectors/spec.md` fixes how the daemon runs git and `gh` without starting anything a repository names, what it
reads and how often, and how check runs and metrics are derived, so that M1-14 to M1-26, M1-28 and M1-29 follow one
contract.

## Scope

- `tasks/collectors/spec.md`.
- `docs/adr/0014-git-execution-strategy-and-subprocess-control.md`, `Proposed`, with its result open for M1-15.
- This file.

## Out of scope

- Identity rules and the overlap definition (M0-12), check and audit field shapes (M0-10), the diff and metrics routes
  (M0-11), the merge gate (M2-01, M2-12).
- Any Go code; edits to `spec.md` and `lifecycle.md`; anything under `tasks/v1-plan/`.

## Plan

- [x] Read the brief, the card, the plan sections, `spec.md`, `lifecycle.md` and the notes of M0-05, M0-12 and M1-13
- [x] Probe the git facts, read the help texts of `gh`
- [x] Write the check script and see it fail
- [x] Write the spec
- [x] Write ADR-0014
- [x] Green run, defect run, the commands of the card, the record checks, the checks of M0-10 and M0-12
- [x] Commit
- [x] Independent review of `d8f1c54`; its twelve findings fixed (section Review)
- [x] Verification of `c64ad1b`; its five findings fixed (section Review, second round)
- [x] Final verification of `de3556e`: passed; its five NIT points closed (section Points of the final verification)

## Acceptance criteria

1. Every git and `gh` command that the plan's cards use is in the allow-list with its full flag set, or in the list of
   refused commands with the reason. Every allowed git command runs as written.
2. Every vector class of finding V3-04 names a spike test of M1-15.
3. The check mapping has exactly one row for each of the twenty inputs, each with its status. Absence never gives `pass`.
4. The metric table defines each of the five figures and its unknown case.
5. `FileStatus`, the lockfile list, the caps, the days of `repoDays` and the rule for a card's risk level, which
   `spec.md` leaves to this document, are set.
6. The wrapper contract, the path policy with its three exceptions, the strategy options with the fallback, the
   cadence, the reserve and the offline fallback have values an implementer can copy.
7. The nine findings and the decisions D-08, D-14 and D-15 each name the section that addresses them.
8. Every default and every unverified statement is listed in one place for the owner.
9. ADR-0014 follows `docs/adr/README.md`; its four checks print nothing. Its result section stays open for M1-15.

## Assumptions

- D-08 (A with the fallback D), D-14 (a) and D-15 (a), the defaults of the plan.
- `spec.md` and `lifecycle.md` win where the card differs from them (see Deviations).

## Red run

2026-12-26 22:14 PST, before the spec and the ADR existed. A check script in the session's scratch directory with 22
checks, written for the four checks of the card and the criteria above: exit 1, "1 of 22 checks pass". The one that
passed looks at task ids and had only this file to read. Among the failures: the allow-list has 0 rows; each command of
the plan's cards "not covered"; no row for each of the twenty check inputs; no row for each metric; no vector row.

## Green run

2026-12-26 22:28 PST, on the files of this branch.

| Check | Result |
|---|---|
| The script of the red run | 22 of 22 checks pass |
| Defect run: 22 defects, one at a time, in copies of the documents, and one copy without a defect | Each defect is caught by the check made for it; the clean copy passes |
| The commands of the card's Verify line | Two files listed; the loops print nothing; `2.45.0` is in both files; `gh pr checks` is on one line, as not used |
| The four checks of `docs/adr/README.md` | Print nothing |
| The scripts of M0-10 and M0-12 | 29 of 29 and 15 of 15 |
| `gofmt -l cmd internal tools`, `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, the build with `CGO_ENABLED=0` | Clean; no Go file changed |
| `make fmt-check`, `make vet`, `make test`, `make test-nocgo` | Exit 0 |

What the script does with the documents: it runs each allowed git command as written in a temporary repository, looks up
each `gh` flag and JSON field in the help text of gh 2.106.0 (no network, no credential), applies the category rule and
the escape rule to their examples, and tries the escape rule on every name of up to six pieces for a collision.

Two corrections during the work, both found by running something:

- The script failed at first on its own errors: option cells with two names, code blocks counted as long lines, and a
  fixture whose edit fell into the blind spot below. The first defect run was not valid, because the copies lacked the
  product spec and one check failed in all of them; it was repeated with a clean copy as control.
- The draft called the blind spot of the private index "a clock tick". Measured, it is up to one second.

## Facts found by running git 2.56.1

- `diff-files --name-only` in place is not safe: it started a clean filter in 198 of 200 rounds of "write, `git add`".
  With a copy of the index whose time is 0 it started nothing in 200 rounds.
- With that copy an edit of the same size within the same second is missed (6 of 12 after half a second, none after
  1.05 s, on tmpfs and btrfs). An edit that changes the size was never missed.
- Each vector of section 3.8 starts its program with the plain command named there.
- A linked worktree without its `.git` file is answered for by the outer repository, unless `GIT_CEILING_DIRECTORIES`
  is set.
- Found in the review: only an index time of exactly 0 turns the check for racily clean entries off; the times 1, 2 and
  1000000000 ran the filter for all of five files. `os.Chtimes` with a zero `time.Time` changes nothing.
- Found in the review: a shadow index with the tree of HEAD alone shows a staged rename of 500 lines as 500 deletions.
  With the staged new files loaded its statistics equal those of the same work committed.
- Found while fixing: `core.worktree` in the repository's configuration makes `rev-parse --show-toplevel` print another
  directory and `ls-files --others` list the files there.
- Found in the second round: `check-ignore` exits 128 with `--literal-pathspecs`, one of the fixed flags ("pathspec magic
  not supported by this command: 'literal'"), for an ignored path and for one that is not. Without the flag it exits 0
  and 1.

## Deviations

- This file was written after the reading and the first git probes, not before anything else. It was written before
  the check script, the spec and the ADR.
- `internal/proc` is on no branch, although the task text calls it built. The spec describes it as a contract for M1-14.
- Option D differs from the plan: `diff-files` reads a private index, so `GIT_INDEX_FILE` is needed under D too.
- `status` in the shadow, `update-ref`, `cat-file --batch` and `for-each-ref`, which cards name, are not on the list; the
  spec gives the reason for each (section 3.4).
- Five environment names and three process pools go beyond the card (sections 2.1 and 2.2, defaults CD-4 and CD-5).
- `check-ignore`, which the card of M2-56 runs through `gitrun`, is on neither list, so criterion 1 is not met for this
  one command. It is handed to M2-40 and M2-56 in section 13 of the spec: its flags belong to the installer spec, and
  it cannot take the fixed flags as they are.
- Size: the change has about 1,500 lines, all of them document text (spec 1,148, record 78, notes 271); the card estimated
  570 (spec 490, record 80). It is larger because the spec also holds what the card did not count: 31 git commands with
  their full flags, the measurements behind the private index, and the tables of defaults, unverified statements and
  hand-overs. The first draft already had 1,052 lines, so the review is not the cause.

## Findings and decisions

| Id | Sections of `tasks/collectors/spec.md` |
|---|---|
| V3-04 | 3.2, 3.3, 3.4, 3.6, 3.8; ADR-0014 |
| V3-05 | 3.5, 6.1 |
| V3-06 | 4.2 to 4.5, 4.7 |
| V3-08 | 5.1 to 5.3, 6.5, 6.8 |
| V2-07 | 3.9 |
| V2-24 | 2.1; ADR-0014 |
| V3-15 | 6.7, 7.1, 7.3 |
| V3-16 | 6.1, 7.2 |
| V3-18 | 8.2 |
| D-08, D-14, D-15 | 3.6; 7.1 to 7.3; 8.2 |

## Review

An independent reviewer read `d8f1c54` and reported twelve findings. Each was checked against the files, and those about
git, Go and `gh` were reproduced on this machine. All twelve were valid and are fixed in the spec; none was declined.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 | BLOCKING | Fixed: A9 loads the staged new files, A5 and A7 compare with HEAD, A10 is new, a status table for A (3.3, 3.7, 4.5, 4.6, 4.9) | Reproduced. The commands of the spec, run on a repository with 16 cases, now give the expected status, the counts of the same work committed, and a patch for each file that differs on disk; no program of the repository ran |
| R-2 | BLOCKING | Fixed: G2 before every G3 and part of a complete list (3.9, 4.2, 5.2, 5.4) | Reproduced: G3 listed the other repository and exited 0, while G2 printed its common directory. The root is compared too, because of `core.worktree` |
| R-3 | IMPORTANT | Fixed: the reason, `time.Unix(0, 0)`, the read-back, a control for V11, U-1 (3.6, 3.8, 12) | Reproduced: 0 runs at time 0, 5 of 5 at 1, 2 and 1000000000; a Go test of `os.Chtimes` |
| R-4 | IMPORTANT | Fixed: one lock per shadow directory, the file `loaded`, a copy per reader under D, what damage is (3.7) | Reproduced: exit 128 with a held `index.lock`; an index that was not loaded again still lists a file whose staging was undone; without A3 a touched file is listed |
| R-5 | IMPORTANT | Fixed: H4 asks for the order of the last update; the order is tested and the period follows from it (6.3, 6.6, 7.5, 8.2, CD-24, U-5) | `CREATED_AT, DESC` is in the query text of the binary; `--search` and `updatedAt` are in the help text |
| R-6 | IMPORTANT | Fixed: what `requireCiForMerge` decides, and a row for checks of which none is required (7.1, 7.3, CD-23) | M2-12, V3-15 and `spec.md` section 7.2 say the same |
| R-7 | IMPORTANT | Fixed: the exception in the header, and the approval that 4.11 needs | `spec.md` sections 7.5 and 9.3 |
| R-8 | IMPORTANT | Fixed: `gh` is looked up by every probe (2.1, 6.4) | The card of M1-22 |
| R-9 | IMPORTANT | Fixed: who is asked first, and when a check leaves the kept set (6.7) | Text only; the query was not run |
| R-10 | IMPORTANT | Fixed: one record per host, an unreadable budget, the reserve as a share (5.1, 6.8, U-9) | Text only; an Enterprise host could not be asked |
| R-11 | NIT | Fixed: `<path>`, a cut patch, no cap on a total (3.3, 3.5, 5.1) | - |
| R-12 | NIT | Fixed: the first entry is the main worktree; G2 prints five lines (3.5, 4.1, 4.2) | Reproduced both. `git help worktree`: "The main worktree is listed first" |

A second check script in the session's scratch directory has 16 checks, at least one per finding. For R-1 it runs the
commands of the spec and applies its status tables as they are written.

| Run | Result |
|---|---|
| Red, 2026-12-26 22:41 PST, before the spec was edited | Exit 1, 15 of 16 checks fail. The one that passed is the status table of D |
| Red again on `d8f1c54`, with one more case in the fixture: a staged rename whose old name is back on disk | 0 of 16; the table of D gave `untracked` for that name |
| Green, 2026-12-26 22:46 PST, on the corrected spec | 16 of 16 |
| 16 defects, one at a time, and one copy without a defect | Each caught by its check; the clean copy passes |

What stays open: a separate git directory that is itself named `.git`, registered from a linked worktree, passes for a
main worktree, to git as well. Its files then look deleted. Registered from its own working tree it is right.

### Second round

An independent verifier read `c64ad1b` and reported five findings. Each was checked against the files. All five were
valid and are fixed; none was declined.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| V-1 | IMPORTANT | Fixed: a false `personalLoginMergesDetected` names the covered period in its `reason` (7.5, 13) | `AuditValue.reason` in `spec.md` on `develop` at `1d4a1ab`: "It may also stand beside a known value". The copy of `spec.md` on this branch keeps the old wording until the merge |
| V-2 | IMPORTANT | Fixed: `check-ignore` is handed to M2-40 and M2-56 (3.4, 13; Deviations) | Reproduced with the extended check. Each `git` command in the cards of M0 to M3 was listed on this branch and on `develop`: no other one for product code is uncovered. The command was run with the fixed flags (Facts) |
| V-3 | NIT | Fixed: no space in the answer (6.4) | Reproduced: gh 2.106.0 without a network and with an empty configuration exits 0 and prints `{"hosts":{}}` |
| V-4 | NIT | Fixed: M1-01 decides which member carries the reason, and the row names `summary` (4.11, 13) | `BlastRadius` in `spec.md` section 7.5 has no member for a reason |
| V-5 | NIT | Fixed: the total and the reason (Deviations) | The line counts of the three files and of `d8f1c54` |

For V-2 the check of the plan's commands in the first script now reads the cards of M2-40 and M2-56 too, and accepts a
command that a row of section 13 hands to the task that uses it, if the row says that the command is on neither list. A
first form without that condition was too loose: with `for-each-ref` dropped from section 3.4 it still passed, because
the row of M1-15 mentions that name; the defect run showed it. A third script has one check per finding; it reads
`spec.md` from `develop` and runs `git` and `gh`.

| Run | Result |
|---|---|
| Red, 2026-12-26 23:34 PST, before the edits | First script 21 of 22: "not covered: check-ignore (M2-56)". Third script 0 of 5 |
| Green, 2026-12-26 23:40 PST, on the corrected files | 22 of 22, 16 of 16 and 5 of 5 |
| Defects, one at a time: 23 for the first script, now with the hand-over row dropped, and 16 for the second; one clean copy each | Each caught by its check; the clean copies pass |
| Green on the files of `develop` with the three files of this branch laid over them | 22 of 22, 16 of 16 and 5 of 5 |

## Follow-ups

- M2-40: the row for `check-ignore` in section 3.3 of the spec, with its exception from the fixed flags, and a command
  for the refusal of a settings file that git tracks (section 13 of the spec).
- M1-47: its card compares the field names of one `rate_limit` answer. It should also compare the order of the merged
  list, `updatedAt` beside `mergedAt`, and the cost of a call (U-5).
- M1-28: its card asks for a cap on total bytes. The spec sets none and says why (section 5.1).
- M1-25: its card names `remaining` and `reset`; the reserve as a share needs `limit` too.
- The tests that the review asked for are named in section 13 of the spec, for M1-16 to M1-19, M1-23, M1-28 and M1-29.

## Points of the final verification

An independent verifier read `de3556e` and passed it. Five points of severity NIT stayed, each a place where two builders
could choose differently. All five are closed in the spec; ADR-0014 did not change.

| Point | What was open | Change |
|---|---|---|
| 1 | "A card without a pull request has no check rows" was not marked as a default | The rule stays and is the new default CD-25; it is about rows of source `github` and `signalbox`, since a runner may report its own (7.3, 11). Rows for M1-24 and M1-46 (13) |
| 2 | Whether a failed H6 fails the GitHub pass | It does not, as for H2 (6.7); 5.3 names H2 and H6 as an exception |
| 3 | Who adds the parser of the raw records | M1-16 adds `ParseRaw`, because A9 needs it, and M1-28 reuses it (4.6, 13) |
| 4 | The limit under "What stays open" of the first review stood in these notes only | Step 5 of 4.1 and U-10, for M1-17 |
| 5 | G9 was said to give the identity that git would use | It gives `user.name` and `user.email`; a commit can carry other values (4.12) |

Run on git 2.56.1 in scratch repositories for points 4 and 5:

- With `author.name` and `author.email` set, a commit carried them while G9 printed the `user` values. With
  `GIT_AUTHOR_NAME` and `GIT_AUTHOR_EMAIL` set too, the commit carried those, and G9 printed the same as before.
- From a linked worktree of a repository whose separate git directory is `store/.git`, G3 lists `store` first, G2 there
  prints `store` and the common directory, and `diff-files` lists every file as deleted. With `store.git` instead, G2
  fails there with exit 128, as section 4.1 says.

Two cards now differ from the spec, and section 13 says so: M1-28 (it adds the parser) and M1-46 (its first three
scenarios of AC-M1-3 name no pull request).

| Check, 2026-12-27 00:22 PST, on the final files | Result |
|---|---|
| The three check scripts, unchanged | 22 of 22, 16 of 16 and 5 of 5 |
| The scripts of M0-10 and M0-12 | 29 of 29 and 15 of 15 |
| The same five on the files of `develop` with the three files of this branch laid over them | The same results |
| The four checks of `docs/adr/README.md`; the loops of section 1.5 | Print nothing |
| The links of the three files | No problem |

No script has a check for these five points, so the scripts show only that nothing else broke. The defect runs and the
`make` targets were not repeated: no script and no Go file changed.

## Last verified state

2026-12-27 00:22 PST, on the files with the five points closed: the checks of the table above. From the second round,
2026-12-26 23:40 PST, and not repeated: the two defect runs; `make fmt-check`, `make vet`, `make test`, `make test-nocgo`
and the build with and without cgo, exit 0. Nothing was run on git 2.45.0, on macOS, or against GitHub.

## Open decisions

- For gate M0-18: the 25 defaults in section 11 of the spec. The ones with the widest effect are CD-1 (option D with its
  blind spot), CD-4 (environment names), CD-12 (no risk level on a card, which changes a shape of `spec.md`), CD-14 (a
  missing base shown as `failing`), CD-23 (a repository without required checks blocks each merge review while
  `requireCiForMerge` is on) and CD-25, which is new (where `gh` never worked, a card without a pull request has no "CI"
  row; the other choice is a "CI" row on every card of such a repository).
- For M1-01: the changes to `spec.md` that section 13 of the spec lists. That file was not edited here.

## Next action

The merge into `develop` by the orchestrating session. ADR-0014 stays `Proposed` until gate M0-18, and its result section
stays open until M1-15.
