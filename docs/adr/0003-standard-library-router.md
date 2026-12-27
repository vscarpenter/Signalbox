# ADR-0003: Standard-library router

- Date: 2026-12-26
- Status: Accepted
- Deciders: Repository owner. Basis for `Accepted`: the repository rules and plan decision D-03, named under Context.

## Context

The product spec leaves the HTTP router open. [`signalbox-spec.md`](../../signalbox-spec.md), line 32:
"Standard library `net/http` (using Go 1.22+ method/path routing) or `go-chi/chi` for clean HTTP + SSE
handling." The V1 plan (`tasks/v1-plan/traceability.md`) traces that line as requirement RA-023. The spec
review (`tasks/v1-plan/spec-review.md`) lists the router among the hard-to-reverse choices that need a
record (finding V4-11). The route list of the wire contract (task M0-11) and the server (task M0-28) need one
router and one path syntax before they are written.

Two repository rules settle the choice. Engineering Playbook 2.1: "Standard library first. Reach for a
dependency only when the standard library would take more than twice the code." `AGENTS.md`: "Adding a
dependency, MCP server, or plugin requires explicit approval and vetting". The plan agrees: the recommended
default of its decision D-03 has no router library, and the plan reads the owner's standing approval of
2026-12-26 as accepting each recommended default (`tasks/v1-plan/plan.md`, section 1).

Finding V2-03 of the review reports that `ServeMux` can express every route of spec section 4.2, and lists
behaviours the route table must handle. All were reproduced for this record on 2026-12-26 with go1.27.5 on
linux/amd64, by a scratch program that sent requests to `httptest` servers; the requests and the answers
are in the task notes, `tasks/M0-02/todo.md`. The eight routes of section 4.2, written with `{id}`,
registered on one mux beside `/api/`, `GET /assets/` and `/` without a conflict. The patterns need the
matcher of Go 1.22. It is the default because `go.mod` declares `go 1.27.0` (task M0-01); in a module that
declares `go 1.21` the same patterns matched nothing.

## Decision

1. The daemon routes HTTP requests, the event stream included, with `http.ServeMux` from the standard
   library. No router dependency is added: `go-chi/chi` is not adopted, and neither is any other router
   package.
2. A pattern is `METHOD /path` with a `{name}` wildcard for each path parameter, for example
   `POST /api/v1/tasks/{id}/heartbeat`. A handler reads the value with `r.PathValue("id")`. The `:id` form of
   the spec is not used, in code or in the contract documents.
3. One function in `internal/api/routes.go` registers every pattern. The API routes come from one route
   table. The catch-alls of decision 4 and the patterns of the UI are registered beside it and are not rows:
   the tests that every registered pattern has a row (M0-28, M1-03) exempt them by name.
4. The catch-all `/api/` and the UI fallback `/` (task M0-37) are registered without a method. `/api/`
   answers with the JSON error envelope of the wire contract: 405 with an `Allow` header when a pattern
   registered under another method matches the path, and 404 otherwise. A route that the table lists before
   its handler is built (M1-03) is not registered. It answers 404, or 405 when a registered pattern of
   another method also matches its path.
5. A wrapper around an `http.ResponseWriter` has an `Unwrap() http.ResponseWriter` method. Handlers flush
   and set write deadlines through `http.NewResponseController(w)`, never through a type assertion.
   `http.TimeoutHandler` is not used: inside it, neither call works.

## Consequences

Easier: no third-party code sits in the request path, so routing has nothing to approve, pin or audit.

Harder: the daemon owns what a router package would bring, which is the JSON 404 and 405 answers and the
test that walks the routes. That test belongs to M0-28 and is extended by M1-03. It pins the behaviours
below, each reproduced as described under Context.

| `ServeMux` behaviour | Handling |
|---|---|
| `:id` is literal text: the pattern matches only a path that contains `:id`. `{id}` matches exactly one segment, and that can be a word another route uses as a literal segment: beside `POST /api/v1/tasks/upsert`, a route `GET /api/v1/tasks/{id}` receives a `GET` of `/api/v1/tasks/upsert` with id `upsert`. | Decision 2. Handlers validate the id. |
| A pattern that conflicts with a registered one panics at registration, which is daemon start. `GET /` beside `/api/` conflicts; `/` beside `/api/` does not. | Decision 3: a unit test builds the table. Decision 4: `/` then receives every method, so its handler checks the method itself. |
| The built-in 404 and 405 are `text/plain`. Once `/api/` is registered, a wrong method reaches it and the built-in 405 no longer happens. A `GET` pattern also serves `HEAD`. | The `/api/` handler asks `mux.Handler` whether the path matches under each method of the table and `HEAD`. A pattern other than `/api/` means allowed. So with `GET /api/v1/tasks/{id}` registered and `POST /api/v1/tasks/upsert` only listed, that `POST` answers 405, not 404. A second pattern per path without a method is no substitute: `/api/v1/tasks/upsert` panics beside a route `GET /api/v1/tasks/{id}`. |
| Before any handler runs, the mux redirects `/api` to `/api/`, and a path with `//`, `.` or `..` to the clean path: 307, a `Location` on the same host, an HTML or empty body. | Not in the review. These are answers under `/api` that are not JSON. Default: keep them, because a redirect is not an error, and assert the 307 in the test. The route document (`tasks/wire-contract-v1/routes.md`, M0-11) may set another answer; if it says nothing, the 307 stands. Registering `/api` removes the first. |
| Through a wrapper without `Unwrap`, and inside `http.TimeoutHandler`, `Flush` and `SetWriteDeadline` of `http.ResponseController` return `http.ErrNotSupported`. With `Unwrap` both succeed, while `w.(http.Flusher)` still fails. | Decision 5. |

Out of scope: the route list, the error codes and the envelope (`tasks/wire-contract-v1/routes.md`, M0-11);
timeouts, body limits and shutdown (M0-28); request checks (ADR-0010); the stream protocol (ADR-0005); the
hand-written router of the web UI (M1-33). This record does not edit the spec. The review proposes to drop
"or `go-chi/chi`" from line 32 and to write the paths of section 4.2 with `{id}`.

## Alternatives

- **`go-chi/chi`, the other option in the spec.** Checked on 2026-12-26 at `proxy.golang.org`: the latest
  version is v5.5.0 of 2026-10-14, under the MIT licence; its `go.mod` declares `go 1.24` and requires no
  module; its source has `NotFound` and `MethodNotAllowed` hooks, route groups and a middleware chain.
  Rejected: the standard mux expresses every route, and what it lacks is the `/api/` handler of decision 4,
  about 15 lines in the scratch program. That is far from twice the code. A dependency would also need the
  owner's approval, vetting, a pin and an audit. Adding chi stays the owner's choice (option c of plan
  decision D-03) and would take a new record that supersedes this one. The move would be cheap: chi v5.5.0
  also writes parameters as `{name}` and fills `r.PathValue`, so `routes.go` and its test would change and
  the contract documents would not.
- **Leave the choice open until the server is built, as the spec does.** Rejected: the contract documents
  have to write every path in one syntax first.
