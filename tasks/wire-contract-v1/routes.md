# Wire contract v1: routes, errors and list types

Status: draft for the owner's approval at gate M0-18. Written by task M0-11. This document is part of the area spec
`tasks/wire-contract-v1/`. Its siblings: [`spec.md`](spec.md) (types and conventions), [`stream.md`](stream.md) (the event
stream and the UI states) and `lifecycle.md` (M0-12).

## 1. How to read this document

- A type name such as `TaskCard` is defined in `spec.md`, or in section 6 here. The conventions of `spec.md` section 3 hold
  for every body: `null` instead of absent, no null array, integers only.
- "L334" is a line of the product spec, `signalbox-spec.md`. "V2-06" is a finding of the spec review and "D-09" an owner
  decision; both arrive with the plan, in `tasks/v1-plan/`. "M0-28" is a task of that plan.
- **Default** marks a choice that the plan, the review and the product spec leave open. Section 9 lists all of them for the
  owner. **Unverified** marks a statement nobody has checked, with the task that settles it.
- Scope, acceptance criteria and recovery plan of the whole area are in `spec.md` section 2. The acceptance criteria of this
  document are the tests named in sections 3 to 5; `internal/api/routes.go` (M1-03) must list the same rows, and a difference
  is corrected here first.

Not v1 routes: the lock check `POST /api/v1/locks/check` (M3-02), a transcript read (M3-08) and an audit run on demand
(M3-09). There is no health route: the mode is in `GET /api/v1/meta` and in the snapshot (M1-31).

## 2. Rules for every route

### 2.1 Paths and methods

| Rule | Value |
|---|---|
| Prefix | Every route is under `/api/v1`. |
| Pattern | A path is a pattern of the standard `net/http` router, with wildcards such as `{id}` (ADR-0003). The review ran it on Go 1.27.5: `{id}` works, the built-in 404 and 405 answers are plain text, and `GET /` cannot be registered beside `/api/` (V2-03). |
| Unknown path | JSON 404 with `NOT_FOUND`. |
| Wrong method | JSON 405 with `METHOD_NOT_ALLOWED` and an `Allow` header that lists the methods of the path, with `HEAD` beside `GET`. The router decides which pattern a request matches, and only a request that matches none can get the 405. So `GET /api/v1/tasks/upsert` matches `GET /api/v1/tasks/{id}` with the id `upsert`, and its answer is `VALIDATION_FAILED`. |
| Path not in its clean form | A path that is `/api`, or starts with `/api/` and is not in its clean form, gets the JSON 404. `/api/v1//meta` and `/api/v1/tasks/` are examples. The router alone would answer some of these with a redirect to the clean path; ADR-0003 keeps that redirect unless this file says otherwise, and this rule replaces it for `/api`. M0-28 implements it in front of the router. |
| `HEAD` | A `GET` route also serves `HEAD`, as the router does. **Default.** On the stream and on the wait route a `HEAD` request gets the headers and ends: it opens no subscription and attaches no waiter. |
| Listed, but not built yet | Between M1-03 and its handler task a row is listed without a handler. It answers the JSON 404, or the JSON 405 when a registered pattern of another method matches the path (M1-03). |
| Id in a path or a body | This rule is for the id types of `spec.md` section 3.2. A malformed id is `VALIDATION_FAILED` and names the field. A well-formed id that names nothing is `NOT_FOUND`. An `optionId` is not such an id: an option that the escalation does not have is `VALIDATION_FAILED` (section 3.4). |

### 2.2 Order of the checks

A request passes these steps in order, and the first refusal is the answer (M0-28, M0-29, M2-05):

1. The server gives the request an id, and sets the response headers of the security baseline.
2. `Host`, then fetch metadata and `Origin`, then the content type. These run before routing, so a foreign origin is refused
   before a 404 is answered.
3. Shutting down.
4. Routing: unknown path, wrong method. The body limit of the row.
5. Simulate mode: the refusal of section 3.5. It comes before the next two steps, so every ingest row gives the same answer
   there, on either listener and with or without a credential.
6. The channel: a row that the local socket alone serves refuses a TCP request here, before anything about the caller.
7. The access class. Then the task match, when the path or the query names the task. Both run before the body is decoded.
   On two rows a request without a credential passes this step and is judged at step 9 (below).
8. Decoding and validation.
9. The task match, when the task is known only now: from the body (`/tasks/upsert`, `/escalations`), or through the
   escalation or the command that the path names. An upsert that names no task is matched through its client key or its
   worktree path (below). Then the handler.

The task match compares the task of an ingest credential with the task of the request (section 2.6). A malformed id in the
path or the query is refused before it, as `VALIDATION_FAILED`. **Default.** When a body names another task and has an invalid
member too, `VALIDATION_FAILED` wins, because step 8 comes first. That answer speaks about the body alone and tells the caller
nothing about the other task. Step 8 reads the body and nothing that is stored. A refusal that needs a stored value is made by
the handler, after the task match, also when its code is `VALIDATION_FAILED`. Row 3 of `lifecycle.md` section 3.2 is one: an
upsert with the credential of its client key and the id of another task gets `FORBIDDEN`, and the validation error of that row
only when the task match passes.

Two rows can admit a request that has no credential: `POST /api/v1/tasks/upsert` and `POST /api/v1/escalations`. Such a
request passes step 7 with no principal yet and is judged at step 9, because only the body tells whether it may come
without one. An invalid body is answered at step 8 first, and that answer speaks about the body alone. An unknown
credential is refused at step 7, as on every other row. At step 9 a request without a credential is refused with
`UNAUTHENTICATED` when it is no first call: an upsert whose client key already has a credential is a repeat and needs
it, and so does an escalation that names a task. Whether a client key has a credential is a stored value, so the handler
decides this, before its other refusals. What admits a first upsert and an escalation without a task is set by M2-01
(section 10). The order is a default of the security baseline (`tasks/security-baseline/spec.md` section 5.1).

The task of an upsert is the one that `taskId` names. When `taskId` is null and the client key is known, it is the card
of that key (row 2 of `lifecycle.md` section 3.2), so a repeat presents the credential of that card. **Default.** When
`taskId` is null and the client key is new, it is the card of the pair that `worktreePath` leads to (row 6), which the
handler knows only after it has looked up the path. A credential that comes with such a request is compared with that
card: the credential of another card gets `FORBIDDEN` and nothing is stored, also when the pair has no card yet. So the
first upsert of a new client key comes without a credential, or with the credential of the card that it joins. Row 7 of
that table and a worktree list that failed find no card to compare with, and keep their own refusals (section 3.4). An
escalation whose `taskId` is null names no task, so there is nothing to match: who may open it is set by M2-01
(section 10).

The checks behind steps 2 and 7 are in `tasks/security-baseline/spec.md` (M0-14).

### 2.3 Content type and requests without a body

- Every `POST`, `PUT`, `PATCH` and `DELETE` carries `Content-Type: application/json`, also when it has no body.
  Otherwise it gets `UNSUPPORTED_MEDIA_TYPE`. The check is by method and comes before routing (section 2.2). No row has
  the method `PUT` or `DELETE`: under `/api` such a request gets 415 without the media type, and with it the 405 or the
  404 of section 2.1 (`tasks/security-baseline/spec.md` section 4.4).
- A row with `-` under Request takes no body. The server does not read one. **Default.** Its limit is 1 KiB and not zero, so
  that a missing limit in the route table stays a detectable mistake (M1-03).

### 2.4 Answers

| Case | Status |
|---|---|
| Success with a body | 200, `application/json`. **Default.** No route answers 201 or 202: a client needs one success rule. |
| Success without a body, `204` under Response | 204. **Default.** `spec.md` section 8 says which requests get none. |
| Refusal or failure | The status of the code (section 5), with the envelope of section 4. |
| Replay of an idempotency key | The stored status and the stored body, byte for byte, refusals included (M2-10). **Default.** Two kinds of answer are never stored, so a request with the same key runs again: a refusal by the checks of section 2.2, which come before the action, and every answer with a status of 500 or above (`INTERNAL_ERROR`, `SHUTTING_DOWN`, `HEAD_UNREADABLE`). Such a status says something about the daemon or the worktree at that time, not about the request. |

Every response that the middleware or a handler writes carries the header `X-Request-Id`. The server makes the value; an
id that a client sends is ignored (M0-28). An answer of `net/http` itself has no such header (section 4).

Every answer under `/api` that the middleware or a handler writes also carries `Cache-Control: no-store`. The header is
a default of the security baseline (`tasks/security-baseline/spec.md` section 4.5).

### 2.5 Write deadline

An ordinary route has the default write deadline that M0-28 sets for each request. The default write deadline does not apply
while a request of these rows waits or works. Each clears it and sets a new deadline before it writes:

| Row | While |
|---|---|
| `GET /api/v1/stream` | The whole connection; a new deadline before every event (`stream.md` section 2; M0-33) |
| `GET /api/v1/escalations/{id}/wait` | It waits for an answer (M2-09) |
| `POST /api/v1/hooks/claude/{event}` | It holds a repeated exchange of a gated call open (M2-48) |
| `POST /api/v1/backup` | **Default.** It copies the database, whose size has no bound (the route is built in M2-62) |
| `GET /api/v1/tasks/{id}/diff/files` and `GET /api/v1/tasks/{id}/diff/file` | **Default.** Each runs git, every call under its own deadline (`tasks/collectors/spec.md` section 5.1), and the second filters the patch, which can take seconds (`tasks/security-baseline/spec.md` section 9.2). The routes are built in M1-28 |

### 2.6 Access classes

| Class | Who may call it |
|---|---|
| `public-meta` | Anyone who passes the request checks of step 2. Two rows: the meta route, and the session exchange, whose credential is the token in its body. |
| `operator` | The operator session of a browser (M2-03), or the CLI over the local socket (M2-04). In simulate mode no credential is needed (D-09; `ServerMeta.sessionRequired`). |
| `ingest` | A runner with the ingest credential of the task, or the hook channel of the local socket (M2-05). Two rows can admit a request without a credential (section 2.2). |
| `simulate-only` | Registered only when the daemon runs with `--simulate`. In live mode the path gets the JSON 404 (M1-31). |

- Until M2-03 and M2-05 the class of a row is recorded and not enforced: the request checks are the only gate (D-09 (a)).
  `UNAUTHENTICATED` and `FORBIDDEN` cannot occur before then.
- The two codes do not overlap. No valid principal at all is `UNAUTHENTICATED`. A valid principal that may not call this row,
  or not for this task, is `FORBIDDEN`.
- **Default.** An ingest credential belongs to one task. For any other task id it gets `FORBIDDEN`, whether or not that task
  exists, so the answer does not tell a runner which tasks there are. The hook channel belongs to no single task; for it an
  id that names nothing is `NOT_FOUND`. M2-01 confirms the rule for M2-06 and M2-16.
- **Default.** The id of an escalation or a command does not name its task, so the daemon has to look it up: an unknown id is
  `NOT_FOUND`, and one that belongs to another task is `FORBIDDEN` (M2-09, M2-16). The difference tells a runner that the id
  exists. That is accepted: the id holds 62 random bits, and the threat model is a cooperative agent (D-09 (a)).

### 2.7 Decoders

M1-04 builds the decoders and adds them to the table in code as a column. A row takes its value from this table:

| Decoder | Rows | A member the type does not have |
|---|---|---|
| `operator` | Every row with a request type and the class `operator` or `simulate-only`, and `POST /api/v1/session` | `VALIDATION_FAILED`, which names the member |
| `ingest` | Every row with a request type and the class `ingest`, the hook row included | Accepted and counted, except a guarded member of the two card requests (`spec.md` section 4.1) |
| `none` | Every row with `-` under Request | The server reads no body (section 2.3) |

Two rows are a **default** of this document:

- `SessionExchangeRequest` is no operator request in the sense of `spec.md` section 8.3, because it has no key. It is decoded
  strictly all the same: only the page of the daemon sends it, so an unknown member is a mistake.
- The hook row reads its envelope, `HookExchangeRequest`, with the `ingest` decoder. The `signalbox` binary that runs the hook
  can be newer than the daemon, and a new member must not break a tool call.

No row has the `claude` decoder of M1-04. It reads the text in `HookExchangeRequest.payload`, after the envelope.

## 3. Route table

The column "Error codes" names groups and codes. A group stands for these codes:

| Group | Codes | Applies to |
|---|---|---|
| `base` | `HOST_NOT_ALLOWED`, `FORBIDDEN_ORIGIN`, `INTERNAL_ERROR`, `SHUTTING_DOWN` | Every row |
| `access` | `UNAUTHENTICATED`, `FORBIDDEN` | Every row of class `operator` or `ingest`. A `simulate-only` row checks no principal (`tasks/security-baseline/spec.md` section 5.1). |
| `write` | `UNSUPPORTED_MEDIA_TYPE`, `PAYLOAD_TOO_LARGE` | Every `POST` and `PATCH` |
| `body` | `INVALID_JSON`, `VALIDATION_FAILED` | Every row with a request type |
| `key` | `IDEMPOTENCY_KEY_REUSED` | Every row whose request type has an `idempotencyKey` |

No row names `METHOD_NOT_ALLOWED`, because the catch-all of section 2.1 answers it, nor `SCOPE_FROZEN` (section 5.3).

### 3.1 The table

| Method | Path | Access | Milestone | Request | Response | Error codes | Body limit |
|---|---|---|---|---|---|---|---|
| GET | `/api/v1/meta` | public-meta | M0 | - | `ServerMeta` | `base` | - |
| GET | `/api/v1/snapshot` | operator | M0 | - | `Snapshot` | `base`, `access` | - |
| GET | `/api/v1/stream` | operator | M0 | - | Event stream; the first event is a `Snapshot` | `base`, `access` | - |
| GET | `/api/v1/tasks` | operator | M1 | - | `TaskList` | `base`, `access`, `VALIDATION_FAILED` | - |
| GET | `/api/v1/tasks/{id}` | operator | M1 | - | `TaskCard` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND` | - |
| GET | `/api/v1/tasks/{id}/timeline` | operator | M1 | - | `TimelinePage` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND` | - |
| GET | `/api/v1/tasks/{id}/diff/files` | operator | M1 | - | `TaskDiff` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND` | - |
| GET | `/api/v1/tasks/{id}/diff/file` | operator | M1 | - | `FilePatch` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND`, `HEAD_SHA_MISMATCH` | - |
| GET | `/api/v1/repos` | operator | M1 | - | `RepoList` | `base`, `access`, `VALIDATION_FAILED` | - |
| GET | `/api/v1/repos/{id}` | operator | M1 | - | `Repo` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND` | - |
| GET | `/api/v1/escalations` | operator | M1 | - | `EscalationList` | `base`, `access`, `VALIDATION_FAILED` | - |
| GET | `/api/v1/control/state` | operator | M1 | - | `FreezeState` | `base`, `access` | - |
| GET | `/api/v1/metrics` | operator | M1 | - | `FleetMetrics` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND` | - |
| POST | `/api/v1/repos` | operator | M1 | `RepoRegisterRequest` | `Repo` | `base`, `access`, `write`, `body`, `key`, `SIMULATE_MODE` | 64 KiB |
| POST | `/api/v1/simulate/clock` | simulate-only | M1 | `SimClockRequest` | 204 | `base`, `write`, `body` | 64 KiB |
| POST | `/api/v1/simulate/reset` | simulate-only | M1 | - | 204 | `base`, `write` | 1 KiB |
| POST | `/api/v1/simulate/trigger` | simulate-only | M1 | `SimTriggerRequest` | 204 | `base`, `write`, `body`, `NOT_FOUND` | 64 KiB |
| POST | `/api/v1/tasks/upsert` | ingest | M2 | `TaskUpsertRequest` | `TaskUpsertResponse` | `base`, `access`, `write`, `body`, `NOT_FOUND`, `REPO_NOT_REGISTERED`, `SIMULATE_MODE` | 64 KiB |
| POST | `/api/v1/tasks/{id}/heartbeat` | ingest | M2 | `HeartbeatRequest` | 204 | `base`, `access`, `write`, `body`, `NOT_FOUND`, `SIMULATE_MODE` | 64 KiB |
| POST | `/api/v1/tasks/{id}/checks` | ingest | M2 | `CheckReportRequest` | 204 | `base`, `access`, `write`, `body`, `NOT_FOUND`, `SIMULATE_MODE` | 2 MiB |
| POST | `/api/v1/escalations` | ingest | M2 | `EscalationOpenRequest` | `Escalation` | `base`, `access`, `write`, `body`, `NOT_FOUND`, `SIMULATE_MODE` | 1 MiB |
| GET | `/api/v1/escalations/{id}/wait` | ingest | M2 | - | `EscalationWaitResponse` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND`, `WAITER_ATTACHED`, `SIMULATE_MODE` | - |
| GET | `/api/v1/control/poll` | ingest | M2 | - | `ControlPollResponse` | `base`, `access`, `VALIDATION_FAILED`, `NOT_FOUND`, `SIMULATE_MODE` | - |
| POST | `/api/v1/control/commands/{id}/ack` | ingest | M2 | `CommandAckRequest` | 204 | `base`, `access`, `write`, `body`, `NOT_FOUND`, `SIMULATE_MODE` | 64 KiB |
| POST | `/api/v1/tasks/{id}/holds/{holdId}/ack` | ingest | M2 | `CommandAckRequest` | 204 | `base`, `access`, `write`, `body`, `NOT_FOUND`, `SIMULATE_MODE` | 64 KiB |
| POST | `/api/v1/hooks/claude/{event}` | ingest | M2 | `HookExchangeRequest` | `HookExchangeResponse` | `base`, `access`, `write`, `body`, `LOCAL_SOCKET_ONLY`, `SIMULATE_MODE` | 32 MiB |
| POST | `/api/v1/escalations/{id}/resolve` | operator | M2 | `ResolveEscalationRequest` | `Escalation` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND`, `ESCALATION_NOT_OPEN`, `ESCALATION_NOT_RESOLVABLE`, `ACTION_NOT_SUPPORTED`, `HEAD_SHA_MISMATCH`, `HEAD_UNREADABLE`, `MERGE_GATE_BLOCKED` | 64 KiB |
| POST | `/api/v1/tasks/{id}/merge-review` | operator | M2 | `OperatorActionRequest` | `Escalation` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND`, `PRECONDITION_REFUSED`, `HEAD_UNREADABLE` | 64 KiB |
| POST | `/api/v1/tasks/{id}/done` | operator | M2 | `OperatorActionRequest` | `TaskCard` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND`, `PRECONDITION_REFUSED` | 64 KiB |
| POST | `/api/v1/tasks/{id}/budget` | operator | M2 | `TaskBudgetRequest` | `TaskCard` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND` | 64 KiB |
| PATCH | `/api/v1/repos/{id}/policy` | operator | M2 | `RepoPolicyRequest` | `Repo` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND` | 1 MiB |
| POST | `/api/v1/control/holds` | operator | M2 | `HoldRequest` | `FreezeState` or `TaskCard` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND`, `CONTROL_SEQUENCE_STALE`, `ACTION_NOT_SUPPORTED` | 64 KiB |
| POST | `/api/v1/control/holds/{id}/release` | operator | M2 | `HoldReleaseRequest` | `FreezeState` or `TaskCard` | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND`, `CONTROL_SEQUENCE_STALE`, `ACTION_NOT_SUPPORTED`, `PRECONDITION_REFUSED` | 64 KiB |
| POST | `/api/v1/session` | public-meta | M2 | `SessionExchangeRequest` | 204 | `base`, `write`, `body`, `UNAUTHENTICATED` | 64 KiB |
| POST | `/api/v1/session/links` | operator | M2 | - | `SessionLink` | `base`, `access`, `write`, `LOCAL_SOCKET_ONLY`, `SIMULATE_MODE` | 1 KiB |
| POST | `/api/v1/backup` | operator | M2 | `BackupRequest` | 204 | `base`, `access`, `write`, `body`, `key`, `LOCAL_SOCKET_ONLY`, `PRECONDITION_REFUSED` | 64 KiB |
| POST | `/api/v1/repos/{id}/purge` | operator | M2 | `RepoPurgeRequest` | 204 | `base`, `access`, `write`, `body`, `key`, `NOT_FOUND`, `LOCAL_SOCKET_ONLY`, `PRECONDITION_REFUSED` | 64 KiB |

