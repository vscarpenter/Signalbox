# Security baseline: threat model, request floor, session, socket, redaction and decoding

- Status: Proposed. The owner approves or changes it at gate M0-18.
- Written by: task M0-14, on 2026-12-26.
- Changed by: task M0-50, on 2026-12-27: section 9, and what refers to it in sections 2, 14 and 16. The record of gate M0-18
  is about the text before this change. `tasks/M0-50/spec.md` has the reasons.
- Decision records: [ADR-0010](../../docs/adr/0010-loopback-threat-model-and-operator-session.md) (network exposure,
  threat model and operator session) and [ADR-0011](../../docs/adr/0011-redaction-guarantee-and-decoding-policy.md)
  (redaction guarantee and decoding policy).

## 1. How to read this document

This document says what Signalbox defends against, what it never claims, and which rules every request and every stored
text follow. Code that authenticates, redacts or decodes is built from it.

| Term | Meaning |
|---|---|
| product spec, review, plan | `signalbox-spec.md`; `tasks/v1-plan/spec-review.md` (ids such as `V1-21`); `tasks/v1-plan/` (tasks such as `M0-29`, decisions such as `D-09`) |
| contract | `tasks/wire-contract-v1/`: `tasks/wire-contract-v1/spec.md` for the types, `routes.md` for routes and error codes, `stream.md`, `lifecycle.md` |
| daemon, hook, runner | The `signalbox serve` process; the `signalbox hook` process that Claude Code starts; a program that drives an agent and calls the ingest routes |
| floor | The checks of section 4, which every request passes before routing |
| principal | Who the daemon takes the caller for (section 5.2) |
| credential | A secret that names a principal: the token of a one-time link, the operator session, an ingest credential |

**Default.** marks a choice that the plan, the review and the product spec leave open. Section 14 lists each one.
**Unverified** marks a statement that this task could not check. Section 15 names the task that settles it. "Run" means a
scratch program on go1.27.5, linux/amd64, on 2026-12-26 or 2026-12-27; `tasks/M0-14/todo.md` has the results.

Error codes and access classes are those of `routes.md`. This document invents none.

## 2. Scope, acceptance and verification

### 2.1 Scope

1. The threat model, the never-claim list and the limits of the Go runtime (section 3).
2. The request floor of every route, the stream included, and the development exception (section 4).
3. The checks of each access class (section 5), the operator session (section 6), the local socket (section 7) and the
   ingest credential (section 8).
4. The redaction guarantee and the pattern list (section 9), and the class of every string field (section 10).
5. The decoding policy (section 11) and the limits on text (section 12).

### 2.2 Out of scope

| Topic | Owner |
|---|---|
| Routes, error codes, body limits as numbers of a route | `routes.md` (M0-11) |
| The fields and their meaning | `tasks/wire-contract-v1/spec.md` (M0-10) |
| File modes of the data directory and the database, names of the other files in it | `tasks/store-schema-v1/spec.md` (M0-13) |
| The environment of subprocesses, git safety, repository content that runs code | `tasks/collectors/spec.md` (M0-15) |
| Which calls are gated, protected paths | M2-01, M2-39, M2-47 |
| LAN mode, bearer tokens, scopes | M3-05 |
| The wording an operator reads about the limits | M2-66 |

### 2.3 Tasks this spec covers

| Task | What it builds from here |
|---|---|
| M0-27 | Section 9: patterns, names, the JSON walker, examples |
| M0-28 | Sections 3.5, 4.2 and 11.3: a loopback listener only; `OPTIONS *`; the body limit |
| M0-29 | Section 4: the floor |
| M0-32 | Sections 9.2 and 10: which fields pass through the filter, and in which order |
| M0-50 | Sections 9.2 to 9.8: the last two rows of the list, quotes with backslashes, each line on its own, arrays |
| M1-04 | Section 11: the three decoders |
| M1-09 | Sections 9.2 and 10, for checks, escalations, sessions and timeline events |
| M1-10 | Sections 5.2 and 9.2: the names of actor and channel; audit text is redacted in `Append` |
| M1-11 | Section 9.2: every log line |
| M2-03 | Section 6: the operator session |
| M2-04 | Section 7: the local socket |
| M2-05 | Section 5: the checks per access class |
| M2-07 | Section 12: limits, refused characters, links |

### 2.4 Recovery plan

This document changes no code, schema or data. Three things that are built from it cannot be undone or can be lost:

| What | Effect | Recovery |
|---|---|---|
| Redacted text | One-way. The original is stored nowhere. A pattern that is too broad loses that text for good. | Correct the pattern (M0-27). Rows already written stay as they are. |
| A secret that no pattern found | It is in the database, perhaps in a log and in a backup. | Revoke the secret where it was issued. `purge` (M2-62) removes the rows of one repository, but never audit rows. |
| The session file (section 6.4) | Lost or damaged: every browser has to open a new link. No other data depends on it. | Ask for a new link (section 6.1). |

### 2.5 Acceptance criteria

The baseline is met when every row holds. A test marked "(new)" is not in the card of its task yet; section 17 hands it
over.

| # | Criterion | Proved by |
|---|---|---|
| 1 | Every route refuses a foreign `Host`, a foreign origin and a non-JSON write before routing, and every answer that the middleware or a handler writes has the headers of section 4.5. | M0-29: `should_refuse_options_star_when_host_is_not_allowed` (new), `should_refuse_get_and_stream_when_host_header_is_not_allowed`, `should_refuse_get_when_sec_fetch_site_is_cross_site_or_same_site`, `should_refuse_when_origin_differs_from_host_or_is_null`, `should_return_415_when_mutating_request_is_text_plain`, `should_refuse_foreign_origin_when_api_path_is_unknown`, `should_send_csp_nosniff_and_referrer_headers_when_any_route_responds`, `should_send_no_store_when_an_api_route_responds` (new) |
| 2 | `--dev` admits one more origin and nothing else. | M0-29: `should_trust_vite_origin_only_when_dev_flag_is_set` |
| 3 | The daemon listens on loopback only; `--lan` and `--bind` are refused. | M0-28: `should_refuse_to_listen_when_address_is_not_loopback`. M0-35: `should_exit_1_with_message_when_lan_or_bind_flag_is_given` |
| 4 | No secret of the corpus reaches a row, the stream, an answer or a log; ids, SHAs and ordinary words come back unchanged. | M0-27: `should_redact_each_pattern_family_when_secret_appears_inside_a_json_string`, `should_not_redact_when_text_only_resembles_a_prefix`, `should_be_idempotent_when_applied_twice` (it holds by the rule of section 9.3), `should_repeat_the_list_when_a_pass_replaced_something` (new), `should_replace_the_whole_value_when_the_passes_run_out` (new), `should_change_nothing_when_a_filtered_document_is_walked_again` (new), `should_redact_value_when_json_member_name_is_secret_like` (new), `should_keep_command_substitution_visible_when_it_is_assigned_to_a_secret_like_name` (new), `should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long` (new), `should_leave_no_half_secret_when_the_bound_cuts_a_value` (new). M0-50: `should_redact_value_when_quotes_are_escaped`, `should_change_only_the_value_when_a_document_is_encoded_again`, `should_redact_every_string_when_an_array_stands_under_a_secret_like_name`, `should_keep_harmless_text_when_quotes_are_escaped`, `should_settle_each_line_when_unrelated_lines_need_many_passes`, `should_replace_only_the_line_when_its_passes_run_out`, `should_redact_the_whole_value_when_a_shell_writes_an_apostrophe_in_it`, `should_keep_a_command_visible_when_it_stands_behind_a_value_that_ends_with_a_backslash` (all new). M0-32: `should_persist_redacted_text_when_task_title_contains_a_secret`. M1-09: `should_redact_token_when_a_removed_character_stood_inside_it` (new). M1-10: `should_store_redacted_text_when_note_reason_or_request_contains_a_secret`. M1-11: `should_redact_secret_when_it_appears_in_a_log_attribute`. M1-28: `should_redact_patch_text_when_it_holds_a_secret` (new), `should_withhold_patch_when_it_holds_a_private_key_block` (new), `should_withhold_patch_when_it_holds_only_the_end_of_a_key_block` (new), `should_withhold_patch_when_the_passes_run_out` (new) |
| 5 | A typed field is never changed by the filter. | M0-32: `should_keep_ids_and_typed_fields_unchanged_when_text_is_redacted`, `should_keep_branch_unchanged_when_its_name_resembles_a_token`. M1-09: `should_keep_commit_sha_and_ids_unchanged_when_text_fields_are_redacted`. M2-10: `should_store_the_answer_unchanged_when_a_branch_resembles_a_token` (new) |
| 6 | Each sender class has its decoder. | M1-04: `should_return_invalid_json_code_when_top_level_value_is_not_an_object` (new), `should_reject_operator_request_when_it_has_an_unknown_field`, `should_reject_operator_request_when_a_field_name_is_duplicated`, `should_accept_ingest_request_and_count_field_when_it_is_unknown`, `should_keep_tool_input_bytes_unchanged_when_claude_payload_is_decoded` |
| 7 | A link works once and for a limited time, only a hash of the session is stored, and a damaged file admits nobody. | M2-03: `should_refuse_one_time_token_when_it_is_used_twice`, `should_refuse_one_time_token_when_it_has_expired` (new), `should_store_only_a_hash_when_session_is_created`, `should_reject_every_cookie_when_session_file_is_missing_or_damaged`, `should_end_the_oldest_session_when_a_sixth_is_opened` (new) |
| 8 | Local clients use the socket only, and another account is turned away on it. | M2-04: `should_refuse_request_when_peer_user_differs_from_daemon_user`, `should_refuse_to_dial_when_socket_is_owned_by_another_user`, `should_fail_with_daemon_not_running_when_socket_is_absent_and_a_port_is_open`, `should_refuse_socket_host_name_when_request_arrives_over_tcp` (new) |
| 9 | A principal reaches only the rows of its class and, for ingest, its own task. Audit rows name it. | M2-06: `should_refuse_repeat_upsert_when_it_does_not_present_the_credential`. M2-05: `should_record_actor_and_channel_in_audit_when_repo_is_registered_from_browser_and_from_cli`, `should_return_forbidden_when_ingest_principal_calls_an_operator_route`, `should_return_unauthenticated_when_operator_route_is_called_without_any_principal_on_tcp`, `should_reject_ingest_call_when_credential_belongs_to_another_task` |
| 10 | A runner's text that breaks a rule of section 12 is refused whole and stored nowhere. Text that cannot be refused is handled as that section says: a Claude Code payload (sections 12.1 and 12.2) and a collected link (section 12.3). | M2-07: `should_reject_and_store_nothing_when_options_exceed_five_or_text_exceeds_its_cap`, `should_reject_escalation_when_text_contains_direction_override_characters`, `should_reject_escalation_when_a_link_is_not_https`, `should_reject_escalation_when_pull_request_link_is_outside_the_task_repository`, `should_reject_link_when_it_names_a_user` (new). M1-24: `should_store_check_without_link_when_its_link_breaks_the_rule` (new) |

### 2.6 Verification steps

For the implementation: the tests of section 2.5 pass under `make ci`. For this document, from the repository root; each
command prints nothing except the first:

```sh
ls tasks/security-baseline/spec.md docs/adr/0010-*.md docs/adr/0011-*.md
for c in public-meta operator ingest simulate-only; do grep -q "$c" tasks/security-baseline/spec.md || echo "missing $c"; done
for f in lan bind bare; do grep -q -e "--$f" tasks/security-baseline/spec.md || echo "missing --$f"; done
grep -n -E '(ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|sk-[A-Za-z0-9]{20,}|(AKIA|ASIA)[A-Z0-9]{12,}|BEGIN [A-Z ]*PRIVATE KEY' tasks/security-baseline/spec.md docs/adr/0010-*.md docs/adr/0011-*.md
```

Task M0-14 also ran a script that is not in the repository. Its checks, with the red and the green run, are in
`tasks/M0-14/todo.md`. Among them: every string field of the contract has exactly one class in section 10; every code and
status here is the one of `routes.md`; the patterns of section 9.4 are the ones the scratch corpus ran.

## 3. Threat model

### 3.1 The agent is assumed to cooperate

Signalbox supervises agents that run as the operator's own account on the operator's own machine (D-09, finding V1-05).
Such an agent can call the API, stop the daemon, or take the hooks out of a settings file. Signalbox guards against
mistakes, over-reach and misleading text. It does not hold back a program that tries to get past it.

What is protected: decisions (approve, reply, hold, policy), what the stream and the diffs show, secrets that appear in
agent text, and the operator's attention.

### 3.2 Who can reach the daemon

| Who | What stops them | From | What stays open |
|---|---|---|---|
| A page of another site in the operator's browser | Fetch metadata and `Origin` (section 4.3), JSON writes only (section 4.4), no CORS headers | M0-29 | Nothing known in a browser that sends fetch metadata. An old browser can still cause a `GET` without either header; it cannot read the answer. |
| A page that rebinds its DNS name to loopback | The `Host` list (section 4.2) | M0-29 | - |
| A page served by another local program, on another loopback port | `same-site` is refused, and its `Origin` has another port | M0-29 | The browser sends the session cookie to that program too (section 6.6). |
| Another account on the machine | The session on TCP (section 6); the directory and the peer check on the socket (section 7) | M2-03, M2-04 | Before M2-03 every route answers any local account. |
| The far end of a port forward or a tunnel | The session. The `Host` list also refuses a forward from another port number. | M2-03 | Whoever opens the one-time link first gets the session. |
| A program that took the port while the daemon was down | The CLI and the hook use the socket and never the port. `serve` fails when the port is taken. | M2-04, M0-35 | The browser cannot tell that program from the daemon (section 6.6). |
| The text an agent, a check or a branch supplies | Limits, refused characters, the link rule (section 12), redaction (section 9), plain-text rendering | M0-27, M2-07 | A text within the limits can still mislead. |
| A process of the same account, the agent included | Nothing | - | Everything. See section 3.3. |

### 3.3 The never-claim list

No page, label, message or document of Signalbox says or implies the second column. M2-66 copies the last column into
the list that its test scans for, and writes the limits page from the third.

