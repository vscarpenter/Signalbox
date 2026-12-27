# M1-15 · Prove the git execution strategy against planted vectors

Risk: routine. Test code and the section "Result" of one decision record. No product package changes. git runs only in
temporary repositories, and the planted programs only append their name to a file beside them. The way it could hurt is a
planted program or setting that reaches a real repository or the configuration of this machine, so everything is planted
through `gitfix`, below `t.TempDir()`.

Branch: `test/git-strategy-spike`, created from `develop` at `3292098`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## test/git-strategy-spike` and nothing else.

## Gate and specs

- Gate: "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read at `3292098`. It approves the area specs under the owner's
  standing approval of 2026-12-26, not in the owner's own words. It names the commit of the specs: `develop` at
  `0800fa5`. `git diff 0800fa5 HEAD -- tasks/collectors` prints nothing, so this task read the approved text.
- Area spec: [`tasks/collectors/spec.md`](../collectors/spec.md), sections 2.2 and 3.1 to 3.9. Decision record:
  [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md), status Proposed.
- Design of the experiment: [`spec.md`](spec.md). Card: M1-15 in `tasks/v1-plan/cards-M1.md`.

## Goal

ADR-0014 names the git execution strategy on evidence: the richest candidate under which git runs no program that the
repository configured and creates no lock file in the user's repository. The fixtures stay as a regression suite.

## Scope

- `internal/testutil/gitvectors`: one fixture for each vector V1 to V15 of the area spec, and the watch for lock files.
- The two candidate runners and the assertions, as integration tests of that package.
- The section "Result" of ADR-0014: table, measurements, strategy, what it costs.

## Out of scope

The product runner, its typed methods and the path policy (M1-16). Edits to the area spec, `internal/proc` or any product
code. Options B and C of D-08. macOS.

## Plan

- [x] Read the card, the area spec, ADR-0014, the notes of M1-13, M1-14 and M1-51, and the code
- [x] Record the branch and `git status`; write this file and `spec.md`
- [x] Fixtures: stub, controls, red run, vectors, green run
- [x] Runners: stub, assertions, red run, the two command sets, green run
- [x] Measure: the table, 200 rounds of the racy vector, a repository of some thousand files
- [x] Break the rules of the code on purpose, in a copy
- [x] ADR-0014, project checks, notes
- [x] The findings of the review: each reproduced, then fixed or deferred; ADR-0014, checks and notes again

## Acceptance criteria

1. Under the chosen strategy no marker, no new lock file and an unchanged real index on every vector (T2 to T4).
2. Each vector is shown live by a plain command, or ADR-0014 calls it unproven (T1, C2).
3. ADR-0014 has the result table with one row for each vector and candidate, the version of git, the measurements, the
   chosen strategy, every program that never runs, and what the strategy does not see (C1).
4. No file is created outside the temporary directories of the tests.
5. If neither candidate passes, a Needs decision note stands here and M1-16 has not started.

## Assumptions

None is confirmed by the owner.

## Needs decision

For the owner. There is no answer yet, and M1-16 does not start before there is one.

On git 2.45.0, the oldest version that the project accepts, **neither A nor D passes with the commands as section 3.3 of
the area spec has them**. When the content of a file is missing and the repository names a promisor remote, git 2.45.0
fetches it for G12 to G15 and G17 although `--no-lazy-fetch` is given: it starts a program that the repository names and
rewrites its `.git/config`. git 2.56.1 does neither. ADR-0014 has the reason, with file and line.

The session recommends option 1 with option 3 on top.

**1. The oldest accepted git becomes 2.45.1, and A stays as section 3.3 has it.**

- Basis: read in git's public source and not run. `fetch_objects()` in `promisor-remote.c` of 2.45.1 refuses when
  `GIT_NO_LAZY_FETCH` is set, and `git.c` of 2.45.1 sets it for `--no-lazy-fetch`. 2.45.0 has no such check. The release
  notes of 2.45.1 do not name the change. They name five security issues, CVE-2024-32002, -32004, -32020, -32021 and
  -32465, which are a reason of their own to ask for it.
- Cost: a person with git 2.45.0 sees a health reason and no git data. Section 3.1 of the area spec and point 2 of
  ADR-0014 change by one number. The protection is then one check inside git.
