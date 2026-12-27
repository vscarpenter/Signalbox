# M0-28 · Build the HTTP server skeleton with JSON errors

Risk: high. Public interface: the statuses, the shape of an error, the limits and the end of the server are what the UI,
the CLI and the hook rely on. No data can be lost: the package opens no file and no database.

Branch: `feat/http-skeleton`, created from `develop` at `3d6abcf`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/http-skeleton` and nothing else.

The card also has the ordered shutdown, the request id and the body limit. They are M0-51, on `feat/http-shutdown`,
which is stacked on this branch. The orchestrating session split them off on 2026-12-27, after the review, under the
plan's rule for a task that goes over 400 lines of production code. Everything up to "Review" was done on the whole.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `3d6abcf`. It approves the area
  specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of the
  specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them. `git diff 0800fa5 3d6abcf`
  prints nothing for the three files below, so this task read the approved text.
- Area specs: [`routes.md`](../wire-contract-v1/routes.md) sections 2, 3.2, 4 and 5,
  [`stream.md`](../wire-contract-v1/stream.md) section 2, and the
  [security baseline](../security-baseline/spec.md) sections 3.5, 4 and 11.3.
- Decision record: [ADR-0003](../../docs/adr/0003-standard-library-router.md), status Accepted.
- Task spec: [`spec.md`](spec.md). Card: M0-28 in `tasks/v1-plan/cards-M0.md`.
- This branch changes section 4 of `routes.md` once, in a commit of its own, as the orchestrating session decided on the
  review: which statuses `net/http` answers by itself, and that a request during the drain gets no answer. Sections 2.2
  and 5 do not contradict it and stay as they are.

## Goal

`internal/api` is the server that every endpoint sits on: one route table, JSON errors for every `/api` failure, panic
recovery and safe timeouts. A later handler adds a row and inherits this.

## Scope

- The server with its timeouts, the header size limit and the default write deadline of each request
- `Listen` for a literal loopback address, and `Serve`
- `internal/api/routes.go`: the row type, the one function that registers patterns, the JSON 404 and 405
- The writer of an error answer and the table of the statuses
- The recovery, which also holds back a panic of the reporter
- A scan that keeps the registration of patterns in `routes.go`

Out of scope: the list with owners is in `spec.md`.

## Plan

- [x] Read the brief, the card, the area specs, ADR-0003, the notes of the gate, of M0-02 and of M0-21
- [x] Record the branch and `git status`; write this file
- [x] Ask `net/http` what it answers by itself with the chosen settings
- [x] Task spec, committed alone
- [x] Routing and errors: stubs, tests, red run; then the code
- [x] Server, listener, recovery: stubs, tests, red run; then the code
- [x] Shutdown, request id, body limit: now with M0-51
- [x] Every rule broken on purpose in a copy, and a test notices
- [x] Independent review and its fixes
- [x] Move the shutdown, the request id and the body limit to M0-51; run everything on what is left
- [ ] Verification together with M0-51, by an agent that wrote no part of them
- [ ] Merge into `develop`, directly followed by M0-51, then one push

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- The defaults of the area specs apply.
- The numbers that no document gives are this task's choice. `spec.md` lists them with the reason.

## Red run

Go 1.27.5 on linux/amd64. Each step has a commit of its own with the tests and stubs that compile, before the commit
with the code. The command is `go test -race -count=1 ./internal/api`, with `-tags=integration` from the second step
on. Steps 3 and 4 are with M0-51.

Step 1, routing and errors: the router has the rows and no catch-all, the error writer writes nothing, the scan finds
nothing. Exit 1, 11 tests fail, among them:

- `should_return_json_404_when_api_path_is_not_clean`, for `GET /api/v1//meta`: `status = 307, want 404`
- `should_return_json_404_when_api_path_is_unknown`: `Content-Type = "text/plain; charset=utf-8", want application/json`
- `should_return_json_405_with_allow_header_when_method_is_wrong`: `body "Method Not Allowed\n": jsontext: invalid
  character 'M' at start of value`