| Id | Signalbox never claims | What is true | Phrases that are never used |
|---|---|---|---|
| NC-1 | that it is a security boundary against the supervised agent | A local process running as the same account can bypass the gate: it can answer its own escalation, edit the database, stop the daemon or change the hooks. | "cannot be bypassed", "sandboxes your agent", "secure boundary" |
| NC-2 | that it can be turned into a boundary by a setting of its own | The route to a real boundary is outside Signalbox and starts with managed settings of Claude Code: hooks of a managed policy cannot be switched off the way other hooks can (hooks reference, "Hook locations", cited in `docs/manual/claude-code-spikes.md`, Preparation, step 9). They protect the hooks and not the daemon, its files or its socket. For those the agent has to run as another account, or in a sandbox without access to them. | "locked down", "tamper-proof" |
| NC-3 | that every tool call passes the gate | Only a call for which Claude Code runs the hook does. The hook can be removed or edited in a settings file, or disabled by a setting. Finding V1-11 lists more ways, such as an untrusted workspace. | "every tool call is checked", "all actions are gated" |
| NC-4 | that a `--bare` session is supervised | A `--bare` session skips hooks (CLI reference, "CLI flags", cited in `docs/manual/claude-code-spikes.md`, "Rules for the whole run"). | - |
| NC-5 | that it notices each time when hooks were never installed, or are removed or disabled | It shows what it observed and when. Whether Claude Code reports a removed hook is **unverified** (spike S2, gate M0-42). A change of a protected path outside the gate is flagged after the fact, not prevented (M2-52). | "always detects" |
| NC-6 | that a stop holds while the daemon is down | In open mode, which is the default, nothing enforces a freeze, a pause, a budget stop or a Kill while the daemon is down. They apply again when it is back. | "always stops", "guaranteed stop" |
| NC-7 | that an approved call ran, or will run | An approval releases Signalbox's gate and nothing more. A rule of Claude Code can still ask for or refuse the call (M2-48). | "approved and executed" |
| NC-8 | that only a person can approve | An agent of the same account can run the `signalbox` command or reach the socket itself. The rows of M2-47 that gate such a call make it harder; for shell commands they are a heuristic. | "only you can approve", "human-verified" |
| NC-9 | that a hook never blocks by accident | A fatal error of the Go runtime ends a process with status 2, which Claude Code reads from a hook as a block (section 3.4). | "never blocks your agent" |
| NC-10 | that stored text holds no secret | Redaction is best-effort: an explicit pattern list (section 9). | "all secrets are removed", "no secrets are stored" |
| NC-11 | that the audit log proves what happened | It is append-only for the API, by triggers. A process of the same account can edit the file. | "tamper-evident", "immutable audit log" |
| NC-12 | that a report of a runner is a fact | A runner's checks, steps and costs are its own statements. They are labelled, and they satisfy no merge gate (D-14). | "verified by the agent" |
| NC-13 | that a hold or a Kill ends a process or acts at once | It takes effect at the next point where a hook or a runner asks. | "immediately stops", "kills the process" |

### 3.4 Limits of the Go runtime

The section "Limits of the exit-status rule" in `tasks/M0-01/todo.md` records these, each reproduced on the binary:

- A fatal error of the Go runtime ends any `signalbox` process with status 2 and a trace on standard error. `recover` does
  not catch it.
- Five triggers strike before `main` starts, so no code of Signalbox runs: `GOMEMLIMIT=garbage`; `GODEBUG=cgocheck=2`; a
  process limit that refuses a new thread (`ulimit -u 1`); standard output closed and no free file descriptor
  (`ulimit -n 0`); too little address space (`ulimit -v 100000`).
- `SIGQUIT` prints every goroutine and ends the process with status 2.
- `recover` covers only the goroutine that calls it.
- `GODEBUG=inittrace=1` adds lines on standard error, and the status stays 0.

Claude Code reads status 2 from a hook as a block. For a hook this turns a broken environment into a refused tool call,
also in open mode. M2-39, M2-40 and M2-44 decide how a stray 2 is made harmless, for example in the command line that the
installer registers. The trace can hold values of the process, so no such output is copied into a stored text.

### 3.5 One address, loopback only

- The daemon listens on `127.0.0.1` and on the socket, and nowhere else. The listener function accepts a literal loopback
  address only and never tries another port (M0-28).
- `--lan` and `--bind` are rejected in V1 with a message and exit 1, whatever their value (`tasks/foundation-ci/spec.md`
  sections 8.2 and 8.3). Access from another machine is M3-05 (D-04, finding V1-20).
- A remote host is reached through an SSH forward of the same port number. The session protects it like any other caller.

### 3.6 What holds in which milestone

| Milestone | In force | Not yet |
|---|---|---|
| M0 | The floor, loopback only, redaction at ingest, body limits | Any check of who calls. The access class of a route is recorded and not enforced (`routes.md` section 2.6). |
| M1 | The decoders, redacted audit rows and logs, the patch filter | As above. Every local account can read diffs and register a repository. No route of M1 approves, stops or changes a policy. |
| M2 | The session, the socket, the access classes, the ingest credential, the limits on agent text | Everything in section 3.3 |

## 4. The request floor

### 4.1 Order

One middleware wraps the whole server: every API route, the stream, unknown paths and the files of the page (M0-29). It is
steps 1 and 2 of `routes.md` section 2.2 and runs before routing, so a foreign origin is refused before a 404 is answered. A
few requests never reach it, because `net/http` answers them itself (section 4.2).

1. Set the response headers (section 4.5).
2. Check `Host` (section 4.2).
3. Check fetch metadata, then `Origin` (section 4.3).
4. Check the content type (section 4.4).

The first refusal is the answer. No handler runs, no body is read, and the message is a fixed sentence that repeats no
header value. A refusal is the error envelope of `routes.md` section 4 on every path, a path of the page included. So a
write to the page without the JSON media type gets 415 here, before the static handler can answer 405
(`tasks/foundation-ci/spec.md` section 7.3).

| Refusal | Code | Status |
|---|---|---|
| `Host` is not on the list | `HOST_NOT_ALLOWED` | 403 |
| `Sec-Fetch-Site` names another site | `FORBIDDEN_ORIGIN` | 403 |
| `Origin` is not the daemon's own | `FORBIDDEN_ORIGIN` | 403 |
| A write without the JSON media type | `UNSUPPORTED_MEDIA_TYPE` | 415 |

### 4.2 Host

- On the TCP listener `Host` must equal one of `127.0.0.1:<port>`, `localhost:<port>` and `[::1]:<port>`, where `<port>` is
  the port the listener bound. The comparison is of the whole string. It holds for every method and every path, the page
  included.
- Refused: another name (DNS rebinding), another port, no port, an empty header, and none at all in HTTP/1.0.
- `net/http` itself refuses an HTTP/1.1 request without `Host`, with two of them or with a malformed one: a plain 400 before
  any handler runs (run). The same goes for headers that are malformed (400) or too large (431). These answers have no code,
  no envelope and none of the headers of section 4.5.
- `net/http` also answers `OPTIONS *` itself, with 200 and for every `Host`, unless
  `http.Server.DisableGeneralOptionsHandler` is true (run). Both listeners set it (M0-28). Then a foreign `Host` is refused
  here as well, and with an allowed one the router of Go answers 400.
- The list does not depend on `--dev` or on any other flag.
- `[::1]` is on the list although the daemon does not listen there. It costs nothing: a request that arrives has passed the
  loopback listener. Whether `localhost` leads a browser to `127.0.0.1` or to `[::1]` on each platform is
  **unverified** (M2-04, M2-66). Printed links use `127.0.0.1`.
- A browser leaves port 80 out of `Host`, so the page cannot be used with `--port 80`.
- The socket has a list of its own (section 7.2).

### 4.3 Fetch metadata and Origin

These two rules hold for every request to a path under `/api`, whatever the method, `GET` and the stream included:

1. If `Sec-Fetch-Site` is present, it must be `same-origin` or `none`. `same-site` is refused, because other loopback ports
   are the same site.
2. If `Origin` is present, it must be the daemon's own origin. **Default.** The whole value is compared: it must equal
   `http://` followed by the value of `Host`. So `null`, another host, another port and another scheme are all refused.

Each rule stands alone: a request that passes the first can fail the second. A header that is sent twice is checked value
by value. A request with neither header passes, because the CLI, the hook and other programs send none.

The daemon sends no `Access-Control-` header on any answer. `OPTIONS` gets no special answer, so every CORS preflight
fails.

No `GET` of class `public-meta` or `operator` changes the store. It has to stay that way, since an old browser may send one
without either header. The wait route, class `ingest`, is the one `GET` that writes: it records that an answer was delivered
(`EscalationResolution.deliveredAt`) and that the gate deadline has passed (M2-09). It needs an ingest credential, which no
browser adds by itself (section 8).

### 4.4 Content type

A request with the method `POST`, `PUT`, `PATCH` or `DELETE` must carry the media type `application/json`, also without a
body (`routes.md` section 2.3). `mime.ParseMediaType` reads the header: parameters such as a charset are allowed, letter
case does not matter, and a missing header or a list of types is an error (run). A page can send `text/plain` without a
preflight; this rule is what stops it in a browser without fetch metadata.

### 4.5 Response headers

On every answer that the middleware or a handler writes, refusals and the files of the page included:

| Header | For |
|---|---|
| `Content-Security-Policy: default-src 'self'; frame-ancestors 'none'; base-uri 'none'` | No foreign script, no inline script, no framing |
| `X-Content-Type-Options: nosniff` | No answer is read as another type |
| `Referrer-Policy: no-referrer` | No address of the page leaves with a link |

**Default.** Every answer under `/api` also carries `Cache-Control: no-store`, as the stream does (`stream.md`
section 2.1). Snapshots, diffs and tool inputs do not belong in the cache of a browser.

### 4.6 Why `http.CrossOriginProtection` is not enough

The standard type answers a narrower question (finding V1-06; its documentation and a run agree):

| Request | `http.CrossOriginProtection` | The floor |
|---|---|---|
| `GET`, `HEAD` and `OPTIONS` from another site | Always allowed | Refused under `/api` |
| Neither header | Allowed | Allowed under `/api`, after the `Host` list |
| `Origin` host equal to `Host`, both foreign (DNS rebinding) | Allowed | Refused by the `Host` list |
| `Sec-Fetch-Site: same-origin` with a foreign `Origin` | Allowed | Refused |
| `Origin` with the scheme `https` and the same host | Allowed | Refused |
| A trusted origin that sends `Sec-Fetch-Site: cross-site` | Allowed | Refused; `--dev` relaxes rule 2 only |

M0-29 writes the rules of sections 4.2 to 4.4 itself. It may call the standard type in addition.

### 4.7 Development mode

- `serve --dev` trusts one origin more: `http://127.0.0.1:5173`. The value is fixed in `tasks/foundation-ci/spec.md`
  section 8.5 and changes there first. Rule 2 of section 4.3 then accepts that value besides the daemon's own. Rule 1 stays.
- It widens the check of `Origin` and never the `Host` list: the Vite server proxies `/api` to `http://127.0.0.1:4310` and
  sends that address as `Host`.
- `allowedHosts: true` is never set in the Vite configuration. Finding V1-06 asks to keep the default, which is the `Host`
  check of the development server itself.
- In this mode the page comes from Vite, so it does not have the headers of section 4.5. It is for development only.
- To sign in, a developer opens the printed link with the port 5173 in place of the daemon's. Cookies do not depend on the
  port, so the session then works through the proxy (M2-03 confirms it by hand).

## 5. Access classes

### 5.1 The checks of each class

Every row also has the floor of section 4, the body limit and the decoder of its row. The class is checked at step 7 of
`routes.md` section 2.2, by one function, where the routes are registered (M2-05).

| Class | Checks | Refused with | From |
|---|---|---|---|
| `public-meta` | No principal. The meta route tells the version, the mode and whether a session is needed, and nothing about a repository. The session exchange checks the token in its body (section 6.2). | Exchange: `UNAUTHENTICATED` | M0-33, M2-03 |
| `operator` | A live operator session (section 6), or a request of the CLI on the socket (section 7). In simulate mode: none. An ingest credential never opens such a row. | `UNAUTHENTICATED`, `FORBIDDEN` | M2-03, M2-05 |
| `ingest` | A valid ingest credential whose task is the task of the request (section 8), or the hook channel of the socket. | `UNAUTHENTICATED`, `FORBIDDEN` | M2-05, M2-06 |
| `simulate-only` | The row exists only in a daemon that runs with `--simulate`. There it needs no credential. | `NOT_FOUND` in live mode | M1-31 |

| Refusal | Code | Status |
|---|---|---|
| No principal: no credential, or one that is unknown, used or expired | `UNAUTHENTICATED` | 401 |
| A valid principal of the wrong class, or for another task | `FORBIDDEN` | 403 |
| A row of the socket, called over TCP | `LOCAL_SOCKET_ONLY` | 403 |
| The daemon fails while it looks up the principal, for example in the store | `INTERNAL_ERROR` | 500 |

The last row means: an error never admits a request.

Two rows can admit a call without a credential: `POST /api/v1/tasks/upsert` and `POST /api/v1/escalations` (section 8). Only
the body tells which, and step 7 runs before the body is decoded. **Default.** So on these two rows:

- A request without any credential passes step 7 with no principal yet. It is judged at step 9 of `routes.md` section 2.2,
  after decoding and validation, and is then admitted or refused with `UNAUTHENTICATED`. With an invalid body it gets
  `INVALID_JSON` or `VALIDATION_FAILED` first; that answer speaks about the body alone.
- A request with an unknown credential is refused at step 7, as on every other row.

**Default.** The operator session and the CLI do not open an `ingest` row; the answer is `FORBIDDEN`. A person who could
post a heartbeat or a check would put a statement into the agent's mouth.

### 5.2 Principals, actor and channel

| Principal | Taken from | `Actor` in the contract | Actor in an audit row | Channel |
|---|---|---|---|---|
| operator | The session cookie, on TCP | `operator` | `operator` | `tcp` |
| `cli` | The socket listener on which the request arrived | `cli` | `cli` | `local_socket` |
| ingest, a runner | The credential | None: it resolves nothing and holds nothing | `runner` | `tcp` or `local_socket`, by the listener |
| ingest, the hook | The hook channel of the socket | None, as above | `hook` | `local_socket` |
| simulate: a person in simulate mode | The mode of the daemon | `operator`, on the socket `cli` | `operator`, on the socket `cli` | `tcp` or `local_socket`, by the listener |
| The simulator itself | No request | `simulator` | `simulator` | `internal` |
| The daemon itself: a policy, the scheduler, a clean-up | No request | `policy` | `system:` and the name of the part, as in `system:budget-breaker` | `internal` |
| Nobody yet: M1, before the principals of M2-05 | No check exists | None: M1 has no such action | `anonymous` | `tcp` |

- The server sets the actor and the channel of every action and every audit row from the principal. No request type has a
  member for them, and no header names one. A TCP request that claims to come from the socket stays a TCP request.
- **Default.** The names of the last two columns. The channel is the listener and no more: the daemon knows that much, and
  not whether a browser or another program sent the request. The rows that M1-17 writes in M1 say `anonymous`, because any
  local account can send that request and an audit row is never corrected later. From M2-05 on no row says so.
- How a socket request is known as `cli` or as the hook, and which principal wins when two could apply, is settled by M2-01.
  Whatever it decides: everything on the socket comes from the operator's account, so the difference is a label in the
  audit log and not a defence (NC-8).

## 6. Operator session

