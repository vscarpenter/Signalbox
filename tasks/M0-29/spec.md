# M0-29 · Request security middleware

Risk: high. Authentication and permissions: until the operator session of M2-03, these checks are the only boundary in
front of every endpoint.

Area specs: [`tasks/security-baseline/spec.md`](../security-baseline/spec.md) section 4, the request floor with the
development mode, and sections 2.5 and 14; [`routes.md`](../wire-contract-v1/routes.md) sections 2, 4 and 5. They win
where this file and they differ. The server itself: [`tasks/M0-28/spec.md`](../M0-28/spec.md). Gate: "Gate M0-18 record"
in [`tasks/v1-plan/todo.md`](../v1-plan/todo.md) approves the area specs as they are on `develop` at `0800fa5`, under
the owner's standing approval and not in the owner's own words. This task changed them after its review: sections 3.2,
4.1 to 4.5 and 14 of the baseline and three rows of section 5 of `routes.md` now have the rules that are marked under
"Choices of this task". The orchestrating session approved that text for this task, also not in the owner's own words.

Approval: standing approval from the owner of 2026-12-26 (plan section 1); reviewed independently together with the
change.

## Goal

Every route, the stream included, sits behind checks of `Host`, fetch metadata, `Origin` and content type, and every
answer has the security headers, so that a web page, a DNS-rebinding attack or a port forwarded under another number
cannot read or change anything through the loopback API.

## Inputs / Outputs

### The order

Request id; recovery; **response headers**; default write deadline; **`Host`; fetch metadata; `Origin`; content type**;
shutting-down check; path check; router; body limit of the row; handler. This is `routes.md` section 2.2. The headers
come first inside the recovery, so the 500 for a panic of a later step has them as well. The checks come after the write
deadline, so a client that does not read its refusal cannot keep the connection.

### The checks

| Check | Holds for | A request passes when | Otherwise |
|---|---|---|---|
| `Host` | every method and path | `r.Host` equals `127.0.0.1:<port>`, `localhost:<port>` or `[::1]:<port>` as a whole string, with the port that `Listen` got, and the request target names no host | 403 `HOST_NOT_ALLOWED` |
| Fetch metadata | every method under `/api` | `Sec-Fetch-Site` is absent, or was sent once and is `same-origin` or `none` | 403 `FORBIDDEN_ORIGIN` |
| `Origin` | every method under `/api` | `Origin` is absent, or was sent once and is `http://` followed by the value of `Host`, or is the development origin | 403 `FORBIDDEN_ORIGIN` |
| Content type | `POST`, `PUT`, `PATCH`, `DELETE` on every path | `Content-Type` was sent once and `mime.ParseMediaType` reads `application/json` in it, without an error; a `charset`, if there is one, is `utf-8` in any letter case; the value has no `*` and no byte outside ASCII | 415 `UNSUPPORTED_MEDIA_TYPE` |

The first refusal is the answer. A refusal is the envelope of `routes.md` section 4 on every path. Its message is a
fixed sentence that repeats nothing of the request. No handler runs and nothing of the daemon reads the body.

### The response headers

On every answer that the middleware or a handler writes:

- `Content-Security-Policy: default-src 'self'; frame-ancestors 'none'; base-uri 'none'`
- `X-Content-Type-Options: nosniff`
- `Referrer-Policy: no-referrer`
- `Cache-Control: no-store`, under `/api` only

The package sets no `Access-Control-` header, and `OPTIONS` gets no special answer.

### When a path is under `/api`

When one of three forms of it is `/api` or starts with `/api/`:

- the decoded path, as it was sent
- the decoded path after `path.Clean`
- the path as the router reads it, which cleans the escaped path and decodes it afterwards

A path that cannot be decoded counts as one under `/api`. `net/http` lets none through. All this is wider than what the
router matches: `//api/v1/meta`, `/x/../api/v1/meta`, `/x%2Fy/../api/v1/meta`, `/api/../x`, `/api%2Fv1/meta` and
`//api/%2e%2e` are all under `/api` here, although none of them reaches a row. So the router cannot see an API path
where the check sees none. `/API/v1/meta` is a path of the page for both.

