# ADR-0012: Test architecture

- Date: 2026-12-26
- Status: Accepted
- Deciders: Repository owner, at gate M0-18 (decision D-03 of the V1 plan for the test tools)

## Context

The product spec has one test command, `go test -race ./...`, plus "frontend tests", and six groups of required tests
([`signalbox-spec.md`](../../signalbox-spec.md), lines 508 to 516). The repository rules ask for more: a test that fails
first, unit tests under 100 ms with slow tests in a suite of their own, about 80 percent line coverage, and a test for
every acceptance criterion (Engineering Playbook 3.1 and 3.2). Findings V4-06 and V4-03 of the spec review add:

- Time rules, such as stale after 5 minutes, need a clock that a test controls.
- Tests that run git or `gh` depend on the developer's configuration and credentials unless they are isolated.
- A build tag that separates tiers changes what the bare command covers.
- A simulated DOM cannot show layout, focus or a dialog, and needs four more packages.

Part of this exists since M0-03: `internal/clock`, the build tag `integration`, the Makefile targets and
[`docs/testing.md`](../testing.md).

## Decision

1. **Three tiers**, divided by isolation. Unit: inside the test process, under 100 ms each. Integration: temporary files,
   real git, real SQLite files, a daemon in the test process, the built binary; marked by the build tag `integration`.
   End to end: Playwright on Chromium against the built binary in simulate mode.
2. **`make test` is the required Go command**, in place of the bare one of the product spec: vet, unit and integration,
   under the race detector. `make vet` runs with and without the tag. `make test-nocgo` runs both tiers with cgo off,
   which is what ships. CI calls these targets. A bare `go vet ./...` or `go test ./...` skips the integration tier and
   does not say so; only the job `fresh-clone` uses them, on purpose.
3. **Time comes from `internal/clock`.** A source scan in the unit tier fails when a non-test file uses a clock function of
   the `time` package elsewhere. The scan does not see `context.WithTimeout` and `context.WithDeadline`, which run on the
   real clock. No test sleeps on the real clock.
4. **Concurrency tests use `testing/synctest`, with one exception:** not where a goroutine waits on a mutex, a socket, a
   subprocess or a file. `synctest.Wait` hangs on some of these and cannot see the others. Such a test is an ordinary test
   under the race detector that joins its goroutines.
5. **Fixtures are hermetic.** Git fixtures are built by real git with an isolated configuration and a fixed identity. `gh`
   is a fake program on a temporary `PATH`, and the token variables are cleared (both M1-13). Golden files are written by
   Go tests, only with `-update`, and the TypeScript tests read the same files. Recordings of Claude Code are made by a
   person and never written by hand.
6. **Web tests have two layers.** Vitest in a Node environment tests logic in `.ts` files. Playwright tests everything that
   is rendered. There are no component tests in a simulated DOM.
7. **Two coverage gates of 80 percent.** Go statements, without `cmd/`, `tools/` and generated code; `internal/tools/`
   counts. Lines of web logic, without React component files. In both, a file that no test loads counts as uncovered. The
   commands are in
   [`tasks/foundation-ci/spec.md`](../../tasks/foundation-ci/spec.md#9-coverage), section 9.
8. **Every acceptance criterion has a row in `docs/acceptance.md`** that names its test. A test checks that the named test
   exists. A criterion that only a hosted job or a person can prove has a marker (section 10 there).
9. **Red, then green.** A stub that compiles comes first, so that the test fails on its assertion. Both runs are recorded in
   `tasks/<task-id>/todo.md`. No test is weakened, skipped or repeated until it passes.

The rules for writing a test are in `docs/testing.md` and are not repeated here.

## Consequences

Easier: the unit tier is fast and needs only Go and a C compiler. A test of a 15-minute rule takes milliseconds. One
command decides whether a branch is ready.

Harder:

- Whoever types `go test ./...` runs less than CI does.
- `make test` runs the unit tests twice, because the tag adds files and removes none. `make cover` runs them once more.
- Rendered behavior is tested only in a browser. That is slower, and it is outside the coverage figure: logic that is
  put into a `.tsx` file is not counted, and a reviewer has to notice it.
- `web/e2e/` is not type-checked while `@types/node` is not approved
  ([ADR-0013](0013-package-manager-node-policy-and-frontend-stack.md)).
- Only Chromium is tested.

Unverified: that Playwright starts Chromium on the Arch-based developer machine (M0-40), and the report format of the web
coverage provider (M0-41).

## Alternatives

- **One tier and the bare command of the product spec.** Rejected: tests that start processes would slow every run, and the
  100 ms rule could not be kept.
- **`testing.Short()` or an environment variable instead of a build tag.** Rejected: a skipped test still counts as passed in
  the summary. The tag has a cost of the same kind, which decision 2 answers with the Makefile targets.
- **`testing/synctest` alone, without a clock of our own.** Rejected: it does not work across sockets, subprocesses and files,
  and the simulator needs a clock that a person can move.
- **jsdom and Testing Library, or Vitest in browser mode** (finding V4-03). More packages to approve. The first cannot test
  layout or focus, and the second repeats what Playwright does. Option (d) of D-03 adds the first.
- **No coverage gate, or a gate for each package.** Rejected: the playbook names a floor of 80 percent; a gate for each
  package would fail on small packages for one line. The tool prints the figures for each package, so a low one is seen.
