# Testing

How the tests of this repository are divided, how they deal with time, and how to record that a test failed
before it passed. Run every command from the repository root.

## Tiers

| Tier | What belongs there | How it is marked | Command |
|---|---|---|---|
| Unit | Logic inside the test process. No subprocess, no socket, no temporary file; the tests of the [golden files](#golden-files) and of the [generated types](#generated-types) are the two exceptions. Each test takes less than 100 ms. | No mark | `make test-unit` |
| Integration | Temporary files, real git, real SQLite files, a daemon inside the test process, the built binary. | The `integration` build tag | `make test-integration` |
| End to end | A browser (Playwright) against the built binary in simulate mode. | Lives with the web code | `make e2e`, which does not exist yet: task M0-40 adds it |

`make test` is the check to run before a commit: `go vet`, then the unit and the integration tier, both under
the race detector. A bare `go test ./...` runs the unit tier only.

- The first line of an integration test file is `//go:build integration`, and its name ends in
  `_integration_test.go`. The tag decides; the name is for the reader.
  [`binary_integration_test.go`](../cmd/signalbox/binary_integration_test.go) is an example.
- The tag adds files and removes none, so `make test-integration` runs the unit tests too. To run one
  integration test: `go test -race -tags=integration -run '^TestBinary$' ./cmd/signalbox`.
- `go vet` and `go test` say nothing about a file that a build tag leaves out. Use `make vet`, which covers both
  tiers, or pass `-tags=integration`.
- `make test-nocgo` runs both tiers with cgo off, which is how the product is built.
- A test that starts a daemon uses port 0 and a temporary data directory. No test uses port 4310,
  `~/.signalbox` or a real `~/.claude`.

## Git fixtures

A test that needs a git repository builds it with [`gitfix.New(t)`](../internal/testutil/gitfix/gitfix.go), in the
integration tier. It is real git in the temporary directory of the test, with a fixed environment, author and
date, so your own git configuration has no effect and the same steps give the same commit ids.

- Compare a commit id with the one that `Commit` returned or with a second build, never with a literal id. A later
  git can give other ids.
- Without git on the `PATH` such a test fails. It is never skipped.
- The tests that build git fixtures expect `TMPDIR`, when it is set, to be an absolute path.

## GitHub CLI

A test of code that runs `gh` calls [`fakegh.New(t)`](../internal/testutil/fakegh/fakegh.go) first, in the integration
tier. The `PATH` then holds only a fake `gh`, and the test cannot reach the network or your own login. Never start
the real `gh` in a test.

- The fake gives a healthy answer to each command of section 6.3 of the
  [collectors spec](../tasks/collectors/spec.md). `Answer` replaces one, `Calls` returns what was called, and
  `Remove` takes the program away.
- A call that breaks a rule fails the test, even when the code under test drops the error. The fake refuses every
  command, flag and JSON field that section 6.3 does not have. It refuses a `gh pr` call without exactly one repository
  with host, owner and name, a `gh api` or `gh auth` call without exactly one `--hostname=`, a probe without
  `--no-refresh`, a placeholder such as `{owner}`, a query with a mutation, a value that begins with `@` and that `gh api`
  would read from a file, and any call with a token variable.
- The fake does not judge the values of the other flags, such as `--limit=0`. Compare the arguments in `Calls` for them.
- The `PATH` holds no git either. Build the git fixture before the call of `fakegh.New`, and give the code under
  test a path of git that was found before it.
- The canned answers are written by hand. Do not put a recording of a real answer there: it can hold a private
  name or a token.
- Only `internal/collectors/ghrun` may start `gh`. A [scan of the source](../internal/collectors/ghrun/scan_test.go)
  fails, with file and line, when other code that is not a test does. It also reports a parameter, field or variable of
  the type `proc.Tool` and another name for `proc.Spec`, because a third package could name `gh` there. The comment of
  [`CallSites`](../internal/testutil/toolscan/toolscan.go) lists what it does not see.

## Time

- Code takes a [`clock.Clock`](../internal/clock/clock.go). The program passes `clock.System()`.
- A [scan of the source](../internal/clock/scan_test.go) in the unit tier fails, with file and line, when a
  non-test file outside the system clock uses `time.Now`, `Since`, `Until`, `Sleep`, `After`, `AfterFunc`,
  `Tick`, `NewTimer` or `NewTicker`. It does not see `context.WithTimeout` and `context.WithDeadline`, which
  run on the real clock as well.
- No test sleeps on the real clock. The scan leaves test files out, so a reviewer has to look for this.

A test of code that only reads the time passes a [`clock.Manual`](../internal/clock/manual.go) and moves it with
`Set` or `Advance`.

A test of goroutines that wait on the time, or on each other, runs in a `testing/synctest` bubble:

- Create the manual clock inside the bubble and call `OnStep(synctest.Wait)` on it. The goroutines then handle
  each deadline before the clock moves on, and one `Advance` over three intervals delivers three ticks.
  `testEveryTick` in [`clock_test.go`](../internal/clock/clock_test.go) shows this.
- Call `synctest.Wait()` before `Advance` when a goroutine the test has just started arms its own timer or
  ticker. Until that goroutine has run, its timer does not exist, and the move passes it by.
- Move the clock from one goroutine at a time.
- Inside a bubble, do not call `t.Run`, `t.Parallel` or `t.Deadline`. Open the bubble inside the named subtest.

Do not use a bubble when a goroutine waits on a mutex, a socket, a subprocess or a file. `synctest.Wait` hangs on
some of these, because such a goroutine never counts as blocked, and it cannot see the others. Write an ordinary
test instead, which the race detector covers like any other, and have it wait for its goroutines to end before it
returns, for example with a `sync.WaitGroup`. A mutex that is only held for a moment, as in `clock.Manual`, does
no harm in a bubble.

## Red, then green

For each new behavior:

1. Write a stub that compiles.
2. Write the test, named `should_<result>_when_<condition>`, and run it. It has to fail on its assertion. A
   compile error does not count, because it says nothing about the assertion.
3. Implement, and run the same command again.

For a bug fix, the first run is the reproduction of the bug. For a refactor, run the same check before and after.

Record both runs in `tasks/<task-id>/todo.md`: the command, the names of the failing tests with one key line of
their output, and the same command passing. A test that says "nothing happens" also passes on an empty stub. Show
that it can fail by breaking the code in a scratch copy, and record that.

Never delete, skip or weaken a test to get a pass, and never run a flaky test again until it passes.

## Golden files

A golden file is written by the Go test that reads it, and only when that test runs with the `-update` flag. A
change to one needs a reason in the pull request.

`internal/domain/testdata/golden` holds the JSON of the wire types, one file for each sample in the registry of
`internal/domain`. The tests of the TypeScript code are to read the same files. After a change of a type or a sample,
write them again and read the difference:

```sh
go test ./internal/domain/ -update
git diff internal/domain/testdata/golden
```

`-update` deletes no file. When a type or a sample goes, a test names the file that is left over; remove it by hand.
These tests are in the unit tier although they read the files of their package. Two tests of the checks also write to a
temporary directory: the one for the comparison with a file, and the one for the search for files left over.

## Generated types

`web/src/types/api.ts` holds the wire types in TypeScript. The program [`gents`](../internal/tools/gents/main.go)
writes it from the registry of `internal/domain`, and nobody edits it by hand. After a change of a type, write it again
and read the difference:

```sh
make gen
git diff web/src/types/api.ts
```

`make gen-check` fails when the file is not what `make gen` would write, and so does a test of the unit tier. Neither
needs Node. When `make gen` is killed, it can leave a file `web/src/types/.api.ts.*.tmp`, which git ignores and you can
delete. The tests of `gents` are in the unit tier although they write to temporary directories; only the one that builds
the program is an integration test.

## Coverage

Go coverage profiles go under `/coverage/`, which git ignores:

```sh
mkdir -p coverage
go test -tags=integration -coverprofile=coverage/go.out ./...
go tool cover -func=coverage/go.out
```