### Names

| Name | Contract |
|---|---|
| `Options.DevOrigin` | The one origin that passes the check of `Origin` besides the daemon's own. Empty by default, which means none. M0-35 sets it for `serve --dev` to the value of section 8.5 of the [foundation spec](../foundation-ci/spec.md). It changes no other check: `Sec-Fetch-Site` and the `Host` list stay as they are. `New` panics when it is anything but `http://`, one of the three host names of the list, and a port from 1 to 65535 in its plain decimal form. It panics as for a missing option, because both are mistakes in the code that show at start-up. |

Files: `internal/api/security.go` is new. `server.go` gets the option and the two steps, `listen.go` stores the `Host`
list, `errors.go` gets the three statuses. `routes.go` does not change: a write is recognized by its method.

## Constraints

- Standard library and `internal/domain` only. `go.mod` does not change.
- `http.CrossOriginProtection` is not used. Section 4.6 of the baseline says why it is not enough, and beside the rules
  here it would add nothing.
- No production file of the package names a CORS header or a fixed port.
- What is malformed, sent twice, empty or unknown is refused and not passed on.
- What M0-28 and M0-51 test about the end of a connection stays as it is.

## Choices of this task

| Choice | Why |
|---|---|
| A refusal on a path outside `/api` has `Cache-Control: no-store` too. This settles point 26 of the open points in `tasks/cross-review-2/todo.md`. | The one writer of error answers sets it on each of them (M0-28), and a refusal is about one request and not about the path. The static handler gives the same value to everything that is not a file (foundation spec section 7.3). |
| `Sec-Fetch-Site`, `Origin` or `Content-Type` sent twice is refused, also when both values are good. | No browser sends one of them twice. The baseline checked value by value before; its sections 4.3 and 4.4 now have this rule. |
| A `charset` other than UTF-8 is refused. | JSON is UTF-8 and the decoders read it so (M1-04). The client would mean another text than the daemon reads. The baseline named no value before; its section 4.4 now does. |
| A content type with a `*` or a byte outside ASCII is refused. | Go reads `application/json` in some of them without an error, although they name another charset or another type. No client of the contract sends one. |
| A request target that names a host is refused, whatever the host is: `GET http://127.0.0.1:<port>/api/v1/meta` and `CONNECT 127.0.0.1:<port>`. | `net/http` then puts the host of the target into `r.Host` and drops the `Host` header, so a foreign one cannot be seen. Only a client that takes the daemon for a proxy sends this form. RFC 9112 asks a server to accept it. No client of the contract uses it. Section 4.2 of the baseline and section 5 of `routes.md` now have the rule. |
| A refused request that has a body gets `Connection: close`. | Without it `net/http` sends the refusal only after it has read the body, up to 256 KiB, and never when the body does not come (run). The 413 for a declared length does the same (M0-51). |

## Edge cases

Run on Go 1.27.5 with the settings of the server, as raw text on the connection.