These paths are a **default** of this document, because the plan leaves them to it: the three simulate routes, the
acknowledgement by hold id, `done`, the two session routes, `backup` and `purge`.

### 3.2 Body limits

**Default.** Each limit admits the largest valid body of its request type, with every character of a text escaped in JSON
(up to 12 bytes for one code point), rounded up:

| Limit | Rows | Largest valid body, from the limits of `spec.md` section 3.9 |
|---|---|---|
| 1 MiB | Policy | 2 lists of 200 patterns of 200 code points: about 961,000 bytes |
| 2 MiB | Checks | 50 reports with name, URL and summary: about 1,455,000 bytes |
| 1 MiB | Escalations | Texts, options, links, 65536 bytes of tool input and a path: about 722,000 bytes |
| 32 MiB | Hook exchange | Not bounded by the contract: the payload is what Claude Code writes, carried as JSON text inside a string. |
| 64 KiB | Every other row with a body | The largest is the upsert: about 36,000 bytes |

The hook limit is **unverified** against real payloads. 32 MiB is the cap of the recorder of the spikes (M0-06). The recordings
of M2-42 show real sizes. A payload over the limit is refused with `PAYLOAD_TOO_LARGE`, and the hook then follows the rule for
a bad answer of its spec (M2-39). When the security baseline (M0-14) changes a text limit, the rows above are checked again.

### 3.3 Reads and query parameters

**Default.** A query parameter that is not in this table is ignored. A bad value is `VALIDATION_FAILED` and names the parameter.

| Route | Parameter | Meaning |
|---|---|---|
| `/tasks`, `/repos`, `/escalations`, `/metrics` | `repoId` | Only this repository. Absent means all. **Default.** For the three lists an unknown id gives an empty list. For `/metrics` it is `NOT_FOUND`, because figures over nothing would read as real zeros. |
| `/tasks/{id}/timeline` | `limit` | Whole number from 1 to 200. **Default.** 50 when absent. |
| `/tasks/{id}/timeline` | `cursor` | The `nextCursor` of the page before. Opaque. Absent means the newest page. |
| `/tasks/{id}/diff/file` | `path` | Required. The `path` of an entry of the file list. |
| `/tasks/{id}/diff/file` | `group` | Required: `committed` or `uncommitted` (`DiffGroup`). A file can be in both groups, with two patches. |
| `/tasks/{id}/diff/file` | `base` | Required: the `baseSha` of the file list. Left out only when that value was null; then `group` must be `uncommitted`. |
| `/tasks/{id}/diff/file` | `head` | Required: the `headSha` of the file list. That value is null only in a list with `available: false`, which has no file to ask for (section 3.4). |
| `/escalations/{id}/wait` | `timeoutSec` | Whole number, 0 or more. The server clamps it to its window. Absent means the window. The length of the window is set by the control-plane spec (M2-01). |
| `/control/poll` | `taskId` | Required. |
| `/control/poll` | `after` | The `cursor` of the poll before. Absent means every live command (section 3.4). |

| List | Holds | Order (**default**) |
|---|---|---|
| Tasks | The cards that `lifecycle.md` section 9.2 lists (M0-12). No card row is deleted except by a purge; that section says when a finished card and a card on the default branch are left out. Every card of the list has `inTaskList` true (`spec.md` section 7.3). `GET /tasks/{id}` also returns a card that the list leaves out, with the value false. | Display name of the repository, repository id, `startedAt` with the oldest first, id |
| Repositories | Every registered repository | Display name, id |
| Escalations | Every open one, and those closed in the last 24 hours, at most the 200 newest of these (**default**) | Open ones first, the oldest first; then closed ones, the newest first |
| Timeline | The events of scope `task` of this task | `createdAt`, then id, the newest first |

Names compare by code point. The lists have no paging, only the timeline has: keyset paging on time and id, so no event is
lost or repeated when rows are added between two pages (M1-08). An event of scope `repo` or `fleet` has no read route in v1: it
reaches a client on the stream alone.

`signalbox status` calls `GET /api/v1/meta`, `GET /api/v1/tasks` and `GET /api/v1/repos`, and prints the lines in the order of
the task list; `--json` prints the body of the second, a `TaskList` (`tasks/foundation-ci/spec.md` section 8.6). The three rows
above are what it needs.

### 3.4 Rules of single routes

