# Signalbox V1 plan: index and state

Status on 2026-12-27: 17 of 181 tasks are ticked: M0-01 to M0-15, M0-45 and M1-13. Gates M0-16, M0-17 and M0-18 are marked `[~]`: each has its record below, and each waits for a person. Gate M0-42 is open and has a Needs decision note below. No task is in progress. Nothing is pushed. Next: the tasks that the record of gate M0-18 opens, in checklist order, starting with M0-19.

## How to use this plan

1. Take the first unticked task whose dependencies are met. Skip a task in the "In progress" table, or one that has a worktree or a branch (`git worktree list`, `git branch --list <branch from the card>`). Checklist order is a valid order. Ids are never renumbered, so late tasks such as M0-45 and M1-48 sit where their dependencies put them.
2. `[x]` means done and merged into `develop`. `[~]` means that the approval or the local part is done and a person's part is open. A dependency is met by `[x]`, or by `[~]` when its record names the task it opens. `plan.md` section 1 lists the lines that can carry `[~]`.
3. Read the card in `tasks/v1-plan/cards-M<n>.md`, then the area spec it names. The cards are the source of truth. State the risk and the reason before editing.
4. Work under `AGENTS.md`, in unattended mode while the standing approval holds: one branch and one linked worktree per task, cut from the current `develop`; test first; red and green runs recorded in `tasks/<task-id>/todo.md`.
5. A person's step in a task whose title starts with "Gate:" is done only by that person. Record the outcome here, with the date and their words.
6. A high-risk task starts only after the gate that approves its area spec. Dependencies need gate M0-17.
7. A task branch does not edit this file. The orchestrating session ticks the line and updates "Resuming From Here" after the merge into `develop`, in batches. No parallel work that touches the contract before M1-05.
8. The merge into `develop` takes the place of the pull request. Before it, the done list of `plan.md` section 1 holds. A high-risk branch is merged only after the independent review has run and its blocking findings are closed.

Conventions, decisions, dependencies and risks: `tasks/v1-plan/plan.md`. Findings: `tasks/v1-plan/spec-review.md`.

## Standing approval (2026-12-26)

The owner wrote: "Accept this as my blanket approval for this project. Continue till completion of all of the work". How the receiving session reads it is in `plan.md` section 1; the owner confirmed that reading on 2026-12-26 (record of gate M0-17). In short:

- Given: approval-only gates (M0-16, M0-18, M2-02, the approval part of M2-41); gate M0-17 without the 18 rows and questions 3 to 8 named under Decisions, and without the row `sqlite3`, which the sheet gained on 2026-12-27; decision defaults with the exceptions of `plan.md` section 1; CI requests; local commits.
- Not given: pushing, pull requests, merging into `main`, protected operations, editing `AGENTS.md` or hooks, `init-claude` on a real checkout or home, Claude Code sessions with the owner's credentials.
- Still needs a person: the worktree check of M0-16, M0-42, M0-43, M1-47, M2-68, and the recovery plans of M0-18 (store), M2-02 (control plane) and M2-41 (installer). Work on the store and the control plane continues locally meanwhile; no installer code starts before its plan is confirmed.
- Work is local: task branches merged into the local `develop` branch. Nothing is pushed.

## Decisions (defaults that apply under the standing approval, as the session reads it; the owner may change any)

Options and trade-offs: `plan.md` section 2. Waiting on the owner: D-01, because the session changed its default on 2026-12-26; questions 3 to 8 of the dependency sheet (D-03); and 16 of the 18 rows of that sheet that the plan did not name when the approval was given, among them the 13 further Go modules of the SQLite driver (gate M0-17). Since 2026-12-27 also the row `sqlite3`, which makes 17 open rows, and whether two Purpose cells of that sheet change (record of gate M0-17). The owner approved the other two of the 18 on 2026-12-26, in answer to the session's question: `@axe-core/playwright` (M1-45) and `actions/setup-node` (M0-41).

- D-01 Delivery process, and what counts toward 400 lines? Default: gated milestones, batch-approved area specs, owner merges into `main`; only production code counts, and tests and Markdown are reported. Changed from "test code counts" on measured sizes; the owner may restore that. (M0-18)
- D-02 Track the agent rules in git now? Default: yes, done with commit `79d014f`; no Stop hook yet. (M0-16)
- D-03 Toolchain and dependencies? Default: Go 1.27, `modernc.org/sqlite`, npm with 14 packages (`@types/node` is question 8 of the sheet, default "not added"), a release-age window of 7 days, no router or state library. (M0-17)
- D-04 What does V1 leave out? Default: the twelve items in `plan.md` section 9 move to M3. (M0-18)
- D-05 Build shape, simulator isolation, accessibility bar? Default: embed with placeholder, simulator on its own database, WCAG 2.2 AA. (M0-18)
- D-06 What is a task card and a repository? Default: one card per registered repo, worktree and branch; sessions attach. (M0-18)
- D-07 Lifecycle and attention rules? Default: `needs_you` means an open escalation; overlaps warn only. (M0-18)
- D-08 How is git run safely? Default: shadow git directory if spike M1-15 proves it, else names-only plumbing with a private copy of the index. (M0-18)
- D-09 Access and trust model? Default: cooperative agent, request checks from the first endpoint, operator session from M2. (M0-18)
- D-10 Hook architecture and Claude Code support? Default: thin hook, minimum 2.1.295, tested on 2.1.358. (M2-41)
- D-11 Gate lapse and fail mode? Default: a lapsed gate denies; fail mode open, closed is explicit. (M2-02, M2-41)
- D-12 Meaning of pause, kill, reply and relay? Default: stop turn or hold; Kill is a lock-out; reply only on a pending gate. (M2-02, M2-41)
- D-13 Approval pinning and merge review? Default: client-held reviewed SHA; Approve is a recorded verdict. (M2-02)
- D-14 What counts as proof? Default: absence is `missing`; runner-reported checks do not satisfy the gate. (M2-02)
- D-15 Cost source, budgets, loop detection? Default: labelled transcript estimate; task cap only; loops flag without pausing. (M2-02, M2-41)
- D-16 Installer scope and live validation? Default: print by default, `--write --repo` only, a person runs the live checks. (M2-41)

## M0 · Foundation and walking skeleton

- [x] M0-01 · Create the Go module and the CLI skeleton (routine, M; depends: none)
- [x] M0-45 · Add the build targets and complete the ignore file (routine, S; depends: M0-01)
- [x] M0-02 · Create the decision-record directory, index and template (routine, S; depends: none)
- [x] M0-03 · Add the injected clock and the test tier conventions (routine, M; depends: M0-45)
- [x] M0-04 · Implement the double-star path matcher (routine, M; depends: M0-01)
- [x] M0-05 · Implement the git plumbing output parsers (routine, M; depends: M0-01)
- [x] M0-06 · Build the development-only hook payload recorder (routine, M; depends: M0-45, M0-03)
- [x] M0-07 · Write the Claude Code spike checklist (routine, M; depends: M0-06)
- [x] M0-08 · Draft the dependency baseline sheet (routine, S; depends: M0-02)
- [x] M0-09 · Draft the foundation and CI area spec (routine, M; depends: M0-02, M0-03)
- [x] M0-10 · Draft wire contract v1: conventions, entities and field ownership (routine, L; depends: M0-02)
- [x] M0-11 · Draft wire contract v1: routes, error codes and the stream protocol (routine, L; depends: M0-02, M0-10)
- [x] M0-12 · Draft the identity and lifecycle tables (routine, M; depends: M0-02, M0-10)
- [x] M0-13 · Draft the store and data-directory area spec (routine, L; depends: M0-02, M0-10)
- [x] M0-14 · Draft the security baseline area spec (routine, L; depends: M0-02, M0-11)
- [x] M0-15 · Draft the collectors area spec (routine, M; depends: M0-02, M0-05, M0-12)
- [~] M0-16 · Gate: track the agent rules and the plan in git (high, S; depends: none)
- [~] M0-17 · Gate: approve the dependency baseline (high, S; depends: M0-08)
- [~] M0-18 · Gate: approve the foundation specs and the delivery process (high, S; depends: M0-09, M0-10, M0-11, M0-12, M0-13, M0-14, M0-15, M0-16)
- [ ] M0-19 · Add the Go CI workflows (high, M; depends: M0-45, M0-03, M0-17, M0-18)
- [ ] M0-20 · Implement the wire primitives: ids, timestamps, money and token counts (high, M; depends: M0-18)
- [ ] M0-21 · Implement the skeleton wire types, the error envelope and golden fixtures (high, M; depends: M0-20)
- [ ] M0-22 · Build the TypeScript type generator and the drift check (high, M; depends: M0-21)
- [ ] M0-23 · Implement the data directory, the instance lock and the runtime file (high, M; depends: M0-18)
- [ ] M0-24 · Open the SQLite store with writer and reader handles (high, M; depends: M0-17, M0-18, M0-23)
- [ ] M0-25 · Implement the migration runner with backup and version refusal (high, M; depends: M0-24)
- [ ] M0-26 · Measure the binary with the driver linked (routine, S; depends: M0-24)
- [ ] M0-27 · Implement the redaction package with its corpus (high, M; depends: M0-18)
- [ ] M0-28 · Build the HTTP server skeleton with JSON errors and ordered shutdown (high, L; depends: M0-21)
- [ ] M0-29 · Add the request security middleware (high, M; depends: M0-28)
- [ ] M0-30 · Implement the stream broker (routine, M; depends: M0-21, M0-03)
- [ ] M0-31 · Add migration 0001 and the repo and task store (high, M; depends: M0-25, M0-21)
- [ ] M0-32 · Add the ingest service with redaction at the boundary (high, M; depends: M0-27, M0-30, M0-31)
- [ ] M0-33 · Serve the meta, snapshot and stream endpoints (high, M; depends: M0-29, M0-30, M0-32)
- [ ] M0-34 · Build the simulator core on the ingest service (routine, M; depends: M0-32)
- [ ] M0-35 · Wire `signalbox serve` with flags, lock and simulate isolation (high, L; depends: M0-23, M0-26, M0-33, M0-34)
- [ ] M0-36 · Scaffold the web workspace by hand (high, M; depends: M0-17, M0-18, M0-22; not before 2026-12-31T05:16Z)
- [ ] M0-37 · Embed the UI and add the static file handler (high, M; depends: M0-36, M0-33)
- [ ] M0-38 · Write the client store and the stream client (routine, M; depends: M0-36, M0-22)
- [ ] M0-39 · Render the first board view from the stream (routine, S; depends: M0-35, M0-37, M0-38)
- [ ] M0-40 · Add the Playwright harness and the skeleton smoke test (high, M; depends: M0-17, M0-39)
- [ ] M0-41 · Add the web and e2e CI jobs, the coverage gates and the acceptance table (high, M; depends: M0-19, M0-40)
- [ ] M0-42 · Gate: run the Claude Code spikes S1 to S5 (routine, M; depends: M0-06, M0-07)
- [ ] M0-43 · Gate: set branch protection and decide the `AGENTS.md` command update (high, S; depends: M0-41)
- [ ] M0-44 · Write the README quick start (routine, S; depends: M0-02, M0-41)
- [ ] M0-46 · Compare size estimates with actuals after M0 (routine, S; depends: M0-41)