| Case | Behavior |
|---|---|
| Two `Host` headers, a malformed one, or none in HTTP/1.1 | 400 by `net/http`, without an envelope (`routes.md` section 4) |
| `Host:` without a value; none in HTTP/1.0; `CONNECT` with a path and no `Host`; the HTTP/2 preface `PRI * HTTP/2.0` | Each reaches the check with an empty `r.Host`: refused |
| `LOCALHOST:<port>`, `localhost.:<port>`, `::1:<port>`, `[::1%25lo]:<port>`, `127.0.0.2:<port>`, a port with a leading zero, no port | Refused. The comparison knows three strings. |
| The server does not listen | The list is empty, so every request is refused |
| `Listen` with another loopback address, such as `127.0.0.2:0` | The list has the same three names, with the port. `serve` uses `127.0.0.1` only (baseline section 3.5). |
| `OPTIONS *` | A foreign `Host` is refused. With an allowed one the router answers 400 without a body, with the three headers. |
| A target without a slash, `GET http:api/v1/meta` | `net/http` reads an empty path from it. The router redirects to `/`. No row is reached. |
| `Origin` that is `null`, empty, `https`, with a path, a user or capitals, with port 80 or without a port | Refused: the whole value is compared |
| `Origin: http://localhost:<port>` with `Host: 127.0.0.1:<port>` | Refused: the origin has to match the `Host` of the same request |
| A page of another site that links to the page of the daemon | Passes. The checks of the origin hold under `/api` only, and the page itself holds no data. |
| Lower-case `post` | Another method for the router as well: under `/api` it is the JSON 405 or 404 |
| `Content-Type: application/json, text/plain`, a broken parameter, two different charsets | An error of `mime.ParseMediaType`: 415 |
| A `charset*` that Go cannot decode, or a type with a letter such as U+0130 or a space such as U+00A0 | `mime.ParseMediaType` gives no error and reads `application/json`, so the check looks for `*` and for bytes outside ASCII itself: 415 |
| `HEAD` | Checked like `GET`. A refusal has the status and the headers, and no body. |
| A refused request with `Expect: 100-continue` | The refusal, and no `100 Continue`. The answer asks the client to close the connection. A client that waits for the 100 never sends the body, so the server keeps the connection as in the next row. |
| A refused request whose body never comes | The refusal goes out at once. `net/http` then still waits for up to 256 KiB of the body, so the connection stays until the client goes or the deadline of a shutdown passes, as with the 413 (M0-28, edge cases). |
| Several rules broken | The first of the order wins, also before 404, 405, 413 and 503. |
| A client without a browser | Sends neither `Sec-Fetch-Site` nor `Origin`: passes with an allowed `Host`. |

Rollback: revert the merge of this task. Nothing is stored. Every row that came later has to go first, because without
these checks any web page can call it.

## Out of scope

| Item | Owner |
|---|---|
| The operator session, its cookie and the 401 | M2-03 |
| Access classes and actors | M2-05 |
| The flag `--dev`, the refusal of `--lan` and `--bind` | M0-35 |
| The Vite proxy, which has to send the daemon's address as `Host` | M0-36 |
| The browser check that the page loads without a violation of the policy | M0-40 |
| The rows of the stream, the meta route and the snapshot | M0-33 |
| The static handler and its `Cache-Control` | M0-37 |
| Which checks hold on the Unix socket, and its `Host` | M2-04 |
| Text and links of agents | M2-07, M1-38 |
| Host names for LAN mode | M3-05 |

## Data-loss recovery

Not applicable. The package stores nothing.

## Acceptance criteria and verification steps

All tests are in `internal/api`. "I" marks the integration tier, with a real listener and raw requests.