| Route | Rule |
|---|---|
| `POST /repos` | The daemon resolves the path itself (`spec.md` section 8.3). A second registration of the same git common directory answers 200 with the existing `Repo` and adds no row. It reads the path of the main worktree, the default branch and the GitHub identity again and stores them, and it changes nothing else (`lifecycle.md` RI-1, `tasks/store-schema-v1/spec.md` section 7.4, M1-17). A path that the registration refuses is `VALIDATION_FAILED` on `path`, and the `message` of that field says which case it is: a path in no git repository, a bare repository, a repository with SHA-256 object names, one whose path holds a newline, one whose main worktree cannot be found from the path, and one in which no default branch with a valid name is found (`lifecycle.md` RI-6, `tasks/collectors/spec.md` section 4.1, and `tasks/collectors/spec.md` section 3.5 for the newline). When the daemon cannot ask git, because git is missing or too old or the probe times out or ends in another way, the path is not at fault: the answer is `INTERNAL_ERROR` with a `message` that says so, and no repository is stored or changed. **Default.** |
| Diff, both routes | They answer 200 with `available: false` and a reason, never `NOT_FOUND`, before the first collection pass of the repository has finished, for a removed worktree, and for a simulated task (until M2-69). **Default.** They answer the same when git fails or takes too long. **Default.** So does a worktree that has no commit yet: without a HEAD there is no commit to compare a request with. An unknown task is `NOT_FOUND`. |
| `GET /tasks/{id}/diff/file` | The server reads HEAD itself. A `head` that is not the current HEAD is 409 `HEAD_SHA_MISMATCH` with the comparison `requested_vs_head`. A `base` that is not a full commit id, or not an ancestor of HEAD, is `VALIDATION_FAILED`. So is a `path` that is not in the list of the requested group; it is refused before git runs (M1-28). |
| `POST /tasks/upsert` | A `worktreePath` in no registered repository is `REPO_NOT_REGISTERED`, and nothing is stored (D-06). When the worktree list failed or timed out and gave no match, the daemon does not know whether the path is registered: the upsert is refused with a code that allows another try, never with `REPO_NOT_REGISTERED`, and nothing is stored (`lifecycle.md` CW-7). No code of section 5 has that meaning yet. M2-01 names it (section 10). |
| `POST /escalations` | A repeat with the same `clientKey`, or with the same session and tool call, answers 200 with the existing escalation, unchanged, whatever its status is now. `merge_review` is `VALIDATION_FAILED` on `kind` (M2-07). |
| `GET /escalations/{id}/wait` | One waiter for each escalation. A second one is refused; it does not replace the first (M2-09). An escalation that is already closed is answered at once. An unknown id is `NOT_FOUND`, and an escalation of another task is `FORBIDDEN` (section 2.6). A waiter that is attached when the daemon stops gets `SHUTTING_DOWN`. |
| `GET /control/poll` | No side effect. A command is live while it is neither acknowledged nor expired, and the poll returns live commands only, by `sequence`. **Default.** The `cursor` of an answer never passes a live command: it stands before the oldest one, or after the newest command of the task when none is live. So a poll with the cursor of the poll before returns every live command again, whether or not the runner saw it. Delivery is at least once, and a runner knows a repeat by its `sequence` (M2-16). |
| `POST /control/commands/{id}/ack` | A command of another task is `FORBIDDEN`. A second acknowledgement keeps the first and answers 204. What an expired command does is set by M2-01. |
| `POST /tasks/{id}/holds/{holdId}/ack` | A standing hold that has no live command, for example because the command expired, is acknowledged by the id of the hold. The path names the task too, because a repo or fleet hold covers many tasks and the acknowledgement is about one. **Default** for the rest; M2-01 confirms it. `observed` is `stopped` for a hold with the reason `kill` and `paused` for any other; another value is `VALIDATION_FAILED` on `observed`. A hold that does not cover the task now, because it was released, has another scope or never existed, is `NOT_FOUND`, and the runner polls again. When a live command of this hold for this task still exists, the command is acknowledged with the hold and is not delivered again. A second acknowledgement of the same hold by the same task answers 204. It keeps the first while no hold over the task has changed since. After such a change `observed` is null again (`spec.md` section 7.4), so the next acknowledgement of a hold that still covers the task counts again and sets `observed`, `ackAt` and `ackVia`. When several holds cover the task, `stopped` is not replaced by `paused` as long as a `kill` hold is among them. |
| `POST /hooks/claude/{event}` | The local socket alone serves it. Over TCP it answers 403 `LOCAL_SOCKET_ONLY` (in simulate mode `SIMULATE_MODE`, like every ingest row). On the socket it answers 200 with a `HookExchangeResponse`, also when there is nothing to print (`outcome` `empty`). **Default.** An exchange that finds another one attached to the same escalation is answered `pending` at once and attaches nothing: a repeat can arrive before the daemon has seen the end of the one before. It never gets `WAITER_ATTACHED`, because the hook ends in a deny after any bad answer that follows a `pending` (M2-44). The names of `{event}`, and the answer to a name the daemon does not know, are set by M2-39. |
| `POST /escalations/{id}/resolve` | **Default** for the order of the refusals; M2-01 confirms it. First `ESCALATION_NOT_OPEN`, then `VALIDATION_FAILED` on `optionId` for an option that the escalation does not have, then `ACTION_NOT_SUPPORTED`, `ESCALATION_NOT_RESOLVABLE`, `VALIDATION_FAILED` for a missing note or commit, the commit sent against the pin, `HEAD_UNREADABLE`, HEAD against the pin, and last `MERGE_GATE_BLOCKED`. The two comparisons are section 5.2. HEAD is read before the transaction, in the `prepare` step of M2-10. A read that fails is not a failed `prepare`: the step hands on "no HEAD" in place of a commit, and the transaction refuses at the place that the order gives. So a closed escalation or an old commit gets its 409 also when the worktree is gone, and a resolution that compares no commit does not need HEAD at all. **Default.** A merge review of a card whose worktree is gone (`lifecycle.md` section 6.3) cannot be approved or overridden: a try that passes the checks before it answers `HEAD_UNREADABLE`, until the worktree is listed again. An action that compares no commit, such as `reject`, is not affected, and the review expires as `superseded` when the pull request is merged or closed (M2-13). Whether such a review still offers `approve` and `override` is set by M2-01. |
| `POST /tasks/{id}/merge-review` | Only for a repository without a GitHub identity: with one, the daemon opens the review itself (M2-13). The review is pinned to the local HEAD. **Default.** A second request while a review is open answers 200 with that review, also when HEAD cannot be read, and moves no pin. **Default.** The pin follows the local HEAD: when the git collector sees a new one, the daemon moves the pin of the open review, as it does for a new pull request head. M2-01 confirms it. `HEAD_UNREADABLE` is the last refusal of this route: `NOT_FOUND`, `PRECONDITION_REFUSED` and the answer to a repeat come before it. HEAD is read as on the resolve route, in the `prepare` step. When the worktree of such a card is removed, the card is `canceled`, as every queued or working card is: without a pull request it is never in review (`lifecycle.md` section 6.2). No rule ends its open review then: M2-13 ends a review with its pull request, and this one has none. So the review stays open and keeps the card listed (`lifecycle.md` section 9.2), `approve` and `override` answer `HEAD_UNREADABLE` until the worktree is listed again, as the row of the resolve route says, and `reject` is not affected. Whether a canceled card ends its review is set by M2-01. |
| `POST /tasks/{id}/done` | An open awaiting-input item does not refuse the action, and marking the task done ends that item as `superseded` (`lifecycle.md` section 9.4, M2-71). Every other open escalation is `PRECONDITION_REFUSED` with `escalation_open`. |
| `PATCH /repos/{id}/policy` | The body is the complete set of editable values, although the method is `PATCH`: the values that `Repo` has and the request lacks stay as they are (`spec.md` section 8.3). |
| `POST /control/holds` | **Default** for the order of the refusals; M2-01 confirms it. First `NOT_FOUND` for an unknown task or repository, then `CONTROL_SEQUENCE_STALE`, then `ACTION_NOT_SUPPORTED`. |
| `POST /control/holds/{id}/release` | **Default** for the order of the refusals; M2-01 confirms it. First `NOT_FOUND` for an id that never named a hold, then `CONTROL_SEQUENCE_STALE`, then `NOT_FOUND` for a hold that is not in force any more, then `PRECONDITION_REFUSED` for a hold that this route may not lift, then `ACTION_NOT_SUPPORTED`. When another tab released the hold, the release raised the sequence: a view from before it gets `CONTROL_SEQUENCE_STALE`, and a view from after it gets `NOT_FOUND`. Which holds the route may not lift is set by M2-01. |
| `POST /session` | Exchanges the one-time token of the printed URL for the session cookie, set in the answer. The token is in the body, so that it is in no request line and no `GET` changes anything. A used, expired, unknown or malformed token is `UNAUTHENTICATED` and sets no cookie. Where the token stands in the URL, and the name and life of the cookie, are set by M0-14. |
| `POST /session/links` | Issues a new one-time URL. Local socket only. It ends no session (M2-03). |
| `POST /backup`, `POST /repos/{id}/purge` | Local socket only (M2-62). A relative backup path is `VALIDATION_FAILED`; an existing target is `PRECONDITION_REFUSED`. A purge ends every open stream after its commit (`stream.md` section 3.3). |

### 3.5 Simulate mode

- Every row of class `ingest`, the hook row and the wait and poll rows included, `POST /api/v1/repos` and
  `POST /api/v1/session/links` answer 409 `SIMULATE_MODE`. Nothing is stored, no git or `gh` process starts, and the answer
  is never an `allow` and never a `HookExchangeResponse` (M1-31).
- **Default.** `backup` and `purge` are not refused. They work as in live mode, on the database that simulate
  mode has for itself (ADR-0015).
- The three `simulate-only` rows exist only in this mode. `clock` moves the clock and lets everything that falls due happen
  before it answers. `reset` returns the daemon to its seed and ends every open stream. `trigger` causes one event;
  `stream_drop` ends every open stream.
- A reset that fails is `INTERNAL_ERROR`, and the state before it is still served.

## 4. The error envelope

Every answer with a status of 400 or above, on any path under `/api`, is `application/json` and has this shape:

```json
{"error": "NOT_FOUND", "message": "No task has this id."}
```

