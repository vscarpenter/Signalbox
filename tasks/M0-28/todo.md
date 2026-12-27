# M0-28 · Build the HTTP server skeleton with JSON errors and ordered shutdown

Risk: high. Public interface: the statuses, the shape of an error, the limits and the shutdown are what the UI, the CLI
and the hook rely on. No data can be lost: the package opens no file and no database. The closers that it calls at the
end of a shutdown belong to its caller.

Branch: `feat/http-skeleton`, created from `develop` at `3d6abcf`, checked out in a linked worktree. Recorded before the
first edit: `git status --short --branch` printed `## feat/http-skeleton` and nothing else.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `3d6abcf`. It approves the area
  specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of the
  specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them. `git diff 0800fa5 HEAD`
  prints nothing for the three files below, so this task read the approved text.
- Area specs: [`routes.md`](../wire-contract-v1/routes.md) sections 2, 3.2, 4 and 5,
  [`stream.md`](../wire-contract-v1/stream.md) section 2, and the
  [security baseline](../security-baseline/spec.md) sections 3.5, 4 and 11.3.
- Decision record: [ADR-0003](../../docs/adr/0003-standard-library-router.md), status Accepted.
- Task spec: [`spec.md`](spec.md). Card: M0-28 in `tasks/v1-plan/cards-M0.md`.

## Goal

`internal/api` is the server that every endpoint sits on: one route table, JSON errors for every `/api` failure, panic
recovery, request ids, body limits, safe timeouts and an ordered shutdown. A later handler adds a row and inherits this.

## Scope

- The server with its timeouts, the header size limit and the default write deadline of each request
- `Listen` for a literal loopback address, `Serve`, and `Shutdown` in four steps
- `internal/api/routes.go`: the row type, the one function that registers patterns, the JSON 404 and 405
- The two writers of an error answer and the table of their statuses
- Recovery, the shutting-down check, the request id, the body limit of a row
- A scan that keeps the registration of patterns in `routes.go`

## Out of scope

The list with owners is in `spec.md`.

## Plan

- [x] Read the brief, the card, the area specs, ADR-0003, the notes of the gate, of M0-02 and of M0-21
- [x] Record the branch and `git status`; write this file
- [x] Ask `net/http` what it answers by itself with the chosen settings
- [x] Task spec, committed alone
- [x] Part 1, routing and errors: stubs, tests, red run; then the code
- [x] Part 1, server, listener, recovery: stubs, tests, red run; then the code
- [x] Part 2, shutdown: stubs, tests, red run; then the code
- [x] Part 3, request id and body limit: stubs, tests, red run; then the code
- [ ] Every rule broken on purpose in a copy, and a test notices
- [ ] Project checks; self-review; staged diff inspected; commits

An independent review and a verification follow. The fixer or the orchestrating session records their results.

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- The defaults of the area specs apply.
- The numbers that no document gives are this task's choice. `spec.md` lists them with the reason.

## Red run

Go 1.27.5 on linux/amd64. Each step has a commit of its own with the tests and stubs that compile, before the commit with
the code. The command is `go test -race -count=1 ./internal/api`, with `-tags=integration` from the second step on.

Step 1, routing and errors: the router has the rows and no catch-all, the error writer writes nothing, the scan finds
nothing. Exit 1, 11 tests fail, among them:

- `should_return_json_404_when_api_path_is_not_clean`, for `GET /api/v1//meta`: `status = 307, want 404`
- `should_return_json_404_when_api_path_is_unknown`: `Content-Type = "text/plain; charset=utf-8", want application/json`
- `should_return_json_405_with_allow_header_when_method_is_wrong`: `body "Method Not Allowed\n": jsontext: invalid
  character 'M' at start of value`
- `should_fail_when_a_registered_pattern_is_missing_from_the_route_table`: `registrations = [], want
  ["stream.go:4: HandleFunc" "stream.go:5: Handle"]`
- `should_drop_headers_of_the_planned_answer_when_an_error_is_written`: `status = 200, want 404`

Step 2, server, listener and recovery: the stub of `Listen` opens a free loopback port whatever the address is, the server
has no settings, and a panic is swallowed. Exit 1, 17 tests fail, among them:

- `should_refuse_to_listen_when_address_is_not_loopback`: `Listen("0.0.0.0:0") = 127.0.0.1:34637, <nil>, want the error
  "not a literal loopback IP address with a port"`
- `should_return_the_error_of_the_system_when_the_port_is_busy`: `error = <nil>, want the one of net.Listen for a busy
  port`
- `should_return_internal_error_envelope_when_handler_panics`: `status = 200, want 500`
- `should_abort_and_add_nothing_when_handler_panics_after_a_part_of_the_answer`: `panic that reaches net/http = <nil>, want
  net/http: abort Handler`
- `should_cut_the_connection_when_handler_panics_after_a_part_of_the_answer`: `answer = 200 "part", want the client to see
  that it was cut`
- `should_set_the_default_write_deadline_when_a_request_arrives`: `deadlines = [], want only 2026-12-27 09:01:30 +0000 UTC`
- `should_cut_the_answer_when_the_default_write_deadline_has_passed`: `answer = 200 "meta", want none`
- `should_set_header_and_idle_timeouts_and_no_write_timeout_when_server_is_built`: `header timeout 0s, idle timeout 0s,
  want 5s and 2m0s`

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
- `should_close_the_connection_when_a_chunked_body_is_over_the_limit`: `next request of the connection = 200 "meta", want
  it closed`
- `should_not_ask_for_the_body_when_its_declared_length_is_over_the_limit`: `answer to 1025 bytes = 100 "" <nil>, want 413
  at once`

Three tests of this step pass with the stubs too, because they say what the limit must leave alone. The trials below
cover them.

The first run with the code corrected two tests. One sent a body to a `GET` row, whose limit is 0. The other took a
timeout for a closed connection, and passed after ten seconds: `net/http` answers 413 with `Connection: close` at once
and then waits for the declared body. The test now reads that header, the checks for a closed connection no longer
accept a timeout, and `spec.md` has the case.

## Green run

The same command after the commit with the code, exit 0:

- Step 1: all tests pass.
- Step 2: all tests of both tiers pass.
- Step 3: all tests of both tiers pass, also with `-count=40`.
- Step 4: all tests of both tiers pass, also with `-count=40`.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final verification until Fable is available again on 2027-01-01.

## Last verified state

Parts 1 to 3: the tests of both tiers pass under the race detector.

## Next action

The trials, then the project checks.