- Proof: this suite with git 2.45.1 on the `PATH`. `TestVersions` logs what that version does. Its value
  `ignoresNoLazyFetch` has to be false, and then `TestLazyFetch` passes only if A starts nothing. **Open until it has
  run.** The same line says whether 2.45.1 still writes objects for a sparse index (finding R-5), which is not known.

**2. A+, with the root of the worktree as working directory.** A+ is A with G12 to G15 and G21 in the shadow directory
and with G17 without `-M -l1000`. It is a proposal of this task and no candidate of the area spec.

- It is **not enough on 2.45.0 by itself**. With a sparse index G16 and G17 have to build the trees of the index in
  place, and that fetches as well (`TestLazyFetch`, vector F9; found while the findings of the review were fixed). With
  option 3 it passes.
- What it does not see for commits, though A does: `info/attributes`; the settings `diff.<driver>.*` and the others that
  a diff reads, such as `diff.suppressBlankEmpty`; and replace refs, which G11 in place still sees. It fails where the
  object store borrows from others over six levels, which git in place reads. While the shadow index is empty it also
  fails for a file whose new content is only in the worktree. For uncommitted work A has the first four limits too.
- It changes four sections of `tasks/collectors/spec.md`. 3.3: where G12 to G15 and G21 run, and the command of G17.
  3.6: the list of settings that are not seen. 3.7: "or `R` with its new name" goes, since G17 then prints `A` for that
  name, and the shadow directory has to exist and be loaded before the first diff of commits. 4.6: the rule "a `D` of G17
  that is the old name of an `R` of A5 is no file of its own". Without it a staged rename shows its old name as deleted
  beside the renamed file.
- Proof: `TestLazyFetch`, `TestStrategies`, `TestWhatIsRead` and `TestLocalDiffSettings`, on both versions.

**3. The guard: `PATH` and `GIT_EXEC_PATH` both `/dev/null`,** on every call that needs no filter of the operator, which
is every row but A3 to A7 and A10. Alone, or on top of 1 or 2.

- A lazy fetch is a child `git fetch` that git looks up by its name. With the guard git finds none. Alone it closes V12
  on 2.45.0 under A, A+ and D, also with a sparse index.
- Cost: section 2.2 of the area spec and `internal/proc` change, which M1-16 would do. On 2.45.0 G16 and G17 fail, and
  with them the pass of that worktree, where the index is sparse and names missing content. A hook in the operator's own
  configuration that A2 or A9 starts finds no program by its name. The guard does not stop a filter that is named by its
  path; against that only the strategy helps.
- Proof: `TestGuard` starts nothing for V12 and F1 to F9 on both versions, without the help of `--no-lazy-fetch`.
  `TestGuardOutput` finds the same output, errors and exit code for every command that gets it. `TestWeakGuards` shows
  why it takes both variables and why `PATH` may not be empty. `TestFilterByName` shows why A3 goes without.

**Withdrawn: `GIT_ALLOW_PROTOCOL=none`.** An earlier version of this note offered it. The value is a list of what is
allowed, so it allows a transport named `none`: with `remote.origin.url` set to `none::x` and `alias.remote-none` to a
program, git starts that program on both versions when `--no-lazy-fetch` does not hold. The empty value has the same hole
with `::x` and `alias.remote-`. The fetch itself starts in every case, so `.git/config` is rewritten.
`-c protocol.allow=never` is no better: `protocol.ssh.allow` in the repository gets round it.

## Red run

Command: `go test -count=1 -tags=integration ./internal/testutil/gitvectors/`, on git 2.56.1 unless another is named.

- Fixtures, against a stub: exit 1. `TestControls`, `TestWatch`, `TestHeldIndexLock` and `TestGitProgram` fail. Key line:
  `status ran [], want the planted fsmonitor V1`.
- Runners, against stubs: exit 1. `TestStrategies`, `TestWhatIsRead`, `TestPlantedBareRepository` and
  `TestOperatorPrograms` fail. Key lines: `command G19 did not run`, `command A1 did not run`.
