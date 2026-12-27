# M0-29 · Add the request security middleware

Risk: high. Authentication and permissions: until the operator session of M2-03, these checks are the only thing between
a web page in the owner's browser and an API that later approves tool calls. No data can be lost: the package stores
nothing.

Branch: `feat/request-security`, created from `develop` at `ce3aa26`, checked out in a linked worktree. Recorded before
the first edit: `git status --short --branch` printed `## feat/request-security` and nothing else.

## Gate and specs

- Gate: the record "Gate M0-18 record" in `tasks/v1-plan/todo.md`, read on `develop` at `ce3aa26`. It approves the area
  specs under the owner's standing approval of 2026-12-26, not in the owner's own words. It names the commit of the
  specs: `develop` at `0800fa5`, with `1282665` as the last commit that changed one of them. Since then M0-28 changed
  section 4 of `routes.md` (`83f8d43`), and a docs branch two lines of the foundation spec that this task does not use
  (`878b567`). `5f3bb79`, `ef35de4` and `144f1c6` of this branch change sections 3.2, 4.1 to 4.5 and 14 of the
  security baseline and three rows in section 5 of `routes.md`, after the review and the verification of this task. The
  orchestrating session approved that for this task, not the owner in their own words.
- Area specs: section 4 of the [security baseline](../security-baseline/spec.md) with its sections 2.5 and 14, and
  sections 2, 4 and 5 of [`routes.md`](../wire-contract-v1/routes.md). The development origin is from section 8.5 of the
  [foundation spec](../foundation-ci/spec.md).
- Task spec: [`spec.md`](spec.md).

## Goal

Every route, the stream included, sits behind checks of `Host`, fetch metadata, `Origin` and content type, and every
answer has the security headers. A web page, a DNS name that is rebound to loopback, or a port that is forwarded under
another number can then neither read nor change anything through the API.

## Scope

- `internal/api/security.go` with the headers and the checks, and their place in `install`
- `Options.DevOrigin`, empty by default, and its check when the server is made
- The `Host` list from the port that `Listen` got
- The statuses of the three codes
- The tests of the package ask the server under its own address

Out of scope: the list with owners is in `spec.md`.

## Plan

- [x] Read the brief, the card, the area specs, the gate, the notes and the code of M0-28 and M0-51
- [x] Record the branch and `git status`; write this file
- [x] Ask `net/http` what it hands to a handler for odd requests
- [x] Task spec, committed alone
- [x] The tests that exist ask the server under its own address, green before and after
- [x] Stubs and tests, red run
- [x] The code, green run
- [x] Every rule broken on purpose in a copy, and a test notices
- [x] Project checks
- [x] Independent review and its fixes
- [x] Verification by an agent that wrote no part of it, and its points
- [ ] Merge into `develop`

## Acceptance criteria

The numbered list is in `spec.md`, "Acceptance criteria and verification steps".

## Assumptions

None is confirmed by the owner.

- The defaults of the area specs apply.
- The choices that no document makes are this task's. `spec.md` lists them with the reason, under "Choices of this
  task".

## Red run

Go 1.27.5 on linux/amd64. `626f9f3` has the tests, and stubs that pass every request on. The command is
`go test -race -count=1 -tags=integration ./internal/api`. Exit 1, 28 tests fail, among them:

- `should_refuse_post_when_sec_fetch_site_is_cross_site`: `status = 200, want 403`
- `should_refuse_get_and_stream_when_host_header_is_not_allowed`: `status = 200, want 403`
- `should_return_415_when_mutating_request_is_text_plain`: `status = 200, want 415`
- `should_refuse_foreign_origin_when_api_path_is_unknown`: `code = "NOT_FOUND", want "FORBIDDEN_ORIGIN"`
- `should_send_csp_nosniff_and_referrer_headers_when_any_route_responds`: `Content-Security-Policy = [], want
  "default-src 'self'; frame-ancestors 'none'; base-uri 'none'"`
- `should_send_no_store_when_an_api_route_responds`: `307 to a path under /api: Cache-Control = [], want ["no-store"]`
- `should_guard_every_row_when_the_real_table_is_walked`: the same header is missing on the row with a stream
- `should_trust_vite_origin_only_when_dev_flag_is_set`: `status = 200, want 403`
- `should_panic_when_the_dev_origin_is_no_loopback_http_origin`: `New took the development origin "*", want a panic`
- `should_refuse_options_star_when_host_is_not_allowed`: `status = 400 "", want 403`
- `should_refuse_at_once_when_the_body_never_comes`: `no answer: read tcp ...: i/o timeout`

