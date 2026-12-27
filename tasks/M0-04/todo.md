# M0-04 · Implement the double-star path matcher

Risk: routine. The package is a pure function over two strings. It reads no file, opens no connection and
starts no process. It is internal, nothing calls it yet, and nothing is released whose interface could
break. It stores nothing and adds no dependency. One thing makes it matter later: its callers will guard
protected paths, and a path that fails to match there is left unguarded. That risk belongs to the callers'
tasks. Here it decides the reading of the dialect: where a rule could be read two ways, the wider match is
taken.

Branch: `feat/glob-matcher`, created from `develop` at `12b845c`, checked out in the linked worktree
`.claude/worktrees/M0-04`.
Baseline, recorded before any edit on 2026-12-26: `git status --short --branch` printed `## feat/glob-matcher`
and nothing else. On that tree `gofmt -l cmd internal` printed nothing, and `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...` and `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` all exited 0.

This file stands alone, as the notes of the first task do. The implementation plan and the review of the
product spec are not in the repository yet, so each reason is written out here. Task ids from the plan
(M1-21, M2-21, M2-47) appear only as labels next to a description of the work.

Resumed on 2026-12-26. The first implementer was stopped part-way with the code, the tests and this file
written, nothing committed, and no red or green run noted here. The second one read all of it, ran the
checks again, compared the code with the final task card and finished the work. "Work taken over" says what
was checked. An independent review of commit `a208286` followed, and a third agent worked through its findings;
see "Review".

## Goal

`internal/glob` matches repository-relative paths against patterns in the style of a `.gitignore` file,
with `**`.

Why it is needed: the product spec gives `".github/workflows/**"`, `"prisma/migrations/**"` and
`"**/auth/**"` as examples of `protectedGlobs` (`signalbox-spec.md`, line 148). Go's `path.Match` and
`filepath.Match` have no `**`, and their `*` stops at a slash. A direct implementation would cover exactly
one directory level and miss the rest, while the configuration looked right. The review of the spec measured
this on Go 1.27.5: `path.Match("prisma/migrations/**", "prisma/migrations/2026/01_init/migration.sql")`,
`path.Match("**/auth/**", "auth/mw.go")` and
`path.Match("**/auth/**", "internal/api/auth/session/token.go")` are all false. A glob library would be a
new dependency, which the repository rules make an approval item, so the matcher is written here.

## Scope

- `internal/glob/glob.go`, standard library only:
  - `Compile(pattern string) (*Pattern, error)` and `(*Pattern).Match(relPath string) bool`.
  - `CleanRel(relPath string) (string, error)`.
  - `*PatternError` with a `Kind` and a byte `Offset`; `ErrEmptyPath`, `ErrAbsolutePath`, `ErrEscapesRoot`.
- `internal/glob/glob_test.go`: table tests and `FuzzMatch`.
- This file.

The dialect:

- A pattern is split on `/` and matched segment by segment.
- `**` as a whole segment matches any number of segments, none included. As the last segment it matches at
  least one.
- `*` matches any run of characters inside one segment, the empty run included.
- `?` matches exactly one character inside one segment. A character is one UTF-8 sequence, or one byte that
  is not part of a valid one.
- Everything else stands for itself, byte for byte. Matching is case-sensitive, and a leading dot is an
  ordinary character.
- Anchoring: a pattern with a slash before its last character is anchored at the repository root. Any other
  pattern matches at any depth, as if it began with `**/`.
- A trailing slash limits the pattern to what lies below a directory of that name: `secrets/` matches
  `secrets/a` and not a path that is just `secrets`.
- A pattern that matches a directory matches everything below it: `prisma/migrations` covers
  `prisma/migrations/001.sql`, and `docs/*` covers `docs/api/index.md` through the directory `docs/api`.
  This is what a `.gitignore` line does, and it is the wide reading.
- `Compile` rejects, with a `*PatternError`: an empty pattern, a leading slash, a `..` segment and a
  backslash, which the task outline lists; and also syntax this dialect does not have, so that a pattern
  which could never do what its author meant is refused when it is saved and does not silently match
  nothing: `[`, `{`, a leading `!`, a `**` that shares a segment with other characters, an empty segment
  (`a//b`) and a `.` segment. No cleaned path has a `.` segment, so `./src/**` could never match.