- First run on git 2.45.0: exit 1. V12 fails under A and under D. Key line:
  `the collector started ["G12: V12" "G14: V12"], want nothing`. V12 then lacked one blob; it now lacks both old sides of
  a rename too, and G13, G15 and G17 start the program as well.

After the review, on both versions, each before the change that made it pass:

- A file with `-diff`: exit 1, `TestWhatIsRead` twice and `TestLocalDiffSettings` fail for A+. Key line:
  `counts of commits = [... {generated.txt  1 0 false} ...]`, wanted as binary. The first pass shows it, since git also
  reads `.gitattributes` from a loaded index.
- The guard, still empty: exit 1, 18 subtests of `TestGuard` fail on each version, for A and D in all nine repositories
  of that moment, and A with the guard fails V12 on 2.45.0. Key line:
  `the collector started ["G12: F1" "G13: F1" "G14: F1" "G15: F1" "G17: F1" "G21: F1"], want nothing`.
- The sparse index and the versions, with a probe that found nothing: exit 1. On 2.45.0 `TestVersions`, five subtests of
  `TestLazyFetch`, four of `TestSparseIndex` and three of `TestGuard` fail, on 2.56.1 `TestVersions`. Key line:
  `the collector started ["G16: F9" "G17: F9"]`, for A+. These are 13 on 2.45.0; the message of `ed03ee5` says 16, which
  is wrong.

## Green run

- Same command, fixtures: exit 0. Every control leaves its marker.
- Same command, runners: exit 0.
- After the fixes of the review, with `-race`: exit 0 on git 2.56.1 and exit 0 on git 2.45.0. Three more runs in a row
  without `-race` on each version: exit 0.

**A green suite on git 2.45.0 does not mean that A, A+ or D passed there.** `TestLazyFetch` expects of each version what
that version does. `versions_integration_test.go` is the one place that says what differs: a plain command finds out
whether this git ignores `--no-lazy-fetch`, whether it builds the trees of a sparse index, and whether it knows hooks in
the configuration. `TestVersions` compares that with the table of the versions the suite has run on, and only logs it for
any other version. To use the suite on another version, put that git first on the `PATH`.

One flaky failure was found and its cause removed: `text file busy`, 2 of 180 subtests, when a parallel test started a
program while a planted script was still open for writing. The scripts are now written under `syscall.ForkLock`. After
that 180 of 180 passed.

## Result

The measurements in short and what was not shown are in section "Result (M1-15)" of ADR-0014.

| Strategy | git 2.56.1 | git 2.45.0 |
|---|---|---|
| A, as the area spec has it | passes | fails V12 |
| D, as the area spec has it | passes | fails V12 |
| A+ | passes | passes V12, fails it with a sparse index |
| A with the guard; also A+ and D with it, for V12 and F1 to F9 | passes | passes |

- On 2.45.0 every strategy writes objects into a repository with a sparse index and a staged change.
- U-1 of the area spec: on Linux an index time of 0 turns the check off on 2.45.0 as on 2.56.1. That
  spec relies on `--no-lazy-fetch` for V12 (sections 3.2 and 3.8); on 2.45.0 the flag does not keep a diff from fetching.
- X3, a hook set in the configuration, is live on 2.56.1 and not on 2.45.0. Every other vector is live on both.
- Acceptance: 1 holds for A with the guard, apart from the objects of the line above. 2 holds, with X3 on 2.45.0 as the
  exception, which ADR-0014 names. 3 and 4 hold; the measurements of 3 stand here. 5: the note "Needs decision" stands
  above, and this task started nothing of M1-16.

### Times and disk use

Two passes over a main and a linked worktree, with every command of the strategy. The times are milliseconds of the
first and of the second pass. Both versions ran side by side on a machine with a load average between 20 and 30, so
compare the rows with each other and take no number as a cost. The git of these runs is a `/bin/sh` script of the
fixture that sets variables and then becomes git. It adds about 1.5 ms to a call: `rev-parse` took 1.6 to 1.8 ms alone
and 3.1 to 3.3 ms through the script, 100 calls each, measured at another time. KiB is the shadow directories, or the
copies of the index, of both worktrees after both passes.

"A guarded" is A with the guard. "started by" names the commands that started the planted program; the fetch also rewrote
`.git/config`.