Six tests pass with the stubs too, because they say what the checks must let through: the three names of the list, a
client without the two headers, the page of the daemon, a path outside `/api`, a JSON type with a charset, and a
request that does not write and has no content type. The trials cover them.

After the review, `64ca149` has the tests for R-1, and a stub that keeps the old behavior. The same command, exit 1:

- `should_refuse_a_foreign_origin_when_any_spelling_of_the_path_is_under_api`, for `/x%2Fy/../api/v1/meta` and
  `//api/%2e%2e`: `status = 307, want 403`
- `should_refuse_a_foreign_origin_when_the_path_of_the_wire_is_unclean`, for the same two on a connection
- `should_count_a_path_as_one_under_api_when_the_router_does`: 84 paths, such as `GET //api/%2e%2e: the router takes it
  for a path under /api, and the check does not`
- `should_count_a_path_as_one_under_api_when_it_cannot_be_decoded`: `a path that cannot be decoded is outside /api, want
  it under /api`

After the verification, `a463c63` has six more content types for V-3. Four of them fail for each of the four write
methods, with `status = 200, want 415`: a `charset*` that Go cannot decode, the type with U+0130 in place of an i, and
U+00A0 and U+0085 around the type. `charset*0*` and a byte that is no UTF-8 were refused already. The message of that
commit says that all six fail, which is wrong.

## Green run

The same command with the code of `7df2b40`, on its first run: exit 0. Also with `-count=40`.

Two tests came after that commit and passed at once, since the code did it already:
`should_have_the_default_write_deadline_when_a_request_is_refused` and `should_refuse_every_method_when_origin_is_foreign`.
The trials show that both can fail.

After the review: exit 0 with the code of `0cafb62`, on its first run. The walk over 3504 paths, by `GET` and by
`CONNECT`, takes 0.05 s, and 0.5 s with the race detector. The router speaks for `/api` in 1554 of these requests, and
the check agrees in each. Four rows passed at once, because the code was right already: `charset=utf8`, the methods
`PROPFIND` and `MADE-UP`, and, in `74295a5`, a path that `net/http` encodes anew. A trial for each shows that it can
fail.

## Trials

A script outside the repository changed one thing at a time in a copy and ran both tiers under the race detector. The
unchanged control passed. 114 changes to the code at `adc5214`, and at least one test failed for each. They cover each
header and its parts, the place of each step in `install`, the order of the checks and the methods and paths they hold
for, each name of the `Host` list, each way to loosen a comparison (letter case, white space, prefix, suffix, first or
last of two values, empty as absent), the spellings of `/api`, each write method, the media type with its charset and
its errors, each condition on the development origin, the bound port, and the three statuses.

An earlier run with 113 changes, on `7df2b40`, had two that nobody noticed:

- The headers were set inside the recovery instead of outside. Nothing can tell the two apart, so the code and the spec
  took the simpler place, inside. Setting them after the write deadline is noticed.
- A charset that is an empty quoted string passed. The code refused it already; the test has a row for it now.

After the review, on `74295a5`: 20 changes to the check of the path and to the two rules of R-6, and at least one test
failed for each. A first run had one that nobody noticed, the raw path in place of the escaped one; the test has a row
for it now. Of the earlier 114 changes, 107 still apply. They were run again, and each is noticed. The other 7 were
changes to the old text of the check of the path, which the 20 cover anew.

Beside them, all from scripts and tests outside the repository:

- A walk over 828,827 requests with paths that are put together from pieces such as `//`, `..`, `%2F`, `%61pi`, `API`
  and `http:`, by `GET` and `CONNECT`. 1,164 of them reached a row with the daemon's own origin. No request with a
  foreign origin did, and each one whose own answer was JSON of `/api` got the 403.
- curl against a running server. Refused, each with the envelope and the headers: a name that resolves to 127.0.0.1
  through `--resolve`, which is what DNS rebinding looks like; another port; a foreign origin; a preflight; a form; the
  daemon used as a proxy. The own address, `localhost` and the development origin get the answer of the handler.

After the verification, two changes to the rule of V-3, the star left out and the bytes outside ASCII left out: rows
fail for each.

## What net/http does with a refusal

