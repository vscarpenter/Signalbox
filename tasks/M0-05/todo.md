# M0-05 · Implement the git plumbing output parsers

The work was interrupted and resumed on 2026-12-26. See "Resumed work".

Risk: routine. The package holds pure functions over byte slices. It starts no process, reads no file
outside its tests, stores nothing, opens no listener and adds no dependency. Nothing calls it yet, so no
interface can break.

Branch: `feat/git-parsers`, created from `develop` at `12b845c`, in the linked worktree
`.claude/worktrees/M0-05`. Before the first edit `git status --short --branch` printed `## feat/git-parsers`
and nothing else: a clean tree.

This file stands alone. The plan that this task comes from is not in the repository, so reasons are written
out here and later work is named by what it does.

## Goal

`internal/gitparse` turns the bytes that git plumbing commands print into typed records, and refuses output
that is malformed or cut off. A collector must never show a shortened list as a complete one, and a file
name must reach the path matcher with the bytes git stored, not in a quoted form.

## Scope

- `internal/gitparse`, standard library only:
  - `ParseWorktreeList` for `git worktree list --porcelain -z`: path, HEAD, branch or detached, bare, locked
    and prunable, the last two with their reason.
  - `ParseNameList` for the NUL-terminated name lists that `diff-index`, `diff-files`, `diff-tree` and
    `ls-files` print with `-z`.
  - `ParseNumStat` for `--numstat -z` records, including renames, copies and binary files.
  - `ValidObjectID`: exactly 40 or 64 hexadecimal digits in lower case.
- Fixture byte files under `internal/gitparse/testdata`, written by hand from the formats that the git
  manual documents, with the command that writes each file recorded in `testdata/README.md`.

## Out of scope

- Starting git, choosing its flags and its environment. A later task adds the one package that may start
  git. No file here imports `os/exec`.
- A permanent test that feeds real git output to these parsers. The task that adds the git fixture helper
  does that. Here real git was run only in a scratch directory, to check the hand-written fixtures.
- Parsers for `git status`, patch-form diffs, `log` and `show`. The collectors are planned without them.
- Caps on path counts, skipping bare and prunable entries, and resolving a worktree to a task. These belong
  to the collectors.
- Checking a branch name. `Worktree.Branch` is what git printed. A ref name can begin with a dash, so the
  git runner has to check it before it becomes an argument.

## Plan

- [x] Read the documented formats (`git-worktree(1)`, `git-diff(1)`, `git-diff-tree(1)`, `git-ls-files(1)`)
- [x] Run git 2.56.1 in a scratch directory and look at the bytes (see "What git prints")
- [x] Object id validator: stub, tests red, implementation, green
- [x] Name list parser, with the error type and the field reader that all parsers share
- [x] Numstat parser
- [x] Worktree list parser
- [x] A test that cuts each fixture at every byte, and a fuzz target; one 30-second fuzz run
- [x] Fixtures rebuilt from the README commands and compared; compared with real git output
- [x] Each test shown to fail when its behaviour is taken away
- [x] Project checks
- [x] Self-review, staged diff inspected, commits, review material

## Acceptance criteria

Derived from the task's scope and test list. The six tests that the task names are marked "named".

1. `ParseWorktreeList` returns one record per worktree in git's order, with path, HEAD, branch, detached,
   bare, locked with its reason and prunable with its reason. Test (named):
   `should_parse_three_worktrees_when_one_is_detached_and_one_is_prunable`. Also
   `should_parse_bare_and_locked_entries_when_record_has_no_head_or_has_a_reason`.
2. An attribute that the parser does not know is skipped, so that a newer git can add one. Test:
   `should_skip_unknown_attribute_when_worktree_record_has_one`.
3. `ParseNameList` returns the names of a `-z` name list in order.
4. `ParseNumStat` returns the added and deleted counts and the path of each record. A rename or copy
   carries both names. A binary file is marked and has no counts. Tests (named):
   `should_report_rename_under_both_names_when_numstat_has_rename_record` and
   `should_mark_binary_when_numstat_counts_are_dashes`.
5. Every parser returns a path with exactly the bytes git printed: a newline, a tab, a quote and bytes that
   are not valid UTF-8 are kept. Test (named), once for each parser:
   `should_keep_path_bytes_when_name_contains_newline_or_non_utf8`.
6. Output that is cut off inside a record, or malformed, gives a `*gitparse.ParseError` with the kind of
   output and a byte offset, and no records. No parser returns records together with an error. Test
   (named), once for each parser: `should_return_error_when_record_is_truncated`. Malformed input has a
   test of its own for each rule.