- Every pattern that `Compile` accepts matches at least one path. `FuzzMatch` checks this.
- `CleanRel` works on the text alone. It drops `.` segments, doubled slashes and a trailing slash, resolves
  `..`, and returns an error for an empty path, an absolute path, a path that climbs above the root and a
  path that names the root itself. A backslash in a path is an ordinary byte.
- `Match` cleans the path the same way first. A path that `CleanRel` rejects matches nothing.
- Cost: matching takes at most pattern length times path length steps, however many stars the pattern has.
  The package limits neither length, so a caller that takes both from outside has to. See "Follow-ups".

## Out of scope

- Turning an absolute path, or one that goes through a symbolic link, into a repository-relative path. That
  is the risk policy task (M2-47). This package never touches the disk.
- The callers: the protected-path matches of the collector (M1-21), the risk policy for file tools (M2-47),
  and the check of each pattern when a repository's policy is saved (M2-21).
- Character classes, negation, escapes and brace lists. `Compile` rejects them; they are not implemented.
- Case folding for volumes that ignore case. See "Open decisions".
- Agreement with git's own ignore matching in every corner. It is neither claimed nor tested.
- The Makefile, `go.mod` and `.gitignore`, which other tasks own.

## Plan

- [x] Orient: brief, plan conventions, notes of the first task, baseline checks
- [x] This file
- [x] A stub of the package that compiles
- [x] Tests, watched failing on their assertions against the stub (red run)
- [x] Implementation (green run)
- [x] Code compared with the task card; the one difference in the dialect changed, test first
- [x] Fuzz run of 30 seconds
- [x] Checks against changed code: a reference matcher on random inputs, and single source changes that the
      tests have to notice
- [x] Project checks
- [x] Staged diff inspected; commit on the task branch

## Acceptance criteria

1. `internal/glob` has `Compile` and `Match` as above and imports the standard library only.
2. The matching rules under "The dialect" hold, each with at least one path that must match and one that
   must not.
3. Every error from `Compile` is a `*glob.PatternError` that carries the pattern, a kind and the byte where
   the problem starts. There is one kind for each cause in the list above.
4. `CleanRel` returns the cleaned path, or one of the three errors. `Match` gives the same answer for a path
   and for its cleaned form, and false for a path that `CleanRel` rejects.
5. No pattern and no path makes `Compile`, `Match` or `CleanRel` panic. A fuzz run of 30 seconds finds no
   failure.
6. A pattern with twenty `**` against a path of two hundred segments is answered at once, and so is a
   segment with twenty `*` against a name of two hundred characters.
7. The four cases that the spec review measured with `path.Match` all match here:
   `prisma/migrations/**` on `prisma/migrations/2026/01_init/migration.sql`, `**/auth/**` on `auth/mw.go`
   and on `internal/api/auth/session/token.go`, and `.github/workflows/**` on `.github/workflows/ci.yml`.
8. Each test that the task outline names exists under that exact name:
   `should_match_nested_file_when_pattern_has_leading_double_star`,
   `should_match_directory_contents_when_pattern_ends_with_double_star`,
   `should_not_match_sibling_when_single_star_would_cross_a_slash`,
   `should_reject_pattern_when_it_contains_parent_segment`,
   `should_match_spec_examples_when_given_workflow_migration_and_auth_globs`, and the fuzz check `FuzzMatch`.
9. `gofmt -l cmd internal` prints nothing, and `go vet ./...`, `go build ./...`,
   `go test -race -count=1 ./...` and `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` exit 0.

## Assumptions

- The task outline is the source of truth for scope and for the test names. The task card agrees with it and
  settles what it leaves open: the anchoring rules, the wide reading for directories, which patterns are
  errors, case, the typed error with a kind and a position, the cost bound, and six more tests. The first
  implementer worked from a draft of the card. The final card differs from that draft only in its size
  estimate.
