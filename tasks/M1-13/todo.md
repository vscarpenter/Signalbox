# M1-13 · Build the hermetic git fixture helper

Risk: routine. A helper for tests that runs git only below `t.TempDir()`. No product code imports it, and it adds
no interface, stored data, dependency or CI change. The way it could hurt is a git call that reaches a real
repository or a real configuration, so the tests plant both and check that neither is touched.

Branch: `test/git-fixture-helper`, created from `develop` at `6d27daf`, checked out in a linked worktree. Recorded
before the first edit: `git status --short --branch` printed `## test/git-fixture-helper` and nothing else.

## Goal

Tests build small real git repositories that come out the same on every run and ignore the configuration of the
person and of the system, so that parser and collector tests prove behavior against real git output.

## Scope

- `internal/testutil/gitfix`: `New(t)` and helpers to write a file, commit, create a branch, add a linked
  worktree, detach HEAD, set a remote-tracking ref, and run one git command in the same environment.
- Integration tests of the helper, and integration tests in `internal/gitparse` that feed real git output to the
  parsers.
- One unit test row in `internal/gitparse` for a `HEAD` without a value, which real git does not print.
- A short section in `docs/testing.md`.

## Out of scope

- Hostile configuration planted inside a fixture, with marker programs: the task on the git execution strategy.
- The fake `gh`, running git in product code, and any change to the parsers.
- `AGENTS.md`, `CLAUDE.md`, `.claude/` and `tasks/v1-plan/`.

## Plan

- [x] Read the brief, the card, the notes of M0-03 and M0-05, the parsers and their tests
- [x] Record the branch and `git status`; write this file
- [x] Look at what git 2.56.1 prints for the shapes to pin
- [x] Helper: stub, tests, red run, implementation, green run
- [x] Parser tests on real output; each shown to fail against a changed parser
- [x] The four changes that M0-05 did not notice, in a copy
- [x] `docs/testing.md`; project checks; self-review; staged diff inspected; commit
- [x] Findings of the independent review: tests, red run, fixes, green run, checks
- [x] The three minor points that the verification left

## Acceptance criteria

1. Two builds of one fixture give the same commit ids.
2. No value from a user or system git configuration, or from a `GIT_*` variable of the caller, reaches a fixture.
   A build under a hostile environment gives the same ids as a build without it.
3. The parsers return the expected records from real git output for worktree lists, name lists and numstat.
4. After the test ends nothing is left outside `t.TempDir()`. While it runs, git writes nothing into the
   temporary `HOME`, next to the fixture, or into this checkout.
5. A missing git fails the test with a message that names it, and never skips. So does a path that leaves the
   fixture.
6. No unit test starts git: `make test-unit` passes, and the tests that use the helper carry the `integration` tag.
7. The four parser changes that the tests of M0-05 let through each make a test fail.

## Assumptions

None is confirmed by the owner.

- The first branch is `trunk` and the main worktree is the directory `repo`, so that a test cannot pass because
  code assumes `main`.
- `Git` takes the directory to run in as its first argument, relative to the root, as every other helper does. The
  card says that git runs "with the fixture as its working directory".
- `TryGit` returns the error of a command that is meant to fail. The merge with a conflict needs it.

## What the helper fixes, beyond the card

The first three were seen with git 2.56.1 on this machine. Each of the four has a test.

- `git init --template=`: the system's template directory holds hooks and an exclude file that git copies into
  every new repository.
- `GIT_ATTR_NOSYSTEM=1`: `GIT_CONFIG_NOSYSTEM` does not cover the system's attributes file.
- `maintenance.auto=false` in the configuration of the repository: `git commit` otherwise starts
  `git maintenance run --auto --quiet --detach`, which could still write while the test removes the directory.
- The root has no symlinks, because git prints paths without them and macOS has its temporary directory behind one.

Added after the review, each with a test:

