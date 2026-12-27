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

## Checks

All exit 0 in the worktree: `gofmt -l cmd internal` (prints nothing), `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`,
`make fmt-check`, `make vet`, `make test-unit`, `make test-integration`, `make test`, `make test-nocgo`. Without the
tag no package has `gitfix` or `os/exec` in its test imports, so the unit tier starts no git.

Not checked: git 2.45, which is the planned minimum, and macOS. No option newer than 2.45 is used on purpose; that
rests on the git documentation, not on a run.

## Deviations

- The test files are named `gitfix_integration_test.go` and `realgit_integration_test.go`. The card leaves out
  `_integration`, but `docs/testing.md` asks for it.
- The file name with a byte that is not UTF-8 is only in the index, not on disk, because not every file system can
  store it.
- Size: 182 lines for the helper, 124 without comments and blank lines. Not counted toward the limit: 646 lines of
  tests and 10 lines in `docs/testing.md`. The tests are longer than the card's estimate of 220 lines because of the
  hostile environment, the four parser changes and the facts of M0-05.

## Resuming From Here

- Last verified state: 2026-12-26, branch `test/git-fixture-helper`, on top of `6d27daf`. The implementer ran
  everything above on the committed code; only this file changed after it. Nothing is pushed.
- Open decisions: none that block. For later tasks:
  - The scan that allows `os/exec` only in `internal/proc` has to exempt `internal/testutil/`.
  - A fixture has no `.git/hooks` directory. `Write` creates it, but writes files without the executable bit, so a
    planted hook also needs `os.Chmod` on its `Path`.
  - The collectors spec will fix the command list. If it adds a flag, the commands in
    `realgit_integration_test.go` have to follow.
- Next action: independent review and verification of the branch.