- `{` is rejected. The card lists brace lists as "rejected by `Compile`" under what is out of scope, and does
  not list `{` among the unsupported syntax.
- Each cause has a kind of its own (ten in all). The card names the causes and does not say whether the
  unsupported syntax shares one kind. The kind is what the person who saved the pattern is shown, and
  "character classes are not supported" helps more than "unsupported syntax".
- A `.` segment is rejected, although the card's list of errors does not name it. The outline is silent on it.
  The card gives the reason for its own wide reading as "a protected path that fails to match fails open", and
  an accepted `./.github/workflows/**` is exactly such a path. See R-1 under "Review".
- `?` matches one character, not one byte, so `caf?.txt` matches `café.txt`. `path.Match` reads `?` the same
  way. It was still not used for the work inside a segment: its `*` skips single bytes, so
  `path.Match("*??", "€")` is true although `€` is one character (measured on Go 1.27.5), and its error
  result would be a branch that can never run here.
- `CleanRel` returns `ErrEmptyPath` for a path that names the root itself (`.`, `./`, `a/..`). The root is
  not a path below the root, and no pattern matches it.
- The errors of `CleanRel` are three values to compare with `errors.Is`. They do not repeat the path, which
  the caller has.

## Work taken over

What the second implementer found and checked before changing anything:

- `gofmt -l cmd internal` printed nothing; `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`
  and the build without cgo exited 0; statement coverage of `internal/glob` was 100 percent.
- The test file was not changed after the first red run (its time stamp is that of the log).
- Comparison with the card, point by point:

| Point of the card | Code as found | Done |
|---|---|---|
| `Compile`, `(*Pattern).Match`, standard library only | the same | nothing |
| `**`, `*`, `?`, leading dot, byte-exact and case-sensitive | the same | nothing |
| No slash: any depth. Slash before the end: anchored. Trailing slash: only what lies below | the same | nothing |
| A match on a leading directory covers the path | the same | nothing |
| Errors: empty, leading slash, `..`, backslash, `[`, leading `!`, joined `**`, empty segment | the same | nothing |
| Nothing else is special, so a `.` segment is not an error | **rejected `.` with a kind of its own** | changed to the card, test first; undone after the review, see R-1 |
| Brace lists rejected by `Compile` | the same (`{` is the error) | nothing |
| Typed error with a kind and a byte position | the same, one kind for each cause | kept, see Assumptions |
| `CleanRel` rules; `Match` cleans first; a rejected path never matches | the same | nothing |
| Work bounded by pattern segments times path segments | the same; stars inside a segment are bounded too | nothing |
| Every test the card names, under its exact name | all there | nothing |

- One gap in the tests: a matcher whose `*` gives way by single bytes passed them. The row `*??ab` in
  `should_match_exactly_one_character_when_pattern_has_question_mark` closes it. The code was right already,
  so that row was never red against it; the changed copy of the code is what it was seen to fail on.

## Red run

Command: `go test -count=1 ./internal/glob`

Runs 1 and 2 belong to commit `a208286`, runs 3 and 4 to the fixes after the review.

1. The whole suite against a stub (`Compile` accepts everything, `Match` is always false, `CleanRel` returns
   an empty string). The first implementer's log has it, and the second one ran it again with the final tests
   and a new stub in a scratch copy. Exit status 1, no panic, no compile error. 24 of the 25 subtests of
   `TestMatch`, `TestMatchCost`, `TestCompile`, `TestPatternError` and `TestCleanRel` fail, and so do all 138
   seeds of `FuzzMatch`. The one that passes is `should_match_nothing_when_pattern_has_a_dot_segment`, which
   a matcher that always says no satisfies; run 2 shows it failing. Key lines:

   ```
   --- FAIL: TestMatch/should_match_nested_file_when_pattern_has_leading_double_star
       Compile("**/auth/**").Match("auth/mw.go") = false, want true
   --- FAIL: TestCompile/should_reject_pattern_when_it_contains_parent_segment
   --- FAIL: TestCleanRel/should_return_error_when_path_is_absolute_or_escapes_the_root
   ```