| Vector | Strategy | 2.56.1 | ms | 2.45.0 | ms | KiB |
|---|---|---|---|---|---|---|
| V1 | A | none | 524, 403 | none | 460, 380 | 2.3 |
| V1 | A+ | none | 615, 535 | none | 723, 519 | 2.3 |
| V1 | D | none | 399, 374 | none | 261, 299 | 1.6 |
| V1 | A guarded | none | 426, 366 | none | 363, 390 | 2.3 |
| V2 | A | none | 532, 550 | none | 568, 499 | 2.3 |
| V2 | A+ | none | 526, 576 | none | 438, 366 | 2.3 |
| V2 | D | none | 461, 492 | none | 290, 337 | 1.6 |
| V2 | A guarded | none | 687, 562 | none | 613, 511 | 2.3 |
| V3 | A | none | 652, 406 | none | 562, 493 | 2.6 |
| V3 | A+ | none | 634, 512 | none | 431, 381 | 2.6 |
| V3 | D | none | 387, 339 | none | 310, 368 | 1.9 |
| V3 | A guarded | none | 660, 582 | none | 612, 586 | 2.6 |
| V4 | A | none | 490, 355 | none | 535, 501 | 2.3 |
| V4 | A+ | none | 599, 500 | none | 364, 349 | 2.3 |
| V4 | D | none | 325, 286 | none | 311, 276 | 1.6 |
| V4 | A guarded | none | 683, 535 | none | 564, 562 | 2.3 |
| V5 | A | none | 442, 477 | none | 584, 484 | 2.3 |
| V5 | A+ | none | 585, 561 | none | 402, 371 | 2.3 |
| V5 | D | none | 300, 320 | none | 295, 289 | 1.6 |
| V5 | A guarded | none | 657, 569 | none | 654, 572 | 2.3 |
| V6 | A | none | 440, 362 | none | 694, 505 | 2.3 |
| V6 | A+ | none | 718, 490 | none | 598, 488 | 2.3 |
| V6 | D | none | 282, 298 | none | 281, 258 | 1.6 |
| V6 | A guarded | none | 617, 633 | none | 676, 599 | 2.3 |
| V7 | A | none | 401, 380 | none | 590, 550 | 2.3 |
| V7 | A+ | none | 579, 538 | none | 382, 434 | 2.3 |
| V7 | D | none | 294, 293 | none | 300, 319 | 1.6 |
| V7 | A guarded | none | 626, 569 | none | 527, 508 | 2.3 |
| V8 | A | none | 450, 362 | none | 587, 562 | 2.3 |
| V8 | A+ | none | 605, 577 | none | 440, 376 | 2.3 |
| V8 | D | none | 303, 293 | none | 270, 272 | 1.6 |
| V8 | A guarded | none | 634, 403 | none | 641, 491 | 2.3 |
| V9 | A | none | 440, 382 | none | 627, 564 | 2.3 |
| V9 | A+ | none | 672, 630 | none | 586, 507 | 2.3 |
| V9 | D | none | 291, 270 | none | 259, 257 | 1.6 |
| V9 | A guarded | none | 699, 545 | none | 503, 529 | 2.3 |
| V10 | A | none | 442, 342 | none | 644, 576 | 2.3 |
| V10 | A+ | none | 629, 620 | none | 459, 371 | 2.3 |
| V10 | D | none | 298, 269 | none | 293, 300 | 1.6 |
| V10 | A guarded | none | 433, 440 | none | 415, 368 | 2.3 |
| V11 | A | none | 567, 532 | none | 635, 558 | 2.3 |
| V11 | A+ | none | 708, 683 | none | 490, 446 | 2.3 |
| V11 | D | none | 241, 305 | none | 293, 285 | 1.6 |
| V11 | A guarded | none | 460, 374 | none | 462, 406 | 2.3 |
| V12 | A | none | 514, 398 | **started by G12, G13, G14, G15, G17** | 1010, 651 | 2.0 |
| V12 | A+ | none | 463, 518 | none | 656, 597 | 2.3 |
| V12 | D | none | 411, 355 | **started by G12, G13, G14, G15, G17** | 726, 620 | 1.6 |
| V12 | A guarded | none | 664, 397 | none | 487, 393 | 2.0 |
| V12, sparse index | A | none | 409, 394 | **started by G12, G13, G14, G15, G16, G17** | 1153, 1085 | 2.5 |
| V12, sparse index | A+ | none | 559, 510 | **started by G16, G17** | 846, 578 | 2.8 |
| V12, sparse index | D | none | 386, 351 | **started by G12, G13, G14, G15, G16, G17** | 871, 669 | 2.1 |
| V12, sparse index | A guarded | none | 677, 623 | none | 565, 527 | 2.5 |
| V13 | A | none | 510, 417 | none | 687, 594 | 2.3 |
| V13 | A+ | none | 632, 603 | none | 600, 503 | 2.3 |
| V13 | D | none | 264, 301 | none | 260, 300 | 1.6 |
| V13 | A guarded | none | 459, 426 | none | 396, 409 | 2.3 |
| V14 | A | none | 468, 471 | none | 669, 671 | 2.3 |
| V14 | A+ | none | 708, 533 | none | 563, 503 | 2.3 |
| V14 | D | none | 288, 344 | none | 318, 263 | 1.6 |
| V14 | A guarded | none | 430, 401 | none | 402, 383 | 2.3 |
| V15 | A | none | 555, 572 | none | 554, 553 | 2.3 |
| V15 | A+ | none | 680, 576 | none | 595, 525 | 2.3 |
| V15 | D | none | 304, 292 | none | 289, 311 | 1.6 |
| V15 | A guarded | none | 412, 364 | none | 420, 395 | 2.3 |
| X1 | A | none | 600, 469 | none | 667, 621 | 2.3 |
| X1 | A+ | none | 721, 638 | none | 547, 476 | 2.3 |
| X1 | D | none | 294, 306 | none | 272, 290 | 1.6 |
| X1 | A guarded | none | 487, 398 | none | 411, 372 | 2.3 |
| X2 | A | none | 591, 483 | none | 652, 528 | 2.3 |
| X2 | A+ | none | 645, 635 | none | 561, 499 | 2.3 |
| X2 | D | none | 315, 283 | none | 269, 277 | 1.6 |
| X2 | A guarded | none | 460, 395 | none | 326, 393 | 2.3 |
| X3 | A | none | 567, 539 | none | 565, 563 | 2.3 |
| X3 | A+ | none | 640, 545 | none | 583, 545 | 2.3 |
| X3 | D | none | 329, 309 | none | 292, 290 | 1.6 |
| X3 | A guarded | none | 435, 330 | none | 446, 381 | 2.3 |
| X4 | A | none | 578, 552 | none | 668, 470 | 2.6 |
| X4 | A+ | none | 613, 554 | none | 621, 573 | 2.6 |
| X4 | D | none | 278, 313 | none | 289, 304 | 1.9 |
| X4 | A guarded | none | 453, 437 | none | 405, 357 | 2.6 |
| none | A | none | 597, 559 | none | 586, 503 | 2.3 |
| none | A+ | none | 617, 566 | none | 539, 560 | 2.3 |
| none | D | none | 226, 333 | none | 307, 306 | 1.6 |
| none | A guarded | none | 434, 394 | none | 378, 371 | 2.3 |
| sparse index | A | none | 562, 397 | objects written | 551, 499 | 2.8 |
| sparse index | A+ | none | 415, 509 | objects written | 523, 631 | 2.8 |
| sparse index | D | none | 440, 602 | objects written | 453, 479 | 2.1 |
| sparse index | A guarded | none | 657, 553 | objects written | 522, 403 | 2.8 |
| operator filter | A | the operator's, by A3, A6, A7 | 925, 678 | the operator's, by A3, A6, A7 | 1079, 699 | 2.3 |
| operator filter | A+ | the operator's, by A3, A6, A7 | 1169, 702 | the operator's, by A3, A6, A7 | 804, 669 | 2.3 |
| operator filter | D | none | 448, 463 | none | 352, 304 | 1.6 |
| operator filter | A guarded | the operator's, by A3, A6, A7 | 855, 676 | the operator's, by A3, A6, A7 | 906, 741 | 2.3 |
| operator hook | A | the operator's, by A2, A3, A9 | 472, 563 | none | 701, 594 | 2.3 |
| operator hook | A+ | the operator's, by A2, A3, A9 | 525, 458 | none | 499, 377 | 2.3 |
| operator hook | D | none | 410, 328 | none | 337, 307 | 1.6 |
| operator hook | A guarded | the operator's, by A2, A3, A9 | 898, 575 | none | 567, 587 | 2.3 |