| Rule | Value |
|---|---|
| `error` | One value of `ErrorCode`. A client branches on this member and on the extra members of the code, never on `message`. |
| `message` | One English sentence for a person. It never repeats a header value, a token, a panic text or a file path the client did not send. |
| Extra members | Some codes have more members, on the top level beside the two (section 5.1). An answer has every extra member of its own code and none of another code: such a member is absent, not null. |
| Types | An answer whose code has no extra members is an `ErrorEnvelope`, with the two members. A code with extra members has a type of its own, with the two members and its own. Its name is the words of the code, each with a capital first letter, and `Error`: `HeadShaMismatchError` for `HEAD_SHA_MISMATCH`. Each type is registered (M0-21, M1-03), and within each every member is present (`spec.md` section 3.6). `error` says which type an answer has. No other member of the contract selects the type of its object; here the product spec fixes the shape (L460). So `reason` is a text under two codes and a `PreconditionReason` under a third. |
| Unknown code | A client treats it as a generic failure and shows `message` (M2-26). |
| One writer | Each shape has one writer. One function writes the `ErrorEnvelope` of every code that has no extra members (M0-28). Each type of a code with extra members has one function that writes it (M1-03; M0-28 has the one for `PAYLOAD_TOO_LARGE`). Every writer takes the status from the one table that holds the status of each code (M1-03). No handler builds an error body by hand. |

Three failures lie outside this rule. The first: `net/http` answers a request that it cannot accept before any handler
runs, with 400, 417, 431, 501 or 505 and without an envelope. Examples are malformed headers, headers that are too large
(431), and an HTTP/1.1 request that has no `Host`, two of them or a malformed one. Such an answer has no `X-Request-Id`
and none of the response headers of the security baseline. The list can change with a release of Go, so a client treats an
answer that is not JSON as a generic failure. `tasks/M0-28/spec.md` has the requests that were run, with the header limit
of the daemon.

The second: once the daemon drains, a request that arrives on an open connection gets no answer and the connection
closes. A client treats that like `SHUTTING_DOWN`. A request that still runs at the deadline of the shutdown is cut in
the same way, and its action may have happened. A client cannot tell the two apart, so it repeats the request with the
same idempotency key (`spec.md` section 3.2). The third: a stream that has started cannot answer an error any more. It
ends, and the client connects again.

## 5. Error codes

The product spec fixes one string, `HEAD_SHA_MISMATCH` (L460). The other strings are a **default** of this document, and so is
the status of a failed validation: 422 for every such failure, a missing `reviewedHeadSha` and a blank override note included.
The findings name 400 for the first and 422 for the second; the plan tests 422 for the blank note (M2-12) and asks for one
status (M1-03). 400 is left for a body that is not one JSON object. Section 9 names the other statuses that this
document chose.

| Code | Status | Trigger | Extra members | Test |
|---|---|---|---|---|
| `INVALID_JSON` | 400 | V2-06. The body is not one JSON object: an empty body, a syntax error, another value such as `null` or an array, data after the value, a duplicate member, or invalid UTF-8. | - | `should_return_invalid_json_code_when_body_is_not_json` (M1-04) |
| `VALIDATION_FAILED` | 422 | V2-06. The body or a parameter parses and breaks a rule: an unknown member of an operator request, a member that is missing where the contract needs it (`spec.md` section 3.6), a bad id, cursor or limit, an option that the escalation does not have, a text over its limit, a pattern that does not compile. | `fields` | `should_return_field_list_when_validation_fails` (M1-04) |
| `UNAUTHENTICATED` | 401 | V2-06. The row needs a principal and the request has no valid one: no session, an unknown credential, a used or expired one-time token. | - | `should_return_unauthenticated_when_operator_route_has_no_session` (M2-03) |
| `FORBIDDEN` | 403 | The principal is valid and may not do this: another access class, or the task of another credential. | - | `should_return_forbidden_when_ingest_principal_calls_an_operator_route` (M2-05) |
| `FORBIDDEN_ORIGIN` | 403 | V2-06. Fetch metadata or `Origin` says that another site sent the request, or one of the two headers is sent twice (`tasks/security-baseline/spec.md` section 4.3). | - | `should_refuse_when_origin_differs_from_host_or_is_null` (M0-29) |
| `HOST_NOT_ALLOWED` | 403 | The `Host` header is not on the allow-list: another name, another port, no port, an empty header, or none at all in HTTP/1.0. Or the request target names a host, whatever the host is (`tasks/security-baseline/spec.md` section 4.2). An HTTP/1.1 request without `Host` never reaches this check: `net/http` answers it (section 4). | - | `should_refuse_get_and_stream_when_host_header_is_not_allowed` (M0-29) |
| `LOCAL_SOCKET_ONLY` | 403 | The row is served on the local socket alone, and the request came over TCP. | - | `should_refuse_hook_endpoint_when_request_arrives_over_tcp` (M2-45) |
| `NOT_FOUND` | 404 | V2-06. No such path, a well-formed id that names nothing, or a hold that is not in force or does not cover the task (section 3.4). | - | `should_return_json_404_when_api_path_is_unknown` (M0-28) |
| `METHOD_NOT_ALLOWED` | 405 | V2-06. The path exists under another method. The `Allow` header lists the methods. | - | `should_return_json_405_with_allow_header_when_method_is_wrong` (M0-28) |
| `HEAD_SHA_MISMATCH` | 409 | V2-06. A commit that the client sent, or that a merge review is pinned to, is not the one the server compares it with (section 5.2). | `expected`, `actual`, `comparison` | `should_return_head_sha_mismatch_with_expected_and_actual_when_head_moved_after_review` (M2-11) |
| `ESCALATION_NOT_OPEN` | 409 | V2-06. The escalation is already resolved or expired: a second key, another tab, or an answer after the deadline. | `status`, `resolution`, `expiryOutcome` | `should_return_not_open_with_existing_resolution_when_second_key_resolves_again` (M2-11) |
| `ESCALATION_NOT_RESOLVABLE` | 409 | The escalation is open, and the action is not in its `allowedActions`: nothing waits for the answer, or the resolution matrix excludes the action. | `reason`, `allowedActions` | `should_refuse_reply_when_matrix_disallows_it` (M2-11) |
| `MERGE_GATE_BLOCKED` | 409 | V2-06. `approve` on a merge review whose gate is not eligible. The blockers name each failing, running, missing or unknown check. | `blockers` | `should_block_approval_with_blocker_list_when_required_check_is_failing_running_or_missing` (M2-12) |
| `SCOPE_FROZEN` | 409 | V2-06. An action that would start work in a scope that a hold covers. No v1 route sends it (section 5.3). | `holds` | `should_return_documented_status_and_envelope_when_each_error_code_is_written` (M1-03) |
| `CONTROL_SEQUENCE_STALE` | 409 | `seenSequence` is not the current sequence, so the view behind the request was out of date. Nothing changed. | `currentSequence` | `should_refuse_with_conflict_when_seen_control_sequence_is_stale` (M2-15) |
| `ACTION_NOT_SUPPORTED` | 409 | The session kind of the task cannot honour a hold or a reply (`TaskCard.capabilities`). | `action`, `reason` | `should_reject_action_with_capability_code_when_session_kind_cannot_honour_it` (M2-17) |
| `PRECONDITION_REFUSED` | 409 | The state of the daemon does not allow the action. The reason says which condition failed. | `reason` | `should_refuse_purge_when_confirmation_text_does_not_match` (M2-62), `should_refuse_when_task_has_an_open_escalation` (M2-71) |
| `WAITER_ATTACHED` | 409 | A wait call for an escalation on which another call already waits. The hook route never sends it (section 3.4). | - | `should_refuse_second_waiter_when_one_is_attached` (M2-09) |
| `REPO_NOT_REGISTERED` | 409 | An upsert names a path that is in no registered repository. After `signalbox repo add` the same request succeeds. | `hint` | `should_refuse_with_register_hint_when_repo_is_not_registered` (M2-06) |
| `SIMULATE_MODE` | 409 | The daemon runs with `--simulate` and takes no real work: ingest, a hook call, a repository registration, a session link. | - | `should_refuse_ingest_request_when_daemon_runs_in_simulate_mode` (M1-31) |
| `IDEMPOTENCY_KEY_REUSED` | 409 | V2-06. The key was used for a request with another body. Nothing ran. | - | `should_reject_with_key_reused_when_same_key_has_a_different_hash` (M2-10) |
| `PAYLOAD_TOO_LARGE` | 413 | V2-06. The body is larger than the limit of its row. | `limitBytes` | `should_reject_body_with_payload_too_large_when_over_route_limit` (M0-28) |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | V2-06. A `POST`, `PUT`, `PATCH` or `DELETE` whose content type is not `application/json`, names a charset other than UTF-8, has a `*` or a byte outside ASCII, or is sent twice (`tasks/security-baseline/spec.md` section 4.4). | - | `should_return_415_when_mutating_request_is_text_plain` (M0-29) |
| `INTERNAL_ERROR` | 500 | V2-06. A panic, a failed store write, or any failure without a code of its own. | - | `should_return_internal_error_envelope_when_handler_panics` (M0-28) |
| `SHUTTING_DOWN` | 503 | V2-06. The daemon is stopping. The client may try again. | - | `should_answer_shutting_down_when_daemon_stops_while_waiter_is_attached` (M2-09) |
| `HEAD_UNREADABLE` | 503 | The daemon could not read HEAD of the worktree, so it cannot compare a pin or set one: git failed or took too long, or the worktree is gone (section 3.4). Nothing was resolved. | - | `should_refuse_and_record_no_resolution_when_head_cannot_be_read` (M2-11) |