2. The `.` segment, against the code as it was taken over. Exit status 1, two subtests fail:

   ```
   --- FAIL: TestMatch/should_match_nothing_when_pattern_has_a_dot_segment
       Compile("./a/b") error = glob: pattern "./a/b", byte 0: "." segment: write the pattern without it, want none
   --- FAIL: TestCompile/should_return_typed_error_when_pattern_is_empty_absolute_backslashed_or_unsupported
       Compile("a/./b") error = glob: pattern "a/./b", byte 2: "." segment: write the pattern without it, want none
   ```

3. R-1, the new tests against the committed code, to which only the unused constant `KindDotSegment` was added
   so that they compile. Exit status 1. The new subtest fails for all five patterns, and so does the new check
   in `FuzzMatch` that an accepted pattern can match:

   ```
   --- FAIL: TestCompile/should_reject_pattern_when_it_contains_dot_segment
       Compile("./.github/workflows/**") error = <nil>, want a *PatternError
   --- FAIL: FuzzMatch/seed#127
       Compile("./.github/workflows/**").Match("./.github/workflows/xx/x") = false, want true
   ```

4. R-2, R-3 and R-4 are gaps in the tests; the code was right. So the new rows were never red against the
   shipped code. The six changes to `glob.go` that the review describes were applied one at a time in a scratch
   copy. With the committed tests all six pass. With the new rows each one fails on its assertion:

   | Change | Test that now fails |
   |---|---|
   | R-2 (1) `matchName` resumes at the mismatch | `should_match_any_run_of_characters_when_segment_has_stars` |
   | R-2 (2) `matchSegments` resumes at the mismatch | `should_match_any_number_of_directories_when_double_star_is_in_the_middle` |
   | R-3 (1) literal comparison before the `*` case | `should_match_as_usual_when_path_has_stars_in_its_names` |
   | R-3 (2) `**` not special when the path segment is `**` | `should_match_as_usual_when_path_has_stars_in_its_names` |
   | R-4 (1) last `**` kept before a trailing slash | `should_match_everything_below_when_pattern_names_a_directory` |
   | R-4 (2) `!` refused at the start of a later segment | `should_return_typed_error_when_pattern_is_empty_absolute_backslashed_or_unsupported` |

## Green run

Same command after the fixes, exit status 0: `ok github.com/vscarpenter/Signalbox/internal/glob`. With `-v`, all
26 subtests and all 148 fuzz seeds pass, and nothing is skipped.

## Checks

All run again on the code after the review fixes, Go 1.27.5 on linux/amd64:

- `gofmt -l cmd internal` prints nothing. `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` and
  `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox` exit 0.
- `go test -run='^$' -fuzz=FuzzMatch -fuzztime=30s ./internal/glob`: PASS, 4,157,254 executions, no failure,
  no file left in the worktree.
- Statement coverage of `internal/glob`: 100 percent. Imports: `errors`, `fmt`, `path`, `strings`,
  `unicode/utf8`.
- Two reference matchers, kept outside the repository: one is plain recursion over the rules, the other a
  regular expression built from the pattern. They agree with `Match` on 10,749,256 random pairs (1,399,685 of
  them matches), now with `*` and `**` in the paths as well, and on 748,264 pairs from every short pattern over
  a small alphabet (66,137 matches).
- 68 single changes to `glob.go`, one at a time in a scratch copy: the tests notice every one. The list is the
  earlier one of 61, adapted to the rejected `.` segment, with the six from the review. That the earlier list
  was noticed in full did not show that the tests were complete: the review found six changes outside it.
- Longest function: 35 lines (`FuzzMatch`); in `glob.go` 25 lines.
- Not run: `make fmt-check && make test`, which the card names. There is no Makefile on this branch yet. The
  commands above are what those targets are planned to run.

## Deviations

- Size. `glob.go` has 286 lines (165 without comments and blank lines) and `glob_test.go` 518 (446), so the
  task passes the limit of 400 changed lines. The reasons are the tables, which hold one path that matches and
  one that does not for each rule, and the doc comments that state the dialect for the callers. The card's
  split point (`CleanRel` and its tests second) was not used: `Match` cannot be right without the cleaning
  step, and one subject is easier to review in one piece. No test was cut. The ruling is the owner's; see R-7.
