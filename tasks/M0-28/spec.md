# M0-28 · HTTP server skeleton with JSON errors

Risk: high. Public interface: statuses, the shape of an error, limits and the end of the server are what the UI, the CLI
and the hook rely on.

Area specs: [`tasks/wire-contract-v1/`](../wire-contract-v1/spec.md), above all
[`routes.md`](../wire-contract-v1/routes.md) sections 2, 3.2, 4 and 5, and
[`tasks/security-baseline/spec.md`](../security-baseline/spec.md) sections 3.5, 4.2 and 11.3. They win where this file
and they differ. Router: [ADR-0003](../../docs/adr/0003-standard-library-router.md). Gate: "Gate M0-18 record" in
[`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area specs as they are on `develop` at `0800fa5`, under the
owner's standing approval and not in the owner's own words.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the
change.

Split: the package has more than 400 lines of production code. This task delivers the routing, the error answers, the
server with its settings, the listener and the recovery. M0-51 adds the ordered shutdown, the request id and the body
limit; the section "What M0-51 adds" is its part of this spec. The review read both parts as one change, before its
fixes and before the split.

Until M0-51 is merged, an answer has no `X-Request-Id`, a body has no limit, nothing answers 503, and nothing outside
the package can close the listener. So nothing may add a row to the route table, serve, or start M0-29 before it. The
orchestrating session merges both tasks one right after the other and pushes once.

## Goal

`internal/api` provides the server that every endpoint sits on, with one route table, JSON errors for every `/api`
failure, panic recovery and safe timeouts, so that a later handler adds a table row and behaves the same way under
failure.

## Inputs / Outputs

### The package from outside

| Name | Contract |
|---|---|
| `New(Options) *Server` | Builds the server with the rows of the route table. It panics when `Clock` or `ReportPanic` is missing and when two patterns conflict: both are mistakes in the code that show at start-up. |
| `Options.Clock` | The clock of the write deadlines. The connection compares them with real time, so behind a listener this is always `clock.System()`, and never the clock of the simulator or of the data. With such a clock every answer can be cut, without a report or a log line. Server time in an answer comes from a clock of its own. |
| `Options.ReportPanic` | Gets a `PanicReport` for each recovered panic: the value and the stack. It is the only place where the panic text goes. A panic of the reporter itself is dropped, because it could repeat that text, and the request still gets its 500. M1-11 makes it a redacting logger. |
| `(*Server).Listen(address) (net.Addr, error)` | Takes a literal loopback IP address with a port; port 0 picks a free one. Returns the bound address. Every other address is `ErrNotLoopback`, before any call to the system. The error of a busy port comes back as the system gave it, and no other port is tried. |
| `(*Server).Serve() error` | Answers requests on that listener until it ends, and returns why. |

Inside the package the later tasks use the row type and `writeError`.

### Limits and timeouts

| Setting | Value | Source |
|---|---|---|
| Time to read the headers | 5 s | Finding V2-23, "about 5 s" |
| Idle connection | 2 minutes | This task's choice. A page that polls or loads assets keeps its connection, and a closed laptop does not hold one for long. |
| Header values | 500, `Host` included | The default of `net/http` in Go 1.27 (`Server.MaxHeaderValueCount`), left as it is. No client of the contract comes near it. |
| Header size | 64 KiB | This task's choice. A browser sends the cookies of every program on the same host name, whatever its port, so a developer's browser can send more than a few KiB. `net/http` adds 4 KiB of its own to the limit. |
| Default write deadline | 90 s from the arrival of the request | This task's choice, see the next section |
| Server-wide write timeout | None | Finding V2-23: it would end every stream and long poll |
| Body | None before M0-51 | `routes.md` section 3.2 |

### The default write deadline

This answers point 29 of the second read across the specs (`tasks/cross-review-2/todo.md`). `routes.md` section 2.5
takes the stream, the wait, the hook, the backup and the two diff routes out of the default. The value is sized for
the slowest of the others, with every wait at its limit:

| Route | What the request waits for | Sum |
|---|---|---|
| `POST /api/v1/repos` | At most eleven git calls of 5 s each (`tasks/collectors/spec.md` sections 4.1 and 5.1): G2 for the path, G3, G2 for the first entry of the list, G7, G6 for its target and for the four other names of a default branch, G5, G8. Once 2 s for the pipes of a git that was killed, since a call that times out ends the registration. 5 s for a locked database (`busy_timeout`). | 62 s |
| The same, if M1-17 skips a candidate for the default branch whose name is not valid (point 6 of the open points in `tasks/cross-review-2/todo.md`) | G5 can then run for all six candidates and not for one: five calls more, 25 s | 87 s |
| `POST /api/v1/tasks/upsert` | G2 and G3 when the worktree is not known yet, 5 s each; 2 s; 5 s | 17 s |
| `POST /api/v1/escalations/{id}/resolve`, `POST /api/v1/tasks/{id}/merge-review` | HEAD, 2 s; 2 s; 5 s | 9 s |
| `POST /api/v1/repos/{id}/purge` | The checkpoint after the commit, 5 s. No document bounds the transaction before it. | open |
| Every other ordinary route | The database, 5 s | 5 s |

90 s is above the largest sum, also in the worst reading. A higher value costs little: it only bounds how long a client
that stopped reading holds its connection. A lower one would end a slow registration without an answer although the
repository may be stored. `net/http` clears the deadline after each answer, so it does not reach the next request of the
connection. The deadline bounds the write of the answer. It does not cancel the handler, so each route still needs the
deadlines of its own calls, and a registration needs one of its own below 90 s.

### Routing

`routes.go` holds the row type (method, path with `{name}` wildcards, handler), the table and the one function that
registers patterns. The table is empty until M0-33. Beside the rows that function registers only the catch-all `/api/`,
by the constant `apiCatchAll`.

- The catch-all asks the router under each method of the table, and `HEAD`, whether another pattern matches the path.
  With a match the answer is 405 and `Allow` lists those methods in alphabetical order, otherwise 404.
- In front of the router the JSON 404 answers a path that is `/api`, or starts with `/api/` and differs from its
  cleaned form. Both are read from the decoded path. It also answers a path that starts with `/api/` only after
  decoding, such as `/api%2Fv1/meta`: the router sees one segment there and would answer in plain text (run on Go
  1.27.5).
- The rule keeps `..` and a slash at either end out of a wildcard. An encoded slash inside a segment stays:
  `/api/v1/tasks/a%2Fb` reaches its handler with the id `a/b`, and the id check of the handler refuses it.
- Outside `/api` nothing is registered, and the router answers as it does by itself until M0-37.

### Order around a handler

Recovery; default write deadline; path check; router; handler. M0-51 and M0-29 add their steps to this order.

### Error answers

| Code | Status | Written when |
|---|---|---|
| `NOT_FOUND` | 404 | Unknown or unclean path |
| `METHOD_NOT_ALLOWED` | 405 | The path exists under another method |
| `INTERNAL_ERROR` | 500 | A panic |

One function writes `ErrorEnvelope`. It takes the status from the one table, which M1-03 completes. A code without a
status is a mistake in the code and ends as `INTERNAL_ERROR`. An error answer drops the headers `Content-Length`,
`Content-Encoding`, `ETag` and `Last-Modified` that a handler set for the answer it had planned. Every other header
stays, because the headers of M0-29 will be among them. Every error answer sets `Cache-Control: no-store`, the default
of `routes.md` section 2.4 for each answer under `/api`: a handler may have set a long life for the answer it had
planned.

## Constraints

- Standard library, `internal/clock` and `internal/domain` only. `go.mod` does not change. The package imports neither
  `internal/store` nor `internal/stream`.
- `http.Error` and `http.TimeoutHandler` are not used. Every wrapper of a response writer has `Unwrap`.
- Time comes from the injected clock. `net/http` measures its own two timeouts on the real clock.
- No message, header or answer repeats a panic text or a value of the request.
- Tests listen on `127.0.0.1` with port 0, or on none. Tests with a socket are in the integration tier.

## Edge cases

| Case | Behavior |
|---|---|
| A panic before anything is sent | 500 with a fixed message. The report has the value and the stack. |
| A panic after a part of the answer: a written byte, a final status or a flush | Reported. Nothing is added, and the connection is cut, so that the client sees a failure and not a short answer that looks whole. An informational status (1xx) is no part of the answer. 101 is: `net/http` takes it as final. |
| `http.ErrAbortHandler` | Passed on to `net/http`, which cuts the connection. No report and no envelope. |
| A handler that takes the connection with `Hijack` | It closes the connection itself, also when it panics. No route of `routes.md` does this. |
| A second `Listen` | An error; the first listener stays. |
| A path outside `/api` that is cleaned to one inside, such as `//api/v1/meta` | The router redirects with 307, as ADR-0003 keeps it. |

Answers of `net/http` itself have no envelope and no `X-Request-Id`. Run on Go 1.27.5 with the settings above:

| Request | Answer |
|---|---|
| A header block of up to 67 KiB | Passes |
| One of 68 KiB and more | 431, `text/plain` |
| More than 500 header values, `Host` included, whatever their size | 431, `text/plain` |
| A malformed header; no `Host` in HTTP/1.1 | 400, `text/plain` |
| `OPTIONS *` | 400 without a body, from the router, after the middleware. So M0-29 checks its `Host`. |
| An unknown `Transfer-Encoding` | 501, `text/plain` |
| An `Expect` header other than `100-continue` | 417 without a body and without a content type |
| `HTTP/2.0`, `HTTP/0.9` or `HTTP/3.0` in the request line | 505, `text/plain` |

Rollback: two reverts, the merge of M0-51 first and then the one of this task. No other package uses this one yet.

## Out of scope

| Item | Owner |
|---|---|
| The ordered shutdown, the request id and the body limit | M0-51 |
| `Host`, fetch metadata, `Origin`, content type, the security headers, and `Cache-Control` on an answer that is no error | M0-29 |
| The meta, snapshot and stream routes; the write deadline of each event | M0-33 |
| The broker | M0-30 |
| The static handler and the embedded UI | M0-37 |
| `serve`, signals, the message and the exit code for a busy port, the runtime file, the shutdown deadline | M0-35 |
| The full table, listed rows without a handler, the status of every other code, a start-up failure for a missing limit | M1-03 |
| Decoders and `INVALID_JSON` | M1-04 |
| Redacted logging of the panic report and of `http.Server.ErrorLog` | M1-11 |
| The Unix socket | M2-04 |

## Data-loss recovery

Not applicable. The package stores nothing.

## Acceptance criteria and verification steps

All tests are in `internal/api`. "I" marks the integration tier, with a real listener. The numbers 17 to 28 and 30 are
with M0-51.

| # | Criterion | Proved by |
|---|---|---|
| 1 | An unknown path under `/api` is the JSON 404. | `should_return_json_404_when_api_path_is_unknown` |
| 2 | An unclean path under `/api` is the JSON 404 and never a redirect. | `should_return_json_404_when_api_path_is_not_clean`, `should_leave_the_path_to_the_router_when_it_is_outside_api` |
| 3 | A wrong method is the JSON 405 with the methods in `Allow`; `HEAD` works on a `GET` row. | `should_return_json_405_with_allow_header_when_method_is_wrong`, `should_leave_head_out_of_allow_when_the_path_has_no_get`, `should_serve_head_when_the_row_is_a_get` |
| 4 | A row gets its request with the path values, and the real table builds. | `should_call_the_handler_with_path_values_when_a_row_matches`, `should_build_the_router_when_the_real_table_is_registered` |
| 5 | No file but `routes.go` registers a pattern, and that file only rows and the catch-all. | `should_fail_when_a_registered_pattern_is_missing_from_the_route_table`, `should_find_no_other_registration_when_the_package_is_scanned`, and the other cases of `TestRegistrationScan` |
| 6 | Every error answer of the package is `application/json`, with the code and status of `routes.md`: unknown path, unclean path, wrong method, panic. M0-51 adds two. | `should_answer_with_code_and_status_of_the_contract_when_a_request_fails` |
| 7 | An error answer has no header of the planned answer, and `Cache-Control: no-store`. A code without a status or a text that is no JSON ends as `INTERNAL_ERROR`. | `should_drop_headers_of_the_planned_answer_when_an_error_is_written`, `should_return_internal_error_when_an_error_answer_cannot_be_written` |
| 8 | A panic gives the envelope without the panic text, and the reporter gets the value and the stack. | `should_return_internal_error_envelope_when_handler_panics`, `should_return_internal_error_envelope_when_handler_panics_with_nil`, I: `should_return_internal_error_envelope_when_handler_panics_after_an_informational_status` |
| 9 | After a part of the answer nothing is added and the client sees a cut answer. | `should_abort_and_add_nothing_when_handler_panics_after_a_part_of_the_answer`, I: `should_cut_the_connection_when_handler_panics_after_a_part_of_the_answer` |
| 10 | `http.ErrAbortHandler` reaches `net/http` without a report. | `should_abort_without_a_report_when_handler_panics_with_err_abort_handler` |
| 11 | Timeouts, header limit and `DisableGeneralOptionsHandler` are set, and no server-wide write timeout. | `should_set_header_and_idle_timeouts_and_no_write_timeout_when_server_is_built` |
| 12 | Each request has the default write deadline from its arrival, and a handler can clear it and flush through the middleware. | `should_set_the_default_write_deadline_when_a_request_arrives`, I: `should_allow_flush_and_write_deadline_through_middleware_when_handler_uses_response_controller`, I: `should_cut_the_answer_when_the_default_write_deadline_has_passed` |
| 13 | A missing option stops the start. | `should_panic_when_a_required_option_is_missing` |
| 14 | Only a literal loopback address is accepted, and nothing listens after a refusal. | `should_refuse_to_listen_when_address_is_not_loopback`, I: `should_accept_every_literal_loopback_address_when_listening` |
| 15 | The bound address is reported. A busy port is the error of the system. | I: `should_report_the_bound_address_when_port_zero_is_given`, I: `should_return_the_error_of_the_system_when_the_port_is_busy` |
| 16 | `Serve` without a listener and a second `Listen` are errors. `Serve` returns the error of a listener that ends by itself. | `should_return_an_error_when_serve_is_called_without_a_listener`, I: `should_keep_the_first_listener_when_listen_is_called_twice`, I: `should_return_the_error_from_serve_when_the_listener_ends_by_itself` |
| 29 | A panic of the reporter or of the middleware changes nothing for the client, and no log line of `net/http` has the text. | I: `should_return_internal_error_envelope_when_the_reporter_panics`, `should_return_internal_error_envelope_when_the_middleware_panics` |

Checks, from the repository root. Each exits 0, except the last four, which print nothing:

```sh
go test -race ./internal/api/...
go test -race -tags=integration ./internal/api/...
make ci
grep -rn 'http\.Error(' internal/api
grep -rn '4310' internal/api
go list -deps ./internal/api | grep -E 'internal/(store|stream)'
git diff --stat develop...HEAD -- go.mod go.sum
```

## What M0-51 adds

The contract of M0-51. Its own `tasks/M0-51/spec.md` has the scope and the checks, and links here.

### Names

| Name | Contract |
|---|---|
| `Options.CloseStreams` | `[]func()`, called in step 2 of the shutdown. |
| `Options.CloseLast` | `[]func() error`, called in step 4, in the order given. M0-35 passes the store here. |
| `(*Server).Shutdown(ctx) error` | The four steps below. |
| `(*Server).Serve() error` | Returns nil when the shutdown begins. Any other end stays an error. |
| `PanicReport.RequestID` | The id of the request, and empty for a closer of the shutdown |

Inside the package the later tasks then also use `writePayloadTooLarge`, `answerBodyOverLimit`, `requestID` and the
long-lived context of the server. A row gets a body limit in bytes, with the values of `routes.md` section 3.2.

### Order and error answers

Request id; recovery; default write deadline; (the request checks of M0-29); shutting-down check; path check; router;
body limit of the row; handler. This is the order of `routes.md` section 2.2. Only the request id is outside the
recovery, and it cannot panic.

| Code | Status | Written when |
|---|---|---|
| `PAYLOAD_TOO_LARGE` | 413 | The body is over the limit of the row; `limitBytes` is that limit |
| `SHUTTING_DOWN` | 503 | A request reaches the chain between step 1 and step 3 of the shutdown |

`PayloadTooLargeError` has a writer of its own, with the status from the same table and the same rules for the headers.

The request id comes from `crypto/rand.Text`, without injection: it cannot fail, no branch depends on the value, and the
id is in no body and in no stored row.

### Shutdown

1. Stop accepting: the server is marked as shutting down, and the listener closes.
2. Close the streams: the long-lived context is cancelled, then each function of `CloseStreams` runs. The context comes
   first, so that a closer that waits for its streams cannot block.
3. Drain: requests in flight finish, until the deadline of the caller. When the deadline passes first, the base
   context of all requests is cancelled and every connection is closed. Closing also ends a handler that waits for a
   body.
4. Each function of `CloseLast` runs, also after a deadline that passed and after a closer that failed.

A closer of step 2 or 4 that panics counts as one that failed. The panic goes to `ReportPanic`, the steps go on, and the
result has a fixed error that does not repeat the panic.

The result joins the error of closing the listener, the error of the deadline and the errors of the closers. A second
call runs no step again. It waits for the first and returns the same result, or the error of its own context when that
ends before the first call is done.

### Edge cases of M0-51

| Case | Behavior |
|---|---|
| A handler that ignores its context at shutdown | `Shutdown` returns at the deadline with its error, after step 4. The handler's goroutine lives on until it returns; its connection is closed. |
| A request on an open connection between step 1 and step 3 | The shutting-down envelope. |
| A request on an open connection after step 3 has begun | No answer: `net/http` closes the connection and calls no handler (read in its source, and run). It closes idle connections at the start of step 3. A client sees a closed connection, as after the end of the daemon. |
| A connection that was opened and has sent nothing, as a browser opens one ahead of time | `net/http` counts it as busy for its first 5 s. It delayed a shutdown by 5.3 s (run). So the deadline that M0-35 gives should be well above 5 s. |
| `Shutdown` before `Listen` or before `Serve` | The steps run. A later `Listen` is refused with `http.ErrServerClosed`, and a later `Serve` returns at once. |
| A body of exactly the limit | Passes. |
| A declared length over the limit | 413 before the handler runs, with `Connection: close`. The answer goes out at once, also when the body never comes. With `Expect: 100-continue` the client is not asked for the body. After the answer `net/http` still reads up to 256 KiB of the body, so a client that neither sends nor closes keeps its connection, and a shutdown then runs to its deadline. |
| Any other answer to a request whose body does not come, such as the JSON 404 | `net/http` reads up to 256 KiB of the body before it sends the header. So the client gets nothing while it holds the body back, and a shutdown runs to its deadline. |
| A chunked body over the limit | The handler gets a `*http.MaxBytesError` from its read, and `answerBodyOverLimit` turns it into the 413. The connection closes after the answer. |
| A chunked body over the limit that the handler never reads | The answer of the handler stands. Nothing is kept in memory; `net/http` drops up to 256 KiB and then closes the connection. |
| A body that stops arriving | No timeout ends it: a read deadline would also end streams and long polls (`net/http` reads ahead while a handler runs). The handler waits until the client goes or the shutdown closes the connection. |
| A row without a body limit | Its limit is 0, so every body is refused. M1-03 makes this a start-up failure. |
| An id sent by the client in `X-Request-Id` | Ignored. |
| Requests at the same time | Each has an id of its own: 130 random bits. |

### Criteria of M0-51

| # | Criterion | Proved by |
|---|---|---|
| 6 | The error answers for a body that is too large and during the shutdown are like the others. | `should_answer_with_code_and_status_of_the_contract_when_a_request_fails` |
| 16 | A `Listen` after the shutdown has begun is an error. | `should_refuse_to_listen_when_shutdown_has_begun` |
| 17 | A request in flight completes with its context alive, a request between step 1 and step 3 gets the envelope, a later one gets no answer, and a new connection fails. | I: `should_finish_in_flight_request_and_refuse_new_ones_when_shutdown_starts`, I: `should_answer_shutting_down_when_a_request_arrives_between_the_first_and_the_third_step` |
| 18 | The steps run in the order listener, streams, drain, final closers, and the result is nil before the deadline. | I: `should_run_shutdown_steps_in_order_when_a_long_request_is_open` |
| 19 | When the deadline passes, the base context ends, the result is the deadline error and the final closers have run. | I: `should_cancel_base_context_when_drain_deadline_passes` |
| 20 | A handler that ignores its context, or waits for a body, does not hold `Shutdown`. | I: `should_return_when_a_handler_ignores_its_context`, I: `should_end_a_handler_that_waits_for_a_body_when_drain_deadline_passes` |
| 21 | A second `Shutdown` runs no step again. | `should_run_each_step_once_when_shutdown_is_called_again`, `should_return_the_first_result_when_a_later_call_has_no_time_left`, `should_return_its_own_deadline_error_when_a_second_shutdown_waits` |
| 22 | Every final closer runs, also after one that failed or panicked, and all their errors are in the result, beside the one of the listener. | `should_run_every_final_closer_when_one_fails`, `should_run_every_final_closer_when_a_closer_panics`, `should_return_the_error_when_the_listener_does_not_close` |
| 23 | `Serve` returns nil when the shutdown begins, and at once after it. Closing the listener twice is no error. | I: `should_return_nil_from_serve_when_shutdown_begins`, I: `should_return_nil_from_serve_when_shutdown_came_first`, I: `should_close_without_an_error_when_the_listener_is_closed_twice` |
| 24 | Every answer has an id that the server made, also a panic answer, and its report has the same one. | `should_return_a_request_id_when_any_response_is_written` |
| 25 | Ids made at the same time differ. | `should_make_different_ids_when_requests_arrive_at_the_same_time` |
| 26 | A body over the limit is the 413 with the limit, for a declared length without a call of the handler, and for a chunked body. | `should_reject_body_with_payload_too_large_when_over_route_limit`, `should_pass_the_whole_body_when_it_is_exactly_the_limit`, `should_refuse_every_body_when_the_row_has_no_limit`, `should_leave_the_answer_to_the_handler_when_a_read_fails_for_another_reason` |
| 27 | The connection closes after the 413 of a chunked body. A body that nobody reads does not change the answer. | I: `should_close_the_connection_when_a_chunked_body_is_over_the_limit`, I: `should_keep_the_answer_and_close_the_connection_when_a_long_body_is_never_read` |
| 28 | A client that waits for `100 Continue` is not asked for a body that is too large, and is asked for one that fits. | I: `should_not_ask_for_the_body_when_its_declared_length_is_over_the_limit` |
| 30 | The 413 for a declared length does not wait for the body. | I: `should_answer_at_once_when_a_body_over_the_limit_never_comes` |

### Data loss

The final closers always run, also after a deadline that passed and after a closer that failed or panicked. That lets
M0-35 close its database in order.