7. `ValidObjectID` accepts exactly 40 or 64 digits from `0-9a-f` and nothing else. Test (named):
   `should_reject_object_id_when_length_or_alphabet_is_wrong`.
8. Empty input is an empty list and no error, for all three parsers. Test:
   `should_return_empty_list_when_input_is_empty`.
9. No parser panics on arbitrary bytes: `FuzzParsers` runs its seeds in every test run, and one 30-second
   fuzz run finds nothing.
10. The package imports the standard library only and not `os/exec`.
11. Each fixture file rebuilds byte for byte from its command in `testdata/README.md`.
12. `gofmt -l cmd internal` prints nothing, and `go vet ./...`, `go build ./...`,
    `go test -race -count=1 ./...` and `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` pass.

## Assumptions

- Parsers take a byte slice and return Go strings. A Go string can hold any bytes, and it can be a map key,
  which the overlap check needs later.
- A fixture is written by hand, not recorded, as the task asks. Real git output has the path of the machine
  and commit ids in it. The hand-written files were then compared with real output (see "Fixtures").
- The tests that the task lists read fixture files, also for empty and malformed input. Tests added beyond
  that list give malformed input as a Go string literal, next to the error it expects.
- The parsers have no size cap. Capping the output of git and the number of paths belongs to the callers.
- `prunable` is accepted with and without a reason, as `locked` is, although git 2.56.1 always printed one.
- Strictness. A parser refuses what the documented format cannot contain: a field without its NUL, an empty
  name, counts that are not two numbers or two dashes, a record that does not begin with `worktree` and a
  path, a second `worktree` attribute in one record, a `HEAD` that is not an object id, a `branch` with no
  ref, a `bare` or `detached` with a value. A label with one space and nothing after it reads as the label
  alone. A parser does not check what the attributes mean together: a record with `bare` and `HEAD`, or with
  `branch` and `detached`, is passed on as printed. If an attribute other than `worktree` repeats, the last
  one counts. Git prints none of these.
- Test code counts toward the limit of 400 changed lines. Fixture files and these notes do not.

## What git prints

Observed on 2026-12-26 with git 2.56.1, in throw-away repositories under a scratch directory outside the
repository, with no user or system configuration (`GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`).
The script and its output are scratch files and are not kept. Bytes are shown as Go escapes.

- `diff-tree -r -z -M --numstat --no-commit-id <base> <head>`:
  `2\t1\tREADME.md\x00`, a binary file as `-\t-\tlogo.png\x00`, a rename as
  `1\t1\t\x00old/name.txt\x00new/name.txt\x00`, and a renamed binary file as
  `-\t-\t\x00moved-old.bin\x00moved-new.bin\x00`. `git diff --numstat -z` prints the same bytes.
- Without `-M`, plumbing commands report a rename as two records, one for each name.
- `diff-files -z --numstat`, `diff-index -z --numstat --cached HEAD` and `diff-index -z --numstat HEAD`
  print the same record shape.
- A path with a tab, a newline and the byte `0xE9` comes out unchanged with `-z`. Without `-z` it is
  quoted: `"tab\there\nline \351.txt"`.
- `diff-tree` with one commit and no `--no-commit-id` prints the commit id first, as a field of its own:
  `d6c5...fe5a\x00`. `ParseNumStat` refuses that. `ParseNameList` cannot tell it from a file name, so the
  runner must pass `--no-commit-id` or two trees.
- `ls-files -z --others --exclude-standard`, `diff-index -z --name-only --cached HEAD`,
  `diff-index -z --name-only HEAD`, `diff-tree -r -z --name-only --no-commit-id <a> <b>`, `ls-files -z` and
  `diff-files -z --name-only` printed the same 107 bytes for the same eight names. With nothing changed
  they print nothing.