`SHUTTING_DOWN` is a reason to try again. A hook that already got `pending` repeats its exchange until its own deadline and
then denies, in both fail modes (M2-44).

### 5.1 Extra members

| Code | Member | Type | Null | Meaning |
|---|---|---|---|---|
| `VALIDATION_FAILED` | `fields` | `FieldError[]` | no | Every invalid field, not only the first. At least one. |
| `HEAD_SHA_MISMATCH` | `expected` | `CommitSHA` | no | The commit the client sent. |
| `HEAD_SHA_MISMATCH` | `actual` | `CommitSHA` | no | The commit the server compared with: the pin or HEAD (section 5.2). |
| `HEAD_SHA_MISMATCH` | `comparison` | `ShaComparison` | no | Which comparison failed. |
| `ESCALATION_NOT_OPEN` | `status` | `EscalationStatus` | no | `resolved` or `expired`. |
| `ESCALATION_NOT_OPEN` | `resolution` | `EscalationResolution` | yes | The resolution in force. Null when it expired. |
| `ESCALATION_NOT_OPEN` | `expiryOutcome` | `ExpiryOutcome` | yes | Why it expired. Null when it was resolved. |
| `ESCALATION_NOT_RESOLVABLE` | `reason` | `string` | no | What the UI shows, for example "Answer in the terminal". |
| `ESCALATION_NOT_RESOLVABLE` | `allowedActions` | `ResolutionAction[]` | no | The actions allowed now. May be empty. |
| `MERGE_GATE_BLOCKED` | `blockers` | `GateBlocker[]` | no | What blocks the approval. At least one. |
| `SCOPE_FROZEN` | `holds` | `Hold[]` | no | The holds that cover the scope. |
| `CONTROL_SEQUENCE_STALE` | `currentSequence` | `integer` | no | The sequence now. |
| `ACTION_NOT_SUPPORTED` | `action` | `CapabilityAction` | no | The action that was refused. |
| `ACTION_NOT_SUPPORTED` | `reason` | `string` | no | The reason of the capability. |
| `PRECONDITION_REFUSED` | `reason` | `PreconditionReason` | no | The condition that failed. |
| `REPO_NOT_REGISTERED` | `hint` | `string` | no | The command that registers the repository. It names `signalbox repo add`. |
| `PAYLOAD_TOO_LARGE` | `limitBytes` | `integer` | no | The limit of the row, in bytes. |

```json
{
  "error": "HEAD_SHA_MISMATCH",
  "message": "The commit you reviewed is no longer HEAD.",
  "expected": "1111111111111111111111111111111111111111",
  "actual": "2222222222222222222222222222222222222222",
  "comparison": "pin_vs_head"
}
```

```json
{
  "error": "VALIDATION_FAILED",
  "message": "The request has 1 invalid field.",
  "fields": [
    {
      "field": "protectedGlobs[3]",
      "message": "glob: pattern \"src/[ab]\", byte 4: \"[\": character classes are not supported",
      "patternKind": "\"[\": character classes are not supported",
      "patternOffset": 4
    }
  ]
}
```

### 5.2 The commit comparisons

This is the 409 rule of L460 with real routes (V2-06). `expected` is always the commit the client sent.

| `comparison` | Route | Compared | `actual` |
|---|---|---|---|
| `reviewed_vs_pin` | Resolve, with an action that needs the commit (`spec.md` section 8.3) | `reviewedHeadSha` with `Escalation.expectedHeadSha`. Runs first. | The pin |
| `pin_vs_head` | The same request, when the first comparison held | The pin with HEAD, which the server reads at that moment | HEAD |
| `requested_vs_head` | One file's patch | `head` with HEAD | HEAD |

The daemon moves the pin of a merge review itself: to a new pull request head (M2-13) or, without GitHub, to a new local HEAD
(section 3.4). No call of a client moves it. What settles a mismatch depends on the comparison:

| `comparison` | What the client does |
|---|---|
| `reviewed_vs_pin` | It makes the recovery call that V2-06 asks for, `GET /api/v1/tasks/{id}/diff/files`. That returns the current `headSha`, which the client sends with its next approval, under a new key and after the operator has seen the new commits. This settles the case in which the pin has moved to the new HEAD. When the `headSha` that comes back is still not `actual`, the worktree and the pin differ, and the next row applies. |
| `pin_vs_head` | The worktree is not at the commit under review, and loading the diff again does not settle it (M2-30). With a pull request, the worktree is ahead of its head or behind it, and a push or an update of the worktree settles it. After a push the next poll moves the pin, and then the row above applies. Without GitHub, the next pass of the git collector moves the pin in the same way. For a permission that is pinned to HEAD, M2-01 says what follows. |
| `requested_vs_head` | It loads the file list again and asks for the patch with the new `headSha`. |

### 5.3 `SCOPE_FROZEN` has no sender in v1

V2-06 lists the code, so it exists. The plan gives a hold another effect on every route it touches: a wait answers `paused`, a
hook gets its output from the hold, the poll lists the hold, a task that is upserted under a freeze is created with the hold in
force, and an approval under a hold is stored and released later (M2-09, M2-15, M2-16, M2-49). Refusing one of these calls
would lose the report or the answer. The code is kept for a route that starts work, which v1 does not have. M2-01 may use it
where its rules need a refusal; that adds the code to a row, with a changelog entry.

### 5.4 Codes that other tasks asked for

| Asked by | Refusal | Code |
|---|---|---|
| M2-08 | A resolution or an attach after the deadline | `ESCALATION_NOT_OPEN`; a wait call gets the answer `expired` instead |
| M2-15 | A repo or fleet kill, a blank reason | `VALIDATION_FAILED` |
| M2-06 | A lower counter, a guarded member, a reserved harness or enforcement mode | `VALIDATION_FAILED` |
| M2-03 | A new link requested over TCP | `LOCAL_SOCKET_ONLY` |
| M2-62 | Wrong confirmation, active hold, open escalation, existing target | `PRECONDITION_REFUSED` |
| M2-71 | Already finished, or an open escalation other than the awaiting-input item (`lifecycle.md` section 9.4) | `PRECONDITION_REFUSED` |
| M2-05 | A principal that cannot be resolved because of a failure | `INTERNAL_ERROR`; the request is never admitted |

## 6. Types and enums of this document

#### Snapshot

The body of `GET /api/v1/snapshot` and the data of the first event of every stream. Built in one read transaction (M0-33).

| Field | Type | Null | Meaning |
|---|---|---|---|
| `server` | `ServerMeta` | no | With build id, mode and server time. |
| `repos` | `Repo[]` | no | As `RepoList.repos`. |
| `repoHealth` | `RepoHealth[]` | no | One for each repository, in the order of `repos`. |
| `tasks` | `TaskCard[]` | no | As `TaskList.tasks`: the listed cards, composed, each with its sessions, checks and open escalation ids. |
| `escalations` | `Escalation[]` | no | As `EscalationList.escalations`: open and recently closed ones. |
| `freeze` | `FreezeState` | no | The repo and fleet holds in force. Task holds are on the cards. |
| `metrics` | `FleetMetrics` | yes | Null until the daemon has computed the figures once. A client shows null as "unknown". |

- M0-21 and M0-33 ship `server`, `repos` and `tasks`; M1-49 and M1-29 add the others. All of them are in the contract that
  M1-05 freezes.
- Checks and sessions have no list of their own: they are members of the card. The timeline is not in the snapshot: the drawer
  reads it for one task (**default**).

#### TaskList

| Field | Type | Null | Meaning |
|---|---|---|---|
| `tasks` | `TaskCard[]` | no | In the order of section 3.3. |

#### RepoList

| Field | Type | Null | Meaning |
|---|---|---|---|
| `repos` | `Repo[]` | no | In the order of section 3.3. |

#### EscalationList

| Field | Type | Null | Meaning |
|---|---|---|---|
| `escalations` | `Escalation[]` | no | In the order of section 3.3. A client that wants the open ones filters by `status`. |

#### TimelinePage

| Field | Type | Null | Meaning |
|---|---|---|---|
| `events` | `TimelineEvent[]` | no | The newest first. |
| `nextCursor` | `string` | yes | Passed as `cursor` for the next, older page. Null at the end. |

#### FieldError

| Field | Type | Null | Meaning |
|---|---|---|---|
| `field` | `string` | no | The JSON path of the member, for example `options[2].label`, or the name of a parameter. |
| `message` | `string` | no | One sentence for a person. |
| `patternKind` | `string` | yes | For a glob pattern that does not compile: the kind of the pattern error of `internal/glob`. Null otherwise. |
| `patternOffset` | `integer` | yes | The byte of the pattern where the problem starts. Null with `patternKind`. |

#### SessionExchangeRequest

Not an operator request: it carries no idempotency key, because the token works once.

| Field | Type | Null | Meaning |
|---|---|---|---|
| `token` | `string` | no | The one-time token of the printed URL. A secret: never logged, never in a fixture as a real value. |

