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
- [x] The findings of the independent verification, and the same suite on git 2.45.1 after the answer of the owner

## Acceptance criteria

1. Under the chosen strategy no marker, no new lock file and an unchanged real index on every vector (T2 to T4).
2. Each vector is shown live by a plain command, or ADR-0014 calls it unproven (T1, C2).
3. ADR-0014 has the result table with one row for each vector and candidate, the version of git, the measurements, the
   chosen strategy, every program that never runs, and what the strategy does not see (C1).
4. No file is created outside the temporary directories of the tests.
5. If neither candidate passes, a Needs decision note stands here and M1-16 has not started.

## Assumptions

None is confirmed by the owner.

## Decision of the owner

A note "Needs decision" stood here until 2026-12-27. On git 2.45.0, then the oldest version that the project accepted,
**neither A nor D passes with the commands as section 3.3 of the area spec has them**. When the content of a file is
missing and the repository names a promisor remote, git 2.45.0 fetches it for G12 to G15 and G17 although
`--no-lazy-fetch` is given: it starts a program that the repository names and rewrites its `.git/config`. ADR-0014 has
the reason, with file and line. The note had three options: git 2.45.1 as the oldest version, A+, and the guard.

The owner's words, on 2026-12-27, as the session passed them on:

> raise the oldest git version Signalbox accepts from 2.45.0 to 2.45.1, and download the git 2.45.1 source from the git
> project and build it in a temporary folder to run the tests on it

They decide the version and the build, and nothing else. The strategy stays A as section 3.3 has it.

### What git 2.45.1 does

The session downloaded and built it; this task only ran it. The archive is `git-2.45.1.tar.xz`. Its SHA-256,
`e64d340a8e627ae22cfb8bcc651cca0b497cf1e9fdf523735544ff4a732f12bf`, is the one in the project's `sha256sums.asc`. This
task compared the two and did not check the signature of that file.

- **A starts no planted program on 2.45.1, with and without a sparse index** (`TestLazyFetch`, `TestStrategies`). Neither
  do A+ and D. So by the choice rule of section 3.6 the strategy is A on the oldest accepted version as on 2.56.1.
- **2.45.1 still writes objects into a repository with a sparse index and a staged change**, as 2.45.0 does: G16 and G17
  write the trees of the index, under every strategy (`TestSparseIndex`). See "Open decisions".
- What it costs: a person with git 2.45.0 sees a health reason and no git data. The protection of V12 is one check
  inside git, with nothing behind it unless the guard comes on top.

### Where the number stands

Found with `command grep -rn '2\.45'` on this branch. This task changes ADR-0014 only. The session changes the other
files on a branch of its own.

| File | What changes with the number |
|---|---|
| `docs/adr/0014-git-execution-strategy-and-subprocess-control.md` | The facts, point 2, the result and the consequences. Changed here |
| `tasks/deps-baseline/spec.md` | The row `git` of section 10.3, accepted versions, which the owner decides; item 11 of section 17 |
| `tasks/collectors/spec.md` | Sections 1.7 and 3.1, the text of the health reason in section 5.4, and U-1 in section 12 |
| `tasks/foundation-ci/spec.md` | Section 6.4, item 9 of section 17, and the row on git in section 18 |
| `tasks/v1-plan/plan.md` | The row "External programs" of section 3 and the row of git in section 4 |
| `tasks/v1-plan/cards-M1.md` | The card of M1-16: the version check, open point 43, test T11 (2.45.0 is refused and 2.45.1 passes) and the acceptance line |
| `tasks/v1-plan/cards-M0.md` | The card of M0-44: what must be installed to build |
| `tasks/v1-plan/cards-M2.md` | The card of M2-66: the operator guide and its check |
| `tasks/v1-plan/todo.md` | The example in the note on the versions of the sheet |

The other places are records of finished tasks and say what was true then: the notes of M0-10, M0-15, M0-17, M0-19,
M1-13 and `cross-review-2`, the cards of finished tasks, and the records of the gates.

### The two options that were not chosen