- `worktree list --porcelain -z`: each attribute ends in a NUL and each record in one more.
  - A branch: `worktree <path>\x00HEAD <id>\x00branch refs/heads/main\x00\x00`.
  - Detached: `HEAD <id>\x00detached\x00`.
  - A directory that is gone: `HEAD <id>\x00branch refs/heads/gone\x00prunable gitdir file points to
    non-existent location\x00`. The branch is still printed.
  - A bare repository: `worktree <path>\x00bare\x00\x00`, with no `HEAD`.
  - Locked: `locked\x00` with no reason, `locked held for\nreview\x00` with one. The reason keeps its
    newline.
  - A branch with no commit yet: `HEAD 0000000000000000000000000000000000000000\x00branch
    refs/heads/main\x00`. So a HEAD of all zeros is a real value, and the worktree collector has to expect
    it. A branch whose ref file was deleted prints the same.
  - A damaged worktree also has a HEAD of all zeros, and git exits 0 with nothing on standard error. With
    garbage in the worktree's `HEAD` file, or in the ref file of its branch, the record is `worktree <path>`
    and `HEAD <zeros>` and nothing else: no `branch` and no `detached`. With the `HEAD` file deleted, it is
    `HEAD <zeros>` and `detached`.
  - A SHA-256 repository prints a HEAD of 64 digits.
  - A worktree that is locked and whose directory is gone is printed as locked only, not as prunable.
  - Without `-z` a path with a newline is printed as it is, which a line parser cannot read. That is why
    the runner must pass `-z`.

## Red and green runs

Every command was run from the worktree root with Go 1.27.5 on linux/amd64. Each part was built in the same
order: a stub that compiles, the tests, a red run, the implementation, the same command again. A test that a
stub passes by accident is listed as such; "Tests against changed code" shows that it can fail.

### Part 1: object id validator

Red, against a stub that returns `false`: `go test -count=1 -run 'TestValidObjectID' ./internal/gitparse/`,
exit 1.

```text
--- FAIL: TestValidObjectID/should_accept_object_id_when_it_has_40_or_64_lower_case_hex_digits (0.00s)
    objectid_test.go:18: ValidObjectID("0123456789abcdef0123456789abcdef01234567") = false, want true
```

That stub passes `should_reject_object_id_when_length_or_alphabet_is_wrong` by accident. Red for it, against
a stub that returns `true`: the same command, exit 1, 25 lines of this kind:

```text
--- FAIL: TestValidObjectID/should_reject_object_id_when_length_or_alphabet_is_wrong (0.00s)
    objectid_test.go:36: ValidObjectID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa") = true, want false
    objectid_test.go:36: ValidObjectID("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaag") = true, want false
    objectid_test.go:36: ValidObjectID("Aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa") = true, want false
```

Green, against the implementation: the same command with `-v`, exit 0, both subtests pass.

### Part 2: name lists, the error type and the field reader

Red, against a `ParseNameList` that returns `nil, nil` and a `ParseError` whose message is empty:
`go test -count=1 -run 'TestParseNameList|TestParseError' ./internal/gitparse/`, exit 1.

```text
--- FAIL: TestParseNameList/should_keep_path_bytes_when_name_contains_newline_or_non_utf8 (0.00s)
    gitparse_test.go:48: records = []string(nil), want []string{"\"quoted\".txt", "-leading-dash.txt", "café.txt", "latin1-\xe9.txt", "line\nbreak.txt", "plain.txt", "tab\there.txt", "with space.txt"}
--- FAIL: TestParseNameList/should_return_error_when_record_is_truncated (0.00s)
    gitparse_test.go:55: error = <nil>, want &gitparse.ParseError{Format:"name list", Offset:92, Reason:"output ends inside a record"}
--- FAIL: TestParseNameList/should_return_error_when_a_name_is_empty (0.00s)
    gitparse_test.go:55: error = <nil>, want &gitparse.ParseError{Format:"name list", Offset:6, Reason:"empty name"}
--- FAIL: TestParseError/should_name_the_output_the_problem_and_the_offset_when_the_error_is_printed (0.00s)
    gitparse_test.go:97: error = <nil>, want gitparse: name list: output ends inside a record at byte 6
```

The stub passes `should_return_empty_list_when_input_is_empty` by accident.

Green: the same command with `-v`, exit 0, all five subtests pass.

### Parts 3 to 5: numstat, worktree list, cut output and fuzz target

The first session wrote these parts and stopped before it recorded their red runs. The runs below were made
afterwards, in the resumed session, in a scratch copy of the module: the finished tests against a stub in
place of the parser. They show that the tests fail on their assertions without the behaviour. They do not
prove the order in which code and tests were written. The same script also repeated the red runs of parts 1
and 2, with the same failures.

Part 3, red, against a `ParseNumStat` that returns `nil, nil`: `go test -count=1 ./internal/gitparse/`,
exit 1. All ten subtests of `TestParseNumStat` fail except `should_return_empty_list_when_input_is_empty`,
which the stub passes by accident. Two of the lines, shortened at `...`:

```text
--- FAIL: TestParseNumStat/should_report_rename_under_both_names_when_numstat_has_rename_record
    gitparse_test.go:47: records = []gitparse.NumStat(nil), want []gitparse.NumStat{gitparse.NumStat{Path:"README.md", ...
--- FAIL: TestParseNumStat/should_return_error_when_record_is_truncated
    gitparse_test.go:54: error = <nil>, want &gitparse.ParseError{Format:"numstat", Offset:32, Reason:"output ends inside a record"}
```

Part 4, red, against a `ParseWorktreeList` that returns `nil, nil`: the same command, exit 1. All twelve
subtests of `TestParseWorktreeList` fail except the one for empty input.

```text
--- FAIL: TestParseWorktreeList/should_parse_three_worktrees_when_one_is_detached_and_one_is_prunable
    gitparse_test.go:47: records = []gitparse.Worktree(nil), want []gitparse.Worktree{gitparse.Worktree{Path:"/repo/main", ...
--- FAIL: TestParseWorktreeList/should_return_error_when_record_is_truncated
    gitparse_test.go:54: error = <nil>, want &gitparse.ParseError{Format:"worktree list", Offset:318, Reason:"output ends inside a record"}
```

Part 5, red: `TestCutOutput` fails against each of the three parser stubs, and `FuzzParsers` fails on its
seeds against the `ParseNameList` stub.

```text
--- FAIL: TestCutOutput/should_return_error_or_only_whole_records_when_output_is_cut_at_any_byte
    robustness_test.go:19: worktree-three.bin cut to 1 bytes: records = []gitparse.Worktree(nil), want an error or the first 1 records
```

Green, all parts, in the worktree: `go test -race -count=1 -v ./internal/gitparse/`, exit 0. 30 named
subtests and the 12 fuzz seeds pass, and none is skipped.

## Tests against changed code

In the scratch copy, 41 changes to the source were made one at a time and the package tests run after each: 36
before the review and 5 more after it, when all 41 were run on the reviewed code. Every change made at least
one test fail. The changes include: a field without its NUL accepted, records returned with an error, a path
trimmed or repaired to UTF-8, a path split at its own tabs, old and new name swapped, one dash accepted as
binary, a sign or a hexadecimal count accepted, `detached` and `bare` not stored, `locked` and `prunable`
stored only when they have a reason, their reasons not stored, the `refs/heads/` prefix cut from a branch, an
unknown attribute refused, and each bound of the object id alphabet moved by one or more. The five added after
the review: a numstat record with one tab let through, `HEAD` not stored, `branch` not stored, and a value
accepted on `detached` and on `bare`.

The row `should_mark_prunable_when_no_reason_is_given` was added in the resumed session. Before it, nothing
pinned that `prunable` is accepted without a reason, which the task asks for.

## Fuzz run

`go test -run='^$' -fuzz=FuzzParsers -fuzztime=30s ./internal/gitparse`, 2026-12-26: PASS after 30 seconds
and 4,131,996 inputs. No crash, and no new file under `testdata`. Repeated after the review changes: PASS after
30 seconds and 4,388,195 inputs, again with no new file.

## Fixtures

- Rebuilt: the commands of `testdata/README.md` were taken out of the file by a script and run in an empty
  directory. `cmp` finds no difference for any of the 11 files.
- Compared with real git: the scenarios were built again with git 2.56.1 in a new scratch directory.
  `names-unusual.bin`, the three numstat files with valid records, and `empty.bin` equal the real output byte
  for byte. `worktree-three.bin`, `worktree-bare-locked.bin` and `worktree-unusual-path.bin` equal it after the
  scratch path is replaced by `/repo` and each commit id by a placeholder.
- Not comparable, because git prints no such output: `worktree-unknown-attribute.bin`,
  `worktree-wrong-head.bin` and `numstat-wrong-counts.bin`.

## Project checks

Run from the worktree root on the final code, after the review changes, 2026-12-26:

| Command | Result |
|---|---|
| `gofmt -l cmd internal` | prints nothing |
| `go vet ./...`, `go build ./...` | exit 0 |
| `go test -race -count=1 ./...` | all packages pass |
| `go test -count=3 -shuffle=on ./internal/gitparse` | pass |
| `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` | exit 0 |
| `go test -count=1 -cover ./internal/gitparse` | 100.0% of statements |
| `grep -rn '"os/exec"' internal/gitparse` | prints nothing; the package imports `bytes`, `fmt`, `strconv`, `strings` |

`make fmt-check` and `make test` were not run: this branch has no Makefile. The plain commands above cover
the same checks.

