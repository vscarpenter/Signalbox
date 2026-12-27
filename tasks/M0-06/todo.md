# M0-06 · Build the development-only hook payload recorder

Risk: routine. A development tool outside the product binary. It writes only to a directory that a person names, and
no public interface, stored data, dependency or CI workflow changes. The one way it could hurt is a raw payload, which
can hold secrets, that ends up in git. So it is off by default, refuses a directory inside a git work tree, and writes
its files with mode 0600.

Branch: `chore/hook-recorder`, created from `develop` at `6d27daf`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## chore/hook-recorder` and nothing else.

## Goal

A person can record what Claude Code really sends to a hook, and return a prepared answer, with a small tool that is
not part of the product binary.

## Scope

- `tools/hookrecorder`: package `main`, the standard library and `internal/clock` only.
- `Makefile`: the target `recorder`, which builds `bin/hookrecorder` with cgo off.
- One word in a comment of `cmd/signalbox/main.go` that the new program made untrue.
- This file.

## Out of scope

- Sanitising and committing recordings. Nothing that the tool writes is committed here.
- The checklist that tells a person how to use the tool, and running it in a Claude Code session.
- A delay, a crash or a missing-binary mode.
- Any command or flag in the `signalbox` binary.
- Registering the recorder as a hook anywhere.

## Plan

- [x] Read the brief, the card, the notes of M0-03 and M0-45, and the code
- [x] Record the branch and `git status`; write this file
- [x] Stub, tests, red run
- [x] Implementation, green run
- [x] `Makefile` target; before and after
- [x] Rules broken one at a time in a copy, to show that a test notices
- [x] Project checks; self-review; staged diff inspected; commit

## Acceptance criteria

1. `make recorder` writes `bin/hookrecorder`, `go version -m bin/hookrecorder` shows `CGO_ENABLED=0`, and
   `git status --porcelain` does not list the binary.
2. With `SIGNALBOX_RECORD_DIR` unset, `printf '{}' | bin/hookrecorder; echo $?` prints `0` and nothing else.
3. With the variable set, the payload is written byte for byte to `<utc-time>-<event>-<n>.json`, next to a sidecar
   `<same stem>.meta.json`. Both have mode 0600 whatever the umask, and no recording overwrites another.
4. A directory that is missing, is not a directory, cannot be written, or is inside a git work tree gets no file.
5. No value of any environment variable except `AI_AGENT` appears in a file name or a sidecar.
6. The tool prints nothing and exits 0, also on an internal error and a panic. The one exception is a prepared reply for
   the event of the payload: its text goes to stdout exactly, and its exit code is the exit status.
7. No non-test file under `tools/hookrecorder` imports `os/exec`, and `go list -deps ./cmd/signalbox` does not name the
   recorder.
8. `make fmt-check` and `make test` exit 0.

## Red run

Go 1.27.5 on linux/amd64.

- Makefile, before the change: `make recorder` stops with `No rule to make target 'recorder'`.
- Recorder: `go test -race -count=1 -tags=integration -v ./tools/hookrecorder/...` against a stub that compiles, records
  nothing and returns 0. 15 subtests fail on their assertions:
  - `should_emit_prepared_reply_and_exit_code_when_reply_file_matches_event`: `exit code = 0, want 2`
  - `should_name_the_utc_time_the_event_and_the_number_when_the_time_has_another_zone`:
    `fileStem = "PreToolUse", want "20260301T123005.000045Z-PreToolUse-12"`
  - `should_keep_the_file_inside_record_dir_when_event_name_has_path_separators`:
    `event "../../etc/passwd" puts the file in /etc`
  - `should_write_payload_byte_for_byte_when_record_dir_is_set`: `files = []`, want the payload and the sidecar
  - `should_describe_the_call_in_the_sidecar_when_a_payload_is_recorded`: the sidecar does not exist
  - `should_record_the_event_of_the_first_argument_when_the_payload_names_none`: `files = []`
  - `should_record_under_event_unknown_when_stdin_is_empty_or_not_json`: `files = []`
  - `should_cut_the_payload_and_say_so_when_it_is_longer_than_the_cap`: the recording does not exist
  - `should_create_files_with_mode_0600_when_umask_is_permissive`: the recording does not exist
  - `should_keep_every_payload_when_twenty_recorders_run_at_the_same_instant`: `0 files, want 40`
  - `should_list_names_and_no_values_when_environment_has_claude_variables`: `sidecars = [], want one`
  - `should_record_the_ai_agent_value_and_no_other_value_when_it_is_set`: `sidecars = [], want one`
  - `should_stay_silent_and_exit_zero_when_reply_file_is_missing_malformed_or_names_another_event` and
    `should_accept_the_exit_code_when_it_is_0_or_255`: `sidecars = [], want one`
  - `should_refuse_when_record_dir_is_inside_a_git_work_tree`: its last step, the directory next to the work trees, gets
    no recording