**A+, with the root of the worktree as working directory.** A+ is A with G12 to G15 and G21 in the shadow directory and
with G17 without `-M -l1000`. It is a proposal of this task and no candidate of the area spec.

- It is **not enough on 2.45.0 by itself**. With a sparse index G16 and G17 have to build the trees of the index in
  place, and that fetches as well (`TestLazyFetch`, vector F9; found while the findings of the review were fixed). With
  the guard it passes.
- What it does not see for commits, though A does: `info/attributes`; the settings `diff.<driver>.*` and the others that
  a diff reads, such as `diff.suppressBlankEmpty`; and replace refs, which G11 in place still sees. It fails where the
  object store borrows from others over six levels, which git in place reads. Until the shadow index is loaded and
  refreshed it also fails for a file whose new content is only in the worktree. For uncommitted work A has the first
  four limits too.
- It changes four sections of `tasks/collectors/spec.md`. 3.3: where G12 to G15 and G21 run, and the command of G17.
  3.6: the list of settings that are not seen. 3.7: "or `R` with its new name" goes, since G17 then prints `A` for that
  name, and the shadow directory has to exist, be loaded and be refreshed before the first diff of commits. 4.6: the
  rule "a `D` of G17 that is the old name of an `R` of A5 is no file of its own". Without it a staged rename shows its
  old name as deleted beside the renamed file.
- Proof: `TestLazyFetch`, `TestStrategies`, `TestWhatIsRead` and `TestLocalDiffSettings`, on all three versions.

**The guard: `PATH` and `GIT_EXEC_PATH` both `/dev/null`,** on every call that needs no filter of the operator, which is
every row but A3 to A7 and A10. Alone, or on top of the others.

- A lazy fetch is a child `git fetch` that git looks up by its name. With the guard git finds none. Alone it closes V12
  on 2.45.0 under A, A+ and D, also with a sparse index.
- Cost: section 2.2 of the area spec and `internal/proc` change, which M1-16 would do. On 2.45.0 G16 and G17 fail, and
  with them the pass of that worktree, where the index is sparse and names missing content. A hook in the operator's own
  configuration that A2 or A9 starts finds no program by its name. The guard does not stop a filter that is named by its
  path; against that only the strategy helps.
- Proof: `TestGuard` starts nothing for V12 and F1 to F9 on all three versions, without the help of `--no-lazy-fetch`.
  `TestGuardOutput` finds the same output, errors and exit code for every command that gets it. `TestWeakGuards` shows
  why it takes both variables and why `PATH` may not be empty. `TestFilterByName` shows why A3 goes without.

**Withdrawn before the question: `GIT_ALLOW_PROTOCOL=none`.** The value is a list of what is allowed, so it allows a
transport named `none`: with `remote.origin.url` set to `none::x` and `alias.remote-none` to a program, git starts that
program when `--no-lazy-fetch` does not hold. The empty value has the same hole with `::x` and `alias.remote-`. The fetch
itself starts in every case, so `.git/config` is rewritten. `-c protocol.allow=never` is no better: `protocol.ssh.allow`
in the repository gets round it.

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

After the verification, on git 2.45.0, 2.45.1 and 2.56.1, each before the change that made it pass:

- An untried version that is not safe. A program that says 2.45.1 and is git 2.45.0 passed the whole suite at `215f330`:
  exit 0, and without `-v` only `ok`. The tests of the rule, against a stub that accepts what such a version does
  (`be6e2d5`): exit 1, two subtests of `TestVersions` fail. Key line: `complaint = "", want one that names the version`.
- Missing content, with a fixture that loses nothing (`be6e2d5`): exit 1, all 12 subtests of `TestMissingContent` fail on
  each version. Key line: `G18 failed: false, want true`.

## Green run

- Same command, fixtures: exit 0. Every control leaves its marker.
- Same command, runners: exit 0.
- After the fixes of the review, with `-race`: exit 0 on git 2.56.1 and exit 0 on git 2.45.0. Three more runs in a row
  without `-race` on each version: exit 0.
