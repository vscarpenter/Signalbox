# M0-51 · Ordered shutdown, request id and body limit

Risk: high. The contract is [`spec.md`](spec.md), with the section "What M0-51 adds" of
[`tasks/M0-28/spec.md`](../M0-28/spec.md). The orchestrating session split this task off M0-28 on 2026-12-27, under the
plan's rule for a task that goes over 400 lines of production code. The next upkeep of the plan adds its card, and lets
M0-29, M1-11 and M2-04 depend on this task in place of M0-28.

Branch: `feat/http-shutdown`, stacked on `feat/http-skeleton` at `78d1f2c`, in a linked worktree. `git status` was clean
before the first edit.

## Plan

- [x] Spec first, in a commit of its own
- [x] Bring the code and its tests back with `git revert` of `bd46244`, which only took this part out
- [x] Green run, trials and project checks
- [ ] Verification together with M0-28, by an agent that wrote no part of them
- [ ] Merge into `develop` directly after M0-28, with one push for both, so that no pushed state lacks this part

## Size

By `wc -l`, against `feat/http-skeleton`: 230 lines of production code more, from 360 to 590. `git diff --numstat`
counts 249 added and 19 removed: `shutdown.go` 85, `body.go` 48, `request_id.go` 29, and 87 added lines in `server.go`,
`listen.go`, `errors.go`, `recovery.go` and `routes.go`. Tests: 850 lines more, from 930 to 1780.

## Red run

Go 1.27.5 on linux/amd64. This is the work on M0-28 before the split. Each step has a commit of its own with the tests
and stubs that compile, before the commit with the code. The command is `go test -race -count=1 -tags=integration
./internal/api`.

Step 3, the shutdown: `Shutdown` does nothing and returns no error. Exit 1, 14 tests fail, among them:

- `should_run_shutdown_steps_in_order_when_a_long_request_is_open` and
  `should_cancel_base_context_when_drain_deadline_passes`: `read of an idle connection = ... i/o timeout, want it closed
  by the drain`
- `should_answer_shutting_down_when_a_request_arrives_between_the_first_and_the_third_step`: `answer = "", want the code
  SHUTTING_DOWN`
- `should_return_when_a_handler_ignores_its_context`: `Shutdown = <nil>, want the error of the deadline`
- `should_run_every_final_closer_when_one_fails`: `steps = [], want ["stream 1" "stream 2" "last 1" "last 2" "last 3"]`
- `should_run_each_step_once_when_shutdown_is_called_again`: `error = <nil>, want the one of the closer`
- `should_refuse_to_listen_when_shutdown_has_begun`: `Listen = 127.0.0.1:46397, <nil>, want http: Server closed`

The first run with the code showed that one test expected something `net/http` does not do:
`should_finish_in_flight_request_and_refuse_new_ones_when_shutdown_starts` sent a request during the drain and got no
answer in place of the envelope. The spec was corrected in a commit of its own, and then the test. One test was added
later, before its code: `should_return_the_error_when_the_listener_does_not_close`, `error = <nil>, want the port stays
open`.

Step 4, the request id and the body limit: the stubs give no id and limit nothing. Exit 1, 6 tests fail, among them:

- `should_return_a_request_id_when_any_response_is_written`: `GET /api/v1/none: status 404, ids [], want 404 and one id
  of the server`
- `should_make_different_ids_when_requests_arrive_at_the_same_time`: `id "" is empty or was given to another request`
- `should_reject_body_with_payload_too_large_when_over_route_limit`: `status = 200, want 413`
- `should_close_the_connection_when_a_chunked_body_is_over_the_limit`: `next request of the connection = 200 "meta",
  want it closed`
- `should_not_ask_for_the_body_when_its_declared_length_is_over_the_limit`: `answer to 1025 bytes = 100 "" <nil>, want
  413 at once`

Three tests of this step pass with the stubs too, because they say what the limit must leave alone. The trials cover
them.

The first run with the code corrected two tests. One sent a body to a `GET` row, whose limit is 0. The other took a
timeout for a closed connection. The checks for a closed connection no longer accept a timeout.

For the review, `1afc6dd` has the tests and `f5beea0` the code. Against the code before it, exit 1:

- `should_run_every_final_closer_when_a_closer_panics`: `the panic "the text of the panic" left Shutdown`, `error of a
  later call = <nil>`, and `steps = ["stream 1"], want ["stream 1" "stream 2" "last 1" "last 2"]`
- `should_answer_at_once_when_a_body_over_the_limit_never_comes`: `answer = 0 "" ... i/o timeout, want 413
  PAYLOAD_TOO_LARGE`
- `should_return_the_first_result_when_a_later_call_has_no_time_left`: `error = context deadline exceeded, want the one
  of the closer`

`should_end_a_handler_that_waits_for_a_body_when_drain_deadline_passes` has a second case, a cancelled context. The code
was right. On a copy that closes the connections only after a deadline the case fails: `waited 10s for the end of the
read`.

## Green run

The same command after each commit with code, exit 0, also with `-count=40`.

## Trials