- The other tests expect silence, so they pass on this stub. "Rules broken on purpose" shows that they can fail.

## Green run

- The same command passes with the implementation. One test came after the red run:
  `should_record_under_event_unknown_when_the_first_argument_is_empty`; it fails when that rule is broken in a copy.
- `make recorder` builds `bin/hookrecorder`, `go version -m` shows `CGO_ENABLED=0`, and `git status --porcelain` does not
  list it.

## Rules broken on purpose

A script outside the repository broke one rule at a time in a copy, 54 in all, among them each check of the directory,
the reply file, the environment and the exit status. A test failed for all 54, and the unchanged control passed. The
first round had one survivor, a relative directory that was not made absolute; the test of that case now starts two
levels below `.git` and notices it.

The 54 had a gap: none of them touched a recording that fails half way, and no test covered that path. The review found
it (R-1). The set now has 13 more, among them the five changes that the review names. All 67 were run on the code after
the fixes. A test failed for each of them, and the control passed.

After the verification, nine changes to `readPayload`, the `truncated` mark and the cut of the event name ran the same
way on the final code. A test failed for all nine, and the control passed. Two of the nine are noticed only by a new
test: the event name cut before it is reduced, and a payload one byte over the cap that is not marked.

## Checks

Run again after the fixes of the review. All exit 0 in the worktree:
`gofmt -l cmd internal tools` (prints nothing), `go vet ./...`, `go build ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`, `go test -race -count=1 ./...`,
`make fmt-check`, `make vet`, `make test`, `make test-nocgo`, `make build`, `make recorder`, and
`go test -race -count=20 -tags=integration ./tools/hookrecorder`. `go list -deps ./cmd/signalbox | grep -c hookrecorder`
prints `0`. Only `binary_integration_test.go` imports `os/exec` under `tools/hookrecorder`.

Run again after the changes that followed the verification, with the last line of each:

| Command | Last line |
|---|---|
| `make fmt-check` | no output, exit 0 |
| `make test` | `ok github.com/vscarpenter/Signalbox/tools/hookrecorder 5.690s` |
| `make test-nocgo` | `ok github.com/vscarpenter/Signalbox/tools/hookrecorder 0.912s` |
| `make recorder && go version -m bin/hookrecorder \| grep CGO_ENABLED` | `build CGO_ENABLED=0` |
| `go test -race -count=1 -tags=integration ./tools/hookrecorder/...` | `ok github.com/vscarpenter/Signalbox/tools/hookrecorder 5.693s` |
| `go list -deps ./cmd/signalbox \| grep -c hookrecorder` | `0` |

`git status --short` lists no file in `bin/`.

The built binary was also run by hand with a scratch directory: unset, set, and with a directory inside this work tree.
The tool was not registered as a hook anywhere, and no Claude Code session was started.

Not verified:

- That Claude Code passes the payload on stdin as its hooks reference says, that a hook process sees the variables, and
  what Claude Code does with a reply. The spikes settle this.
- macOS.
- A real file system without modes, such as vfat. A failing `fchmod` was simulated with a seccomp filter. A file system
  that accepts the call and ignores it would go unnoticed.

## Proposed edit to AGENTS.md

Not made here: changing that file needs an explicit request. This command now works from the repository root and could
join its command list:

- `make recorder`: `bin/hookrecorder`, with cgo off. It is a development tool and not part of the product. Neither
  `make build` nor `make test` runs this target; `make test` does run the tests of the tool.

## Review

An independent review of commit `803caf9` had one important finding and four nits. All five were reproduced and fixed.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: no test covers a recording that fails half way | IMPORTANT | Fixed, tests only | The shipped behavior was right. Each of the five changes now fails a test: payload cut by a file size limit, sidecar that cannot be written, stdin that breaks off after the cap, and the unit test `TestFill` for the errors of write and close |
| R-2: the payload is written although its mode could not be set | NIT | Fixed | With `fchmod` failing, the file held 32 bytes before and holds 0 now |
| R-3: a cut payload that names its event is filed as `unknown`, with an untrue note | NIT | Fixed | The note is now `ignored: the payload was cut`. The file name still comes from the first argument or is `unknown`, and the comment at the top of `main.go` says so |
| R-4: the reply file is read without a limit | NIT | Fixed | Only a regular file of at most 1 MiB is read. A FIFO (it hung) and `/dev/zero` (out of memory, exit 2) now give exit 0, a full recording and the note `ignored: the reply file cannot be read` |
| R-5: the integration tests fail without a hint when `TMPDIR` is in a work tree | NIT | Fixed | `TestMain` stops with the directory, the reason and what to do; before, 35 tests failed |

Red run, `go test -race -count=1 -tags=integration -v ./tools/hookrecorder/...` with the new tests against the behavior of
`803caf9`. That behavior already had the function `fill`, moved out of `writeNew` unchanged, so that the tests compile:

- `should_write_nothing_when_the_mode_cannot_be_set`: `written = "data", want ""`
- `should_ignore_the_reply_and_say_why_when_the_payload_was_cut`: the reply is
  `ignored: the payload does not name the event of the reply`
- `should_ignore_the_reply_file_when_it_is_larger_than_1_MiB`: `reply file of 1048577 bytes: exit code = 2, want 0`
- `should_record_and_stay_silent_when_the_reply_file_is_a_fifo`: `exit code = -1`, killed after 10 seconds

The tests for R-1 passed in that run, as expected; the broken copies show that they can fail. The first version of two
tests built its input wrongly (`fmt` refuses a width over a million). The green run showed it for one of them. Both were
corrected before the red run above.

Green run: the same command passes with the fixes.

### After the verification

An independent verification of the branch at `7b3041a` passed and left six minor points. All six are closed.

| Point | Action | Evidence |
|---|---|---|
| 1: the notes leave out size figures | Notes | "Size" under Deviations now has every figure of `git diff --numstat develop...HEAD`, the reworded line in `cmd/signalbox/main.go` among them |
| 2: 12 more broken rules and 66 in all | Notes | The log of that run has 67 lines that start with `noticed`: 54 of the first set and 13 for R-1 to R-5 (6, 1, 1, 4 and 1). It has no survivor |
| 3: no proposed edit to `AGENTS.md` | Notes | The section above. `AGENTS.md` is unchanged |
| 4: no test pins that the event name is reduced first and cut afterwards | Test only | The shipped behavior was right. `should_keep_the_event_name_when_64_characters_that_are_dropped_come_first` fails on a copy with the order swapped |
| 5: a failed recording can also leave a complete payload next to an empty or cut sidecar | Comment and notes | Reproduced under `ulimit -f 1` with 301 arguments: exit 0, a payload of 32 bytes and a sidecar of 1024 bytes that does not parse. The comment at the top of `main.go` and "Notes for later tasks" name it |
| 6: on a terminal the recorder waits for end-of-input twice | Fixed, test first | On a pseudo-terminal, 2 seconds after the first end-of-input: before, still running and no file; now, exit 0 and both files |

Failing output of the new tests:

- Point 4, `go test -race -count=1 -run '^TestFileStem$' ./tools/hookrecorder` in the copy with the order swapped:
  `fileStem("///…/PreToolUse") = "20260301T123005.000045Z-unknown-1", want "20260301T123005.000045Z-PreToolUse-1"`
  (64 slashes, shortened here)