- The unchanged suite of `215f330` on the real git 2.45.1, its first run there: exit 0. `TestVersions` logged
  `{ignoresNoLazyFetch:false buildsTrees:true knowsConfiguredHooks:false}`. That line went into the table.
- After the fixes of the verification: `go test -race -count=1`, exit 0 on git 2.45.0, on 2.45.1 and on 2.56.1.
- A program that says 2.45.99, on the suite as it is now: when it is git 2.45.0, exit 1 with 14 failed subtests; when it
  is 2.45.1, which only writes objects, exit 1 with 12; when only its calls with `-M` go to 2.45.0, exit 1 with 7; when
  it is 2.56.1, exit 0. `TestVersions` says in the first two cases what to do. In the third it does not, because its
  plain probe has no `-M`; `TestLazyFetch` and the others fail.

**A green suite on git 2.45.0 does not mean that A, A+ or D passed there.** `TestLazyFetch` expects of each version what
that version does. `versions_integration_test.go` is the one place that says what differs: a plain command finds out
whether this git ignores `--no-lazy-fetch`, whether it builds the trees of a sparse index, and whether it knows hooks in
the configuration. `TestVersions` compares that with the table of the versions the suite has run on. A version that is
not in the table is expected to start nothing and to write nothing, in every test, so it fails until somebody has looked
at it and written it down. To use the suite on another version, put that git first on the `PATH`.

One flaky failure was found and its cause removed: `text file busy`, 2 of 180 subtests, when a parallel test started a
program while a planted script was still open for writing. The scripts are now written under `syscall.ForkLock`. After
that 180 of 180 passed.

## Result

The measurements in short and what was not shown are in section "Result (M1-15)" of ADR-0014.

| Strategy | git 2.56.1 | git 2.45.1, the oldest accepted | git 2.45.0, no longer accepted |
|---|---|---|---|
| A, as the area spec has it | passes | passes | fails V12 |
| D, as the area spec has it | passes | passes | fails V12 |
| A+ | passes | passes | passes V12, fails it with a sparse index |
| A with the guard; also A+ and D with it, for V12 and F1 to F9 | passes | passes | passes |

- On 2.45.0 and 2.45.1 every strategy writes objects into a repository with a sparse index and a staged change.
- In a partial clone with a sparse checkout, G12, G14, G18, G19 and G20 can print something wrong and exit with 0, on all
  three versions. ADR-0014 has the cases under "Missing content". Not only V-3 but also a missing `.gitattributes` does
  this; the verification had not named that one.
- Under A, F1 to F8 started nothing on 2.45.1 and 2.56.1 with `--no-lazy-fetch` alone. This was one run in a copy; the
  suite has V12 and F9 for it.
- U-1 of the area spec: on Linux an index time of 0 turns the check off on 2.45.0 and 2.45.1 as on 2.56.1. That spec
  relies on `--no-lazy-fetch` for V12 (sections 3.2 and 3.8); on 2.45.0 the flag does not keep a diff from fetching, on
  2.45.1 it does.
- X3, a hook set in the configuration, is live on 2.56.1 only. Every other vector is live on all three.
- Acceptance: 1 holds for A on both accepted versions, apart from the objects of the first line. 2 holds, with X3 on the
  two older versions as the exception, which ADR-0014 names. 3 and 4 hold; the measurements of 3 stand here. 5: the note
  "Needs decision" stood above until the owner answered, and this task started nothing of M1-16.

### Times and disk use

Two passes over a main and a linked worktree, with every command of the strategy. The times are milliseconds of the
first and of the second pass. The three versions ran side by side on a machine with a load average of 8 to 11, two
processes each, so compare the rows with each other and take no number as a cost. The git of these runs is a `/bin/sh`
script of the fixture that sets variables and then becomes git. It adds about 1.5 ms to a call: `rev-parse` took 1.6 to
1.8 ms alone and 3.1 to 3.3 ms through the script, 100 calls each, measured at another time. KiB is the shadow
directories, or the copies of the index, of both worktrees after both passes; it is the same on the three versions.

"A guarded" is A with the guard. "started by" names the commands that started the planted program; the fetch also rewrote
`.git/config`.