A worktree with 5000 more files, mean of 20 runs in milliseconds:

| Step | 2.56.1 | 2.45.0 |
|---|---|---|
| A and A+: names, shadow directory is new | 375 | 364 |
| A and A+: names, HEAD has moved | 346 | 331 |
| A and A+: names, nothing has moved | 40 | 38 |
| A and A+: numbers and patches of uncommitted work | 103 | 104 |
| D: names | 41 | 41 |
| The other commands of a worktree: A / A+ / D / A with the guard | 156 / 169 / 154 / 160 | 155 / 163 / 148 / 155 |

The shadow directory of that worktree has 433.6 KiB, the copy of its index 433.3 KiB.

## Rules broken on purpose

In a copy, one rule at a time: 42 changes on git 2.56.1 and 18 of them on git 2.45.0, each beside an unchanged control.

- The tests noticed every broken rule of the fixtures and the runners. Two of them are noticed on 2.45.0 only or needed a
  new test: "a vector is always live" shows on 2.45.0 only, and "A+ reads content in place" showed on 2.45.0 only until
  `TestContentCommands` was added.
- Not noticed on either version: a call without `--no-pager`, `--no-optional-locks`, `--literal-pathspecs`,
  `core.hooksPath=/dev/null`, `--no-ext-diff` or `--no-textconv`. ADR-0014 says so. They stay in the runners, because
  the area spec fixes them.