- `should_fail_when_a_registered_pattern_is_missing_from_the_route_table`: `registrations = [], want
  ["stream.go:4: HandleFunc" "stream.go:5: Handle"]`
- `should_drop_headers_of_the_planned_answer_when_an_error_is_written`: `status = 200, want 404`

Step 2, server, listener and recovery: the stub of `Listen` opens a free loopback port whatever the address is, the
server has no settings, and a panic is swallowed. Exit 1, 17 tests fail, among them:

- `should_refuse_to_listen_when_address_is_not_loopback`: `Listen("0.0.0.0:0") = 127.0.0.1:34637, <nil>, want the error
  "not a literal loopback IP address with a port"`
- `should_return_the_error_of_the_system_when_the_port_is_busy`: `error = <nil>, want the one of net.Listen for a busy
  port`
- `should_return_internal_error_envelope_when_handler_panics`: `status = 200, want 500`
- `should_abort_and_add_nothing_when_handler_panics_after_a_part_of_the_answer`: `panic that reaches net/http = <nil>,
  want net/http: abort Handler`
- `should_cut_the_connection_when_handler_panics_after_a_part_of_the_answer`: `answer = 200 "part", want the client to
  see that it was cut`
- `should_set_the_default_write_deadline_when_a_request_arrives`: `deadlines = [], want only 2026-12-27 09:01:30 +0000
  UTC`
- `should_cut_the_answer_when_the_default_write_deadline_has_passed`: `answer = 200 "meta", want none`
- `should_set_header_and_idle_timeouts_and_no_write_timeout_when_server_is_built`: `header timeout 0s, idle timeout 0s,
  want 5s and 2m0s`

For the review, `1afc6dd` has the tests and `f5beea0` the code. Against the code before it, both tiers, exit 1:

- `should_return_internal_error_envelope_when_the_reporter_panics`: `no answer: Get "http://127.0.0.1:35571/...": EOF`
  and `the text of the panic is in the log or the answer: "... http: panic serving 127.0.0.1:58164: the text of the
  panic ..."`
- `should_return_internal_error_envelope_when_the_middleware_panics`: `reports = [], panic that reaches net/http = no
  time, want one report and none`
- `should_abort_and_add_nothing_when_handler_panics_after_a_part_of_the_answer`, status 101: `panic that reaches
  net/http = <nil>, want net/http: abort Handler`, and the envelope stood behind the 101
- `should_drop_headers_of_the_planned_answer_when_an_error_is_written`: `Cache-Control = ["public, max-age=31536000,
  immutable"], want no-store`. The check is in `wantJSON`, so every test of an error answer failed with it.

Where only the test was missing, the test ran against a copy with the change that the review describes, exit 1 each:

| Change | Test |
|---|---|
| The clean-path rule reads the escaped path | `should_return_json_404_when_api_path_is_not_clean`: `status = 200, want 404`, and the body `task ..` |
| The write deadline is computed once, when the server is built | `should_set_the_default_write_deadline_when_a_request_arrives`: `deadlines = [2026-12-27 09:01:30 +0000 UTC], want only 2026-12-27 10:01:30 +0000 UTC` |
| Private addresses pass, or link-local ones | `should_refuse_to_listen_when_address_is_not_loopback`: `Listen("192.168.255.254:0") = <nil>, ... cannot assign requested address, want the error "not a literal loopback IP address with a port"`, and the same for `169.254.1.1:0` |
| `net.Listen("tcp4", ...)` | `should_accept_every_literal_loopback_address_when_listening`: `Listen("[::1]:0") = listen tcp4: address ::1: no suitable address found, want it accepted` |

## Green run

The same command after each commit with code, exit 0. After the fixes of the review also with `-count=40`.

## Trials

A script outside the repository changed one thing at a time in a copy and ran both tiers under the race detector. The
unchanged control passed before and after each run.