| Vector | Strategy | 2.56.1 | ms | 2.45.1 | ms | 2.45.0 | ms | KiB |
|---|---|---|---|---|---|---|---|---|
| V1 | A | none | 230, 201 | none | 211, 183 | none | 203, 186 | 2.3 |
| V1 | A+ | none | 216, 202 | none | 220, 200 | none | 211, 187 | 2.3 |
| V1 | D | none | 152, 157 | none | 140, 139 | none | 145, 142 | 1.6 |
| V1 | A guarded | none | 221, 200 | none | 224, 193 | none | 212, 188 | 2.3 |
| V2 | A | none | 201, 200 | none | 219, 169 | none | 205, 190 | 2.3 |
| V2 | A+ | none | 221, 194 | none | 213, 193 | none | 216, 183 | 2.3 |
| V2 | D | none | 153, 154 | none | 146, 142 | none | 151, 144 | 1.6 |
| V2 | A guarded | none | 219, 193 | none | 220, 185 | none | 206, 190 | 2.3 |
| V3 | A | none | 188, 201 | none | 222, 194 | none | 213, 191 | 2.6 |
| V3 | A+ | none | 220, 200 | none | 217, 200 | none | 212, 188 | 2.6 |
| V3 | D | none | 155, 156 | none | 144, 143 | none | 157, 142 | 1.9 |
| V3 | A guarded | none | 220, 200 | none | 222, 192 | none | 219, 190 | 2.6 |
| V4 | A | none | 217, 175 | none | 218, 188 | none | 206, 188 | 2.3 |
| V4 | A+ | none | 223, 193 | none | 211, 187 | none | 208, 194 | 2.3 |
| V4 | D | none | 142, 152 | none | 143, 143 | none | 144, 158 | 1.6 |
| V4 | A guarded | none | 223, 208 | none | 205, 191 | none | 217, 192 | 2.3 |
| V5 | A | none | 216, 190 | none | 204, 209 | none | 204, 188 | 2.3 |
| V5 | A+ | none | 226, 192 | none | 208, 189 | none | 211, 196 | 2.3 |
| V5 | D | none | 150, 145 | none | 139, 142 | none | 143, 150 | 1.6 |
| V5 | A guarded | none | 227, 201 | none | 210, 188 | none | 197, 177 | 2.3 |
| V6 | A | none | 221, 193 | none | 232, 184 | none | 222, 186 | 2.3 |
| V6 | A+ | none | 220, 205 | none | 212, 189 | none | 213, 194 | 2.3 |
| V6 | D | none | 147, 155 | none | 142, 141 | none | 144, 149 | 1.6 |
| V6 | A guarded | none | 229, 195 | none | 208, 189 | none | 200, 175 | 2.3 |
| V7 | A | none | 207, 200 | none | 212, 196 | none | 224, 196 | 2.3 |
| V7 | A+ | none | 227, 201 | none | 215, 191 | none | 212, 192 | 2.3 |
| V7 | D | none | 149, 148 | none | 155, 141 | none | 140, 149 | 1.6 |
| V7 | A guarded | none | 230, 198 | none | 212, 188 | none | 211, 186 | 2.3 |
| V8 | A | none | 221, 179 | none | 211, 185 | none | 210, 195 | 2.3 |
| V8 | A+ | none | 216, 209 | none | 216, 195 | none | 211, 186 | 2.3 |
| V8 | D | none | 146, 148 | none | 148, 155 | none | 139, 139 | 1.6 |
| V8 | A guarded | none | 217, 195 | none | 219, 192 | none | 216, 174 | 2.3 |
| V9 | A | none | 230, 208 | none | 211, 187 | none | 217, 187 | 2.3 |
| V9 | A+ | none | 221, 197 | none | 220, 196 | none | 207, 192 | 2.3 |
| V9 | D | none | 148, 148 | none | 148, 147 | none | 144, 141 | 1.6 |
| V9 | A guarded | none | 214, 198 | none | 227, 199 | none | 221, 186 | 2.3 |
| V10 | A | none | 220, 213 | none | 211, 192 | none | 210, 199 | 2.3 |
| V10 | A+ | none | 223, 194 | none | 215, 189 | none | 213, 189 | 2.3 |
| V10 | D | none | 152, 147 | none | 142, 141 | none | 138, 145 | 1.6 |
| V10 | A guarded | none | 217, 199 | none | 216, 187 | none | 212, 208 | 2.3 |
| V11 | A | none | 230, 195 | none | 221, 187 | none | 211, 193 | 2.3 |
| V11 | A+ | none | 219, 200 | none | 218, 185 | none | 210, 191 | 2.3 |
| V11 | D | none | 147, 150 | none | 141, 139 | none | 144, 140 | 1.6 |
| V11 | A guarded | none | 215, 195 | none | 220, 186 | none | 222, 198 | 2.3 |
| V12 | A | none | 209, 192 | none | 213, 199 | **started by G12, G13, G14, G15, G17** | 355, 336 | 2.0 |
| V12 | A+ | none | 178, 161 | none | 204, 186 | none | 202, 191 | 2.3 |
| V12 | D | none | 123, 117 | none | 151, 147 | **started by G12, G13, G14, G15, G17** | 279, 295 | 1.6 |
| V12 | A guarded | none | 195, 156 | none | 223, 190 | none | 192, 182 | 2.0 |
| V12, sparse index | A | none | 183, 131 | objects written | 200, 182 | **started by G12, G13, G14, G15, G16, G17**, objects written | 388, 369 | 2.5 |
| V12, sparse index | A+ | none | 202, 176 | objects written | 199, 175 | **started by G16, G17**, objects written | 283, 256 | 2.8 |
| V12, sparse index | D | none | 144, 151 | objects written | 145, 142 | **started by G12, G13, G14, G15, G16, G17**, objects written | 330, 333 | 2.1 |
| V12, sparse index | A guarded | none | 207, 175 | objects written | 231, 186 | none | 195, 175 | 2.5 |
| V13 | A | none | 220, 205 | none | 222, 217 | none | 210, 190 | 2.3 |
| V13 | A+ | none | 227, 195 | none | 207, 186 | none | 222, 194 | 2.3 |
| V13 | D | none | 145, 146 | none | 145, 143 | none | 148, 140 | 1.6 |
| V13 | A guarded | none | 230, 201 | none | 209, 188 | none | 202, 188 | 2.3 |
| V14 | A | none | 215, 197 | none | 206, 199 | none | 210, 190 | 2.3 |
| V14 | A+ | none | 224, 203 | none | 208, 189 | none | 224, 198 | 2.3 |
| V14 | D | none | 157, 143 | none | 142, 143 | none | 150, 130 | 1.6 |
| V14 | A guarded | none | 229, 197 | none | 207, 193 | none | 207, 187 | 2.3 |
| V15 | A | none | 216, 205 | none | 208, 187 | none | 209, 192 | 2.3 |
| V15 | A+ | none | 216, 194 | none | 208, 200 | none | 215, 186 | 2.3 |
| V15 | D | none | 145, 147 | none | 146, 142 | none | 144, 141 | 1.6 |
| V15 | A guarded | none | 216, 192 | none | 196, 179 | none | 210, 187 | 2.3 |
| X1 | A | none | 217, 195 | none | 212, 188 | none | 222, 188 | 2.3 |
| X1 | A+ | none | 216, 204 | none | 206, 191 | none | 211, 188 | 2.3 |
| X1 | D | none | 153, 151 | none | 144, 141 | none | 141, 151 | 1.6 |
| X1 | A guarded | none | 234, 195 | none | 206, 191 | none | 209, 189 | 2.3 |
| X2 | A | none | 216, 196 | none | 210, 199 | none | 223, 201 | 2.3 |
| X2 | A+ | none | 225, 194 | none | 208, 193 | none | 217, 189 | 2.3 |
| X2 | D | none | 148, 154 | none | 142, 140 | none | 148, 149 | 1.6 |
| X2 | A guarded | none | 225, 194 | none | 206, 191 | none | 205, 190 | 2.3 |
| X3 | A | none | 230, 196 | none | 211, 183 | none | 208, 194 | 2.3 |
| X3 | A+ | none | 223, 200 | none | 212, 188 | none | 215, 191 | 2.3 |
| X3 | D | none | 146, 145 | none | 139, 144 | none | 146, 138 | 1.6 |
| X3 | A guarded | none | 215, 194 | none | 216, 191 | none | 231, 194 | 2.3 |
| X4 | A | none | 228, 216 | none | 214, 191 | none | 217, 185 | 2.6 |
| X4 | A+ | none | 221, 201 | none | 225, 191 | none | 221, 199 | 2.6 |
| X4 | D | none | 155, 149 | none | 139, 142 | none | 149, 144 | 1.9 |
| X4 | A guarded | none | 217, 200 | none | 227, 197 | none | 225, 188 | 2.6 |
| none | A | none | 219, 199 | none | 226, 178 | none | 205, 189 | 2.3 |
| none | A+ | none | 216, 194 | none | 212, 184 | none | 208, 182 | 2.3 |
| none | D | none | 146, 144 | none | 144, 146 | none | 143, 140 | 1.6 |
| none | A guarded | none | 217, 193 | none | 203, 173 | none | 213, 191 | 2.3 |
| sparse index | A | none | 155, 148 | objects written | 210, 187 | objects written | 184, 156 | 2.8 |
| sparse index | A+ | none | 178, 142 | objects written | 209, 176 | objects written | 176, 157 | 2.8 |
| sparse index | D | none | 101, 119 | objects written | 142, 141 | objects written | 117, 120 | 2.1 |
| sparse index | A guarded | none | 162, 155 | objects written | 203, 173 | objects written | 179, 146 | 2.8 |
| operator filter | A | the operator's, by A3, A6, A7 | 379, 290 | the operator's, by A3, A6, A7 | 371, 314 | the operator's, by A3, A6, A7 | 362, 305 | 2.3 |
| operator filter | A+ | the operator's, by A3, A6, A7 | 431, 323 | the operator's, by A3, A6, A7 | 396, 318 | the operator's, by A3, A6, A7 | 408, 318 | 2.3 |
| operator filter | D | none | 147, 155 | none | 135, 149 | none | 136, 151 | 1.6 |
| operator filter | A guarded | the operator's, by A3, A6, A7 | 419, 341 | the operator's, by A3, A6, A7 | 407, 323 | the operator's, by A3, A6, A7 | 415, 314 | 2.3 |
| operator hook | A | the operator's, by A2, A3, A9 | 240, 177 | none | 192, 199 | none | 199, 195 | 2.3 |
| operator hook | A+ | the operator's, by A2, A3, A9 | 232, 194 | none | 197, 173 | none | 200, 168 | 2.3 |
| operator hook | D | none | 147, 149 | none | 137, 146 | none | 145, 141 | 1.6 |
| operator hook | A guarded | the operator's, by A2, A3, A9 | 242, 196 | none | 207, 191 | none | 214, 192 | 2.3 |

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