## M1 · Contract freeze, collectors and the read-only control plane

- [ ] M1-01 · Complete the read-model wire types and fixtures (high, L; depends: M0-21, M0-38)
- [ ] M1-02 · Complete the request wire types and fixtures (high, M; depends: M1-01)
- [ ] M1-03 · Register the full v1 route table with the error catalogue (high, M; depends: M1-02, M0-33)
- [ ] M1-04 · Add decoding helpers for operator, ingest and Claude payloads (high, M; depends: M1-02, M1-03)
- [ ] M1-05 · Regenerate the TypeScript types and freeze contract v1 (high, S; depends: M1-03, M1-04, M0-22)
- [ ] M1-06 · Add migration 0002 for sessions, checks, escalations, timeline and audit log (high, M; depends: M0-31, M1-01, M1-05)
- [ ] M1-07 · Add migration 0003 for holds, idempotency keys, commands, spend, merges and settings (high, M; depends: M1-06)
- [ ] M1-12 · Implement the lifecycle reducer (routine, M; depends: M1-01, M1-05, M0-03)
- [ ] M1-08 · Implement the repo-scoped store queries and the card read model (high, L; depends: M1-07, M1-12)
- [ ] M1-09 · Add the ingest methods for sessions, checks, escalations, timeline and repo health (high, M; depends: M1-08, M0-32)
- [ ] M1-48 · Add field-scoped task updates and the lifecycle call to ingest (high, M; depends: M1-09, M1-12)
- [ ] M1-49 · Publish the composed task card and the M1 entities on the stream (high, M; depends: M1-05, M1-08, M1-09, M1-48, M0-33)
- [ ] M1-10 · Implement the append-only audit log store (high, M; depends: M1-06, M0-27)
- [ ] M1-11 · Add redacted structured logging (high, M; depends: M0-23, M0-27, M0-28, M0-35)
- [x] M1-13 · Build the hermetic git fixture helper (routine, S; depends: M0-03, M0-05)
- [ ] M1-14 · Implement the subprocess wrapper (high, M; depends: M0-18)
- [ ] M1-15 · Prove the git execution strategy against planted vectors (routine, M; depends: M1-13, M1-14)
- [ ] M1-16 · Implement the git runner with the allow-list and path policy (high, L; depends: M1-15, M0-44)
- [ ] M1-17 · Register repositories through the daemon and the CLI (high, M; depends: M1-04, M1-08, M1-10, M1-16)
- [ ] M1-18 · Enumerate worktrees and resolve task identity (high, M; depends: M1-17, M0-05, M1-12, M1-09, M1-48)
- [ ] M1-19 · Collect changed paths and diff statistics (high, M; depends: M1-18)
- [ ] M1-20 · Schedule git collection with isolation per repo (high, M; depends: M1-19, M1-11, M0-35)
- [ ] M1-21 · Detect overlaps and protected-path matches (routine, M; depends: M1-19, M0-04, M1-49)
- [ ] M1-22 · Build the fake `gh` helper and the `gh` runner (high, M; depends: M1-14)
- [ ] M1-23 · Poll pull requests and record merges (high, M; depends: M1-22, M1-18, M1-09)
- [ ] M1-24 · Map check runs to check proofs (high, M; depends: M1-23)
- [ ] M1-25 · Schedule GitHub polling with a rate reserve and offline fallback (high, M; depends: M1-20, M1-24)
- [ ] M1-26 · Record operator identity and the personal-login flag (high, M; depends: M1-23)
- [ ] M1-27 · Serve the task, repo, escalation and timeline read endpoints (high, M; depends: M1-05, M1-08, M1-03)
- [ ] M1-28 · Serve the pinned diff endpoints (high, M; depends: M1-19, M1-27)
- [ ] M1-29 · Compute fleet and repo-day metrics (high, M; depends: M1-23, M1-27, M1-49)
- [ ] M1-30 · Add the full simulator scenario set (routine, L; depends: M0-34, M1-09, M1-12, M1-21, M1-24, M1-29, M1-48)
- [ ] M1-31 · Add the simulator test controls (high, M; depends: M1-30, M1-03, M1-04, M1-27, M1-49, M0-35, M0-40)
- [ ] M1-32 · Build the design tokens and the status table (routine, M; depends: M1-05)
- [ ] M1-33 · Build the router and the app shell (routine, M; depends: M0-39, M0-40)
- [ ] M1-34 · Complete the client store with selectors and server time (routine, M; depends: M1-05, M0-38)
- [ ] M1-35 · Add the connection state machine and the offline banner (routine, M; depends: M1-33, M1-34, M0-40)
- [ ] M1-36 · Build the Swarm Board columns and cards (routine, M; depends: M1-32, M1-33, M1-34)
- [ ] M1-50 · Add the control "Pause live updates" (routine, S; depends: M1-35, M1-36)
- [ ] M1-37 · Add the board filter bar (routine, S; depends: M1-36)
- [ ] M1-38 · Build the Evidence Drawer shell and splitter (routine, M; depends: M1-36, M1-27)
- [ ] M1-39 · Build the Proof tab checklist and checks list (routine, M; depends: M1-38)
- [ ] M1-40 · Build the diff list and the unified diff renderer (routine, M; depends: M1-39, M1-28)
- [ ] M1-41 · Build the Worktree, Timeline and Transcript tabs (routine, M; depends: M1-38, M1-27)
- [ ] M1-42 · Build the Cost and Throughput strip (routine, S; depends: M1-29, M1-32, M1-33, M1-34)
- [ ] M1-43 · Build the Guardrails and Repo Economics view (routine, M; depends: M1-26, M1-29, M1-33, M1-42)
- [ ] M1-44 · Add the `signalbox status` command (high, S; depends: M1-17, M1-27)
- [ ] M1-45 · Add accessibility scans and keyboard runs (high, M; depends: M0-41, M1-35, M1-50, M1-37, M1-40, M1-41, M1-43)
- [ ] M1-46 · Add the Milestone 1 acceptance tests (routine, M; depends: M0-41, M1-20, M1-21, M1-25, M1-31, M1-36, M1-39, M1-43, M1-49)
- [ ] M1-47 · Gate: run the Milestone 1 manual checks (routine, S; depends: M1-44, M1-45, M1-46)

## M2 · Interactive control plane, Claude Code hooks and emergency stop