It protects every operator row on every bind from M2-03 on, whatever the address or the port (D-09). Every secret of this
section and of section 8 is one value of `rand.Text` from `crypto/rand`. Its documentation promises at least 128 bits;
today it returns 26 letters and digits (run). **Default.** One generator for the three credentials. A guess is hopeless at
that size, so no rate limit is needed, and an unsalted SHA-256 is a sufficient hash.

### 6.1 The one-time link

- Outside simulate mode `serve` prints one more line after the listening line, on standard output:
  `open http://127.0.0.1:<port>/#token=<token>`.
- **Default.** The token stands in the fragment of the URL. A browser does not send a fragment, so the token is in no request
  line, no log and no `Referer`, and a program that previews links does not use it up. The page reads it, removes it from
  the address bar with `history.replaceState`, and sends it once. That browsers treat a fragment this way is **unverified**
  here (M2-03).
- **Default.** A link works for 15 minutes, on `internal/clock`. `SessionLink.expiresAt` is never null. Without an end, a link
  that nobody opened stays valid in the scrollback or the journal until the daemon stops.
- **Default.** One link is live at a time. A new link replaces the one before it.
- `POST /api/v1/session/links` makes another link: on the socket only, for a second browser or after the cookies were cleared.
  It ends no session. In simulate mode it answers `SIMULATE_MODE`.
- The daemon keeps the SHA-256 of the token and the end time in memory. The token is never written to a file or a log by the
  daemon. What a shell or a service manager does with standard output is outside its reach.

### 6.2 The exchange

`POST /api/v1/session` with the token in the body. It passes the floor like every other request.

1. The SHA-256 of the token is compared with the live one, in constant-time (`subtle.ConstantTimeCompare`).
2. The daemon makes the session secret and writes the session file (section 6.4).
3. It marks the token as used, and answers 204 with the cookie.

The three steps run under one lock, so of two exchanges with one token exactly one succeeds. A used, expired, unknown or
malformed token gets `UNAUTHENTICATED` and no cookie, and the answer does not say which. **Default.** If the file cannot be
written, the answer is `INTERNAL_ERROR`, there is no session, and the token stays valid.

### 6.3 The cookie

| Attribute | Value | Why |
|---|---|---|
| Name | `signalbox_session_` and the 8 characters of `id` in the session file | **Default.** Cookies are shared by all ports of a host (RFC 6265 section 8.5). Two daemons with one name would sign each other out. |
| Value | The session secret | - |
| `HttpOnly` | set | Page script cannot read it |
| `SameSite=Strict` | set | No other site can make the browser send it. Other loopback ports are the same site, so the floor is still needed. |
| `Path` | `/api/v1` | **Default.** The browser then sends it to fewer paths of other local programs (section 6.6). |
| `Max-Age` | 2592000 (30 days) | **Default.** A fixed end, counted from the exchange and never extended. The server checks the end in its file, not the cookie. |
| `Domain` | not set | The cookie belongs to `127.0.0.1` alone, so a page opened as `localhost` has no session. |
| `Secure` | not set | The page is plain `http`. Whether each browser accepts `Secure` on loopback is not relied on. |

**Default.** At most five sessions are live. A sixth exchange ends the oldest. The server compares the hash of every cookie
of that name with every live session, in constant-time.

### 6.4 The session file

- **Default.** Its name is `operator-session.json`, in the data directory, mode 0600. It is written through a temporary file
  and a rename by `internal/datadir` (M0-23, M2-03).
- It holds a format version, `id` (8 random characters, not a secret) and up to five sessions: the SHA-256 of the secret as
  64 hexadecimal characters, the time of the exchange and the end. It never holds a token or a secret.
- The daemon reads it at start and keeps the content in memory. A session survives a restart.
- A missing file means no session. So does a file that is damaged, unreadable or of an unknown version: the daemon logs a
  warning without the content, answers `UNAUTHENTICATED`, and the next exchange writes a new file. No state of the file
  opens a route.
- To end every session: stop the daemon, remove the file, start it. V1 has no sign-out.

### 6.5 Simulate mode

In simulate mode no link is printed, no file is written and no session is needed: `ServerMeta.sessionRequired` is false.
The data is synthetic, the database is separate, and the rows that `routes.md` section 3.5 names answer `SIMULATE_MODE`.
The floor applies unchanged.

### 6.6 What the session does not do

- It does not stop a process of the same account. Such a process can read the browser's cookie store, or use the socket.
- The browser sends the cookie to every program that listens on `127.0.0.1` at any port, for paths below `/api/v1`. A
  program that records its request headers would record the session secret.
- If another program holds the daemon's port, the browser sends the cookie there, and the page it shows can look like
  Signalbox.
- The session is checked when a request starts. An open stream goes on after its session has ended, until it is closed.

## 7. Local socket

### 7.1 The listener and the peer

- A Unix stream socket inside the data directory, which has mode 0700. `internal/datadir` returns the path; its name is
  with M0-13. The daemon creates it after it holds the instance lock, replaces a stale file only then, and removes it at
  shutdown.
- The directory is the control. The mode of the socket file is set to 0600 as well: under a permissive umask Go creates it
  with 0777 (run), and not every system checks it.
- On accept the daemon reads the peer's user and closes the connection before it reads a request if that is not its own
  effective user. No error code belongs to this refusal, because no request was read. **Default.** Root is refused like any
  other account. That is no defence against root; it keeps the rule to one comparison.

| Platform | Peer user | Evidence |
|---|---|---|
| Linux, amd64 and arm64 | `syscall.GetsockoptUcred` with `SO_PEERCRED` | Run on amd64; the function exists for arm64 |
| macOS, amd64 and arm64 | Directory mode only, unless M2-04 finds a way | `syscall` has no `GetsockoptUcred`, `Xucred` or `LOCAL_PEERCRED` there (checked by building for both). What the platform offers without a new module is **unverified** (M2-04, M2-65). |

- A socket path has a length limit. On Linux 107 bytes work and 108 fail (run). For macOS it is **unverified** (M2-04). A path
  that is too long stops `serve` with a message.

### 7.2 Requests on the socket

- They pass the same floor. **Default.** The `Host` list of the socket has one entry, `signalbox.invalid`, and the TCP list
  does not have it. The client does not know a port, and the reserved ending `.invalid` never resolves, so no page can have
  that name.
- The three names of section 4.2 are refused on the socket with `HOST_NOT_ALLOWED`.
- The channel is set by the listener (section 5.2). No session is needed.

### 7.3 The clients

- The CLI and the hook speak to the socket and have no TCP fallback. If the socket is missing or refuses, the daemon counts as
  not running, also when something answers on the port (finding V1-23).
- Before it dials, the client checks that the path is a socket and that its owner is the current user.
- The hook treats what the daemon answers as untrusted text. It prints the answer only if it is one JSON object of the shape
  that the hook spec gives for the event (M2-39). **Default.** The answer is at most 64 KiB, and one text in it at most 10,000
  characters; a larger one counts as a bad answer. In each text control characters other than line feed and tab are
  stripped, and a fixed label in front says that it comes from Signalbox. M2-39 words the label.
- The daemon strips them itself when it builds the answer, and then filters the text once more. An operator's note can hold
  such a character (section 12.2), and a token around it is seen by the filter only when the character is gone. So the hook
  finds nothing to strip in a correct answer; its own step is for a wrong one.
- That Claude Code itself cuts a text added to the context at 10,000 characters is **unverified** here (M0-42).

## 8. Ingest credential

- **Issue.** The daemon issues one on the first upsert of each pair of task and client key, whether or not the card existed
  before. The answer of that upsert carries it once, in `TaskUpsertResponse.ingestCredential`, and no other answer does.
- **Store.** A row holds the SHA-256, with the task and the client key. The credential is in no log, no audit row and no event.
- **Use.** Every later call for the task must present it, a repeat of the upsert with that client key included. It stands for
  its task only. Presenting none, or an unknown one, is `UNAUTHENTICATED`; one of another task is `FORBIDDEN`, whether or not
  the named task exists.
- **Lost.** It cannot be read again. The runner sends an upsert with a new client key and gets a new credential for the same
  card. This also covers an upsert whose answer never arrived. The new key starts a new session, whose counters start from 0
  (`HeartbeatRequest` in the contract). A runner that goes on with its old totals counts that spend twice.
- **End.** **Default.** It has no end date. It is valid as long as its row exists.
- **How it is sent** is settled by M2-01. It may not be in a URL, nor in a cookie, which a browser would send by itself.
- **The first call** has no credential, and neither has an escalation without a task. What admits them is settled by M2-01.
  This document sets the outer limit: such a call passes the floor, names a registered repository, sets only fields that
  `ingest` owns, and never resolves, releases or changes a policy. An upsert names the repository by its `worktreePath`
  or by the id of an existing card, an escalation without a task by its `repoId`. Which of these members a request needs
  is the contract's rule (`TaskUpsertRequest` and `EscalationOpenRequest` in `tasks/wire-contract-v1/spec.md` section
  8.1). An upsert with a client key that already has a credential is a repeat, not a first call. Section 5.1 says at
  which step this is decided, and `routes.md` section 2.2 which task a credential is compared with when an upsert names
  none.

## 9. Redaction

### 9.1 The guarantee

Redaction is **best-effort**. The first control is to store less: request bodies, tool outputs and transcripts are not
stored in V1. For the text that is stored, the guarantee is:

> A free-text value that holds a text matching a pattern of section 9.4 is stored, published, answered and logged with
> that part replaced by `[REDACTED]`.

- There is no entropy rule (D-09). It would see commit SHAs and ids as secrets (finding V1-21).
- The filter is one function in `internal/redact`, for every sink. Filtering a filtered text once more changes nothing and
  counts nothing, because the pattern list repeats until a pass replaces nothing (section 9.3). It has to be so, because a
  hook answer, a log attribute and an audit row can hold a text that was filtered before, and all sinks have to hold one and
  the same text.
- If the passes run out for a line, more than the matching part is replaced: the whole line, or a patch is withheld (section
  9.3).
- A cut behind the filter (section 9.7) can make a match that was none. Filtering such a text again hides more, never less
  (run).
- A typed value (section 10) is checked by its format and never filtered. **A secret in a branch name, a path, a URL or
  another typed field is outside the guarantee.**
- The original text is kept nowhere.

### 9.2 Where the filter runs

Once per value, after validation and before the write. The order at ingest:

1. Check the limits on the text as it was sent.
2. Remove the refused characters, in the free text of a Claude Code payload only (section 12.2).
3. Filter.
4. Cut, where a cut is allowed: the tool input of a Claude Code call only (section 9.7).
5. Write, then publish.

Step 2 stands before step 3 because a removed character can complete a secret. In the other order a GitHub token with U+202E
in the middle passes the filter and is then stored whole (run).

| Text | Filtered in | Task |
|---|---|---|
| Free text of an agent, a runner, the simulator or a collector | The ingest service, before the row is written | M0-32, M1-09 |
| Text an operator types: a note, a reply, a reason, a display name | The service call that takes it, before the write. The row, the stream, the waiter, the audit row and the stored answer hold that one value, and the agent gets it too. | M1-17, M2-11, M2-15 |
| Audit rows | `Append`. Ids, SHAs, enum values, the actor and the channel are left alone. | M1-10 |
| Log lines, panic values and error texts | `internal/logx`, message and every attribute. No request body at level info or above. | M1-11 |
| The text in a hook answer | The daemon, once more, after it has stripped control characters (section 7.3) | M2-48, M2-49 |
| The stored answer of an idempotency key | Not filtered again: it is composed of values that were filtered when they were written | M2-10 |
| Patch text of a diff | The handler, before the answer (section 9.6) | M1-28 |
| Recordings that become fixtures | The JSON walker, before they enter the repository | M2-42 |

The stream carries what `stream.md` section 2.1 names: rows that are stored and filtered, the cards and health values
composed from them, and the members that exist only at run time. No free text reaches it unfiltered. The read routes
answer from the same rows. The error envelope repeats three things of the request and no more (section 10.1). The hook
writes fixed text of its own on standard error and never the tool input.

**Default.** The stored answer of an idempotency key is not filtered. A filter over the whole body would also change typed
values: a branch that looks like a token would read differently in the answer and in the snapshot. The card of M2-10 asks for
a filter there; that a secret in a note is not in the stored answer holds without it, because the note was filtered first.

Because the limit is checked first, a stored text can be longer than its limit: a match can be one character, as a password
in a URL, and the marker has 10. No client may rely on a limit for a text it receives.

The filter is slow. One pass of the patterns as listed took about 2.0 s for 1 MiB of code-like text on one core of the
development machine (run), so no request may give it a text without a limit. Most limits are 2000 characters or less, and the
longest text that has one is a policy list in an audit row, about 160,000 bytes. Three texts have none: a tool input (section
9.7), a patch (section 9.6) and a log value. **Default.** A log value over 131072 bytes is cut as section 9.7 cuts a string
value.

A line without a match costs one pass, a line with a match at least two (section 9.3). Measured again after the lines got
passes of their own (M0-50), as processor time on the same machine while other work used some of it (run). The text is one
statement of code, repeated once without line ends and once as lines of 53 characters. The match and the words of every
pattern stand at its end. With all cores of the machine busy the same text took up to twice as long (run).

| Text | Passes | 131072 bytes, one line | 512 KiB, one line | 1 MiB, one line | 1 MiB, lines |
|---|---|---|---|---|---|
| No match | 1 | 0.2 s | 1.0 s | 2.0 s | 0.03 s |
| One match of the first 14 rows | 2 | 0.4 s | 1.7 s | 3.3 s | 0.03 s |
| One match of the last two rows | 2 | 0.5 s | 1.9 s | 3.8 s | 0.03 s |
| One of each | 3 | 0.6 s | 2.5 s | 5.2 s | 0.03 s |
| One text of family A (section 9.4) | 3 | 0.6 s | 2.3 s | 5.3 s | 0.03 s |
| Passes that run out | 5 | 0.9 s | 3.7 s | 7.4 s | 0.03 s |
| The slowest texts found: URLs with a password of one character, which the first pass makes twice as long, and behind them passes that run out or values that only the last two rows find | 4 or 5 | 2.2 s | 8.4 s | 16.8 s | see below |

In lines, only the last one has the words of a pattern, so the first saving below holds for all the others. Lines that all
need the patterns cost as much as one long line: 1 MiB took 2.1 s if each line has the words and no match, 4.7 s if each has
a match of the old and one of the new rows, and 3.3 s if the passes run out for each (run). The slowest text, cut into lines
of 256 to 65536 bytes that each need as many passes, took as long as in one line or less (run).

For the slowest text of 131072 bytes the first pass took 0.4 s, and each later one 0.4 s with the first 14 rows and 0.6 s
with all 16. So five passes over it take 2.7 s at most, whatever stands behind the URLs, and in one line or in many. The
time grows with the length and not with its square, also for a text of nothing but backslashes and quotes, or of names with
such quotes behind them: from 32768 to 131072 bytes, four times the length, it took 2 to 6 times as long (run). It does not
grow with the square of the number of lines either: 40,000 lines of two letters took 0.02 s, and 160,000 took 0.08 s (run).