- `GIT_CEILING_DIRECTORIES` is the parent of the fixture, so git finds no repository above it (R-1). The variable is
  a list without quoting, so `New` fails the test when the temporary directory has a `:` in its path.
- `Write`, `AddWorktree` and the directory that git runs in go through an `os.Root`, so a symlink cannot lead out of
  the fixture (R-2). An `os.Root` also refuses an absolute symlink that stays inside.
- `TMPDIR` is the directory `tmp` of the fixture (R-5), and the root is absolute when `TMPDIR` is relative (R-6).

The configuration file in a hostile `HOME` also sets another user name. That setting has no effect by itself, since
`GIT_AUTHOR_NAME` and `GIT_COMMITTER_NAME` win over it. The hostile environment sets those to another person too.

## What git prints

Observed with git 2.56.1 and pinned by the tests in `internal/gitparse/realgit_integration_test.go`. The flags come
from the task outline (`--name-only -z`, `-r -M --numstat -z`): the collectors spec that lists the commands does not
exist yet. The tests ran `worktree list --porcelain -z`, `diff-files --name-only -z`, `diff-files --numstat -z`,
`diff-index --cached --name-only -z HEAD`, `diff-tree -r [-M|-C] --numstat -z HEAD~1 HEAD`, `ls-files -z` and
`ls-files --others --exclude-standard -z`.

- A rename is one record with `-M` and two without it. A copy without `-C` is one record, for the new name.
- A merge conflict: `diff-files` prints the path twice, in `--numstat` first with 0 and 0, and `ls-files` prints it
  once for each stage.
- A gitlink that moved counts as 1 line added and 1 deleted. A symlink that became a file is one record.
- A locked worktree whose directory is gone is not marked prunable.
- A worktree path keeps white space at its end. An absolute path cannot begin with white space, so the test has it
  at the start of the last directory name.
- Git prints the path in `.git/worktrees/<name>/gitdir` as that file holds it. Git writes a clean path there; the
  test edits the file to get one that is not clean.

Seen, and not pinned: a gitlink whose directory is missing is listed by `diff-files` as deleted, and
`git add --all` then removes it from the index.

## Red run

Go 1.27.5 on linux/amd64, git 2.56.1.

- Helper, against a stub that compiles and does nothing:
  `go test -count=1 -tags=integration ./internal/testutil/gitfix/`, exit 1. All 12 tests of `TestFixture`,
  `TestIsolation` and `TestFailure` fail on their assertions. For example
  `should_ignore_user_and_system_git_config_when_fixture_runs`: `want the author and the committer to be Signalbox
  Fixture <fixture@example.invalid> 1767225600 +0000`, and `should_fail_the_test_when_git_is_not_on_path`:
  `failure = "", want one that says git is not on the PATH`.
- Parser tests: the parsers exist, so they ran in a copy whose parsers return nothing:
  `go test -count=1 -tags=integration ./internal/testutil/gitfix/ ./internal/gitparse/`, exit 1. All 12 tests of
  `TestRealWorktreeList`, `TestRealNumStat` and `TestRealNameList` fail, for example
  `should_return_only_paths_when_real_diff_index_and_diff_files_output_is_parsed`:
  `records = []string(nil), want []string{"modified.txt"}`.

On the first run against the implementation one helper test failed because of a mistake in the test: its alias was
named `show`, which is a git command. The alias was renamed.

The review split the test functions named above (R-7). The names of the subtests did not change.

## Green run

`go test -race -count=1 -tags=integration ./internal/testutil/gitfix/ ./internal/gitparse/`, exit 0, nothing
skipped. The same with `-count=20` passes too. No real output disagreed with a parser, so no parser changed.

The two compiled test binaries also passed when started with a `HOME` that asks for signed commits and ignores every
file, and with `GIT_DIR` and `GIT_WORK_TREE` set to a directory that does not exist. Git did not create it.

## The four changes that M0-05 did not notice

