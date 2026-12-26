# Signalbox — Build Specification

> **Signalbox — Mission control for your AI swarms.**  
> Implementation-ready product and engineering specification for a local-first, harness-agnostic Agentic Swarm Control Plane (Go daemon + React UI, with turnkey Claude Code hook integration). Designed to be handed directly to an LLM or engineering team to build V1 and extend cleanly into V2/V3.

---

## 1. Product Thesis & Core Operating Rules

Most multi-agent UIs optimize for the **execution plane** (terminal panes, raw chat transcripts, or novelty office avatars). Beyond 3–4 concurrent agents, execution-plane UIs fail because the operator's scarce resource is **attention**, not screen real estate.

**Signalbox** optimizes for the **control plane**: mission control for your AI swarms—a single high-signal workspace where an operator triages human decisions, verifies structured proof before code advances, detects runaway spend or conflicting edits early, and enforces scoped emergency stops across any mix of agent harnesses (Claude Code, Codex, Grok Build, or custom scripts).

### Non-Negotiable Operating Rules
1. **Zero-Transcript Triage:** Never require the operator to read a raw transcript to answer a yes/no, multiple-choice, or approval question. Every escalation arrives as a structured card containing the exact ask, blast radius, proof state, and one-click resolution controls.
2. **Proof Before Green Light:** Code promotion / merge approvals require structured check proof (`build`, `test`, `lint`, diff stats). Missing CI renders as an explicit warning—never a silent pass.
3. **SHA-Pinned Approvals:** Every code-affecting approval is bound to the exact git `headSha` the operator reviewed. If an agent pushes new commits while an escalation is open, one-click approval is automatically invalidated until re-reviewed.
4. **Honest Guardrails (Observed vs. Enforced):** The UI must clearly distinguish between *observed* guardrails (e.g., auditing GitHub branch protection and commit/PR identities) and *enforced* guardrails (e.g., blocking a runner hook, firing a budget circuit breaker, or signaling a managed worker process). Never claim an enforcement guarantee the local runtime cannot actually back.
5. **Per-Repo Isolation:** Tasks, locks, audit logs, budgets, and context remain strictly partitioned by `repoId`. Rules, transcripts, or state from one repository must never bleed into another.

---

## 2. Architecture & Technology Stack

### Deployment Model: Local-First Web App + Local Daemon
Build Signalbox as a **local background daemon serving a responsive web UI** (not a macOS-only native app).
- **Why:** Supports macOS, Linux, WSL2, and headless remote devboxes (via SSH port-forward or Tailscale); powers the V2 mobile/wall glanceable view from the same codebase; and enables fast iteration on dense, keyboard-driven operational interfaces.
- **Network Binding:** Bind strictly to `127.0.0.1` by default. Support an opt-in `--lan` / `--bind` mode protected by a generated bearer token for phone/wall-display access over LAN or Tailscale.

### Technology Stack & Single-Binary Architecture
- **Backend / Collector Daemon (Go 1.23+):**
  - Standard library `net/http` (using Go 1.22+ method/path routing) or `go-chi/chi` for clean HTTP + SSE handling.
  - Pure-Go SQLite (`modernc.org/sqlite`) in WAL mode—**no CGO required**, making cross-compiled macOS/Linux binaries trivial.
  - Concurrency: goroutine-per-repo isolated watchers with panic recovery, `context.Context` deadlines on all `git`/`gh` subprocess calls and long-poll hook gates, and an in-process fan-out broker for SSE streams.
  - **Single-Binary Packaging (`embed.FS`):** Production builds embed `web/dist` directly inside the compiled `signalbox` Go binary (`go build ./cmd/signalbox`). In development, Vite proxies `/api/*` to the Go daemon (`127.0.0.1:4310`).
- **Frontend UI (React + TypeScript):**
  - React 19, TypeScript, Vite, Tailwind CSS, lightweight state store (Zustand or React Query + SSE subscriber). Avoid heavy UI component frameworks that obscure dense information layouts.