After the review, 50 changes on each version, again one at a time in a copy and beside an unchanged control: the guard,
the new fixtures and tests, and the flags of finding R-6 on every command that has them. The tests noticed 44 on 2.56.1
and 47 on 2.45.0.

- Not noticed on either version: `-l1000` left out of G15 and of A10, which compare one file with one.
- Not noticed on 2.56.1 only: a sparse fixture without a staged change below a directory, F9 without missing content, and
  two probes that then answer what is true for this version anyway. All four matter on 2.45.0 and are noticed there.
- Not noticed on 2.45.0 only: a test of the guard that keeps `--no-lazy-fetch`, which this version ignores.
- Two came out of this and are fixed in `53c6dd5`: no test read A6 against HEAD, and one line of a fixture did nothing.
  What that commit changed was broken again afterwards.

## Review

An independent reviewer examined the branch at `1cbd8b1`. Every finding was reproduced before it was fixed.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 | BLOCKING | Fixed | The option `GIT_ALLOW_PROTOCOL` is withdrawn, with the way round it. `TestWeakGuards` starts a program with the value `none` and with the empty one, on both versions |
| R-2 | IMPORTANT | Fixed | The guard is option 3 of the question. `TestGuard`, `TestGuardOutput`, `TestWeakGuards` and `TestFilterByName` hold it on both versions; without it 18 subtests fail |
| R-3 | IMPORTANT | Fixed | The shadow commands run from the root of the worktree, and a file with `-diff` is read by G12, G14 and A6. The sentence is gone; "Needs decision" lists what A+ does not see |
| R-4 | IMPORTANT | Fixed | Sections 3.3, 3.6, 3.7 and 4.6 and the rule for the old name are in the question. The read tests show the `D` of G17 and the old name in A5 |
| R-5 | IMPORTANT | Fixed | `TestSparseIndex`: 2.45.0 adds objects, 2.56.1 none. It led to F9, in which A+ fetches on 2.45.0 |
| R-6 | IMPORTANT | Fixed | `TestWhatIsRead` also runs under local settings and a rename limit, `TestSettings` is their control, and `TestContentCommands` looks at `--end-of-options`. The three rules are noticed now; `-l1000` of G15 and A10 is not, and ADR-0014 says so |
| R-7 | NIT | Fixed | ADR-0014 has file and line of 2.45.0, read again in that source, and the release, read and not run |
| R-8 | NIT | Fixed | ADR-0014 states the condition; run again on both versions. The check before each use is a follow-up for M1-16 |
| R-9 | NIT | Deferred | Run on both versions, see "Follow-ups"; M1-16 |
| R-10 | NIT | Fixed | The sentence is corrected. G12 failed only while the shadow index was empty |
| R-11 | NIT | Fixed | ADR-0014 has one row for each vector. The times and sizes are above, with the script |
| R-12 | NIT | Fixed | `BenchmarkLargeRepository` has 23 lines; the longest function of the package has 38 |