Run on raw connections. When a request declares a body and the body does not come, `net/http` holds back any answer that
does not close the connection. So a refusal of a request with a body has `Connection: close` and goes out at once. The
connection then stays open until the client goes, or until the body or 256 KiB of it have come. The next request on it
is read as the body and never served; `should_refuse_at_once_when_the_body_never_comes` checks this. A refusal without
a body keeps the connection. The tests of M0-51 pass with changed request texts and the same assertions.

## Review

An independent agent reviewed the change at `b2d2843` on 2026-12-27: 2 important findings and 4 nits, none blocking. The
orchestrating session took all of them up.

| Finding | Severity | Action | Evidence |
|---|---|---|---|
| R-1: the check of the path and the router could disagree, against the comment and the spec. Such a path got a redirect to a path under `/api` in place of the 403; no handler ran. | important | fixed in `0cafb62`: the check also takes the path as the router reads it | Red run above. The reviewer's walk over 275,610 parsed requests found 156 paths that the two saw differently, and finds none now. |
| R-2: the spec says that the baseline wins, and the code was stricter than the baseline in three places | important | fixed in `5f3bb79`: the code stays, and the baseline has the three rules (4.2, 4.3, 4.4), with the table of refusals in 4.1 and the trigger of `HOST_NOT_ALLOWED` in `routes.md`. Section 4.5 now says that an answer with the error envelope has `no-store` outside `/api` too. | A search of the area specs, the contract and the decision records found no other sentence that says otherwise. |
| R-3: after a refusal with `Expect: 100-continue` the connection stays open; the spec said that it closes | nit | fixed: the row in "Edge cases" and criterion 17 | Run: the 415 with `Connection: close` at once, the connection still open after 12 s, and a shutdown that used its whole deadline of 3 s |
| R-4: a client that sends `Connection: close` can lose the refusal of a large body | nit | fixed: a note for M2-04 below | Run with Go's client and a body of 1 MiB: 0 of 400 answers lost with the default, 301 of 400 with `DisableKeepAlives` |
| R-5: the page's own write is refused when its fetch mode is not `cors` | nit | fixed: a note for M2-03 and M2-26 below | Run: 403 for `Origin: null` with `Sec-Fetch-Site: same-origin`. That a browser sends this is from the review and was not run in one. |
| R-6: two changes of the rules survive the tests | nit | fixed: rows for `charset=utf8`, `PROPFIND` and a made-up method | Both changes are noticed now |

### Follow-ups

None. No finding was declined or deferred.

## Verification

Another agent, which wrote no part of the change, verified `ef35de4` on 2026-12-27: pass, 20 of 20 criteria, five nits.
Its own program sent 60,666 requests to a running server. None with a foreign `Host` or origin reached a handler, and
no good one was refused. In 1,940,141 parsed requests it found no path that the router takes for one under `/api` and
the check does not. The orchestrating session took all five nits up:

| Point | Action |
|---|---|
| V-1: these notes and `spec.md` did not name the rows of `ef35de4` in section 14 | corrected |
| V-2: the three rules had no mark `Default` in the text of the baseline | marked in `144f1c6` |
| V-3: Go reads JSON in some content types that name something else, and the check passed them | fixed in `7aba2a0`, stated in section 4.4 of the baseline |
| V-4: two triggers in section 5 of `routes.md` were less exact than the rules | corrected in `144f1c6` |
| V-5: a page of another site can cause a `GET` with `Sec-Fetch-Site: none` through a redirect after an address that was opened by hand | named in sections 3.2 and 4.3 of the baseline; the rule that no `GET` writes covers it |

## Differences from the card and the area specs

- Three rules were stricter than the baseline: a header that is sent twice, a charset other than UTF-8, and a request
  target that names a host. Since `5f3bb79` the baseline has them, and since `ef35de4` its section 14 lists them as
  defaults for the owner.
- `should_refuse_options_star_when_host_is_not_allowed` is in the integration tier and not in the unit tier, because it
  needs a listener (`docs/testing.md`).
- The card gives the choice of the `Cache-Control` for a refusal outside `/api` to this task. It is `no-store`.

No place was found where the baseline and `routes.md` disagree on these checks.

## Checks

