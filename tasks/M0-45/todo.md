# M0-45 · Add the build targets and complete the ignore file

Risk: routine. The change is local build commands and ignore rules. It adds no dependency, no public
interface, no stored data and no CI workflow, and nothing calls the new targets yet. The one way it could
hurt is an ignore pattern that is too wide and hides a file that should be committed. Every pattern is
therefore anchored at the repository root, and the checks below ask git which paths each one matches.

Branch: `chore/build-targets`, created from `develop` at `12b845c`, checked out in a linked worktree.
Recorded before the first edit: `git status --short --branch` printed `## chore/build-targets` and nothing
else, so the tree was clean.

This file stands alone. The plan that this task comes from is not in the repository, so each reason is
written out here and later work is named by what it does.

## Goal

One `Makefile` gives every later task, and later the CI jobs, the same commands to build, test, vet and
check the formatting of the Go code. The ignore file keeps build output out of git without hiding the agent
rules or the task notes.

## Scope

- `Makefile` with five targets, all phony, each runnable from the repository root with only Go installed:
  `build`, `test`, `test-nocgo`, `vet` and `fmt-check`.
- `.gitignore`: entries for build output, the installed frontend packages, the built UI except its
  placeholder, coverage output, the linked worktrees of parallel tasks and the personal Claude Code settings
  file.
- This file.

## Out of scope

Left to later tasks, named by what they do:

- More targets: the unit and integration test tiers, the hook recorder, `ci`, code generation, the web
  targets, the end-to-end tests and the release checks.
- `web/dist/.placeholder` and the Go file that embeds the UI. This task only writes the ignore rule that
  lets the placeholder be tracked.
- Ignore entries for the output of the browser tests.
- A Go linter suite or a vulnerability scanner. `gofmt` and `go vet` are the only static checks.
- CI workflows, the README, and deriving a release version from git.
- `AGENTS.md`, `CLAUDE.md` and everything under `.claude/`. The commands this task makes work are listed
  below as a proposed edit for the owner.

## Plan

- [x] Read the brief, the notes of the first task (`tasks/M0-01/todo.md`) and the repository rules
- [x] Record the branch and `git status`
- [x] Write this file
- [x] Red run: each check fails, or its target is absent, before the change
- [x] `Makefile`
- [x] `.gitignore`
- [x] Green run: each check passes
- [x] Each rule taken back out in a copy of the tree, to show that a check notices
- [x] Project checks: `gofmt -l`, `go vet`, `go build`, `go test -race`, the cgo-off build, the new targets
- [x] Comparison with the task card, which was written after this work began
- [x] Self-review of the diff
- [x] Staged diff inspected; commit on the task branch

## Acceptance criteria

Derived from the scope and the list of checks in the task brief. Criteria 9, 10 and 15 are additions made
while working, not requests of the brief; each says why.

1. `make build` runs `go build` on `./cmd/signalbox` with `CGO_ENABLED=0` and writes `./signalbox`.
   `go version -m ./signalbox` shows `CGO_ENABLED=0`.
2. The version is set at link time. Plain `make build` gives a binary that prints `signalbox dev`, and
   `make build VERSION=1.2.3` gives one that prints `signalbox 1.2.3`.
3. `make vet` runs `go vet ./...` and exits 0 on the tree.
4. `make test` runs `go vet ./...` and then `go test -race ./...`, and exits 0 on the tree. `make -n test`
   lists the two commands in that order.
5. `make test-nocgo` runs `go test ./...` with `CGO_ENABLED=0` and exits 0 on the tree.
6. `make fmt-check` exits 0 on the tree.
7. `make fmt-check` exits with a non-zero status and names the file when a Go file under `internal/` or
   `cmd/` is not formatted.
8. `make fmt-check` exits 0 when the only unformatted Go file is under `web/node_modules`, and when it is
   under `.claude/worktrees/`. The recipe names the Go source directories and never passes `.` to `gofmt`.
9. `make fmt-check` exits with a non-zero status when `gofmt` itself fails, for example on a Go file that
   does not parse. Added because `gofmt -l` lists nothing for such a file, so a check of its output alone
   would pass.
10. Every target is phony: a file or a directory in the repository root with the name of a target does not
    stop the target from running. Added because `build` and `test` are common names for directories.
