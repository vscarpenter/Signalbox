# M0-03 · Add the injected clock and the test tier conventions

Risk: routine. An internal package that nothing calls yet, two test files moved behind a build tag, local
`make` targets and one document. No public interface, stored data, dependency or CI workflow changes. The one
way it could hurt is a test that silently stops running, so the notes below show that the two moved tests run.

Branch: `feat/clock`, created from `develop` at `7fccc5d`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## feat/clock` and nothing else.

## Goal

Every package takes time from one injectable `Clock`, tests move a manual clock instead of sleeping, and one
document fixes the test tiers and the red-then-green convention that later tasks follow.

## Scope

- `internal/clock`: the `Clock`, `Timer` and `Ticker` interfaces, the system clock and the manual clock.
- `internal/clock/scan_test.go`: a source scan that bans the clock functions of the `time` package elsewhere.
- `TestBinary` and `TestPanicInARealProcess` move behind the `integration` build tag.
- `Makefile`: `test-unit` and `test-integration`; `test` runs vet and both; `vet` covers the tagged files.
- `docs/testing.md`.

## Out of scope

- Injecting the clock into callers: each caller's own task.
- The decision record on test architecture, coverage gates, the git and `gh` fixtures, the browser tests.
- `AGENTS.md`, `CLAUDE.md`, `.claude/` and `tasks/v1-plan/`.

## Plan

- [x] Read the brief, the card, the notes of M0-01 and M0-45, and the code
- [x] Record the branch and `git status`; write this file
- [x] Clock: stub, tests, red run, implementation, green run
- [x] Scan: stub, tests, red run, implementation, green run
- [x] Move the two process tests; Makefile targets; before and after
- [x] `docs/testing.md`; run every command in it
- [x] Rules broken one at a time in a copy, to show that a test notices
- [x] Project checks; self-review; staged diff inspected; commit

## Acceptance criteria

1. `make test-unit`, `make test-integration` and `make test` exit 0. `make -n test` lists vet, then the unit
   command, then the integration command.
2. In a copy of the tree, a planted `time.Now` in a non-test file under `internal/cli` makes `make test-unit`
   fail and name the file and the line. The scan covers `Now`, `Sleep`, `Since`, `Until`, `After`, `AfterFunc`,
   `Tick`, `NewTimer` and `NewTicker`.
3. `manual.go` holds no `go` statement, and only `internal/clock/clock.go` uses the clock functions of `time`.
4. No test in the untagged set starts a process. `TestBinary` and `TestPanicInARealProcess` run and pass in the
   integration tier.
5. `make vet`, and so `make test`, reports a vet error in a file behind the `integration` tag.
6. `docs/testing.md` states the tiers, the clock rules, when not to use `testing/synctest`, the red-then-green
   record, the `-update` rule and the coverage directory. Its commands exit 0 and its links resolve.
7. `make test-nocgo` and `make fmt-check` still pass.

## Red run

Go 1.27.5 on linux/amd64. Each run is against a stub that compiles.

- Clock: `go test -race -count=1 ./internal/clock`, with clocks that never fire. All 30 subtests of `TestClock`
  and `TestManual` fail on their assertions. For example
  `TestManual/should_return_set_time_when_manual_clock_is_read`:
  `Now() = 0001-01-01 00:00:00 +0000 UTC, want 2026-03-01 12:00:00 +0000 UTC`, and
  `TestClock/manual/should_tick_once_per_interval_when_advanced_by_several_intervals`: `got 0 ticks, want 3: []`.
- Scan: `go test -race -count=1 -v -run TestRealClockScan ./internal/clock`, with a scan that finds nothing. The
  six `should_report_...` cases that expect a use and `should_fail_when_a_file_does_not_parse` fail, for example
  `uses = [], want ["cmd/a/a.go:5: time.Now"]`. The seven cases that expect nothing, and the scan of the
  repository, pass on this stub; "Rules broken on purpose" shows that they can fail.
- Tiers, before the move: `go test -list . ./cmd/... ./internal/cli` lists `TestBinary` and
  `TestPanicInARealProcess`, and `go list -f '{{.TestImports}}' ./...` shows `os/exec` for both packages.
- Makefile, before the change: `make -n test-unit` and `make -n test-integration` stop with
  `No rule to make target`, and `make -n vet` lists `go vet ./...` only. That command exits 0 on a tagged file with
  a wrong `Printf` verb.

## Green run

- Clock and scan: the same commands pass, 30 and 15 subtests (31 and 18 after the review). `go test -race -count=300 ./internal/clock` passed
  before the scan was added. Statement coverage of `internal/clock` is 100%.
- Tiers: without the tag neither test is listed and no package has `os/exec` in its test imports. With
  `-tags=integration` both are listed, and
  `go test -race -count=1 -tags=integration -v -run 'TestBinary|TestPanicInARealProcess' ./...` passes with their
  12 and 1 subtests, none skipped. The bodies of the tests did not change.
- Makefile: `make -n test` prints `go vet ./...`, `go vet -tags=integration ./...`, `go test -race ./...`,
  `go test -race -tags=integration ./...`, in that order. In a copy with the wrong `Printf` verb, `make vet` fails and
  names the file and line.
- Planted call, in a copy: `make test-unit` fails with
  `internal/cli/zz_planted.go:6: time.Now: take the time from a clock.Clock instead`. It also fails when the file or
  its directory is new and the last result was cached.

## Rules broken on purpose