Each was made in a copy of the module. With the tests of M0-05 alone `internal/gitparse` passes, which reproduces
the gap. With the new tests all four are caught:

| Change to the parser | Test that fails | Key line, shortened |
| --- | --- | --- |
| Worktree path trimmed | `should_keep_white_space_when_worktree_path_begins_and_ends_with_it` | `Path:".../001/ padded"`, want `Path:".../001/ padded \t"` |
| Numstat path trimmed | `should_keep_white_space_when_a_changed_path_begins_and_ends_with_it` | `Path:"padded.txt"`, want `Path:" padded.txt "` |
| Worktree path cleaned (`filepath.Clean`) | `should_keep_path_as_printed_when_git_prints_one_that_is_not_clean` | `Path:".../001/wt/side"`, want `Path:".../001/repo/..//wt/./side"` |
| `HEAD` without a value accepted | `should_return_error_when_head_has_no_value`, `should_return_error_when_head_ends_after_its_space` | `error = <nil>, want ... "HEAD is not an object id"` |

The first three are caught by real git output. Git prints no `HEAD` without a value, so the last one is caught by two
literal rows in `worktree_test.go`, in the unit tier.

## Rules broken on purpose

A script outside the repository broke one rule at a time in a copy: 27 in the helper, 12 in the parsers (the four
above among them), and the parser stub of the red run. A test failed for all 40, and the unchanged control passed.
The helper changes include six of the fixed variables left out one at a time, the caller's environment or `HOME` passed on, a random
date, git's own template and first branch name, a skip when git is missing, an unchecked path, and a file left in
the home directory, beside the fixture, in the temporary directory and in the package directory. The first round
found one gap: nothing noticed `Branch` ignoring its commit. The test with three worktrees now does.

After the review the script ran again on the fixed code, with the 12 helper changes of the reviewer and 10 that undo a
fix or a part of one: a test failed for all 62, and the unchanged control passed.

## Checks

All exit 0 in the worktree: `gofmt -l cmd internal` (prints nothing), `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`,
`make fmt-check`, `make vet`, `make test-unit`, `make test-integration`, `make test`, `make test-nocgo`. Without the
tag no package has `gitfix` or `os/exec` in its test imports, so the unit tier starts no git.

Not checked: git 2.45, which is the planned minimum, and macOS. No option newer than 2.45 is used on purpose; that
rests on the git documentation, not on a run.

## Deviations

- The test files are named `gitfix_integration_test.go`, `escape_integration_test.go` and
  `realgit_integration_test.go`. The card leaves out `_integration`, but `docs/testing.md` asks for it.
- The file name with a byte that is not UTF-8 is only in the index, not on disk, because not every file system can
  store it.
- Size after the verification: 227 lines for the helper, 154 without comments and blank lines. Not counted toward
  the limit: 870 lines of tests and 11 lines in `docs/testing.md`. The tests are longer than the card's estimate of
  220 lines because of the hostile environment, the four parser changes, the facts of M0-05 and the review.

## Review

An independent reviewer read the two commits up to `d88870d`. Seven findings, none blocking. Each was reproduced
before it was fixed.