After the verification, on all three versions unless one is named, beside an unchanged control:

- Five broken guards are noticed by the same subtests in the suite of `215f330` and in the shorter one, on each version:
  without `GIT_EXEC_PATH`, without `PATH`, with an empty `PATH`, not on G16 and G17, and on A3 too. The shorter suite
  adds subtests of `TestMissingContent`.
- A guard that is not on G18 was not noticed before, on any version. `TestMissingContent` notices it. It also notices on
  2.45.0 a test of the guard that keeps `--no-lazy-fetch`, which nothing noticed there before.
- `TestContentCommands` and `TestControls` notice the same as before: a diff of commits without `--end-of-options`,
  content that A+ reads in place, and a vector that is not live.
- The rule for versions: an untried version that may do anything, a known one that may do anything, and 2.45.0 or 2.45.1
  taken out of the table are noticed. 2.56.1 taken out of the table is not, which is right, because it is safe.
- Three changes that the suite of `215f330` accepted on every version and that are noticed now: a collector that writes a
  new object in V12, and one that starts the filter of the operator in place, on all three; and one that renews an object
  in a sparse index, on 2.56.1. On 2.45.0 and 2.45.1 the last is not noticed, because they write objects there anyway.
- `PartialClone` without its ignore rule, without a tracked file on disk or never with a sparse index: noticed.