- [ ] M2-01 · Draft the control-plane area spec (routine, L; depends: M1-05, M1-07)
- [ ] M2-02 · Gate: approve the control-plane spec (high, S; depends: M2-01)
- [ ] M2-04 · Add the Unix socket listener for local clients (high, M; depends: M2-02, M0-23, M0-28, M1-17, M1-44)
- [ ] M2-03 · Add the operator session (high, M; depends: M2-02, M0-29, M0-23, M2-04, M0-35, M0-40, M1-35)
- [ ] M2-05 · Enforce capability classes and server-derived actors (high, M; depends: M2-03, M2-04, M1-04, M1-10)
- [ ] M2-06 · Implement task upsert and heartbeat ingest (high, L; depends: M2-05, M1-04, M1-09, M1-48, M1-49, M1-18, M1-20)
- [ ] M2-07 · Implement check and escalation ingest with validation (high, M; depends: M2-06, M1-17)
- [ ] M2-08 · Implement the escalation lifecycle and the waiter registry (high, L; depends: M2-07)
- [ ] M2-09 · Serve the escalation wait endpoint (high, M; depends: M2-08)
- [ ] M2-10 · Implement idempotent action transactions (high, M; depends: M1-07, M1-10, M2-05, M1-49)
- [ ] M2-11 · Resolve escalations with pins and audit rows (high, L; depends: M2-10, M2-08, M1-16)
- [ ] M2-12 · Evaluate the merge gate on the server (high, M; depends: M2-11, M1-24, M1-19)
- [ ] M2-13 · Open and re-pin merge reviews from the poller (high, M; depends: M2-12, M1-23, M1-29)
- [ ] M2-14 · Implement holds with precedence and persistence (high, M; depends: M2-10, M1-08, M1-27)
- [ ] M2-15 · Apply pause, resume and kill actions (high, M; depends: M2-14, M2-08, M2-09, M2-11)
- [ ] M2-16 · Serve the control poll and the command acknowledgement (high, M; depends: M2-15)
- [ ] M2-17 · Dispatch through the hook and advisory drivers (high, M; depends: M2-16, M2-11)
- [ ] M2-18 · Run the policy scheduler with stale and offline detection (high, M; depends: M1-12, M1-30, M2-08, M2-10)
- [ ] M2-19 · Detect loops from failure fingerprints (routine, M; depends: M2-18, M2-07, M2-11, M2-15)
- [ ] M2-20 · Trip the task budget breaker (high, M; depends: M2-18, M2-14, M2-11, M2-15)
- [ ] M2-21 · Add the audited repo policy and budget routes (high, M; depends: M2-10, M2-20, M0-04, M1-21, M2-11, M2-19)
- [ ] M2-69 · Give simulated tasks a head, a diff and a merge review (routine, M; depends: M2-13, M1-28, M1-31)
- [ ] M2-22 · Make the simulator respond to control actions (routine, M; depends: M2-13, M2-17, M2-20, M1-31, M2-69)
- [ ] M2-23 · Add the terminal freeze and resume commands (high, M; depends: M2-15, M2-04)
- [ ] M2-24 · Build the keyboard manager state machine (routine, M; depends: M1-34)
- [ ] M2-25 · Bind the shortcuts, the help overlay and the shortcut setting (routine, M; depends: M2-24, M0-40, M1-36)
- [ ] M2-26 · Build the API client with idempotency keys and error codes (routine, M; depends: M1-34, M2-03, M1-35)
- [ ] M2-27 · Build the Inbox list with sections and ordering (routine, M; depends: M2-24, M1-36, M2-25, M1-21, M1-35)
- [ ] M2-28 · Build the Inbox row anatomy (routine, M; depends: M2-27)
- [ ] M2-29 · Build the action bar with options and replies (routine, L; depends: M2-28, M2-26, M2-11, M1-40, M2-25, M1-50)
- [ ] M2-30 · Build the merge gate, override and SHA drift flows (routine, M; depends: M2-29, M2-12, M1-40, M1-50)
- [ ] M2-31 · Add the drawer actions and the permission request view (routine, M; depends: M2-30, M1-39, M2-13)
- [ ] M2-71 · Let the operator mark a task done (high, S; depends: M2-10, M2-31, M1-48)
- [ ] M2-32 · Build the shared stop dialog (routine, M; depends: M2-26, M2-15, M1-33, M1-35, M1-38, M2-24, M2-17, M1-50)
- [ ] M2-33 · Show the freeze banner with coverage and resume (routine, L; depends: M2-32, M2-17, M1-36, M1-50)
- [ ] M2-34 · Switch the landing route to the Inbox and add the badge counts (routine, M; depends: M1-31, M2-27, M2-25, M1-50)
- [ ] M2-35 · Build the repo policy form (routine, M; depends: M2-21, M2-26, M1-43)
- [ ] M2-36 · Add the browser tests for triage, drift and gate expiry (routine, M; depends: M1-45, M2-31, M2-22, M2-69, M2-32, M2-33)
- [ ] M2-37 · Add the browser tests for stop, resume and reconnect (routine, M; depends: M2-33, M2-22, M2-24, M2-25)
- [ ] M2-38 · Add the control-plane acceptance tests (routine, M; depends: M2-13, M2-17, M2-21, M2-22, M0-41, M1-46, M2-09)
- [ ] M2-39 · Draft the Claude Code hook area spec with the output contract table (routine, L; depends: M0-42, M2-02, M0-26)
- [ ] M2-40 · Draft the installer area spec with its recovery plan (routine, M; depends: M0-42, M2-39)
- [ ] M2-41 · Gate: approve the hook and installer specs and confirm the recovery plan (high, S; depends: M2-39, M2-40)
- [ ] M2-42 · Sanitise and commit the recorded hook fixtures (high, M; depends: M0-42, M2-41)
- [ ] M2-43 · Decode Claude Code payloads tolerantly (routine, M; depends: M2-42, M1-04)
- [ ] M2-44 · Build the hook command core with its failure policy (high, L; depends: M2-43, M2-04, M2-41)
- [ ] M2-45 · Serve the Claude hook endpoint with session resolution (high, M; depends: M2-43, M2-04, M1-18, M2-05, M1-31, M1-20)
- [ ] M2-46 · Handle the observe-only session and turn events (routine, M; depends: M2-45, M1-12, M2-18, M1-48, M1-20, M2-19)
- [ ] M2-47 · Encode the risk policy table and its evaluator (high, M; depends: M2-41, M0-04)
- [ ] M2-48 · Gate risky tool calls at PreToolUse (high, L; depends: M2-45, M2-47, M2-09, M2-11, M2-19)
- [ ] M2-49 · Enforce holds at tool, batch and prompt events (high, M; depends: M2-48, M2-17, M2-46)
- [ ] M2-50 · Release approved merge commands for the pinned SHA (high, S; depends: M2-48, M2-13)
- [ ] M2-51 · Derive the enforcement badge from evidence (high, M; depends: M2-46, M2-49)
- [ ] M2-52 · Flag protected-path changes that bypassed the gate (routine, S; depends: M2-47, M1-21, M2-48, M2-17)
- [ ] M2-70 · Show the policy label on permission requests (high, S; depends: M2-48, M2-28, M2-31)
- [ ] M2-53 · Tail transcripts in the daemon (high, M; depends: M2-46)
- [ ] M2-54 · Estimate cost with provenance and a price table (high, M; depends: M2-53, M2-20, M1-29)
- [ ] M2-55 · Generate and print the hook configuration (high, M; depends: M2-41, M2-44)
- [ ] M2-56 · Write, back up and remove the hook configuration (high, L; depends: M2-55)
- [ ] M2-57 · Register the repository and guard existing hooks on install (high, S; depends: M2-56, M1-17)
- [ ] M2-58 · Add `signalbox doctor` and enable closed mode (high, M; depends: M2-56, M2-51)
- [ ] M2-59 · Relay permission prompts and questions if spike S3 allows it (high, M; depends: M2-48, M0-42, M2-55, M2-21)
- [ ] M2-60 · Replay recorded payloads through the built hook (routine, L; depends: M2-49, M2-54, M2-44, M0-41)
- [ ] M2-61 · Test the hook failure matrix and the latency budget (routine, M; depends: M2-60)
- [ ] M2-62 · Add retention, backup and purge (high, M; depends: M1-08, M1-10, M2-04, M2-18, M1-31)
- [ ] M2-63 · Add the restart, crash and corruption tests (routine, M; depends: M2-17, M2-62)
- [ ] M2-64 · Add the waiter load test (routine, S; depends: M2-15, M2-09)
- [ ] M2-65 · Add the cross-builds and the release checks (high, S; depends: M0-41, M2-02)
- [ ] M2-66 · Write the operator documentation and the never-claim check (routine, L; depends: M2-58, M2-57, M2-62, M2-65)
- [ ] M2-67 · Write the Claude Code validation checklist (routine, S; depends: M2-60, M2-58, M2-57)
- [ ] M2-68 · Gate: run the Claude Code validation and the release review (routine, M; depends: M0-43, M1-47, M2-23, M2-34, M2-35, M2-36, M2-37, M2-38, M2-50, M2-52, M2-59, M2-61, M2-63, M2-64, M2-65, M2-66, M2-67, M2-70, M2-71)

## M3 · Spec V2 and V1 deferrals (epics, split before they start)