| # | Criterion | Proved by |
|---|---|---|
| 1 | A `Host` that is not one of the three with the bound port is refused on every method and path, the stream included. | `should_refuse_get_and_stream_when_host_header_is_not_allowed`, `should_refuse_every_method_and_path_when_host_header_is_not_allowed`, `should_pass_when_host_is_a_loopback_name_with_the_bound_port`, `should_refuse_when_host_names_a_loopback_address_on_a_port_other_than_the_bound_one`, `should_refuse_every_host_when_the_server_does_not_listen`, I: `should_answer_by_the_host_of_the_wire_when_a_raw_request_arrives`, I: `should_refuse_options_star_when_host_is_not_allowed` |
| 2 | A request target that names a host is refused. | `should_refuse_when_the_request_target_names_a_host`, I: `should_answer_by_the_host_of_the_wire_when_a_raw_request_arrives` |
| 3 | Under `/api`, a `Sec-Fetch-Site` other than `same-origin` and `none` is refused for every method. | `should_refuse_post_when_sec_fetch_site_is_cross_site`, `should_refuse_get_when_sec_fetch_site_is_cross_site_or_same_site` |
| 4 | Under `/api`, an `Origin` other than the daemon's own is refused, for every method. | `should_refuse_when_origin_differs_from_host_or_is_null`, `should_refuse_every_method_when_origin_is_foreign` |
| 5 | A header that is sent twice or empty is refused, on the wire too. | `should_refuse_when_a_checked_header_is_sent_twice`, I: `should_refuse_a_header_that_is_sent_twice_or_empty_when_it_arrives_on_a_connection` |
| 6 | A client without either header passes, and so does the page of the daemon. | `should_pass_when_request_has_neither_sec_fetch_site_nor_origin`, `should_pass_when_the_page_of_the_daemon_asks` |
| 7 | A foreign origin gets its refusal and not the 404. No spelling of a path leads a foreign origin to a row, or to a redirect into `/api`. A path of the page is not checked for its origin. | `should_refuse_foreign_origin_when_api_path_is_unknown`, `should_refuse_a_foreign_origin_when_any_spelling_of_the_path_is_under_api`, `should_count_a_path_as_one_under_api_when_the_router_does`, `should_count_a_path_as_one_under_api_when_it_cannot_be_decoded`, I: `should_refuse_a_foreign_origin_when_the_path_of_the_wire_is_unclean`, `should_leave_the_origin_alone_when_the_path_is_outside_api` |
| 8 | A write without the JSON media type is 415 on every path, for each of the four methods. | `should_return_415_when_mutating_request_is_text_plain`, `should_accept_json_media_type_with_a_charset_parameter_when_request_is_mutating`, `should_not_ask_for_a_content_type_when_the_method_does_not_write` |
| 9 | The checks run in their order, before the shutting-down answer and before routing, and after the write deadline is set. | `should_answer_with_the_first_refusal_when_a_request_breaks_several_rules`, `should_have_the_default_write_deadline_when_a_request_is_refused` |
| 10 | Every refusal is the envelope with its code and status, repeats nothing of the request, has the headers and an id, and no handler runs. | `wantRefusal` in each test above, I: `should_refuse_head_without_a_body_when_host_is_not_allowed` |
| 11 | Every answer has the three headers, among them a panic, a 404, a 405, a 413 and the 503. | `should_send_csp_nosniff_and_referrer_headers_when_any_route_responds` |
| 12 | Every answer under `/api` has `no-store`; a path outside does not get it from this rule, and a refusal there has it. | `should_send_no_store_when_an_api_route_responds`, `should_send_no_store_when_a_request_outside_api_is_refused` |
| 13 | No answer has a CORS header, a preflight included. | `should_never_send_cors_headers_when_origin_is_present` |
| 14 | Every row of the real table has the headers and the checks, without a change of the test. | `should_guard_every_row_when_the_real_table_is_walked` |
| 15 | The development origin widens the check of `Origin` and nothing else, and only when it is set. | `should_trust_vite_origin_only_when_dev_flag_is_set`, `should_keep_every_other_check_when_dev_flag_is_set` |
| 16 | A development origin that is no plain `http` origin on a loopback host stops the start. | `should_panic_when_the_dev_origin_is_no_loopback_http_origin` |
| 17 | A refusal does not wait for the body, asks for none, and tells the client to close the connection. Without a body the connection stays open. | I: `should_refuse_at_once_when_the_body_never_comes`, I: `should_keep_the_connection_when_a_refused_request_has_no_body` |

A forward of another port number is refused by criterion 1: an SSH forward has to use the daemon's own port.

Checks, from the repository root. The first four exit 0, the last three print nothing:

```sh
go test -race ./internal/api/...
go test -race -tags=integration ./internal/api/...
make test && make test-nocgo
make ci
grep -rn 'Access-Control' internal/api --include='*.go' --exclude='*_test.go'
grep -rn '4310' internal/api
git diff --stat develop...HEAD -- go.mod go.sum internal/api/routes.go
```