- The card's list of `Compile` errors does not name the `.` segment and the `{`. Both are rejected here. The
  card should be amended, because M2-21 shows the kinds to the person who saves a pattern.
- The card mentions a line in `tasks/v1-plan/todo.md`. That file is not in the repository, so nothing was
  ticked off there.

## Last verified state

2026-12-26, branch `feat/glob-matcher`, on top of `develop` at `12b845c`: commit `a208286` and the review fixes
after it. The code, the tests and this file are committed together, and every check above passed on that
content. Nothing calls the package yet.

## Open decisions

None blocks this task.

- Rejecting a `.` segment goes beyond the letter of the card (R-1). It was decided here as the review
  recommends, because it is the choice that fails loudly. To change it, drop leading `.` segments from the
  pattern in `Compile`; accepting them unchanged would bring the silent miss back.
- Size over the limit of 400 changed lines (R-7): the owner's answer to plan decision D-01 is still open.
- Case on volumes that ignore case. Matching is case-sensitive, so on a default macOS volume
  `.GitHub/workflows/ci.yml` may name a protected file and not match. The review of the spec left this
  undecided and unverified, and no task in the plan has it. It has to be settled where paths are made
  relative to the repository (M2-47) or here.

## Next action

A look at the review fixes, if the coordinator wants one. Then the merge into `develop`, which is not this
task's to do.

## Review

Independent review of commit `a208286` on 2026-12-26: no blocking finding, three important, four nits. R-1 to R-4
were reproduced on the committed code. R-5 and R-6 were reproduced on the fixed code, whose matching is the same.

| Id | Severity | Action | Evidence |
|---|---|---|---|
| R-1 `.` segment accepted, and the pattern then protects nothing | important | fixed: rejected with `KindDotSegment`; the two rows that pinned the old behaviour are now rejections; `FuzzMatch` checks that every accepted pattern can match | red run 3 |
| R-2 a wrong backtracking step passes the tests | important | fixed: the rows `**/a/a/b` on `a/a/a/b` and `*aab` on `aaab` | red run 4 |
| R-3 no path in the tests contains a star | important | fixed: a subtest with `config/*ab` and `docs/**/y/x`, and comments that say why the wildcard cases come first | red run 4 |
| R-4 `a/**/` and `a/!x` untested | nit | fixed: one row each | red run 4 |
| R-5 "no pattern can stall a caller" is too strong | nit | fixed in the doc comment of `Match` and in this file; the limit itself is deferred to M2-21 | measured, see below |
| R-6 the zero `Pattern` matches everything, a nil one panics | nit | fixed: the type comment says so. The behaviour is unchanged | reproduced in a scratch test |
| R-7 over 400 lines | nit | deferred to the owner (plan decision D-01) | 804 lines of code and tests after the fixes |

R-2: the optional reference matcher inside `FuzzMatch` was not added. It would add to a change that is already
over the size limit, and the rows notice both faults. The reference comparison was repeated outside the
repository instead.

R-5, measured here: `**/` + `a/` 50,000 times + `b` (100 KB) on a path of 200 KB took 22 s. `*` + 50,000 `a` +
`b` on a name of 100 KB took 4.3 s. 10 KB on 20 KB took 0.26 s, 1 KB on 2 KB took 4 ms, and `**/auth/**` on a
path of 1 MB took 29 ms. The message of commit `a208286` still says that a pattern with many stars cannot stall
a caller. That holds for the number of stars and not for the length; the commit is not rewritten.

## Follow-ups

- M2-21 (the policy routes, which check each pattern with `glob.Compile` on save): also limit the length of a
  pattern and the number of patterns in a list. `Compile` limits neither. A limit of 1 KB for a pattern keeps
  one match on a path of 2 KB at about 4 ms. The task that adds path claims (M3-02) plans such limits already.
- The card of M0-04, for the coordinator: add the `.` segment and `{` to its list of `Compile` errors.