#### SessionLink

| Field | Type | Null | Meaning |
|---|---|---|---|
| `url` | `string` | no | The one-time URL to open. It holds a secret and is treated like the token. |
| `expiresAt` | `Timestamp` | no | When the link stops working if nobody opens it. A link always has this end (`tasks/security-baseline/spec.md` section 6.1). It also stops working at its first use, and when a newer link replaces it. |

#### BackupRequest

| Field | Type | Null | Meaning |
|---|---|---|---|
| `idempotencyKey` | `string` | no | `spec.md` section 3.2. |
| `path` | `string` | no | Absolute path of the file to create on the daemon's host. It must not exist. |

#### RepoPurgeRequest

| Field | Type | Null | Meaning |
|---|---|---|---|
| `idempotencyKey` | `string` | no | `spec.md` section 3.2. |
| `confirmation` | `string` | no | The text the person typed. The daemon compares it; M2-62 fixes which text, by default the display name. |

`BackupRequest.path` is the one path in a request that chooses where the daemon writes. That is why the row takes no browser
request at all and never replaces a file.

### 6.1 Enums

| Enum | Values | Notes |
|---|---|---|
| `ErrorCode` | `INVALID_JSON`, `VALIDATION_FAILED`, `UNAUTHENTICATED`, `FORBIDDEN`, `FORBIDDEN_ORIGIN`, `HOST_NOT_ALLOWED`, `LOCAL_SOCKET_ONLY`, `NOT_FOUND`, `METHOD_NOT_ALLOWED`, `HEAD_SHA_MISMATCH`, `ESCALATION_NOT_OPEN`, `ESCALATION_NOT_RESOLVABLE`, `MERGE_GATE_BLOCKED`, `SCOPE_FROZEN`, `CONTROL_SEQUENCE_STALE`, `ACTION_NOT_SUPPORTED`, `PRECONDITION_REFUSED`, `WAITER_ATTACHED`, `REPO_NOT_REGISTERED`, `SIMULATE_MODE`, `IDEMPOTENCY_KEY_REUSED`, `PAYLOAD_TOO_LARGE`, `UNSUPPORTED_MEDIA_TYPE`, `INTERNAL_ERROR`, `SHUTTING_DOWN`, `HEAD_UNREADABLE` | Upper case, unlike the other enums, because L460 fixes `HEAD_SHA_MISMATCH`. A new code is an additive change (`spec.md` section 3.8). |
| `ShaComparison` | `reviewed_vs_pin`, `pin_vs_head`, `requested_vs_head` | Section 5.2. |
| `PreconditionReason` | `confirmation_mismatch`, `hold_active`, `escalation_open`, `target_exists`, `task_finished`, `github_repo`, `hold_not_releasable` | Purge: the first three. Backup: `target_exists`. Mark done: `task_finished`, and `escalation_open` for an open escalation other than the awaiting-input item (`lifecycle.md` section 9.4). Merge review: `github_repo`, `task_finished`. Release: `hold_not_releasable`. |

## 7. The eight endpoints of product spec section 4.2

| Spec line | Product spec endpoint | v1 |
|---|---|---|
| L337 | `POST /api/v1/tasks/upsert` | Kept, with `TaskUpsertRequest` in place of the card. |
| L338 | `POST /api/v1/tasks/:id/heartbeat` | Kept as `/api/v1/tasks/{id}/heartbeat`. |
| L339 | `POST /api/v1/tasks/:id/checks` | Kept as `/api/v1/tasks/{id}/checks`. |
| L340 | `POST /api/v1/escalations` | Kept. A runner cannot open a `merge_review`. |
| L341 | `GET /api/v1/escalations/:id/wait` | Kept as `/api/v1/escalations/{id}/wait`. One long wait of 300 s becomes short windows that the client repeats. |
| L342 | `GET /api/v1/control/poll` | Kept, with the parameter `after` and two acknowledgement routes beside it. |
| L343 | `POST /api/v1/control/actions` | Replaced by `/api/v1/escalations/{id}/resolve`, `/api/v1/control/holds` and `/api/v1/control/holds/{id}/release`. |
| L344 | `GET /api/v1/stream` | Kept. It starts with a snapshot and carries whole entities (`stream.md`). |

### 7.1 Proposed amendments

They continue the list of `spec.md` section 11. Nothing here edits `signalbox-spec.md`.

| Id | Spec lines | Proposed amendment | From |
|---|---|---|---|
| A-26 | L334 to L344 | Replace the endpoint table with a pointer to section 3 of this document. Paths use `{id}`. Every route has an access class. The table gains the reads, the repository routes, the policy and budget routes, mark done, merge review, session, backup and purge. | V2-01, V2-03, D-09 |
| A-27 | L334, L460 | Every error under `/api` is JSON with one envelope: `error`, `message` and the members of the code. The codes and statuses are section 5. | V2-06 |
| A-28 | L337 to L340 | The first upsert returns the ingest credential of the task, and later ingest calls present it. A task in no registered repository is refused. A runner cannot open a `merge_review`. | V1-05, V2-11, D-06, D-13 |
| A-29 | L341 | `timeoutSec` is clamped to a window of the server, and the client repeats the call while the answer is `pending`. One waiter for each escalation. The answer is `EscalationWaitResponse`, which adds the states `pending`, `paused` and `expired` to `{ action, note, actor }`. | V1-01, V2-23 |
| A-30 | L342 | The poll takes `taskId` and `after` and has no side effect. Every poll delivers each command that is neither acknowledged nor expired. The acknowledgement is by command id, or by hold id when no command is live. | V1-12, V2-04 |
| A-31 | L343, L514 | `POST /api/v1/control/actions` is replaced by the resolve route and the two hold routes. The test of L514 names the resolve route. | V2-04 |
| A-32 | L344 | The stream starts with a full snapshot and then sends whole entities, not "deltas". A repository audit arrives in the `repo` event. | V2-02 |
| A-33 | L460 | Replace "an `approve` or `merge_review` action" with: a resolution that approves or overrides an escalation with a commit pin, and a request for a file's patch. The answer adds `comparison` and `message`. The server reads HEAD itself, and refuses with 503 when it cannot. | V2-06, V3-13, D-13 |

## 8. Settings that no route changes

One note for gate M0-18. V1 has no route for these seven, and no V1 task of the plan adds one:

| Setting | In V1 | Effect |
|---|---|---|
| The operator's GitHub logins | Read from the global settings; the plan has no command that writes them. | While none is known, personal-login merges are unknown and never false (M1-26). |
| The own required checks of a repository (`RepoPolicy.requiredChecks`) | Always empty | Without GitHub no check is required, and the merge gate rests on `requireCiForMerge` (`spec.md` section 13.2). |
| The daily budget of a repository (`RepoPolicy.dailyBudget`) | Null by default. No V1 request sets it (`spec.md` sections 7.2 and 8.3); enforcement is M3-10. | While every daily budget is null, `FleetMetrics.dailyCap` is `unknown` and the header reads "No cap" (section 5.5 of `stream.md`). A value is shown with the label "not enforced in V1" (M1-43). |
| The thresholds for `stale` and `offline` | 5 and 15 minutes, by repository or global (M2-01) | The policy engine reads them; an operator cannot change them (M2-18). |
| The window of the enforcement badge | The default of the hook spec (M2-39), one value for all repositories (`tasks/store-schema-v1/spec.md` section 5.7) | The badge of a card with a live hook session follows it; an operator cannot change it (M2-51). |
| The display name of a repository (`Repo.displayName`) | Set at the first registration, from the request or from the directory name of the main worktree (`lifecycle.md` RI-5). A second `repo add` does not change it (M1-17). | Every view shows the name, and the lists are ordered by it (section 3.3). It stays as it was first given. |
| Removing a repository | Not possible | A purge removes the data and keeps the registration, so new cards appear at the next pass (M2-62). |

Needs decision: whether V1 ships without a way to set them, or a task adds one. A new route is an additive change. A new
member of `RepoPolicyRequest` is a breaking change after the freeze at M1-05 (`spec.md` section 8.3).

## 9. Defaults set by this document