A script outside the repository changed one thing at a time in a copy and ran both tiers under the race detector. The
notes of M0-28 have the runs before the split. After the revert, on the whole, the 19 changes of the fixer fail a test
each, and of the 32 changes of the reviewer 25 do. The 113 changes of the implementer ran on `f5beea0`, which differs
from this code only in the place of one test, and each failed a test.

One more is noticed since then: "a status counts as sent just before it is sent". `net/http` panics for a status over
999, and with that change the client got a cut connection in place of the 500. The orchestrating session added the row
"status that net/http refuses" to `should_return_internal_error_when_an_error_answer_cannot_be_written`. It passes on
the code and fails on a copy with the change (status 200, want 500). So 26 of the 32 are noticed.

No test notices the other 6 changes of the reviewer's list. They stay:

| Change | Why it stays |
|---|---|
| The base context ends only after a deadline that passed | After a whole drain no request is left that could notice it |
| `stopped` is closed at the end and not with `defer` | It mattered while a panic of a closer could leave the function. None can now. |
| A write counts only when it worked | A write that fails means a lost connection |
| The report comes after the answer | The contract does not order the two |
| The shutting-down check is outside the recovery | It only writes an envelope and cannot panic |
| `Listen` passes on the text of the address and not the parsed one | Both name the same address, which was checked before |

## Review

The findings of the review of M0-28 that are about this part. The others are in `tasks/M0-28/todo.md`.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: a closer that panics skips the closers after it, and the next `Shutdown` reports success | important | fixed: `runCloser` recovers, reports the panic and gives a fixed error, for both lists | Red run above. The reviewer's probe now sees every step run and the same error from both calls. |
| R-7: the 413 for a declared length waits for the body | nit | fixed: `Connection: close` before the answer. The rows in `spec.md` of M0-28 are corrected. | Red run above. The connection still holds a shutdown until its deadline, as the row says (run). |
| R-8: a later `Shutdown` whose context has ended returns one of two errors at random | nit | fixed: it looks at the result first | Red run above. The probe got the first result 200 times out of 200. |

## Differences from the card and the area specs

- The shutting-down envelope. The card gives it to every request after step 1. Once step 3 has begun, `net/http` closes
  a connection on which a request arrives and calls no handler. So the envelope exists between step 1 and step 3, and
  later the client sees a closed connection. Section 4 of `routes.md` says so now (R-11).
- Step 2 cancels the long-lived context first and then calls the closers. The card names them in the other order. A
  closer that waits for its streams would block otherwise.
- After a deadline that passed, `Shutdown` also closes every connection. The card names only the base context, and a
  handler that waits for a body does not notice that one.

## Checks

On this branch, with the code of the commit that adds this file, all exit 0: `go vet ./...`, `go build ./...`,
`go test -race -count=1 ./...`, `go test -race -count=1 -tags=integration ./internal/api/...` and the same with
`-count=40`, `CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, `make fmt-check`, `make vet`, `make test`,
`make test-nocgo`, `make mod-check`, `make adr-check`, `make ci`.

These print nothing: `gofmt -l cmd internal tools`, `grep -rn 'http\.Error(' internal/api`,
`grep -rn '4310' internal/api`, `go list -deps ./internal/api | grep -E 'internal/(store|stream)'`,
and `git diff --stat develop...HEAD -- go.mod go.sum`. `git diff a831c37 HEAD -- internal/api` prints one row of a test
table and nothing else: the code is the one from before the split, with its package comment.

`git merge-tree` merges each of the two branches into `develop` at `3292098` without a conflict. On both merged trees
`go vet ./...`, `go build ./...`, `go test -race -count=1 ./...` and the integration tests of `internal/api` exit 0.

Not checked: macOS, where the read of a connection that the drain closed may give `ECONNRESET` in place of the end
(`waitForDrain` in the tests), and a release of Go other than 1.27.5.

## Deviations

- There is no second red run on this branch. The tests of this part do not compile without its code, and the red runs
  above are the ones of M0-28, against stubs or against the code before a fix.
- The row "status that net/http refuses" was added after the code, by the orchestrating session and not by the fixer.
- No dependency was added.

## Notes for later tasks

- M0-29: the request checks go between the write deadline and the shutting-down check in `install`.
- M0-33: a stream waits on `longLived` beside the context of its request.
- M0-35: `Serve` returns nil when a shutdown begins, so wait for `Shutdown`. Its deadline should be well above 5 s,
  because `net/http` waits that long for a connection that has sent nothing. The closers get no deadline, so they must
  return by themselves. A closer that panics gives an error from `Shutdown`, and its text goes to `ReportPanic` only.
- M1-03: a limit of 0 refuses every body today. Refuse a row without a limit at the start.
- M1-04: a decoder gives the error of its read to `answerBodyOverLimit` first. No timeout ends a body that stops
  arriving.
- M2-39: a client that sends only the headers of a request with a body gets no answer but the 413 (edge cases in the
  spec of M0-28).

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

`6135f42`, verified on 2026-12-27 together with M0-28 by an Opus agent that wrote no part of them. Verdict: pass;
`tasks/M0-28/todo.md` has the result. The commit after it changes only the texts of this task, and nobody else has read
it.

## Next action

The orchestrating session merges this branch directly after M0-28 and pushes once. M0-29 comes next.