- [ ] M3-01 · Add the Project Folders sidebar (routine, L; depends: M2-34, M2-68)
- [ ] M3-02 · Add explicit path claims and the lock check endpoint (high, L; depends: M1-21, M2-07, M2-68)
- [ ] M3-03 · Build the Worktree and Claims Lock Board (routine, L; depends: M3-02)
- [ ] M3-04 · Build the Spatial Map graph (high, L; depends: M3-02, M2-06)
- [ ] M3-05 · Add LAN mode with a session and scopes (high, L; depends: M2-05, M2-68)
- [ ] M3-06 · Build the Glance view (routine, L; depends: M3-05, M2-34)
- [ ] M3-07 · Add JSONL dropbox ingestion (high, L; depends: M2-07, M2-68)
- [ ] M3-08 · Add transcript capture and the Raw Transcript tab (high, L; depends: M2-53, M2-68)
- [ ] M3-09 · Audit branch protection, merge queue and bots (high, L; depends: M1-25, M2-68)
- [ ] M3-10 · Add the daily budget breaker and the cost-based loop rule (high, L; depends: M2-20, M2-19, M2-68)
- [ ] M3-11 · Add an OpenTelemetry cost receiver (high, L; depends: M2-54, M2-68)
- [ ] M3-12 · Add the command palette and the light theme (routine, L; depends: M2-25, M2-68)
- [ ] M3-13 · Add the global installer scope (high, L; depends: M2-58, M2-68)
- [ ] M3-14 · Add a launcher with process-signal and webhook drivers (high, L; depends: M2-17, M2-68)

## Assumptions

- All 16 decision defaults hold until the owner answers. A different answer changes the area spec first, then the listed tasks.
- Facts about Claude Code 2.1.358, git 2.56.1 and the package versions of 2026-12-26 come from the verified review. Anything else about an external tool is unverified until its spike.
- Spike-dependent behaviour (turn stop, prompt relay, cost source) uses its named fallback until the M0-42 results exist.
- Nothing is pushed and no pull request is opened until the owner says so. The owner merges into `main`.
- Only production code counts toward the 400-line limit. The task notes report tests, fixtures, Markdown and generated files.
- Module path `github.com/vscarpenter/Signalbox`. V1 is tested on Linux and macOS only. WSL2 and a real SSH port-forward stay "not verified" unless a person records a run at M2-68.
- The GitHub repository settings (visibility, branch protection, reviewers) have not been checked.

## Gate records

A gate's record is written here when the gate is recorded. A line marked `[~]` names its open part as a Needs decision note.

### Gate M0-16 record

- Date: 2026-12-26. Written by the orchestrating session, not by the owner.
- Request: the owner wrote on 2026-12-26: "Accept this as my blanket approval for this project. Continue till completion of all of the work". The session reads this as the explicit request to track the agent rules and the plan in git (`plan.md` section 1, which also says what the owner had seen when the sentence was written). That reading was the session's own when this record was written. The owner confirmed it on 2026-12-26: see "The owner's answer of 2026-12-26" in the record of gate M0-17.
- D-02: no answer in the owner's own words, so the default applies under the standing approval, as the session reads it: the rules are tracked now, and no Stop hook is installed. The session announced the commit of the rule files in its reply to the owner.
- What is tracked: the twelve rule files (`AGENTS.md`, `CLAUDE.md` and ten files under `.claude/`) came in with commit `79d014f` on `chore/agent-setup`, not on this gate's branch, and they are unchanged since. The eight files of `tasks/v1-plan/` came in on `chore/track-agent-setup`.
- Worktrees when the plan was added (`git worktree list`): the main checkout on `develop`; `M0-07` on `docs/claude-spike-checklist` and `M0-16` on `chore/track-agent-setup`, both cut from `develop`, so they hold `.claude/settings.json` and the two hook scripts; `M0-10` on `docs/spec-wire-entities`, cut from `main`. `M0-10` held no `.claude/` directory, and so was unguarded for a session that starts in it, until `develop` was merged into its branch (`06a4ffb`, 2026-12-26 at 20:30). The sessions that worked in it started in the main checkout.
- Checked by the session without a Claude Code session: the two hook command lines of `.claude/settings.json` were run from the linked worktree `M0-16` with a prepared tool call on standard input. The guard stopped a commit aimed at a checkout where `main` is checked out (exit status 2, "Blocked: Direct commit to protected branch (main). Ask a human for explicit confirmation (AGENTS.md, Protected actions)."). It let a commit on the task branch pass (exit status 0, no output). The session-start hook printed the list of task notes. This shows that a linked worktree holds working hook files. It does not show that a Claude Code session started there loads them.
- Independent review on 2026-12-26: a reviewer and then a verifier read this gate's branch. One finding was blocking: `plan.md` section 1 said that the approval came after the gates were drafted, which was false for four of the nine gates. That section now gives the order of events. Ten further findings of the reviewer and five of the verifier were corrected with it; the verifier's sixth concerned a test, which was corrected on a branch of its own (`aa340e9`). A second independent check then read the corrections and passed them with nothing blocking. Its four important points and its smaller ones were corrected before the merge, except one about the notes of gate M0-17, which is corrected with the next upkeep. One of them changed a count: 18 rows of the dependency sheet are outside the approval, not 17, because the plan named no C compiler when the sentence was written. A narrow third read of that round found nothing blocking, and its points were corrected too. `tasks/M0-16/todo.md` lists them all.
- Needs decision, open, for a person with a Claude Code login: the linked-worktree check. Create a linked worktree from `develop` and start a Claude Code session in it. Confirm that the session-start hook prints. Ask for a commit with `git -C` pointed at a checkout where `main` is checked out, and confirm the message "Direct commit to protected branch (main)." and that no commit was made. Confirm that a commit on a task branch in the worktree still works. Record here who ran it, when, the Claude Code version, and what each step printed.
- State of the line: `[~]`. The local part is done, and the line opens M0-18. It is ticked after the person's check.
- Not part of this gate: a push and the merge into `main`. They wait for the owner's word at M0-18.

### Gate M0-17 record

Written on 2026-12-26 by the orchestrating session, not by the owner. One line for each of the 51 rows of `tasks/deps-baseline/spec.md`, as that file is on `develop` at `08d08f7`. A 52nd line was added on 2026-12-27, for the row `sqlite3`, which the sheet has on `develop` since `30ee4ae`; it is the last line of the table. The notes under "How to read the record of gate M0-17" say what each decision rests on.

| Row | Version or commit | Decision | Date | Owner's words |
|---|---|---|---|---|
| `modernc.org/sqlite` | v1.64.0 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `modernc.org/libc` | v1.80.1 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `modernc.org/mathutil` | v1.7.1 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `modernc.org/memory` | v1.12.1 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `golang.org/x/sys` | v0.49.0 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/dustin/go-humanize` | v1.1.0 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/google/uuid` | v1.6.0 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/remyoudompheng/bigfft` | v0.0.0-20230129092748-24d4a6f8daec | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/mattn/go-isatty` | v0.0.24 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/ncruces/go-strftime` | v1.1.0 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/google/pprof` | v0.0.0-20261016150608-1facf8f91b50 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `github.com/hashicorp/golang-lru/v2` | v2.0.7 | open: neither approved nor struck | 2026-12-26 | none yet |
| `golang.org/x/mod` | v0.42.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `golang.org/x/sync` | v0.24.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `golang.org/x/tools` | v0.52.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/cc/v4` | v4.30.6-0.20261101114202-1b9d1a076f6b | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/ccgo/v4` | v4.38.1 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/fileutil` | v1.4.0 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `modernc.org/gc/v2` | v2.6.5 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/gc/v3` | v3.2.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/goabi0` | v0.2.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/opt` | v0.2.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/sortutil` | v1.2.1 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/strutil` | v1.2.1 | open: neither approved nor struck | 2026-12-26 | none yet |
| `modernc.org/token` | v1.1.0 | open: neither approved nor struck | 2026-12-26 | none yet |
| `react` | 19.3.1 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `react-dom` | 19.3.1 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `vite` | 8.4.6 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@vitejs/plugin-react` | 6.4.0 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `tailwindcss` | 4.3.5 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@tailwindcss/vite` | 4.3.5 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `typescript` | 7.1.2 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@types/react` | 19.3.4 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@types/react-dom` | 19.3.0 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `vitest` | 5.1.2 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@biomejs/biome` | 2.6.12 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@playwright/test` | 1.66.1 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@vitest/coverage-v8` | 5.1.2 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `@axe-core/playwright` | 4.14.1 | approved in answer to the session's question | 2026-12-26 | "Confirmed" |
| `chromium-headless-shell` | 161.0.8219.4 | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `ffmpeg` | 1013 | open: neither approved nor struck | 2026-12-26 | none yet |
| `actions/checkout` | v7.0.1 at `3d3c42e5aac5ba805825da76410c181273ba90b1` | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `actions/setup-go` | v7.1.0 at `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | approved; pinned after the approval was given | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `actions/setup-node` | v7.2.0 at `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce` | approved in answer to the session's question | 2026-12-26 | "Confirmed" |
| `go` | 1.27.5 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `gcc` | 16.2.1 | open: neither approved nor struck | 2026-12-26 | none yet |
| `node` | 26.15.1 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `npm` | 11.21.3 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `git` | 2.56.1 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `gh` | 2.106.0 | approved | 2026-12-26 | "Accept this as my blanket approval for this project." |
| `make` | 4.4.1 | open: neither approved nor struck | 2026-12-26 | none yet |
| `sqlite3` | 3.54.1 | open: neither approved nor struck | 2026-12-27 | none yet |

#### The owner's answer of 2026-12-26