| Default | Where | Source | What changes otherwise |
|---|---|---|---|
| `HEAD` on the stream and the wait route opens and attaches nothing | 2.1 | This document. The router sends `HEAD` to the `GET` handler (V2-03). | A probe could take the one waiter slot of an escalation. |
| The order of the checks for a task that only the body names: `VALIDATION_FAILED` before `FORBIDDEN` | 2.2 | This document. M2-05 compares the task in the path or the body and does not say when. | With the match first, the server reads the task id out of a body it has not validated. |
| A credential that comes with an upsert of a new client key and a null `taskId` is compared with the card that `worktreePath` leads to: the credential of another card gets `FORBIDDEN`, also when the pair has no card yet | 2.2 | This document, after the default of section 2.6 that an ingest credential belongs to one task. `tasks/security-baseline/spec.md` section 8 and M2-05 compare a credential with the task that the path or the body names. Neither names a request whose body has no task id. | With such a credential ignored, the request counts as a first call: a principal that is bound to one task creates or joins the card of another worktree, and no answer says that the credential was the wrong one. |
| A limit of 1 KiB for a row without a body, which must still send the JSON content type | 2.3 | This document. M0-29 checks the content type of every `POST`. | An exception in the check for single rows. |
| 200 for every success with a body, 204 for every success without one | 2.4 | This document. `spec.md` section 16 leaves the status here. | Other statuses change the client and the tests, not a type. |
| Refusals by the checks before the action, and answers of 500 and above, are not stored under the idempotency key | 2.4 | This document. M2-10 leaves the answer of a failed HEAD read to the area spec and stores no key for an internal error. | A stored 503 answers every retry of that intent for 24 hours, although HEAD can be read again. |
| The backup route has no default write deadline while it copies | 2.5 | This document. The plan names the stream, the wait and the hook route only. | When a copy outlasts the deadline, its answer cannot be sent: the command reports a failure although the copy may be complete. |
| The two diff routes have no default write deadline while git runs and a patch is filtered | 2.5 | This document. The plan names the stream, the wait and the hook route only. A git call may use its whole deadline (`tasks/collectors/spec.md` section 5.1), and the filter is slow (`tasks/security-baseline/spec.md` section 9.2). | With the default deadline on these routes, M0-28 has to choose a value above the slowest diff answer, which no document bounds. Below it the connection ends before the answer, also before the `available: false` of section 3.4. |
| A credential of another task gets `FORBIDDEN`, also for an id that does not exist | 2.6 | This document. The card of M2-06 leaves it to the area spec. | `NOT_FOUND` hides the task as well, but tells a misconfigured runner less. |
| An escalation or a command of another task is `FORBIDDEN`, and an unknown one is `NOT_FOUND` | 2.6 | M2-09 and M2-16 test a refusal for the first and the 404 for the second; the code of the first is this document's. | `NOT_FOUND` for both hides that the id exists, and tells a misconfigured runner less. |
| The strict decoder for the session exchange, and the ingest decoder for the envelope of the hook | 2.7 | This document. M1-04 names three decoders by sender and not by row. | A strict envelope refuses the exchange of a newer hook, which then follows its fail mode. |
| The paths the plan leaves open, and `SIMULATE_MODE` for a session link | 3.1 | This document. In simulate mode there is no session to open. | A path. After the freeze a change is breaking. |
| The body limits | 3.2 | This document. The 32 MiB are from M0-06. | A number. |
| Page size 50, at most 200 | 3.3 | This document | A number. |
| An unknown parameter is ignored; an unknown `repoId` gives an empty list, and `NOT_FOUND` for the metrics | 3.3 | This document | A refusal finds a misspelled parameter, and breaks an old daemon with a newer client. |
| The order of the lists | 3.3 | This document. The example of `signalbox status` groups by repository. | The output of `signalbox status` changes order. |
| "Recently closed" is 24 hours and at most 200 | 3.3 | This document. The plan names no number. | A shorter time hides a lapsed gate sooner after a reload. |
| The diff is not available when git fails or takes too long | 3.4 | This document. The card of M1-28 names the first pass, a removed worktree, a simulated task and a git strategy without patches. | `INTERNAL_ERROR`: the drawer shows a failed request with Retry in place of a reason. |
| The diff is not available for a worktree without a commit | 3.4 | This document. `TaskDiff.headSha` can be null, and the plan does not name the case. | A patch request without `head`, and a mismatch answer whose `expected` can be null. |
| A registration that cannot ask git answers `INTERNAL_ERROR` | 3.4 | This document. `tasks/collectors/spec.md` section 4.1 refuses a path for what git says about it; no card names a git that is missing, too old or too slow. | `VALIDATION_FAILED` blames the path of the operator for a fault of git. A reason of `PRECONDITION_REFUSED`, or the code that M2-01 names for an upsert that cannot be decided (section 10), is a new value in the contract. |
| The cursor of the poll never passes a live command | 3.4 | This document. M2-16 asks for delivery until the acknowledgement; `spec.md` calls the cursor opaque. | With a cursor that moves past what was sent, a runner that crashes after a poll never sees the pause again. |
| The acknowledgement by hold id: the values of `observed`, `NOT_FOUND` for a hold that does not cover the task, and what happens to a live command, to a repeat and under several holds | 3.4 | This document. The plan asks for the form only (M2-16, M2-49). | M2-01 may change the rules; the route and its body stay. |
| A second hook exchange is answered `pending` | 3.4 | This document. M2-09 refuses a second wait call; the plan does not name the case for the hook. | With `WAITER_ATTACHED` the hook denies a call that the operator can still approve. |
| The order of the refusals of the resolve route, with an unreadable HEAD as a value that `prepare` hands on, and `VALIDATION_FAILED` for an unknown option | 3.4 | This document. The plan fixes the order of the two commit comparisons only (M2-11). | M2-01 may change it; no shape changes. |
| A second merge-review request while a review is open answers 200 with that review, also when HEAD cannot be read, and moves no pin | 3.4 | This document. The card of M2-13 says only that a repeat leaves one review. | With a refusal, a second tab reports a failure although the review is open. A repeat that moves the pin breaks the rule of section 5.2 that no call of a client moves it. |
| Without GitHub the pin of a merge review follows the local HEAD | 3.4, 5.2 | This document. M2-13 moves the pin for a new pull request head only. | The pin stays at the first commit, and after one more commit nobody can approve or override. |
| A merge review of a card whose worktree is gone cannot be approved or overridden: the answer is `HEAD_UNREADABLE` until the worktree is listed again | 3.4 | This document. M2-11 refuses an approval when HEAD cannot be read, and M2-12 wants the commit sent, the pin and a fresh HEAD equal. No card names a review whose worktree is gone. | With the first comparison alone for a review that is pinned to a pull request head, the operator can approve after the worktree was removed, and no local HEAD confirms the commit. |
| The order of the refusals of the two hold routes: a stale sequence before a hold that is not in force any more, which is `NOT_FOUND` | 3.4 | This document. M2-15 and M2-23 test the stale sequence. | A success that changes nothing would hide that another tab released the hold. |
| `backup` and `purge` work in simulate mode | 3.5 | This document. The plan names no refusal for them. | `SIMULATE_MODE` in two more rows. |
| 422 for every failed validation, and the code strings | 5 | M2-12 tests 422; the strings are this document's. | A string or a status is breaking after the freeze. |
| The statuses for which no finding and no card gives a number: 409 for `SIMULATE_MODE`, `REPO_NOT_REGISTERED`, `WAITER_ATTACHED`, `ACTION_NOT_SUPPORTED`, `IDEMPOTENCY_KEY_REUSED` and `SCOPE_FROZEN`; 403 for `LOCAL_SOCKET_ONLY`, `HOST_NOT_ALLOWED`, `FORBIDDEN_ORIGIN` and `FORBIDDEN` | 5 | This document. 409 where the state of the daemon refuses the request; 403 where the sender or the way the request arrived does. | A status is breaking after the freeze. |
| The timeline is not in the snapshot | 6 | This document. The card of M1-49 lists timeline entities for the snapshot and the stream; here they are on the stream only. | The snapshot grows by the events of every task. |

## 10. Hand-over

| Owner | Has to settle |
|---|---|
| `tasks/security-baseline/spec.md` (M0-14) | The checks of each access class, the place of the token in the URL, the cookie, the life of a link, the `Host` value of a socket request. |
| `tasks/control-plane/spec.md` (M2-01) | The server window of the wait. How the ingest credential is sent, and what admits a first upsert. The code that refuses an upsert when the worktree list failed (`lifecycle.md` CW-7): it allows another try and is not `REPO_NOT_REGISTERED`. The order of the refusals of the resolve route and of the two hold routes. How `Execute` audits a refusal that is not stored under its key (section 2.4). The rules of an acknowledgement by hold id (section 3.4). The holds that the release route may lift. What an acknowledgement of an expired command does. That the pin of a merge review without GitHub follows the local HEAD, and what follows when HEAD has moved away from a permission that is pinned to it (section 5.2). Who may open an escalation without a task and wait on it. Whether a merge review of a card whose worktree is gone still offers `approve` and `override`, which answer `HEAD_UNREADABLE` then (section 3.4). Whether a merge review without GitHub ends when its card is canceled because the worktree was removed (section 3.4). Whether `SCOPE_FROZEN` gets a sender. |
| `tasks/claude-hook/spec.md` (M2-39) | The names of `{event}` and the answer to an unknown one. What the hook does after `PAYLOAD_TOO_LARGE`. The pause between two exchanges, which must also hold when the daemon answers a repeated exchange with `pending` at once (section 3.4). |
| `tasks/store-schema-v1/spec.md` (M0-13) | That a released hold keeps its row, so that the release route can tell it from an id that never named a hold (section 3.4). |
| M1-03, M1-04 | The route table and the error catalogue in code, from sections 3 and 5; the decoder column from section 2.7. |