## Review

An independent reviewer examined the branch at `1cbd8b1`. Every finding was reproduced before it was fixed.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 | BLOCKING | Fixed | The option `GIT_ALLOW_PROTOCOL` is withdrawn, with the way round it. `TestWeakGuards` starts a program with the value `none` and with the empty one, on both versions |
| R-2 | IMPORTANT | Fixed | The guard is option 3 of the question. `TestGuard`, `TestGuardOutput`, `TestWeakGuards` and `TestFilterByName` hold it on both versions; without it 18 subtests fail |
| R-3 | IMPORTANT | Fixed | The shadow commands run from the root of the worktree, and a file with `-diff` is read by G12, G14 and A6. The sentence is gone; "The two options that were not chosen" lists what A+ does not see |
| R-4 | IMPORTANT | Fixed | Sections 3.3, 3.6, 3.7 and 4.6 and the rule for the old name are in the question. The read tests show the `D` of G17 and the old name in A5 |
| R-5 | IMPORTANT | Fixed | `TestSparseIndex`: 2.45.0 adds objects, 2.56.1 none. It led to F9, in which A+ fetches on 2.45.0 |
| R-6 | IMPORTANT | Fixed | `TestWhatIsRead` also runs under local settings and a rename limit, `TestSettings` is their control, and `TestContentCommands` looks at `--end-of-options`. The three rules are noticed now; `-l1000` of G15 and A10 is not, and ADR-0014 says so |
| R-7 | NIT | Fixed | ADR-0014 has file and line of 2.45.0, read again in that source, and the release, read and not run |
| R-8 | NIT | Fixed | ADR-0014 states the condition; run again on both versions. The check before each use is a follow-up for M1-16 |
| R-9 | NIT | Deferred | Run on both versions, see "Follow-ups"; M1-16 |
| R-10 | NIT | Fixed | The sentence is corrected, and again after V-3 and V-4. G12 failed until the shadow index was loaded and refreshed |
| R-11 | NIT | Fixed | ADR-0014 has one row for each vector. The times and sizes are above, with the script |
| R-12 | NIT | Fixed | `BenchmarkLargeRepository` has 23 lines; the longest function of the package has 38 |