| Id | Severity | Action | Evidence |
| --- | --- | --- | --- |
| R-1 | IMPORTANT | Fixed | `should_not_reach_it_when_a_directory_has_no_repository_of_its_own` builds a fixture inside another repository. Red: `Commit` in `"."` succeeded and moved `HEAD` of the outer repository. A ceiling equal to the root also fails the test. |
| R-2 | IMPORTANT | Fixed | `TestEscapeThroughSymlink`, six cases. Red: all six wrote outside. The hole was wider than reported: `AddWorktree` and `Git` followed the link as well. |
| R-3 | IMPORTANT | Fixed | Five changes to the helper went unnoticed. `should_commit_on_the_branch_of_the_worktree_when_it_is_a_linked_one` catches the wrong id, the dropped message and mode 0755; `should_return_the_output_and_an_error_when_a_command_is_meant_to_fail` the lost output; `should_fail_the_test_when_a_file_cannot_be_written` the ignored error. The helper was right, so these tests were green from the start; each fails against its change. |
| R-4 | NIT | Fixed in part | Red: `exit status 1: ` and no reason. The error now holds standard output when standard error is empty. `--quiet` stays: git 2.56.1 prints `nothing to commit` and `Aborting commit due to empty commit message.` with it and without it. |
| R-5 | NIT | Fixed | `should_keep_temporary_files_in_the_fixture_when_git_makes_them`. Red: `/tmp/git-blob-62TV4L/a.txt`. |
| R-6 | NIT | Fixed | `should_give_an_absolute_path_when_the_temp_dir_is_relative`. Red: `Path returns "relative/repo"`. |
| R-7 | NIT | Fixed | The containers are split by topic. No function in the two packages is longer than 40 lines. |

Red run, new tests against the old helper: `go test -count=1 -tags=integration ./internal/testutil/gitfix/`, exit 1,
with 11 failing subtests: six for R-2, two for R-1 (the second is the `:` in the path), and one each for R-4, R-5 and
R-6. Green run: the same command on the fixed helper, exit 0.

All checks listed under "Checks" ran again on the fixed code, exit 0. So did
`go test -race -count=20 -tags=integration ./internal/testutil/gitfix/ ./internal/gitparse/`, and both packages with
`TMPDIR` inside a throwaway repository, whose `HEAD` and index did not change.

### Points of the verification

The independent verification of `c20c856` passed and left three minor points.

| Point | Action | Evidence |
| --- | --- | --- |
| `TryGit` returned an ordinary error when git could not be started | Fixed | `should_fail_the_test_when_git_cannot_be_started`, in the new container `TestTryGit`. Red: `failure = "", want one that says git did not run`. An error that is not an `*exec.ExitError` now fails the test, and the comment says so. |
| Test file of 535 lines; `TestEscape` nested four levels | Fixed in part | The four tests on paths and repositories outside the fixture are in `escape_integration_test.go` (133 lines), unchanged except that `checkMissing` holds the inner loop, so `TestEscape` nests three levels. `gitfix_integration_test.go` still has 438 lines, over the 400 that are flagged. The rest was left whole: getting below 400 means moving more tests. |
| Four subtests need an absolute `TMPDIR` | Documented | One sentence under "Git fixtures" in `docs/testing.md`. With `TMPDIR=reltmp` the compiled tests of the helper fail in exactly four subtests: one each of `TestEscape` and `TestPath`, two of `TestEscapeThroughSymlink`. |

The first point in a copy with the old body of `TryGit`: `go test -count=1 -tags=integration -run '^TestTryGit$'
./internal/testutil/gitfix/`, exit 1, `gitfix_integration_test.go:393: failure = "", want one that says git did not
run`. In a second copy `Write` wrote outside the fixture before its check; `TestEscape` failed with
`Write("../outside") created /tmp/...`, so `checkMissing` still notices a file.

No test was lost by the move. `go test -tags=integration -list '.*' ./internal/testutil/gitfix/` prints the same names
before and after, plus `TestTryGit`. That command leaves out subtests, so the names in the output of `go test -v` were
compared as well: 41 before, 43 after, the two new ones being `TestTryGit` and its subtest.

The checks on the changed code, all exit 0, with their last line:

| Command | Last line |
| --- | --- |
| `make fmt-check` | prints nothing |
| `make test` | `ok github.com/vscarpenter/Signalbox/internal/testutil/gitfix 1.473s` |
| `make test-nocgo` | `ok github.com/vscarpenter/Signalbox/internal/testutil/gitfix 0.394s` |
| `go test -race -count=1 -tags=integration ./internal/testutil/gitfix/ ./internal/gitparse/` | `ok github.com/vscarpenter/Signalbox/internal/gitparse 1.247s` |