After the verification, with the code of `7aba2a0`, all exit 0: `make ci` (which runs `make fmt-check`,
`make mod-check`, `make adr-check`, `make vet`, `make test`, `make build` and `make test-nocgo`), `go build ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, and `go test -race -count=20 -tags=integration ./internal/api`.

These print nothing: `gofmt -l cmd internal tools`, `git diff --stat develop...HEAD -- go.mod go.sum
internal/api/routes.go`, `grep -rn 'Access-Control' internal/api --include='*.go' --exclude='*_test.go'`,
`grep -rn '4310' internal/api`, `grep -rn 'http\.Error(' internal/api`, and `go list -deps ./internal/api | grep -E
'internal/(store|stream)'`.

## Deviations

- Size, by `wc -l`: 178 lines of production code more, from 590 to 768: `security.go` 160, `server.go` 13, `errors.go`
  3, `listen.go` 2. Tests: 1001 lines more, from 1780 to 2781. Code and tests together pass 400 lines; most of the tests
  are tables of requests that have to be refused.
- Two tests and four rows were written after the code (section "Green run").
- `spellsAPI` is a function of its own so that a test can give it a path that cannot be decoded. No request has one.
- No dependency was added. `go.mod`, `go.sum` and `routes.go` do not change.

## Notes for later tasks

- Every task that adds a `GET`: it must not write. A page of another site can cause one that passes the checks (V-5).
  The one exception is the wait route (M2-09), which needs an ingest credential.
- M0-40: the first real browser. Check that the page's `fetch` and its `EventSource` pass, that a JSON write to an
  unknown path under `/api` gets the 404 and not a 403 or 415, and that a page of another origin gets the 403.
- M1-04: `internal/api/decode` cannot call `hasJSONType`, which is not exported. Move it to where both can use it, and
  do not read the content type a second time in another way.
- M0-33 and every later task with a row: nothing to do for the checks. A test sends its requests with `newRequest`, or
  through `connection.send` with `Host: OWN`, and a write needs the JSON media type; without them the answer is 403 or
  415. `should_guard_every_row_when_the_real_table_is_walked` covers a new row by itself. It runs the handler once for
  each row, until the headers are written.
- M0-33: a handler does not have to set `Cache-Control`. Every answer under `/api` has `no-store` before it runs.
- M0-35: set `Options.DevOrigin` for `--dev` to the value of the foundation spec, section 8.5. `New` panics for a value
  that is no `http` origin on a loopback name with a port. The `Host` list has the port that `Listen` returned, so
  `--port 0` works. With port 80 a browser leaves the port out of `Host` and is refused (baseline, section 4.2).
- M0-36: the Vite proxy sends the daemon's address as `Host`, with `changeOrigin: true`. The page then sends
  `Sec-Fetch-Site: same-origin`, which passes. No run with Vite was done here.
- M0-37: the static handler sets its own `Cache-Control`. It gets no request with a foreign `Host` and no write without
  the JSON media type. It does get requests of other sites, since the checks of the origin hold under `/api` only.
- M2-03: put the 401 after these checks. They stay when there is a cookie, because other loopback ports are the same
  site.
- M2-03, for the exchange of the link, and M2-26, for the API client: the page calls `fetch` with its default mode,
  `cors`, for every write. The daemon sends `Referrer-Policy: no-referrer`, and under it a browser sends `Origin: null`
  with a write in another mode, also to its own origin. The answer is the 403. Under `--dev` the page comes from Vite
  without this policy, so the mistake would show only in the built binary.
- M2-04: the list of `Host` belongs to the server and is set by `Listen`. The socket needs a list of its own.
  Sections 4.2 to 4.4 of the baseline have the rules of this code since `5f3bb79`, and the rule for `*` and bytes
  outside ASCII since `144f1c6`.
- M2-04, for `internal/client`, and every other client of the daemon: keep the connection alive, which is the default of
  Go's client, and read the answer also after a send that failed. A client that sends `Connection: close` can lose a
  refusal while it still sends a large body, because `net/http` then closes the connection without a pause. The 413 of
  M0-51 is the same. Seen over TCP on Linux.
- Traceability of the headless host over SSH (RA-017): a forward has to use the daemon's own port number.
  `should_refuse_when_host_names_a_loopback_address_on_a_port_other_than_the_bound_one` shows the refusal.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

On 2026-12-27, by the orchestrating session: `7aba2a0`, with the checks above. After it only documents changed.

Not verified: macOS, a release of Go other than 1.27.5, and a real browser. What browsers send is taken from the area
spec. M0-40 is the first task with a browser.

## Next action

The merge into `develop`. A reader who wrote none of it checked the commits from `144f1c6` to `e1b1899`: code, tests
and numbers right, six errors in the texts, corrected in the last commit.