The code saves time in two ways that change no result. A test compares text and counts with a filter that has neither.

1. It looks for the fixed words of a pattern before it runs the pattern: once in the text, and once more in each line.
2. After an unquoted value that stays, the search goes on at the last name in that value and not at its first character
   (`lastName` in `internal/redact/patterns.go`). Every value that begins behind another name in the same run of characters
   ends where the run ends. So it has the same text behind it, and no digit if the longer value has none, and it stays for the
   same reason. Without this the time grows with the square of the length: `token=` repeated to 32 KiB took 5 to 6 s (run).

That each line has passes of its own (section 9.3) saves time as well: a later pass reads only a line that the pass before
it changed. That is a rule of the list and no shortcut, because it decides what happens when the passes run out. The 206
source and Markdown files of this repository, 3.4 MB, took 1.0 s, and 11.2 s with passes for the whole text (run).

### 9.3 Word start and value

- **Word start** is `\b` of Go's `regexp`: the character before is not an ASCII letter, digit or underscore. A prefix that is
  glued to a word is therefore not found; that keeps `task-17` and `risk-high` whole.
- Lengths are minimums. No pattern relies on the full length of a token, because issuers change it.
- Only group 1 of a pattern is replaced, or for the last row but one what begins there. A value that is already the marker is
  skipped. Backslashes directly in front of a quote belong to the quote ("Quotes" below).
- A match whose value is not replaced does not end the search inside that value. The value stays when it is the marker,
  or when the condition in the column "Replaced" of section 9.4 does not hold. The search for the same pattern then goes
  on at the first character of the value, not behind the match. So a second name inside such a value is found, and the
  secret behind it (run). A search that goes on behind the match, as `FindAll` of Go's `regexp` does, would leave that
  secret in every pass.
- Except for a key block and a value in single quotes without a backslash, no pattern replaces a `$` or a backtick. A
  variable or a command substitution, as in `TOKEN=$(...)`, stays readable for the person who approves the command, unless
  the passes run out for its line. Between two `\'` a shell runs a command, so there it stays too. It also stays behind a
  `\'` that stands between single quotes without a backslash, because a shell ends the string at that quote ("Quotes"
  below). Section 9.8 names commands that are hidden although a shell runs them.
- The row `private_key` runs first, once, and over the whole text. Then the text is cut at its line feeds, and the other 15
  rows filter each line on its own, in the order of the table ("Lines" below). One run of these rows over one line is a
  **pass**. Filtering a text means the first row and then all passes of all lines. A line feed belongs to no line. A
  carriage return in front of one belongs to the line.
- **Default.** The last two rows run only in a pass in which the 13 rows before them replaced nothing in the line. A match
  can take the name or the opening quote of the assignment behind it (section 9.8). Run last, the two rows cannot take one
  that the others find. So they only add to what the others hide.

**Quotes. Default.** `{QUOTE}` of section 9.4 is a quote with any number of backslashes in front, as text has it that was put
into another string: a JSON body in a shell command, an `export` inside `ssh` or `bash -c`, JSON that was encoded twice. It is
also a single quote as a shell writes it inside single quotes: a quote, a backslash and two quotes. For the last row but one
the value begins behind such a quote and ends like this:

- Putting a text into a string doubles each backslash in it, and a quote gets one more backslash if the string needs that.
  With `n` backslashes in front of the opening quote, let `a` be the smallest power of two above `n`: for 0, 1, 3 and 7 that
  is 1, 2, 4 and 8. If every string around the value escapes this kind of quote, a quote **inside** the value has `n + a`
  backslashes in front, and the closing one has `n`. Each backslash that the value holds itself, directly in front of the
  quote, adds `2a` to either number.
- A string that doubles the backslashes and leaves this kind of quote as it is, such as a JSON string around single quotes,
  gives other numbers: `n` stays 0, and a quote inside the value has 2. It is taken for the closing one (section 9.8).
- In a shell, a value between single quotes cannot hold one. For an apostrophe the shell form ends the string, adds an
  escaped quote and opens the string again: a quote, a backslash and two quotes. If the opening quote is a single one
  without a backslash, and not itself the end of that form, these four characters are a quote inside the value, also
  directly behind a backslash. A string of another language that ends with two `\'` and its closing quote looks the same.
  Then these quotes stay, or the text up to the next quote that ends the value goes with it. No letter of the value stays,
  unless it holds a `\'` further in front and a `$` or a backtick stands behind it on the line (run).
- A quote inside the value does not end it. The next other quote of the same kind does, also with a number of backslashes that
  fits neither case: then an outer string ends there.
- The search for that quote ends at a line end and at a `$` or a backtick. Between single quotes without a backslash it goes
  on over these two: a shell reads them as text there, unless the single quotes stand inside double quotes or a
  here-document (section 9.8). A quote with a backslash in front ends the string for a shell, so behind it a command can run,
  and the search ends at both again, also behind an apostrophe in the form above.
- If the search has found only quotes inside the value until then, the last of them ends the value. If it has found none,
  there is no value. If a `$` or a backtick ended the search, an apostrophe in the form above does not count: with the marker
  in front of it, the next pass would not see the backslash further in front and would hide the command (run).
- A value under 6 characters stays, counted as written. So does one of nothing but white space, commas, colons, semicolons,
  round, square and curly brackets, and the escapes `\n`, `\r` and `\t`. That is the text between two strings, the first of
  which ends with a name and a colon, such as the label of an input field.
- The backslashes in front of the quote that ends a value stay, except those that the value holds itself. If the value took
  them, the quote would change its meaning, and a JSON body in a shell string would no longer be JSON. For the same reason the
  row for shell assignments and flags leaves all backslashes in front of a quote behind its value, and the first two rows for
  values in quotes leave one if their number is odd. If nothing but backslashes stands in front of the quote, there is no
  value for these three rows.

**Lines. Default.** Each line has its own passes, and the last two rows wait for their own line only. With passes for the
whole text, lines that have nothing to do with each other would use up one another's passes. Three lines that need two, two
and one hid a whole file (review of M0-50). If both may use as many passes as they need, filtering line by line and
filtering the whole text give the same text and the same counts. 1,040,000 built texts of one to 30 lines showed no
difference (run). There are four reasons:

1. No row except `private_key` matches a line feed, and no search for the end of a value goes over one:

   | Rows | What ends a match at the line end |
   |---|---|
   | `url_password` | The user name and the password leave out white space. The scheme holds letters, digits and `+ . -`. |
   | `github_token`, `sk_key`, `aws_access_key_id`, `jwt` | They hold letters, digits and some of `_ - .` |
   | `bearer`, `basic` | The credential holds letters, digits and signs. Between the word and the credential stand spaces and tabs only. |
   | `assignment`, a shell variable or a flag | The value leaves out white space |
   | `assignment`, double or single quotes | The value leaves out carriage returns and line feeds. Around the operator stand spaces and tabs only, here and in the rows below. |
   | `assignment`, both rows for values without quotes | The value holds letters, digits and `_ + / = . ~ -` |
   | `assignment`, the last row but one | The search for the closing quote ends at a carriage return and at a line feed |

2. What a row looks at beside its match is the same at a line feed and at the end of a text. `\b` takes neither for a part
   of a word. An unquoted value ends in front of either. The backslashes in front of a quote stand on the line of the quote.
3. Nothing that these rows replace makes a key block appear or disappear. The first row runs before them, and it replaces
   every begin line with what follows, up to the end line or the end of the text. A begin line holds capital letters,
   digits, spaces and dashes only, and the marker has a bracket at either end. So no begin line can have a part of a marker
   in it, and one that stood in a later text would have stood in the text that the first row read.
4. Within a line the order is fixed: the 13 rows until they find nothing, then the last row but one, then the last. A row
   that finds nothing changes nothing. So waiting for another line only moves a replacement into a later pass.

**Default.** The list repeats. After a pass that replaced something the 15 rows run again on the resulting line, at most 5
times in all for each line. The reason: a later pattern can take away a character that kept an earlier one from matching.
With one pass, the earlier pattern finds its match only when somebody filters the text the next time.

- A pass that replaces nothing ends the work on the line, and the line is done.
- If the fifth pass still replaced something, the passes have **run out** for this line. A further pass could hide more, so
  no part of the line is kept:

| What is filtered | When the passes run out for a line |
|---|---|
| A plain value: a free-text field, a text of an audit row, a log message or attribute, a text in a hook answer | The line is `[REDACTED]` and nothing else. The other lines of the value stay. |
| A string value inside JSON (sections 9.5 and 9.7) | The same, for a line of the decoded value. The member name and the rest of the document stay. |
| The patch of a diff (section 9.6) | No patch: `available: false` with a fixed reason |

- So filtering is idempotent in every case. Either the last pass over a line replaced nothing, or the line is the marker,
  and no pattern matches the marker alone. A text of markers and ordinary words comes back unchanged too (run).
- The contract needs no new value for this. The marker is a text like any other, and the reason of a patch is a fixed text of
  the daemon.
- The report adds up the counts of the first row and of all passes. It also says when the passes ran out for at least one
  line, because the handler of a patch has to know (M1-28).
- The passes always settle. Each one that replaces something leaves fewer characters outside of markers, or as many and fewer
  markers. The highest number only bounds the time.

Why 5 (run): most secrets need one pass that replaces something, and one that finds nothing. The families A and B of section 9.4
need two and one. With the first 14 rows, of 16.1 million texts with two forms in one another, and of 6 million with three
to six, none needed more, and a search that changed texts step by step came to three and one at most.

With all 16 rows (M0-50), 3.1 million lines with two forms in one another needed three and one at most. Of 1 million lines
with three to six forms, 421 needed four and one, and 2 needed five and one. The passes run out for these 2, and the line
becomes the marker. That is safe, and one in 500,000 even among lines built for it, while a sixth pass would add 0.6 s to
the slowest text of 131072 bytes. So the number stays. No number is enough for every text: family C of section 9.4 needs one
pass more for every 15 bytes, and 2000 bytes of it ask for 133 passes that replace something.

### 9.4 The pattern list

In a table cell `\|` stands for `|`. `{NAME}`, `{UPPER}` and `{QUOTE}` stand for the patterns below the table.