- The question. On 2026-12-26 the session sent the plan to the owner and asked, most recently shortly before 23:05 local time: "Do you confirm my reading of your approval as written in `plan.md` section 1, and may I add `@axe-core/playwright` to the web workspace's development dependencies and `actions/setup-node` to the CI workflow when their tasks come up?"
- The answer. The owner wrote at about 23:05 local time, in one word: "Confirmed".
- What the session takes from it. First, the reading of the standing approval in `plan.md` section 1 is confirmed as it is written there, with its limits. Second, the rows `@axe-core/playwright` and `actions/setup-node` are approved: M1-45 and M0-41 may add them, each at the pin of the sheet and vetted as the sheet says. The two lines of the table above carry the date and the owner's word. The `cross` job of M2-65 uses the row of `actions/setup-node` too, in the same workflow file (`ci.yml`). The sheet's row names the `web` and `e2e` jobs only; the session counts the `cross` job as covered by the answer.
- What it does not settle. Questions 3 to 8 of the sheet and the other sixteen open rows were not part of the question. Nothing that `plan.md` section 1 lists under "Not given" or "Cannot be given in advance" is lifted, and no recovery plan is confirmed. The word repeats the verb of the first half of the question, and the owner named neither row. That it answers the second half too is the session's reading, and the owner can correct it. The session told the owner so on 2026-12-27 at about 00:34 local time, in the final reply of a turn, and asked to be told if only the first part was meant.

#### How to read the record of gate M0-17

- The owner's words. On 2026-12-26 the owner wrote: "Accept this as my blanket approval for this project. Continue till completion of all of the work". The owner had seen no list of dependencies then (`plan.md` section 1), and said nothing else about them until the answer of 2026-12-26 (the part above). How the session reads the sentence is written in that section. The reading was the session's own, and the owner confirmed it on 2026-12-26 (the part above).
- "approved", 19 rows: the plan's outline named the row when the sentence was written. `plan.md` section 4 gives its version or range, except for `gh` and `npm`, where it gives none; that section was itself written after the sentence. The session reads the sentence as approving these rows, and the owner has confirmed that reading.
- "approved; pinned after the approval was given", 14 rows: the outline named the row then, and the sheet added the exact pin later: the version of `@vitest/coverage-v8`, the tag and the commit of `actions/checkout` and `actions/setup-go`, the Chromium build, and ten further Go modules that the driver's `go.mod` requires. The owner can object to any of these pins.
- "open: neither approved nor struck", 17 rows. One is `sqlite3`, the command-line program of SQLite: the sheet gained that row on 2026-12-27, after the owner's sentence and after the owner's answer, so neither covers it. The other 16 are of 2026-12-26; they were 18 until the owner's answer. The plan did not name the 18 as dependencies when the sentence was written, so the standing approval does not cover them. These 16 are 13 Go modules that only the module graph names, `ffmpeg`, GNU Make and `gcc`. The other two of the 18 were `@axe-core/playwright` and `actions/setup-node` (next bullet). The sheet sorts `gcc` and these two into its first two groups; this record moved them.
- "approved in answer to the session's question", 2 rows: `@axe-core/playwright` and `actions/setup-node`, the other two of the 18. The owner approved them on 2026-12-26 (the part above).
- Until the owner answers on them, the plan goes on with the sixteen open rows (`plan.md` section 4). GNU Make and `gcc` are tools that were on the machine: no task installs either, and the product spec asks for a `Makefile` and for race tests. `gcc` is in use since M0-01, and GNU Make since M0-45. `ffmpeg` comes with the browser download, from M0-40 on. The 13 modules come with the driver, from M0-24 on: Go records them in `go.sum` and compiles none of them into Signalbox, and `go mod tidy` puts their lines back when they are removed, so striking one of them strikes the driver. Going on is the session's choice: `plan.md` section 1 does not count these rows as given. It rests on the covered row or the rule that each comes with. It is not an approval of any row, and the owner can strike any of them.
- The plan does not go on with `sqlite3`. No task installs the program, and until the owner approves the row a task that tries the restore of the store uses the way without the program (`tasks/store-schema-v1/spec.md`, section 8.3) and says so in its notes. M0-25 is the first task whose card needs the program.
- The other two rows are added on their own, and they waited for the owner's own words: `@axe-core/playwright` (M1-45) and `actions/setup-node` (M0-41). This record holds the owner's answer since 2026-12-26, so each task may add its row.
- For a tool, the version is the one the sheet was checked with. Section 10.3 of the sheet gives the versions that are accepted, for example git 2.45.1 or newer. The sheet gained that row after the approval, with 2.45.0 (`08d08f7`). On 2026-12-27 M1-15 found that 2.45.0 does not obey `--no-lazy-fetch` in a diff. The session asked, and the owner wrote: "raise the oldest git version Signalbox accepts from 2.45.0 to 2.45.1, and download the git 2.45.1 source from the git project and build it in a temporary folder to run the tests on it". That settles the version, the download and the build. It is no answer to any other open question.
- If the owner strikes a row, the task that needs it goes back to planning and is marked blocked with a Needs decision note. Nothing is installed in its place. The row `sqlite3` is the exception: if the owner strikes it, M0-25 does not go back to planning, and the tasks keep the way without the program (sheet section 18).

The eight questions of the sheet (its section 18):

| # | Question | Default in use | Answer |
|---|---|---|---|
| 1 | Decision D-03: which toolchain and third-party set | Option (a), the sheet | No answer in the owner's own words to this question, so the default applies under the standing approval, as the session reads it and the owner confirmed on 2026-12-26. Two parts were left out of that: the package `@axe-core/playwright`, which the owner approved on 2026-12-26, and the release-age window (question 3), which still waits |
| 2 | A hand-written store in place of a state library | Yes | No answer in the owner's own words to this question, so the default applies under the standing approval, as the session reads it and the owner confirmed on 2026-12-26 |
| 3 | The release-age window | 7 days, so the first lockfile is created at or after 2026-12-31T05:16Z | None yet |
| 4 | Which browser download | The headless shell and `ffmpeg` only | None yet |
| 5 | A vulnerability scanner for the Go modules on every CI build | None; a query of the OSV database when a Go row changes | None yet |
| 6 | GNU Make as a tool | Yes | None yet |
| 7 | The Node line in CI | 26 | None yet |
| 8 | `@types/node` for the Playwright setup files | Not added; nothing under `web/e2e/` is type-checked | None yet; the plan is written without the package |

- Needs decision, open, for the owner: the answers to questions 3 to 8, and the 17 open rows. Since 2026-12-27 also whether the Purpose cells of the rows `actions/setup-go` and `actions/setup-node` change: two statements in them are behind `tasks/foundation-ci/spec.md`, section 6.2 (sheet section 9, rule 6, and section 18). Both rows stay approved as the table above has them, with their versions and commits. The session told the owner about the new row and about the two cells on 2026-12-27 at about 05:50 local time, in the final reply of a turn. Work goes on meanwhile as the notes above say. The session told the owner on 2026-12-26 that the questions and the open rows of that day wait for an answer, and sent the plan. The owner's answer of 2026-12-26 is on another question and settles none of them.
- State of the line: `[~]`. The record exists, so the line opens M0-19, M0-24, M0-36 and M0-40. Each of them, and M0-41 and M1-45, cites this record in its notes before its first install command, and still vets what it installs.
- ADR-0013 stays `Proposed`. Its decision includes parts that wait for the owner's own answer: the release-age window, the browser download and the Node line in CI (questions 3, 4 and 7). A fourth part, the row of `@axe-core/playwright`, has its answer since 2026-12-26. The status changes in the commit that records the owner's answers to the three questions. No task waits for that status.
- Nothing was installed for this gate.
- Added on 2026-12-27, after the second read across the specs (`tasks/cross-review-2/todo.md`, decisions YF-4 and YF-5, rulings O-2 and O-3): the line of `sqlite3`, the count of 17 open rows, the note that the plan does not go on with that row, the question about the two Purpose cells, and, in the part on the owner's answer, the sentence on when the owner was told how the one word is read. The 51 lines of 2026-12-26 are unchanged. An independent reader, which did not write these additions, read them before the merge against the sheet, the record of that read and the entries of the session's transcript that hold the messages to the owner (`tasks/M0-17/todo.md`, step 4). The exception for `sqlite3` in the note on a struck row came out of that read, in the reader's own words.
- Review: an independent read on 2026-12-26 built the list of rows from the sheet's tables on its own and compared it with this record: 51 rows, none missing, none invented, none with a wrong version, commit or decision, and no text given as the owner's that the owner did not write. It passed the record and named four points in the notes above, all applied: the exception in the answer to question 1, the basis for going on with the sixteen rows, the versions of `gh` and `npm`, and the git minimum. That read was made before the owner's answer of 2026-12-26; the two rows, the counts and the part on the answer were changed after it.
- Check of the answer's record: on 2026-12-26 two independent readers read the change that recorded the owner's answer. One compared it with the owner's exact words in the session's transcript, for anything overstated. The other looked for sentences left stale. Their findings were applied, and a third reader checked that round. It left points open in this checklist, which only the orchestrating session edits, and a few in `plan.md`, in ADR-0013 and in the notes of M0-17. The session closed them on 2026-12-27. A fourth reader read that round and found one fault: a sentence said that the session had told the owner how the one word is read, and the session's transcript holds that note only as a progress note, not as a message. The sentence was taken out, and telling the owner in a message became the next action in `tasks/M0-17/todo.md`; it was done on 2026-12-27 at about 00:34 local time (step 4 of those notes). Step 3 of those notes says how the change was checked.

