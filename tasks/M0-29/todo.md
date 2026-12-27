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
  (`878b567`). The security baseline is the approved text.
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
- [ ] Independent review and its fixes
- [ ] Verification by an agent that wrote no part of it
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

## Green run

The same command with the code of `7df2b40`, on its first run: exit 0. Also with `-count=40`.

Two tests came after that commit and passed at once, since the code did it already:
`should_have_the_default_write_deadline_when_a_request_is_refused` and `should_refuse_every_method_when_origin_is_foreign`.
The trials show that both can fail.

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

Beside them, all from scripts and tests outside the repository:

- A walk over 828,827 requests with paths that are put together from pieces such as `//`, `..`, `%2F`, `%61pi`, `API`
  and `http:`, by `GET` and `CONNECT`. 1,164 of them reached a row with the daemon's own origin. No request with a
  foreign origin did, and each one whose own answer was JSON of `/api` got the 403.
- curl against a running server. Refused, each with the envelope and the headers: a name that resolves to 127.0.0.1
  through `--resolve`, which is what DNS rebinding looks like; another port; a foreign origin; a preflight; a form; the
  daemon used as a proxy. The own address, `localhost` and the development origin get the answer of the handler.

## What net/http does with a refusal

Run on raw connections. When a request declares a body and the body does not come, `net/http` holds back any answer that
does not close the connection. So a refusal of a request with a body has `Connection: close` and goes out at once. The
connection then stays open until the client goes, or until the body or 256 KiB of it have come. The next request on it
is read as the body and never served; `should_refuse_at_once_when_the_body_never_comes` checks this. A refusal without
a body keeps the connection. The tests of M0-51 pass with changed request texts and the same assertions.

## Differences from the card and the area specs

- The baseline checks a header that is sent twice "value by value" (section 4.3). Here a second one is a refusal, also
  when both values are good.
- The baseline allows "parameters such as a charset" (section 4.4). Here a charset other than UTF-8 is a refusal.
- A request target that names a host is a refusal. The baseline does not speak of it. With such a target nobody can see
  the `Host` header.
- `should_refuse_options_star_when_host_is_not_allowed` is in the integration tier and not in the unit tier, because it
  needs a listener (`docs/testing.md`).
- The card gives the choice of the `Cache-Control` for a refusal outside `/api` to this task. It is `no-store`.

The first three are stricter than the baseline. It was not changed. No place was found where the baseline and
`routes.md` disagree on these checks.

## Checks

On this branch, with the code of the commit that adds this file, all exit 0: `make ci` (which runs `make fmt-check`,
`make mod-check`, `make adr-check`, `make vet`, `make test`, `make build` and `make test-nocgo`), `go build ./...`,
`CGO_ENABLED=0 go build -o /dev/null ./cmd/signalbox`, and `go test -race -count=40 -tags=integration ./internal/api`.

These print nothing: `gofmt -l cmd internal tools`, `git diff --stat develop...HEAD -- go.mod go.sum
internal/api/routes.go`, `grep -rn 'Access-Control' internal/api --include='*.go' --exclude='*_test.go'`,
`grep -rn '4310' internal/api`, `grep -rn 'http\.Error(' internal/api`, and `go list -deps ./internal/api | grep -E
'internal/(store|stream)'`.

## Deviations

- Size, by `wc -l`: 159 lines of production code more, from 590 to 749: `security.go` 141, `server.go` 13, `errors.go`
  3, `listen.go` 2. Tests: 943 lines more, from 1780 to 2723. Code and tests together pass 400 lines; most of the tests
  are tables of requests that have to be refused.
- Two tests were written after the code (section "Green run").
- No dependency was added. `go.mod`, `go.sum` and `routes.go` do not change.

## Notes for later tasks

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
- M2-04: the list of `Host` belongs to the server and is set by `Listen`. The socket needs a list of its own.
- Traceability of the headless host over SSH (RA-017): a forward has to use the daemon's own port number.
  `should_refuse_when_host_names_a_loopback_address_on_a_port_other_than_the_bound_one` shows the refusal.

## Open decisions

- Owed: a second verification by Fable before a merge into `main` is proposed. The owner let Opus do the final
  verification until Fable is available again on 2027-01-01.

## Last verified state

By the implementer, on 2026-12-27: the code of the commit that adds this file, with the checks above. After the trials
only a comment in `security.go` changed. The independent review and the verification follow. The fixer or the
orchestrating session records their results here.

Not verified: macOS, a release of Go other than 1.27.5, and a real browser. What browsers send is taken from the area
spec. M0-40 is the first task with a browser.

## Next action

An independent review of `git diff develop...HEAD` against `spec.md` and section 4 of the security baseline.
