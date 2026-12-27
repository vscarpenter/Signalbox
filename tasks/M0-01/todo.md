# M0-01 · Create the Go module and the CLI skeleton

Risk: routine. A new module that uses the standard library only. It stores nothing, opens no network
listener, adds no third-party dependency, and nothing has been released whose interface could break.
Reassessed after the review fixes: still routine. They add one signal registration in `main`, two small
helpers in `internal/cli`, and tests. The scope did not grow.

Branch: `feat/cli-skeleton`, created from `main` at `46673dd`.
Baseline: no Go code, no manifest and no CI. `git status` showed only the untracked agent setup
(`AGENTS.md`, `CLAUDE.md`, `.claude/`), which this task does not touch.

This file stands alone. The V1 plan and the review of the product spec that this task came out of were not
in the repository when the review fixes were made (2026-12-26). So each reason is written out here, and no
task document other than this one is cited.

## Goal

`go build ./cmd/signalbox` produces a binary whose `version` and `help` commands work. The command layer has
the exit-code discipline that the Claude Code hook path will rely on later. Claude Code reads exit status 2
from a hook as "block", and 2 is what Go picks when it is left alone: the flag package for a bad flag, and
the runtime for a panic. A crash or a mistyped flag in a hook would then block a tool call that nobody
decided to block. So no command exits by itself. Each returns a code, `cli.Run` reduces it to 0 or 1, and
`main` holds the only `os.Exit`.

Go code cannot cover every case. See "Limits of the exit-status rule".

## Scope

- `go.mod`, written by hand, with three directives:
  - `module github.com/vscarpenter/Signalbox`.
  - `go 1.27.0`. `go mod init` would write `go 1.27.5`, the patch level of the machine it ran on, and that
    line turns away every older 1.27 toolchain. The choice of 1.27 itself is under Assumptions.
  - `ignore ./web/node_modules`. Without it the pattern `./...` walks into that directory once the frontend
    is installed. npm packages can ship Go source, and `go vet ./...` and `go test ./...` would try to build
    it.
- `cmd/signalbox/main.go`: the only `os.Exit` call in the module.
- `internal/cli`: `Run(args, stdout, stderr) int`, the command table, `version`, `help`, usage errors,
  panic recovery.
- `internal/buildinfo`: the version string, settable at link time.
- `.gitignore`: the binary that the documented build command leaves in the repository root.

Out of scope, and left to later tasks. No document in the repository lists those tasks yet, so the work is
named here:

- The other commands: `serve`, `hook`, `init-claude`, `repo` and `status`.
- The Makefile, the CI workflows and the remaining ignore entries.
- The embedded UI.
- The source-scan test that bans `os.Exit` and `log.Fatal` in the hook packages. It belongs with the hook
  entry point, which does not exist yet.

## Plan