An independent verifier then examined the branch at `215f330`, on both versions of that time. The orchestrating session
took up all six points. Each was reproduced first.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| V-1 | IMPORTANT | Fixed | An untried version is expected to be safe in every test, and `TestVersions` says what to do. A program that says 2.45.99 and is 2.45.0 fails 14 subtests. Two more places accepted what an untried version did, and are closed: new or renewed objects in `TestLazyFetch` and `TestSparseIndex`, and the operator's program started in place in `TestOperatorPrograms` |
| V-2 | IMPORTANT | Fixed | The question is answered, for the version and the build. "Where the number stands" names every place |
| V-3 | IMPORTANT | Fixed | The sentence in ADR-0014 is corrected and names G18, G19 and G20, and also G12 and G14, which a missing `.gitattributes` misleads. `TestMissingContent` shows four forms of the call in three cases on each version. The proposal for M1-16 is under "Follow-ups" |
| V-4 | NIT | Fixed | Run again on the three versions: after A2 alone G12 in the shadow directory exits 128, after A3 it exits 0. The sentences say "loaded and refreshed", here and in ADR-0014 |
| V-5 | NIT | Fixed | The controls run side by side and `TestGuard` makes one pass. Times below. Five broken guards are still noticed on each version |
| V-6 | NIT | Recorded | Under "Deviations" |

## Checks

