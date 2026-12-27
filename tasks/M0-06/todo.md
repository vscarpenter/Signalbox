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

## Checks

All exit 0 in the worktree: `gofmt -l cmd internal tools` (prints nothing), `go vet ./...`, `go build ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `go mod tidy -diff`, `go test -race -count=1 ./...`,
`make fmt-check`, `make vet`, `make test`, `make test-nocgo`, `make build`, `make recorder`, and
`go test -race -count=20 -tags=integration ./tools/hookrecorder`. `go list -deps ./cmd/signalbox | grep -c hookrecorder`
prints `0`. Only `binary_integration_test.go` imports `os/exec` under `tools/hookrecorder`.

The built binary was also run by hand with a scratch directory: unset, set, and with a directory inside this work tree.
The tool was not registered as a hook anywhere, and no Claude Code session was started.

Not verified:

- That Claude Code passes the payload on stdin as its hooks reference says, that a hook process sees the variables, and
  what Claude Code does with a reply. The spikes settle this.
- macOS.

## Deviations

- `run` takes the environment as a list of entries and not as a lookup function, because the sidecar lists names.
- `main` asks for SIGPIPE before it calls `run`. Without that, a reply to a stdout whose reader has gone ends the process
  with a signal and not with exit 0.
- The comment on `os.Exit` in `cmd/signalbox/main.go` said "the only call in the module". It now says "in this program".
- The card goes further than the outline block and is followed: the prefix is `CLAUDE` and not `CLAUDE_`, and the value
  of `AI_AGENT` is written.

Size: 348 lines of production Go with comments (250 without comments and blank lines) and 6 in the `Makefile`, under the
limit of 400. Not counted: 681 lines of test code. That is more than the card's estimate of 540, because the silent
paths need a case each.

## Assumptions

None is confirmed by the owner.

- A reply needs all three fields. A misspelled `exit_code` is then reported as malformed and not taken as 0.
- Only an event that the payload names can match a reply. One that comes from the first argument does not.
- A payload that cannot be read to the end is not recorded. One over 32 MiB is read to the end, so that the sender does
  not see a broken pipe, and `payload_bytes` is its full size.
- The argument list is recorded as it is. A person who puts the value of a variable into the hook command records it.

## Resuming From Here

- Last verified state: 2026-12-26, branch `chore/hook-recorder`, on top of `6d27daf`. The implementer ran the checks
  above on the committed code. An independent review and a verification follow; their results are recorded by whoever
  acts on them. Nothing is pushed.
- Open decisions: none that block this task.
- Next action: independent review of `git diff develop...chore/hook-recorder`.
- Notes for later tasks:
  - The comment at the top of `tools/hookrecorder/main.go` describes the use, and the type `sidecar` in `files.go` the
    fields. `reply` is `used`, or a text that starts with `none:` or `ignored:` and gives the reason.
  - A payload without a sidecar is a recording that failed half way. The sanitiser should not take it as a fixture.
  - A relative `SIGNALBOX_RECORD_DIR` counts from the working directory of the hook, so the checklist should ask for an
    absolute path.
  - In a shell command that Claude Code 2.1.358 started, `AI_AGENT` was set to `claude-code_2-1-358_agent`. That is not
    evidence for a hook process.