11. Git ignores `bin/`, `web/node_modules/`, everything in `web/dist/` except `web/dist/.placeholder`, the
    coverage directories `coverage/` and `web/coverage/`, `.claude/worktrees/` and
    `.claude/settings.local.json`.
12. Git ignores none of `AGENTS.md`, `CLAUDE.md`, `.claude/settings.json`, `.claude/hooks/guard-bash.sh` and
    `tasks/x`, and no tracked file matches an ignore pattern.
13. After the five targets have run, `git status --porcelain` shows no file that was not there before.
14. `AGENTS.md`, `CLAUDE.md` and `.claude/` are unchanged.
15. `make build` with an empty `VERSION`, or with one that holds a space, stops with a message that names
    `VERSION` and builds nothing. A `VERSION` in the environment is not read. Added because an empty value
    would link a binary that prints no version, and an unrelated variable could label a build.

## Assumptions

None is confirmed by the owner. Each is cheap to change.

- `gofmt` and `go vet` are the only Go static checks.
- `fmt-check` uses the `gofmt` that is first on `PATH`.

## Resumed work

The first implementer was stopped by a usage limit with nothing committed. It left the `Makefile`, the
`.gitignore` change, this file with empty evidence sections, and two scripts outside the repository. A second
agent resumed on 2026-12-26 from that state. It read all of it and re-ran every check below; no result here is
taken over from the earlier runs. It left `Makefile` and `.gitignore` as they were, added check G05 and wrote
the sections from here on.

## Checks

A chore has no test code, so the checks are a shell script, `checks.sh`, in a temporary directory outside the
repository that a reboot may clear (`/tmp/claude-1000/s/785748654726/scratchpad/impl/M0-45`, `<scratch>`
below). It has 33 checks. Those that need an extra file plant it in a copy of the tree, never in the checkout.
Used: Go 1.27.5 on linux/amd64, GNU Make 4.4.1, git 2.56.1.

| Checks | Criteria | What they establish |
|---|---|---|
| B01 to B12 | 1 to 6 | The five targets on the tree, the version in the built binary, the exact commands |
| F01 to F08 | 7 to 9 | `fmt-check` with a planted file: in `internal/`, `cmd/`, `tools/`, `web/`, `web/node_modules/`, `.claude/worktrees/`, and with a file that does not parse |
| P01 | 10 | Targets run although files or directories have their names |
| I01 to I04 | 11, 12 | 16 planted files, of which git must ignore exactly 9, with only `.gitignore` in force |
| G01 to G05 | 12 to 14 | `git status` unchanged by the targets, agent files and `tasks/` not ignored and not changed |
| V01 to V03 | 15 | An empty `VERSION`, one of two words, and one from the environment |

To repeat the two that matter most by hand, in a copy of the tree: write an unformatted Go file to
`web/node_modules/x/y.go` or `.claude/worktrees/other/internal/cli/y.go`; `gofmt -l .` lists it and
`make fmt-check` exits 0. Write one to `internal/cli/zz_unformatted.go`; `make fmt-check` names it and fails.

## Red run

Command: `sh checks.sh <scratch>/base red-resumed`, where `base` is a fresh clone of `develop` at `12b845c`.
Result: 28 failed, 5 passed, exit status 1.

- Failed: B01 to B11, F01 to F08, V01 to V03 and G01 with `make: *** No rule to make target '...'.  Stop.`
  or its result, a missing `./signalbox`. B12 with `No targets specified and no makefile found.` P01 with `make: Nothing to be done for 'build'.` I01 to I03 because
  only `/signalbox` was ignored.
- Passed before the change: G02, G03, G04, G05 and I04. They say that nothing is ignored or changed that must
  not be, so they hold on a tree without the change. To see them fail, `.claude/` was added to `.gitignore`
  in the clone and a line to its `AGENTS.md`: G03, G04 and G05 then fail. G02 still passes, because plain
  `git check-ignore` never reports a tracked path; it can only fail for `tasks/x`. That is why G05 uses
  `--no-index`. I04 fails for two of the changed rules below.

## Green run

Command: `sh checks.sh <worktree> green-resumed`. Result: 33 passed, 0 failed, exit status 0.

Each rule taken back out: `sh mutants.sh <worktree> resumed` makes 29 single edits to `Makefile` or
`.gitignore`, each in its own copy, and names the checks that have to fail. 29 caught, 0 missed. For example,
`gofmt` on `.` fails F03 and F04; `test` without `vet` fails B08; ignoring `web/dist/` as a directory fails I03.
One control edit that changes no behavior passes every check, as it should.