### Gate M0-42: needs decision

- Date: 2026-12-26. Written by the orchestrating session. The gate is open: nobody has run a spike yet.
- What the gate needs: a person runs the five Claude Code spikes with their own Claude Code login and hands over the results file. The session cannot do this. No agent starts the `claude` program (decision D-16, default a), and sessions on the owner's login cannot be given in advance (`plan.md` section 1).
- What is ready: the recorder (`make recorder`, M0-06) and the checklist `docs/manual/claude-code-spikes.md` (M0-07, merged as `4634ae9`). The checklist has five spikes with 39 questions and 61 short sessions: 38 that the person attends in a terminal and 23 that run on their own. The session ran its commands only against a stand-in for `claude` that logs its arguments.
- Needs decision, open, for the owner, before the first session:
  1. Authorise the run, and say who runs it.
  2. The spend cap. The checklist proposes 10 US dollars (`SPIKE_CAP_USD=10`) and says that this is its own proposal, not a decision of the owner.
  3. The time. It was not measured. 61 sessions are clearly more than an hour (card M0-42); this plan first gave the gate about an hour. The run can stop after any scenario and go on another day.
  4. The checklist copies the transcript files that the recordings name out of Claude Code's own directory into the evidence directory. It reads them there and changes nothing. The card wanted no step that reads that directory, so the owner accepts this step or strikes it.
  5. One of the 23 unattended sessions runs with `--permission-mode bypassPermissions` (spike S3, step 3). It runs in the throwaway fixture repository, with one prompt that asks for `echo spike-ask` and with a budget of one US dollar. The checklist starts no session in a terminal in that mode. The owner can leave the scenario out.
- What waits for the gate: M2-39, M2-40, M2-42 and M2-59. Every task before M2-39 goes on, and behaviour that depends on a spike keeps its named fallback.
- State of the line: open. Nothing from a run is in the repository.

### Gate M0-18 record

- Date: 2026-12-27. Written by the orchestrating session, not by the owner. The owner has given no answer for this gate in their own words. Each line says what it rests on.
- The owner's words. On 2026-12-26 the owner wrote: "Accept this as my blanket approval for this project. Continue till completion of all of the work". `plan.md` section 1 says how the session reads that sentence, and the reading is the session's. The owner confirmed the reading on 2026-12-26 with the word "Confirmed" (record of gate M0-17, "The owner's answer of 2026-12-26"). The answer confirms the reading and no spec. Two messages of 2026-12-27 touch this gate and approve nothing in it. "Commit and merge. Then proceed" answered a list of next steps, one of which was to record this gate. "Let's continue with opus" answered the question whether Opus may, until Fable is available again on 2027-01-01, do the final verification of this record and then write and verify the high-risk code. None of the five specs existed when the sentence was written. Two of them, the security baseline and the collectors spec, were not on `develop` when the owner answered. All eight files changed after the answer, in the two reads across the specs (`tasks/cross-review-1/todo.md`, `tasks/cross-review-2/todo.md`). So this record names the commit of the specs, and the owner can object to any line.
- The five specs. No approval in the owner's own words. They are approved as one batch under the standing approval, which `plan.md` section 1 reads as covering the area specs and their gates. Each is approved as it is on `develop` at `0800fa5`; the last commit that changed any of the eight files is `1282665`.
  - `tasks/foundation-ci/spec.md` (M0-09), 908 lines.
  - `tasks/wire-contract-v1/`: `spec.md` (M0-10), 2,804 lines; `routes.md` and `stream.md` (M0-11), 640 and 382 lines; `lifecycle.md` (M0-12), 756 lines.
  - `tasks/store-schema-v1/spec.md` (M0-13), 1,883 lines.
  - `tasks/security-baseline/spec.md` (M0-14), 1,274 lines.
  - `tasks/collectors/spec.md` (M0-15), 1,198 lines.
- The decisions. `plan.md` section 1 reads the standing approval as accepting the recommended default of each decision of section 2, except the counting rule of D-01.
  - D-01: no answer in the owner's own words, so the default applies, with one part left out and one part put to the owner. The default is option (c): gated milestones, area specs approved in batches, the owner merges into `main`, and only production code counts toward the 400 lines of a change, while test code, fixtures and Markdown are measured and reported. Left out: the standing permission to push task branches and to open pull requests is not in force, because `plan.md` section 1 lists pushing, pull requests and merging into `main` as not given. Work stays local, and a verified branch is merged into the local `develop`. Put to the owner: the counting rule. The session changed the default from (a) to (c) on 2026-12-26, on measured sizes and after the owner's sentence, so it is a change for the owner to accept and not an accepted default. The owner may restore (a), under which test code counts.
  - D-04: no answer in the owner's own words, so the default applies: (a), the twelve items of `plan.md` section 9 move to M3.
  - D-05: no answer in the owner's own words, so the default applies: (a), the embed file in `web/` with a tracked placeholder and a page "UI not built", the simulator on a database of its own, and WCAG 2.2 AA.
  - D-06: no answer in the owner's own words, so the default applies: (a), one card for each registered repository, worktree and branch.
  - D-07: no answer in the owner's own words, so the default applies: (a), `needs_you` means an open escalation, and overlaps only warn.
  - D-08: no answer in the owner's own words, so the default applies: (A), a shadow git directory for each worktree if M1-15 proves it, with (D) as the fall-back, names-only plumbing on a private copy of the index.
  - D-09: no answer in the owner's own words, so the default applies: (a), the cooperative-agent threat model, request checks from the first endpoint, and the operator session from M2.
- The recovery plan of the store (section 8 of `tasks/store-schema-v1/spec.md`): approved under the standing approval; confirmation in the owner's words pending. The repository rules ask for a person's confirmation of a recovery plan before anyone suggests a merge command, and `plan.md` section 1 says that the standing approval confirms no recovery plan. The spec marks its plan "Not confirmed". Store tasks continue on local branches. Nobody proposes merging store code into `main` before the owner has confirmed the plan.
- The CI tasks. No request in the owner's own words. `plan.md` section 1 reads the standing approval as the explicit request that the CI tasks need, so M0-19 and M0-41 are requested under it. The hosted run of each needs a push, which is not given, so their lines can be marked `[~]` at most.
- What this record opens: M0-19, M0-20, M0-23, M0-24, M0-27, M0-36 and M1-14. Each cites this record in its `tasks/<task-id>/todo.md` before code starts. The line of M0-18 is marked `[~]`.
- Needs decision, open, for the owner. None of these stops a task that this record opens. Needed before M1-05 freezes the contract: every answer that changes a member, a path, a code, a status or a cap of the wire contract. Among them: whether a person is told why a value is the marker (it has no default), the members of `RepoPolicyRequest` for a repository's required checks and its daily budget, a precondition for policy saves, object names of SHA-256, the place of the four identity values, and the `idle` member. Best given before its task starts: an answer that changes a task which this record opens, for example on `SIGNALBOX_ADDR` (M0-23), on a damaged or a missing database (M0-24) and on the repeated pattern list (M0-27). Needed before M1-44: the word " advisory" in the `status` line.
  1. Confirm the recovery plan of the store: the four questions of section 8.5 of the store spec. Until then no merge of store code into `main` is proposed.
  2. Who merges into `main`, and whether agents may push task branches and open pull requests without asking each time.
  3. The counting rule for the 400 lines: (c), as the plan has it now, or (a).
  4. The points under "Points put before the owner at gate M0-18" below. The default of each applies until the owner says otherwise; four of them have none. An answer that differs from a default is written into the affected spec before its tasks start, on a docs branch of its own.
  5. The decision records, under "Decision records at gate M0-18" below: all fourteen stay `Proposed`. The owner can accept eleven of them now, one by one or together, in their own words. ADR-0002 and ADR-0014 stay `Proposed` until M0-26 and M1-15 have filled their result parts, and ADR-0008 also needs the confirmation of point 1. Accepting ADR-0004 or ADR-0016 answers what the record itself decides, and not the rest of section 13 of the contract, which stays under point 4.
- Independent review. An Opus agent that wrote no part of this record reviewed its first version (`fea10d1`) on 2026-12-27 and failed it: one blocking finding, seven important ones and five on wording. A second Opus agent verified the second version (`89973af`): all 13 were closed, and it failed that version with four important findings and two on wording, in sentences that the correction had added and in the status of ADR-0012. The same agent verified the third version (`b3fa633`): all six were closed, and it failed that version with one important finding, on what the owner can accept in one sentence, and five on wording. Some sentences are the text that this agent proposed, among them the bullets on ADR-0009, ADR-0010 and ADR-0012 and the sentence on what is needed before M1-05, so its check of those is not independent. The merge commit names who checked the last version, and the result. Fable verifies the record again before a merge into `main` is proposed.

