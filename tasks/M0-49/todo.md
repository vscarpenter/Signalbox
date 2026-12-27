# M0-49 · Walk JSON documents and bound the copy of a tool input

Risk: high, secrets handling. The contract is [`spec.md`](spec.md). The orchestrating session split this task off M0-27 on
2026-12-27, at the split point of the card and under the plan's rule for a task that goes over 400 lines of production code.
The next upkeep of the plan adds its card.

Branch: `feat/redaction-json`, stacked on `feat/redaction` at `52bae8f`, in a linked worktree. `git status` was clean before
the first edit.

## Plan

- [x] Spec first, in a commit of its own.
- [x] Bring the code and its tests back with `git revert` of `3437184`, which removed this part and changed nothing else.
- [x] Green run, both fuzz targets, project checks.
- [x] Verification together with M0-27, by an agent that wrote no part of them.
- [ ] Merge into `develop` directly after M0-27, with one push for both, so that no pushed state lacks this part.

## Size

Production code by `wc -l`: `json.go` 245 and `toolinput.go` 55, together 300. Tests 422: `json_test.go` 220,
`toolinput_test.go` 176, `json_fuzz_test.go` 26. M0-27 keeps 287 (`redact.go` 118, `patterns.go` 169) and 698 lines of tests.

## Runs

All on 2026-12-27 with Go 1.27.5 on linux/amd64.

- First red run of M0-27, against a stub that returns its input: 19 of the 24 named tests that this part had before its verification failed on
  their assertions. For example `should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long`: `truncated false, counts
  map[], want true and map[sk_key:2]`. `should_change_nothing_when_a_filtered_document_is_walked_again` and
  `should_equal_the_unbounded_walk_when_a_tool_input_is_small` failed against a second stub, which returns the marker for every
  text and puts a space in front of every document. Two came with the review (below), and one is the half of a test that failed
  in that run (`should_give_identical_results_when_one_redactor_walks_for_many_goroutines`).
- Green on the restored package: every project check exit 0, every statement covered, `go test -race -count=1 ./...` exit 0.
- Fuzz runs with `go test -run '^$' -fuzz=<target> -fuzztime=60s ./internal/redact/`, all `PASS`:

  | Tree | `FuzzRedact` | `FuzzJSON` |
  |---|---|---|
  | `4852db3`, before the split | 39,154 executions | 95,466 executions |
  | `3437184` with the revert, in a scratch clone | 42,777 executions | 91,470 executions |

  Before the review, one target for both ran 300 seconds with `-fuzzminimizetime=10x`: 969,116 executions, `PASS`.
- Rules broken on purpose, on the restored package: 54 changes to the walker and the limits, one at a time. 51 fail a test, one
  does not compile, and two pass because they change no result: an object under a typed name starts as typed (each name in it
  sets that anew), and the window for a marker at the cut is one character wider.
- 15,000 built tool inputs, 297 of them cut, gave the copy of the walker of M0-14 (before the review). One difference was taken
  out of the comparison: that walker writes a carriage return as `\r`, this one as `\u000d`, as section 9.5 says.
- The reviewer walked 400,000 built documents: `JSON` accepts what `encoding/json` accepts, and the decoded values are the same.

### Time of a tool input of 26 MiB

Best of three runs each, while other tasks used the machine:

| Document | Before the fix of R-6 | After |
|---|---|---|
| An array of numbers | 0.4 s | 0.4 s |
| A member name of raw refused characters | 1.3 s | 0.2 s |
| The slowest text found as first value, nothing behind it | 2.2 s | 2.2 s |
| That value, then an array of numbers | 2.9 s | 2.7 s |
| That value, then that name | 3.9 s | 2.5 s |

The notes of M0-27 first had 0.45 s as the most, measured without a slow first value. The walker reads the whole document, also
behind the bound, to find out whether it is malformed. Section 9.7 has 2.1 s for the slowest payload, and M2-39 sets a time limit
from it: M0-50 measures again.

### On this branch

Run by the orchestrating session on 2026-12-27, after the revert:

- `git diff 4852db3 -- internal/redact` prints nothing.
- `gofmt -l internal` prints nothing, `go vet ./...` and `go test -race -count=1 ./internal/redact/` exit 0.
- `FuzzRedact` and `FuzzJSON`, 60 seconds each: exit 0, with 37,678 and 89,255 executions.