- [x] `go.mod` with the three lines above
- [x] Tests first, watched failing on their assertions against a stub `Run`
- [x] `internal/cli`: dispatch with `flag.ContinueOnError`, `version`, `help`, usage errors, panic recovery
- [x] `internal/buildinfo`: `Version`, default `dev`, set with `-ldflags -X`
- [x] `cmd/signalbox/main.go`
- [x] Built-binary test: real exit codes, and the link-time version
- [x] `.gitignore` entry for `/signalbox`
- [x] Checks: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -race ./...`, `CGO_ENABLED=0 go build`
- [x] Independent review; findings fixed or answered
- [x] Independent verification: pass (see "Verification")
- [x] Staged diff inspected; commit on the task branch

## Acceptance criteria

Criteria 2, 5 and 7 were made more exact during the review. The Review section quotes the old wording.

1. `signalbox version` prints `signalbox <version>` and a newline on stdout and exits 0. The version is `dev`
   unless set at link time.
2. `signalbox help`, `signalbox -h` and `signalbox --help` print the usage text on stdout and exit 0. After a
   leading `-h` or `--help` the other arguments are not read.
3. `signalbox` with no arguments prints the usage text on stderr and exits 1.
4. An unknown command prints an error naming it on stderr, prints nothing on stdout, and exits 1.
5. An unknown flag or an unexpected argument to a command prints a one-line error on stderr and exits 1.
   `signalbox version -h` prints that command's help on stdout and exits 0. Arguments are read from left to
   right, and the first request for help or the first error decides: `signalbox version -h --bogus` prints
   the help and exits 0, and `signalbox version --bogus -h` exits 1.
6. A panic inside a command becomes one line on stderr without a stack trace, and exit 1.
7. No argument list makes the binary exit with status 2. The environment still can: see "Limits of the
   exit-status rule".
8. `go build ./...`, `go vet ./...`, `go test ./...` and `go test -race ./...` pass from the repository root,
   `gofmt -l .` prints nothing, and `CGO_ENABLED=0 go build ./cmd/signalbox` succeeds.

## Assumptions

Each is cheap to change now. The owner has confirmed none of them, so each goes into the pull request
description.

- Module path `github.com/vscarpenter/Signalbox`, matching the repository.
- Minimum Go version 1.27.0. This narrows the product spec, which says "Go 1.23+" (`signalbox-spec.md`,
  line 31). `AGENTS.md` repeats that figure for its candidate commands. The reasons for 1.27:
  - Go maintains its two newest releases only, so 1.23 no longer gets fixes.
  - The review of the spec that came before this task reported that the current release of the SQLite
    driver the spec names, `modernc.org/sqlite`, declares `go 1.26.0`, and a module cannot declare less than
    its dependencies do. This task has no network access and adds no dependency, so that was not checked
    again here.
  - The same review counted on `encoding/json/v2` and `uuid` from the standard library. Both are in the
    installed Go 1.27.5 (`go list std`).
  - What it costs a contributor with an older Go: from Go 1.21 on, the `go` command fetches the 1.27
    toolchain by itself. With `GOTOOLCHAIN=local` it refuses instead (`go.mod requires go >= 1.27.0`). That
    wording was checked on the installed toolchain against a newer `go.mod`, not on an older toolchain.
  - The spec line and `AGENTS.md` still say 1.23. Changing either needs the owner.
- Exit codes: 0 for success and 1 for every failure, including usage errors. 2 is reserved and never returned.

## Limits of the exit-status rule

The hook task and the `init-claude` task must know these. This file stays in the repository as the record of
the task, and the list also goes into the pull request description. Each case was reproduced on the binary
built with `CGO_ENABLED=0`.

A fatal error of the Go runtime ends the process with status 2 and a runtime trace, and `recover` does not
catch one. The five below strike before `main` starts, so no code in this module runs at all:

| Trigger | The runtime's message on stderr |
|---|---|
| `GOMEMLIMIT=garbage` | `fatal error: malformed GOMEMLIMIT` |
| `GODEBUG=cgocheck=2` | `fatal error: cgocheck > 1 mode is no longer supported at runtime` |
| A process limit that refuses a new thread (`ulimit -u 1`) | `runtime: failed to create new OS thread`, then `fatal error: newosproc` |
| Stdout closed and no file descriptor left (`ulimit -n 0`) | `fatal error: cannot open standard fds` |
| Too little address space (`ulimit -v 100000`) | `fatal error: failed to reserve page summary memory` |

Three more limits:

- `SIGQUIT` makes the runtime print every goroutine and exit with status 2. Unlike a fatal error, this one
  is within reach of code: a program that asks for the signal with `signal.Notify`, as `main` does for
  SIGPIPE, gets no dump. But the dump is how a hung Go process is examined, so the hook task should decide.
- The `recover` in `run` covers only the goroutine that calls it. A command that starts another goroutine
  has to recover there as well.
- Some variables change the output and not the status: `GODEBUG=inittrace=1` adds lines on stderr and the
  binary still exits 0.

Signalbox answers a gated tool call with a JSON decision on stdout (`signalbox-spec.md`, section 4.1), so it
does not need status 2 itself, and the same section makes fail-open the default. The hook and `init-claude`
tasks therefore have to decide how a stray 2 from the runtime is made harmless, for example in the command
line that `init-claude` registers.

## Red and green evidence

All commands were run from the repository root with Go 1.27.5 on linux/amd64. Work in a copy of the module
is marked as such. The copies and the built binaries are under
`/tmp/claude-1000/s/785748654726/scratchpad/impl/M0-01`, a temporary directory outside the repository that
a reboot may clear. `<scratch>` below stands for a directory in it. The scripts of the review fixes are in
its `fix` directory.

### First round, red: the tests against a stub

The stub `internal/cli` compiled: it had the constants, the `command` struct, and `Run` and `run` that
returned -1 and wrote nothing.

Command: `go test ./... -count=1`. Exit status 1. Every test failed on its assertions; there was no compile
error.

- `TestRun` in `internal/cli`: all 19 subtests failed.
- `TestBinary` in `cmd/signalbox`: all 7 subtests failed. The stub's -1 reaches the shell as status 255.

Representative lines:

```text
--- FAIL: TestRun/should_print_the_version_on_stdout_and_exit_0_when_the_command_is_version (0.00s)
    cli_test.go:196: exit code = -1, want 0
    cli_test.go:199: stdout = "", want "signalbox dev\n"