#### Points put before the owner at gate M0-18

No point has an answer in the owner's own words. For each, the default applies: the text of the spec as it is on `develop` at `0800fa5`. Four points have no default: the open decision in section 16 of the security baseline, and points 4, 12 and 45 of the second read across the specs. Where a point has another choice, the spec section or the record named gives it. The card of M0-18 says more on each point (`tasks/v1-plan/cards-M0.md`, as on `develop` at `0800fa5`).

- From M0-09, `tasks/foundation-ci/spec.md`, section 18: eight choices that no decision of the plan names. Both caches of the setup actions are off. The macOS job runs every night. A push to `develop` starts CI. The page "UI not built" answers 503. The `status` line is fixed in that spec. That line prints " advisory" after the state of a held task whose mode is `advisory_only` (section 8.6); the other choice is the label of the card, "held (advisory)", and M1-44 builds the line. The development origin is `127.0.0.1:5173`. Git 2.45.0 is tried in one recorded run and in no CI job.
- From M0-10, `tasks/wire-contract-v1/spec.md`: the 35 defaults of section 13.2; the 8 decisions of section 13.1 with their options; and the 25 amendments to `signalbox-spec.md` that section 11 proposes, which the owner reads and no task applies. No V1 task edits a repository's own list of required checks, so the list is empty in V1: the member is added to `RepoPolicyRequest` before the freeze at M1-05, or the list arrives later. One review finding was declined: the four identity values that the daemon reads itself stay inside `agent`, so a card that no session ever attached to does not show them. Six defaults change what a person or a runner meets: a policy save has no precondition; the options that the server writes carry the action `approve` or `reject`; a runner may not name the harness `claude-code`, `simulator` or `unmanaged`; `TaskCard.inTaskList` says whether the task list holds a card; a card keeps its last pull request while the GitHub collector fails; an escalation open that names a tool call names its session too.
- From M0-11, `routes.md` and `stream.md`: the 32 defaults of section 9 of `routes.md` and the 14 of section 6 of `stream.md`, among them 409 and 403 for the codes that no finding gives a status, the body limits, the page size of 50 with at most 200, the buffer of 1024 events and the order of the lists. Seven settings have no V1 route that changes them (section 8 of `routes.md`): the operator's GitHub logins, a repository's own required checks, its daily budget, the thresholds for stale and offline, the window of the enforcement badge, the display name of a repository, and removing a repository. ADR-0005 has a reworded decision 7: changes of a task that move only times, activity and spend go out at most once per second, and all others at once. The code `SCOPE_FROZEN` is in the code table while no V1 route sends it. Section 7.1 of `routes.md` proposes 8 more amendments to `signalbox-spec.md`, A-26 to A-33, which the owner reads and no task applies; the card of M0-18 does not name them.
- From M0-12, `lifecycle.md`: the 22 defaults of section 12. A removed worktree does not cancel a card in review, where finding V3-01, which D-07 follows, names a removed worktree as a cause of `canceled`; the other choice is `canceled`. While the worktree of a card in review is gone, its merge review cannot be approved or overridden (section 9 of `routes.md`). A draft pull request moves a card to In Review. Finished cards are listed for 7 days. A hold lists a card on the default branch only when its scope is `task`. A change of the shared paths alone records no `lock_conflict`. An escalation open that names a session which no upsert named is refused. A finished card reopens in three cases, and V1 has no action that reopens a card marked done by mistake. What a session spent stays with the card it was spent on. A card follows its branch to another worktree, so the path in the key of D-06 can change. A finished runner reports `queued`; the other choice is an `idle` member in `ReportedStage`, before the freeze at M1-05. Three places depart from the first card of M0-12: the GitHub remote is fixed to `origin`; a duplicate registration returns the existing repository, and stores its path, default branch and GitHub identity again; and `githubActor` is the author of the pull request.
- From M0-13, `tasks/store-schema-v1/spec.md`: the four questions of section 8.5, which are point 1 of the Needs decision list above. A damaged database (section 3.4): the daemon refuses to start and changes nothing; the other choice is to move the file aside and start empty, which changes M0-24, M0-35, M2-63 and the contract. The 37 defaults of section 9.2. Of the widest effect: every start raises the control counter to the clock; a purge of the repository that a session is on forgets the session, so its next report counts in full; the daemon never removes a finished backup; the writer runs with `synchronous=FULL`. What a runner declares as its agent id and role is stored for each session.
- From M0-14, `tasks/security-baseline/spec.md`: the 42 defaults of section 14. Of the widest effect: the pattern list of the redaction filter repeats, at most 5 times, and then the whole value is replaced or the patch withheld (9.3); a string value under a secret-like member name in JSON is replaced (9.5); JSON web tokens, passwords in URLs and Basic credentials are in the list (9.4); the stored answer of an idempotency key is not filtered (9.2); the filter reads at most 131072 bytes of a tool input (9.7); links are `https` only and carry no user (12.3). One decision is open and has no default (section 16): whether a person is told why a whole value of a tool input is the marker. A built text of 73 bytes is enough to hide a whole string value from the person who approves. A flag for it would be a new member of `EscalationRequest`, so the answer is needed before the freeze at M1-05.
- From M0-15, `tasks/collectors/spec.md`: the 27 defaults of section 11, CD-1 to CD-27. Of the widest effect: strategy D reads a private copy of the index and misses an edit that keeps the size of a file within the second in which git recorded it (CD-1); git and `gh` get five environment names that the plan does not list (CD-4); a card and a merge review have no risk level (CD-12); a missing base ref is shown as `failing` (CD-14); without a required check each merge review is blocked until an override while `requireCiForMerge` is on (CD-23); only a card with an attached pull request gets synthetic check rows (CD-25).
- From the reads across the specs: the 8 defaults of the first read (XS-1, XS-2, XS-4, XS-10, XR-6, XR-7, XR-8, XR-12) and the 22 of the second (YH-1, YH-2, YH-7, YH-10, YG-1, YM-6, YM-7, YS-1, YS-4, YS-5, YS-12, YG-4, YS-11, YT-4, YR-4, YT-7, YT-12, YH-4, YF-2, YF-3, YF-4, YF-5). Each record lists them under "Open decisions", with the other choice. All but YF-4 and YF-5 also stand in a list of defaults named above; those two are the row `sqlite3` and the two Purpose cells of the dependency sheet. The second record also asks for a decision on three open points, its points 4, 12 and 45: what a repeated `repo add` does to the pinned GitHub identity and to the pull requests of the cards; whether finished cards under a repo or fleet hold count in the advisory figure of the banner; and where the dependency sheet draws the line between a system program and a tool with a row, since `curl` has none.
- From the dependency sheet, `tasks/deps-baseline/spec.md`, section 18: two questions that came up after the record of gate M0-17, which holds the rows. The row `sqlite3` is open until the owner approves or strikes it; until then tasks use the restore steps without the program. The sheet says that striking the row does not send M0-25 back to planning, and the owner can want the opposite. The Purpose cells of `actions/setup-go` and `actions/setup-node` are behind section 6.2 of the foundation spec, and the owner decides whether they change.

#### Decision records at gate M0-18

- The rule. Two texts of the repository differ. `plan.md` section 3 says that the branch that records a gate sets the records of its specs to `Accepted`. `docs/adr/README.md`, "Status", says that an agent does not accept a record on the deciders' behalf, and allows `Accepted` only where a repository rule or a numbered decision of the plan already settles the question and the Deciders line names that basis. This branch follows the README, because it is the stricter text and the one that defines the status. By that text none of the fourteen records can be accepted here, so this branch changes no decision record. The Deciders line of each of the fourteen records names this gate.
- Kept `Proposed`, all fourteen, each with what it waits for. The specs are approved as above, so tasks build on them, and no card waits for the status of any of the fourteen:
  - ADR-0001: D-05 covers the embed file, the tracked placeholder and the page "UI not built". No numbered decision covers that `make build` does not build the UI (decision 5 of the record), or which page paths get a file, a 404 or `index.html` (decision 6).
  - ADR-0002: its result part is open until M0-26.
  - ADR-0014: its result part is open until M1-15.
  - ADR-0004 and ADR-0016: the owner's answer on section 13 of the contract, that is the 35 defaults of 13.2 and the options of 13.1 (card of M0-18). ADR-0016 names three of the defaults: the single id generator, the counter and the `sim-` marker. No numbered decision covers ADR-0004.
  - ADR-0005: no numbered decision covers the event stream, and its decision 7 is a point before the owner.
  - ADR-0006: D-06 covers the key of a card. That spend stays with the card and that a card follows its branch are points before the owner.
  - ADR-0007: D-07 covers `needs_you`. That a removed worktree leaves a card in review is a point before the owner.
  - ADR-0009: D-05 covers simulate mode only. No numbered decision covers the directory, the lock, the port and the address rules, and section 9.2 of the store spec puts the file names and `SIGNALBOX_ADDR` before the owner.
  - ADR-0010: D-09 and D-04 cover it in part, and its Deciders line names neither. That the token of the one-time link stands in the fragment of the URL is a point before the owner (section 14 of the security baseline), and no numbered decision covers the local socket and the capability classes.
  - ADR-0011: D-09 covers it in part. That the pattern list repeats at most five times is a point before the owner.
  - ADR-0012: D-03 covers the test tools only. Its Deciders line does not name the testing rules of the playbook, and no numbered decision covers the clock rule and the exception for `testing/synctest`.
  - ADR-0008: the confirmation of the recovery plan, which its Deciders line names, and the owner's choice for a damaged database, which its text leaves to this gate.
  - ADR-0025: its text says that the owner accepts the cost of targets of 24 pixels knowingly with the record. A standing approval cannot show that, so the record waits for the owner's own word.
