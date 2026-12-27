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

On git 2.45.0, the oldest version that the project accepts, **neither A nor D passes with the commands as section 3.3 of
the area spec has them**. G12 to G15 and G17 read the content of files in place. When that content is missing and the
repository names a promisor remote, git 2.45.0 fetches it although `--no-lazy-fetch` is given: it starts
`core.sshCommand` and rewrites `.git/config` of the repository. git 2.56.1 does neither.

What passes on both versions is A with one change, called A+ here: G12 to G15 and G21 run in the shadow directory, and
G17 leaves out `-M -l1000`. A+ is a proposal of this task and no candidate of the area spec. M1-16 needs one of these
before it starts:

1. Accept A+ and change section 3.3 of `tasks/collectors/spec.md`. Recommended: it is the only one that the suite proves.
   Nothing is lost that A shows: A5 still gives the letter `R` for a staged rename.
2. Keep A or D as written and raise the oldest git version. Which release began to obey the flag here is not determined.
3. Give each git call `GIT_ALLOW_PROTOCOL=none`. A scratch probe started nothing with it on either version, but it is
   not in the suite and needs a change in `internal/proc`. `-c protocol.allow=never` is not enough: a repository that
   sets `protocol.ssh.allow` or `protocol.ext.allow` gets round it on 2.45.0.

## Red run

Command: `go test -count=1 -tags=integration ./internal/testutil/gitvectors/`, on git 2.56.1 unless another is named.

- Fixtures, against a stub: exit 1. `TestControls`, `TestWatch`, `TestHeldIndexLock` and `TestGitProgram` fail. Key line:
  `status ran [], want the planted fsmonitor V1`.
- Runners, against stubs: exit 1. `TestStrategies`, `TestWhatIsRead`, `TestPlantedBareRepository` and
  `TestOperatorPrograms` fail. Key lines: `command G19 did not run`, `command A1 did not run`.
- First run on git 2.45.0: exit 1. V12 fails under A and under D. Key line:
  `the collector started ["G12: V12" "G14: V12"], want nothing`. V12 then lacked one blob; it now lacks both old sides of
  a rename too, and G13, G15 and G17 start the program as well.

## Green run

- Same command, fixtures: exit 0. Every control leaves its marker.
- Same command, runners: exit 0.
- With `-race` after the change to A+: exit 0 on git 2.56.1 (17.1 s) and exit 0 on git 2.45.0 (14.7 s).

**A green suite on git 2.45.0 does not mean that A or D passed there.** `TestLazyFetch` holds V12 for these two. It finds
out with a plain command whether this git obeys `--no-lazy-fetch`, and if not it expects exactly the five commands that
start the program and the rewritten configuration.

One flaky failure was found and its cause removed: `text file busy`, 2 of 180 subtests, when a parallel test started a
program while a planted script was still open for writing. The scripts are now written under `syscall.ForkLock`. After
that 180 of 180 passed.

## Result

The table, the measurements and what was not shown are in section "Result (M1-15)" of ADR-0014. In short:

| Strategy | git 2.56.1 | git 2.45.0 |
|---|---|---|
| A, as the area spec has it | passes | fails V12 |
| D, as the area spec has it | passes | fails V12 |
| A+, the proposal | passes | passes |

- U-1 of the area spec: on Linux an index time of 0 turns the check off on 2.45.0 as on 2.56.1. That
  spec relies on `--no-lazy-fetch` for V12 (sections 3.2 and 3.8); on 2.45.0 the flag does not keep a diff from fetching.
- X3, a hook set in the configuration, is live on 2.56.1 and not on 2.45.0. Every other vector is live on both.
- Acceptance: 1 holds for A+ only. 2 holds, with X3 on 2.45.0 as the exception, which ADR-0014 names. 3 and 4 hold. 5:
  the note "Needs decision" stands above, and this task started nothing of M1-16.

## Rules broken on purpose

In a copy, one rule at a time: 42 changes on git 2.56.1 and 18 of them on git 2.45.0, each beside an unchanged control.

- The tests noticed every broken rule of the fixtures and the runners. Two of them are noticed on 2.45.0 only or needed a
  new test: "a vector is always live" shows on 2.45.0 only, and "A+ reads content in place" showed on 2.45.0 only until
  `TestContentCommands` was added.
- Not noticed on either version: a call without `--no-pager`, `--no-optional-locks`, `--literal-pathspecs`,
  `core.hooksPath=/dev/null`, `--no-ext-diff` or `--no-textconv`. ADR-0014 says so. They stay in the runners, because
  the area spec fixes them.

## Checks

On the final code and git 2.56.1, each with exit 0: `gofmt -l cmd internal tools` (prints nothing), `go vet ./...`,
the same with `-tags=integration`, `go build ./...`, `go test -race -count=1 ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make test-integration`, `make adr-check`, `make ci`.
`go test -race -count=1 -tags=integration ./internal/testutil/gitvectors/` also on git 2.45.0: exit 0. The other checks
were not run on 2.45.0. The package adds 15 to 24 s to the integration tier on this machine.

## Deviations

- A+ was not planned. It came from the failure on 2.45.0. For A and D the vector V12 is in `TestLazyFetch` and not in
  `TestStrategies`, because its result depends on the version of git.
- The status of ADR-0014 stays Proposed. The card says that this task sets it; `docs/adr/README.md` leaves that to the
  person who accepts the record. With the table the record is longer than the one page that file asks for.
- Test files end in `_integration_test.go`, as `docs/testing.md` has it, and not `strategy_test.go`. T2 is one subtest
  for each vector, with the names of section 3.8.
- X1 to X4 are not in section 3.8 of the area spec.
- `internal/proc` does not pass `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM`. A script in the fixture stands in for the
  path of git and sets them.
- Size: no production code. Fixtures 615 lines, tests 1174, ADR-0014 134 more lines, measured with `wc -l`.

## For later tasks

- M1-16: build A+ once it is accepted. A shadow directory has to exist before the first diff of commits. The operator's
  own global `post-index-change` hook runs under A too, not only a global filter; the README should name both.
- M1-16 or the area spec: `core.hooksPath=/dev/null` does not turn off hooks set in the configuration. On 2.56.1
  `-c hook.post-index-change.enabled=false` did, in a scratch probe. No command of A+ ran such a hook of the repository.
- Area spec: add X1 to X4 to section 3.8.

## Last verified state

The code at `34b5470` and ADR-0014 at `bdfb676`, by the implementer only, with the checks above. An independent review
and a verification had not happened when this was written.

## Open decisions

The one under "Needs decision". Beside it: whether `tasks/collectors/spec.md` takes X1 to X4.

## Next action

Review this branch. Then decide on A+, change section 3.3 of `tasks/collectors/spec.md`, and only then start M1-16.