## Resumed work

The task was stopped part-way and resumed on 2026-12-26. The first session had committed nothing. It left all
four parsers, their tests, eight fixtures and the notes up to "Part 2". The resumed session read all of it, ran
the tests and checks again, repeated the comparison with real git, and compared the code with the detailed
task card, which was written after the first session began. Differences found:

- Three card tests took their input from literals, where the card asks for fixture files: empty input, wrong
  numstat counts, and a HEAD that is not an object id. They now read `empty.bin`, `numstat-wrong-counts.bin`
  and `worktree-wrong-head.bin`. Two counts that do not fit an `int` stay literals, because the size of an
  `int` depends on the machine.
- The README had two or three commands for some files, and the card asks for one. Each file now has one.
- `prunable` without a reason had no test. It has one now.
- `ParseError` has a `Reason` besides the format and the offset that the card lists. Kept: without it an error
  does not say which rule was broken.
- The tests go beyond the card's list: malformed records that the card does not name, the largest count, the
  error text, and the cut at every byte. Those with malformed input use literals. Kept.
- The card mentions a line in `tasks/v1-plan/todo.md`. That file is not in the repository, so nothing was
  updated there.

## Deviations

- Size. 290 lines of code and 460 lines of tests, 750 in all, not counting fixtures and notes. That is over
  the limit of 400 changed lines, which counts test code. The code alone is within it. The four functions are
  one concern and share the field reader, the error type and the test table, so the task was not split and no
  test was cut.
- The red runs of parts 3 to 5 were made after the code existed. See there.

## Review

An independent reviewer examined commit `ea7fdbd` on 2026-12-26. Four findings, none blocking. All four were
reproduced and fixed; none was declined or deferred.

- R-1, IMPORTANT, fixed. No test had a numstat record with exactly one tab. Added
  `should_return_error_when_numstat_record_has_no_path_field`. The parser was right already, so the new test
  passes on it. Red with the guard changed to `len(parts) < 2` in the scratch copy: exit 1, and this test is
  the one that fails.
- R-2, NIT, fixed. Comments explained a HEAD of all zeros only as a branch without a commit. Reproduced with
  git 2.56.1 (see "What git prints"). Two more kinds of damage were tried: a deleted `HEAD` file prints
  `detached`, so the comments do not say that a damaged worktree always lacks both attributes. The comments on
  `Worktree` and `ValidObjectID` are corrected, and the note for the worktree collector is below.
- R-3, NIT, fixed by refusing the value. The format gives `bare` and `detached` no value. Red, before the
  parser was changed: `go test -count=1 ./internal/gitparse/`, exit 1:

  ```text
  --- FAIL: TestParseWorktreeList/should_return_error_when_detached_has_a_value (0.00s)
      gitparse_test.go:54: error = <nil>, want &gitparse.ParseError{Format:"worktree list", Offset:20, Reason:"detached has a value"}
  --- FAIL: TestParseWorktreeList/should_return_error_when_bare_has_a_value (0.00s)
      gitparse_test.go:54: error = <nil>, want &gitparse.ParseError{Format:"worktree list", Offset:20, Reason:"bare has a value"}
  ```

  Green after it: `go test -race -count=1 ./internal/gitparse/`, exit 0.
- R-4, NIT, fixed. The notes claimed that each worktree attribute had been left out in turn, but the script
  had no such change for `HEAD` and `branch`. Both were added and run, both make tests fail, and "Tests
  against changed code" now names what was changed.

## Resuming From Here

- Last verified state: 2026-12-26, branch `feat/git-parsers`, `ea7fdbd` and the review commits on top of it.
  The package, its fixtures and this file are complete, and every check above passes. Nothing is pushed.
- Open decisions: none that block. For later tasks:
  - The git runner must pass `-z` always, `--no-commit-id` (or two trees) to `diff-tree`, and `-M` where a
    rename should be one record. It must report output that it capped, because output cut exactly between two
    records reads as complete here.
  - With a merge conflict `diff-files -z --numstat` prints the path twice, first with counts of 0 and 0, and
    `ls-files -z` prints it once per stage. The collectors have to expect a repeated path.
  - A branch without a commit has a HEAD of all zeros, and so has a damaged worktree. The worktree collector
    must not take every zero HEAD for a new branch, nor assume that a record that is not bare has a branch or
    is detached.
  - A worktree that is locked and gone is printed as locked only.
- Next action: merge the branch into `develop`, when that is authorized.