### Follow-ups

None deferred. For the tasks that use the helper:

- M1-15 and M1-16: a fixture now holds `repo`, `home` and `tmp`. A test that plants an absolute symlink creates it
  with `os.Symlink` on `Path`; the helpers refuse to go through it, wherever it leads.

## Fix after the review of the plan: GOTMPDIR

2026-12-26, branch `fix/gitfix-gotmpdir`, created from `develop` at `7bdd08f`. Risk: routine, one test and these notes.

Reported: `TestLeftovers` fails when the environment of the caller sets `GOTMPDIR`, and `make test` and
`make test-nocgo` with it. Confirmed.

Mechanism, in the source of Go 1.27.5. `t.TempDir` asks for `GOTMPDIR` first (`testing/testing.go`, line 1615):

    c.tempDir, c.tempDirErr = os.MkdirTemp(os.Getenv("GOTMPDIR"), pattern)

Only an empty value leads to `TMPDIR` (`os/tempfile.go`, line 87, where `TempDir` reads `TMPDIR`):

    if dir == "" {
        dir = TempDir()
    }

`go test` starts the test binary with the environment of its caller (`cmd/go/internal/test/test.go`, line 1675,
`env := slices.Clip(cfg.OrigEnv)`). The test set `TMPDIR` alone, so the fixture went to the caller's `GOTMPDIR`, and
the directory that the test watches stayed empty.

Fix: `TestLeftovers` sets `GOTMPDIR` to the directory that it watches, as it does with `TMPDIR`. No other test sets
`TMPDIR`, and with `GOTMPDIR` set no other test failed before the fix.

The command for the red and the green run, with `GOTMPDIR` set to a scratch directory:
`go test -race -count=1 -tags=integration -run 'TestLeftovers' ./internal/testutil/gitfix/`

- Red, before the edit: exit 1, `gitfix_integration_test.go:323: temporary directory holds [], want only the one of
  this test`. Without `GOTMPDIR`: exit 0.
- Green, after it: exit 0 with `GOTMPDIR` and without.

The test still finds leftovers. Three copies of the code, each with one change to the helper, failed with `GOTMPDIR` set
and unset, and an unchanged copy passed:

| Change to the helper | Message of `TestLeftovers` |
| --- | --- |
| `New` writes a file into `os.TempDir()` | `holds ["leftover"] after the fixture is gone, want nothing` |
| `New` writes a file into the caller's `HOME` | the same, for the home directory |
| The fixture is in a directory from `os.MkdirTemp` that nobody removes | `holds ["gitfix2276864473"] after the fixture is gone, want nothing` |

Checks, all exit 0: `make fmt-check`, `make vet`, `make test` and `make test-nocgo`, and the last two again with
`GOTMPDIR` set to a scratch directory.

Left open: `TestMain` of `tools/hookrecorder` checks `os.TempDir()`, which does not read `GOTMPDIR`. When `GOTMPDIR` is
inside a git work tree, tests there fail without the hint that `TestMain` gives for `TMPDIR`.

## Resuming From Here

- Last verified state: 2026-12-26, branch `test/git-fixture-helper`, on top of `6d27daf`. The independent
  verification passed at `c20c856`. One commit after it closes the three points that it left; the checks under
  "Points of the verification" ran on that code, and only this file changed after them. Nobody but the author has
  read that commit. Nothing is pushed.
- Open decisions: none that block. For later tasks:
  - The scan that allows `os/exec` only in `internal/proc` has to exempt `internal/testutil/`.
  - A fixture has no `.git/hooks` directory. `Write` creates it, but writes files without the executable bit, so a
    planted hook also needs `os.Chmod` on its `Path`.
  - The collectors spec will fix the command list. If it adds a flag, the commands in
    `realgit_integration_test.go` have to follow.
- Next action: the merge into `develop`.
