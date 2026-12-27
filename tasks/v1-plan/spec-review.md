# Signalbox spec review

Reviewed document: `signalbox-spec.md` (516 lines). Review date: 2026-12-26. Line references are written `L<n>` and point into that file.

## 1. Verdict in brief

**What the spec gets right.** The product intent is clear and the domain vocabulary is sound. Section 5 describes the screens well. The five operating rules are good yardsticks: most findings below measure the spec against its own rule 4 ("Never claim an enforcement guarantee the local runtime cannot actually back"). All six Claude Code hook events the spec names exist in Claude Code 2.1.358, and the payload fields the mapping relies on are documented. The Inbox row treats missing CI correctly ("explicit amber `? No CI`"). The stack is feasible: the standard `ServeMux` covers every route, Go 1.27's standard library covers CSRF protection, strict JSON, UUIDs and virtual-time tests, SQLite is the only Go dependency needed, and the frontend toolchain works with 13 pinned packages.

**What blocks planning.** Fourteen problems would make a plan built on the spec text wrong or unsafe. Thirteen need an owner decision.

| # | ID | Blocking problem in one line |
|---|---|---|
| 1 | V1-01 | The approval gate opens by itself at five minutes, and the wait and escalation lifecycle is undefined. |
| 2 | V1-02 | `--fail-mode=closed` cannot be delivered by a hook flag; most failures never reach Signalbox code. |
| 3 | V1-03 | The per-event stdout and exit-code contract is missing; printing `allow` for ungated calls weakens every session. |
| 4 | V1-04 | A PreToolUse deny does not pause a session or stop spend; pause, freeze and the budget breaker need other mechanisms. |
| 5 | V1-05 | The supervised agent runs as the same user and can approve its own escalation, stop the daemon or remove the hooks. |
| 6 | V1-06 | Loopback binding is not access control: web pages, DNS rebinding, other local users and tunnelled clients reach the API. |
| 7 | V1-07 | `init-claude` rewrites a person's Claude Code settings with no safety contract, tests or recovery plan. |
| 8 | V1-08 | The transcript cost parser reads an internal format, over-counted output tokens 3.5 times in a local measurement, and feeds the budget breaker. |
| 9 | V2-01 | There is no read API: the eight endpoints cannot populate a view, load a diff, save policy or register a repo. |
| 10 | V2-10 | Task identity is undefined: watcher, hook and API cards cannot be merged. |
| 11 | V3-01 | `Stop` fires once per turn, not once per task; the lifecycle has no transition table and four stages have no producer. |
| 12 | V3-04 | The git commands on L350 and L424 run programs named by the repository's own configuration and rewrite its index. |
| 13 | V3-13 | SHA pinning does not say what is pinned, can be skipped by omitting a field, and ignores stale checks. |
| 14 | V3-14 | Nothing opens a `merge_review` for a real Claude Code session, and approving one has no defined effect. |

Beyond these there are 85 important findings and 7 minor ones. In total 56 items carry an owner decision; most have a recommended default and can be taken in one or two sittings.

## 2. How this review was done

**Six lenses.** Six reviewers read the spec independently, each through one lens, and produced 146 raw findings.

| Lens | Finding prefix | Raw findings | Headline from the reviewer's summary |
|---|---|---|---|
| Claude Code | CC | 24 | Enforcement and cost claims do not match Claude Code 2.1.358. |
| Backend | BE | 25 | The server contract is a sketch; section 4.2 has no read API. |
| Security | SEC | 22 | The loopback bind is the spec's only access control. |
| Domain | DOM | 25 | No state machine; several git, GitHub and Claude Code statements are wrong. |
| Frontend | FE | 25 | Screens are well described but the client contract is undefined. |
| Delivery | DEL | 25 | Sections 7 and 8 are not plan-ready under this repository's rules. |

**Verification.** Every raw finding was then checked adversarially. Duplicates were merged, wrong details were corrected, and severities were re-rated. The verifier notes record four topic batches.

| Batch | Topics | Raw findings in | Verified items out | Blocking |
|---|---|---|---|---|
| 1 | Claude hooks, control and enforcement, cost and transcript, security | 40 | 25 | 8 |
| 2 | API, data model, daemon runtime, build and packaging | 44 | 31 | 2 |
| 3 | State machine, collectors, policy, simulator, frontend | 44 | 33 | 4 |
| 4 | Testing, process, scope | 18 | 17 (plus 1 refuted) | 0 |
| Total | | 146 | 106 | 14 |

**Counts.**

| Measure | Count |
|---|---|
| Requirements extracted from the spec | 508 |
| Raw findings | 146 |
| Verified items | 106 (73 confirmed, 33 corrected) |
| Refuted | 1 |
| Blocking / important / minor | 14 / 85 / 7 |
| Items needing an owner decision | 56 (13 blocking, 42 important, 1 minor) |

"Corrected" means the finding survives but a detail the reviewer stated was wrong or overstated. This document uses the corrected statement. Several findings were lowered from blocking to important where the plan can fix them without a product decision, or where the repository rules already impose the fix.

**How facts were checked.** Spec quotes were re-derived from the file. Claude Code claims were checked against documentation fetched on 2026-12-26 from `https://code.claude.com/docs/en/<page>.md` and against `claude --help` (2.1.358). Go claims used `go doc`, the files under `$GOROOT/api` and small scratch programs on Go 1.27.5. Git and GitHub CLI claims used `git help` (2.56.1), `gh help` (2.106.0) and scratch repositories. SQLite claims used sqlite.org and the SQLite 3.54.1 command-line tool. Browser, Linux and GitHub claims used WHATWG, W3C, MDN, RFC 6265, man7.org, docs.github.com, the npm registry and proxy.golang.org. Scratch experiments were kept under `review-scratch/` (sub-folders `v1` to `v4` and `sec`). That name stands for a temporary directory of the review session. It is outside the repository and may be cleared, so each finding states the result it rests on.

**What was not done.**