--- FAIL: TestRun/should_print_one_line_on_stderr_and_exit_1_when_a_command_panics (0.00s)
    cli_test.go:196: exit code = -1, want 1
    cli_test.go:202: stderr = "", want "signalbox: internal error: kaboom\n"
--- FAIL: TestBinary/should_exit_1_and_write_to_stderr_only_when_a_command_gets_an_unknown_flag (0.00s)
    main_test.go:78: exit code = 255, want 1
    main_test.go:84: stderr = "", want output: true
```

Three assertions were added after the first green run, because a check of the tests showed two gaps (see
"First round: the tests against mutants" below). The first version could not see a second message from the
flag package: that package writes to the real `os.Stderr`, not to the buffer a test passes to `Run`. A
comment in `cli_test.go` said the opposite and was corrected. And it printed the usage text of the real
table only, so a hard-coded list of commands or column width would have passed. No assertion was removed or
loosened. The additions:

- `TestRun/should_list_each_command_of_the_table_in_one_column_when_usage_is_printed`
- `TestBinary/should_exit_0_and_write_to_stdout_only_when_a_command_gets_-h`
- `TestBinary/should_print_one_error_line_and_no_more_when_a_command_gets_an_unknown_flag`

The first-round test files were then run against the same stub, in a copy of the module:
`go test ./... -count=1` exits 1, and all 20 `TestRun` subtests and all 9 `TestBinary` subtests fail on their
assertions.

### First round, green: the checks against the implementation

Each command, on the first-round files. "After the review, green" below has the same checks on the files
as they are now.

- `gofmt -l .`: printed nothing.
- `go vet ./...`: no findings, exit 0.
- `go test ./... -count=1`: `ok` for `cmd/signalbox` and `internal/cli`; `internal/buildinfo` has no test
  files. With `-v`: 20 `TestRun` subtests and 9 `TestBinary` subtests pass, none fails or is skipped.
- `go test -race ./... -count=1`: `ok` for both packages.
- `go test -short ./... -count=1`: `ok` for both packages; `TestBinary` is skipped.
- `CGO_ENABLED=0 go build -o <scratch>/signalbox ./cmd/signalbox`: exit 0. The binary is statically linked
  and prints `signalbox dev`.
- `go list ./...`: `cmd/signalbox`, `internal/buildinfo` and `internal/cli`, each under the module path.
- `go mod tidy -diff`: printed no diff.
- `go build ./...`: exit 0.

Further checks of the first round, none of which left a file in the repository:

- Coverage: `go test ./internal/cli -count=1 -cover` reported 100.0% of statements.
- Probe: the scratch binary was run with 39 argument lists, among them none, unknown commands and flags,
  malformed flags such as `-=x` and `---x`, `-`, `--`, an empty argument, arguments with a newline and with an
  escape character, and a 5000-character argument. 13 exited 0 and 26 exited 1; none exited with another
  status. The probe looked at the statuses only. The review found what it missed: see R1-04.
- A write error on stdout: `signalbox version > /dev/full` prints
  `signalbox: cannot write to stdout: write /dev/stdout: no space left on device` on stderr and exits 1.
- Function shape, measured from the syntax tree: the longest function was `TestRun` at 38 lines, and no
  function nested deeper than 3 levels.
- The only `os.Exit` call was in `cmd/signalbox/main.go`. There was no `log.Fatal`, no use of the global
  flag set, and no import from outside the standard library and this module.
- `go.mod`: in a copy of the module, a package under `web/node_modules` is left out of `go list ./...` with
  the `ignore` line and listed without it.

### First round: the tests against mutants

To check that the tests notice a missing behaviour, 24 single changes were made one at a time to a copy of
the module, and `go test ./... -count=1` was run on each. All 24 made it fail. Among them: no `recover`;
`flag.ExitOnError`; the flag package's output not discarded; `ExitFailure = 2`; usage for no arguments on
stdout with exit 0; the unknown-command error on stdout; positional arguments accepted; a hard-coded
version; a hard-coded column width in the usage text; a failed stdout write that still exits 0; and `main`
swapping the two streams, passing the program name as an argument, or dropping the exit code.

With `-short`, 5 of the 24 are not noticed, because only the built binary shows them: the flag package's
output not discarded, the hard-coded version, and the three changes to `main`. `go test -short` is a quick
loop; `go test ./...` is the check.

### After the review, red

Before anything was edited, `gofmt -l .`, `go vet ./...`, `go test ./... -count=1`,
`go test -race ./... -count=1` and `go mod tidy -diff` all passed on the first-round files.

The tests were changed first. Command: `go test ./... -count=1`, on the new tests and the first-round code.
Exit status 1. With `-v`: 33 of the 37 `TestRun` subtests pass and 4 fail, 10 of the 12 `TestBinary`
subtests pass and 2 fail, and the one `TestPanicInARealProcess` subtest passes. Each of the six failures is
a behaviour defect that the review found:

```text
--- FAIL: TestBinary/should_report_on_stderr_and_exit_1_when_stdout_is_a_broken_pipe (0.00s)
    main_test.go:152: exit code = -1, want 1
    main_test.go:156: stderr = "", want "signalbox: cannot write to stdout: write /dev/stdout: broken pipe\n"