Project checks in the worktree, all exit 0: `gofmt -l cmd internal` (prints nothing), `go vet ./...`,
`go build ./...`, `go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, and
the five targets. `file ./signalbox` reports the binary of `make build` as statically linked.

Not checked: macOS, and any make other than GNU Make 4.4.1.

## Differences from the task card

The card was written after this work began.

- **`.claude/worktrees/` and `.claude/settings.local.json` are ignored.** The card puts both out of scope, and
  the scope line of the brief says that the ignore file must not match `.claude/`. The coordinator of this
  work asked for both, because tasks are built in parallel in linked worktrees there and the settings file is
  personal. The two entries match nothing that is tracked. The coordinator's instruction is followed; the
  owner can drop the entries without any other change.
- **The card's tick in `tasks/v1-plan/todo.md` is not made.** That file is not in the repository.
- **Additions the card does not ask for:** the check of `VERSION`, `build` as the default target, and
  `fmt-check` failing when `gofmt` itself fails.
- Size: `Makefile` is 62 lines and `.gitignore` 24, where the card estimates 35 and 10. The rest is comments and
  the additions above.

Everything else in the card holds as written.

## Proposed edit to AGENTS.md

Not made here: changing that file needs an explicit request. These commands now work from the repository root
with Go 1.27.0 or later, and could replace the candidates in its command list:

- `make build`: `./signalbox`, with cgo off. `make build VERSION=1.2.3` sets the version.
- `make test`: `go vet ./...`, then `go test -race ./...`. Needs cgo and a C compiler.
- `make test-nocgo`: the tests with cgo off, as the product is built.
- `make vet`: `go vet ./...`.
- `make fmt-check`: fails and lists the files that `gofmt` would change.

## Review

An independent reviewer read and ran commit `3cda041` on 2026-12-26 and reported no blocking or important
finding, and two minor ones. An independent verifier then passed the task and reproduced both. Both are fixed in
a follow-up commit on this branch:

| Finding | Before | After |
|---|---|---|
| The `VERSION` guard counted words only, and the recipe put the value inside single quotes, so a one-word value with a quote ran as shell code. | `make build "VERSION=1';pwd;'"` printed the working directory (red). | The recipe reads the value from its environment and refuses any character outside letters, digits, `.`, `_`, `+` and `-`: the same command stops with exit status 2, runs nothing and builds no binary. `1"x`, `1/2` and a value with a backquote are refused as well; `v1.2.3-rc.1+build_7` builds and prints itself (green). |
| A coverage profile in the repository root was not ignored. | `coverage.out` in the root was listed as untracked. | `.gitignore` also names `/coverage.out` and `/cover.out`. |

After the fix all 33 checks of the task's check script pass again. One limit remains and is by design of
`make`: a value given on the command line is expanded by `make` itself before any recipe runs, so
`VERSION='a$(shell)b'` builds version `ab`. The release workflow (M2-65) must validate a tag name before it
passes it to `make`.

Not checked here: macOS, GNU Make 3.81, and Go 1.27.0 to 1.27.4. Only GNU Make 4.4.1 and Go 1.27.5 on
linux/amd64 are installed on this machine. The scheduled macOS job of M2-65 is the first check there.

## Resuming From Here

- Last verified state: 2026-12-26, branch `chore/build-targets`, on top of `12b845c`. `Makefile`, `.gitignore`
  and this file are committed there, reviewed and verified, and every check above passed on that content.
  Nothing is pushed.
- Open decisions, none of which blocks this task:
  - Whether the two `.claude/` ignore entries stay (see "Differences from the task card").
  - Whether to make the proposed edit to `AGENTS.md`.
- Notes for later tasks:
  - Coverage output has to go to `coverage/` or `web/coverage/`. A report written anywhere else, such as
    `coverage.out` in the root, is not ignored.
  - `web/dist/.placeholder` is the one file in `web/dist` that git will track. Another name needs an edit to
    `.gitignore`.
  - Go code in a new top-level directory other than `tools` has to be added to `GOFMT_PATHS` in the
    `Makefile`. So does Go code in a directory below `web/`.
- Next action: merge into `develop`. The line in `tasks/v1-plan/todo.md` is ticked by the session that
  keeps the plan, once the plan files are tracked.