- By the implementer, on the whole: 113 changes, and at least one test failed for each. They cover each status, header,
  constant, option, middleware and step of the shutdown, both limits of a body, and the scan itself. After the fixes
  the same 113 changes ran again, with the same result.
- Two earlier runs, with 102 and 107 changes, had found two gaps of this part, which are closed: `New` installs no
  handler, after which `net/http` would serve its global router, and the stack in the message of the 500.
- By the fixer, on the whole: 19 changes to what the fixes added, and a test failed for each.
- By the reviewer, on the whole: 32 changes, of which 12 went unnoticed. After the fixes 7 did, and since a test row
  that M0-51 brings 6 do. `tasks/M0-51/todo.md` has the last run and says why these 6 stay.
- By the fixer, on this part alone (`bd46244`): those of the changes above that apply here, 86 of them. 82 fail a
  test. 4 go unnoticed here: 3 are among the 6, and the test of the fourth, a status that counts before it is sent,
  comes with M0-51.

## Review

An independent agent reviewed the whole at `f71a8d8` on 2026-12-27: 6 important findings and 8 nits, none blocking.
The orchestrating session took all of them up. R-1, R-7 and R-8 are about code that is now in M0-51.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-2: a panic of the reporter reaches the log of `net/http` with the text of the first one, and the client gets no answer | important | fixed: `report` drops it, and the write deadline is set inside the recovery | Red run above. The reviewer's probe now gets the 500, and nothing is logged. |
| R-3: no document said that `Options.Clock` must be the real clock | important | fixed: the comment of the field, `spec.md`, and the notes for M0-33, M0-35 and M1-31 below | read |
| R-4: the clean-path rule could read the escaped path | important | the test has three encoded values of a wildcard; `spec.md` names `a%2Fb` | The code was right. Fails on the changed copy. |
| R-5: a write deadline counted from the start of the server | important | the clock moves between the start and each of three requests | The same |
| R-6: private and link-local addresses, and a listener without IPv6 | important | six more refusals; the accepting test skips only an address that the system does not have | The same |
| R-9: 101 did not count as a started answer | nit | fixed; one sentence on `Hijack` in the code and in `spec.md` | Red run above |
| R-10: an error answer kept the `Cache-Control` of the planned answer | nit | fixed: every error answer has `no-store` | Red run above |
| R-11: a request during the drain gets no answer | nit | no code; a sentence in section 4 of `routes.md` | `83f8d43` |
| R-12: the plain answers of `net/http`, and 505 was missing | nit | no code; the class in section 4 of `routes.md`, 505 in `spec.md` | `83f8d43`; 505 was run by the reviewer |
| R-13: keep the default write deadline of 90 s | nit | kept; `spec.md` has the case with 87 s, and there is a note for M1-17 | read |
| R-14: `spec.md` described the whole after the cut | nit | fixed with the split: `spec.md`, this file, the package comment | read |

Beside the findings, the reviewer noted that no test noticed a `Close` that is left out after a cancelled context. The
test for the deadline now has both cases (M0-51).

## Differences from the card and the area specs

- The write deadline is set inside the recovery. The card does not place it.
- The scan is proved on a tree in memory and not in a temporary directory, because a unit test writes no file.
- The differences about the shutdown are with M0-51.

## Checks

On this part alone, at `bd46244`, all exit 0: `go vet ./...`, `go build ./...`, `go test -race -count=1 ./...`, `go test
-race -count=1 -tags=integration ./internal/api/...` and the same with `-count=40`, `CGO_ENABLED=0 go build -o /dev/null
./cmd/signalbox`, `make fmt-check`, `make vet`, `make test`, `make test-nocgo`, `make mod-check`, `make adr-check`,
`make ci`.

These print nothing: `gofmt -l cmd internal tools`, `grep -rn 'http\.Error(' internal/api`, `grep -rn '4310'
internal/api`, `go list -deps ./internal/api | grep -E 'internal/(store|stream)'`, `git diff --stat develop...HEAD --
go.mod go.sum`, `git status --porcelain`.