--- FAIL: TestBinary/should_exit_1_and_leave_stdout_empty_when_stderr_is_a_broken_pipe (0.00s)
    main_test.go:167: exit code = -1, want 1
--- FAIL: TestRun/should_show_control_characters_as_escapes_and_exit_1_when_an_unknown_flag_holds_them (0.00s)
    cli_test.go:386: stderr = "signalbox version: flag provided but not defined: -a\nb\x1b[31m\n", want "signalbox version: flag provided but not defined: -a\\nb\\x1b[31m\n"
--- FAIL: TestRun/should_show_a_newline_as_an_escape_and_exit_1_when_a_malformed_flag_holds_one (0.00s)
    cli_test.go:386: stderr = "signalbox help: bad flag syntax: ---\nx\n", want "signalbox help: bad flag syntax: ---\\nx\n"
--- FAIL: TestRun/should_exit_1_when_a_command_returns_2 (0.00s)
    cli_test.go:380: exit code = 2, want 1
--- FAIL: TestRun/should_exit_1_when_a_command_returns_256 (0.00s)
    cli_test.go:380: exit code = 256, want 1
```

An exit code of -1 is how Go reports a process that a signal ended. The final test files give the same six
failures against a copy of the first-round code.

The other 15 new subtests pass on the first-round code. They close test gaps: the behaviour was right, and
no test held it. For a gap, the red run is a change to the code that the old suite let through. Each of the
16 changes below was made alone in a copy of the module. All 16 passed the first-round suite. Each one fails
the suite as it is now, in the subtest named.

| Change to the code | Finding | Subtest that now fails |
|---|---|---|
| Command names matched without regard to case | R3-03 | `TestRun/..._when_the_name_differs_only_in_case` |
| A name that only begins with a command name is accepted | R3-03 | `TestRun/..._when_the_name_only_begins_with_a_command_name` |
| `-help` as the first argument asks for help | R3-03, R2-04 | `TestRun/..._when_the_first_argument_is_-help` |
| `--h` as the first argument asks for help | R2-04 | `TestRun/..._when_the_first_argument_is_--h` |
| Unknown command echoed without escaping | R3-05 | `TestRun/..._when_the_unknown_command_holds_one` |
| Unexpected argument echoed without escaping | R3-05 | `TestRun/..._when_an_argument_holds_one` |
| Two or more positional arguments accepted | R3-02 | `TestRun/..._when_version_gets_two_arguments` |
| Arguments after a leading `-h` rejected | R2-04 | `TestRun/..._when_an_unknown_flag_follows_a_leading_-h` |
| `-h` wins even after an earlier error | R1-03 | `TestRun/..._when_an_unknown_flag_comes_before_-h` |
| Arguments after the `-h` of a command rejected | R1-03 | `TestRun/..._when_an_unknown_flag_follows_-h` |
| `help` ignores a failed stdout write | R2-05, R3-04 | `TestRun/..._when_stdout_cannot_be_written_by_help` |
| A leading `-h` ignores a failed stdout write | R2-05, R3-04 | `TestRun/..._when_stdout_cannot_be_written_by_a_leading_-h` |
| Command help ignores a failed stdout write | R3-04 | `TestRun/..._when_stdout_cannot_be_written_by_version_-h` |
| `debug.PrintStack()` in the recover handler | R3-01 | `TestPanicInARealProcess/should_print_one_line_...` |
| `log.Printf` with the stack in the recover handler | R3-01 | `TestPanicInARealProcess/should_print_one_line_...` |
| A stray `println` before the unknown-command error | R3-06 | `TestBinary/should_print_two_error_lines_and_no_more_...` |

### After the review, green

Each command, on the files as they are now:

- `gofmt -l .`: printed nothing.
- `go vet ./...`: no findings, exit 0.
- `go test ./... -count=1`: `ok` for `cmd/signalbox` and `internal/cli`; `internal/buildinfo` has no test
  files. With `-v`: 37 `TestRun` subtests, 12 `TestBinary` subtests and 1 `TestPanicInARealProcess` subtest
  pass, none fails or is skipped.
- `go test -race ./... -count=1`: `ok` for both packages.
- `go mod tidy -diff`: printed no diff.
- `go test -short ./... -count=1`: `ok` for both packages; `TestBinary` is skipped, and with it the
  broken-pipe cases and the texts of the built binary.
- `go build ./...`: exit 0. `go list ./...`: the same three packages.
- `CGO_ENABLED=0 go build -o <scratch>/signalbox-after ./cmd/signalbox`: exit 0, statically linked.
- `CGO_ENABLED=0` builds and `go vet ./...` for linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64, the
  binaries written outside the repository: exit 0 for all four.

Further checks, none of which left a file in the repository:

- Coverage: `go test ./internal/cli -count=1 -cover` reports 100.0% of statements.
- The changes that take a review fix back out, each made alone in a copy: `main` without the SIGPIPE
  registration fails both broken-pipe subtests; a command's return value passed through unchanged, or only
  a returned 2 mapped to 1, fails the two `should_exit_1_when_a_command_returns_...` subtests or the second
  of them; the flag error printed as it is, or folded but not escaped, fails both escape subtests.
- One such change passes: `signal.Ignore` in place of `signal.Notify`. The two differ only in what a child
  process inherits, and nothing in this task starts one. See the notes under "Resuming From Here".
- The 24 changes of the first round still all fail the suite.
- Probe: the binary was run with 75 argument lists, among them newlines, escape characters, bytes that are
  not valid UTF-8, and one argument of 100,000 newlines. Before the fixes and after them, 16 exit 0 and 59
  exit 1, none with another status. Before the fixes, 10 of the 75 put a control character or an extra
  line on stderr. After them, none does.
- Broken pipes: `signalbox help` and `signalbox version` with a stdout whose reader has gone, and
  `signalbox bogus` with such a stderr, ended with shell status 141 (SIGPIPE) and no message before the
  fix. They now exit 1, and the first two print
  `signalbox: cannot write to stdout: write /dev/stdout: broken pipe`. `signalbox version` does the same
  when it is started with SIGPIPE already ignored: status 141 before the fix, exit 1 with that line after.
- Ordinary pipelines, 200 runs each: `signalbox help | head -n 1` and `signalbox help | cat` exit 0 with
  nothing on stderr, before and after. `signalbox help | true` ended with status 141 and no message before;
  it now exits 1 with the line above.
- Cost of the SIGPIPE registration: the binary has 6 OS threads where it had 5, and 300 runs of
  `signalbox version` take about 400 ms with and without it.
- Function shape, measured from the syntax tree: the longest function is `TestBinary` at 35 lines, and no
  function nests deeper than 3 levels. The longest file is `internal/cli/cli_test.go` at 390 lines.
- The only `os.Exit` call is in `cmd/signalbox/main.go`. There is no `log.Fatal`, no `println`, no use of
  the global flag set, and no import from outside the standard library and this module.

### Which test covers which criterion

1. `TestRun/should_print_the_version_...` for the default `dev`;
   `TestBinary/should_print_the_version_set_at_link_time_...` for a version set with `-ldflags -X`.
2. `TestRun/should_print_usage_on_stdout_and_exit_0_...`: one subtest each for `help`, `-h` and `--help`,
   and one for an unknown flag after a leading `-h`.
3. `TestRun/should_print_usage_on_stderr_and_exit_1_when_there_are_no_arguments`.
4. `TestRun/should_name_the_command_on_stderr_...` and the six `should_report_an_unknown_command_...`
   subtests: an unknown flag, an empty argument, a name in another case, a name that only begins with a
   command name, `-help` and `--h`. `TestRun/should_show_a_newline_as_an_escape_..._unknown_command_holds_one`
   for a name with a newline in it. `TestBinary/should_print_two_error_lines_and_no_more_...` for what
   reaches the real stderr.
5. The `TestRun/should_name_the_flag_...`, `should_name_the_argument_...` and
   `should_name_the_first_argument_...` subtests, the four `should_print_the_command_help_..._gets_...`
   subtests, and the two for the order of help and errors. The three `should_show_..._as_escape...`
   subtests with a flag or an argument hold the error to one line.
6. `TestRun/should_print_one_line_on_stderr_and_exit_1_when_a_command_panics` and
   `should_keep_the_report_on_one_line_...`, with a panicking command passed to `run`. At the process
   level, `TestPanicInARealProcess` runs the test binary again as a child, which calls `run` with a
   panicking command and the real streams, and asserts what reached the child's real stderr.
7. Every failing case in both tests asserts exit code 1 as a number, and `TestBinary` asserts it on the
   real process. `TestRun/should_exit_1_when_a_command_returns_2` holds the rule for a command that breaks
   it. See also the probe above.
8. The commands above.

Not one of the eight criteria, and tested all the same: a failed write to stdout
(`TestRun/..._when_stdout_cannot_be_written_by_...`, four subtests) and a broken pipe on stdout or stderr
(the two `TestBinary/..._is_a_broken_pipe` subtests).

## Review

Three independent reviewers read the first-round diff and tried to break the binary and the tests. They
reported 18 findings: none blocking, 6 important and 12 minor. Each was confirmed first, by a reproduction
or by reading the code. All 18 are real, and none was declined. The same agent that made the fixes re-read
them, which is a self-review: no independent reviewer has read the fix diff.

The review changed the wording of the Goal and of three criteria:

- Goal. It said "the Go runtime never chooses the exit code, and exit status 2 is never produced". Both
  halves were too wide (R1-01, R2-01).
- Criterion 2. The sentence about a leading `-h` or `--help` is new (R2-04).
- Criterion 5. It said "prints an error on stderr and exits 1", and the sentence about the order of
  arguments is new (R1-03, R1-04).
- Criterion 7. It said "No input makes the binary exit with status 2." (R2-01).

What the fixes changed in the code:

- `cmd/signalbox/main.go`: one statement in front of the `os.Exit` line, which asks for SIGPIPE (R1-01).
  `main` was a single statement before.
- `internal/cli/cli.go`: `exitCode` (R2-02), `escape` (R1-04) and a paragraph in the package comment
  (R2-01).
- `internal/cli/process_test.go`: a new file with `TestPanicInARealProcess` (R3-01).
- `internal/cli/cli_test.go` and `cmd/signalbox/main_test.go`: new cases. No assertion of the first round
  was removed or loosened. The one subtest for a failed stdout write became four rows of the table with
  the same assertions.

Important:

- **R1-01. A broken pipe on stdout or stderr bypasses the exit-code handling: the Go runtime kills the
  process with SIGPIPE.** Fixed. Reproduced: shell status 141 and no message. `main` now asks for SIGPIPE
  with `signal.Notify`, so the write fails with an error, and the command reports it and exits 1. Tests,
  written first: `TestBinary/should_report_on_stderr_and_exit_1_when_stdout_is_a_broken_pipe` and
  `TestBinary/should_exit_1_and_leave_stdout_empty_when_stderr_is_a_broken_pipe`. `SIGQUIT` is recorded
  under the limits.
- **R1-02. Task notes cite a plan and review findings that are not in the repository.** Fixed. Every
  reference is replaced by the reason itself, and the deferred work is listed under Scope. There is no test
  for prose; the check is that a search of this file for the old references finds none.
- **R2-01. Exit status 2 with a Go runtime trace is reachable before main, through environment variables
  and resource limits.** Fixed in the notes, because no code in this module runs in time to prevent it. All
  five triggers were reproduced. The Goal and criterion 7 now claim only what holds, the triggers are
  listed under "Limits of the exit-status rule" for the hook and `init-claude` tasks, and the package
  comment of `internal/cli` names the limit.
- **R3-01. Criterion 6: a stack trace written to the real stderr during a panic passes the whole suite.**
  Fixed. New test: `TestPanicInARealProcess`, in `internal/cli/process_test.go`. Both changes that the
  reviewer used now fail it.
- **R3-02. Criterion 5: only a single unexpected argument is tested, so accepting two or more passes.**
  Fixed. New subtest:
  `TestRun/should_name_the_first_argument_on_stderr_and_exit_1_when_version_gets_two_arguments`.
- **R3-03. Criterion 4: every unknown-command row is far from a valid name, so near-misses are accepted
  unnoticed.** Fixed. Four new `TestRun/should_report_an_unknown_command_...` subtests: `VERSION`,
  `versions`, `-help` and `--h`.

Minor:

- **R1-03. Arguments after -h/--help are silently accepted with exit 0, and no test pins this.** Fixed by
  a decision and tests, with no change to the code. The rule: arguments are read from left to right, and
  the first request for help or the first error decides. That is what GNU tools and Go's flag package do.
  Criteria 2 and 5 say so. Subtests: `TestRun/..._when_an_unknown_flag_follows_-h` and
  `..._when_an_unknown_flag_comes_before_-h`.
- **R1-04. Flag errors print the raw argument, so the error can span lines and carry terminal escapes.**
  Fixed. The flag package's error is written the way it reads in a Go string literal, as the other two
  errors already were with `%q`. An ordinary flag error is unchanged. Tests, written first:
  `TestRun/should_show_control_characters_as_escapes_...` and
  `should_show_a_newline_as_an_escape_and_exit_1_when_a_malformed_flag_holds_one`.
- **R1-05. The minimum Go version is raised above the product spec's 'Go 1.23+' without saying so.**
  Fixed. Assumptions now says that 1.27.0 narrows the spec, and why.
- **R2-02. run does not enforce the exit-code rule: a command's return value reaches os.Exit unchanged.**
  Fixed. `run` maps every return value other than 0 to 1. Tests, written first:
  `TestRun/should_exit_1_when_a_command_returns_2` and `..._returns_256`.
- **R2-03. Flag errors copy the offending flag to stderr unescaped, so one error can span lines and carry
  terminal escapes.** Fixed. The same defect as R1-04, with the same tests.
- **R2-04. Arguments after a leading -h or --help are ignored, while help rejects them, and no test pins
  either choice.** Fixed by the decision under R1-03 and by tests. `signalbox -h extra` asks for help
  first, so it prints the usage. `signalbox help extra` gives the `help` command an argument that it does
  not take, so it is an error. Subtests: `TestRun/..._when_an_unknown_flag_follows_a_leading_-h`, and the
  `-help` and `--h` subtests of R3-03.
- **R2-05. A failed stdout write is tested for version only.** Fixed. Four
  `TestRun/..._when_stdout_cannot_be_written_by_...` subtests: `version`, `help`, a leading `-h` and
  `version -h`. They replace the single subtest of the first round and assert the same for each.
- **R2-06. todo.md cites documents that are not in the repository.** Fixed. The same defect as R1-02.
- **R3-04. A failed stdout write is tested for `version` only; the three other uses of emit are
  unpinned.** Fixed. The same gap as R2-05, with the same tests.
- **R3-05. Escaping of control characters in echoed arguments is unpinned, and the unknown-flag path does
  not escape.** Fixed. The unknown-flag path now escapes (R1-04). New subtests for the two paths that
  already did: `TestRun/should_show_a_newline_as_an_escape_and_exit_1_when_the_unknown_command_holds_one`
  and `..._when_an_argument_holds_one`.
- **R3-06. TestBinary's failure rows assert only that stderr is not empty, so extra output on the real
  stderr goes unnoticed.** Fixed for the unknown command, as the reviewer suggested:
  `TestBinary/should_print_two_error_lines_and_no_more_when_the_command_is_unknown`. The usage text is
  still compared exactly in `TestRun` only, so a stray print next to it on the real stderr would pass.
- **R3-07. No check covers the `ignore ./web/node_modules` directive in go.mod.** Fixed by a note and no
  test, as the reviewer recommended. The note is under "Resuming From Here". Removing the line still
  passes the suite.

## Verification

An independent verifier, which had not written or reviewed the change, checked the uncommitted tree on
2026-12-26 and passed it: all eight acceptance criteria hold, and all 18 review findings are resolved. It ran
the checks itself: `gofmt`, `go vet`, the tests in shuffled order, under `-race`, without cgo and 15 times in
a row, 52 exact-output cases on the built binary, 18,717 argument lists from a fuzzer (exit 0 or 1 and nothing
else), cross-builds, and 71 single source changes, each of which the tests have to notice.

It reported no blocking or important problem. Three of its minor points were closed afterwards, tests first:

| Point | Red | Green |
|---|---|---|
| Nothing pinned that the start of a command name is not the command (`signalbox ver`). | In a scratch copy with the match changed to `strings.HasPrefix`, `go test ./internal/cli -count=1` fails `TestRun/should_report_an_unknown_command_and_exit_1_when_the_name_is_the_start_of_a_command_name` with `exit code = 0, want 1`. | The row passes on the real code. |
| Nothing pinned a negative return value of a command. | In a scratch copy with `returned <= ExitOK` in `exitCode`, `TestRun/should_exit_1_when_a_command_returns_a_negative_number` fails with `exit code = 0, want 1`. | The row passes on the real code. |
| `os.Args[1:]` in `main` ran outside the `recover` in `cli.Run`. A program started with an empty argument vector would panic there and the runtime would exit with status 2. Not reproducible on this machine, where the kernel adds an empty argument. | With a stub `arguments` that returned `["stub"]`, `go test ./cmd/signalbox -count=1` fails the three `TestArguments` subtests, for example `arguments([]) = ["stub"], want []`. | `main` now calls `arguments(os.Args)`, which returns nothing for a vector shorter than two. The three subtests pass. |

After these: `gofmt -l cmd internal` prints nothing; `go vet ./...`, `go build ./...`, `go test -race ./... -count=1`
and `go test ./... -count=3 -shuffle=on` pass; 55 subtests pass and none is skipped; statement coverage of
`internal/cli` is 100%; `CGO_ENABLED=0 go build ./cmd/signalbox` builds; `go mod tidy -diff` prints nothing.

Minor points left as they are, for later tasks:

- Output that a command writes straight to the real `os.Stdout` or `os.Stderr`, past the writers it is given,
  is noticed on some paths only. No command does this. A source scan that bans `os.Stdout`, `os.Stderr`,
  `println` and `os.Exit` outside `cmd/signalbox/main.go` would close it; it belongs with the hook entry point.
- With stdout closed at start (`signalbox version >&-`) the binary prints nothing and exits 0, because the Go
  runtime opens `/dev/null` on a closed standard descriptor. The hook task should say what the hook does then.

## Deviations

- Size. The change is about 250 lines of code and configuration and about 715 lines of tests, plus this file.
  That is over the limit of 400 non-generated lines in one pull request when test code counts. The tests grew
  in review: each added row closes a gap that a reviewer showed with a source change the suite did not notice.
  The code alone is within the limit. Recorded here instead of cutting tests; the owner decides whether test
  code counts toward the limit.

## Resuming From Here

- Last verified state: 2026-12-26, branch `feat/cli-skeleton`. The task is committed there in one commit
  on top of `46673dd`: `go.mod`, `.gitignore`, `cmd/`, `internal/` and this file. Every check under
  "Verification" passes on that commit. This task has not touched the agent setup (`AGENTS.md`, `CLAUDE.md`,
  `.claude/`), which stays untracked on this branch. Nothing is pushed.
- Open decisions: none that block this task. Notes for the owner and for later tasks, none acted on here:
  - `AGENTS.md` still lists the Go commands as unverified candidates, and for Go 1.23+. The commands under
    "After the review, green" now run from the repository root, with Go 1.27.0 or later, and `-race` found
    cgo and gcc. Changing that file needs an explicit request.
  - The hook task and the `init-claude` task need "Limits of the exit-status rule".
  - `gofmt -l .` does not read `go.mod`. Once `web/node_modules` exists, the `ignore` line keeps `go`
    commands out of it, but not `gofmt`. It also walks into directories whose names begin with a dot,
    which `go` commands skip: Go files in a linked worktree under `.claude/worktrees/` would be listed.
  - No test notices if the `ignore` line is lost. The task that adds the frontend or the CI workflows
    should assert that `go list ./...` lists no package under `web/node_modules` after the frontend is
    installed.
  - `main` uses `signal.Notify` and not `signal.Ignore`, because a child process inherits an ignored
    signal: checked in a scratch program, where the child of a process that ignored SIGPIPE had it
    ignored too. No test can tell the two apart until something starts a child process. The first task
    that does should test that its child gets SIGPIPE with the default action.
  - A broken pipe is now reported like any other failed write: one line on stderr and exit 1, where the
    process used to end silently by SIGPIPE, as most Unix tools do. `signalbox help | head -n 1` is not
    affected, because the reader is still there when the one write happens. A later command that streams
    a lot of output may prefer to end quietly when its reader leaves.
  - The report of a panic folds a value of several lines onto one. It does not escape other control
    characters, as the flag error now does. No command panics today.
  - Choices this task made, for the owner to confirm: the help for one command is its usage line only;
    `help` takes no argument, so `signalbox help version` is an error; as the first argument only `-h` and
    `--help` ask for help, so `signalbox -help` and `signalbox --h` are unknown commands, while after a
    command the flag package also takes `-help`, `--h` and `-h=false`; and arguments are read from left to
    right, so that the first request for help or the first error decides.
- Next action: none for this task. The next task adds the build targets and completes the ignore file.