- No live Claude Code session was run. Every statement about session behaviour rests on documentation, not observation. Some behaviours still need a human-run spike (section 8).
- No GitHub API call was made. Live GitHub behaviour (required checks that never report, the audit endpoints, this repository's visibility) is unverified.
- The SQLite driver was not downloaded. Its init cost, binary size, build time, file modes at run time and behaviour under `-race` are unmeasured.
- Nothing was installed and the repository was not changed.
- The reviewers' PR-count estimates could not be checked, because nothing is built.

**Disclosures from the reviewers.** A scratch-script bug in the security review created `.git/hooks/post-index-change` in the project repository at 12:31:01. The reviewer removed it within a minute and confirmed that the hooks directory, status and HEAD (46673dd) were unchanged. Running `go` commands updated Go's own local counter files under `~/.config/go/telemetry`. The repository's guard hook refused a few scratch commands; it was not bypassed. Two reviewer quotes (a Chrome Local Network Access sentence and a GitHub push-protection sentence) could not be reproduced verbatim; the facts they support hold, and the evidence quotes what the pages actually say.

## 3. Blocking findings

Each finding gives what the spec says, what is true, the consequence, the recommended resolution and the owner decision. Findings are in id order.

### V1-01. The approval gate opens by itself at five minutes, and the escalation wait and lifecycle contract is undefined

Confirmed. Sources: CC-01, BE-03, DEL-08, DOM-06.

**What the spec says.** L324 installs the hook with `"timeout": 300`. L341 has it wait on `/api/v1/escalations/:id/wait?timeoutSec=300` "to block until the human resolves the card in the UI". L490 requires that Signalbox "blocks risky `PreToolUse` calls until the operator clicks Approve/Deny".

**What is actually true.** Claude Code starts the hook's clock when the hook starts. The hook reaches the wait only after its freeze check, policy evaluation and escalation open, so Claude Code always cancels the hook before the server's 300-second answer can be printed. https://code.claude.com/docs/en/hooks.md: "a timed-out `command`, `http`, or `mcp_tool` hook doesn't block the tool call ... so don't count on a stalled hook to act as a gate. To block the call when the hook times out, set `onFailure: "block"`." The call then continues through Claude Code's normal permission flow: the classifier decides in auto mode (the default from 2.1.283), `bypassPermissions` runs it, Manual mode prompts locally. The contract around the gate is also undefined: who sets `expired` (L219); what the wait returns at the end of a window, on a freeze or for an unknown id; what a late click does; how the hook recovers after a daemon restart; how a retried open is de-duplicated; how several gated calls fit the single `activeEscalationId` (L250). Section 8 item 4 tests only the happy path. A local Go 1.27.5 experiment also showed that a global server `WriteTimeout` silently loses long-poll answers.

**Consequence.** A risky call can run with no operator decision while its card still shows open, and a later click changes nothing. That contradicts L490 and rule 4 (L18).

**Recommended resolution.** Use three nested deadlines: the server wait window is shorter than the hook's own deadline, which is shorter than Claude Code's timeout by a fixed margin (for example 20 to 30 s). At its deadline the hook prints an explicit decision. Use short poll windows with a client loop so a daemon restart is survivable, and exempt the wait handler from any write timeout. Define the wait contract (resolved, pending, paused, expired; 404 for an unknown id). Write the lifecycle table: open to resolved or expired, with a reason. Drop `overridden` as a status. A resolve on an expired escalation returns a distinct 409 such as `ESCALATION_EXPIRED`. Make escalation open idempotent on (session_id, tool_use_id) and replace `activeEscalationId` with a list or count. Track whether a waiter is attached, and do not offer Approve on a card with no waiter. Where enforcement is claimed, the installer also writes `onFailure: "block"` (V1-02).

**Owner decision.** (1) What the hook prints when the operator has not answered in time: (a) `deny`, with a reason telling Claude the call may be retried later; (b) `ask`, which hands the decision to the local prompt and is denied in an unattended `-p` run; (c) allow. Recommended: (a) in every mode for the first release, because `deny` is the only decision documented to hold in every permission mode. Offer (b) later as a per-repository opt-in after a live spike. Never (c). (2) Wait length: keep the 300 s hook timeout (hook-side deadline about 270 s) or raise it. Recommended: keep 300 s and make it an installer option.

### V1-02. `--fail-mode=closed` cannot be delivered by a hook flag: most failures never reach Signalbox code, and the installed commands carry no fail mode

Confirmed. Sources: CC-02, SEC-03.

**What the spec says.** L332: the hook "follows a configurable `--fail-mode=open|closed` policy (default `open` for dev ergonomics, `closed` for strict guardrail repos)" and logs "a warning to stderr". L305 promises "automatic failover if the daemon is offline". The installed command at L324 is the bare name `signalbox` with no fail mode.

**What is actually true.** The binary can apply a policy only while it is running. When it is missing from PATH, exits with a code other than 0 or 2, prints invalid JSON, or is cancelled at its timeout, Claude Code records a non-blocking error and the tool call proceeds. https://code.claude.com/docs/en/hooks.md: "A policy hook with a wrong path or a crashing script then lets everything through." The only documented way to block in those cases is `"onFailure": "block"`, which "Requires Claude Code v2.1.295 or later". The generated commands contain no `--fail-mode`, and a setting held by the daemon cannot be read when the daemon is down, so every install behaves as `open`. The stderr warning reaches nobody: "Claude never sees stderr from a hook that exits 0". "Automatic failover" names no second target.

**Consequence.** With the default, stopping the daemon removes every gate and the fleet freeze at once. The opposite trade-off must also be carried: `onFailure: "block"` with a missing or broken binary blocks every tool call wherever the hook is installed.

**Recommended resolution.** Make fail mode an installer property the hook can read without the daemon: write it into the handler entry (exec form, absolute binary path, `args`) or a local file. Closed mode means the installer also writes `"onFailure": "block"` and refuses when the detected CLI is older than 2.1.295. Define the exact outputs: open mode with the daemon down is exit 0 with empty stdout (never `allow`); closed mode with the daemon down is a JSON deny whose reason says how to start the daemon. Show an open-mode outage as a visible state ("gate offline: tool calls are not being checked") and never show Enforced in that state. Replace "automatic failover" with the precise behaviour. Ship uninstall and `signalbox doctor` before closed mode.

**Owner decision.** (1) Default fail mode: keep `open`, or default to `closed` for repositories marked strict. Recommended: keep `open` as the install default, require an explicit `--fail-mode=closed`, and never label a session enforced while its gate is failing open. (2) Closed mode with the daemon unreachable: (a) deny every tool call, or (b) deny only calls a locally cached static policy would gate. Recommended: (a), accepting that a stopped daemon then blocks all tool calls in that repository. (3) Minimum Claude Code version for closed mode: 2.1.295 (recommended).

### V1-03. The per-event stdout and exit-code contract is missing: ungated calls must print nothing, `allow` is not neutral, and section 8's golden-test wording fits only PreToolUse

Corrected. Sources: CC-03, DEL-24.

**What the spec says.** L40 promises "Claude Code's exact stdout JSON hook contract". L311 defines output only for a gated call: "outputs Claude Code's `hookSpecificOutput` (`allow` / `deny` + operator note)". L512 asks for tests "verifying exact stdout `hookSpecificOutput` format" for six events.

**What is actually true.** The spec never says what to print for an ungated call, which the `*` matcher (L324) sends to the hook on every tool use. The correct output is nothing. https://code.claude.com/docs/en/hooks.md: "Exit code 0 with no output means the hook has no decision to report, so the tool call continues through the normal permission flow." The same page says `"allow"` "skips the permission prompt", and https://code.claude.com/docs/en/permissions.md says that in auto mode "a call that it allows can skip the classifier". Further facts the contract must encode: the reason on `allow` is "written to the debug log only", so an approval note must travel in `additionalContext`; decisions from several hooks combine as "`deny` > `defer` > `ask` > `allow`"; plain stdout from SessionStart and UserPromptSubmit handlers is injected into Claude's context. Correction to the reviewer: L512 is ambiguous, not strictly wrong. Only PreToolUse (and PermissionRequest) return a decision inside `hookSpecificOutput`; PostToolUse, PostToolUseFailure and Stop use a top-level `decision`; SessionStart is context-only; Notification has no decision control.

**Consequence.** An implementation that prints `allow` for ungated calls weakens every session it is installed in. Golden files derived from the spec text alone would lock in a wrong contract. There is also no strategy for Claude Code version drift, and native installs update themselves.

**Recommended resolution.** Write a per-event output contract table (stdout bytes and exit code) before any hook code and make it the oracle for required test 2. Minimum PreToolUse rows: ungated (exit 0, zero bytes); paused or frozen; gated and approved; gated and rejected; gate expired; daemon unreachable under each fail mode; internal error. Every other event prints zero bytes unless a row says otherwise. Take golden output from the documented contract, with the URL and CLI version recorded in the test. Fixtures are captured by a person from a real session, sanitized, and stored per Claude Code version. Declare a supported CLI version range and have the hook warn, not fail, outside it.

**Owner decision.** What an operator approval prints: (a) `permissionDecision: "allow"` plus `additionalContext`, so the approved call runs without a second local prompt and may skip the auto-mode classifier; (b) nothing, so the call still passes through Claude Code's own flow and may be asked again locally. Recommended: (a), only for the exact call a human approved.

### V1-04. A PreToolUse deny does not pause a session or stop spend; pause, freeze and the budget breaker need turn-ending and prompt-blocking mechanisms, and state must separate requested from enforced

Corrected. Sources: CC-04, DOM-19.

**What the spec says.** L311: the hook "immediately returns a Claude Code deny decision". L355: "halting further tool calls cleanly". L366: the breaker "automatically triggers a scoped `pause` (blocking the next Claude Code `PreToolUse`)". L493: "immediately denying any active Claude Code session's next `PreToolUse` hook".

**What is actually true.** A deny blocks one tool call and shows its reason to Claude. The turn continues: Claude makes further model requests and may try other tools. Nothing reaches a session that makes no tool call (a text-only turn, a tool already running, a session idle at the prompt). With no UserPromptSubmit hook installed (L323-328) a frozen session accepts a new prompt. `kill` cannot terminate the process through hooks. Documented ways to end a turn exist (https://code.claude.com/docs/en/hooks.md): `continue: false`, of which the page says "Claude ends its turn after the hook runs"; PostToolBatch, where "`decision: "block"` or `continue: false` stops the agentic loop before the next model call"; and blocking UserPromptSubmit. Corrections to the reviewers: the same page says the stop "doesn't apply when the permission check refuses a `PreToolUse` call", so deny plus `continue: false` must be confirmed in a live session; `asyncRewake` is documented to wake an idle session, though unproven for this use; inside a subagent `continue: false` stops only that subagent.

**Consequence.** A paused or over-budget session keeps spending while its card says PAUSED. "Immediately" means "at the next tool call, if there is one". `controlState` (L115) and the PAUSED/STOPPED overlay (L411) would assert something not yet true, against rule 4.

**Recommended resolution.** Name two operator-visible semantics honestly: "Stop turn" (ends the current turn; resuming needs a new prompt) and "Hold" (the gate hook waits for resume for a bounded time, then converts to Stop turn). Add a UserPromptSubmit handler that blocks new prompts during a freeze, and a PostToolBatch handler as the budget and freeze stop point. Model control as desired versus observed, with an enforcement receipt each time a hook applies a hold or stop; show "pause requested" until a receipt exists. Reword L355, L357, L366 and L493 from "immediately" to "at the next tool call or prompt". Put a driver contract table in the plan, add a resume precedence rule for overlapping fleet, repository and task holds, and define `stopped` versus `canceled`.

**Owner decision.** (1) Pause semantic for Claude Code sessions: (a) Stop turn for a repository or fleet freeze and for a budget breach, Hold-then-stop for a single-task pause; (b) Stop turn everywhere; (c) deny only, relabelled "tool calls blocked; session still running and spending". Recommended: (a), conditional on the spike confirming the turn-ending output; otherwise stop at PostToolBatch and UserPromptSubmit. (2) Budget breach at 100 percent: stop the turn (recommended), or hold for an operator decision.

### V1-05. The supervised agent runs as the same user on the same host: it can call the operator API, stop the daemon or remove the hooks, so "enforced" needs a stated threat model and separated capabilities

Confirmed. Sources: SEC-02, CC-20.

**What the spec says.** L343: "UI submits a `SwarmControlAction`". L269: `actor: string;` (client-supplied). L458 requires a credential only "If bound to a non-loopback interface". L332: fail mode "default `open`".

**What is actually true.** One unauthenticated listener accepts both runner pushes and operator decisions. A Claude Code session blocked at a gate has a shell with the operator's permissions. https://code.claude.com/docs/en/hooks.md: "Command hooks execute shell commands with your full user permissions". Nothing in the spec stops that session from posting `approve` for its own escalation or `resume` to lift a freeze, pushing `CheckProof` rows with `pass`, under-reporting `costUsd`, forging a `reply`, stopping the daemon, replacing the hook binary, or editing `.claude/settings.local.json` to remove the hooks, which Claude Code reloads into the running session ("Claude Code watches your settings files and reloads them when they change", https://code.claude.com/docs/en/settings.md). Partial cover exists outside Signalbox's control (`.claude` is a protected directory; on Linux each sandboxed Bash command has its own loopback interface). The end-to-end bypass was not exercised, because no session was started.

**Consequence.** L490 is true only for a cooperative agent, and rule 4 forbids claiming more. A token in a file the same user can read raises the cost of a bypass but is not a boundary.

**Recommended resolution.** Record the threat model before Milestone 2 and derive UI and documentation wording from it. Define two capability classes enforced on the server: ingest (runner calls, for its own task only) and operator (control actions, policy and budget edits, diff and transcript reads, the event stream). The server sets `actor` and records the channel. Operator endpoints need an operator credential even on loopback (V1-06); hooks and runners get a per-task ingest credential issued at SessionStart. Add policy rows that gate tool calls touching Signalbox's own binary, data directory, socket or port, or `.claude/settings*` (a heuristic, not a boundary). Add tamper evidence (V1-11). Document managed settings as the route for repositories that need a real boundary. Say plainly in the UI and docs that a local process running as the same account can bypass the gate.

**Owner decision.** Which threat model does the product claim? (a) Cooperative agent: hooks guard against mistakes and over-reach; the UI says "enforced while hooks are active; a local process with your permissions can bypass". (b) Adversarial agent: needs OS-level separation (managed settings, a separate OS user, or a sandbox) and is beyond a weekend milestone. Recommended: (a) for Milestone 2, with (b) documented as out of scope.

### V1-06. Loopback binding is not access control: web pages, DNS rebinding, other local users and tunnelled clients reach an API that can approve tool calls

Confirmed. Sources: SEC-01, BE-14, FE-15.

**What the spec says.** L458: "If bound to a non-loopback interface, require a cryptographically random bearer token". L27 promotes "headless remote devboxes (via SSH port-forward or Tailscale)". L35: "Vite proxies `/api/*` to the Go daemon".

**What is actually true.** Every endpoint in section 4.2 is open by default, and four classes of caller reach it. (1) Any web page the operator opens can send a cross-origin POST with `Content-Type: text/plain`, a CORS simple request with no preflight; if the handler decodes JSON without checking the content type, one request can approve an escalation or resume a frozen fleet. (2) DNS rebinding makes a hostile page same-origin unless the `Host` header is checked. (3) Other users of a shared devbox can connect. (4) SSH forwarding and Tailscale leave the bind on loopback, so the token rule never triggers. Go's `http.CrossOriginProtection` is not sufficient alone. `go doc net/http.CrossOriginProtection`: "The GET, HEAD, and OPTIONS methods are safe methods and are always allowed." and "Requests without Sec-Fetch-Site or Origin headers are ... allowed." It was added in Go 1.25, above the spec's Go 1.23+ floor. Browser prompts are not a server control (https://developer.chrome.com/blog/local-network-access). Safari and Firefox behaviour was not checked.

**Consequence.** A web page, a rebinding attack, another local user or a tunnelled client can approve tool calls, lift a freeze, or read the stream, diffs and transcripts.

**Recommended resolution.** Ship a non-optional floor in Milestone 1, because Milestone 1 already serves diffs and transcripts: a `Host` allow-list on every route including the stream; reject any `/api` request, GET included, whose `Sec-Fetch-Site` is present and not `same-origin` or `none`, or whose `Origin` host differs from `Host`; require `Content-Type: application/json` on every mutating route (415 otherwise); send no CORS headers; send a Content-Security-Policy with `default-src 'self'` and `frame-ancestors 'none'`, plus `X-Content-Type-Options: nosniff`; keep Vite's default `allowedHosts`; render agent-supplied URLs only when the scheme is http or https. For Milestone 2, operator mutations and sensitive reads require an operator session that does not depend on the bind address: `serve` prints a one-time URL and the page exchanges it for an HttpOnly SameSite=Strict cookie. The simulator can skip the credential, which keeps L477 (zero external config) true.

**Owner decision.** Operator authentication on loopback: (A) an always-on operator session on every bind address plus the header floor, with hooks and runners authenticated separately; (B) the header floor only on loopback and a token only for non-loopback binds, which stops web pages and rebinding but not other local users or processes; (C) the spec as written. Recommended: (A). The Milestone 1 header floor is required under every option. Also confirm raising the Go floor from 1.23 to 1.25 (V2-29 recommends 1.27), or hand-rolling the cross-origin check.

### V1-07. `init-claude` rewrites a person's Claude Code settings with no safety contract, no tests and no recovery plan

Corrected. Sources: SEC-17, DEL-12.

**What the spec says.** L318: the command "merges the following hook configuration into `.claude/settings.local.json` (or `~/.claude/settings.json`)". L41: "Installs or prints". Section 8 (L511-516) has no item for the installer.

**What is actually true.** Those files also hold the person's permission rules, other hooks, environment and credential helpers, and Claude Code reloads them into running sessions. AGENTS.md L68: "Treat schema migrations and any code that writes a settings file as high-risk." Undefined behaviours, each of which decides whether settings are lost or sessions break: unparseable JSON; existing hooks on the same events; duplicates on re-run; symlinked or read-only files; atomic write and file mode; backup; uninstall; dry run; a relocated config directory; git-ignoring a file the tool creates. https://code.claude.com/docs/en/settings.md: "Claude Code keeps it out of git when it creates the file; if you create it by hand, add it to `.gitignore` yourself" and "In a worktree, it uses the file at the main checkout's root." In this repository `git check-ignore -v .claude/settings.local.json` exits 1 (not ignored). `--global` puts a `*`-matcher hook on every tool call in every project, including repositories never registered with Signalbox. Two corrections: a settings file that fails validation is not dropped silently (a `-p` run lists it on stderr; an interactive session shows a dialog), though its hooks and permission rules do stop applying; and the worktree behaviour needs one check against the real CLI.

**Consequence.** A careless merge can lose a person's settings or break their sessions. Combined with `onFailure: "block"` (V1-02), a broken binary under `--global` would block every tool call in every project.

**Recommended resolution.** Give the installer its own spec with a recovery plan a person confirms, before any implementation. Contract: print the configuration and resolved target path by default; `--write` applies; parse and merge structurally, preserving unknown keys; refuse on a parse error, a symbolic link or a read-only file; keep a timestamped backup; write a temporary file in the same directory, fsync, rename, and keep the file mode; merge by exact handler identity so a re-run changes nothing; uninstall removes only entries the tool added; write exec form with the absolute binary path; resolve the target the way Claude Code does (`git rev-parse --path-format=absolute --git-common-dir`; `CLAUDE_CONFIG_DIR` for global); add the local file to `.git/info/exclude`, never to the tracked `.gitignore`; a global hook must be a fast no-op in unregistered repositories.

**Owner decision.** Scope of the installer in V1: (a) print by default and `--write --repo` only, with `--global` deferred; (b) ship `--global` with a backup and an interactive confirmation; (c) as written, a silent merge at both scopes. Recommended: (a).

### V1-08. The transcript token and cost parser reads an internal format, over-counts per line, misses subagent files and has no cost field, and the budget breaker depends on it

Confirmed. Source: CC-07.

**What the spec says.** L312: the hook tails the transcript "to compute real `tokensIn`, `tokensOut`, cache tokens, estimated `costUsd`". L490: "streams real token/cost updates from `transcript_path`". L366: "At 100%, automatically triggers a scoped `pause`".

**What is actually true.** Four problems, all checked. (1) https://code.claude.com/docs/en/sessions.md: "The entry format is internal to Claude Code and changes between versions, so scripts that parse these files directly can break on any release". (2) https://code.claude.com/docs/en/monitoring-usage.md: "An API response is persisted as one transcript entry per content block", each repeating the same usage. In this machine's own 2.1.358 session file, 143 assistant entries carried 42 unique message ids; a per-line sum gave 790,972 output tokens against 223,304 counted once per id, a factor of 3.5. (3) Subagent usage sits in separate files under `<session>/subagents/`; in the same session those files held most of the output tokens (about 91 percent in the verifier's measurement, 84 percent in the reviewer's; an upper-end case). (4) No entry has a cost field, so Signalbox would have to maintain a price table. https://code.claude.com/docs/en/agent-sdk/cost-tracking.md: "Don't bill end users or trigger financial decisions from these fields". Supported sources exist, each with a cost: OpenTelemetry `claude_code.api_request` events carry `cost_usd` but cannot be switched on from a repository's settings; the status line receives `cost.total_cost_usd` but is a single user setting; `--max-budget-usd` is print mode only.

**Consequence.** "Real" is the wrong word, and a breaker fed by this number can fire far too early or never.

**Recommended resolution.** Introduce a `CostSource` interface and store a provenance label with every figure (`otel`, `statusline`, `headless_result`, `transcript_estimate`, `none`); show it in the UI. Replace "real" with "estimated" in L312, L490 and the UI. If transcript parsing ships, treat it as a version-gated estimate: count usage once per assistant message id, include subagent files, detect unknown entry shapes and downgrade to `none` with a warning, and keep a per-model price table with an explicit unknown-model state. Spike an OTLP receiver in the daemon and compare its totals with the transcript estimate. The breaker states its source and refuses to auto-pause on `none`.

**Owner decision.** Primary cost source for Claude Code sessions: (a) an OpenTelemetry receiver in the daemon, enabled per developer, with the transcript estimate as a labelled fallback (needs a spike; cannot be enabled by `init-claude --repo`); (b) the transcript estimate only, labelled unsupported and version-gated; (c) a status-line script; (d) no cost for hook-only sessions in Milestone 2. Recommended: (a) as the target, built behind the interface so Milestone 2 can ship (b) if the spike slips. Also decide whether the breaker may auto-pause on an estimate (recommended: yes, labelled "estimated", and never on `none`).

### V2-01. No UI or CLI read API: the eight endpoints in section 4.2 cannot populate a view, load a diff, save policy or register a repo

Corrected. Sources: BE-01, FE-01.

**What the spec says.** Section 4.2 (L337-344) lists exactly eight endpoints; the last is an "SSE stream pushing incremental task, escalation, repo-audit, and metric deltas to the UI". Elsewhere the spec needs a diff "loaded on demand from local git worktree" (L424), a transcript "lazy-loaded and virtualized, with search" (L431), "Editable per-repo" policy (L437) and a way to "raise the cap or kill the task" (L366).

**What is actually true.** No endpoint returns current tasks, escalations, repos, freeze state or metrics. None serves the diff, timeline history or transcript. None saves policy, raises a budget cap, re-pins an escalation after "Review new commits", or registers a repository. Section 3 has no wire type for freeze state, header metrics, per-repo collector health or server metadata. Corrections: section 4.2 is titled "Harness-Agnostic Push + Blocking Gate" and never claims to be the whole contract, so this is an omission, not a contradiction; the Stop transition does have a path through `/tasks/upsert`; and whether the CLI goes through the daemon is a design choice. This finding is spec-internal; no external claim is involved.

**Consequence.** Every Milestone 1 view depends on these reads, so a plan that implements only the documented API cannot meet the Milestone 1 acceptance criteria.

**Recommended resolution.** Make "write and freeze the v1 HTTP contract" the first plan task: one route table (method, path, who may call it, milestone, request type, response type, error codes) plus JSON fixtures loaded by both Go and TypeScript tests. Start from: reads for a snapshot, tasks, one task, escalations, repos, daily metrics, control state, task timeline, task diff (pinned to a SHA and size-capped) and task transcript; operator writes for repo registration, repo policy, re-running the audit, re-pinning an escalation and raising a budget; ingest for tool-failure summaries; a meta endpoint. Add the missing wire types. Decide that the CLI calls the running daemon over HTTP, so the daemon stays the only database writer. List the UI states each view must handle.

**Owner decision.** None needed.

### V2-10. Task identity is undefined: watcher, hook and API cards cannot be merged, and Claude sessions do not map one-to-one to worktrees

Confirmed. Sources: DOM-01, CC-11.

**What the spec says.** L230: `id: string;` with no derivation rule. L310: SessionStart "Upserts an `AgentTaskCard`". L478: the watcher "automatically populates cards with live diff stats, branch/SHA". L342: control poll takes `?taskId=...`.

**What is actually true.** Three producers describe the same work with no natural key, so a worktree that also hosts a Claude session yields one card or two. Claude Code's identity model fits neither one card per session nor one per worktree. https://code.claude.com/docs/en/hooks.md: SessionStart `source` is "`"startup"`, `"resume"`, `"clear"`, `"compact"`, or `"fork"`", and "`cwd` follows Claude". `/clear` changes the session id; `/branch` and `--fork-session` create new ids; one session can be resumed in two terminals; subagent tool calls arrive under the parent session with an `agent_id`. A hook process knows a session id, not a task id, so it cannot use the control poll as specified. The schema cannot represent a watcher-only card: `agent`, `lastHeartbeatAt` and `branch` are required, a detached worktree has no branch, and git lists the main worktree first, so the default-branch checkout would become a task. The reviewers differ on whether the branch is part of the key; the argument for including it is the verifier's reasoning, not a tested fact.

**Consequence.** A worktree that hosts a session yields one card or two, and repository, branch and path captured once at SessionStart go stale. Keying on the worktree alone would merge successive pieces of work in a reused worktree into one card and distort "merged count" and "cost per merged task".

**Recommended resolution.** Make task identity the first decision record and the first schema task. With the recommended default: the server creates task ids; add a sessions table; every hook event sends its session id and cwd, and the daemon resolves repository, worktree and branch from that cwd on each event; hook callers poll control state by session id; the card is a read model joined from task, sessions, checks and escalations; `agent`, `lastHeartbeatAt` and `branch` become nullable and the card gains a source; `activeEscalationId` becomes a list or is derived; stale and offline apply only to cards with a session.

**Owner decision.** What is a task? (A) One card per registered repository, worktree and branch: collectors create it, Claude sessions attach to it, a detached worktree is keyed by the worktree alone, and an explicit task id from a launcher may override. (A2) As A but keyed by worktree only. (B) One card per agent session, with session-less worktrees listed separately. (C) The branch or pull request is the task. Recommended: (A). Also decide whether `/clear` continues the same card (recommended) and whether the default-branch worktree is shown only when a session is attached (recommended).

### V3-01. Stop fires once per turn, not once per task; the lifecycle has no transition table, no turn-start or session-end signal, and no producer for four stages

Corrected. Sources: CC-18, DOM-02, FE-07.

**What the spec says.** L315: Stop "transitions the task to `in_review` (if an open PR is detected) or `needs_you` (awaiting operator review/next instruction)". L323-328 install six events only. L105-112 define seven stages; L410 gives the board "Columns (5)".

**What is actually true.** In Claude Code, Stop fires at the end of every turn. https://code.claude.com/docs/en/hooks-guide: "`Stop` hooks fire whenever Claude finishes responding." https://code.claude.com/docs/en/hooks: Stop "Does not run if the stoppage occurred due to a user interrupt" and "API errors fire StopFailure instead of Stop." The installed hooks include no UserPromptSubmit, StopFailure, Interrupt or SessionEnd. Nothing produces `queued`, `done`, `failed` or `canceled` for a Claude Code session or a watcher-only card (a runner can set `stage` through `/tasks/upsert`, so "no producer" holds only for the primary harness and passive cards). `completedAt` is never set, and no action marks a card done. Correction: the Stop mapping changes the board stage, not the Inbox, which lists escalations only (L397).

**Consequence.** Every card moves to `needs_you` or `in_review` after its first turn and nothing moves it back to `working`. An interrupted or errored turn stays `working`. A closed session looks like an idle one. The Needs You column fills while the Inbox and header count stay empty, until the `idle_prompt` notification opens an escalation about 60 seconds later.

**Recommended resolution.** Write the lifecycle as one transition table (state, event, guard, next state, owner) and implement it as a single table-driven reducer in the daemon. Hooks report events and never set stages; pull-request state comes only from the GitHub poller. Add UserPromptSubmit, StopFailure, Interrupt and SessionEnd to the installed hooks; all four must return at once and fail open. Keep "turn in progress / idle / waiting on background work / no session" as a field separate from `stage`. Make stage-to-column a total mapping, give Done and stopped cards a retention window, and define the card for a worktree with no registered agent.

**Owner decision.** (1) Normal turn end: (a) never an Inbox item; the card shows "idle"; (b) an Inbox item at every Stop; (c) the card shows "idle" at once and an awaiting-input item opens only after about 60 seconds idle with no background work. Recommended: (c). In every option, stage `needs_you` should mean "at least one open escalation". (2) Terminal stages. Recommended: done = pull request merged or operator marks done; canceled = killed, pull request closed unmerged, or worktree removed; failed = runner-reported; `failed` and `canceled` render in the Done column with a badge. Alternatives: `failed` in Needs You, or a sixth column. (3) Unmanaged worktree cards. Recommended: on the board with a distinct harness value, nullable agent fields, `advisory_only` and read-only controls. Alternative: a separate list.

### V3-04. The git commands on L350 and L424 run programs named by the repository's own configuration and rewrite its index, and the daemon would run them outside the agents' sandbox

Confirmed. Source: SEC-05.

**What the spec says.** L350: "periodically run `git worktree list --porcelain`, `git rev-parse HEAD`, `git status --porcelain`, and `git diff --numstat <defaultBranch>...HEAD`". L424: a unified diff "loaded on demand from local git worktree".

**What is actually true.** Reproduced independently with git 2.56.1 in a repository whose local configuration an agent can write. Output file `review-scratch/v3/verify-git.out`: "1a. plain: git status --porcelain ... index REWRITTEN => EXECUTED: 1 clean; 1 fsmon; 1 hook-post-index-change;" and "1c. plain patch (drawer, L424): git diff main...HEAD => EXECUTED: 3 extdiff; 2 smudge;". Flags alone are not enough: with `--no-optional-locks -c core.fsmonitor=false -c core.hooksPath=/dev/null -c diff.external=`, status still ran a clean filter. Two further vectors also execute: a repo-local promisor remote with `core.sshCommand` makes `rev-parse`, `cat-file` and three-dot `diff` run a configured program unless `--no-lazy-fetch` is set; `log.showSignature` with `gpg.program` makes `git log` and `git show` run one. `git help git`: "it is not safe to run Git commands in a .git directory (or the working tree that surrounds it) when that .git directory itself comes from an untrusted source." Anthropic documents the same exposure (https://code.claude.com/docs/en/sandbox-reference). Apart from any attacker, plain status takes the index lock and can make the agent's own git commands fail.

**Consequence.** The daemon would run agent-controlled programs on every poll, with its own environment and database access and outside the PreToolUse gate. This blocks collector, hook-side git and diff work until the execution strategy is chosen.

**Recommended resolution.** Make one package the only place that may start git, and land it with its regression test before any collector, hook or diff code. Whatever option is chosen: argument arrays only; an allow-list of plumbing subcommands (no `status`, `log`, `show` or patch-form `diff` run in place); always `--no-pager --no-optional-locks --no-lazy-fetch -c core.fsmonitor=false -c core.hooksPath=/dev/null -c safe.bareRepository=explicit`; `--no-ext-diff --no-textconv --ignore-submodules=all` on diffs; a scrubbed environment with `GIT_TERMINAL_PROMPT=0`; a context deadline. The hook CLI uses the same package.

**Owner decision.** (A) A collector-owned shadow git directory per worktree (own configuration, private index, alternates to the real object store). Verified to run nothing and leave the real index untouched. Costs: more code, and different results where behaviour lives in repo-local settings. (B) Run in place with fixed flags plus per-driver overrides generated from the repository's config. Works when the keys are known; there is a race, and the key list must be maintained. (D) Run in place but never ask git to read working-tree content. Verified to run nothing; line counts and patches for uncommitted work must be computed in Go or left out. (C) Treat repository-local git configuration as trusted and say so; not recommended. Recommended: (A); (D) is the cheaper fallback if uncommitted line counts can wait.

### V3-13. SHA pinning does not say what is pinned, can be skipped by omitting a field, has no re-review step, and ignores stale checks

Confirmed. Sources: DOM-07, FE-02.

**What the spec says.** L17: an approval is "bound to the exact git `headSha` the operator reviewed". L267: `expectedHeadSha?: string; // server returns 409 if task headSha drifted` (optional). L406 offers "`Review new commits` if SHA drifted". L460 applies the 409 "whenever an `approve` or `merge_review` action targets an outdated commit SHA".

**What is actually true.** Three different SHAs share the mechanism: the SHA when the escalation opened (L218), the SHA the operator had on screen (L267), and the current head. As written: a client that omits the optional field is not checked; if the UI fills the field from live state at click time the server comparison is vacuous, yet the L492 test still passes; "Review new commits" has no endpoint or state behind it; the diff has no SHA parameter, so what was read may be a later HEAD or include uncommitted edits; `CheckProof.commitSha` is not part of the gate, so a pass recorded for an older commit counts; `task.headSha` is a polled or runner-reported value; L460 names `merge_review` as an action, which it is not; and for a `permission` card the reviewed object is one tool call on a usually dirty tree, which HEAD does not identify. An experiment confirmed that with uncommitted edits HEAD does not move and the three-dot diff is empty. A SHA-pinned merge exists in the tooling (`gh pr merge --help`: "--match-head-commit SHA").

**Consequence.** As written, the pin can be skipped or made vacuous, so an approval is not reliably bound to what the operator reviewed. The two reviewers propose different fixes, so a decision is needed before the wire contract is frozen in Milestone 1.

**Recommended resolution.** Put a pin table in the plan. permission: pin (session id, tool_use_id, hash of the tool input) and require HEAD equality only for calls that publish HEAD. merge_review: pin the pull-request head commit, build the evidence diff from that commit, flag uncommitted and unpushed work, and count a check only if its `commitSha` equals the pin. decision and blocked: no pin, never 409. In every design the server rejects a pinned action that omits the SHA (400), compares against a fresh read of the head at decision time, applies the same check to `override`, and records the SHA in the audit log. The diff endpoint takes and returns explicit base and head SHAs. No optimistic UI for approve, reject or override.

**Owner decision.** (A) The client holds the reviewed SHA and sends it; the server compares it with the current head; "Review new commits" reloads the range and updates the client's SHA. Less API surface. (B) A server-side re-review call re-pins the escalation and is audited: a stronger audit trail with more surface. (C) Keep the text as written; not recommended, because pinning then depends on each client. Recommended for V1: (A).

### V3-14. No event opens a `merge_review` for a real Claude Code session, and approving one has no defined effect

Confirmed. Source: DOM-08.

**What the spec says.** L315: Stop "transitions the task to `in_review` (if an open PR is detected) or `needs_you`". L340: `POST /api/v1/escalations` can "Open a structured escalation (`permission`, `decision`, `blocked`, `merge_review`)". L369: the simulator creates "a PR ready for merge review". L311 lists the gated calls and does not include a merge.

**What is actually true.** The hook table never opens a `merge_review`, and the GitHub poller (L351) is not said to open escalations. Only the API and the simulator create one. What approval does is also unstated: nothing merges, nothing waits on the answer, and the agent can run `gh pr merge` regardless. The drawer's action bar (L425) and an `approve` action without `escalationId` (L265-266) suggest a second path that is equally undefined. This finding is spec-internal; `gh pr merge --help` shows that a SHA-pinned merge ("--match-head-commit SHA") is available if Signalbox were to merge.

**Consequence.** The Merge Gate Guard (L406), the L491 acceptance test and "reviewer pass rate" (L388) have no trigger in real use and can pass against the simulator alone. Under rule 4 such a gate is at best observed, yet it carries rule 2. This blocks the Milestone 2 merge-gate work, not Milestone 1.

**Recommended resolution.** Record the decision before planning Milestone 2. Suggested default for the opener: the daemon opens one `merge_review` per task when its pull request is open, not a draft and pushed (pin = pull-request head) and re-pins on new commits; in local-only repos the operator opens it from the drawer. Label the gate in the UI by what actually backs it. Recognising merge commands at PreToolUse is heuristic (V3-11); real enforcement of merges is GitHub branch protection, which the Guardrails panel can only observe.

**Owner decision.** What does Approve on a `merge_review` do? (A) It records a verdict only, labelled advisory. (B) Signalbox runs `gh pr merge --match-head-commit <sha>` with the operator's credentials (enforced at merge time, but Signalbox becomes a GitHub writer). (C) Approval unblocks the agent's own merge command at PreToolUse for that SHA only (heuristic). Recommended for V1: A plus C; consider B later.

## 4. Important findings

There are 85, grouped by topic. Each gives the finding, an evidence pointer, the recommendation and the owner decision. An item with no "Owner decision" line needs none. "(corrected)" after the id means the verifier corrected a detail of the reviewer's claim.

| Topic | Items | Topic | Items |
|---|---|---|---|
| 4.1 Claude Code hooks | 6 | 4.9 Collectors | 6 |
| 4.2 Control and enforcement | 4 | 4.10 Policy | 9 |
| 4.3 Cost and transcript | 1 | 4.11 Simulator | 1 |
| 4.4 Security | 4 | 4.12 Frontend | 9 |
| 4.5 API | 7 | 4.13 Build and packaging | 6 |
| 4.6 Data model | 10 | 4.14 Testing | 7 |
| 4.7 Daemon runtime | 3 | 4.15 Process | 8 |
| 4.8 State machine | 1 | 4.16 Scope | 3 |

### 4.1 Claude Code hooks

#### V1-09 (corrected). Notification cannot carry or resolve a permission ask; the plan needs a resolution matrix and the PermissionRequest and AskUserQuestion channels
- **Finding.** L314 maps `idle_prompt` and `permission_prompt` notifications into escalations, while rule 1 promises every card "the exact ask" and one-click resolution. A Notification payload has only a message, an optional title and a type, and Notification hooks have no decision control, so Approve, Reject and Reply on such a card cannot reach the session. Channels that do exist: PreToolUse allow or deny, PreToolUse on `AskUserQuestion` (answer in `updatedInput`), and `PermissionRequest`. Rated important, not blocking, because the failure is a card whose buttons do nothing, not a call that runs unapproved.
- **Evidence.** Spec L15, L314, L405. https://code.claude.com/docs/en/hooks.md: "Notification hooks can't block or modify notifications."
- **Recommendation.** Add a resolution matrix (escalation kind x origin x harness -> what each action does and through which channel). Store `resolvable` and `resolutionChannel` on each escalation; show "answer in the terminal" on a card with no channel. Replace the `permission_prompt` mapping with a `PermissionRequest` handler. Map `AskUserQuestion` calls to `decision` cards. Keep Notification as an attention signal with no buttons, or drop it.
- **Owner decision.** (1) Which of Claude Code's own permission prompts reach the Inbox: (a) only prompts matching a relay policy, after the coexistence spike; (b) all of them; (c) none in Milestone 2. Recommended: (a) if the spike shows the terminal dialog stays usable while the hook waits, otherwise (c). (2) How a reply reaches an idle session: (A) it does not in V1; (B) the Stop hook waits and returns `decision: "block"` with the reply; (C) Signalbox resumes the session headlessly. Recommended: (A). (3) AskUserQuestion interception: always, or opt-in per repository (recommended).

#### V1-13. Six hook events are not enough: session end, API-error and interrupt endings, prompt submit, the batch stop point and permission request are missing
- **Finding.** All six events the spec names exist, but the specified behaviour needs more. Without `SessionEnd` a session that exits normally drifts to stale and offline, which reads as a fault. `StopFailure` and `Interrupt` cover turn endings that Stop does not. `UserPromptSubmit`, `PermissionRequest`, `PostToolBatch` and `SubagentStop` are needed by V1-04, V1-09 and V1-08. Repository, branch, commit, account identity, cost and CLI version are in no payload.
- **Evidence.** Spec L40, L364. https://code.claude.com/docs/en/hooks.md: "API errors fire StopFailure instead of Stop"; Interrupt "Requires Claude Code v2.1.335 or later"; "SessionEnd hooks have a default timeout of 1.5 seconds".
- **Recommendation.** Use one entrypoint, `signalbox hook`, that dispatches on the payload's `hook_event_name`. Milestone 2 event set: SessionStart, SessionEnd, UserPromptSubmit, PreToolUse, PermissionRequest (subject to V1-09), PostToolUse, PostToolUseFailure, PostToolBatch, Stop, StopFailure, Interrupt, SubagentStop, and PreSkillShellCommand where supported. The installer writes only events the detected CLI supports and prints what it skipped. Extend required test 2 to every installed event.

#### V1-14. Go's default failure exit code is 2, which Claude Code reads as "block": a panic or flag error in the hook denies the tool call or keeps Claude from stopping
- **Finding.** L332 sets the default failure policy to open, but an unrecovered Go panic exits with status 2, and so does a flag error under `flag.ExitOnError`. Claude Code treats exit 2 as a blocking error and shows stderr to the model. A nil-pointer bug on PreToolUse therefore blocks the call and puts a stack trace into the model's context; on Stop it keeps Claude from stopping. Exit 1 (`log.Fatal`) becomes a block once `onFailure: "block"` is set. The exit codes were reproduced locally.
- **Evidence.** Spec L34, L332. `go doc runtime`: "and then exits with exit code 2." https://code.claude.com/docs/en/hooks.md: exit 2 is "Blocking error. Your stderr is the reason".
- **Recommendation.** Wrap the hook entrypoint in a deferred `recover` that applies the explicit per-event failure policy. Parse flags with `flag.ContinueOnError`. Allow `os.Exit` in exactly one function that owns the exit-code table; ban `log.Fatal` in the hook path and enforce the ban with a test. Non-gating handlers exit 0 on every internal error.

#### V1-15. `DisallowUnknownFields` must not be applied to anything that originates in Claude Code
- **Finding.** L461 requires strict JSON decoding. If that rule reaches the hook's stdin payload, the hook-to-daemon envelope, transcript lines or telemetry bodies, the integration breaks on a CLI update, because Claude Code adds payload fields in point releases. The first unknown key would turn every hook call into an error: all gates off under fail-open, or every tool call blocked under closed mode. Native installs update themselves in the background.
- **Evidence.** Spec L40, L461, L511. https://code.claude.com/docs/en/setup.md: "Native installations automatically update in the background". `go doc encoding/json.Decoder.DisallowUnknownFields`.
- **Recommendation.** State two decoding policies. Strict: requests from Signalbox's own UI and CLI. Tolerant: anything that originates in Claude Code or carries another harness's tool data, with `tool_input` and `tool_response` kept as `json.RawMessage`. Decide explicitly which policy the runner ingest endpoints and the JSONL dropbox use (see V2-05).

#### V1-16. The hook is specified as a fat client; a thin hook with one daemon endpoint per event removes races, version skew and several round trips
- **Finding.** The spec has each hook process inspect git, worktree and transcript state, evaluate policy and print the decision. The policy inputs live in the daemon, so this means shipping them on every call or keeping a second copy of the policy code in a binary whose version can differ. Concurrent PostToolUse processes race on transcript offsets, and a gated call costs at least three requests. A thin hook posts the payload unchanged to one endpoint per event and prints the daemon's response.
- **Evidence.** Spec L40, L311, L312. https://code.claude.com/docs/en/hooks.md: "`PostToolUse` fires once per tool, which means it fires concurrently when Claude makes parallel tool calls." Local timing: a 9.9 MB hook-like Go binary starts in 1.83 ms.
- **Recommendation.** Specify `POST /api/v1/hooks/claude/{event}`: the request is Claude Code's payload verbatim plus the hook version; the response is hook output (possibly empty), with a marker for "pending". The daemon performs the freeze check, policy, escalation open and bounded wait in one request and reads transcripts itself. The hook links no database driver and no UI assets. Keep section 4.2's generic ingest endpoints for other harnesses.
- **Owner decision.** Hook architecture: (A) a thin command hook; (B) the fat hook as specified; (C) native HTTP hooks for every event except SessionStart. Recommended: (A). Option (C) needs a spike (loopback URL support is undocumented), removes the hook-side deadline and conflicts with a Unix-socket transport.

#### V1-19. "~5ms startup" is undefined and untested; the per-tool-call budget must be measured end to end on the real binary
- **Finding.** "~5ms startup" appears twice (L40, L305) with no acceptance criterion or benchmark. Every tool call pays twice for process start, package initialisation, any git subprocess, any transcript read and one HTTP round trip. Measured here, process start for a hook-like binary is about 1.8 ms and each git call adds about 1.8 to 2.4 ms, so a hook that runs two or more git commands does not fit in 5 ms. The cost with `modernc.org/sqlite` and the embedded UI linked was not measured.
- **Evidence.** Spec L40, L305, L310. Local timing, 300 runs each, Go 1.27.5: `git rev-parse HEAD` 1.83 ms; `git --no-optional-locks status --porcelain` 2.35 ms.
- **Recommendation.** Replace "~5ms" with a budget enforced by a benchmark on the built binary, with the daemon running and with it down. Measure package initialisation first; if it is material, keep the hook path free of store and UI imports or build a second small binary. Move git inspection into the daemon and mark heartbeat-only handlers `async`.
- **Owner decision.** Hook latency budget: (a) p95 of at most 30 ms for post-tool-use and 50 ms for an ungated pre-tool-use against a running daemon, and at most 20 ms plus a 100 ms connect timeout when the daemon is down, to confirm with the first benchmark; (b) keep 5 ms as a goal for process start only; (c) no budget. Recommended: (a).

### 4.2 Control and enforcement

#### V1-10. `kill`, `resume` and `reply` have no general hook mechanism; the `enforced_hook` driver defines only pause
- **Finding.** The control surface offers pause, resume, kill and reply (L342, L405, L419), but the `enforced_hook` driver (L357) describes only pause. A command hook cannot terminate the process, and L359 forbids signalling unregistered PIDs, so the only hook-backed kill is a sticky lock-out that leaves the process alive. Reply works while a call is pending at a gate and for `AskUserQuestion`; it has no proven path to an idle session, and resume after a stopped turn is the same problem. Candidate channels exist and each needs a spike.
- **Evidence.** Spec L342, L357, L359, L419. https://code.claude.com/docs/en/hooks-guide.md: "Command hooks communicate through stdout, stderr, and exit codes only."
- **Recommendation.** Write a capability matrix per action and session kind (interactive terminal, `claude -p`, background session, daemon-launched). Milestone 2 scope: pause and stop turn, lock-out labelled as such, reply only on a pending gate, and AskUserQuestion answering. Disable Kill, Resume and Reply in the UI when the session cannot honour them, and say why.
- **Owner decision.** (1) Meaning of Kill for a hook-only session: (a) lock-out, labelled "Locked out; process still running"; (b) also signal a PID the SessionStart hook registered, after a spike; (c) no Kill for hook-only sessions. Recommended: (a) for Milestone 2. (2) Reply scope for Milestone 2: pending gates and AskUserQuestion only (recommended), or add reply-to-idle after the spike.

#### V1-11. `enforcementMode: "enforced_hook"` is self-declared at SessionStart; hooks can be absent, partial or switched off with no signal, so the badge must be derived from evidence
- **Finding.** L310 sets `enforced_hook` when SessionStart fires, and nothing checks that hooks are still installed or firing. One SessionStart call proves only that one hook ran once. Hooks can stop without the daemon being told: `disableAllHooks`, managed `allowManagedHooksOnly`, `--bare`, an untrusted workspace, a settings file that failed to load, or a hot-reloaded edit. PreToolUse does not fire for skill-injected shell commands or `@` file mentions. A card the git watcher creates must not inherit an enforced badge.
- **Evidence.** Spec L18, L310. https://code.claude.com/docs/en/headless.md: "Hooks still don't run in bare mode when you pass them with `--settings`". https://code.claude.com/docs/en/hooks.md: "PreToolUse hooks don't fire for injected commands".
- **Recommendation.** Replace the declared enum with evidence held per session: which hook events have arrived, the time of the last PreToolUse, the fail mode and `onFailure` value the installer wrote, hook and CLI versions, and the latest `permission_mode`. Badge rules: "Enforced, last checked N s ago" only while PreToolUse calls arrive; "Observed only" for watcher-only cards; "Unverified" when activity is seen without PreToolUse calls. The server derives the mode. Add `signalbox doctor`. Document that governed headless runs must not use `--bare`.

#### V1-12. `control_commands` and `/control/poll` have no delivery semantics, and the `webhook` and `process_signal` drivers have no registration, signing, launcher or PID design
- **Finding.** The spec does not say whether a control poll reads standing state or dequeues; a GET that dequeues loses the directive when the response is lost. The `webhook` driver has no registration endpoint, key provisioning, replay window or loopback restriction. `process_signal` needs a daemon-managed PID, but neither the CLI nor the API has a launcher, and a PID supplied over the API is unsafe to signal. Milestone 2 nevertheless lists all four drivers as deliverables (L486).
- **Evidence.** Spec L295, L342, L358-359, L486. `go doc os.FindProcess`: "On Unix systems, FindProcess always succeeds". https://man7.org/linux/man-pages/man2/kill.2.html.
- **Recommendation.** Define the poll contract: `GET /control/poll?taskId=&after=<cursor>` returns standing state plus a list of commands with ids and has no side effects; `POST /control/commands/{id}/ack` records delivery; commands expire. If the other drivers are built later, signal only children the daemon itself started, and send webhooks only to literal loopback addresses with an HMAC signature and a replay window.
- **Owner decision.** Enforcement drivers in Milestone 2: (A) `enforced_hook` and `advisory_only` only, with `webhook` and `process_signal` kept as reserved enum values the server rejects; (B) add `process_signal` for processes the daemon launches, which adds a launcher subcommand; (C) all four as written. Recommended: (A). This changes the deliverable at L486.

#### V1-24. Emergency Stop interaction gaps: typing before stopping, a scope that needs a selection, kill and resume without confirmation rules, several entry points
- **Finding.** The gaps are internal to the spec. The fastest stop requires typing first: a fleet freeze "requires 1-line reason + confirm click" (L394). "Pause Selected Task / Agent" presupposes a selection. The action type allows a fleet kill that no UI offers. The drawer's Kill button and `Resume Fleet` have no confirmation rule. There are four entry points (header popover, drawer, command palette, `p` key) with no shared rule.
- **Evidence.** Spec L263-268, L382-383, L392-394, L419, L493. No external claim.
- **Recommendation.** Build one stop dialog used by all four entry points. Scope is pre-selected from context. Kill always confirms and names the target and what Kill means for that session. Resume confirms. Hide fleet and repository kill in V1 and reject them in the API, or specify them fully. The banner states coverage (which sessions have acknowledged the freeze), not a blanket "frozen".
- **Owner decision.** When is the reason for a freeze captured? (A) Freeze on click plus confirm, reason optional then and required before resume; (B) reason required before the freeze, as specified; (C) reason required, chosen from one-tap presets with optional free text. Recommended: (C), which keeps the audit requirement of L493 without a typing delay. Choose (A) for the fastest possible stop, and relax L268.

### 4.3 Cost and transcript

#### V1-17. Tailing the transcript by byte offset from concurrent, short-lived PostToolUse processes is racy and incomplete
- **Finding.** PostToolUse fires concurrently for parallel tool calls, so several processes read and advance one offset at once and, without a lock, double-count or skip. The file is written asynchronously and is not guaranteed to contain the final message at Stop time. PostToolUse runs only after a tool succeeds, so text-only turns and failed tools trigger no read. Offsets go stale when the file is replaced or moved, and a fork starts with the parent's history, which would be counted twice.
- **Evidence.** Spec L312, L315. https://code.claude.com/docs/en/hooks.md: "The transcript file is written asynchronously and may lag the in-memory conversation".
- **Recommendation.** Move all transcript reading into the daemon: one tailer per session that owns the offset, keyed by session id and file identity, with a recorded set of counted message ids as the fallback. The hook forwards only `session_id`, `transcript_path`, `agent_id` and, on SubagentStop, `agent_transcript_path`. Re-read shortly after Stop and SessionEnd. Read only usage fields unless transcript chunks are opted in.

### 4.4 Security

#### V1-20. LAN mode is underspecified and breaks browser assumptions: EventSource cannot send a bearer header, non-loopback HTTP is not a secure context, and token lifecycle and scopes are undefined
- **Finding.** The browser's EventSource cannot set request headers, so the bearer-header form cannot authenticate the stream. Over plain HTTP on a LAN address anyone on the network can read the token and every diff and transcript. `http://<LAN address>` is not a secure context, so `crypto.randomUUID()`, the obvious source for `idempotencyKey`, does not exist there. `/glance` is read-only only as a layout: the same token would authorise approve and kill unless scopes exist. Scope is inconsistent: `--lan` is in the V1 command line (L39) while bearer LAN access is a Milestone 3 deliverable (L500).
- **Evidence.** Spec L28, L39, L458, L500. https://html.spec.whatwg.org/multipage/server-sent-events.html: "dictionary EventSourceInit { boolean withCredentials = false; };". https://www.w3.org/TR/secure-contexts/.
- **Recommendation.** Defer `--lan` and `--bind` to Milestone 3 with their own spec. In V1 the flags are absent or rejected with a clear message, and remote access is documented as SSH forwarding or Tailscale Serve on top of the operator session. In every mode, mint idempotency keys with `crypto.getRandomValues`. When LAN mode is designed: a cookie session, only a hash of the token stored, rotation, and `view` and `control` scopes.
- **Owner decision.** Is LAN access in V1? (A) Defer `--lan` and `--bind` to Milestone 3; (B) ship cleartext LAN in Milestone 2 with a cookie session and view-only scope by default; (C) built-in TLS with a generated certificate. Recommended: (A).

#### V1-21. Redaction as specified is too broad, too narrow and incomplete: it can corrupt identifiers the control plane compares, misses token families and skips several outputs
- **Finding.** Too broad: an entropy heuristic over whole payloads sees 40-character commit SHAs and ids as candidates; if `headSha` is rewritten to a placeholder, SHA pinning compares two identical placeholders and passes for any commit. `sk-` as a bare substring occurs in "task-", "risk-" and "disk-". Too narrow: GitHub also issues `gho_`, `ghu_`, `ghs_` and `ghr_` tokens, and nothing covers JSON web tokens or credentials in URLs. Coverage: L461 names SQLite and SSE only; diffs, other HTTP responses, logs, panic traces and hook stderr are not covered. The SHA-corruption risk depends on how the entropy phrase is implemented.
- **Evidence.** Spec L296, L461. https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/about-authentication-to-github (token prefix table).
- **Recommendation.** Treat redaction as best-effort and say so; the primary control is minimisation. Make it field-aware: typed fields (SHAs, ids, enums, numbers, timestamps, paths) are validated by format and never filtered; free-text fields are filtered once at the ingest boundary. Route every sink through one redaction function. Use anchored token patterns with minimum lengths and match GitHub tokens by prefix family. The stream emits only rows already persisted.
- **Owner decision.** The "high-entropy env secrets" rule: (a) V1 uses an explicit, tested pattern list only and documents the limit; (b) define an entropy rule now with a measured false-positive rate. Recommended: (a).

#### V1-22. Security controls are in no milestone and section 8 names one security test; redaction and request middleware must exist before the first persisted byte
- **Finding.** Section 7 never schedules the redaction filter or the auth and request middleware, yet redaction is required before persistence and before SSE emission, both of which first happen in Milestone 1. The only security test section 8 names is the redaction filter on transcripts and events. Missing tests include the loopback-only bind, Host, Origin and Content-Type checks, path traversal and argument injection, body-size limits, and redaction on every sink. Token-shaped fixtures committed as literals conflict with AGENTS.md.
- **Evidence.** Spec L296, L461, L470-474, L483-487, L511. AGENTS.md L49: "Keep secrets out of prompts, logs, Git, task notes, and PRs."
- **Recommendation.** Sequence the redaction package and the request security middleware before store writes, SSE and any diff or transcript endpoint in Milestone 1. Add an API security suite in Milestone 1, before any state-changing endpoint ships. Assemble token-shaped fixtures at run time.

#### V1-23. Nothing authenticates the daemon to the hook or the browser: any local process can squat on port 4310
- **Finding.** The hook sends each tool call's name and input to whatever answers on `127.0.0.1:4310` and obeys the reply, including allow. Port 4310 is unprivileged, so any local user or process, the supervised agent included, can bind it before the daemon starts or after it stops. The squatter can collect tool inputs, answer allow to every gate, or return deny reasons, which Claude Code passes to the model. On a single-user machine under the cooperative threat model this is hardening, but the transport choice has to be made before the hook is built.
- **Evidence.** Spec L27, L39, L332. https://man7.org/linux/man-pages/man7/ip.7.html: "The port numbers below 1024 are called privileged ports".
- **Recommendation.** Connect hook to daemon over a Unix socket inside a 0700 directory; the hook checks the socket's owner. If TCP stays, authenticate the daemon with a shared secret from a 0600 file in a challenge-response. `serve` fails loudly when the port is taken, with no fallback. The hook treats daemon text as untrusted: cap its length, strip control characters and prefix it with a fixed label.

### 4.5 API

#### V2-02 (corrected). The event stream has no protocol: initial state, reconnect, slow readers, keep-alive, authentication and the browser connection cap are undefined
- **Finding.** The stream is specified in two phrases (L344, L34). The plan must decide how a browser gets current state on connect and reconnect, whether events are whole entities or patches, and what happens to a slow subscriber. EventSource gives up for good after any non-200 response and cannot send an `Authorization` header. Over HTTP/1.1 a browser holds at most six connections per host, so six open tabs would queue the POST behind the emergency stop. Two workable protocols were proposed; a full snapshot as the first event on every connect is the simpler one.
- **Evidence.** Spec L34, L344, L458. https://html.spec.whatwg.org/multipage/server-sent-events.html: "Once the user agent has failed the connection, it does not attempt to reconnect."
- **Recommendation.** `GET /api/v1/stream` sends a full `snapshot` first on every connect, then whole-entity events. Subscribe first and then build the snapshot. Coalesce heartbeat and spend updates to one per task per second. Send a comment line every 15 seconds. Give each subscriber a bounded buffer; on overflow close the response. Provide `GET /api/v1/snapshot` with the same payload for the CLI and tests.

#### V2-04 (corrected). Control actions: duplicate handling, required fields, actor and time, scope naming and outbound command delivery are undefined
- **Finding.** L459 asks only that actions be de-duplicated by `idempotencyKey`. Undefined: what a duplicate returns, what happens when a key is reused with a different body, how long keys live, and what stops two different keys resolving one escalation twice. `SwarmControlAction` mixes verdicts on an escalation with holds on a scope; `escalationId` is optional even for verdicts and `scope: 'agent'` conflicts with "task" at L311. A retried `POST /escalations` opens a second card. Correction: a retried heartbeat double-counts spend only if heartbeats carry increments, so the plan should state they are cumulative.
- **Evidence.** Spec L263-270, L295, L342, L459. Spec-internal; no external claim.
- **Recommendation.** Split the request into two shapes: resolve an escalation, and apply a hold. The server stamps the time and derives the actor. Process each action in one transaction: the same key with the same request hash replays the stored response; the same key with a different hash is rejected. A second resolution of a resolved escalation returns 409 with the existing resolution. Keep keys for a fixed period such as 24 hours. Give `control_commands` a sequence number, cursor polling and explicit acknowledgement.

#### V2-05. `DisallowUnknownFields` is not strict where it matters, and strict decoding of Claude Code payloads would turn each new upstream field into a failed hook
- **Finding.** On Go 1.27.5 the classic decoder with `DisallowUnknownFields` still accepted keys that differ only in letter case, duplicate keys (the last wins, so reject followed by approve decodes as approve) and trailing data. `encoding/json/v2`, standard from Go 1.27, rejected all of these. The rule also cannot apply to every sender: Claude Code payloads, third-party runners and a hook newer than the running daemon all need forward compatibility.
- **Evidence.** Spec L461. `go doc encoding/json.Unmarshal`: "preferring an exact match but also accepting a case-insensitive match". https://go.dev/doc/go1.27. Experiment: `review-scratch/v2/exp/jsonx/main.go`.
- **Recommendation.** One decoding policy per sender class in a single helper package. Operator endpoints: `encoding/json/v2` with unknown members rejected, a body size limit and a content-type check (needs the Go 1.27 floor). Claude Code payloads: tolerant. Runner ingest and JSONL: validate known fields, tolerate and count unknown ones. Every handler uses `http.MaxBytesReader`.
- **Owner decision.** L461 is a stated security requirement, so narrowing it is the owner's call. (a) A policy per sender: exact strictness for operator endpoints, tolerant for Claude Code payloads, tolerant with logging for runner ingest (recommended). (b) Keep unknown-field rejection on all of Signalbox's own endpoints including runner ingest and relax it only for Claude Code payloads.

#### V2-06. Only one error shape is defined, and the 409 rule names an action that does not exist, leaves the SHA optional and has no recovery call
- **Finding.** The only error shape in the spec is `{ error: "HEAD_SHA_MISMATCH", expected, actual }` with 409 (L460). That rule applies to "an `approve` or `merge_review` action", but `merge_review` is an escalation kind, not an action. `expectedHeadSha` is optional, the "current head" is whatever was last reported, and no call re-pins after "Review new commits". The merge-gate refusal has no status or code, and there is no general error envelope.
- **Evidence.** Spec L130, L265, L267, L406, L460, L491. Spec-internal; no external claim.
- **Recommendation.** Fix one envelope for every non-2xx JSON response and put it in the fixtures. Define a code table (invalid JSON, validation failed, unauthenticated, forbidden origin, not found, head SHA mismatch, escalation not open, merge gate blocked, scope frozen, payload too large, idempotency key reused, and others). On the approve path the server resolves HEAD itself with a short deadline and refuses if that fails. Add an audit-logged re-pin call (subject to V3-13).

#### V2-07. Paths supplied over the wire must never choose where the daemon runs git or reads files
- **Finding.** `worktreePath` and `localPath` are wire fields, and the spec defines no rule for the on-demand diff or transcript. If the diff handler ran git in the path stored on a card, any client able to upsert a task would choose the directory git runs in. On git 2.56.1 with default settings, `git status` in a planted bare repository executed the configured `core.fsmonitor` program; with `-c safe.bareRepository=explicit` git exited 128 and ran nothing. A client-supplied `transcript_path` would likewise become an arbitrary file read. This is reasoning from the spec plus a reproduced git behaviour, not a defect in built code.
- **Evidence.** Spec L146, L233, L424. `git help config` (safe.bareRepository). Experiment under `review-scratch/v2/exp/gitx`.
- **Recommendation.** The daemon runs git only in worktrees it enumerated itself for a repository the operator registered. A client-supplied `worktreePath` is a display hint that must equal an enumerated worktree or be dropped. Address everything by id; read files through `os.Root` rooted at the worktree. Pass `-c safe.bareRepository=explicit` on every daemon git call. Cap diff bytes and file counts.

#### V2-08. Tool-call approvals are pinned to `headSha`, which can move while the hook waits and says nothing about the pending call
- **Finding.** For a merge review HEAD is the right pin. For a PreToolUse gate the thing being approved is one pending tool call, which cannot change while the hook holds it, whereas HEAD can move for unrelated reasons (subagents, a second terminal). The approval then returns 409 while the hook keeps waiting, with no way out. HEAD also says nothing about uncommitted changes. Claude Code gives each call a `tool_use_id` that PostToolUse repeats, so the daemon can pin to the call and later show how it ended.
- **Evidence.** Spec L17, L218, L492. https://code.claude.com/docs/en/hooks.md: "PreToolUse hooks receive `tool_name`, `tool_input`, and `tool_use_id`."
- **Recommendation.** Add the session id, the tool-use id and a hash of the tool input to permission escalations and pin tool-call approvals to them. Keep `expectedHeadSha` mandatory for `merge_review`. Define what the waiting hook receives when its escalation is invalidated, expired or superseded.
- **Owner decision.** Rule 3 binds every code-affecting approval to the reviewed head, so this is the owner's call. (a) Pin tool-call approvals to the tool call, show "HEAD moved since this was asked" as information and accept the approval (recommended). (b) Keep rejecting with 409 when HEAD moves, and have the hook open a fresh escalation pinned to the new commit.

#### V2-09. Shared JSON fixtures alone cannot keep `api.ts` in step with the Go structs
- **Finding.** L99 says the types are "verified via shared JSON fixture contract tests so Go and TypeScript never drift". TypeScript types do not exist at run time, and a compile-time check fails too: with TypeScript 6.0.3 an imported JSON fixture's string fields are typed as plain `string`, so assigning it to an interface with a union-typed field is an error. A concrete trap: the classic Go encoder writes a nil slice as `null`, while the UI evaluates `conflictingTaskIds.length > 0`. TypeScript 7.x was not tested.
- **Evidence.** Spec L99, L415, L511. `go doc encoding/json.Marshal`: "a nil slice encodes as the null JSON value." Probe: `review-scratch/v2/exp/tsx/probe.ts` (error TS2322).
- **Recommendation.** Choose one mechanism: generate the TypeScript types from the Go domain package with a small in-repo generator and fail CI on drift, or keep hand-written types plus run-time guards exercised against every fixture. Either way: golden fixtures written by a Go test covering every enum member, a Go test that no array field is ever null, and exhaustive enum maps in the UI.

### 4.6 Data model

#### V2-11. One card type serves as ingest body, stored row and UI read model, so a runner can overwrite daemon-owned fields
- **Finding.** `POST /tasks/upsert` takes "a task card". The card mixes fields reported by the runner, derived by collectors and owned by the daemon (control state, health state, enforcement mode, budget cap). If the upsert body is the card, a runner can send `controlState: "running"` during a freeze, a passing check, a lower cost, or `enforcementMode: "enforced_hook"` for a runner that cannot be stopped. `TimelineEvent.taskId` is required, so a fleet freeze has nowhere to go.
- **Evidence.** Spec L99, L229-259, L276, L337. Spec-internal; no external claim.
- **Recommendation.** Three layers with separate fixtures: request types with only runner-writable fields plus a client key; stored rows; and `AgentTaskCard` as a read model assembled by the daemon. Document field ownership. Make `TimelineEvent.taskId` nullable and add a scope. Use nullable rather than optional for every server-to-UI field.

#### V2-12. The table list omits state the spec itself persists, and three listed tables have no columns
- **Finding.** L295 lists eight tables. State that sections 4 to 6 require has no home: freeze flags, idempotency keys, the session-to-task mapping with transcript offsets, JSONL inbox offsets, time-stamped spend and merge records, loop-detector state, operator settings, per-repo collector health and a schema version. `audit_log`, `transcript_chunks` and `control_commands` have no entity in section 3.2. "Partitioned by `repoId`" has no direct SQLite meaning. Lowered from blocking: the plan needs a schema-design task, not an owner decision.
- **Evidence.** Spec L295, L355, L394, L459. https://www.sqlite.org/wal.html. AGENTS.md L68.
- **Recommendation.** A schema-design task whose output is the DDL of migration 0001, including tables first used in Milestone 2, because the repository treats schema migrations as high-risk. Implement per-repo isolation as a mandatory repo id column and a store API whose query methods all take a repo scope. Keep one database file. Do not store derived values such as `conflictingTaskIds`.

#### V2-13. `repoId` has no derivation rule: the "org/repo" example collides, breaks URL paths and cannot name local-only repositories
- **Finding.** `repoId: string; // e.g. "org/repo"` implies the id comes from a remote. Two clones of one origin report the same remote URL, and a repository without a remote has nothing to derive from. An id containing a slash fails as a URL path segment unless percent-encoded. With `init-claude --global`, hooks run in repositories Signalbox does not know, and the spec does not say whether that registers them. Rule 5 depends on this key being stable and unique.
- **Evidence.** Spec L19, L144, L310. Experiments with git 2.56.1 and `ServeMux` under `review-scratch/v2/exp/` (`gitx`, `muxx`). `gh pr list --help`.
- **Recommendation.** Make the repo key an opaque, stable id created at registration; keep "org/repo" as a display attribute. The identity key is the canonical absolute git common directory; refuse duplicates. Add a GitHub identity used only by the poller. `init-claude --repo` registers the repository it is run in.
- **Owner decision.** What happens to hook events from an unregistered repository? (A) Ignore them: exit 0, no gating, nothing stored except one "unregistered activity" hint (recommended). (B) Register automatically on the first event.

#### V2-14. Identifier, timestamp, money and token formats are unspecified
- **Finding.** Every `id` is a bare string, timestamps are strings with no format or zone, and money is a floating-point `number`. Summing floating-point spend and comparing against the 80% and 100% thresholds gives edge errors. Only `tokensIn` and `tokensOut` exist although the hook computes cache tokens. With the chosen driver, a `time.Time` bound without configuration is stored in Go's default text form, which neither sorts nor parses back reliably.
- **Evidence.** Spec L149-150, L230, L253-256, L312. https://pkg.go.dev/modernc.org/sqlite (`_time_format`). `go doc uuid.NewV7`.
- **Recommendation.** Add a "wire conventions" section to the API contract: opaque ids with a short type prefix; RFC 3339 UTC on the wire and integer Unix milliseconds in storage; money as integer micro-USD; four token classes; server time in the snapshot and keep-alives. Never pass `time.Time` to the driver.

#### V2-15. The Cost & Throughput Strip and the economics table ship in Milestone 1 without source data, definitions or a way to show "unknown"
- **Finding.** The model cannot produce the strip's figures. There is no merged state or merge time, "time to merge" has no defined start, `costUsd` is cumulative per task, "today" has no timezone, and "vs. daily cap" has no meaning under All Repos because caps are per repository and may be null. Milestone 1 is read-only, so reviewer pass rate has no events, and real cost capture is Milestone 2. `costUsd` is not nullable, so an unmanaged worktree would render "$0.00".
- **Evidence.** Spec L105-112, L246, L255, L388, L436, L474, L485. Spec-internal; no external claim.
- **Recommendation.** Write one table of metric definitions (name, formula, source rows, window, display when absent) before building the strip. Make every figure nullable; render a dash with an explanation, never 0. Record merges and time-stamped spend events in migration 0001.
- **Owner decision.** Scope of the strip in Milestone 1: (A) ship it with what Milestone 1 can source and explicit "unknown" cells, with the simulator supplying all five figures (recommended); (B) all five figures fed only by the simulator; (C) move the strip and economics table to Milestone 2. In every case define "merged", the start of "time to merge", the day boundary and what "vs. daily cap" shows under All Repos (see V3-18).

#### V2-16. WAL and foreign keys are not a one-off statement: pragmas are per connection, and the writer, pool and busy-handling model is unspecified
- **Finding.** WAL mode persists in the file, but `foreign_keys` is a per-connection setting that is off by default, and Go's `database/sql` opens connections on demand, so one start-up statement covers a single pooled connection. Also unspecified: busy handling, the single-writer model, pool size, durability, the DSN form, and network filesystems, where WAL does not work although the spec targets WSL2 and remote devboxes. WAL on a WSL2 path under /mnt/c and the driver's run-time behaviour were not verified.
- **Evidence.** Spec L294. https://www.sqlite.org/foreignkeys.html: "must be enabled separately for each database connection." https://www.sqlite.org/wal.html.
- **Recommendation.** Two database handles over one file: a single-connection writer with per-connection pragmas and immediate transaction locking, and a small bounded reader pool. At start-up assert WAL and foreign keys on every handle and run a write-and-checkpoint self-check. Tests use a file under the test's temporary directory, not `:memory:`. Record the `synchronous` choice.

#### V2-17. Migration mechanism, backup, corruption handling, retention, simulator data isolation and their tests are unspecified
- **Finding.** The spec's only words are "SQLite WAL persistence & migrations" (L54), and section 8 tests none of it. Undefined: where the version is recorded, what an older binary does with a newer database, backup before migration, corruption at start-up, retention, and whether `--simulate` writes into the operator's real database. SQLite alters tables in place only for a few operations; anything else is a rebuild that ends by removing the old table, which this repository lists as a protected operation.
- **Evidence.** Spec L54, L369. https://www.sqlite.org/lang_altertable.html. https://www.sqlite.org/lang_vacuum.html. AGENTS.md L33, L51, L68.
- **Recommendation.** Plan the migration runner and its tests in Milestone 1, before any table exists: numbered, forward-only SQL files, each applied in one transaction; refuse to start when the stored version is higher than the binary knows; write a consistent copy with `VACUUM INTO` before migrating a non-empty database; run `PRAGMA quick_check` at start-up. Defaults unless the owner objects: `--simulate` uses a separate throwaway database; transcript chunks kept 7 days, timeline events 90 days, the audit log never deleted automatically.

#### V2-18. Audit log: actor and time come from the client, and "append-only" has no mechanism
- **Finding.** `actor` and `timestamp` come from the request body, so the audit record holds whatever the caller typed. "Append-only" is a label: SQLite enforces nothing without triggers. Reproduced on SQLite 3.54.1: aborting triggers block updates and deletes, but `INSERT OR REPLACE` silently replaced an audit row while `recursive_triggers` was off, which is the default. Any process with the user's file access can still edit the database file, so triggers protect against application bugs, not tampering. Refusals, system actions and policy edits are not listed as audited.
- **Evidence.** Spec L269-270, L295, L493. https://www.sqlite.org/lang_conflict.html. Run: `review-scratch/v2/exp/audit.sql`.
- **Recommendation.** The server sets the actor and the time. Add aborting update and delete triggers, turn `recursive_triggers` on for every connection, and never use REPLACE on that table. Record what was decided on (escalation id, pinned SHA, check set, option id, idempotency key, result code). Audit refusals, system actions and policy edits. State in the documentation that the log is not tamper-evident.

#### V2-19 (corrected). Data at rest: file modes and the storage of the LAN token and GitHub token are unspecified
- **Finding.** The database will hold transcript chunks, tool inputs and the audit log, but the spec gives no file modes and does not say where the LAN bearer token or the optional GitHub token live. This is a gap, not a contradiction with L296, which is about redacting ingested payloads. SQLite's documented default creation mode is 0644, confirmed with the 3.54.1 command-line tool under umask 022. On a shared devbox those files would be readable by other local users. The Go driver's run-time behaviour was not tested.
- **Evidence.** Spec L28, L296, L351, L458. https://www.sqlite.org/compile.html (SQLITE_DEFAULT_FILE_PERMISSIONS): "the default is 0644".
- **Recommendation.** Create the data directory 0700 and the database file 0600 before opening it; refuse to start if the directory is accessible to group or others. Store only a hash of the LAN token. Take GitHub credentials from `gh`'s own store or an environment variable, never from the database. Build the DSN from constants. Set a default retention period and provide a purge command.

#### V2-20. Escalation and action types lack fields the Inbox must show or send
- **Finding.** The Inbox row shows six badges against four escalation kinds, with no discriminator. Buttons come from `escalation.options`, each with an `id`, but `SwarmControlAction` has no option id. The budget card must let the operator "raise the cap or kill the task", but options allow only approve, reject or reply. A `permission` escalation has no field for the tool name and full tool input, so the tail of a long command can go unseen. The UI is required to re-implement the Go merge-gate evaluator.
- **Evidence.** Spec L15, L126-130, L199-205, L261-271, L366, L400, L405-406. Spec-internal; no external claim.
- **Recommendation.** Extend the wire contract before Milestone 2 UI work: a reason on the escalation; a request object for permission asks with tool name, complete redacted input and cwd; a gate object with an eligible flag and a list of blockers, computed by the server; an option id on the resolve action; a typed raise-cap action. Always prefix the canonical verb ("Approve: <label>") and take danger styling from the server-computed risk level.

### 4.7 Daemon runtime

#### V2-22. Process model undefined: how hook and CLI find the daemon, single instance, port conflict, data directory, version skew, logging
- **Finding.** One binary acts as daemon, CLI and hook, but the spec does not say how they find each other. The port is configurable while the hook assumes `127.0.0.1:4310` and the generated commands carry no address, so with any other port every hook fails open silently. Nothing prevents two `serve` processes sharing one database. Behaviour when the port is taken, the data directory layout, logging, signals and exit codes are unspecified.
- **Evidence.** Spec L26, L39, L323, L332, L347. https://code.claude.com/docs/en/hooks.md: "A policy hook with a wrong path or a crashing script then lets everything through."
- **Recommendation.** Add a process-model design note. Data directory `~/.signalbox/`, mode 0700, with a lock file held with `flock` and a runtime file (pid, address, start time, version). Hook and CLI resolve the address in one shared function: flag, environment variable, runtime file, default. If the port is in use, exit non-zero and name the port. A meta endpoint returns version and API revision. V1 runs in the foreground, and the hook never starts the daemon.

#### V2-23. HTTP server timeouts, request limits and shutdown order are unspecified, and the usual defaults break long-polls and streams
- **Finding.** Verified on Go 1.27.5: a global write timeout ends every long-poll and stream (a 1 s timeout cut a 1.5 s response), and `Server.Shutdown` waits for open streams unless the base context is cancelled first. `timeoutSec` on the wait endpoint is client-supplied with no clamp, waits and streams have no cap, and there is no body size limit. Panic recovery is specified for watchers but not for HTTP handlers or the broker.
- **Evidence.** Spec L34, L341. `go doc net/http.Server.Shutdown`: "then waiting indefinitely for connections to return to idle". Experiment: `review-scratch/v2/exp/srvx/main.go`.
- **Recommendation.** A header-read timeout and idle timeout globally; per-request write deadlines through `http.ResponseController`, cleared for the stream and wait handlers; `http.MaxBytesReader` on every body; `timeoutSec` clamped below the hook timeout; one waiter per escalation. Define the shutdown order (stop accepting, cancel the base context, stop collectors, finish writes, checkpoint, close). Consider an emergency stop from the terminal too.

#### V2-24. A context deadline is not enough control over git and gh subprocesses
- **Finding.** `CommandContext` kills only the direct child and leaves `WaitDelay` unset, so a hung credential helper, ssh or pager can keep a watcher goroutine stuck past its deadline, and the per-repo isolation promised at L462 then fails quietly. Output is unbounded unless capped. With a nil `Env` the child inherits the daemon's whole environment, including any GitHub token. gh checks for a new version every 24 hours, can prompt, and sends pseudonymous telemetry unless disabled.
- **Evidence.** Spec L34, L462. `go doc os/exec.Cmd.WaitDelay`. `gh help environment`. https://docs.github.com/en/github-cli/github-cli/github-cli-telemetry.
- **Recommendation.** One internal wrapper for every subprocess: a context deadline, a `WaitDelay` of about 2 s, its own process group killed as a group, stdin from the null device, capped output, and an allow-listed environment (`GIT_TERMINAL_PROMPT=0`, `GIT_OPTIONAL_LOCKS=0`, `GH_PROMPT_DISABLED=1`, `GH_NO_UPDATE_NOTIFIER=1`, `GH_TELEMETRY=false`). One git process per repository at a time, with back-off on repeated failure.

### 4.8 State machine

#### V3-02. The escalation model mixes kind, health state and stage; one task can have several open escalations, and some escalations belong to a repo
- **Finding.** L397 files `blocked` (an escalation kind) with `loop_suspected` and `budget_exceeded` (health states) as if all three were kinds. L400 lists six badges for four kinds, and `Escalation` has no field that tells a CI failure from a stuck loop from a budget cap. `activeEscalationId` holds one id, but a task can have several open escalations at once. `Escalation.taskId` is required although a repo daily-budget breach is not about one task. Nothing states who sets `urgency` or `riskLevel` for hook-opened cards.
- **Evidence.** Spec L209, L250, L397, L400, L494. https://code.claude.com/docs/en/hooks: "When an event fires, its matching hooks run in parallel."
- **Recommendation.** Add `Escalation.reason` and derive badges from it; derive Inbox sections from `kind` alone. Replace `activeEscalationId` with a list of open escalation ids. Allow a repo-scoped escalation. Write the urgency and risk-level derivation as a table. Use L366's wording in the L494 acceptance test.

### 4.9 Collectors

#### V3-05. Branch names and paths reach git and gh as arguments without an option terminator, and unquoted parsing lets file names evade glob matching
- **Finding.** L350 interpolates `<defaultBranch>` into `git diff --numstat <defaultBranch>...HEAD`. Reproduced: a value of `--output=<path>` made git exit 0 and create a file at that path, and `--end-of-options` stopped it. The input is not only operator configuration: `branch` arrives through `/tasks/upsert`, and an agent can create a ref whose short name begins with a dash through `git update-ref`. Without `-z`, git wraps unusual file names in quotes, so a naive parser hands the quoted form to the `protectedGlobs` matcher and the match fails.
- **Evidence.** Spec L350-351. `git help cli`: "You can use --end-of-options for this". Output: `review-scratch/v3/verify-git.out` (sections 2a-2c, 3b).
- **Recommendation.** In the git package: `--end-of-options` before every revision, `--` before every path, `-z` output everywhere, `--literal-pathspecs`. Validate branch names with `git check-ref-format --branch`, resolve them to object ids once, and pass only ids onward. For gh: `--flag=value` form, `-R owner/repo` from the registered repository, and integer pull-request numbers.

#### V3-06 (corrected). The L350 command set has no line counts for uncommitted work and breaks on untracked directories, renames, quoted names, a missing base ref, shallow clones and non-branch worktrees
- **Finding.** `git diff --numstat <defaultBranch>...HEAD` reports commits only: with the same file edited but not committed in two worktrees it printed nothing in both. Correction: `git status --porcelain` is also on L350 and does list uncommitted paths, so overlap detection can work from it. What no listed command provides is insertions and deletions for uncommitted work, so "live diff stats" (L478) read zero for an agent that has not committed. A missing default branch and a shallow clone are both fatal, and the worktree list contains detached, bare and prunable entries.
- **Evidence.** Spec L232, L350, L478. `git help diff`: "git diff A...B is equivalent to git diff $(git merge-base A B) B." Output: `review-scratch/v3/verify-git.out` (sections 3a-3h).
- **Recommendation.** Specify the command set behind the git package of V3-04: the worktree list with `--porcelain -z` once per repo (skip bare and prunable, record detached, make `branch` nullable); a changed-and-untracked path set per worktree; statistics against the merge base that include uncommitted work and are labelled as such; the base resolved as `refs/remotes/origin/<default>`, then `refs/heads/<default>`, otherwise "unknown". Never fetch.

#### V3-07 (corrected). "Overlap", "lock" and "claim" are used as one thing, and none is defined
- **Finding.** L350 calls overlapping edits "lock conflict detection", L311 gates on "files locked by another active worktree", and L257 has `claimedPaths`. There is no lock entity or table, no acquire or release, and no definition of "active". The heartbeat on L312 carries "touched paths" while the endpoint on L338 lists no such field. If PreToolUse blocks every edit to a file another worktree has changed, branches that both touch a lockfile or changelog would open permission cards constantly.
- **Evidence.** Spec L257, L295, L311-312, L338, L350. No external claim.
- **Recommendation.** Define for V1: tasks A and B conflict when they share a repo, both are non-terminal, neither is the default-branch worktree, and their changed-path sets intersect, minus a per-repo ignore list that defaults to common lockfiles. Emit `lock_conflict` once per change of the intersecting set. Treat `claimedPaths` as explicit claims only and defer them with the V2 lock board.
- **Owner decision.** Should PreToolUse block an edit to a file another worktree has changed? (A) Warn only in V1: timeline event and badge, no card (recommended). (B) Block and open a permission card, as L311 says. (C) A per-repo setting, default warn.

#### V3-08. Collector cadence and budgets are unspecified, and the GitHub poller spends the operator's own rate limit
- **Finding.** "Periodically run" (L350) has no interval, concurrency bound or backoff, and means three to four git processes per worktree per tick. Git documents that status can be very slow in large worktrees. The poller uses the operator's `gh` login, so its requests draw on the same personal limit as the operator and every agent using that login.
- **Evidence.** Spec L350-351. https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api: "All of these requests count towards your personal rate limit of 5,000 requests per hour."
- **Recommendation.** Configuration with defaults. Git: a 5-second tick for worktrees with a live session or recent change and 30 to 60 seconds otherwise; one run in flight per worktree; hook events trigger an immediate targeted refresh. GitHub: one query per repo per tick (default 60 seconds), audit queries every 15 to 60 minutes, stop polling below a reserve, honour retry-after.

#### V3-09 (corrected). Parts of `mergeQueueAudit` depend on the operator's permission level, and a 404 or an empty list would read as safe
- **Finding.** What the poller can read depends on the token: the branch-protection endpoint needs Administration read, and ruleset `bypass_actors` are returned only with write access. Correction: an operator who administers the repository can read most of this. What holds for everyone: GitHub may answer 404 instead of 403, so a 404 must not become `hasBranchProtection: false`; `ungatedBotsDetected: string[]` and `personalLoginMergesDetected: boolean` cannot express "unknown", so an unreadable repo would display as clean, against rule 4. Not checked against a live repository.
- **Evidence.** Spec L152-159, L351. https://docs.github.com/en/rest/branches/branch-protection. https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api: "GitHub returns a `404 Not Found` response instead of a `403 Forbidden` response for some private resources".
- **Recommendation.** Model every audit field as {value: true|false|null, source, checkedAt, reason} and render null as amber "unknown (insufficient permission)". Probe capabilities when a repo is registered. Use Get a branch, rules for a branch, and GraphQL for the merge queue.
- **Owner decision.** (A) Redefine `ungatedBotsDetected` as observed history: pull requests merged in the last N days whose author or merger is a bot, with bypass actors shown only when the API returns them (recommended). (B) Keep the permission-based claim and show "unknown" unless the token has admin rights.

#### V3-10 (corrected). The JSONL dropbox is one sentence: no envelope, no task registration, no tailing rules, and no file-safety rules for a second ingestion path
- **Finding.** L347 lets any script append event lines. There is no envelope, no task-registration event, and no rule for a stored offset, a half-written last line, truncation or rotation. The channel is one-way, so such tasks can only be advisory. Safety gaps: no file modes; a FIFO in the inbox blocks a reader; a symbolic link makes the watcher read another file; `bufio.Scanner` stops for good at a line over 64 KiB. Go's standard library has no file-watching package, so "watch" means polling or a new dependency. Correction: loopback HTTP has no authentication in the spec either, so the dropbox bypasses nothing today.
- **Evidence.** Spec L347. `go doc bufio.Scanner`: "Scanning stops unrecoverably at EOF, the first I/O error, or a token too large". https://man7.org/linux/man-pages/man7/fifo.7.html.
- **Recommendation.** Specify an envelope {v, id, type, taskId, repoId, at, data} and de-duplicate on `id`. Persist (path, device and inode, offset); consume only up to the last newline; poll with stat. Directories 0700; open through `os.Root` with O_NOFOLLOW and O_NONBLOCK; regular files only. Route events through the same services as HTTP, force such tasks to `advisory_only`, and never let an inbox event resolve an escalation or carry a control action.

### 4.10 Policy

#### V3-03 (corrected). Stale and offline detection cannot work as written: the engine runs only when a heartbeat arrives, and Claude Code has no periodic event
- **Finding.** Section 4.6 runs "on every heartbeat and check update" (L363), but its first rule fires on the absence of heartbeats, so a silent task never triggers the evaluation that would mark it stale. Heartbeats come only from PostToolUse, so normal silences look like failure: a turn has ended, one tool call runs for twenty minutes, or the gate holds a call for up to 300 seconds, which equals the stale default. `healthState` holds one value although conditions co-occur, and the thresholds have no home in any entity.
- **Evidence.** Spec L312, L341, L363-364. https://code.claude.com/docs/en/hooks: "Events fall into three cadences" (no periodic event).
- **Recommendation.** Evaluate time-based rules on a scheduler tick (every 10 to 15 seconds) with an injected clock. Count every hook event and an attached long-poll as liveness. Apply stale and offline only while a turn is in progress and nothing waits on the operator. Suppress both after daemon start until the first event. Store health as flags with a derived primary value. Put thresholds in a settings table with a per-repo override.

#### V3-11 (corrected). The risk gate sees tool inputs only: path rules are enforceable for file tools, heuristic for shell commands, and some routes never reach PreToolUse
- **Finding.** For `Write` and `Edit` the target path is in the input and always absolute, so path rules can be enforced before the write. For `Bash` the hook sees a command string: recognising `git push` or a migration from text is evaded by an alias, a script, `sh -c`, another tool or an MCP server. Shell commands injected while a skill loads do not fire PreToolUse at all. Under rule 4, "writes to `protectedGlobs`" is an enforced guardrail only for file tools. Correction: under the spec's `*` matcher a hook's `allow` does apply to Monitor, so the policy needs a Monitor row.
- **Evidence.** Spec L18, L311, L324. https://code.claude.com/docs/en/debug-your-config: "A Bash or PowerShell permission rule can miss the same command written another way, so it isn't a security boundary."
- **Recommendation.** Write the policy as a table with one row per tool family and a column that says "enforced before execution", "heuristic before execution" or "observed after execution"; drive the UI label from it. Bash and Monitor: a documented, tested pattern list labelled heuristic, plus detection by the git watcher. Add default rows for MCP tools, `Agent`, `NotebookEdit` and web tools. Ungated calls return no decision rather than `allow`.
- **Owner decision.** May `init-claude` also write native Claude Code permission rules for the protected globs, which Claude Code enforces even when the hook or daemon is down? (a) No, hooks only (recommended). (b) Yes, behind an opt-in flag for strict repositories.

#### V3-12 (corrected). Loop detection misses denied calls, does not define "identical" or "consecutive", and its $2 rule misfires on uncommitted or read-only work
- **Finding.** PostToolUseFailure does not fire for calls rejected before execution, including permission denials, so the likeliest loop in this product, Claude retrying a call Signalbox keeps denying, never reaches that handler. "Identical" is undefined and the error text is documented as not a stable format. The spend rule depends on "diff change", which does not move while an agent edits the same uncommitted files, and research or plan-mode sessions spend with no diff by design. Nothing de-duplicates the escalation or clears `loop_suspected`. Correction: cancelling a running tool does not fire PostToolUseFailure at all.
- **Evidence.** Spec L313, L365. https://code.claude.com/docs/en/hooks: "This event doesn't fire for tool calls rejected before execution: an unknown tool name, input that fails schema or tool-specific validation, or a permission denial."
- **Recommendation.** Fingerprint a failure as session id, agent id, tool name, a hash of the normalised input, and the exit code; ignore events where `is_interrupt` is true. Count Signalbox's own denials in the same detector. "Consecutive" is per session and agent with defined resets. Base the spend rule on no change in a working-tree fingerprint and exempt plan mode. Keep one open loop escalation per task per episode.
- **Owner decision.** (A) Detection flags the task and opens one card but does not pause (recommended). (B) Detection also pauses the task. Also confirm the defaults: 3 failures; a spend threshold above $2 (for example $5); both as per-repo settings.

#### V3-15 (corrected). `CheckProof.required` has no source, `requireCiForMerge` is never used, and `missing` stands for four different states
- **Finding.** The gate disables Approve "if any `required` check is `fail`, `running`, or `missing`" (L406). A repo with no CI has no required rows, so Approve is enabled. That is a warned pass rather than a silent one, but it leaves rule 2 unmet, and `requireCiForMerge` appears in no rule. No source is given for `required`. `missing` covers GitHub unreachable, no CI configured, a required check not yet reported, and no pull request. Corrections: `gh pr checks` exits 1 both when checks fail and when none exist, and gh's JSON has no `isRequired` field.
- **Evidence.** Spec L151, L187-197, L406, L491. `gh pr checks --help` (gh 2.106.0). https://docs.github.com/en/graphql/reference/checks: "`isRequired` (Boolean!)".
- **Recommendation.** Add `CheckProof.source` (github, runner, signalbox) and a status `unknown` distinct from `missing`. Evaluate the gate on the pinned SHA. Required set = GitHub `isRequired` plus a per-repo `requiredChecks` list. When `requireCiForMerge` is true and no trusted required check exists, synthesize a required "CI present" row with status missing. Write the state mapping table. Enforce the gate in the API as well as the UI.
- **Owner decision.** (1) May runner-reported checks satisfy the merge gate? Recommended: no by default, shown as self-reported, with a per-repo opt-in. (2) With `requireCiForMerge` false, is missing CI (A) an amber warning with Approve enabled (recommended), or (B) still blocking?

#### V3-16. The evidence the gate evaluates (checks, head SHA, cost) is reported by the agent being judged, and gh infers the repository from a directory the agent controls
- **Finding.** "Proof Before Green Light" is evaluated over `CheckProof` rows a runner pushes about itself, with a nullable `commitSha`. `headSha` arrives in heartbeats, so a runner that keeps sending the old value defeats the invalidation promised on L17. The GitHub poller trusts whichever repository `gh` infers from the working directory, and an agent can change the remotes. The overlapping remedies are recorded in V3-13, V3-14 and V3-15.
- **Evidence.** Spec L16-17, L193, L338-339. `gh api --help`: placeholders "will get replaced with values from the repository of the current directory".
- **Recommendation.** Treat runner-supplied values as claims. The daemon reads HEAD itself for any pinned decision and uses the runner-reported `headSha` for display only. Pin owner, repo and host at registration and pass `-R` to every gh call. Label spend as estimated wherever a cap is shown.

#### V3-17. Budget breaker: "raise the cap" has no action or endpoint, and cap precedence, day boundary, scope and resume rules are missing
- **Finding.** At 100% the engine opens an escalation "allowing the operator to either raise the cap or kill the task" (L366), but no action, option or endpoint can raise a cap. Two caps exist, repo `taskBudgetUsd` and task `budgetCapUsd`, with no precedence. For `dailyBudgetUsd` the day boundary, the set of tasks paused and release at rollover are unstated. A budget pause and an operator pause on one task are indistinguishable, so raising the cap could release an operator's pause. The deny reason is always "Paused by operator via Signalbox", even for a budget stop.
- **Evidence.** Spec L149-150, L202, L256, L265, L311, L366. No external claim.
- **Recommendation.** Model pauses as holds {scope, reason, by, at, note}: a task is paused while any hold applies, and each actor removes only its own. Add audited endpoints to change repo policy and a task's cap. Let an escalation option carry a control effect. Effective cap = the task cap if set, otherwise the repo task cap. Record spend as time-stamped deltas in integer micro-dollars. The deny reason states the hold reason.
- **Owner decision.** (1) Day boundary: midnight in a configured time zone that defaults to the daemon host's zone (recommended), or UTC. (2) A repo daily breach pauses all non-terminal tasks in that repo (recommended) or only the task that crossed the line. (3) At rollover the hold is released automatically (recommended) or needs operator action. (4) A budget card offers explicit "Raise to..." and "Kill" options (recommended), or Approve raises the cap by a default increment.

#### V3-18. Economics metrics have no formulas or stored facts, and Milestone 1 ships them before their inputs exist
- **Finding.** Undefined: whether "merged" is a GitHub merge or a local one, where time-to-merge starts, the numerator of cost per merged task, the denominator of pass rate, what "daily cap" means in a global header, and when "today" starts. Spend per day needs time-stamped deltas, and no table holds merges or spend. Milestone 1 delivers the strip while cost ingestion and escalation resolution arrive in Milestone 2.
- **Evidence.** Spec L388, L436, L474, L485. `gh pr list --help`: JSON fields include `createdAt`, `mergedAt` and `mergedBy`.
- **Recommendation.** Add a metrics table to the plan (name, formula, source, behaviour when data is absent) and tables for spend events and merges. In Milestone 1 show GitHub-derived metrics for real repos and "not available yet" for the rest; the simulator may show all of them.
- **Owner decision.** Confirm or change: merged = pull requests with `mergedAt` in the current day; time to merge = `createdAt` to `mergedAt`; cost per merged task = spend of the tasks merged that day divided by their count; pass rate = `merge_review` approvals divided by all `merge_review` resolutions; header cap = sum of the non-null repo caps; day boundary as in V3-17; local-only repos show n/a for merge metrics.

#### V3-19. `protectedGlobs` examples use `**`, which Go's standard matcher does not implement
- **Finding.** L148 gives `".github/workflows/**"`, `"prisma/migrations/**"` and `"**/auth/**"`. In `path.Match` a star never crosses a slash and there is no double star, so a direct implementation silently misses deeper paths while the configuration looks right. This affects both the watcher's sensitive-path matches and the PreToolUse gate. A double-star library would be a new dependency.
- **Evidence.** Spec L148. `go doc path.Match`: "'*' matches any sequence of non-/ characters". Experiment: `review-scratch/v3/globt/out.txt` (`path.Match("**/auth/**", "auth/mw.go") = false`).
- **Recommendation.** State the glob dialect: gitignore-style double star, slash-separated, repo-relative. Implement a small matcher in the repository with table tests. Validate patterns when they are saved.

#### V3-20. The personal-login guardrail has no data source and would be permanently on for a solo operator
- **Finding.** `isPersonalAccount` is "true if matches operator's configured personal GitHub handle" (L169), but no entity stores that handle. A git author name and email are not a GitHub login. In the local-first setup the product targets, agents run under the operator's own login, so the "Personal Login!" pill would sit on every card, which works against the attention thesis (L10).
- **Evidence.** Spec L169, L310, L401, L413. `gh auth status --help`: "Each host section will indicate the active account".
- **Recommendation.** Add a global operator setting that holds one or more GitHub logins, suggested from the active gh account. Set `githubActor` from the gh account active for the repo's host, observed by the daemon. Make `isPersonalAccount` nullable. Add a per-repo identity policy that decides where the warning shows.
- **Owner decision.** Per-repo identity policy default: (A) `warn`, shown once per repo in the Guardrails panel (recommended); (B) `require_bot`, shown on every card and Inbox row as specified; (C) `ignore`.

### 4.11 Simulator

#### V3-21 (corrected). Simulator mode has no seed, clock control, test triggers, or isolation from real hooks, port and database
- **Finding.** L369 asks for a "deterministic, interactive simulator", but determinism needs a seed, an injectable clock and stable ids, and the Playwright tests need a way to trigger SHA drift or a freeze on demand. Writing simulated rows into the real database would pollute economics and the audit log. Installed hooks talk to 127.0.0.1:4310 whatever the mode, so real Claude Code sessions would register into a simulator on the default port, where demo clicks would release real tool calls. Playwright's customary `reuseExistingServer` setting could drive a real daemon and click FREEZE FLEET on real agents.
- **Evidence.** Spec L39, L332, L369, L471, L516. https://playwright.dev/docs/test-webserver: "If `true`, it will re-use an existing server on the `port` or `url` when available."
- **Recommendation.** Build the simulator as an in-process runner that calls the same ingestion services as the HTTP handlers. Contract: a seed with a fixed default, deterministic ids with a `sim-` prefix, a manual clock mode, and simulate-only routes to advance time, trigger scenarios and reset. In simulate mode use a temporary database, refuse to open the real one, disable real collectors and drivers, and reject real ingestion with a distinct error code. End-to-end tests start the binary on port 0 with `reuseExistingServer: false` and assert simulator mode before any destructive click.
- **Owner decision.** In `--simulate`, is the daemon (A) simulator-only with its own database (recommended by all four reviewers), or (B) real and simulated repos side by side?

### 4.12 Frontend

#### V3-22. Escalation cards are written by the party asking for permission: labels, hidden payloads, long prompts and links can mislead a one-click approver
- **Finding.** The operator sees `label` and clicks; what the agent receives is `action` plus a `payload` the row never displays, and nothing requires them to agree. A button labelled "Reject" may carry `action: 'approve'`, and `style: 'primary'` can make the dangerous choice look like the default. `promptForHuman` is only "<= 500 chars preferred", so the real ask can sit past a truncation point. For Claude Code the hook writes the card, but the command text is still the agent's.
- **Evidence.** Spec L199-205, L214, L405. https://code.claude.com/docs/en/hooks (Bash input `description` field).
- **Recommendation.** Server validation: at most five options, hard caps on title and prompt (reject, do not truncate silently), strip control and direction characters, allow only `https:` links and loopback `http:`. UI: Signalbox renders the action verb itself from `action` with a fixed colour and icon; the payload is always visible before sending; permission cards show the literal tool name and input. No raw HTML insertion.

#### V3-23. Single-key and one-click approval on a live, re-sorting list can act on the wrong item
- **Finding.** L382 binds `a`, `x` and `p` to actions on a list that re-sorts live and whose rows vanish when resolved elsewhere, and an approval releases a real command. The spec does not address focus falling to the page body when a row unmounts, a new item shifting rows under the cursor, key repeat, or `p` toggling a task whose state just changed. Single-letter shortcuts also need a way to be turned off under WCAG 2.1.4. Rated important, not blocking: the spec does not mandate the hazardous behaviour.
- **Evidence.** Spec L382, L398, L483. https://www.w3.org/TR/WCAG22/ SC 2.1.4 Character Key Shortcuts (Level A).
- **Recommendation.** One hand-written keyboard manager as a pure state machine with unit tests. Actions target the selected escalation id, never a list index. Ignore keys in editable targets, with modifiers, or when `event.repeat` is true. After a server-driven selection change, ignore action keys for a short quiet period (start at 400 ms). `p` sends an explicit pause or resume with the control state the user saw. Add Esc, `?`, a chord timeout, and a setting that turns single-key shortcuts off.
- **Owner decision.** (A) Every approve is immediate. (B) Immediate for low and medium `riskLevel`; a second confirming keypress for high and critical, for every `merge_review`, and for override (recommended). (C) Confirm every approve.

#### V3-24. No disconnected or daemon-offline state: a stale tab keeps showing "frozen" and "healthy" while hooks fail open
- **Finding.** The spec describes no UI state for a lost stream or a stopped daemon. If the daemon stops, an open tab keeps the red frozen banner while hooks follow the default `open` fail mode, so agents carry on: the screen asserts a freeze nothing enforces, against rule 4. A native EventSource gives up permanently if the stream URL answers with a status other than 200. Even with a healthy daemon the banner overstates coverage, because a running command continues and `advisory_only` tasks are not stopped.
- **Evidence.** Spec L332, L357, L360, L394. https://html.spec.whatwg.org/multipage/server-sent-events.html: "Once the user agent has failed the connection, it does not attempt to reconnect."
- **Recommendation.** A connection state machine in the store (connecting, live, reconnecting, offline) with its own retry. When not live: a global banner, heartbeat ages frozen and greyed, action controls disabled with the reason shown, and the frozen banner replaced by "Freeze state unknown: daemon unreachable; fail-open hooks are not being blocked". When live, the fleet banner states coverage from `enforcementMode`.

#### V3-25 (corrected). A permission card can outlive the gate it represents: the hook and the long-poll both stop at 300 seconds, and a timed-out PreToolUse hook does not block
- **Finding.** This is the card and data-model side of V1-01. `Escalation.status` has `expired`, but the type has no deadline field and section 5 has no expired presentation, so the card would still offer Approve with nothing waiting for the answer. The reviewer's point about the "`waiting 6m`" example is weak, since that example is not specific to permission cards; the rest holds.
- **Evidence.** Spec L219, L324, L341. https://code.claude.com/docs/en/hooks (Timeouts): "don't count on a stalled hook to act as a gate".
- **Recommendation.** Make the daemon's wait strictly shorter than the hook timeout. Add a gate deadline and an expiry outcome to `Escalation`. The row shows a countdown that turns amber under 60 seconds; on expiry it becomes non-actionable ("Gate lapsed at HH:MM" plus the outcome) and stays in the Inbox until acknowledged. Approve on an escalation that is no longer open returns ESCALATION_NOT_OPEN.
- **Owner decision.** What happens when nobody answers in time? (A) Fail closed: the daemon answers deny shortly before the hook limit and the hook entry sets `onFailure: "block"`; the card shows "expired, blocked" (recommended). (B) Hand over to Claude Code's own flow; the card shows "gate lapsed, released". (C) Raise the timeout and apply A or B at the end of it. The same choice appears in V1-01, decision (1).

#### V3-27. Status is conveyed by colour and hover alone on board cards, so "missing CI" can look like "pass"
- **Finding.** The Inbox row gets missing CI right. Elsewhere the signal is colour or hover only: check dots, the personal-login "warning dot", a heartbeat age that "turns amber/red". On a board card, green against amber is the distinction that red-green colour-vision deficiency removes, which for those operators makes the card the silent pass that rule 2 forbids. Hover-only summaries cannot be reached from the keyboard or on touch, and a natively disabled Approve button cannot show its reason on focus.
- **Evidence.** Spec L377, L403, L406, L413, L415, L479. https://www.w3.org/TR/WCAG22/ SC 1.4.1 Use of Color (Level A).
- **Recommendation.** One exhaustive status table maps every `CheckStatus`, `HealthState`, `ControlState`, urgency and `RiskLevel` to an icon shape, a text label and a colour, checked at compile time. Checks render as glyph plus name everywhere. A blocked Approve uses `aria-disabled="true"`, stays focusable, and lists its blockers inline.

#### V3-28. No accessibility baseline is set, although the repository rules require one
- **Finding.** The engineering playbook requires that interactive frontend elements "meet the project's accessibility baseline" and lists it as a completion check. The spec defines none. Spec features a baseline constrains include both themes, live timers, a clickable row that contains buttons, a resizable drawer, single-character shortcuts and colour-coded status. The reviewers recommend different levels; axe-core has exactly one WCAG 2.2 rule (`target-size`), off by default.
- **Evidence.** Playbook L265, L370. https://www.w3.org/TR/WCAG22/. https://raw.githubusercontent.com/dequelabs/axe-core/develop/doc/rule-descriptions.md.
- **Recommendation.** Adopt a baseline for the V1 desktop views and write it into the repository documentation. Build rules: contrast of 4.5:1 for text and 3:1 for non-text in both themes; no live region on cards, timers or heartbeats; one polite status region and one alert; a "pause live updates" control; a row is one primary button plus sibling action buttons; the splitter is a focusable separator moved with arrow keys.
- **Owner decision.** (A) WCAG 2.2 Level AA, which implies 24-pixel minimum targets in a dense UI (recommended; the owner should accept the target-size constraint knowingly). (B) WCAG 2.1 Level AA with an automated axe gate plus a manual pass per release. (C) Keyboard operability plus contrast only.

#### V3-29. The UI's only data source is an incremental SSE stream: no snapshot, no resume rules, a six-connection browser limit, and no named frontend test stack
- **Finding.** This is the client side of V2-01 and V2-02. Initial load, reload and reconnect have no defined source of truth. Every PostToolUse sends a heartbeat and every card shows a ticking age, so without coalescing each heartbeat re-renders the board. "Frontend tests" (L510) names no runner, DOM environment or coverage tool, while the playbook's coverage floor applies to `web/` too. Whether to use Zustand or a hand-written store is a dependency choice, not a defect.
- **Evidence.** Spec L37, L344, L510. `go doc net/http`: "Server and DefaultTransport automatically enable HTTP/2 support when using HTTPS." Playbook L292.
- **Recommendation.** Add a snapshot and resume rules to the wire contract (the two reviewers' protocols are reconciled in V2-02). Client: one EventSource per tab at the app root; a normalised store keyed by id with selector subscriptions; one store commit per animation frame; one shared one-second clock for relative times. Name the frontend test stack in the dependency baseline.

#### V3-30. On-demand diff: no endpoint, no limits, binary and uncommitted changes undefined, and "syntax-highlighted" is the one requirement that forces a third-party library
- **Finding.** `DiffStat` has totals and `changedFiles: string[]` only, so the drawer cannot build a per-file list, and no endpoint serves a diff. The collector's three-dot numstat covers commits only, so the drawer can show an empty diff beside a count of modified files. There is no size cap, and a diff response passes through neither redaction path. Language-aware highlighting cannot reasonably be hand-written, so the adjective implies a dependency.
- **Evidence.** Spec L173-178, L424. npm registry: shiki 4.8.2 lists 8 dependencies; highlight.js 11.13.0 lists none.
- **Recommendation.** The diff endpoint returns a file list first (path, oldPath, status, insertions, deletions, binary), then one file's patch on expand, each with explicit base and head SHAs. The server caps sizes and returns `truncated: true`. Show two labelled groups: committed and uncommitted. Write the unified-diff renderer by hand with text nodes only. Decide whether diff responses are redacted.
- **Owner decision.** (A) No language highlighting in V1; added and removed lines are marked by glyph and colour (recommended). (B) highlight.js core plus a short language list, loaded lazily. (C) Shiki.

#### V3-31. The Raw Transcript tab ships a milestone before transcripts exist, has no opt-in setting, and "virtualized with search" needs a server-side search
- **Finding.** Milestone 1 delivers the drawer with "all 4 tabs", but transcript chunks come from Milestone 2 sources, so in Milestone 1 the tab can only be empty. Storage is "opt-in" but no setting exists in `RepoConfig` or among the policy controls. A virtualised list holds only part of the transcript in the page, so client-side search misses the rest, and no transcript endpoint or search parameter is defined.
- **Evidence.** Spec L295, L431, L474, L485. https://www.w3.org/WAI/ARIA/apg/patterns/windowsplitter/.
- **Recommendation.** Milestone 1: the tab renders designed empty states, and the simulator produces some chunks. Milestone 2: add the opt-in flag to repo policy. Transcript API: cursor pagination, newest first, and a server-side search parameter. No virtual-list package; write the splitter by hand with keyboard support.

### 4.13 Build and packaging

#### V2-25. `init-claude` merges into a file Claude Code also writes: target location, merge rules and ignore handling are under-specified
- **Finding.** This adds installer detail to V1-07. In a linked worktree Claude Code uses the local settings file at the main checkout's root (from v2.1.211, with documented exceptions), so one install covers every worktree. Claude Code writes the same file itself when it saves a permission rule, so the merge must be atomic and idempotent. Only an identical handler is de-duplicated, so `--repo` plus `--global` fires twice unless the entries are identical. In an interactive session no hook runs until the workspace trust dialog is accepted. A bare-repository-plus-worktrees layout is undocumented.
- **Evidence.** Spec L41, L318. https://code.claude.com/docs/en/settings.md: "Claude Code writes it too." https://code.claude.com/docs/en/hooks.md: "If you define the same handler in more than one settings file, it runs once."
- **Recommendation.** Resolve the target from the first entry of `git worktree list --porcelain`. Refuse to touch a file that does not parse; replace only entries that carry Signalbox's marker; write to a temporary file and rename; keep one backup. Provide a dry run that prints a diff, an uninstall and a `doctor` command. Detect an install at the other level and refuse to create a second one.
- **Owner decision.** How should the installer keep the file out of commits? (a) If `git check-ignore` says the file is not ignored, add the pattern to `info/exclude` under the git common directory (recommended); (b) edit the tracked `.gitignore`; (c) warn only. If the file is already tracked, stop and explain in every case.

#### V2-26. Installed hook commands use shell form and a bare program name; a hook that cannot start fails open
- **Finding.** Every installed handler is a shell-form string with a bare program name. Claude Code passes it to `sh -c`, which adds a shell start-up to every call (measured: 2.97 ms against 1.56 ms direct), makes the lookup depend on PATH, and lets shell profile output land ahead of the JSON, in which case the decision is ignored without an error. If `signalbox` is not on that PATH the hook cannot start and nothing blocks. The handler for `PostToolUseFailure` is named `post-tool-failure`, an avoidable inconsistency.
- **Evidence.** Spec L323-328. https://code.claude.com/docs/en/hooks.md: "**Exec form** runs when `args` is present ... There is no shell".
- **Recommendation.** The installer writes one identical exec-form handler for every event: the absolute path (or a stable symlink) as `command` and `["hook"]` as `args`, with `timeout` and `onFailure` only where they apply. The hook dispatches on `hook_event_name`. Omit `matcher` on tool events. `doctor` checks that each path exists and is executable.

#### V2-27 (corrected). Embedding `web/dist` breaks every Go command on a fresh clone unless the plan fixes where the directive lives and what is embedded before the UI is built
- **Finding.** Reproduced on Go 1.27.5: an embed pattern cannot contain `..`, so the directive must live in a package whose directory contains `dist`. When `web/dist` is absent, `go build`, `go vet` and `go test ./...` all fail for the embedding package and every importer. A plain `//go:embed dist` silently omits files whose names begin with `_` or `.`. Vite empties its output directory on every build, which deletes a placeholder placed inside it. Correction: the spec never places the directive in `cmd/signalbox`, and AGENTS.md already records this as undecided, so severity was lowered from blocking.
- **Evidence.** Spec L35, L477. `go doc embed`: "Patterns may not contain '.' or '..' or empty path elements". Experiments under `review-scratch/v2/exp/embedx`.
- **Recommendation.** Adopt option A unless the owner prefers B. Makefile `web` and `build` targets, building with cgo disabled. Handler order: unknown `/api/` paths return a JSON 404; hashed assets return the file or a real 404; any other GET that accepts HTML returns `index.html` with `Cache-Control: no-cache`; dot-files are not served. The stream's first event carries a build id.
- **Owner decision.** How do Go builds behave before the UI is built? (A) A Go file in `web/` with `//go:embed all:dist`, a tracked placeholder the UI build cannot delete, and a built-in "UI not built" page (recommended). (B) A build tag with a stub file system; the spec's literal `go build ./cmd/signalbox` then yields a binary without the UI. (C) Commit `web/dist`. (D) `go generate` runs the UI build. Also confirm that the 3-second criterion at L477 is measured from process start of a built binary.

#### V2-29 (corrected). "Go 1.23+" is unusable with the current SQLite driver; the floor must be 1.26 or 1.27, and `-race` needs cgo
- **Finding.** Go supports only its two newest major releases (1.27 and 1.26 today), and modernc.org/sqlite v1.64.0 declares `go 1.26.0`. Holding 1.23 would mean pinning the driver at v1.39.0 from August 2025. `encoding/json/v2` and `uuid` are new standard packages in Go 1.27, which the plan's strict decoding and id scheme use. The mandated `go test -race ./...` needs cgo and a C compiler, so unless CI also tests with cgo disabled the "no CGO" claim is never exercised. The driver requires the exact `modernc.org/libc` version from its own go.mod.
- **Evidence.** Spec L31, L33, L510. https://proxy.golang.org/modernc.org/sqlite/@latest (v1.64.0; go.mod "go 1.26.0"). https://go.dev/doc/devel/release. https://go.dev/doc/articles/race_detector.
- **Recommendation.** Set the go line to the chosen floor by hand after `go mod init`. CI: a cgo-disabled build and unit-test job; a cgo-enabled `go test -race` job; cgo-disabled cross-builds for darwin and linux on amd64 and arm64. Add a CI assertion that go.mod's libc version equals the driver's. Run a time-boxed driver spike at the start of Milestone 1.
- **Owner decision.** Minimum Go version: (A) 1.27, written as `go 1.27.0` (recommended); (B) 1.26, the lowest the current driver allows, which needs hand-written ids and extra JSON checks; (C) keep 1.23 by pinning the driver at v1.39.0, not recommended. The choice changes L31 and a note in AGENTS.md.

#### V2-30 (corrected). The dependency baseline needs explicit approval before the first scaffold change
- **Finding.** AGENTS.md says "Adding a dependency, MCP server, or plugin requires explicit approval and vetting; in unattended mode, treat a needed dependency as a blocker". The spec names modernc.org/sqlite, chi, React 19, TypeScript, Vite, Tailwind, Zustand or React Query, Playwright and the gh CLI, and implies more (a `**` glob matcher, a diff highlighter, a list virtualiser, a command palette). Correction: whether naming a library in the owner's spec already counts as approval is the owner's call, so approval is unrecorded rather than absent. Lowered from blocking: the plan must put the approval first.
- **Evidence.** Spec L31-37. AGENTS.md L11. https://proxy.golang.org/modernc.org/sqlite/@v/v1.64.0.mod. https://pkg.go.dev/modernc.org/sqlite ("License: BSD-3-Clause").
- **Recommendation.** Make a dependency baseline the first approved artefact: name, exact version, licence, purpose, transitive count, alternative considered and a standard-library verdict. npm: a committed lockfile, installs with scripts disabled, a release-age cool-down, `npm audit` in CI. Pin CI actions by full commit SHA.
- **Owner decision.** Process: (a) approve one baseline table before any scaffold change (recommended); (b) approve per dependency. List: (A) minimal: modernc.org/sqlite only for Go; react, react-dom and one small state store for the bundle; vite, the React plugin, tailwindcss with its Vite plugin, typescript, type packages and @playwright/test for build and test (recommended); (B) a fuller list. Also choose the state store and the lint stack.

#### V2-31. Repository scaffolding (CI, ignore file, Makefile targets, lint and typecheck, README, licence, release builds) is not in the plan
- **Finding.** The only scaffolding deliverable is "Go module + React Vite scaffold ... and `Makefile` dev workflow" (L470). The repository tracks only the spec and a logo, and AGENTS.md records the commands and required checks as not chosen. The cross-platform claims have no build or test job. This machine is Arch-based, which is not on Playwright's supported list. Much of this is ordinary project hygiene rather than a spec defect, but without it the plan has no place where required checks come from.
- **Evidence.** Spec L27, L470. AGENTS.md L64, L66. `git ls-files` prints only `assets/signalbox_logo.svg` and `signalbox-spec.md`. https://playwright.dev/docs/intro.
- **Recommendation.** Add a Milestone 0 with its own spec for CI: an ignore file, Makefile targets (setup, dev, build, format check, lint, typecheck, unit, integration, end-to-end, audit, `ci`), pinned Node and Go versions, and workflows with least-privilege permissions and pinned actions. Propose edits to the AGENTS.md command list rather than making them.
- **Owner decision.** Licence and distribution: (a) keep the repository unlicensed and build-from-source only until a later milestone (recommended); (b) choose an open-source licence now; (c) signed and notarized binaries, which needs Apple Developer credentials. Go lint: gofmt plus vet (recommended), or golangci-lint. A person sets required checks and branch protection.

### 4.14 Testing

#### V1-18. The acceptance criterion at L490 needs a real, credentialed Claude Code session; split it into hermetic automated checks and a human-run checklist
- **Finding.** A real session needs the developer's login, costs money, is non-deterministic and depends on the installed CLI version. AGENTS.md forbids running `init-claude` against this checkout or the real `~/.claude/settings.json` without an explicit request. `--bare` skips hooks, so the obvious scripted mode silently tests nothing. The criterion therefore cannot be an automated gate as written. Rated important, not blocking: it changes the test strategy and the definition of done.
- **Evidence.** Spec L490. AGENTS.md L69, L72. https://code.claude.com/docs/en/headless.md: `--bare` "will become the default for `-p` in a future release".
- **Recommendation.** Split L490 into three criteria. (A) Automated and hermetic installer tests under a temporary HOME. (B) Automated replay: recorded, sanitized, version-stamped payloads piped through the real hook binary against a real daemon on an ephemeral port. (C) A human-run release checklist in a fixture repository outside this checkout. A person runs (C); agents never start the session. The same checklist carries the live spikes.
- **Owner decision.** How the human-run validation authenticates and what it may spend: (a) the developer's normal login, loading only the fixture's hooks through `--settings` or `--setting-sources`; (b) a fully isolated config directory with a `claude setup-token` token; (c) a paid CI canary later. Recommended: (a), with a spend cap per run set by the product owner.

#### V4-01. Hook golden fixtures need a recorded source and CLI version, and a live contract run must sit outside the default test command
- **Finding.** Required test 2 asks for golden tests fed by "sample" payloads but does not say where they come from or which CLI version they represent. The hooks reference abbreviates its examples, and no payload or environment variable carries the CLI version. L512 also leaves out the cases that carry the risk: no output for ungated calls, daemon-unreachable behaviour under each fail mode, and timeouts. Only a run against the real CLI can show that Claude Code acts on the output, and that cannot be part of the default test command.
- **Evidence.** Spec L510, L512. https://code.claude.com/docs/en/hooks.md (common input fields table). `claude --help` (2.1.358).
- **Recommendation.** Record fixtures from real sessions and store the CLI version with them. Build the recorder as a development-only aid, off by default. A person redacts paths, prompts and file contents before anything is committed. Golden tests assert exact stdout bytes and exit code for every row of the hook contract. Add an opt-in live contract test, run by a person on each CLI upgrade and never in default CI.

#### V4-02 (corrected). Tests and shipped builds use different configurations (race needs cgo, release builds have it off), and the fake-clock plan needs a higher Go floor than the spec states
- **Finding.** `go test -race ./...` runs only with cgo on. Release binaries are built with cgo off, and a default native build on a machine with gcc links dynamically against libc. Unless a cgo-off test run is added and builds force `CGO_ENABLED=0`, the suite never exercises the configuration that ships. `testing/synctest` entered the Go API in 1.25, above the spec's floor. Whether the driver runs cleanly under `-race` in ordinary WAL use is unverified.
- **Evidence.** Spec L31, L33, L510. https://go.dev/doc/articles/race_detector: "The race detector requires cgo to be enabled". `$GOROOT/api/go1.25.txt` (testing/synctest).
- **Recommendation.** Makefile: `build` always sets `CGO_ENABLED=0`; `test` runs vet and `go test -race`; `test-nocgo` runs with cgo off; CI runs both. Make the first store PR prove the driver under `-race` with concurrent readers and writers. Structure the wait registry, broker and policy scheduler around an injected clock.

#### V4-03 (corrected). Frontend testing is one line in the spec; the plan needs test layers, a per-milestone split of the Playwright item, and a ruling on how web coverage is measured
- **Finding.** The frontend test requirement is the phrase "frontend tests" plus one Playwright smoke item, and section 8 assigns no test to a milestone. Of test 6's five clauses, two can run against Milestone 1 and three need Milestone 2 features. The board, cost strip, guardrails panel and the 3-second criterion have no browser test. The repository rules add an 80% line-coverage floor, and measuring it for `web/` needs a coverage provider package.
- **Evidence.** Spec L510, L516. Playbook L292, L295. https://playwright.dev/docs/intro.
- **Recommendation.** Use layers: Vitest in its default node environment for pure logic; Playwright against the built binary in simulate mode for rendering, focus, dialogs and keyboard flows, plus accessibility scans; simulated-DOM component tests only if the owner approves the extra packages. Split test 6 by milestone and add a Milestone 1 browser smoke.
- **Owner decision.** How is the 80% floor measured for `web/`? (A) Pure logic in Vitest with coverage from @vitest/coverage-v8; rendered behaviour in Playwright; React component files excluded from the denominator and listed as an explicit exclusion (recommended; makes the coverage provider a fourteenth package). (B) Also add jsdom and Testing Library (four more packages). (C) Vitest browser mode.

#### V4-04 (corrected). Milestone 1 acceptance criteria cannot be automated as written; they need measurable rewrites and a ruling on `skipped` checks
- **Finding.** L477 names two different artefacts (`go run` and the compiled binary), gives "3 seconds" no start event or hardware, and gives no counts. L478 gives no time bound and does not say whether "overlapping" includes uncommitted edits. L479 is a colour-only oracle, and neither it nor the gating rule says how a `skipped` required check is treated. Corrections: the port is not fixed (`serve [--port 4310]`), and `signalbox repo add <path>` is a mechanism for "pointing".
- **Evidence.** Spec L135, L406, L477-479. https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-jobs-with-conditions: "A job that is skipped will report its status as "Success"."
- **Recommendation.** Replace the three criteria with measurable ones (AC-M1-1: built binary in simulate mode on an ephemeral port shows at least 8 cards across 3 repositories; AC-M1-2: a temporary repository with three worktrees yields the expected cards and conflicts; AC-M1-3: every gh failure mode maps to `missing`, never `pass`, with a non-colour cue). Treat the 3-second figure as a budget with a generous CI ceiling. Decide that uncommitted edits count as overlap (recommended: yes).
- **Owner decision.** (1) How does a `skipped` required check gate a merge approval? (a) Like `missing`: it blocks and an override is available. (b) It does not block but is shown as its own neutral state, never as a green pass. Recommended: (b), because the spec's three blocking lists omit `skipped` and GitHub counts a skipped required check as successful. Choose (a) if Signalbox should be stricter than GitHub. (2) May `--simulate` ever write to the default data directory? Recommended: no.

#### V4-05. Milestone 2 acceptance criteria disagree with other sections and have no testable oracles
- **Finding.** L491 and L513 block approval on `fail` or `missing`, while L406 also lists `running`. L492 depends on L460, which treats `merge_review` as an action. L493's "immediately" has no bound, and "pauses all running tasks" cannot be true for `advisory_only` tasks. L494 names `taskBudgetUsd`, a per-repository field, while the card carries `budgetCapUsd`, and calls `budget_exceeded` a card type although it is a health state.
- **Evidence.** Spec L150, L256, L360, L406, L460, L491-494, L513. No external claim.
- **Recommendation.** Rewrite the criteria so each has an oracle: a gate-blocked approve is rejected with a distinct error code that lists the blocking checks; a stale SHA returns 409 and resolves nothing, and replaying the idempotency key returns the same response; a fleet freeze is observable through the poll route and a replayed payload, with `advisory_only` tasks not reported as enforced; a budget breach opens exactly one `blocked` escalation however many heartbeats follow.
- **Owner decision.** (1) Does a `running` required check block approval in the API as well as the UI? Recommended: yes; update L491 and L513. (2) How does a task's `budgetCapUsd` relate to the repository's `taskBudgetUsd`, and does raising the cap resume the task? Recommended: the task cap defaults from the repository value, and raising it above current cost resolves the escalation and resumes the task. (3) "Holds queued work" is decided under V4-15.

#### V4-06 (corrected). Section 8 gives one test command; the repository rules need test tiers, a controllable clock, hermetic git and gh fixtures and a coverage gate
- **Finding.** The repository rules need a failing test recorded before each behaviour, unit tests under 100 ms with slow tests in a separate suite, about 80% line coverage plus every acceptance criterion, and no re-running until green. Time-based rules need a controllable clock; `testing/synctest` provides one, but not across real sockets or subprocesses. Collector tests are not hermetic unless git and gh are isolated from the developer's configuration and credentials. Correction: tests 4 and 5 are not inherently slow; the tiers are about isolation.
- **Evidence.** Spec L508, L510, L514-516. AGENTS.md L31. Playbook L292, L295. `go doc testing/synctest`: "Avoid using the network."
- **Recommendation.** Record the test architecture as a decision and build it in M0. Tiers: unit; integration (real git in temporary repositories, real SQLite files, in-process HTTP, the built binary; run with -race); end-to-end (Playwright). Define `make test` as unit plus integration under -race and state that it replaces the spec's bare command. Replace `gh` with a fake executable on PATH. Keep a table mapping every acceptance criterion to a test.

### 4.15 Process

#### V4-07 (corrected). The hook milestone rests on Claude Code behaviours that need a human-run spike first, a stated minimum CLI version, and model changes that reach back into the first contract
- **Finding.** Milestone 2 packs the hook CLI, installer, transcript parser, long-poll gate, four drivers and the policy engine into one weekend and rests on behaviours the spec gets wrong or leaves open. The spec states no minimum Claude Code version although the behaviours are version-gated. Several questions need a person with an authenticated CLI. Model changes the hook work needs would alter types that Milestone 1 creates and the contract tests then freeze.
- **Evidence.** Spec L324, L481, L485-487, L490, L493. https://code.claude.com/docs/en/hooks.md: `onFailure` "Requires Claude Code v2.1.295 or later".
- **Recommendation.** Before any hook implementation, run a short spike phase with written results (S1 to S5, listed in section 8), scheduled in M0. Put the fields the hook work needs (sessions, enforcement evidence, cost provenance, escalation expiry) into the first contract version even if they stay empty. Check the minimum CLI version in the installer. Rewrite L490 and L493 (see section 7).
- **Owner decision.** (1) Minimum supported Claude Code version: (a) 2.1.295, the first with `onFailure` (recommended); (b) 2.1.345, so `model` is always present on tool events; (c) latest only. "Tested on" should name only the versions fixtures were recorded on (2.1.358 today). (2) Authorize a person to run the spike sessions, which need an authenticated CLI and a small token spend, or name who does.

#### V4-08. The frontend stack implies at least 13 direct npm packages, each needing owner approval before the scaffold can start
- **Finding.** The stack line names React 19, TypeScript, Vite and Tailwind and offers "Zustand or React Query", but names no package manager, versions, linter, formatter, unit-test runner or router. Under AGENTS.md the frontend cannot be scaffolded until a package list is approved. The smallest set is 13 direct packages: react, react-dom, vite, @vitejs/plugin-react, tailwindcss, @tailwindcss/vite, typescript, @types/react, @types/react-dom, vitest, @playwright/test, @axe-core/playwright and @biomejs/biome. Every version claim matched the npm registry on 2026-12-26.
- **Evidence.** Spec L37. AGENTS.md L11. `https://registry.npmjs.org/<pkg>/latest` (for example react 19.3.1, vite 8.4.6, typescript 7.1.2, @playwright/test 1.66.1).
- **Recommendation.** Put a frontend toolchain approval step before the scaffold task: the 13 packages at exact versions, with licences noted (axe-core and lightningcss are MPL-2.0). Use npm with package-lock.json, `npm ci`, and `npm audit --audit-level=high` in CI. Scaffold `web/` by hand rather than running a remote scaffolder. Run `tsc --noEmit` as its own check.
- **Owner decision.** Which frontend packages are approved? (A) The 13-package set at exact versions, with everything else hand-written (recommended). (B) A plus the coverage provider and the component-test group. (C) Pin TypeScript 6.x instead of 7.1.2 if a blocking incompatibility appears. Also confirm that a hand-written store is acceptable in place of the Zustand or React Query options the spec names.

#### V4-09 (corrected). The two "weekend" milestones do not fit the repository's PR-size, test-first and review rules; the milestones need re-baselining
- **Finding.** The repository's rules make each change test-first, on a task branch, in pull requests of at most 400 non-generated lines with one concern, with a task spec and independent review for high-risk changes. Under those rules the listed deliverables are far more than two weekends of human-gated work. The reviewer's figures (roughly 130 to 165 PRs) are estimates that cannot be verified, but the order of magnitude is credible. Section 7 also proves the riskiest integration, the hook gate, last. Lowered from blocking: the weekend labels are not acceptance criteria.
- **Evidence.** Spec L468, L481. Playbook L322: "400 lines or fewer of non-generated code, one logical concern." AGENTS.md L31, L41.
- **Recommendation.** Replace the two weekend milestones with smaller gated milestones, each with automated exit criteria. A workable starting ladder: M0 foundation and walking skeleton; M1 contract v1, store and simulator-driven read-only board and drawer; M2 real collectors; M3 control-plane core on the simulator; M4 Claude Code observe-only; M5 enforcement; M6 hardening and release. Put the human-run spikes in M0. Re-estimate PR counts after M0.
- **Owner decision.** How should V1 be re-baselined? (a) Keep V1 scope, replace the two weekends with gated milestones over several weeks, and apply the cut list in V4-17 (recommended). (b) Hold to roughly two weekends by cutting V1 to the foundation, the simulator-driven read-only UI, the control plane on the simulator and observe-only hooks. (c) Relax the process for a prototype branch; not recommended. Also: whether lockfiles, go.sum, generated types and recorded fixtures count toward the 400-line limit (recommended: excluded but listed in the PR), and who merges routine PRs.

#### V4-10 (corrected). Most of V1 is high-risk under AGENTS.md, but section 7 has no spec or approval steps; the plan needs area specs approved ahead of the matching code
- **Finding.** Most of V1 is high-risk under the AGENTS.md definition: dependencies, CI workflows, the wire contract, the SQLite schema, redaction, bind address and token, the settings writer, the hook stdout contract and gate, control actions and the merge gate. Each such change needs a task spec before implementation and an independent review. Lowered from blocking: AGENTS.md imposes the gate on every agent whether or not the plan mentions it.
- **Evidence.** AGENTS.md L23: "A change is high-risk if it could lose or corrupt user data or change a public interface, persisted schema, authentication, secrets handling, payments, permissions, infrastructure, CI behavior, or dependencies." Spec section 7 (L466-504) contains no spec or approval step.
- **Recommendation.** In M0, draft the area specs as one batch for a single approval session: foundation-ci, deps-baseline, wire-contract-v1, store-schema-v1, redaction, api-exposure-auth, collectors-git-gh, escalations-control, claude-hook-cli, init-claude, policy-breakers, enforcement-drivers and release-packaging. Every PR states its risk class and cites its spec.
- **Owner decision.** How are high-risk specs approved? (a) One batch of about 13 area specs approved in M0, each covering several PRs (recommended). (b) A spec and approval for every high-risk PR. (c) Declare pre-release work routine except data loss, secrets, authentication, init-claude, CI and dependencies; this loosens AGENTS.md and needs the owner's explicit instruction. Also confirm what "public interface" means before the first tagged release.

#### V4-11. Hard-to-reverse choices are left open or unrecorded; the plan needs an ADR backlog under docs/adr/
- **Finding.** The spec leaves some hard-to-reverse choices open with "or" (the HTTP router, the state store) and makes others without recording alternatives (embed strategy, SQLite driver, contract source of truth, stream protocol, hook fail mode, network exposure). The playbook requires an ADR for such decisions; the repository has no `docs/` directory. The verifier notes rate this as plan-structure guidance, not a spec defect.
- **Evidence.** Spec L32, L37. Playbook L329, L331, L367.
- **Recommendation.** Create `docs/adr/` in M0 and reserve numbers. Write the ADRs that gate M0 code first and the rest at the milestone that first needs them. Keep each to one page. Where an area spec and an ADR cover the same choice, put the decision in the ADR and link it from the spec.

#### V4-12 (corrected). The agent rules and hooks are untracked on main; worktree sessions would run without the guard hook until they are tracked
- **Finding.** AGENTS.md, CLAUDE.md and `.claude/` are untracked on main. `.claude/settings.json`, and so the guard hook, is read from the session's primary working directory, and a linked worktree holds only tracked files, so worktree sessions would run with no guard. Correction: on Claude Code 2.1.277 or later the untracked skills and reviewer agent are read through from the main checkout. None of this was exercised in a live session.
- **Evidence.** `git status --porcelain --branch` (`?? .claude/`, `?? AGENTS.md`, `?? CLAUDE.md`). https://code.claude.com/docs/en/worktrees.md: "checks out only tracked files."
- **Recommendation.** Make the first M0 PR, on the owner's explicit request, track AGENTS.md, CLAUDE.md, `.claude/settings.json`, `.claude/hooks/`, `.claude/skills/` and `.claude/agents/`, and add ignore entries for `.claude/worktrees/` and `.claude/settings.local.json`. Do not run parallel worktree sessions before it merges.
- **Owner decision.** (1) Authorize a first PR that tracks AGENTS.md, CLAUDE.md and `.claude/` now (recommended), or keep them local and forbid parallel worktree sessions. (2) Add a bounded Stop hook once go.mod and the Makefile exist (recommended), or rely on CI and the per-PR checklist only.

#### V4-13 (corrected). If work runs in parallel, the plan should name the critical path, a contract freeze, work lanes and single-writer files
- **Finding.** Most packages import the domain types and the UI mirrors them, and section 7 gives no order inside a milestone. Until the contract is settled, parallel worktrees that touch it will collide, and a handful of files (go.mod, package.json, route registration, migration numbers, Makefile, workflows) will conflict with more than one writer. Correction: lanes that do not use the domain types can start before the freeze. This is planning guidance and matters only if sessions run in parallel.
- **Evidence.** Spec L45-55, L99. Playbook L172. No external claim.
- **Recommendation.** State the critical path and a contract-freeze exit criterion, list which lanes may start before the freeze, name the single-writer files, and give each lane its own branch, worktree, tasks folder, daemon port and data directory.

#### V4-14. This repository's development hooks and the product's own hooks interfere; the plan needs working rules that keep them apart
- **Finding.** The guard hook reads command text and resolves the repository from the session's project directory, not from `cd`, so agents that build git fixtures by hand or paste destructive strings the risk classifier must be tested with will be stopped. Product hooks written to this repository's local settings would apply to every worktree and reload live, so a half-built gate could stall the sessions developing it. Hook decisions combine as deny over allow, so a Signalbox allow can never release a command the guard denies.
- **Evidence.** AGENTS.md L69, L72. CLAUDE.md L10. Local replay of payloads through `.claude/hooks/guard-bash.sh` (a `cd`-then-commit was blocked; the same commit with `git -C` was allowed).
- **Recommendation.** Adopt working rules: never run `init-claude` against this checkout or a real `~/.claude`; product-hook fixture repositories live outside this checkout and have no playbook hooks; every test or development daemon uses a non-default port and a temporary data directory; git fixtures are built by Go test helpers, not Bash commands. Do not teach the product to recognise this repository. Use a general safeguard instead: `init-claude` prints by default, writes only with an explicit flag, and warns and asks for confirmation when the target settings already define PreToolUse hooks.

### 4.16 Scope

#### V4-15. `queued`, "holds queued work" and the `process_signal` driver presuppose a launcher that V1 does not have
- **Finding.** The spec has a `queued` stage, a Queued column, a promise that queued tasks are "held" on freeze, and a `process_signal` driver for daemon-launched tasks. Nothing in V1 launches, schedules or registers processes. The only hold that exists is cooperative, for runners that poll before starting; a new Claude Code session cannot be held at start. As written, "holds queued work" claims an enforcement the runtime cannot back, against rule 4.
- **Evidence.** Spec L39-42, L106, L355, L359, L410, L486, L493. https://code.claude.com/docs/en/hooks.md, exit-code table: SessionStart cannot block.
- **Recommendation.** Record a scope decision. Default: V1 does not launch or schedule; `queued` is a runner-reported stage; on freeze the card shows "held (advisory)"; reword L355 and L493. Move `process_signal` out of the V1 driver list, or implement it only through a wrapper that signals its own child, so no API ever accepts a PID.
- **Owner decision.** Does V1 launch or schedule agents? (A) No (recommended). (B) Add a `signalbox run -- <cmd>` wrapper that is the parent of the process. (C) Add a real queue and launcher, a large scope increase.

#### V4-16. Milestone 1 is "Read-Only" but delivers a panel with editable policy controls, and no route exists to save them
- **Finding.** Milestone 1 is titled "Read-Only" and delivers the Guardrails panel, whose definition includes "Editable" per-repo policy controls. The API table has no route to read or write repository settings. Turning off `requireCiForMerge` or changing protected globs loosens a guard, so the write path is a permissions change that needs validation, an audit entry and its own spec. Whichever way this goes, the control milestone needs a way to raise a budget cap (L366).
- **Evidence.** Spec L366, L437, L468, L474. AGENTS.md L23. No external claim.
- **Recommendation.** In the read-only milestone, render the four policy values read-only and show where they come from. In the control milestone, add an audited, idempotent, validated write route with a confirmation when a guard is loosened.
- **Owner decision.** (A) Milestone 1 shows the values read-only; the control milestone adds the write route and edit form (recommended). (B) Include policy editing in Milestone 1 and drop "Read-Only" from its title. (C) Keep policy editing in the CLI or a configuration file for all of V1, with only a narrow "raise budget cap" action in the UI.

#### V4-17 (corrected). Section 7's milestones do not line up with the feature definitions they cite; V1 needs an explicit cut and defer list
- **Finding.** The Milestone 1 drawer has "all 4 tabs" although both transcript sources are Milestone 2. The Milestone 1 strip needs merge and approval data that arrives later. Milestone 2 bundles the independent JSONL dropbox into the hook deliverable. Redaction appears in no milestone. The interactive half of the simulator has no milestone, while required test 6 needs stop and resume "in Simulator mode". Correction: bearer-token access is listed under Milestone 3 (L500), although `serve --lan` appears earlier without a milestone.
- **Evidence.** Spec L369, L471, L474, L485, L500, L516. Spec-internal.
- **Recommendation.** Confirm a V1 cut and defer list and edit sections 5 and 7 so that each deliverable names its milestone. Assign redaction to the first milestone that persists ingested data. Name the interactive simulator as a deliverable of the milestone that introduces control actions.
- **Owner decision.** Which V1 cut and defer list? (a) Keep Claude Code hooks in V1 and defer: the `webhook` and `process_signal` drivers, the JSONL dropbox, `--lan` and bearer mode, transcript-chunk storage and the Raw Transcript tab, syntax highlighting, the command palette, the light theme, merge-based throughput metrics, the branch-protection, merge-queue and bot audit, the policy editor UI, `init-claude --global`, the "$2.00 since last diff" loop heuristic and the daily budget (recommended). (b) Keep the full section 7 scope and extend the schedule. (c) A simulator-only V1 without hooks; not recommended. No V1 acceptance criterion depends on a deferred item, but the deferrals edit the deliverable lists at L474, L483, L485 and L486 and the "transcripts" clause of required test 1.

## 5. Minor findings

| ID | Finding | Recommendation |
|---|---|---|
| V1-25 (corrected) | "Flags personal-login usage" at SessionStart (L310) has no reliable data source in the hook: the payload carries no account identity, and a git author is not a GitHub handle. | Define the flag as a mismatch between the worktree's git author identity and the identities the operator registered; keep the GitHub-actor comparison in the poller. |
| V2-03 | The router is left open (L32). Repository rules select the standard `ServeMux`, which has behaviours the route table must handle: `:id` is literal text (wildcards are `{id}`), conflicting patterns panic at start, and built-in 404 and 405 responses are plain text. | Use `http.ServeMux`, do not add chi, write paths with `{id}`, and build and test the route table in one function. |
| V2-21 | "~5ms startup" is plausible for process start (1.56 ms median measured) but unenforced, and the SQLite driver's init cost is unmeasured. | Replace it with a measured end-to-end budget per event after the Milestone 1 driver spike; keep the hook path free of SQLite access. |
| V2-28 | `./...` descends into `web/node_modules`, and npm packages do ship Go source. Reproduced: a Go package placed there broke `go vet ./...`. | Put `ignore ./web/node_modules` in go.mod in the first commit and assert it in CI. Do not add a `go.mod` under `web/`. |
| V3-26 | The Inbox sort (L398) puts "Blocking Impact" third, where it almost never has an effect, and "sections or tabs" (L397) changes whether `j`/`k` cross sections. | Compute the order in one tested pure function on `createdAt`. **Owner decision:** (A) urgency, then blocking impact, then longest wait, with two sections in one list (recommended); (B) keep the written order and drop the "bubble up" claim; (C) a single priority score from the daemon. |
| V3-32 | Relative times and "today" are computed across two clocks: the browser's and the daemon's can differ on remote devboxes, and nothing in the wire contract carries server time. | The snapshot and each keepalive carry server time; colour and stale state come only from the server; day windows are computed by the daemon. |
| V3-33 | Routes and navigation are only partly named: only `/inbox`, `/glance` and one deep link have names, the header has no navigation, and `/inbox` is Milestone 2, so Milestone 1 needs another landing route. | Fix a route table: `/` redirects to `/board` in Milestone 1 and `/inbox` from Milestone 2; keep view state in the URL; use an opaque repo key in paths. |

## 6. Refuted

One finding did not survive verification.

**BE-25. "Milestone 1 is called read-only, yet its simulator and the required Playwright suite need working control actions."**

- **What was claimed.** That Milestone 1 contradicts itself, because the simulator and the Playwright tests need control actions that a read-only milestone cannot have.
- **Why it did not survive.** The contradiction does not hold on the text. Milestone 1's simulator deliverable is generation only (L471), its acceptance criterion asks only for "live updating cards, spend bars, and guardrail alerts" (L477), and its UI has nothing to click: the drawer is "read-only" (L474) and the Inbox, drawer actions and emergency stop are Milestone 2 deliverables. The click behaviour at L369 describes the finished V1 simulator. Section 8 is "Required Before Completion" (L508), not per milestone. Pulling control actions into Milestone 1 would be a re-sequencing proposal, not a fix for a defect.
- **What survives elsewhere.** The interactive simulator is named in no milestone's deliverables (V4-17). Test 6 must be split by milestone (V4-03). Building the control path against simulated targets before any hook work is sound sequencing advice (V4-09).

## 7. Proposed spec amendments

These are proposals for the owner. The spec file has not been changed. Many depend on an owner decision; where they do, the edit assumes the recommended default. Each edit names the finding that implies it.

**Section 1, operating rules**

- Rule 2 (L16): say how `requireCiForMerge` enters the gate, and that runner-reported checks are self-reported and do not satisfy the gate by default (V3-15, V3-16).
- Rule 3 (L17): state what is pinned per escalation kind. `merge_review` pins the pull-request head commit; `permission` pins the tool call (session id, `tool_use_id`, input hash); `decision` and `blocked` have no pin (V3-13, V2-08).
- Rule 4 (L18): add the threat model in one sentence: enforced while hooks are active; a local process with the operator's permissions can bypass (V1-05).
- Rule 5 (L19): make `repoId` an opaque, stable key created at registration (V2-13).

**Section 2, architecture and stack**

- L28, L39: remove `--lan` and `--bind` from V1, or mark them Milestone 3 (V1-20, V4-17).
- L31: replace "Go 1.23+" with the chosen floor (recommended Go 1.27) (V2-29).
- L32: drop "or `go-chi/chi`" (V2-03).
- L33: keep "no CGO required" and add that `-race` tests need cgo, so CI runs both configurations (V2-29, V4-02).
- L34: add the subprocess wrapper rules and the HTTP server timeout, limit and shutdown rules (V2-24, V2-23).
- L35: say where the embed directive lives (`web/`, `//go:embed all:dist`), that a placeholder is tracked, and what is served when the UI is not built (V2-27).
- L37: name the state store and the frontend package list, or point to the dependency baseline (V2-30, V4-08).
- L40, L305: replace "~5ms startup" with a measured per-event budget (V1-19, V2-21). Replace "inspects git/worktree/transcript state" with the thin-hook description (V1-16). Extend the event list (V1-13).
- L41: `init-claude` prints by default and writes only with `--write --repo`; `--global` is deferred (V1-07, V2-25).
- L42: say that the CLI calls the running daemon over HTTP; add `signalbox doctor` and an uninstall (V2-01, V1-02, V1-11).
- Add a process-model paragraph: data directory, single instance, port conflict, address discovery, logging (V2-22).

**Section 3, domain model**

- L99: name the mechanism that keeps Go and TypeScript types in step (V2-09). Add a "wire conventions" paragraph: id format, RFC 3339 UTC timestamps, integer micro-USD, four token classes (V2-14).
- 3.1: define producers and a transition table for `TaskStage` (V3-01). Make `HealthState` a set of flags with a derived primary value (V3-03). Add `unknown` to `CheckStatus` and state how `skipped` gates (V3-15, V4-04). Say that `EnforcementMode` is derived by the server and that `webhook` and `process_signal` are reserved in V1 (V1-11, V1-12).
- `RepoConfig`: opaque `repoId` plus a GitHub identity; audit fields as {value, source, checkedAt, reason}; a `requiredChecks` list; a transcript opt-in flag; a stated glob dialect (V2-13, V3-09, V3-15, V3-31, V3-19).
- `AgentIdentity`: nullable `isPersonalAccount`; an operator setting for personal logins (V3-20, V1-25).
- `DiffStat`: per-file entries with status, counts and a binary flag (V3-30).
- `CheckProof`: add `source` (V3-15).
- `EscalationOption`: allow a control effect such as kill or set-budget (V3-17, V2-20).
- `Escalation`: add `reason`, a gate deadline and expiry outcome, the tool-call pin, a request object with tool name and input, `resolvable` and `resolutionChannel`, and a nullable `taskId` with a scope; drop the `overridden` status (V1-01, V1-09, V2-08, V2-20, V3-02, V3-25).
- `AgentTaskCard`: declare it a read model; make `agent`, `lastHeartbeatAt`, `branch`, cost and token fields nullable; add a card source and a cost-source label; replace `activeEscalationId` with a list; model control as desired versus observed (V2-10, V2-11, V2-15, V1-08, V1-04).
- `SwarmControlAction`: split into "resolve an escalation" and "apply a hold"; the server sets actor and time; add an option id; require `expectedHeadSha` where a pin applies; name the scope `task` (V2-04, V2-18, V3-13, V1-24).
- `TimelineEvent`: nullable `taskId` plus a scope (V2-11).
- Add wire types for sessions, server metadata, freeze state, fleet metrics and repo health (V2-01, V2-10).
- 3.3: state that pragmas are per connection and describe the writer model (V2-16). Replace the table list with the full schema, including sessions, control state, idempotency keys, inbox offsets, spend events, merges and settings (V2-12). Add the migration, backup and retention rules (V2-17). Say how "append-only" is enforced and that the server sets actor and time (V2-18). Add file modes and token storage (V2-19). Rewrite the redaction sentence: field-aware, an explicit pattern list, every sink covered (V1-21).

**Section 4, integration and enforcement**

- 4.1 table, SessionStart: the daemon resolves repository, worktree and branch from `cwd`; the enforcement badge is derived, not declared (V2-10, V1-11).
- 4.1 table, PreToolUse: an ungated call prints nothing; deny takes effect "at the next tool call", not "immediately"; the lock gate warns only (V1-03, V1-04, V3-07).
- 4.1 table, PostToolUse: the hook forwards ids and paths only and the daemon reads the transcript; replace "real" with "estimated" (V1-17, V1-08).
- 4.1 table, PostToolUseFailure: loop detection also counts Signalbox's own denials (V3-12).
- 4.1 table, Notification: an attention signal only; add a PermissionRequest row (V1-09).
- 4.1 table, Stop: reports the event and sets no stage (V3-01). Add rows for SessionEnd, UserPromptSubmit, PostToolBatch, StopFailure, Interrupt and SubagentStop (V1-13).
- L320-330: exec form with an absolute path and `args`, one handler for all events, no matcher, and `onFailure` where closed mode is chosen (V2-26, V1-02).
- L332: make fail mode an installer property; define the exact output per mode; remove "automatic failover"; replace the stderr warning with a visible "gate offline" state (V1-02).
- Add a minimum Claude Code version (V4-07).
- 4.2: add the full route table (reads, operator writes, snapshot, meta) and the stream protocol (V2-01, V2-02). Write paths with `{id}` (V2-03). Define the wait contract and clamp `timeoutSec` (V1-01, V2-23). Give the control poll a cursor and acknowledgement and key it by session (V1-12, V2-10). Define one error envelope and code table (V2-06). Separate ingest from operator capabilities (V1-05, V1-06). Add the per-event Claude hook endpoint (V1-16).
- 4.3: add the envelope, tailing and file-safety rules and mark dropbox tasks advisory, or defer the dropbox (V3-10, V4-17).
- 4.4: state the git execution strategy and the allowed command set (V3-04, V3-06, V3-05). Add cadence and rate budgets (V3-08). Define "overlap" (V3-07). Model audit results with an "unknown" value and pin the repository for every gh call (V3-09, V3-16).
- 4.5: reword "immediately"; add a driver contract table; limit V1 drivers to `enforced_hook` and `advisory_only`; describe queued work as "held (advisory)"; model pauses as holds with reasons (V1-04, V1-10, V1-12, V4-15, V3-17).
- 4.6: add a scheduler tick and the conditions for stale and offline (V3-03). Define "identical" and "consecutive" for loop detection (V3-12). Add a raise-cap action, cap precedence and the day boundary (V3-17). State the cost source the breaker uses (V1-08).
- 4.7: add a seed, clock control, test triggers and isolation from the real database, port and hooks (V3-21).

**Section 5, user interface**

- Keyboard (L378-383): action keys target the selected escalation id; add the confirmation rule for high-risk approvals; add a setting that turns single-key shortcuts off (V3-23).
- 5.1: define each strip metric and its "unknown" display (V2-15, V3-18). Specify one stop dialog and when the freeze reason is captured (V1-24). The frozen banner states coverage (V3-24, V1-04). Add navigation links (V3-33).
- 5.2: derive sections from `kind` and badges from `reason` (V3-02, V2-20). Fix the sort order (V3-26). The merge gate reads a server-computed gate object and states how `running` and `skipped` behave (V2-20, V4-05, V4-04). Add the expired-card presentation and the "answer in the terminal" state (V3-25, V1-09). Render the action verb from `action`, not from the agent's label (V3-22).
- 5.3: make stage-to-column a total mapping; show status by glyph and text, not colour alone (V3-01, V3-27).
- 5.4: define the diff contract and decide on highlighting (V3-30). Define transcript empty states, the opt-in and server-side search (V3-31). Label Kill and Resume by what they do for that session (V1-10).
- 5.5: audit cells can show "unknown"; policy values are read-only in the read-only milestone (V3-09, V4-16).
- Add: a disconnected and daemon-offline state (V3-24); an accessibility baseline (V3-28); a route table (V3-33); server time in the wire contract (V3-32).

**Section 6, security and reliability**

- Item 1: require the header floor on every bind and an operator session that does not depend on the bind address; defer LAN mode; authenticate the daemon to the hook (V1-06, V1-20, V1-23).
- Item 2: define what a duplicate key returns and what a reused key with a different body does (V2-04).
- Item 3: remove "`merge_review` action"; require the SHA where a pin applies; point to the error catalogue (V2-06, V3-13).
- Item 4: replace the single strict-decoding rule with a policy per sender class (V2-05, V1-15).
- Add items: the threat model (V1-05); paths over the wire never choose where git runs (V2-07).

**Section 7, build plan**

- Replace the two weekend milestones with gated milestones and add a Milestone 0 (CI, dependency baseline, area specs, ADRs, tracking the agent rules, human-run spikes) (V4-09, V2-31, V2-30, V4-10, V4-11, V4-12, V4-07).
- Milestone 1 deliverables: add the route table, redaction and request security middleware; make policy read-only; give the transcript tab empty states; scope the strip (V2-01, V1-22, V4-16, V3-31, V2-15).
- L477-479: replace with measurable criteria (V4-04).
- Milestone 2 deliverables: limit the drivers; separate or defer the JSONL dropbox; name the interactive simulator (V1-12, V4-17).
- L490: split into hermetic, replay and human-run criteria. Proposed wording: "holds a gated call until the operator decides or the gate expires; on expiry the call is denied and the card shows expired" and "shows estimated token and cost figures with their source" (V1-18, V4-07).
- L491-494: rewrite with oracles. L493 proposed wording: "stops each active session at its next tool call and shows which sessions have been reached" (V4-05, V4-07).
- Add the explicit V1 cut and defer list (V4-17).

**Section 8, test plan**

- Replace the single command with test tiers and a defined `make test`; run with and without cgo (V4-06, V4-02).
- Item 2: the oracle is the per-event output contract table; fixtures are recorded and version-stamped; cover every installed event and the rows that print nothing (V1-03, V4-01).
- Item 4: add expiry, late click, daemon restart and several concurrent gates (V1-01).
- Item 6: split by milestone and add a Milestone 1 browser smoke (V4-03).
- Add tests for the installer, the API security suite, migrations and recovery, stream reconnect and accessibility (V1-07, V1-22, V2-17, V2-02, V3-28).

## 8. Open questions that need a live spike

No Claude Code session was started in this review, so the first group rests on documentation only. V4-07 proposes five spikes (S1 to S5) run by a person with an authenticated CLI, scheduled in Milestone 0; V1-18 proposes one human-run checklist to carry them. Two owner decisions gate this work: who runs the sessions (V4-07) and how they authenticate and what they may spend (V1-18).

**A. Human-run Claude Code session**

| # | Question | Findings | Spike |
|---|---|---|---|
| 1 | What do real payloads look like for every installed event, and does Claude Code act on the output contract as documented? | V1-03, V4-01 | S1 |
| 2 | Timeout, crash and missing-binary behaviour with and without `onFailure`. Documented, so this is confirmation. Code Mode differs (a timed-out PreToolUse hook refuses the call), so test per mode. | V1-01, V1-02 | S2 |
| 3 | Does PreToolUse deny plus `continue: false` end the turn? The reference says the stop "doesn't apply when the permission check refuses a `PreToolUse` call". | V1-04 | S2 |
| 4 | What does a hook `ask` do in `bypassPermissions` and `dontAsk`? | V1-01 | S2 |
| 5 | Do hook timeouts above 600 s work? No maximum is documented. | V1-01 | S2 |
| 6 | Does the terminal permission dialog stay answerable while a PermissionRequest hook waits? Is an `AskUserQuestion` hidden in the terminal while a hook holds it? | V1-09 | S3 |
| 7 | Can a reply reach an idle session through `asyncRewake` or a Stop hold? How do resume and process kill behave (SIGTERM on an interactive session; whether a hook's parent PID is the Claude Code process)? | V1-09, V1-10 | S4 |
| 8 | Which cost source is usable: does the status line run in `-p` mode and include subagents, and how do OpenTelemetry totals compare with the transcript estimate on the same session? | V1-08 | S5 |
| 9 | What is the per-call hook latency on the real binary? | V1-19 | S5 |
| 10 | Do native HTTP hooks accept loopback URLs? | V1-16 | - |
| 11 | Which local settings file does a linked-worktree session read, and where is it in a bare-repository layout? Do hooks in the main checkout's local settings fire inside a linked worktree? | V1-07, V2-25 | - |
| 12 | Does ConfigChange fire for the edit that removes it? Does the end-to-end self-approval bypass work as reasoned? | V1-05 | - |
| 13 | Do PreToolUse hooks of one parallel batch run concurrently? | V2-10 | - |
| 14 | Is the repository's guard hook active in a linked-worktree session once the agent rules are tracked? | V4-12 | - |

**B. SQLite driver spike (needs dependency approval first)**

- Hook start-up and package init cost with `modernc.org/sqlite` linked, binary size, build time and the four cross-builds (V2-29, V2-21, V1-19).
- Behaviour of the driver under `-race` in ordinary WAL use (V4-02).
- The file mode the Go driver gives a new database, WAL and SHM file (V2-19).
- WAL on a WSL2 path under `/mnt/c` (V2-16).

**C. Live GitHub (API calls were out of bounds)**

- Whether a required check that has never reported appears in the rollup (V3-15).
- The audit endpoints against a real repository at different permission levels (V3-09).
- This repository's visibility, which decides whether push protection applies to token-shaped fixtures (V1-22).

**D. Browser, tooling and operating system**

- Whether an event stream passes through the Vite dev proxy unbuffered (V2-02, V2-27).
- Whether a browser resolving `localhost` can reach a different process on `[::1]:4310` while the daemon binds IPv4 loopback only (V1-23).
- Safari and Firefox handling of public-to-loopback requests (V1-06).
- Playwright launching its pinned Chromium on this Arch-based machine (V4-03).
- TypeScript 7.x typing of JSON imports (V2-09).
- Whether React 19 blocks `javascript:` URLs; the recommendation does not rely on it (V3-22).
- Path case handling on case-insensitive macOS volumes (batch 3 verifier notes).