- Point 6, `go test -race -count=1 -tags=integration ./tools/hookrecorder/...` before the fix:
  `should_read_stdin_to_its_end_once_when_the_payload_is_shorter_than_the_cap`:
  `payload "": stdin was read to its end 2 times, want 1`, and the same for a payload of 32 bytes

The first version of the reader in that test embedded a `*strings.Reader`. `io.Copy` then used its `WriteTo` and never
called the `Read` that counts, so the test passed on the old code. The red run showed it, and the output above is from
the corrected test. `should_mark_the_payload_truncated_when_it_is_one_byte_longer_than_the_cap` is new as well and pins
both sides of the cap. It passed before the fix, as expected. Both commands pass on the final code.

## Follow-ups

None. No finding was declined or deferred.

## Deviations

- `run` takes the environment as a list of entries and not as a lookup function, because the sidecar lists names.
- `main` asks for SIGPIPE before it calls `run`. Without that, a reply to a stdout whose reader has gone ends the process
  with a signal and not with exit 0.
- The comment on `os.Exit` in `cmd/signalbox/main.go` said "the only call in the module". It now says "in this program".
- The card goes further than the outline block and is followed: the prefix is `CLAUDE` and not `CLAUDE_`, and the value
  of `AI_AGENT` is written.

Size, from `git diff --numstat develop...HEAD`:

- 394 lines in the four non-test Go files under `tools/hookrecorder` (280 without comments and blank lines).
- 6 lines added to the `Makefile`.
- 1 comment line reworded in `cmd/signalbox/main.go`, a file outside the card's scope. The new program has an `os.Exit`
  call of its own, which made the comment untrue (see above). The line replaces another, so it adds none.

That is 400 lines of production code, exactly the limit of 400 per change; a count that includes the reworded line gives
401. There is no room left: any further line needs a removal. The fixes after the verification are counted. They added no
line, because the sentence about the reply file in the comment at the top of `main.go` was wrapped again to make room.

Not counted: 902 lines of test code, a fixture of 1 line and these notes. The tests are longer than the card's estimate of
540, because the silent paths and the failures half way need a case each.

## Assumptions

None is confirmed by the owner.

- A reply needs all three fields. A misspelled `exit_code` is then reported as malformed and not taken as 0.
- Only an event that the payload names can match a reply. One that comes from the first argument does not.
- A payload that cannot be read to the end is not recorded. One over 32 MiB is read to the end, so that the sender does
  not see a broken pipe, and `payload_bytes` is its full size. It never gets a reply.
- The argument list is recorded as it is. A person who puts the value of a variable into the hook command records it.

## Resuming From Here

- Last verified state: 2026-12-26, branch `chore/hook-recorder`, on top of `6d27daf`. The findings of the independent
  review are fixed, and an independent verification passed at `7b3041a`. Its six minor points are closed in the two
  commits after that, and the checks above ran on the final code. Nobody else has read those two commits yet. Nothing is
  pushed.
- Open decisions, none of which blocks this task: whether to make the proposed edit to `AGENTS.md`.
- Next action: merge into `develop`, which has moved on since `6d27daf`; this branch does not hold those commits.
- Notes for later tasks:
  - The comment at the top of `tools/hookrecorder/main.go` describes the use, and the type `sidecar` in `files.go` the
    fields. `reply` is `used`, or a text that starts with `none:` or `ignored:` and gives the reason.
  - A recording that failed half way leaves a payload without a sidecar, and that payload can be empty or cut. It can also
    leave a complete payload next to a sidecar that is empty or cut; a file size limit did this, and a full disk probably
    does too. Treat a payload whose sidecar is missing, empty or does not parse as a failed recording. The sanitiser
    should not take it as a fixture.
  - A reply file has to be a regular file of at most 1 MiB. The sidecar says when it was not used, and why.
  - A relative `SIGNALBOX_RECORD_DIR` counts from the working directory of the hook, so the checklist should ask for an
    absolute path.
  - In a shell command that Claude Code 2.1.358 started, `AI_AGENT` was set to `claude-code_2-1-358_agent`. That is not
    evidence for a hook process.