| Kind | Pattern | Replaced |
|---|---|---|
| `private_key` | `(?s)(-----BEGIN (?:[A-Z0-9]+ )*PRIVATE KEY(?: BLOCK)?-----.*?(?:-----END (?:[A-Z0-9]+ )*PRIVATE KEY(?: BLOCK)?-----\|\z))` | The whole block, or everything up to the end of the text if the end line is missing |
| `url_password` | ``\b[A-Za-z][A-Za-z0-9+.-]*://[^\s/?#:@"'`<>()$]*:([^\s/?#@"'`<>()$]+)@`` | The password; the user name stays |
| `github_token` | `\b(gh[pour]_[A-Za-z0-9_]{20,})` | The token: `ghp_`, `gho_`, `ghu_`, `ghr_` |
| `github_token` | `\b(ghs_[A-Za-z0-9_-]{20,}(?:\.[A-Za-z0-9_-]+)*)` | The token: `ghs_`, also in the longer form with dots |
| `github_token` | `\b(github_pat_[A-Za-z0-9_]{20,})` | The token: `github_pat_` |
| `sk_key` | `\b(sk-[A-Za-z0-9_-]{20,})` | The key |
| `aws_access_key_id` | `\b((?:AKIA\|ASIA)[A-Z0-9]{16,})\b` | The id |
| `jwt` | `\b(eyJ[A-Za-z0-9_-]{8,}(?:\.[A-Za-z0-9_-]*){2}(?:\.[A-Za-z0-9_-]+){0,2})` | The whole token, three to five parts |
| `bearer` | `(?i)\bbearer[ \t]+([A-Za-z0-9._~+/-]{20,}=*)` | The credential; the word stays |
| `basic` | `(?i)\bbasic[ \t]+([A-Za-z0-9+/]{8,}={0,2})` | The credential, only if it decodes as base64 to UTF-8 text that holds a colon. The `=` characters at its end are cut off before it is decoded, so a wrong number of them does not save the value. |
| `assignment` | ``(?:\b{UPPER}\|--{NAME})=([^\s"'`;&\|()<>$]{6,})`` | The value of a shell assignment or a flag, without the backslashes in front of a quote behind it |
| `assignment` | ``\b{NAME}["']?[ \t]*(?::=\|=>\|=\|:)[ \t]*"([^"`$\r\n]{6,})"`` | The value in double quotes. If the number of backslashes in front of the closing quote is odd, the last one stays. Backslashes alone are no value. |
| `assignment` | `\b{NAME}["']?[ \t]*(?::=\|=>\|=\|:)[ \t]*'([^'\r\n]{6,})'` | The value in single quotes, with the same rule for backslashes |
| `assignment` | `\b{NAME}["']?[ \t]*(?::=\|=>\|=\|:)[ \t]*([A-Za-z0-9_+/=.~-]{8,})` | The value, only if it holds a digit and is followed by the end of the text, a space, a tab, a carriage return, a line feed or one of `, ; " ' } ] ) &` |
| `assignment` | `\b{NAME}{QUOTE}?[ \t]*(?::=\|=>\|=\|:)[ \t]*{QUOTE}()` | What begins at group 1, up to the quote that section 9.3, "Quotes", says. Runs last. |
| `assignment` | `\b{NAME}{QUOTE}?[ \t]*(?::=\|=>\|=\|:)[ \t]*([A-Za-z0-9_+/=.~-]{8,})` | The value, under the condition of the row for unquoted values. It may also be followed by a backslash or by the marker. Runs last. |

**Default.** JSON web tokens (`jwt`), credentials in URLs (`url_password`) and `Authorization: Basic` (`basic`), the three
forms that finding V1-21 names, are in the list and not left as gaps. Each has a shape that ordinary text does not have.

**Default.** The minimum lengths, and `ASIA`, the prefix of temporary AWS key ids, beside `AKIA`.

**Default.** The last two rows (M0-50). An unquoted value ends at a backslash, with one exception: after a name in capitals
or a flag, if an equals sign stands directly behind the name and the value directly behind the equals sign, it runs on over
a backslash, because a password can hold one. The marker directly behind an unquoted value says that a listed token stood
there, glued to it, so what stands in front is a part of the same value.

**Default.** The secret-like names. An export prefix does not matter: `export NAME=value` is found by its name.

| Placeholder | Stands for |
|---|---|
| `{NAME}` | `(?i:[a-z0-9_.-]*(?:password\|passwd\|passphrase\|secret\|token\|credentials?\|(?:api\|access\|secret\|private\|signing\|encryption)[_.-]?key\|secret_key_base))` |
| `{UPPER}` | `[A-Z0-9_]*(?:PASSWORD\|PASSWD\|PASSPHRASE\|SECRET\|TOKEN\|CREDENTIALS?\|(?:API\|ACCESS\|SECRET\|PRIVATE\|SIGNING\|ENCRYPTION)_?KEY\|SECRET_KEY_BASE)` |
| `{QUOTE}` | `(?:'\\+''\|\\*["'])` |

A name counts when it ends with a listed word, so `max_tokens`, `tokenCount` and `PWD` do not count.

The corpus mirrors these examples. A positive example is a rule for building it, because no token-shaped text may stand in
the repository (finding V1-22); tests put it together at run time from short parts.

| Kind | Positive example | Negative example |
|---|---|---|
| `private_key` | The begin line with an empty label, `RSA`, `EC`, `OPENSSH` or `ENCRYPTED`, 64 base64 characters, the end line; also with `\n` written as two characters, and without the end line | The words "private key" in prose |
| `url_password` | `postgres://`, a user name, a colon, 6 characters, `@` and a host | `ssh://git@github.com:22/a/b`, `https://example.com:443/@user` |
| `github_token` | Each of the six prefixes and 20 characters; the same with 36; `ghs_` with a number, `_` and a JSON web token | A prefix with 5 characters |
| `sk_key` | `sk-` and 20 characters; `sk-proj-` and 48 | `task-17`, `risk-high`, `disk-usage`, `feature/task-123` |
| `aws_access_key_id` | `AKIA` and 16 upper-case letters and digits; the same with `ASIA` | `AKIA` with 4 characters |
| `jwt` | The base64url form of a JSON header, a dot, that of a JSON payload, a dot and 43 characters | One base64url text without dots |
| `bearer` | `Authorization: Bearer` and 26 characters; in lower case with 40 | The word Bearer in prose, "Bearer authentication is used" |
| `basic` | `Authorization: Basic` and the base64 form of a user name, a colon and a password, with and without padding, and with one padding character where two are due | "Basic authentication", "basic functionality" |
| `assignment` | `DB_PASSWORD=` and a word; `--password=` and a word; `"password": "` and two words; `clientSecret = '` and a word with `$`; `api_key: ` and 14 letters and digits | `password: string`, `token: getToken()`, `max_tokens=4096`, `TOKEN=$OTHER`, `DEBUG_TOKEN=true` |

No kind matches these either: a 40-hex SHA, a UUID, a prefixed id of the contract, a base64 image, the marker itself.

Three families of texts need more than one pass that replaces something. The corpus has them too, as rules for building them:

| Family | How to build it | What the passes do |
|---|---|---|
| A: an assignment inside the user name or the password of a URL | Scheme `https`, then `://user:`, then the flag `--password=`, three letters, a slash, four letters, a semicolon, then `@host.example`. Three more forms: behind `://user:` the name `token=`, three letters, a slash, four letters, a digit and a comma; behind `://user:` the name `DB_PASSWORD=`, three letters, a question mark, four letters, an ampersand and a letter; behind `://` the flag `--token=`, three letters, a slash, five letters, a semicolon, a letter, a colon and two letters. Each ends with `@host.example`. | The first replaces the value of the assignment, and with it the slash or the question mark that `url_password` refuses. The second replaces the password of the URL. |
| B: a value in single quotes inside a value in double quotes | `password`, a colon, a space, a double quote, `token=`, a single quote, two letters, a dollar sign, four letters, a single quote, a space, `ok`, a double quote. The same with `api_key = ` outside, `password=` inside and a backtick for the dollar sign. | The first replaces the inner value, and with it the dollar sign or the backtick that double quotes refuse. The second replaces the outer value. |
| C: short URLs inside one another | Innermost: `--password=`, three letters, a slash, four letters, a semicolon. One level: `a://:;` in front and `@h` behind. For each further level, `TOKEN=` in front and a semicolon behind, and then `a://:;` in front and `@h` behind. | One more for each level. Up to three levels settle; from four levels on the passes run out. |

Texts for quotes with backslashes. The first five have one, three and seven backslashes in front of each quote, or of the
letter; each is replaced once, and everything around the value stays:

| Text | How to build it |
|---|---|
| A JSON body in a shell string | `curl -d`, a space, a double quote, a brace, then `password` and two words, each between two double quotes with backslashes in front, with a colon and a space between them, a brace, a double quote |
| An assignment in a shell string | `bash -c`, a space, a double quote, `export DB_PASSWORD=` and a word between two such quotes, a double quote; the same with `db_password=` and with the flag `--token=` |
| Single quotes | The first text with single quotes in place of the double ones that have backslashes |
| A backslash behind an unquoted value | `printf`, a space, a double quote, `db_password=`, 14 letters and digits, backslashes and an `n`, a double quote |
| A number behind a name in such quotes | A brace, `token` between two such quotes, a colon, a space, ten digits, a brace |
| A single quote inside single quotes, as a shell writes it | `bash -c`, a space, a single quote, `TOKEN=`, a quote, a backslash, two quotes, a word, a quote, a backslash and three quotes |
| A value that holds a quote | `"password": "` and three letters, a backslash, a double quote and seven letters, a double quote. The same with one and three backslashes in front of each outer quote and three and seven in front of the inner one. |
| A listed token inside an unquoted value | `password: `, nine letters, a digit, a slash and an `sk-` key of 20 characters. The part in front of the key is replaced as well, so two markers stand there. |
| An apostrophe as a shell writes it in single quotes | `X_TOKEN=`, a quote, a word with an apostrophe, a quote. The apostrophe is written as a quote, a backslash and two quotes. It stands at the start, in the middle or at the end, twice, behind two letters only, or behind a backslash of the value. Each is replaced whole. If six characters or more stand in front of the first apostrophe, an earlier row takes them first, and the value is counted twice. |
| A value in single quotes that ends with a backslash | `X_TOKEN=`, a quote, a Windows path that ends with a backslash, a quote, a semicolon, `X=$(`, a command, a bracket, a semicolon, `echo` and a word in single quotes. The path is replaced, and everything from the backslash on stays. The same with a backtick for `$(`, and with an apostrophe in the shell form in front of it. |

These stay: `\"note\": \"` and two words; `\"password\": \"$OTHER_NAME\"`; `\"label\": \"Enter password:\",\n      \"next\"` with
the `\n` written as two characters; a Windows path and a regular expression in front of an equals sign.

Six more texts of the corpus fix points that the table alone leaves open:

| Text | How to build it | What the filter does |
|---|---|---|
| Search position, `assignment` | `password=`, then `api_token`, a colon, seven letters and a digit, a space and a letter | The first candidate is `api_token`, nine characters without a digit. It is not replaced. The eight characters behind the colon are replaced. |
| Search position, `basic` | `Basic`, a space, nine base64 characters, a plus sign, `basic`, a space, the base64 form of a user name, a colon and a password, a space and a letter. The nine characters are such that the 15 characters between the first two spaces do not decode to a text with a colon. | The first candidate is these 15 characters. It is not replaced. The credential behind the second `basic` is replaced. |
| Padding | `Authorization: Basic`, a space and a credential whose padded form ends with two `=`, written with one `=` | The credential is replaced, with its `=`. |
| The marker under a secret-like member name | A JSON document with the member `api_key` whose value is the marker | A walk (section 9.5) changes nothing and counts nothing. |
| Lines that have nothing to do with each other | `api_key: `, a double quote, the flag `--password=` and a variable in single quotes, a double quote. `token: `, a double quote, `password=` and, in single quotes, a dollar sign and words with a `\'` between them, a double quote. `printf`, a double quote, `token: `, seven letters and digits, a `\n` written as two characters, a double quote. Other lines stand between them. | Each of the three is replaced as it is alone. As one text they would need six passes. |
| A line whose passes run out | Family C with four levels on a line of its own, between ordinary lines, an empty line and a line with a secret | This line becomes the marker. The other lines stay, and the secret in them is replaced and counted. The report says that the passes ran out. |

The first 14 rows ran with the rule of section 9.3 in a scratch program: 43 positive and 48 negative texts, each filtered
twice; 54,763 words of a word list after "Basic", of which none was replaced; and 90 seconds of fuzzing for a secret that
stays and for a second filtering that changes something. The families A, B and C, 400,000 built texts and 60 seconds of
fuzzing were filtered twice as well. The second filtering changed nothing and counted nothing. With one pass only, it changed
all six forms of A and B. The four texts that fix the open points ran too, each filtered or walked twice, with the results of
their table (run). M0-27 repeats this with its own corpus. All of these tokens were assembled; that the patterns match the
tokens that issuers give out today is **unverified** (M0-27).

All 16 rows ran against the first 14 alone (M0-50): in 1.2 million built texts no character that the 14 rows replace was kept,
except backslashes in front of a quote, and a second filtering changed and counted nothing (run).

### 9.5 JSON

`internal/redact` has a walker for one JSON document. It decodes the escapes of each string value, filters it, and writes it
back. Member names, numbers, order and nesting stay (M0-27).

- The caller names the members that are typed; they are left alone. A name does not tell the type it stands in, so the walker
  is only for a document in which each name has one class. It is not for an entity or an answer of the contract: `agentId`,
  `label` and `reason` are typed in one type and free text in another (section 10). V1 uses it for a tool input, which has no
  typed member, and for recordings, whose typed members M2-42 names.
- **Default.** A string value of at least 6 characters whose member name matches `{NAME}` as a whole is replaced entirely, as
  kind `assignment`. A tool input such as `{"api_key": "..."}` has no text that the patterns see. A value that is
  already the marker is skipped and not counted. The value stays if it is a reference: `$NAME` or `${...}` and nothing
  else, or a text with `$(` or a backtick. Another `$` does not save it, since a password can hold one. `internal/logx`
  treats the key of an attribute the same way.
- **Default.** A string in an array counts as standing under the name of the member that holds the array, also in an array of
  arrays: Go writes HTTP headers as JSON in this form. An object in the array has members with names of their own (M0-50).
- That rule looks at the value and, if the value stays, once more at its filtered text. The filter can replace the very part
  that saved the value, as in `token=` and a text with a backtick in single quotes. With one look, a second walk would replace
  a value that the first one kept (run).
- **Default.** The refused characters of section 12.2 are written as `\u` escapes in the JSON text that the walker returns. The
  daemon cannot refuse the input of a Claude Code call for them, and a command with a direction override would read
  differently from what it runs. A client that parses the text for display has to show them as escapes too.
- A scratch walker with the rules of this section and of section 9.7 ran in this task. M0-27 builds the real one.

### 9.6 Diffs

A patch comes from git and does not pass ingest. The plan says that the API carries redacted values only (`plan.md`,
section 5), and finding V3-30 asks for the decision:

- **Default.** The handler cuts the text of `FilePatch.patch` at its limit, at a line end, and then filters it, before the
  answer (M1-28). Paths, SHAs and counts are typed and stay.
- No pattern except `private_key` matches a line feed (section 9.3), and that one needs no end line. So a cut at a line end
  breaks no match, and the lines and the counts of a hunk stay right.
- The cut comes first so that `maxPatchBytes` bounds the work. Bytes that are not UTF-8 are replaced before the cut (the
  collectors spec, heading "Diff files and patches"), so the filter reads at most that many bytes. M0-15 sets that
  number: a cap of 1 MiB would add under 0.1 s to the answer for lines of code, also if a few of them have a match. In
  one line it would add about 2 s if nothing matches, about 4 s with a match, and 17 s for the slowest text found (section
  9.2).
- If the filter reports the kind `private_key`, if the filtered text still holds an end line of such a block, or if the
  passes ran out for a line (section 9.3), the answer is `available: false` with a fixed reason that says which, and no
  patch. A block spans lines, and a patch with missing lines would show the reviewer something that is not in the file. The
  end line alone means that the hunk starts inside a block. A line whose passes ran out has lost its first character too,
  which says whether the line was added or removed.
- The file in the worktree is unchanged. A reviewer who needs the value opens it there. The marker in a patch can also be the
  literal text of the file.

### 9.7 The tool input of a pinned call

The daemon stores the redacted copy and the hash, and nothing else of the input (M2-48;
`tasks/wire-contract-v1/spec.md` section 4.2):

1. It takes SHA-256 over the raw input, as received, before the filter. That is `inputHash`. The approval lets pass only a
   call with this hash.
2. It filters the input with the walker of section 9.5, member by member, each line of a string value with its own passes
   (section 9.3). The walker stops at the first of two limits: 131072 bytes of string values read, or 65536 bytes written. A
   value counts once, however many passes it needs.
3. If the first limit ends inside a value, the last 4096 bytes of the filtered text of that value are replaced by the marker.
   A secret that the limit cut in two may match no pattern; it then stands at that end, unchanged.
4. It cuts the result at 65536 bytes, never inside a marker, and sets `inputTruncated` if anything is missing.

These four steps are for a Claude Code call, which cannot be refused. The tool input of a runner
(`EscalationRequestInput.input`) has no pin and is never cut. It is refused when it has more than 65536 bytes as sent
(section 12.1). The walker filters it whole: it cannot reach 131072 bytes of string values, and the limit of 65536 bytes
written does not apply to it. The copy is stored whole, also where markers make it longer than 65536 bytes (section
9.2), and its `inputTruncated` is false.

**Default.** The bound. The body may have 32 MiB, and one pass of the filter would need about 60 s for that if it is one
line (section 9.2, multiplied), while the first exchange of a gated call is answered at once (M2-48). With the bound, a
payload of 26 MiB took through the walker under 0.1 s if its first string value holds lines of code, whether or not one of
them has a match or runs out. With that value in one line it took about 0.4 s without a match, 0.8 s with a match of the
first 14 rows and one of the last two, 1.1 s when the passes ran out and 2.8 s for the slowest text found (M0-50, processor
time, run). By the numbers of section 9.2 it is about 3.1 s at most: 2.7 s for five passes, and 0.4 s to read the rest of
the payload. The card of M2-44 starts with 2 s for the first answer, which is less, and a busy machine can take twice as
long. M2-39 sets that number, and it has to leave room for the slowest case.

For an input with at most 131072 bytes of string values the copy is the one that a walker without the bound would write (run).
In a longer one, what stands behind the bound is not seen: neither a match that ends there, nor a text there that would use up
the passes.

So the operator sees the filtered copy and approves the raw call. Three limits follow:

- A replaced part is hidden from the person who decides. After a key block without its end line, that is the rest of that
  string, and when the passes run out for a line, the whole line. The marker shows that something is there. The daemon
  cannot show more, because it keeps no more.
- A short or guessable secret can be found by trying values against the hash. The hash is as private as the database.
- The same holds for the request hash of an idempotency key (M2-10).

### 9.8 What the list does not find

In this list, "a lower-case name" is also a name in capitals or a flag, unless nothing but an equals sign stands between it
and the value. So it is one in `TOKEN: ` and in `TOKEN= ` (section 9.4).

- Secrets without a listed shape: an AWS secret access key, a token of another vendor (Slack, Stripe, GitLab, npm, Google),
  a password in prose. They are replaced only when a secret-like name is in front of them.
- A password given to a flag after a space, or by `curl -u`. A value under 6 characters. An unquoted value without a digit
  or under 8 characters after a lower-case name, unless the name is a flag. Counts and versions such as `token: 128000` are
  the reason for the 8.
- A value that does not stand directly behind the name and one of the four operators, with nothing but spaces, tabs and one
  quote between. Source code has many such forms (run): a value between backticks or three double quotes;
  `password = b"..."`, also with `r` or `f`; `password: str = "..."`; `os.environ["TOKEN"] = "..."`;
  `os.Setenv("TOKEN", "...")` and every call that takes name and value as two arguments; `password == "..."`, also with `+=`
  or `||=`; `password = ("...")`, also with other brackets; `<password>...</password>`; a value on the line behind its name,
  as in YAML; `ENV TOKEN ...` of a Dockerfile.
- An AWS id with the prefix `ABIA` or `ACCA`. The issuer's table of prefixes has them (M0-27). What they stand for in full is in
  a page that is not in this repository, so whether they join the list is open.
- A value with a `$` or a backtick in it, after a name or in a URL: it stays whole, or from that character on, because a
  shell reads a variable or a command there. In single quotes without a backslash in front it is replaced, unless a `\'`
  that is no part of an apostrophe in the shell form (section 9.3) stands in the value before that character. Then the value
  ends at the last such `\'`, and it stays whole if it has under 6 characters up to there, as in `TOKEN='it\'s $5 now'`. As
  the value of a JSON member with a secret-like name a value with a `$` is replaced, unless it holds `$(` or a backtick
  (section 9.5).
- A password in a URL that holds `/`, `?`, `#`, a quote, a round bracket or an angle bracket stays; of one that holds `@`,
  the part behind it stays. An unquoted value after a lower-case name stays whole if it holds a character such as `!` or
  is followed by a form feed or a vertical tab, from the `&` on if it holds `&`, and from the backslash on if it holds one.
- The body of a key block whose begin line is missing, as in the old and new text of an edit or in a hunk. A patch is
  withheld if it shows the end line (section 9.6), and not if it shows neither line.
- A token split over lines or strings, encoded once more, or glued to a word, as in `\nTOKEN` inside a shell string.
- A token with a foreign character inside: a refused one in a tool input or in an operator's text, or an invisible one that
  section 12.2 does not refuse, such as U+200B, in any text.
- The start of a secret of more than 4096 bytes, counted after the filter, that the bound of section 9.7 cuts, if the part
  before the cut matches no pattern: a password in quotes or in a URL, a JSON web token without its second dot, an unquoted
  value without a digit after a lower-case name, `Basic` credentials whose first part does not decode (run).
- The value of an assignment, if a match in front of it took its name or its opening quote:
  - The text before it opened a quote and did not close it, so its opening quote counted as the closing one (run).
  - An unquoted value after a name in capitals or a flag runs up to white space, a quote, a backtick, a round or angle bracket
    or one of `; & | $`. So it takes a comma and the name behind it, as in `TOKEN=`, six letters, a comma, `api_key: ` and a
    value, or in `--token=`, six letters, a comma, `password=` and a value in double quotes (run). With a space behind the
    comma both values are replaced. A value that ended at a comma would let passwords with a comma through.
- A value in quotes whose closing quote is missing or on another line.
- A value in quotes, whole or in part, in four forms that real programs write (review of M0-50, run):
  - An apostrophe that is put together from both kinds of quotes: a single, a double, a single, a double and a single one.
  - Two levels of single quotes in a shell. An `export` inside `bash -c` inside `ssh` has its value between two groups of a
    quote, a backslash, two quotes, a backslash, a quote, a backslash, three quotes, a backslash and two quotes. It stays
    whole. An apostrophe inside a value that stands one level deep is such a group too, and the part behind it stays. The
    same holds if one of the two levels is a string that writes the quote as `\'`, as in JavaScript (run).
  - A string that doubles the backslashes and does not escape this kind of quote. In `"const password = 'abcdef\\'ghijkl';"`
    the part `ghijkl` stays, because the quote inside has two backslashes and counts as the closing one. The JSON text of a
    shell command does the same to an apostrophe in the shell form. The walker of section 9.5 reads the decoded string, so
    only a text that is filtered as it stands, such as a log line, is concerned.
  - A JSON body with a space behind the colon, as `printf %q` of bash writes it: `\"password\":\ \"two\ words\"`. A
    backslash stands in front of the space, so nothing assigns the value to the name.
- The part of an unquoted value behind a listed token that stands inside it, after a lower-case name. The part in front stays
  as well if it is under 8 characters or has no digit.
- The members of an object under a secret-like name, and a pair of members such as `name` with the name of a variable and
  `value` with its value. A rule for them would also replace harmless members, such as the type of a secret.
- A key in the format of PuTTY or of `ssh.com`.
- Member names of JSON, and every typed field.

It also replaces some text that is no secret: a long name in kebab case that starts with `sk-`, a page token called
`nextToken`, a long word with slashes after "Bearer". With the last two rows, more of the kind: the type or the example value
behind `\"token\":` in an escaped schema, a word with a digit between `token: ` and a `\n` written as two characters, each
string of an array called `token`, and, behind a quoted value that ends with one backslash, as a Windows path can, the text
up to the next quote that ends the value. The same happens in a string inside a string behind a text that ends with a name and a
colon or an equals sign, such as `\"previous token:\"`: the closing quote of that text counts as an opening one. In free text
that is accepted; typed fields are never touched.

**What the marker hides can be a command that runs**, and the person who approves the call does not see it. The marker takes
the text up to the next quote that ends the value (run):

- Behind a string that ends with a name and an equals sign or a colon, the most usual form. Its closing quote counts as an
  opening one: `grep "password=" f; make clean; echo "done"` becomes `grep "password="[REDACTED]"done"`.
- Behind a value that ends with a backslash. Between single quotes `\'` closes the string for a shell, and a further `\'` or
  an apostrophe in the shell form does not end the value: `TOKEN='a\'; make clean; echo it\'s; make; echo 'done'` becomes
  `TOKEN='[REDACTED]'done'`.
- Between two quotes with a backslash outside of any string: `echo password=\" f; make clean; echo x=\" g` becomes
  `echo password=\"[REDACTED]\" g`.

A `$(...)` or a backtick ends the search (section 9.3) and stays readable in these three, except in the first one if the
string stands in single quotes. It is also hidden between single quotes that stand inside double quotes or a here-document,
where a shell runs it: `echo "TOKEN='$(make clean)'"` becomes `echo "TOKEN='[REDACTED]'"`. And a key block without its end
line hides everything behind it, and passes that run out hide the whole line (section 16).

## 10. The class of every string field

### 10.1 Rules

**Default.** A field is `typed` if the daemon can check its format, if it is a key that something compares, or if the daemon
writes it from fixed sentences. Every other field is `free text`. A key is never filtered, because two values could become
one. A field whose format nobody has fixed, such as the model name, is free text even where it is short.

| Rule | What it means |
|---|---|
| filtered | Free text. Passes the filter once, where section 9.2 says. |
| key | An identifier that something compares. Its form and its limit are in `tasks/wire-contract-v1/spec.md` sections 3.2 and 3.9, where they give one. A key in a request is stored and compared as it was sent. A key that a collector reads from GitHub, such as a check name, a login or the identity of a repository, is cleaned and capped as the collectors spec says (heading "Caps on strings"). A cursor is made by the daemon. |
| path | An absolute path. Valid only if the daemon finds it where it looked itself; display only otherwise. |
| repo path | A path in the repository, from git, in the form of the collectors spec (M0-15). |
| ref | A branch or ref name that git accepts. |
| link | The link rule of section 12.3. |
| fixed | A sentence or word of the daemon's own source, with typed values in it. |
| secret | A credential. In one answer or request only; never stored, logged, audited or published. |

A field whose type is not `string` or `string[]` (ids, enums, `CommitSHA`, `Timestamp`, numbers) is typed. The error envelope
has strings outside the type tables: `error` is an enum; `message`, `reason` and `hint` are fixed. `FieldError` is in the
last table. An error answer repeats three things that the client sent:

- the name of a member, in `FieldError.field`;
- a commit id, in `expected` of `HEAD_SHA_MISMATCH` (typed);
- a glob pattern that does not compile, quoted in `FieldError.message` as `internal/glob` writes it. It is not filtered: the
  answer goes to the client that sent the pattern, and it is not stored (`routes.md` section 2.4). The quoting turns refused
  characters into escapes (run). A log line with that message is filtered like any other.

`ESCALATION_NOT_OPEN` also carries a stored resolution, whose note was filtered when it was written.

The contract has 137 string fields: 85 typed and 52 free text.

### 10.2 Server, repository and card

| Type | Field | Class | Rule |
|---|---|---|---|
| `ServerMeta` | `version`, `buildId` | typed | fixed at build time |
| `FleetMetrics` | `timeZone` | typed | fixed: the name Go reports |
| `MetricCount`, `MetricMoney`, `MetricRatio`, `Cost` | `reason` | typed | fixed |
| `Repo` | `displayName` | free text | filtered, in the service call |
| `Repo` | `localPath` | typed | path |
| `Repo` | `defaultBranch` | typed | ref |
| `RepoGitHub` | `host`, `owner`, `name` | typed | key: compared with links and with `gh` |
| `PolicyList` | `value` | typed | A glob that compiles. Filtering would change what is protected. |
| `RepoAudit` | `ungatedBots` | typed | key: GitHub logins |
| `AuditValue`, `CollectorHealth` | `reason` | free text | filtered. It can quote git or `gh`. |
| `TaskCard` | `branch` | typed | ref, and part of the key of the card |
| `TaskCard` | `worktreePath` | typed | path |
| `TaskCard` | `harness` | typed | key |
| `TaskCard` | `title`, `currentStep`, `lastAction` | free text | filtered. A default title taken from a branch name is filtered too; the branch is not. |
| `TaskCard` | `claimedPaths` | typed | repo path; always empty in V1 |
| `AgentIdentity` | `agentId`, `agentRole`, `gitAuthorName`, `gitAuthorEmail`, `tokenScopeSummary` | free text | filtered |
| `AgentIdentity` | `githubActor` | typed | key: a GitHub login |
| `Session` | `harness`, `harnessSessionId`, `agentId` | typed | key |
| `Session` | `agentType`, `permissionMode`, `model` | free text | filtered. A rule that depends on the mode reads the payload, not the stored text. |
| `Session` | `cwd` | typed | path |
| `EnforcementEvidence` | `hookVersion` | typed | fixed at build time of the hook |
| `EnforcementEvidence` | `cliVersion` | free text | filtered; its format is not known |
| `Capability` | `label`, `reason` | typed | fixed |
| `PullRequest` | `url` | typed | link |

### 10.3 Control, proof and escalation

| Type | Field | Class | Rule |
|---|---|---|---|
| `Control` | `advisoryText`, `heldLabel` | typed | fixed |
| `Hold` | `note` | free text | filtered, in the service call |
| `CheckProof` | `name` | typed | key: the merge gate compares it with the required checks |
| `CheckProof` | `url` | typed | link |
| `CheckProof` | `summary` | free text | filtered |
| `DiffStat` | `baseRef` | typed | ref |
| `DiffFile` | `path`, `oldPath` | typed | repo path |
| `BlastRadius` | `unassessedReason` | typed | fixed |
| `BlastRadius` | `summary` | free text | filtered |
| `BlastRadius` | `sensitivePathsTouched` | typed | repo path |
| `BlastRadius` | `externalSideEffects` | typed | fixed: identifiers of the risk policy table |
| `TaskDiff`, `FilePatch` | `unavailableReason` | typed | fixed |
| `FilePatch` | `path` | typed | repo path |
| `FilePatch` | `patch` | free text | filtered, in the handler (section 9.6) |
| `Escalation` | `title`, `promptForHuman`, `suggestedReply` | free text | filtered |
| `Escalation` | `unresolvableReason` | typed | fixed |
| `EscalationOption` | `id` | typed | key |
| `EscalationOption` | `label`, `payload` | free text | filtered |
| `EscalationLink` | `label` | free text | filtered |
| `EscalationLink` | `url` | typed | link |
| `EscalationRequest` | `toolName` | free text | filtered. The gate decides on the name in the payload. |
| `EscalationRequest` | `input` | free text | filtered, with the walker (section 9.7) |
| `EscalationRequest` | `cwd` | typed | path |
| `ToolCallPin` | `toolCallId` | typed | key |
| `ToolCallPin` | `inputHash` | typed | 64 lower-case hexadecimal characters, made by the daemon |
| `GateBlocker` | `checkName` | typed | key, as `CheckProof.name` |
| `GateBlocker` | `message` | typed | fixed |
| `EscalationResolution` | `optionId` | typed | key |
| `EscalationResolution` | `note` | free text | filtered, in the service call |
| `TimelineEvent` | `summary` | free text | filtered |

### 10.4 Requests and their answers

| Type | Field | Class | Rule |
|---|---|---|---|
| `TaskUpsertRequest` | `clientKey`, `harness`, `harnessSessionId` | typed | key |
| `TaskUpsertRequest` | `worktreePath` | typed | path |
| `TaskUpsertRequest` | `agentId`, `agentRole`, `title` | free text | filtered |
| `TaskUpsertResponse` | `ingestCredential` | typed | secret |
| `HeartbeatRequest` | `harnessSessionId` | typed | key |
| `HeartbeatRequest` | `currentStep`, `lastAction` | free text | filtered |
| `CheckReport` | `name` | typed | key, as `CheckProof.name` |
| `CheckReport` | `url` | typed | link |
| `CheckReport` | `summary` | free text | filtered |
| `EscalationOpenRequest` | `clientKey`, `harnessSessionId`, `toolCallId` | typed | key |
| `EscalationOpenRequest` | `title`, `promptForHuman`, `suggestedReply` | free text | filtered |
| `EscalationOptionInput` | `id` | typed | key |
| `EscalationOptionInput` | `label`, `payload` | free text | filtered |
| `EscalationRequestInput` | `toolName` | free text | filtered |
| `EscalationRequestInput` | `input` | free text | filtered, with the walker, whole and never cut (section 9.7) |
| `EscalationRequestInput` | `cwd` | typed | path |
| `EscalationWaitResponse` | `optionId` | typed | key |
| `EscalationWaitResponse` | `payload`, `note` | free text | filtered when they were stored |
| `ControlPollResponse` | `cursor` | typed | key, made by the daemon |
| `HookExchangeRequest` | `hookVersion` | typed | fixed at build time of the hook |
| `HookExchangeRequest` | `payload` | free text | Never stored or logged as a whole. Each value taken from it follows the row of the field it goes to. |
| `HookExchangeResponse` | `stdout` | free text | Built from fixed text and filtered values; each text is stripped and filtered once more (section 7.3) |
| `ResolveEscalationRequest`, `HoldRequest`, `HoldReleaseRequest`, `RepoRegisterRequest`, `RepoPolicyRequest`, `TaskBudgetRequest`, `OperatorActionRequest`, `BackupRequest`, `RepoPurgeRequest` | `idempotencyKey` | typed | key |
| `ResolveEscalationRequest` | `optionId` | typed | key |
| `ResolveEscalationRequest`, `HoldRequest`, `HoldReleaseRequest`, `OperatorActionRequest` | `note` | free text | filtered, in the service call |
| `RepoRegisterRequest`, `BackupRequest` | `path` | typed | path |
| `RepoRegisterRequest` | `displayName` | free text | filtered, in the service call |
| `RepoPolicyRequest` | `protectedGlobs`, `overlapIgnoreGlobs` | typed | A glob that compiles |
| `RepoPurgeRequest` | `confirmation` | free text | Compared, then dropped. Stored nowhere. |
| `SessionExchangeRequest` | `token` | typed | secret |
| `SessionLink` | `url` | typed | secret |
| `TimelinePage` | `nextCursor` | typed | key, made by the daemon |
| `FieldError` | `field` | typed | A path the daemon writes. The name of an unknown member is cut at 100 characters, with refused characters as escapes. |
| `FieldError` | `message`, `patternKind` | typed | fixed. The message can quote a glob pattern (section 10.1). |

## 11. Decoding

### 11.1 The policy

One package, `internal/api/decode`, with one decoder per sender class (M1-04; D-09, finding V2-05). `routes.md` section 2.7 says
which row has which.

| Case | `operator` | `ingest` | `claude` |
|---|---|---|---|
| Who sends it | The page and the CLI | A runner, and the envelope of the hook | The text of Claude Code inside the envelope |
| Unknown member | `VALIDATION_FAILED` | Counted and ignored, except a guarded member (`tasks/wire-contract-v1/spec.md` section 4.1) | Ignored. The original text is kept while the call is handled. |
| Name in another letter case | An unknown member | An unknown member | An unknown member |
| Duplicate member | `INVALID_JSON` | `INVALID_JSON` | Not usable |
| Data after the value, bad UTF-8, a syntax error, an empty body | `INVALID_JSON` | `INVALID_JSON` | Not usable |
| The top-level value is no object: `null`, an array, a string, a number | `INVALID_JSON` | `INVALID_JSON` | Not usable |
| Known member with a bad value | `VALIDATION_FAILED` | `VALIDATION_FAILED` | Reported to the caller as missing |
| `tool_input`, `tool_response` | - | - | Kept as raw bytes |

**Default.** A top-level value that is no object is `INVALID_JSON`. The contract wants an object for every body, and
`VALIDATION_FAILED` has to name a field, which such a body does not have.

**Default.** A Claude Code payload with a duplicate member is not usable, although the decoder is tolerant otherwise. The gate
would decide on one value, and nobody knows which one the harness runs. What the daemon answers then is settled by M2-39.

The `claude` decoder types only these members. The view of an event may add members of that event (M2-43).

| Kind | Members |
|---|---|
| On every event | `hook_event_name`, `session_id`, `transcript_path`, `cwd`, `permission_mode` |
| On tool events | `tool_name`, `tool_use_id`; raw: `tool_input`, `tool_response` |
| Where the event has them | `model`, `agent_id`, `agent_type`, `source`, `notification_type` |

The names are those of the card of M2-43. No recorded payload exists yet, so they are **unverified** (M0-42, M2-42).
**Default.** A typed member that is no string is reported as missing and never converted. A tool event without a usable
`tool_name` or `tool_input` is reported as such, so that the gate does not take it for a harmless call; what the gate answers
is settled by M2-39.

A decoder returns either a complete value or an error. It never cuts, repairs or fills in a value.

| Refusal | Code | Status |
|---|---|---|
| The body is not one JSON object | `INVALID_JSON` | 400 |
| A member is unknown, is missing where the contract needs it, or breaks a rule | `VALIDATION_FAILED` | 422 |
| The body is over the limit of its row | `PAYLOAD_TOO_LARGE` | 413 |

### 11.2 What the toolchain does

Checked on go1.27.5, linux/amd64, for M1-04:

- `encoding/json/v2` and `encoding/json/jsontext` build without any setting. `go env GOEXPERIMENT` is empty. The files carry the
  build tag `goexperiment.jsonv2`, which this toolchain sets by default. With `GOEXPERIMENT=nojsonv2` the import fails
  ("build constraints exclude all Go files"), so no build of Signalbox may set that.
- With `json.RejectUnknownMembers(true)`, `json.UnmarshalRead` refuses an unknown member, a name in another letter case, a
  duplicate member, a second value, trailing text and invalid UTF-8. The classic decoder with `DisallowUnknownFields`
  accepted all of these but the first; of two equal members the last one won.
- Without that option, duplicates, trailing data and invalid UTF-8 are still refused. That is the `ingest` column. A member
  of type `jsontext.Value` with the tag option `embed` collects the unknown members.
- After an error the target can hold part of the body: with a second value behind the first, it held the first one. So the
  target is dropped on every error.
- A member that is `null` or missing is no error and leaves the zero value. The validation of M1-02 has to tell a missing
  member from an empty one. Which missing members it refuses is the contract's rule and not this document's:
  `tasks/wire-contract-v1/spec.md` sections 3.6 and 3.7.
- The body `null` is no error either, so for a type whose members may all be null it would pass as an empty request. `[]`, a
  string and a number are a `json.SemanticError` without a member. So the decoder looks at the first token itself:
  `jsontext.Decoder.PeekKind` has to give `{`. If it gives `KindInvalid`, the next read returns the reason, a syntax error or
  the error of section 11.3. The decoder then reads with `json.UnmarshalDecode`, which does not look behind the value: the
  next `ReadToken` has to give `io.EOF`. An empty body is `io.EOF` from the first read, and no syntax error (run).
- The decoder stops at the first unknown member. The field list of the answer names that one; the full list of M1-04 is for
  rules that the validation checks.
- `ErrDuplicateName` and other syntax errors are a `jsontext.SyntacticError`; an unknown member is a `json.SemanticError` with
  `ErrUnknownName`. Nesting over 10,000 levels is an error.

### 11.3 Body limits

`http.MaxBytesReader` wraps every body before it is read. The limit is a column of the route table; the numbers are in
`routes.md` section 3.2:

| Sender class | Limit |
|---|---|
| Operator | 64 KiB; the policy 1 MiB |
| Runner | 64 KiB; checks 2 MiB; escalations 1 MiB |
| Hook | 32 MiB |
| A row without a body | 1 KiB |

That real hook payloads stay under 32 MiB is **unverified** (M2-42).

A body of exactly the limit passes. One byte more gives a `*http.MaxBytesError`, which `errors.As` finds inside the error of
`encoding/json/v2`, and the server closes the connection (run). No row is without a limit: a missing one is a start-up
failure of the route table (M1-03).

## 12. Limits on text

### 12.1 The numbers

**Default.** Every number of `tasks/wire-contract-v1/spec.md` section 3.9 is confirmed. M1-02 codes them once, and M2-07 uses
those constants.

| Class | Limit | Ruling |
|---|---|---|
| Short label | 60 | Confirmed. The label of an option fits on a button. |
| Name | 100 | Confirmed |
| Harness value | 200 | Confirmed |
| Line | 200 | Confirmed |
| Summary | 300 | Confirmed |
| Text | 2000 | Confirmed for the prompt, the payload and the note. The whole text fits into the drawer. A note stays far below the 10,000 characters of section 7.3. |
| URL | 2000 | Confirmed, with the rule of section 12.3 |
| Path | 4096 bytes | Confirmed |
| Policy list | 200 entries of at most 200 each | Confirmed |
| Tool input | 65536 bytes | Confirmed |
| Patch | `maxPatchBytes` bytes | Confirmed. The value is set by the collectors spec (M0-15). |

Because no number changes, the body limits of `routes.md` section 3.2 stay as they are.

- An escalation has at most five options and five links, and a check request at most 50 reports.
- Text that a runner or an operator sends is refused when it is over its limit, with `VALIDATION_FAILED` and the name of the
  field. It is never cut and never cleaned, and nothing of the request is stored.
- Text from a Claude Code payload cannot be refused; `tasks/wire-contract-v1/spec.md` section 3.9 says what happens to it.
- This document sets no cap for a string that a collector reads from git or GitHub. The collectors spec has those caps
  (heading "Caps on strings"), as `tasks/wire-contract-v1/spec.md` section 3.9 leaves them to it. A link that a
  collector reads follows section 12.3.

### 12.2 Refused characters

Refused in every string of a runner's request, keys included:

| Refused code points | What they are |
|---|---|
| U+0000 to U+0008, U+000B to U+001F, U+007F to U+009F | Control characters, without tab (U+0009) and line feed (U+000A). Carriage return is refused. |
| U+061C, U+200E, U+200F, U+202A to U+202E, U+2066 to U+2069 | Direction characters |

**Default.** The first row is the Unicode category `Cc` without tab and line feed. The second is the property `Bidi_Control`,
all 12 characters (both compared with the tables of Go's `unicode`). The list also takes in the three marks that legitimate
right-to-left text can hold; such a text has to be sent without them.

**Default.** Carriage return is refused as well. The contract excepts line feed and tab only, so a runner's text with Windows
line ends is refused whole.

- **Default.** In the free text of a Claude Code payload that becomes a card or an escalation, these characters are removed,
  before the filter (section 9.2), since the daemon cannot refuse the payload. The tool input keeps them as escapes (section
  9.5). For names from git and GitHub the collectors spec has its own rule.
- Not refused, and so a limit of this list: other invisible characters such as U+200B and U+FEFF, line separators such as
  U+2028, and letters of one script that look like those of another.
- **Default.** An operator's own text is not checked for these characters. What of it goes into a hook answer is stripped of
  control characters (section 7.3).

### 12.3 Links

One rule for every field with the rule "link", also for a link that a collector reads. **Default.** `https` only:

1. The text parses as an absolute URL, holds no refused character, no white space and no backslash, and has at most 2000
   characters. **Default.** White space is here every code point with the Unicode property `White_Space`, the 25 for
   which Go's `unicode.IsSpace` is true: U+0009 to U+000D, U+0020, U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028,
   U+2029, U+202F, U+205F and U+3000. The daemon looks for them in the text itself and does not leave them to the
   parser.
2. The scheme is `https`. `http:` is refused also for a loopback address, and so are `javascript:`, `data:` and a link without
   a scheme.
3. The host is not empty.
4. It has no user name and no password. `https://github.com@evil.example/` leads to the second host, and a password in a link
   would be stored, because links are not filtered.

A runner's request with a link that breaks the rule is refused whole. A collector cannot refuse what GitHub reports.
**Default.** There `CheckProof.url` is stored as null and the case is logged, and the check itself is kept (M1-24). Without
the check a required one could be missing, and the merge gate would block for a reason that nobody sees. A pull request whose
link breaks the rule is not attached, and that is logged, as M1-23 does for a link of another repository.

Finding V3-22 and the card of this task would also allow loopback `http:`. The contract and the card of M2-07 allow `https`
only, and no part of V1 needs the other.

### 12.4 Pull request links

- A pull request link is accepted only if its host, owner and name equal the GitHub identity of the task's repository, which was
  pinned at registration. Letter case does not matter in the three. A repository without an identity accepts none.
- **Default.** A link of an escalation counts as a pull request link when its host is the one of the identity, or `github.com`,
  and its path has the form `/<owner>/<name>/pull/<number>`, with or without more behind it. Any other `https` link is a
  plain link and is shown with its host.
- A runner has no field for the pull request of its card. The daemon reads it from GitHub (M1-23) by the same rule.

### 12.5 What the page does

The page renders every string as text, takes the verb of a button from `action` and not from `label`, and shows the payload
before it is sent (M1-38, M2-28, M2-29). A label that contradicts its action is no validation error.

## 13. Findings and decisions addressed

| Id | What it asks | Section |
|---|---|---|
| V1-05 | A threat model, a never-claim list, two capability classes, a server-set actor | 3.1, 3.3, 5.1, 5.2 |
| V1-06 | A floor on every route, and an operator session that does not depend on the address | 4.1 to 4.7, 6 |
| V1-20 | LAN mode is not in V1 | 3.5 |
| V1-21 | Field-aware redaction, token families, every sink, no entropy rule | 9.1 to 9.8, 10 |
| V1-22 | The controls are specified before the first stored byte, each with a test | 2.5, 3.6 |
| V1-23 | A socket for local clients, an owner check, no TCP fallback | 7.1 to 7.3 |
| V2-05 | One decoding policy per sender | 11.1 to 11.3 |
| V3-22 | Limits on text that the asking party writes | 12.1 to 12.5 |
| D-04 | (a): LAN mode moves to M3-05 | 3.5 |
| D-09 | (a): cooperative agent, floor from the first endpoint, session on every bind from M2, decoding per sender, explicit list | 3.1, 4, 6, 9, 11 |
| RA-013 | The product states honestly what it enforces | 3.3 |

## 14. Defaults for the owner

Values that the plan, the review and the product spec leave open. Each stands unless the owner changes it at gate M0-18.

| Default | Where | Source | What changes otherwise |
|---|---|---|---|
| `Origin` is compared as a whole, the scheme included | 4.3 | This document. The card compares host and port. | An `https` origin of the same host and port would pass. No page of the daemon has one. |
| `Cache-Control: no-store` on every answer under `/api` | 4.5 | This document, after `stream.md`. The card names three headers. | A browser may keep diffs and tool inputs on disk. |
| The session and the CLI do not open ingest rows | 5.1 | This document. `routes.md` lists who may call a row and leaves this case implied. | A person at the page or the CLI could report as an agent. |
| A call without a credential on the two rows that allow one is judged after its body is validated | 5.1 | This document. `routes.md` section 2.2 has the same order for a task that only the body names. | With the refusal first, the daemon reads a client key out of a body it has not validated. |
| The names of actor and channel in an audit row, `anonymous` for the rows of M1, and `operator` for a person in simulate mode | 5.2 | This document. The cards give `cli`, `local_socket` and `system:budget-breaker`. | Names. With `operator` in M1, a row names a person whom nobody checked, and it cannot be corrected. |
| One generator, `rand.Text`, for the three credentials | 6 | This document. The cards name `crypto/rand`. | Another length or alphabet. No type changes. |
| The token is in the fragment of the URL | 6.1 | This document. The card of M3-05 plans the same for LAN mode. | In a query it reaches logs, and a link preview can use it up. |
| A link works for 15 minutes | 6.1 | This document. `routes.md` leaves it here. | Without an end, an unopened link in a journal opens the daemon until it stops. |
| One live link at a time | 6.1 | This document | Several valid links, and a list to keep. |
| A failed write of the session file leaves the token valid | 6.2 | This document | The operator needs a new link after a full disk. |
| The cookie name has a suffix from the session file | 6.3 | This document | Two daemons on one host sign each other out. |
| The cookie path is `/api/v1` | 6.3 | This document | Every local program on the same host gets the cookie with each request. |
| A session ends after 30 days, never extended | 6.3 | This document | A shorter time asks for a new link more often; none at all leaves old browsers signed in. |
| Five live sessions, the oldest ends first | 6.3 | This document | One session: a second browser signs out the first. |
| The file is `operator-session.json` | 6.4 | This document. The store spec leaves the name here. | A name. |
| Root is refused on the socket | 7.1 | This document | A root shell could use the CLI with the operator's data directory. |
| The socket's `Host` is `signalbox.invalid` | 7.2 | This document. The card of M2-04 leaves it here. | A name of the TCP list would blur which listener a request is for. |
| 64 KiB and 10,000 characters for the hook, stripped text and a label | 7.3 | Finding V1-23 asks for a cap; the numbers are this document's | Numbers. The largest answer of the contract, a payload and a note, stays under 57,000 bytes even if every character is an escaped surrogate pair inside a JSON string. |
| An ingest credential has no end date | 8 | This document | A runner that works for days needs a way to renew it. |
| The stored answer of an idempotency key is not filtered again | 9.2 | This document. The card of M2-10 filters the text in it. | A typed value that looks like a token differs between the answer and the snapshot. |
| A log value over 131072 bytes is cut before the filter | 9.2 | This document | Nothing bounds the time that one log line holds a core. |
| The pattern list repeats while a pass replaces something, at most 5 times. If the fifth pass still replaced something, more than the match is replaced, or the patch withheld. | 9.3 | This document. The card of M0-27 wants that a second filtering changes nothing. | One pass, and a weaker promise: a second filtering can replace more. Two sinks can then hold two texts of one value, and the fuzz test of M0-27 asserts less. A text with a match costs one pass and not two. |
| The three forms of V1-21 are in the list | 9.4 | This document. The review names them as missing. | They become gaps in section 9.8. |
| The minimum lengths, and `ASIA` | 9.4 | This document. The review gives 20 for `sk-`. | Longer minimums miss short tokens; shorter ones replace words. |
| The secret-like names and the first four assignment forms | 9.4 | This document. The product spec says "env secrets". | A longer list replaces more ordinary text in diffs. |
| Quotes with backslashes in front are quotes, and the two rows for them run last | 9.3, 9.4 | M0-50, after the review of M0-27; not part of what gate M0-18 approved | A secret in a JSON body or an `export` inside a shell string is stored. Without the order, a new row could take the name of an assignment that the others find. |
| Each line has passes of its own, and only a line whose passes run out becomes the marker | 9.3 | M0-50, after its review; not part of what gate M0-18 approved, which had passes for the whole value | Lines that have nothing to do with each other add up, and one bad line hides a whole file or command from the person who approves it. |
| A string value under a secret-like member name is replaced | 9.5 | This document. The card of M0-27 names string values only. | The credentials in the input of a tool with JSON parameters are stored. |
| The strings of an array under such a name are replaced too | 9.5 | M0-50, after the review of M0-27; not part of what gate M0-18 approved | The credentials in HTTP headers that Go wrote as JSON are stored. |
| Direction and control characters become escapes in a tool input | 9.5 | This document | An approver can read another command than the one that runs. |
| Patches are filtered, and a patch with a key block is withheld | 9.6 | This document. Section 5 of the plan asks for redacted values on the API. | Unfiltered, a reviewer sees each secret that a diff adds, and so does every other reader of the page. |
| The filter reads at most 131072 bytes of a tool input | 9.7 | This document. M2-48 cuts the stored copy at 65536 bytes. | Without a bound the largest payload holds a core for about 50 s in one pass, longer than the hook can wait for its first answer. A smaller number shows the approver less of an input that shrinks. |
| What makes a field typed or free text | 10.1 | Finding V1-21 lists typed kinds; the rule for keys and unknown formats is this document's | If check names are filtered, two checks can become one and a required check can be missed. |
| A top-level value that is no object is `INVALID_JSON` | 11.1 | This document. `routes.md` section 5 has the same trigger. | `VALIDATION_FAILED` without a field, and `null` passes as an empty heartbeat. |
| A Claude Code payload with a duplicate member is not usable | 11.1 | This document. Finding V2-05 asks for tolerance towards new members. | The gate judges one of two values. |
| A typed member of a payload that is no string counts as missing, and the caller is told | 11.1 | This document. The card of M1-04 leaves the typed members here. | An error for the whole payload would turn a change upstream into a failed hook; a silent empty value could pass the gate. |
| The limits of the contract are confirmed | 12.1 | `tasks/wire-contract-v1/spec.md` proposes them | A number changes validation, fixtures and perhaps a body limit. |
| The refused characters | 12.2 | This document. The review says "control and direction characters". | Without the three marks, right-to-left text passes more often, and a mark can still move a word. |
| Carriage return is refused | 12.2 | The contract: control characters other than line feed and tab | A runner may send Windows line ends, and a carriage return can hide the start of a line in a terminal. |
| Refused characters are removed from the free text of a Claude Code payload | 12.2 | This document. `tasks/wire-contract-v1/spec.md` section 3.9 has the same rule. | A hook payload is refused for one character, or the card shows text in another order than it has. |
| An operator's own text is not checked for refused characters | 12.2 | This document. `tasks/wire-contract-v1/spec.md` section 3.9 names a runner's request and a Claude Code payload, and leaves an operator's own text to this document. | A note that is pasted with such a character is refused. |
| Links are `https` only and carry no user | 12.3 | The contract and M2-07 for the first, this document for the second | With loopback `http:`, a link can open another local program from the page. |
| A collected check keeps its place without a link that breaks the rule | 12.3 | This document. M1-23 drops a pull request link of another repository. | A check that is dropped for its link is reported as missing and blocks a merge. |
| White space in a link is every code point with the Unicode property `White_Space` | 12.3 | This document. No other document names the characters, and no run decides it. | With the four characters of section 9.4 only (space, tab, carriage return, line feed), a link with a no-break space or a line separator is accepted, stored and shown. |
| Which link counts as a pull request link | 12.4 | This document. M2-07 names host, owner and name. | Every link to GitHub is refused, or a foreign pull request passes as a plain link. |

## 15. Unverified

| Statement | Where | Settled by |
|---|---|---|
| Whether `localhost` leads to `127.0.0.1` or to `[::1]`, on each platform | 4.2 | M2-04, M2-66 |
| Whether macOS gives the peer's user without a new module, and its limit for a socket path | 7.1 | M2-04, M2-65 |
| Whether Claude Code reports a removed hook | 3.3 | Spike S2, at gate M0-42 |
| That Claude Code cuts added context at 10,000 characters | 7.3 | Gate M0-42, then M2-39 |
| What browsers do with the fragment, with cookies on other ports, and with `SameSite` between loopback ports. It is written here from RFC 3986 and RFC 6265 as known, not opened or run in this task. | 6.1, 6.3, 6.6 | M2-03, by hand in one browser |
| The member names of the Claude Code payloads, against recorded ones | 11.1 | Gate M0-42, then M2-42 |
| The size of real hook payloads against 32 MiB | 11.3 | M2-42 (`routes.md` section 3.2) |
| The patterns against real tokens. Only assembled ones were run; no issuer's document was opened in this task. | 9.4 | M0-27 |

## 16. Open decisions

Six texts of `routes.md` did not agree with this document. They were changed, and `routes.md` now holds each rule:

1. `routes.md` section 6, `SessionLink`: `expiresAt` is not nullable, because a link always has an end (section 6.1).
   `routes.md` sections 3.4 and 5 name an expired token beside a used one.
2. `routes.md` sections 2.3 and 5: the JSON media type is asked of `POST`, `PUT`, `PATCH` and `DELETE` (section 4.4). So
   a `DELETE` without the media type gets 415 and not 405.
3. `routes.md` section 2.4 names `Cache-Control: no-store` for every answer under `/api` (section 4.5).
4. `routes.md` section 2.2: on `/tasks/upsert` and `/escalations` a request without any credential passes step 7 and is
   judged at step 9, and an unknown credential is refused at step 7 (section 5.1). The same section says which task a
   credential is compared with when an upsert names none.
5. `routes.md` section 5: the trigger of `INVALID_JSON` is a body that is not one JSON object. An empty body and another
   value such as `null` or an array are among its cases (section 11.1).
6. `routes.md` section 4 says which requests `net/http` answers itself, without the mark "unverified": malformed or too
   large headers, and an HTTP/1.1 request with no `Host`, two of them or a malformed one (section 4.2). `routes.md`
   sections 2.4 and 5 follow: such an answer has no `X-Request-Id`, and `HOST_NOT_ALLOWED` is not its code.

Two texts of `tasks/wire-contract-v1/spec.md` were changed to agree with this document. Section 7.6,
`EscalationRequest`, row `inputTruncated`, now begins "True when the stored copy was cut." and no longer names an input
over 65536 bytes. A smaller input can give a cut copy as well, because escapes and markers make the copy longer
(sections 9.5 and 9.7): an input of 39,014 bytes with 13,000 direction overrides gave a copy of 65536 bytes that was cut
(run). The row also says that the input of a runner is never cut (section 9.7).

Section 7.5, `FilePatch`, row `available`, no longer lists the cases itself. It names the three documents that have
them, and this one for a patch that the filter withholds (section 9.6): a private key block, the end line of one, and
passes that ran out. The other cases are in `routes.md` section 3.4 and in the collectors spec.

One decision is open and has no proposed text. A person who sees only the marker in a tool input cannot tell a value whose
passes ran out from a secret that was replaced. A withheld patch has a reason; a tool input has none. A built text of 73
bytes is enough to hide a whole line from the person who approves: family C with four levels (section 9.4), alone or inside
a longer line (run). A command of one line is then hidden whole. A flag for it would be a new member of `EscalationRequest`
in the contract, and it has to be decided before the contract is frozen (M1-05). This document adds none.

No refusal of this document lacks a code in `routes.md`. Two kinds of refusal have none, because no handler runs: the answers
of `net/http` itself (section 4.2), and the connection of another account on the socket, which is closed before a request is
read (section 7.1).

Left to M2-01, as `routes.md` section 10 has it: how the ingest credential is sent, what admits a first upsert, and who may open
an escalation without a task. Section 8 sets the outer limit.

## 17. Hand-over

| To | What it takes from here |
|---|---|
| M0-13 | The file name `operator-session.json` (section 6.4): it stands in the list of files, `tasks/store-schema-v1/spec.md` section 2.2. The runtime file holds no credential. |
| M0-15 | The direction characters (section 12.2). In a patch the bytes that are not UTF-8 are replaced first, then it is cut, then it is filtered, and the cost of the filter is an argument for the value of `maxPatchBytes` (section 9.6). The link rule for a link that a collector reads, and what happens to one that breaks it (section 12.3). A pull request link is compared with the identity without regard to letter case (section 12.4). |
| M0-27 | Section 9 as a whole. Beyond its card: the kinds `url_password`, `jwt` and `basic`, the prefix `ASIA`, the rule for member names, the escapes, the two limits of the walker (section 9.7), and the rule that the list repeats, with what happens when the passes run out (section 9.3). The families A, B and C of section 9.4 go into its corpus and into the seeds of its fuzz target. The four built texts of section 9.4 go into its corpus too. They fix three points: where the search goes on after a match that is not replaced (section 9.3), the padding of a `Basic` credential (section 9.4), and the marker under a secret-like member name (section 9.5). Where the card says "a second pass", in `should_be_idempotent_when_applied_twice` and in the fuzz target, it means a second filtering; both hold for every text by the rule. New tests: `should_repeat_the_list_when_a_pass_replaced_something` (new), `should_replace_the_whole_value_when_the_passes_run_out` (new), `should_change_nothing_when_a_filtered_document_is_walked_again` (new), `should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long` (new), `should_leave_no_half_secret_when_the_bound_cuts_a_value` (new), `should_redact_value_when_json_member_name_is_secret_like` (new), `should_keep_command_substitution_visible_when_it_is_assigned_to_a_secret_like_name` (new) |
| M0-28 | `DisableGeneralOptionsHandler` on the server (section 4.2); M2-04 sets it for the socket too |
| M0-29 | A fourth header, on `/api` only: `should_send_no_store_when_an_api_route_responds` (new). `Origin` is compared with its scheme. `should_refuse_options_star_when_host_is_not_allowed` (new) |
| M1-02 | The numbers of section 12.1. A missing member has to be told from an empty one (section 11.2). |
| M1-04 | The typed members of a Claude Code payload (section 11.1) and the behaviour of the package (section 11.2). `should_return_invalid_json_code_when_top_level_value_is_not_an_object` (new) |
| M1-09 | The order of section 9.2: `should_redact_token_when_a_removed_character_stood_inside_it` (new) |
| M1-10, M1-17 | The names of actor and channel, `anonymous` until M2-05 (section 5.2) |
| M1-11 | A log value has a bound (section 9.2) |
| M1-24 | `should_store_check_without_link_when_its_link_breaks_the_rule` (new) |
| M1-28 | `should_redact_patch_text_when_it_holds_a_secret` (new), `should_withhold_patch_when_it_holds_a_private_key_block` (new), `should_withhold_patch_when_it_holds_only_the_end_of_a_key_block` (new), `should_withhold_patch_when_the_passes_run_out` (new). The cut comes before the filter (section 9.6). The words of `FilePatch.available` in the contract point to section 9.6 for a patch that the filter withholds (section 16). |
| M2-01 | Section 8, and the split between the CLI and the hook on the socket (section 5.2) |
| M2-03 | `should_refuse_one_time_token_when_it_has_expired` (new), `should_end_the_oldest_session_when_a_sixth_is_opened` (new) |
| M2-04 | `should_refuse_socket_host_name_when_request_arrives_over_tcp` (new) |
| M2-05 | An unreadable session file means no session, `UNAUTHENTICATED`, as the card of M2-03 has it. `INTERNAL_ERROR` is for a failure while a request is checked. The card of M2-05 gives the file as its example. The two rows of section 5.1 that a call without a credential can pass. |
| M2-07 | `should_reject_link_when_it_names_a_user` (new). The tool input of a runner is filtered whole and never cut, also where its copy grows over 65536 bytes (section 9.7). |
| M2-10 | The stored answer is not filtered (section 9.2), against the card: `should_store_the_answer_unchanged_when_a_branch_resembles_a_token` (new) |
| M2-28, M2-31 | Refused characters in a tool input are shown as escapes. The view of a permission says when the marker is in the input. |
| M2-39, M2-44 | Section 3.4, the limits of section 7.3, and a payload that is not usable (section 11.1). The deadline of the first answer has to leave room for the slowest filtering (section 9.7). |
| M2-48 | The bound on the filtered input (section 9.7). The meaning of `inputTruncated`, as the contract has it now (section 16): true whenever the stored copy was cut, also for an input under 65536 bytes. |
| M2-48, M2-49 | A text in a hook answer is stripped, then filtered (section 7.3) |
| M2-66 | Section 3.3, sections 6.6 and 9.8 |