A script outside the repository broke one rule at a time in a copy: 15 in the clocks and 16 in the scan, among them
each exemption and each of the nine names. A test failed for all 31, and the unchanged control passed.

## Checks

All exit 0 in the worktree: `gofmt -l cmd internal` (prints nothing; there is no `tools` yet), `go vet ./...`,
`go build ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`, `make fmt-check`,
`make vet`, `make test-unit`, `make test-integration`, `make test`, `make test-nocgo`, every command in
`docs/testing.md`, and `go test -race -count=20 -tags=integration ./...`. The slowest unit test takes 0.02 s under the
race detector.

`synctest.Wait` was tried with a goroutine that waits on a mutex and with one that waits on a socket: it hung until
the test timed out in both cases.

Not checked: macOS, and any make other than GNU Make 4.4.1.

## Deviations

From the card, on the word of the orchestrator's note:

- The scan bans nine functions, where the card has two. The test is therefore named
  `should_report_file_and_line_when_a_non_test_file_calls_a_clock_function`.
- The two process tests move behind the tag, which the card leaves out of scope. `docs/testing.md` has no list of
  exceptions, because none is left.

Choices of this task:

- `make test-nocgo` has `-tags=integration`. The plan gives it as `CGO_ENABLED=0 go test ./...`, but after the move
  that command would no longer run the two process tests with cgo off, as it did before.
- `Timer.Stop` returns true, and takes the time back, when the timer has fired but nobody has read it. The card says
  "whether it stopped the timer before it fired". The timers of the `time` package do what is implemented here, and
  the same tests run on both clocks to keep them alike.
- The scan leaves out one file, `internal/clock/clock.go`, and not the whole package. It reports a use without a call
  (`now: time.Now`) and a dot import of `time` as well.
- Moving the clock from its own step function panics.

Size: 256 lines of production Go with comments (155 without comments and blank lines). Not counted toward the
limit: 687 lines of new test code and 84 of Markdown.

## Assumptions

None is confirmed by the owner.

- The scan of the repository is in the unit tier although it reads the source files. It takes about 10 ms.

## Proposed edit to AGENTS.md

Not made here: changing that file needs an explicit request. `make test-unit` and `make test-integration` now work
from the repository root, and `make test` runs both after `go vet`.

## Review

An independent reviewer read the branch at `6a59ec7`. All three findings are gaps in the tests: the clock and the
scan were right and did not change. So there is no failing run against the delivered code. Instead each rule was
broken in a copy of the tree, once with the tests of `6a59ec7` (all pass, which reproduces the finding) and once
with the new tests (the named test fails). `go test -race -count=1 ./internal/clock` ran in each copy.

| Finding | Severity | Action | Evidence |
| --- | --- | --- | --- |
| R-1: no test has an import before `time` | IMPORTANT | Fixed | Broken: the import loop stops at the first other import, or keeps only the last import. `should_report_the_call_when_time_is_between_other_imports` fails: `uses = [], want ["a.go:10: time.Now"]`. |
| R-2: read errors, and a `clock.go` in another package | NIT | Fixed | Broken: the walk error or the read error is dropped. `should_fail_when_a_file_or_directory_cannot_be_read` fails: `internal/a: error = <nil>, want permission denied`, and the same for `internal/a/a.go`. Broken: the exemption goes by base name. `should_report_the_call_when_another_package_has_a_file_named_like_the_system_clock` fails. |
| R-3: no test moves the manual clock by zero | NIT | Fixed | Broken: `!target.After(m.now)` for `target.Before(m.now)`. `should_keep_its_time_when_manual_clock_is_moved_by_zero` fails: `clock: the manual clock was moved backwards`. |

After the fixes the commands under "Checks" exit 0 again, and so does `make build`. The 31 rules of "Rules broken on
purpose" are still all noticed.

An independent verifier then passed the task and reported three minor points, closed in one more commit:

| Point | Action | Evidence |
| --- | --- | --- |
| No test pins that a timer with a duration of zero or less fires only once | Fixed | Broken in a copy: `newWaiter` without its `return w` keeps such a timer armed. `should_fire_only_once_when_timer_duration_is_zero_or_less` fails: `channel holds 2026-03-01 12:00:00 +0000 UTC, want nothing`. It passes on the delivered code. |
| The testing guide did not say when to call `synctest.Wait()` before `Advance` | Fixed | `docs/testing.md`, the list under the bubble rule. |
| Two delivered test names differ from the card and the outline and were not listed | Recorded | The outline's `should_fire_timer_when_manual_clock_advances_past_deadline` is `TestClock/manual/should_fire_timer_when_clock_advances_past_deadline`, which also runs on the system clock. The card's `should_find_no_real_clock_call_when_the_repository_tree_is_scanned` is `TestRealClockScan/should_find_no_real_clock_use_when_the_repository_is_scanned`. The acceptance table of M0-41 uses the delivered names. |

## Resuming From Here

- Last verified state: 2026-12-26, branch `feat/clock`, on top of `7fccc5d`, with the review fixes. The checks ran
  on the committed test code; only this file changed after them. Nothing is pushed.
- Open decisions: none that block this task.
- Notes for later tasks:
  - The scan does not see `context.WithTimeout` and `context.WithDeadline`, which run on the real clock.
  - `Timer` has no `Reset`. The first caller that needs one adds it to both clocks and to `clockTests`.
  - CI has to run `make vet` and `make test`: the bare `go vet ./...` and `go test ./...` skip the integration tier.
- Next action: verification of the branch, then the merge into `develop`.