- **CLI Subcommands (Built into the Single `signalbox` Binary):**
  - `signalbox serve [--port 4310] [--simulate] [--lan]` — Starts the local daemon and serves the embedded Signalbox React UI.
  - `signalbox hook <event>` — Fast (~5ms startup), zero-dependency native hook handler invoked directly by **Claude Code** (`SessionStart`, `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `Notification`, `Stop`). Reads Claude Code's stdin JSON payload, inspects git/worktree/transcript state, enforces pause/permission gates, and returns Claude Code's exact stdout JSON hook contract.
  - `signalbox init-claude [--global | --repo]` — Installs or prints the `.claude/settings.local.json` (or `~/.claude/settings.json`) hook configuration pointing to the `signalbox` binary.
  - `signalbox repo add <path>` / `signalbox status` — Registers repositories and inspects live fleet status from the terminal.
- **Repository Layout:**
  ```text
  cmd/signalbox/           # CLI entrypoint (serve, hook, init-claude, repo, status)
  internal/
    api/                   # HTTP handlers, SSE broker, auth middleware
    claude/                # Claude Code hook protocol, transcript JSONL token/cost parser
    collectors/            # Git worktree watcher, GitHub gh/API guardrail poller, JSONL dropbox
    domain/                # Canonical Go domain structs & validation
    policy/                # Merge gate evaluator, SHA pin check, budget & loop circuit breaker
    redact/                # Secret redaction filter
    simulator/             # Deterministic --simulate swarm generator
    store/                 # SQLite WAL persistence & migrations
  web/                     # React 19 + Vite + TypeScript + Tailwind SPA (embedded via embed.FS)
  ```

### System Components

```mermaid
flowchart LR
    subgraph Runners["Agent Harnesses (Claude Code Primary + Decoupled API)"]
        R1["Claude Code (via native signalbox hook CLI)"]
        R2["Codex / Custom Scripts (HTTP / JSONL)"]
        R3["Built-in Swarm Simulator"]
    end

    subgraph Environment["Local & GitHub Signals"]
        E1["Git Worktree Watcher"]
        E2["GitHub PR & Check Poller"]
    end

    subgraph Daemon["Signalbox Go Daemon (Single Binary)"]
        API["Ingestion & Control API (net/http + JSONL Watcher)"]
        CB["Policy & Circuit Breaker Engine"]
        DB["Pure-Go SQLite (WAL) + Redacted Audit Log"]
        SSE["SSE Fan-Out Broker"]
    end

    subgraph Clients["Embedded Signalbox React UI"]
        UI1["Desktop Mission Control UI"]
        UI2["Glanceable Mobile / Wall View (V2)"]
    end

    R1 & R2 & R3 -->|Events, Heartbeats, Long-Poll Gates| API
    E1 & E2 -->|Worktrees, Diffs, CI, Merge Queue| API
    API --> CB
    CB --> DB
    DB --> SSE
    SSE --> UI1 & UI2
    UI1 -->|Approve, Reply, Pause, Kill| API
    API -->|Hook Decision, Webhook, Signal| R1 & R2 & R3
```

---

## 3. Core Domain Model & Normalized Schema

Keep the UI completely decoupled from any specific agent harness by normalizing all inputs into one canonical JSON wire contract. Define canonical Go structs with strict `json:"..."` tags in `internal/domain/types.go` and mirror them in `web/src/types/api.ts` (verified via shared JSON fixture contract tests so Go and TypeScript never drift). Below is the canonical wire schema:

### 3.1 Enumerations & Primitives

```ts
// Workflow stage (where the task sits on the Swarm Board)
export type TaskStage =
  | 'queued'
  | 'working'
  | 'needs_you'
  | 'in_review'
  | 'done'
  | 'failed'
  | 'canceled';

// Orthogonal execution control state (pausing preserves the task's stage)
export type ControlState = 'running' | 'paused' | 'stopped';

// Collector-derived liveness and anomaly health
export type HealthState =
  | 'healthy'
  | 'stale'            // heartbeat older than staleThresholdSec
  | 'offline'          // heartbeat older than offlineThresholdSec
  | 'loop_suspected'   // repeated identical failure or high spend with zero diff delta
  | 'budget_exceeded'; // soft/hard USD or token cap breached

// Distinct human gate types (prevents deadlocking mid-task questions on CI)
export type EscalationKind =
  | 'permission'    // risky tool/command approval (e.g. migration, force push, network write)
  | 'decision'      // architecture/product ambiguity needing human choice or guidance
  | 'blocked'       // failing CI, stuck loop, missing env/context, merge conflict
  | 'merge_review'; // final PR/worktree gate requiring CI proof before green light

export type RiskLevel = 'low' | 'medium' | 'high' | 'critical';

export type CheckCategory = 'build' | 'test' | 'lint' | 'security' | 'custom';
export type CheckStatus = 'pass' | 'fail' | 'running' | 'missing' | 'skipped';

export type EnforcementMode = 'enforced_hook' | 'process_signal' | 'webhook' | 'advisory_only';
```

### 3.2 Core Entities

```ts
export interface RepoConfig {
  repoId: string;                 // e.g. "org/repo"
  displayName: string;
  localPath: string;
  defaultBranch: string;
  protectedGlobs: string[];       // e.g. [".github/workflows/**", "prisma/migrations/**", "**/auth/**"]
  dailyBudgetUsd: number | null;
  taskBudgetUsd: number | null;
  requireCiForMerge: boolean;
  mergeQueueAudit: {
    hasBranchProtection: boolean | null;
    hasMergeQueue: boolean | null;
    ciConfigured: boolean | null;
    ungatedBotsDetected: string[];       // e.g. ["dependabot[bot]"] if able to merge outside queue
    personalLoginMergesDetected: boolean;
    lastAuditedAt: string | null;
  };
}

export interface AgentIdentity {
  agentId: string;                // e.g. "codex-worker-3"
  agentRole: string;              // e.g. "backend-implementer", "test-fixer"
  harness: string;                // e.g. "claude-code", "codex", "custom", "simulator"
  gitAuthorName: string;
  gitAuthorEmail: string;
  githubActor: string | null;     // PR/commit actor
  isPersonalAccount: boolean;     // true if matches operator's configured personal GitHub handle
  tokenScopeSummary: string | null;
}

export interface DiffStat {
  filesChanged: number;
  insertions: number;
  deletions: number;
  changedFiles: string[];
}

export interface BlastRadius {
  riskLevel: RiskLevel;
  summary: string;                // 1-line human summary, e.g. "Modifies 4 files including auth middleware"
  sensitivePathsTouched: string[];
  externalSideEffects: string[];  // e.g. ["db_migration", "package_install", "git_push"]
}

export interface CheckProof {
  id: string;
  name: string;                   // e.g. "unit-tests", "typecheck", "eslint"
  category: CheckCategory;
  status: CheckStatus;
  required: boolean;
  commitSha: string | null;
  url?: string;
  summary: string;                // concise 1-line result, e.g. "142 passed, 0 failed (18s)"
  updatedAt: string;
}

export interface EscalationOption {
  id: string;
  label: string;                  // e.g. "Approve migration", "Use SQLite instead", "Retry with verbose logs"
  action: 'approve' | 'reject' | 'reply';
  payload?: string;
  style?: 'primary' | 'danger' | 'neutral';
}

export interface Escalation {
  id: string;
  taskId: string;
  repoId: string;
  kind: EscalationKind;
  urgency: 'normal' | 'high' | 'critical';
  title: string;
  promptForHuman: string;         // concise structured ask (<= 500 chars preferred)
  options: EscalationOption[];
  suggestedReply?: string;
  blastRadius: BlastRadius;
  expectedHeadSha: string | null; // required for permission/merge_review SHA pinning
  status: 'open' | 'resolved' | 'expired' | 'overridden';
  createdAt: string;
  resolvedAt?: string;
  resolution?: {
    action: 'approve' | 'reject' | 'reply' | 'override';
    note?: string;
    actor: string;
  };
}

export interface AgentTaskCard {
  id: string;
  repoId: string;
  branch: string;
  worktreePath: string;
  headSha: string | null;
  agent: AgentIdentity;
  title: string;
  stage: TaskStage;
  controlState: ControlState;
  healthState: HealthState;
  enforcementMode: EnforcementMode;
  currentStep: string;
  lastAction: string;
  lastActionAt: string;
  lastHeartbeatAt: string;
  startedAt: string;
  completedAt?: string;
  checks: CheckProof[];
  diffStat: DiffStat;
  blastRadius: BlastRadius;
  activeEscalationId: string | null;
  prUrl?: string;
  prNumber?: number;
  tokensIn: number;
  tokensOut: number;
  costUsd: number;
  budgetCapUsd: number | null;
  claimedPaths: string[];         // explicit or inferred active file globs
  conflictingTaskIds: string[];   // tasks touching overlapping paths in same repo
}

export interface SwarmControlAction {
  idempotencyKey: string;
  scope: 'agent' | 'repo' | 'fleet';
  targetId: string;               // taskId/agentId, repoId, or "fleet"
  action: 'approve' | 'reject' | 'reply' | 'override' | 'pause' | 'resume' | 'kill';
  escalationId?: string;
  expectedHeadSha?: string;       // server returns 409 if task headSha drifted
  note?: string;                  // required for "override" and fleet "pause"/"kill"
  actor: string;
  timestamp: string;
}

export interface TimelineEvent {
  id: string;
  repoId: string;
  taskId: string;
  type:
    | 'stage_changed'
    | 'check_updated'
    | 'escalation_opened'
    | 'escalation_resolved'
    | 'control_action'
    | 'budget_warning'
    | 'loop_detected'
    | 'lock_conflict'
    | 'milestone';
  summary: string;
  metadata?: Record<string, unknown>;
  createdAt: string;
}
```

### 3.3 SQLite Storage Requirements
- Enable `PRAGMA journal_mode = WAL;` and `PRAGMA foreign_keys = ON;`.
- Tables: `repos`, `tasks`, `escalations`, `checks`, `timeline_events`, `audit_log` (append-only), `transcript_chunks` (opt-in, redacted before insert, partitioned by `repoId`), `control_commands` (outbound queue for runners polling control instructions).
- Never store raw credentials or tokens. Run all ingested payloads and transcript chunks through a **secret redaction filter** (matching `ghp_`, `github_pat_`, `sk-`, `AKIA`, `Bearer `, private key blocks, and high-entropy env secrets) before writing to disk.

---

## 4. Runner Integration, Ingestion & Enforcement Protocol

**Claude Code** is the primary first-class harness via a compiled Go CLI hook handler (`signalbox hook <event>`), while the underlying HTTP API and JSONL dropbox remain completely harness-agnostic so Codex, Grok Build, or custom scripts plug into the same normalized control plane.

### 4.1 Turnkey Claude Code Integration (`signalbox hook <event>`)
Instead of fragile shell scripts relying on `jq`/`curl`, the compiled `signalbox` binary handles Claude Code lifecycle hooks directly (~5ms startup, zero runtime dependencies, automatic failover if the daemon is offline).

**Hook Lifecycle Mapping:**
| Claude Code Event | Command | Signalbox Behavior |
| :--- | :--- | :--- |
| `SessionStart` | `signalbox hook session-start` | Upserts an `AgentTaskCard` (`harness: "claude-code"`, `enforcementMode: "enforced_hook"`), auto-detects git repo, worktree path, branch, `headSha`, and `git config` identity, and flags personal-login usage. |
| `PreToolUse` | `signalbox hook pre-tool-use` | **1. Pause/Freeze Check:** Fast-polls daemon pause/freeze state (`task`, `repo`, or `fleet`). If paused or over hard budget cap, immediately returns a Claude Code deny decision (`permissionDecision: "deny"`, reason `"Paused by operator via Signalbox"`).<br>**2. Risk & Lock Gate:** Evaluates tool name/input against risky policies (destructive `Bash`, `git push`, DB migrations, writes to `protectedGlobs`, or files locked by another active worktree). If gated, opens a `permission` escalation with structured blast radius, blocks on `/api/v1/escalations/:id/wait`, and outputs Claude Code's `hookSpecificOutput` (`allow` / `deny` + operator note). |
| `PostToolUse` | `signalbox hook post-tool-use` | Sends a non-blocking heartbeat (`currentStep`, `lastAction`, refreshed `headSha`, touched paths). Incrementally tails Claude Code's `transcript_path` JSONL file (byte-offset tracked) to compute real `tokensIn`, `tokensOut`, cache tokens, estimated `costUsd`, and redacted opt-in transcript chunks. |
| `PostToolUseFailure` | `signalbox hook post-tool-failure` | Reports structured failure summary so Signalbox's loop detector catches repeated identical failures (e.g., >= 3 consecutive identical tool/test failures). |
| `Notification` | `signalbox hook notification` | Maps Claude Code `idle_prompt` / `permission_prompt` notifications into a `decision` or `blocked` escalation in the **Needs You Inbox**. |
| `Stop` | `signalbox hook stop` | Flushes final diff/token/cost stats and transitions the task to `in_review` (if an open PR is detected) or `needs_you` (awaiting operator review/next instruction). |

**Turnkey Setup (`signalbox init-claude`):**
Running `signalbox init-claude --repo` (or `--global`) merges the following hook configuration into `.claude/settings.local.json` (or `~/.claude/settings.json`):

```json
{
  "hooks": {
    "SessionStart": [{ "hooks": [{ "type": "command", "command": "signalbox hook session-start" }] }],
    "PreToolUse": [{ "matcher": "*", "hooks": [{ "type": "command", "command": "signalbox hook pre-tool-use", "timeout": 300 }] }],
    "PostToolUse": [{ "matcher": "*", "hooks": [{ "type": "command", "command": "signalbox hook post-tool-use" }] }],
    "PostToolUseFailure": [{ "matcher": "*", "hooks": [{ "type": "command", "command": "signalbox hook post-tool-failure" }] }],
    "Notification": [{ "hooks": [{ "type": "command", "command": "signalbox hook notification" }] }],
    "Stop": [{ "hooks": [{ "type": "command", "command": "signalbox hook stop" }] }]
  }
}
```
*Fail-safe behavior:* If the local Signalbox daemon is unreachable on `127.0.0.1:4310`, `signalbox hook` fails open for non-blocking heartbeats (logging a warning to stderr) and follows a configurable `--fail-mode=open|closed` policy (default `open` for dev ergonomics, `closed` for strict guardrail repos) for `PreToolUse` gates.

### 4.2 Local HTTP API (Harness-Agnostic Push + Blocking Gate)
| Method | Endpoint | Purpose |
| :--- | :--- | :--- |
| `POST` | `/api/v1/tasks/upsert` | Register or update a task card, agent identity, stage, and spend. |
| `POST` | `/api/v1/tasks/:id/heartbeat` | Lightweight liveness ping (`currentStep`, `lastAction`, `headSha`, `tokensIn`, `tokensOut`, `costUsd`). |
| `POST` | `/api/v1/tasks/:id/checks` | Push or update structured `CheckProof` items. |
| `POST` | `/api/v1/escalations` | Open a structured escalation (`permission`, `decision`, `blocked`, `merge_review`). |
| `GET` | `/api/v1/escalations/:id/wait?timeoutSec=300` | **Long-poll blocking gate.** Used by `signalbox hook pre-tool-use` (or any external wrapper) to block until the human resolves the card in the UI, returning `{ action, note, actor }`. |
| `GET` | `/api/v1/control/poll?taskId=...` | Fast-path check for pending `pause` / `resume` / `kill` / `reply` directives and repo/fleet freeze state. |
| `POST` | `/api/v1/control/actions` | UI submits a `SwarmControlAction` (validates `expectedHeadSha`, logs to `audit_log`, dispatches to runner driver). |
| `GET` | `/api/v1/stream` | SSE stream pushing incremental task, escalation, repo-audit, and metric deltas to the UI. |

### 4.3 JSONL Dropbox Watcher (Zero-SDK Fallback)
- Watch `~/.signalbox/inbox/*.jsonl` (configurable path). Any non-Claude script or custom runner can append newline-delimited JSON events (`heartbeat`, `escalation`, `check`, `transcript_chunk`) without managing HTTP clients.

### 4.4 Passive Environment Collectors (Zero-Config Value in Milestone 1)
1. **Git Worktree Watcher:** For each registered repo path, periodically run `git worktree list --porcelain`, `git rev-parse HEAD`, `git status --porcelain`, and `git diff --numstat <defaultBranch>...HEAD` via `exec.CommandContext`. Automatically surfaces active worktrees, modified file sets, diff stats, sensitive path matches (`protectedGlobs`), and **overlapping file edits across worktrees** (lock conflict detection).
2. **GitHub Poller:** Uses `gh` CLI (if authenticated) or optional GitHub API token to inspect open PRs matching active worktree branches, check-run statuses, branch protection / merge queue presence, PR author vs. operator's personal login, and external bots with merge permissions. Gracefully degrades to local-only mode if GitHub is unavailable, marking remote checks explicitly as `missing` (never `pass`).

### 4.5 Control & Emergency Stop Dispatch Drivers
When the operator triggers `pause`, `resume`, or `kill`:
1. **Repo / Fleet Queue Freeze:** Immediately sets a persistent freeze flag in SQLite; any `signalbox hook pre-tool-use` or runner calling `/wait` or `/control/poll` immediately receives a `paused` directive, halting further tool calls cleanly, and new `queued` tasks are held.
2. **Active Runner Dispatch (per task's `enforcementMode`):**
   - `enforced_hook` (default for Claude Code): Immediately resolves waiting `/escalations/:id/wait` calls with `deny`/`pause` and blocks the very next `PreToolUse` hook call with the operator's pause reason.
   - `webhook`: Sends signed `POST` to the runner's registered local callback URL.
   - `process_signal`: If the task was launched with a registered local PID/process group managed by the daemon, sends `SIGSTOP` (`pause`), `SIGCONT` (`resume`), or `SIGTERM` (`kill`). *Never signal unregistered arbitrary PIDs.*
   - `advisory_only`: Updates state and logs audit event, while displaying an explicit UI banner: *"Advisory pause only — runner does not support remote stop; halt local process manually."*

### 4.6 Automated Policy & Circuit Breaker Engine
Run on every heartbeat and check update:
- **Stale / Offline Detection:** Configurable defaults (`stale` after 5 min without heartbeat; `offline` after 15 min).
- **Loop Detection:** Flags `loop_suspected` and auto-opens a `blocked` escalation if a task records >= 3 consecutive identical check/tool failures OR burns > \$2.00 since the last commit/diff change.
- **Budget Circuit Breaker:** Warns at 80% of `taskBudgetUsd` or `dailyBudgetUsd`. At 100%, automatically triggers a scoped `pause` (blocking the next Claude Code `PreToolUse`), sets `healthState = 'budget_exceeded'`, and opens a `blocked` escalation allowing the operator to either raise the cap or kill the task.

### 4.7 Built-In Swarm Simulator (`--simulate`)
Ship a deterministic, interactive simulator mode (`signalbox serve --simulate`) in Go that creates 3 realistic repos, 8–12 agents across stages, live heartbeats, ticking token/USD spend, a personal-login guardrail violation, a missing-CI warning, a worktree file-overlap conflict, a mid-task Claude Code permission ask, a stuck-loop escalation, and a PR ready for merge review. Clicking Approve/Reject/Pause/Kill in simulator mode genuinely transitions simulated agents so anyone can evaluate or test the entire UX in 30 seconds.

---

## 5. User Interface & UX Specification

### Design Aesthetic & Ergonomics
- **Visual Direction:** Crisp, high-contrast operational control plane (Linear / Datadog / flight-deck minimalism). Dark mode default with clean light mode support. Monospace tabular numerals for costs, SHAs, timers, and diff counts.
- **Information Density:** Scannable at a glance. Use semantic status color tokens strictly for signal (green = verified pass, amber = warning/missing/stale, red = blocked/failed/violation/stop, blue = active working).
- **Keyboard-First Navigation:**
  - `g i` → Needs You Inbox | `g b` → Swarm Board | `g g` → Guardrails & Repos | `g m` → Spatial Map (V2)
  - `j` / `k` → Next / previous item
  - `Enter` → Open / close Evidence Drawer
  - `a` → Approve (only when eligible) | `r` → Focus reply box | `x` → Reject | `p` → Pause/Resume task
  - `Cmd/Ctrl + K` → Command Palette (jump to repo, filter agent, trigger scoped pause)

### 5.1 Persistent Global Header
Present on all desktop views:
- **Left:** **Signalbox** wordmark & rail-signal mark (with tooltip/empty-state tagline *"Mission control for your AI swarms."*) + Active Workspace/Repo switcher (All Repos or single repo filter) + Simulator Mode badge (when active).
- **Center (Cost & Throughput Strip — V1):** Today's merged count, median time to merge, average cost per merged task, reviewer pass rate (clean pass vs. override/reject), and total spend today vs. daily cap.
- **Right:**
  - `Needs You` badge count (splits e.g. `3 Decisions · 2 Blocked`).
  - **Scoped Emergency Stop Control:** High-visibility button opening a fast popover with three explicit scopes:
    1. *Pause Selected Task / Agent*
    2. *Freeze Repository Queue* (pick repo)
    3. *FREEZE ENTIRE FLEET* (requires 1-line reason + confirm click; shows active red banner across app with operator, reason, and timestamp while frozen, plus a `Resume Fleet` action).

### 5.2 View 1: Needs You Inbox (V1 — Default Landing View)
- **Layout:** Two clear sections (or tabs with counts): **Decisions** (`permission`, `decision`, `merge_review`) and **Blocked** (`blocked`, `loop_suspected`, `budget_exceeded`).
- **Sorting:** Default sort by *Urgency → Wait Time (longest waiting first) → Blocking Impact* (tasks holding locks other agents need bubble up).
- **Row Anatomy:**
  1. Left status rail + Escalation Type badge (`Permission`, `Design Call`, `Merge Gate`, `CI Failed`, `Stuck Loop`, `Budget Cap`) + wait timer (`waiting 6m`).
  2. Context line: `repoId` · `agent.agentId` (`agent.agentRole`) · Auth warning pill if `isPersonalAccount === true` (`Personal Login!`).
  3. The Ask: Concise `title` + `promptForHuman`.
  4. Proof & Blast Radius Strip: Blast radius badge (`High · 4 files · +128/-41 · touches auth/`), inline check dots (hover reveals summary; missing CI shown as explicit amber `? No CI`).
  5. Action Bar:
     - Structured one-click buttons from `escalation.options` OR standard `Approve` / `Reject` / inline editable `Reply` (pre-filled with `suggestedReply` when present).
     - **Merge Gate Guard:** On `merge_review` escalations, `Approve` is disabled if any `required` check is `fail`, `running`, or `missing`, or if `expectedHeadSha !== task.headSha`. Show exact reason on hover/inline, and offer `Override with reason…` (opens 1-line modal requiring justification, recorded in `audit_log`) or `Review new commits` if SHA drifted.
     - Clicking anywhere on the row opens the **Evidence Drawer** without losing scroll position.

### 5.3 View 2: Swarm Board (V1)
- **Columns (5):** `Queued` | `Working` | `Needs You` | `In Review` | `Done`.
- **Paused/Stopped Treatment:** Do **not** hide paused tasks in a separate column that destroys stage context. Render a clear `PAUSED` or `STOPPED` overlay strip on the card inside its current column, and provide a quick filter bar (`All`, `Active Only`, `Paused/Stopped`, `Warnings/Conflicts`, by Repo, by Harness).
- **Card Anatomy (Zero Chat Clutter):**
  - Header: `repoId` + `agentId` + Personal-Login warning dot if flagged.
  - Body: `title` + 1-line `currentStep`.
  - Footer telemetry: Heartbeat age (`12s ago`, turns amber/red if stale/offline), Spend (`\$1.42 / \$5.00` mini progress bar), Check dots (`build`, `test`, `lint`), Lock-Conflict badge if `conflictingTaskIds.length > 0`.

### 5.4 View 3: Evidence Drawer (V1)
Right-hand slide-over panel (width ~520–640px, resizable) triggered from either the Inbox or Swarm Board.
- **Sticky Drawer Header:** Task title, repo, branch, short `headSha`, agent identity + enforcement mode badge, PR link, and single-task `Pause` / `Resume` / `Kill` button.
- **4 Tabs:**
  1. **Proof (Default):**
     - Guardrail Checklist: Agent identity check (scoped bot vs. personal login), Merge queue status, SHA freshness check, Blast radius & sensitive paths touched.
     - Structured Checks list: Required checks pinned at top (`pass` / `fail` / `running` / `missing` with explicit warning banner if CI is absent), links to CI logs, 1-line summaries.
     - Diff Summary + expandable syntax-highlighted unified diff (loaded on demand from local git worktree).
     - Sticky bottom Action Bar (identical gating rules to Inbox).
  2. **Worktree & Locks:**
     - Local worktree path, branch, base branch, HEAD SHA, list of modified files, explicitly claimed path globs, and highlighted overlap warnings against any other active task in the same repo.
  3. **Timeline:**
     - Reverse-chronological structured `TimelineEvent` stream (stage transitions, check results, escalations, pauses, budget alerts). Zero raw terminal spam.
  4. **Raw Transcript (Opt-In Fallback):**
     - Collapsed behind a deliberate tab click; lazy-loaded and virtualized, with search and automatic secret redaction indicators (`[REDACTED]`).

### 5.5 View 4: Guardrails & Repo Economics Panel (V1)
Dedicated view (accessible from top nav) summarizing per-repo health:
- **Identity & Merge Gate Audit Table:** Per repo, displays branch protection status, active merge queue status, detected ungated bots, personal-login merge alerts, and missing CI alerts.
- **Economics & Throughput Breakdown:** Rolled up by repo and day: PRs merged, median time to merge, total spend, cost per merged ticket, reviewer clean-pass rate vs. override/reject rate.
- **Policy Controls:** Editable per-repo `taskBudgetUsd`, `dailyBudgetUsd`, `protectedGlobs`, and `requireCiForMerge` toggle.

### 5.6 V2 Views (Post-V1)
- **Project Folders & Spatial Map:**
  - Collapsible per-repo sidebar/folders showing exact `Needs You` counts even while collapsed.
  - Interactive node/edge graph showing repos → active worktrees → shared file/claim lock edges and cross-agent handoff dependencies. Highlights overlapping path claims in red before a second agent is assigned.
- **Worktree & Claims Lock Board:**
  - Dedicated conflict matrix showing active path claims per repo and pre-flight warning check (`POST /api/v1/locks/check`) before launching a new agent on overlapping paths.
- **Glanceable Mobile & Wall View (`/glance`):**
  - Read-only, zero-horizontal-scroll layout optimized for phone portrait (`375px`) and secondary wall monitors (`1080p` kiosk mode).
  - Shows: Fleet state banner, Active agents count, Needs You count (Decisions vs. Blocked), PRs merged today, Total spend today, and top urgent Needs You items with deep links directly into `/inbox?escalation=<id>`.

### 5.7 V3 / Later
- **Structured Audit & Replay:** Filterable timeline explorer by repo, agent identity, escalation outcome, and override reason—strictly isolated per repo.
- **Desktop Menu-Bar Companion:** Lightweight Tauri or macOS menu-bar tray showing live `Needs You` count, native OS notifications, and 1-click Emergency Stop.
- **External Attention Webhooks:** Push `Needs You` and `Budget Exceeded` alerts to Slack/Discord/ntfy.

---

## 6. Security, Safety & Reliability Requirements

1. **Authentication & Binding:** Default listen address `127.0.0.1:4310`. If bound to a non-loopback interface, require a cryptographically random bearer token (`Authorization: Bearer ...` or session cookie) and print a warning on startup.
2. **Idempotent Control Actions:** Deduplicate `SwarmControlAction` by `idempotencyKey` so double-clicks or retries never execute duplicate approvals or double-posts.
3. **SHA Conflict Rejection:** Return HTTP `409 Conflict` with `{ error: "HEAD_SHA_MISMATCH", expected, actual }` whenever an `approve` or `merge_review` action targets an outdated commit SHA.
4. **Input Validation & Redaction:** Decode JSON strictly (`DisallowUnknownFields`) with explicit Go domain validation; redact known secret patterns prior to SQLite persistence and before emitting SSE events.
5. **Graceful Degradation:** If `git` or `gh` commands fail or time out for one repo, isolate the error to that repo's health banner without crashing the daemon or blocking other repos.

---

## 7. Phased Build Plan & Acceptance Criteria

### Milestone 1 (Weekend 1): Read-Only Control Plane + Go Collectors + Simulator
**Deliverables:**
- Go module + React Vite scaffold (`cmd/signalbox`, `internal/*`, `web/`) with `modernc.org/sqlite` WAL schema, `embed.FS` single-binary build, and `Makefile` dev workflow.
- Built-in Go **Swarm Simulator** (`signalbox serve --simulate`) generating multi-repo tasks, heartbeats, check states, escalations, spend ticks, and a lock conflict.
- Passive **Git Worktree Watcher** and **GitHub Guardrail Poller** (`gh` CLI integration with graceful offline fallback).
- Live SSE fan-out stream from Go daemon to React UI.
- **Swarm Board** (5 columns), **Cost & Throughput Strip**, **Guardrails & Repo Economics Panel**, and read-only **Evidence Drawer** (all 4 tabs, including missing-CI warnings and personal-login flags).

**Acceptance Criteria:**
- Running `go run ./cmd/signalbox serve --simulate` (or the compiled `signalbox` binary with embedded UI) boots with zero external config and shows live updating cards, spend bars, and guardrail alerts within 3 seconds.
- Pointing Signalbox at a real local git repository with 2+ worktrees automatically populates cards with live diff stats, branch/SHA, and flags overlapping modified files.
- Missing CI on a PR renders an explicit amber/red warning—never a green check.

### Milestone 2 (Weekend 2): Interactive Needs You Inbox, Claude Code Hooks & Scoped Emergency Stop
**Deliverables:**
- **Needs You Inbox** (default landing route `/inbox`) split into Decisions and Blocked, sorted by urgency/wait time, with full keyboard triage (`j`/`k`, `a`, `r`, `x`, `Enter`, `Cmd+K`).
- Interactive **Evidence Drawer** actions with **SHA-pinned approval gating** and **Override with reason** flow.
- Native **Claude Code Hook CLI** (`signalbox hook session-start|pre-tool-use|post-tool-use|post-tool-failure|notification|stop`) + `signalbox init-claude` installer + incremental Claude Code `transcript_path` token/cost parser + blocking long-poll endpoint (`GET /api/v1/escalations/:id/wait`) + JSONL dropbox watcher.
- **Scoped Emergency Stop** (agent, repo queue, entire fleet) with enforcement drivers (`enforced_hook`, `webhook`, `process_signal`, `advisory_only`) and audit logging.
- **Policy & Circuit Breaker Engine** (stale/offline detection, stuck-loop heuristic, automatic budget cap pause).

**Acceptance Criteria:**
- Running `signalbox init-claude --repo` and launching a real Claude Code session automatically creates a card in Signalbox, streams real token/cost updates from `transcript_path`, and blocks risky `PreToolUse` calls until the operator clicks Approve/Deny in the Needs You Inbox.
- Attempting to approve a `merge_review` escalation while a required check is `fail` or `missing` is blocked in both UI and API unless `action: 'override'` with a non-empty `note` is provided.
- Advancing a task's `headSha` after an escalation opens causes a stale approval request to return HTTP `409` and prompts the UI to refresh the diff.
- Triggering `FREEZE FLEET` pauses all running tasks (immediately denying any active Claude Code session's next `PreToolUse` hook), logs actor + reason + timestamp in `audit_log`, displays the persistent frozen banner, and holds queued work until explicitly resumed.
- Exceeding a task's `taskBudgetUsd` automatically pauses the task and creates a `budget_exceeded` Blocked card in the Needs You Inbox.

### Milestone 3 (V2): Project Folders, Spatial Map, Lock Board & Glanceable Companion
**Deliverables:**
- Collapsible Project Folders sidebar with live collapsed `Needs You` counts.
- Interactive Spatial Dependency & Worktree Lock Graph (highlighting overlapping path claims and handoffs) + pre-flight lock check endpoint (`POST /api/v1/locks/check`).
- Responsive read-only `/glance` view (zero horizontal scroll at `375px` width and `1080p` wall display) with deep links to `/inbox?escalation=<id>` and optional bearer-token LAN access.

**Acceptance Criteria:**
- Mobile viewport (`375x812`) renders `/glance` with zero horizontal overflow, live SSE updates, and working deep links back to desktop/mobile Inbox items.
- Two tasks editing or claiming overlapping files in the same repo render a visible conflict edge on the Spatial Map and a conflict badge on both Swarm Board cards.

---

## 8. Automated Test Plan (Required Before Completion)

The implementing agent/team must include automated tests (`go test -race ./...` + frontend tests) covering:
1. **Go Schema, Contract & API Unit Tests:** Strict JSON decoding, Go↔TypeScript fixture contract parity, idempotency deduplication, SHA mismatch (`409`), and secret redaction filter on transcripts/events.
2. **Claude Code Hook & Transcript Parser Tests:** Golden fixture tests piping sample Claude Code `SessionStart`, `PreToolUse`, `PostToolUse`, `PostToolUseFailure`, `Notification`, and `Stop` JSON payloads into `internal/claude`, verifying exact stdout `hookSpecificOutput` format, fleet-freeze denial, and incremental JSONL token/cost calculation.
3. **Gate & Policy Engine Tests:** Merge gate blocks on `missing` or `fail` required check; override requires non-empty reason and writes to `audit_log`; mid-task `decision`/`permission` escalations are *not* deadlocked by missing CI; budget cap breach auto-pauses task; 3x identical check/tool failure triggers `loop_suspected`.
4. **Long-Poll Hook Integration Test:** Concurrent goroutine awaiting `/escalations/:id/wait` resolves immediately upon `POST /api/v1/control/actions` (verified under `-race`).
5. **Worktree Overlap Test:** Temporary git repo (`t.TempDir()`) with two worktrees modifying the same file triggers lock conflict detection.
6. **Single-Binary & UI E2E Smoke Tests (Playwright):** Verify production Go binary serves embedded React assets, keyboard navigation in Needs You Inbox, Evidence Drawer tab switching, SHA drift invalidation banner, and Fleet Emergency Stop + Resume cycle in Simulator mode.