On the whole, before the split, at `a831c37`: both tiers of `internal/api` exit 0. `tasks/M0-51/todo.md` has the project
checks of the whole.

Not checked: macOS, and a release of Go other than 1.27.5. The answers of `net/http` in `spec.md` can change with a
release. No browser and no real client has talked to the server yet.

## Deviations

- Size, and a split. The whole has 590 lines of production code by `wc -l`, over the limit of 400; the card estimates
  370. Its split point, the request id and the body limit, would leave too much in the first part, so the shutdown moved
  as well. One commit takes the three out of the code and the tests, `bd46244`, and M0-51 starts by reverting it.
- Size now, by `wc -l`: 360 lines of production code (`errors.go` 49, `listen.go` 45, `recovery.go` 75, `routes.go` 89,
  `server.go` 102) and 930 lines of tests. M0-51 brings 230 lines of production code more.
- No dependency was added.

## Notes for later tasks

- M0-51 merges before anything else that touches this package. Until then no task adds a row, serves, or starts M0-29.
- M0-29: put the request checks between the write deadline and the shutting-down check in `install`. A header that is
  set outside the recovery stays on every error answer; one that a handler sets for its own body does not. An error
  answer sets `Cache-Control: no-store` itself. The bound port is the one of the address that `Listen` returns.
  `OPTIONS *` reaches the middleware. Compare `r.Host`, which has the host of the URL for a request in absolute form.
- M0-33, M0-35 and M1-31: `Options.Clock` is the clock of the connection deadlines. Behind a listener it is always
  `clock.System()`, also in a daemon that runs with the manual clock or the simulator. Server time in an answer comes
  from a clock of its own.
- M0-33: add rows to `routes()`, with `row.pattern()` left as it is in `newRouter`, because the scan reads it. A stream
  clears the write deadline and sets one for each event, both through `http.ResponseController`.
- M0-37: an error answer has no long `Cache-Control`, whatever the static handler had set before.
- M1-03: complete `statusOf`, and refuse a row without a handler at the start.
- M1-11: `PanicReport` can hold secrets. `http.Server.ErrorLog` still writes to the standard logger, and `net/http`
  repeats there the value of a bad `Content-Length` that a handler sets. A panic of the reporter leaves no trace, so the
  logger has to catch its own.
- M1-17: a registration needs a deadline of its own below 90 s, because the write deadline cuts the answer and leaves
  the handler running. With G5 for all six candidates of the default branch the calls add up to 87 s.
- M2-04: the socket needs a listener of its own; `Listen` takes loopback addresses only.
- M2-62: a purge can take longer than the default write deadline of 90 s and may have to clear it.
- M2-65, the first run on macOS (from general knowledge, not run): 127.0.0.2 gives `EADDRNOTAVAIL`, which the test
  accepts, and a busy port is `EADDRINUSE`.
- M0-38 and M2-39: a client that sends its whole body before it reads does not see a 413 above 256 KiB, because
  `net/http` closes the connection after 500 ms. The client of Go and curl do see it; no browser was tried.
- An ordinary handler has to bound its work below 90 s, because the deadline cuts the answer and does not end the
  handler.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

`78d1f2c`, verified on 2026-12-27 together with M0-51 by an Opus agent that wrote no part of them. Verdict: pass. 34 of 35
criteria pass, all 14 findings of the review are fixed, and both merges into `develop` pass `make ci` and
`make test-nocgo` in a clone. The 35th is unverified: no test ran on macOS or with a release of Go other than 1.27.5.
Four minor points, all in texts. Three are taken up in this commit and in the last one of M0-51. The fourth stays: a
comment in `errors.go` speaks of headers that the middleware sets, and the first one comes with M0-51, which merges
directly after this task. Nobody else has read the commit with these texts.

## Next action

The orchestrating session merges this branch and M0-51 into `develop` and pushes once. M0-29 comes next.