On the code at `edec179` with ADR-0014 at `3f34224`, on git 2.56.1, each with exit 0: `gofmt -l cmd internal tools`
(prints nothing), `go vet ./...`, the same with `-tags=integration`, `go build ./...`, `go test -race -count=1 ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make adr-check`, `make mod-check`, `make ci`, which holds the
integration tier. `go test -race -count=1 -tags=integration ./internal/testutil/gitvectors/` also on git 2.45.1 and on
git 2.45.0: exit 0. The other checks were not run by this task on the two older versions.

The suite of `gitvectors` alone with the race detector and six processors, one run at a time, in seconds:

| State | 2.45.0 | 2.45.1 | 2.56.1 |
|---|---|---|---|
| `215f330`, before this round | 20.5 | 20.3 | 21.0 |
| `efe2d39`, with the new tests | 20.3 | 21.3 | 21.8 |
| `edec179`, with the controls side by side and one pass in `TestGuard` | 15.9 | 16.8 | 16.5 |

This is the second of two rounds, at a load average of 6 to 9. In the first the load of other work went up to 15 and the
runs took 16 to 35 s, so it says nothing. `make ci` runs the suite twice, in `test-integration` and in `test-nocgo`.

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
- The subject of `4785b02` has 76 characters, over the limit of 72. It is not amended, because no commit of this branch
  is rewritten.
- The brief of the second round named section 8 of `tasks/collectors/spec.md` for the text of the health reason. It is
  in section 5.4, which the list above names.
- Size: no production code. Fixtures 802 lines, tests 1871, the section of ADR-0014 144, measured with `wc -l`.

## Follow-ups

- M1-16: the change of `internal/proc`, if the guard is chosen. The session changes `tasks/collectors/spec.md` for the
  version; this task changed neither.
- M1-16, proposed by the session and not decided (V-3): a git call that decides what is untracked, which is G18, runs
  with the guard and **without** `--no-lazy-fetch`. Then it fails loudly where an ignore file is missing. An ignored file
  can hold a secret and must not be shown as an untracked one. The guard is a condition of this: without it the call
  starts the program of the repository. It costs the list of untracked files, and with it the pass of that worktree, in
  a partial clone with a sparse checkout where files lie beside a `.gitignore` that was never fetched. It does not help
  where there is no promisor remote and the repository is damaged. The same form makes G12, G14, G19 and G20 fail in
  place of a wrong answer. `TestMissingContent` shows this for all but G14, which was run in a scratch script.
- M1-16: git writes a message for a missing directory of a sparse index and exits with 0. A runner that looks only at the
  exit code does not see it.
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
- M1-16: before a diff that reads content runs in the shadow directory, load **and refresh** the shadow index, A3
  included. After A2 alone git still fails for content that is only in the worktree.
- M1-16: the operator's own global `post-index-change` hook runs under A too, not only a global filter; the README
  should name both.
- M1-16 or the area spec: `core.hooksPath=/dev/null` does not turn off hooks set in the configuration. On 2.56.1
  `-c hook.post-index-change.enabled=false` did, in a scratch probe. No command of A or A+ ran such a hook of the
  repository.
- Area spec: add X1 to X4 and F1 to F9 to section 3.8, and to section 3.6 that A does not see `info/attributes` and the
  settings of a diff driver.

## Last verified state

The code at `edec179` and ADR-0014 at `3f34224`, by the agent that fixed the findings of the verification, with the
checks above. Nobody else had looked at these commits when this was written.

## Open decisions

1. **On git 2.45.1 the daemon would write into the repository of the user when its index is sparse.** With a staged
   change G16 and G17 add the trees of the index to `.git/objects`, under every strategy and with the guard. No program
   runs, no lock file appears, and the index stays as it is. 2.56.1 writes none. Is that acceptable on the oldest
   version? This task does not solve it.
2. Whether the guard comes on top of A. The session recommended it before the owner answered, and the answer does not
   name it. The proposal for G18 under "Follow-ups" needs it.
3. Whether `tasks/collectors/spec.md` takes X1 to X4 and F1 to F9.

## Next action

The session merges its change of the version in the other files and this branch. Then M1-16 can start with strategy A.
Its spec takes up the first two questions above, which are for the owner.