- The card of M0-18 says that the gate sets the status of the records of these specs. Keeping them all back is the session's choice, for the reasons above. The first version of this record, on this branch, set eight to `Accepted`. The independent review found that ADR-0005 has no basis that the README allows, that ADR-0006, 0007, 0009 and 0011 have one in part, and that ADR-0010 does not name one. The verification found that ADR-0012 has a basis only in part, and the session then found that of ADR-0001. All eight went back to `Proposed` before the merge.

#### Gaps that the spec writers raised

Each with the task that found it. A gap is something that no document or task of V1 covers. The points above hold the choices; these are the holes.

- Seven settings have no V1 route that changes them (M0-11; `routes.md` section 8).
- No V1 task lets the operator edit a repository's own list of required checks, so a repository without GitHub has no required check (M0-10).
- The code `SCOPE_FROZEN` has no sender in V1 (M0-11). Section 10 of `routes.md` hands the question to the control-plane spec (M2-01).
- V1 has no action that reopens a card marked done by mistake (M0-12).
- Nothing backs up a database between two updates by itself; a person can run `signalbox backup` from M2-62 on (M0-13; question 4 of section 8.5 of the store spec).
- Two unverified statements of the store spec have no task: a power loss during a backup, and the time that `quick_check` takes on a database of 1 GB (M0-13; section 11 of that spec).
- A person is not told why a whole value of a tool input is the marker (M0-14; section 16 of the security baseline).
- Statements that a spec writer could not verify. Seven documents list theirs: section 17 of the foundation spec, section 14 of the contract, section 7 of `stream.md`, section 13 of `lifecycle.md`, section 11 of the store spec, section 15 of the security baseline and section 12 of the collectors spec. The security baseline has eight (M0-14), among them whether Claude Code reports a removed hook, what browsers do with the URL fragment and the cookie, and the patterns against real tokens. The collectors spec has U-1 to U-10 (M0-15): for that spec nothing was run on git 2.45.0, on macOS or against GitHub. It hands its statements to M1-15, M1-17, M1-22, M1-24, M1-47 and M3-09, and the trial on macOS to the owner.
- The 33 proposed amendments to `signalbox-spec.md` have no task that applies them: 25 in section 11 of the contract (M0-10) and 8 in section 7.1 of `routes.md` (M0-11).
- Three small faults in the documents under approval are known and not corrected (second read across the specs, "Not checked"): a sentence on `STRICT` tables in section 5.2 of the store spec, what a check with `json_type` lets pass, and two Source cells in section 9 of `routes.md`. M0-31, M1-06 and M1-05 take them up. The card of M0-18 also names M1-07, whose card says nothing on them.
- Settled since it was raised: who asks the person to reload when the build id changes (M0-11). `stream.md` section 4 gives it to the banner, and M1-35 builds it.
- For the reader of the specs, and not a gap: the security baseline marks 21 test names "(new)" and says that such a test is not in the card of its task yet, and some rows of the hand-over tables of the specs say that a card does not list a point. Those sentences are of the day each spec was written. Since the second upkeep of the plan the cards hold these points, except nine items that its account names (`tasks/M0-16/todo.md`, "Plan upkeep 2"). No spec was changed for it.

## Resuming From Here

- Last verified state: 2026-12-27, 09:00, read from git. `develop` is at `0800fa5`, the merge of the second upkeep of the plan. It holds the agent rules (`79d014f`), the plan (`7e36225`, gate M0-16), the record of gate M0-17 (`104c693`), the owner's answer of 2026-12-26 (`947c707`) and seventeen tasks, each with its merge commit: M0-01 (`12b845c`), M0-45 (`7fccc5d`), M0-02 (`e8ccd9b`), M0-05 (`03b941d`), M0-04 (`ae0d089`), M0-08 (`aa3c333`), M0-03 (`6d27daf`), M1-13 (`3db4602`), M0-09 (`eb08908`), M0-06 (`3bc7f12`), M0-10 (`7bdd08f`), M0-12 (`af59b9a`), M0-07 (`4634ae9`), M0-11 (`d9ffdbe`), M0-13 (`dab204b`), M0-15 (`4e02977`) and M0-14 (`bfc4eef`). Seven more merges are not tasks of the plan: the correction of the dependency sheet (`08d08f7`: git 2.45.0 or newer), a test fix (`4c75ecf`: `TestLeftovers` no longer fails when the caller's environment sets `GOTMPDIR`), the first upkeep of the plan (`1d4a1ab`), the first read across the area specs (`6af6c6e`, record in `tasks/cross-review-1/todo.md`), the second read (`30ee4ae` for the row `sqlite3` of the dependency sheet and `8966f4a` for the specs, record in `tasks/cross-review-2/todo.md`) and the second upkeep of the plan (`0800fa5`, described in `tasks/M0-16/todo.md`). `make fmt-check`, `make test` and `make test-nocgo` passed at `0800fa5`. The worktrees of the finished tasks are removed and their branches are kept. `main` is at `46673dd`. Nothing is pushed. This text was written on the branch `docs/gate-foundation-specs`, cut from `0800fa5`. That branch records gate M0-18; it changes no decision record and holds nothing else.
- In progress: no task. Two worktrees under `.claude/worktrees/` belong to the orchestrating session and to no task: `cross-review` and `trial`. Both are detached checkouts, and no work is committed in them: `trial` holds three trial merges that are on no branch, the last of them `33c8d49`, with the same tree as `8966f4a`. The worktree `gate-m018` of this branch is removed after the merge.
- For the next upkeep of the plan: `plan.md` section 3 and `docs/adr/README.md` differ on who sets a record to `Accepted`, and the card of gate M2-02 has a Verify command that needs four records at `Accepted`; the card of M1-05 does not name the open decision of section 16 of the security baseline; and the card of M0-18 leaves out the amendments A-26 to A-33, names M1-07 for three faults that its card does not hold, and says "migration code" where section 8.5 of the store spec says "store code".
- Next action: the tasks that the record of gate M0-18 opens, in checklist order: M0-19, M0-20, M0-23, M0-27 and M1-14, whose dependencies are met. M0-24 follows M0-23. Each cites that record in its `tasks/<task-id>/todo.md` before code starts. M0-36 waits for M0-22, and it creates the npm lockfile, which it cannot do before 2026-12-31T05:16Z (`plan.md` section 4), so the server tasks come first.
- Open in the plan itself, for the next upkeep of these files: the size estimates of the cards whose scope grew in the second upkeep were not judged again. Open point 45 of the second read across the area specs names no task and is on the card of gate M0-18 for the owner. `docs/manual/claude-code-spikes.md` has no step that tries added context of more than 10,000 characters; the card of M0-42 asks the person to try it beside the checklist. Done in the second upkeep: the cards of M0-11, M0-13, M0-14 and M0-15 say what was built; the follow-ups of those four tasks, the late notes of their reviews and the follow-ups of the two reads across the area specs are on the cards they name, except nine items that the section "Plan upkeep 2" of `tasks/M0-16/todo.md` names; the card of gate M0-18 lists the points for the owner with numbers counted on `develop`; decision D-08 names its fall-back as the collectors spec has it; and M2-29, M2-32 and M2-34 depend on M1-50.
- Waiting on a person: the worktree check (M0-16); questions 3 to 8 of the dependency sheet, its 17 open rows, of which `sqlite3` is the new one, and the two Purpose cells (M0-17, record above); the five points of the Needs decision list of gate M0-18 (record above): the confirmation of the store recovery plan, who merges into `main` and whether agents may push, the counting rule of D-01, the points put before the owner, and the decision records; the Claude Code spikes (M0-42). For the spikes the checklist is merged (`docs/manual/claude-code-spikes.md`), and the note above lists the five points that the owner settles before the first session. Later: M0-43, M1-47, M2-02 and M2-41 (recovery plans), M2-68. No longer waiting: on 2026-12-26 the owner confirmed the session's reading of the standing approval and approved `@axe-core/playwright` and `actions/setup-node` (record of gate M0-17). That the one word answers both halves of the question is the session's reading, and the session told the owner so on 2026-12-27.
- Next free ids: M0-47, M1-51, M2-72, M3-15. Next migration: 0001. Next decision record: ADR-0027.
- Blockers: none for M0-19, M0-20, M0-23, M0-27 and M1-14. M0-24 waits for M0-23. M0-36 waits for M0-22 and for 2026-12-31T05:16Z. Gate M0-42 waits for a person. The row `sqlite3` of the dependency sheet is open: until the owner approves it, a task uses the restore steps without the program. No merge of store code into `main` is proposed before the owner has confirmed the store recovery plan.