## Checks

On the code at `53c6dd5` with ADR-0014 at `15bab11`, on git 2.56.1, each with exit 0: `gofmt -l cmd internal tools`
(prints nothing), `go vet ./...`, the same with `-tags=integration`, `go build ./...`, `go test -race -count=1 ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make test-integration`, `make adr-check`, `make ci`.
`go test -race -count=1 -tags=integration ./internal/testutil/gitvectors/` also on git 2.45.0: exit 0. The other checks
were not run on 2.45.0.

The package took 55 s of `make test-integration` on a busy machine, with a load average near 30. Before the review it
was 15 to 24 s, with less load. It is now the slowest package of that tier.

## Deviations

- A+ was not planned. It came from the failure on 2.45.0. V12 is in `TestLazyFetch` and not in `TestStrategies`, because
  its result depends on the version of git.
- The status of ADR-0014 stays Proposed. The card says that this task sets it; `docs/adr/README.md` leaves that to the
  person who accepts the record.
- Test files end in `_integration_test.go`, as `docs/testing.md` has it, and not `strategy_test.go`. T2 is one subtest
  for each vector, with the names of section 3.8.
- X1 to X4 and F1 to F9 are not in section 3.8 of the area spec.
- `internal/proc` does not pass `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM`, and its `PATH` is the one of the daemon. A
  script in the fixture stands in for the path of git and sets them, the guard included.
- Size: no production code. Fixtures 752 lines, tests 1671, the section of ADR-0014 118, measured with `wc -l`.

## Follow-ups

- M1-16, once the owner has answered: the change of `tasks/collectors/spec.md` and of `internal/proc`. This task changed
  neither.
- M1-16: `--no-replace-objects` on every call (R-9). With HEAD replaced by a commit without its change, G11 and G12 in
  place print nothing while A6 counts the file, so A contradicts itself as A+ does. With the option all of them agree.
  Nothing else changes: each command of a pass but `git version`, 5148 calls in 33 repositories under A with the guard,
  A+ and D, gave the same output, errors and exit code with it as without it, on both versions. The suite passes with it
  on every call. In four of the calls, A3 with a failing filter of the operator, the first answer is another one than
  the second, also without the option, so the comparison starts at the second.
- M1-16: compare the configuration of the shadow directory with the one it wrote, and refuse an `info/attributes` in it,
  before each use (R-8). The guard does not cover A3 to A7.
- M1-16: pass only absolute entries of `PATH` to git. With `.` or an empty entry in the `PATH` of the daemon, a filter
  that the operator names without its path was started from a file of that name in the worktree, on both versions.
  `proc.Find` skips such entries, and the child still gets them.
- M1-16: under A+ load the shadow index before the first diff of commits. The operator's own global `post-index-change`
  hook runs under A too, not only a global filter; the README should name both.
- M1-16 or the area spec: `core.hooksPath=/dev/null` does not turn off hooks set in the configuration. On 2.56.1
  `-c hook.post-index-change.enabled=false` did, in a scratch probe. No command of A or A+ ran such a hook of the
  repository.
- Area spec: add X1 to X4 and F1 to F9 to section 3.8, and to section 3.6 that A does not see `info/attributes` and the
  settings of a diff driver.

## Last verified state

The code at `53c6dd5` and ADR-0014 at the commit before this file, by the implementer of the fixes, with the checks
above. A second look by an independent reviewer had not happened when this was written.

## Open decisions

The one under "Needs decision". Beside it: whether `tasks/collectors/spec.md` takes X1 to X4 and F1 to F9.

## Next action

The answer of the owner. With option 1: run this suite on git 2.45.1 and add its line to `versions_integration_test.go`.
Then change the area spec, and only then start M1-16.