There is no second red run. The tests of this part do not compile without its code, and the red runs above are the ones of
M0-27, against stubs.

## Review

The independent review read the whole package on the branch of M0-27, before the split. Its findings about this part:

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: no test sees when the 4096-byte tail is measured on the unfiltered part | important | fixed in `5449f2e`: a second case in `should_leave_no_half_secret_when_the_bound_cuts_a_value` | The code was right, so the case was green from the start. With `len(part)` in place of `len(filtered)` every older test passes and this case fails. |
| R-4: strings in an array under a secret-like name stay | important | deferred to M0-50 | The form is in `tasks/M0-27/todo.md`, "For the security baseline", point 2. |
| R-6: a whole member name is written before the limit is looked at | minor | fixed in `5449f2e` | Red: `600003 bytes written, want at most 65552`. The loop goes on until the end of a marker fits behind the limit. If it stopped at the limit itself, a name that holds the marker there would be cut inside it, and `should_keep_the_marker_whole_when_the_copy_is_cut_inside_it` fails. |
| R-7: a zero `Redactor` lets every secret through | minor | fixed in `5449f2e`: `walk` calls the check as well | Red: `a zero Redactor: panic "", want one that names redact.New`, also for a document that never reaches `String`. |

## Verification

An Opus agent that wrote no part of the package verified M0-27 at `52bae8f` and this branch at `17e00b5` on 2026-12-27. M0-27
passed. This branch did not:

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| V-1: `ToolInput` panics when the string values use up exactly 131072 bytes and a value that is not empty follows, or when 1 to 3 bytes are left and the next character is longer. `cut` looked at the first byte of an empty text. | blocking | fixed: `cut` takes a negative length as 0 before it compares it | Red, on the code of `17e00b5`: `panic: runtime error: index out of range [0] with length 0` in `should_split_no_character_when_the_limit_is_inside_it` with a new row, `should_replace_the_next_value_when_the_bound_leaves_nothing_of_it` and `should_end_the_copy_at_the_value_that_does_not_fit_when_the_bound_is_anywhere`. The last one walks a small document at every bound, because fuzzed text never comes near the real one. Green after the fix. |
| V-2: the row "A tool input of megabytes" in `spec.md` did not say that a string value is written to its end before the cut | minor | fixed in the row | read |
| V-3: `make ci` is no target on this branch | minor | fixed in section 8 of `spec.md` | read |

The fault was there from the first version on. The review and both fuzz targets missed it.

The same agent verified the fix, `005465f`: pass, with one point on wording, which is taken up. Its reproductions give the
marker and a cut copy at the real limits and at every small one, also for typed names, arrays and secret-like names. No
other index or slice in the package can go out of range. No code changed after that.

## Deviations

1. The card has one fuzz target. There are two, because the plain filter stands alone in M0-27. `FuzzJSON` is not called
   `FuzzRedactJSON`: `-fuzz=FuzzRedact` would match both names, and Go refuses to fuzz two targets in one run.
2. Under the race detector some tests of this part take longer than 100 ms, the longest up to 1.4 s, because the limit of
   131072 bytes is tested at its real size. Without it none does.

## For the tasks that use the package

- M1-11: the rule for member names and the cut at 131072 bytes are here, unexported (`member`, `cut`, `maxRead`, `maxTail`).
  Export what the log handler needs, so that there is one copy of the rule. Its cut meets the case of V-1 too.
- M1-09: `isRefused` has the characters of section 12.2, unexported.
- M2-42: a typed name covers a string and the strings of an array, not the members of an object.
- M2-48: `ToolInput` takes the raw input. The hash is taken before, by the caller. Test the hook with a tool input whose
  string values end exactly at 131072 bytes (V-1).

## Last verified state

The commit that fixes V-1, run by the orchestrating session on 2026-12-27: `make fmt-check`, `make test` and
`make test-nocgo` exit 0, and so do 60 seconds of `FuzzJSON`. The verifier ran `make ci` and `make test-nocgo` on a trial
merge onto `develop` at `d2b7df1`: exit 0.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Next action

Both merges into `develop` and one push. M0-50 follows, before M0-32.
