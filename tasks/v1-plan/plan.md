# Signalbox V1 implementation plan

Status: drafted on 2026-12-26. Progress is tracked in `tasks/v1-plan/todo.md`, not in this file. Source documents: `signalbox-spec.md` (516 lines), the verified spec review (106 findings: 14 blocking, 85 important, 7 minor), and the requirement inventory (508 requirements). The review is in `tasks/v1-plan/spec-review.md`. The index and state file is `tasks/v1-plan/todo.md`.

The plan has 181 tasks in four milestones: M0 (46), M1 (50), M2 (71) and M3 (14 epics). M0 to M2 are planned in full. M3 entries are epics that are split before they start.

## 1. How to use this plan

### Picking the next task

1. Read `tasks/v1-plan/todo.md` first. It has the checklist, the open decisions and the last verified state.
2. Take the first unticked task in checklist order whose dependencies are met. Skip a task that somebody has started: it is in the "In progress" table of `todo.md`, or it has a worktree or a branch. Check with `git worktree list` and `git branch --list <branch from the card>`. To take over such a task, read `tasks/<task-id>/todo.md` in its worktree first. Checklist order is a valid execution order. Ids are never renumbered, so a task added later keeps a late id and sits where its dependencies put it: M0-45 runs second.
3. A dependency is met when its line is ticked `[x]`, or when its line is marked `[~]` and its record names the task it opens (see Gates). If a dependency is verified but not merged into `develop` yet, use its branch as the base of the new branch and write that in the task's notes.
4. Read the task card in `tasks/v1-plan/cards-M<n>.md`, then the area spec it names. State the risk and the reason before editing, as `AGENTS.md` requires.
5. Work under `AGENTS.md`: in unattended mode while the standing approval below is in force, with the limits it lists, and in attended mode otherwise. This plan adds no permission. Pushing, opening a pull request, adding a dependency, and editing agent policy, hooks, CI or `AGENTS.md` still need what the repository rules say they need.
6. The cards are the source of truth for a task. A change to a task edits, in one commit, its card, its line in `todo.md`, the Depends on and Unblocks lines of its neighbours, the tables of this file that name it, and `traceability.md`.

### Gates

A gate is a task of kind `gate`. It names exactly what the owner or another person must do. No agent performs a person's step, and no agent message counts as an approval. An agent records the outcome in `tasks/v1-plan/todo.md`, with the date and in the words of the person, on the small branch the gate names. Where the standing approval below covers a gate, the record quotes it and lists what it does not cover. The same branch sets the status of the decision records that the gate approves. There are nine:

| Gate | What the owner does | What it opens |
|---|---|---|
| M0-16 | Checks the guard in a linked worktree, after an agent has put the agent rules and this plan on `develop` | M0-18 |
| M0-17 | Approves the dependency baseline and answers the questions at the end of its sheet | Every task that adds a dependency |
| M0-18 | Approves the five foundation specs, confirms the store recovery plan, answers D-01 and D-04 to D-09, authorises pushes and names who merges, requests the CI tasks | All high-risk work in M0 and M1 |
| M0-42 | Runs the Claude Code spikes S1 to S5 with the recorder | The hook and installer specs (M2-39, M2-40) |
| M0-43 | Sets branch protection; requests or declines the `AGENTS.md` command update | M0 exit |
| M1-47 | Runs the M1 manual checks (screen reader, forced colours, real repository with `gh`) | M1 exit |
| M2-02 | Approves the control-plane spec; a person confirms its recovery plan; answers D-13 and D-14, and its part of D-11, D-12 and D-15; requests the release CI task | Control-plane code (M2-03 to M2-23, M2-69, M2-71) |
| M2-41 | Approves the hook and installer specs; a person confirms the installer recovery plan; answers D-10 and D-16, and its part of D-11, D-12 and D-15 | Claude Code code (M2-42 to M2-61, M2-70) |
| M2-68 | A person runs the Claude Code validation; the owner does the release review | V1 done |

Some lines cannot be ticked while work is local, because a person or a hosted run is still missing. Such a line is marked `[~]`: the approval or the local part is done, and a person's part is open. Its record names the open part as a Needs decision note and lists the tasks it opens.

| Line | Marked `[~]` when | It opens | Still open |
|---|---|---|---|
| M0-16 | The rule files and `tasks/v1-plan/` are tracked on `develop` and the record exists | M0-18 | The guard check in a linked worktree |
| M0-17 | The record exists, and a question of the sheet or a row that entered the plan after the approval still waits for the owner's own answer | The tasks that depend on it (M0-19, M0-24, M0-36, M0-40), on the plan's default for each open question and for each open row that is in use or comes with a covered row (section 4) | The unanswered questions and the 17 open rows, among them the 13 further Go modules of the SQLite driver and, since 2026-12-27, the program `sqlite3`. Two more rows were open until the owner approved them on 2026-12-26: `@axe-core/playwright` (M1-45) and `actions/setup-node` (M0-41) |
| M0-18 | The record exists | The tasks that depend on it | The confirmation of the store recovery plan (given on 2026-12-27) |
| M0-19, M0-41, M2-65 | `make ci` passes locally | The tasks that depend on them, except gate M0-43 | The hosted run, which needs a push |
| M2-02 | The record exists | The tasks that depend on it | The confirmation of the control-plane recovery plan |
| M2-41 | The record exists | M2-42, M2-44 and M2-47 only | The installer recovery plan |

Sixteen tasks need none of these: M0-01, M0-45 and M0-02 to M0-15. They add no dependency and are routine, so work starts at once. One M1 task, M1-13, also needs no gate and can follow them if the gates are still open.

### Standing approval from the owner (2026-12-26)

On 2026-12-26 at 15:16 local time the owner wrote in the planning session: "Accept this as my blanket approval for this project. Continue till completion of all of the work". It followed a message of the session that ended "Tasks that add a dependency or are high-risk will still stop for your approval." The plan was still being drafted by a background agent, and the owner had been shown none of it. Its outline held Milestone 0 only, with the gates M0-16, M0-17, M0-18, M0-42 and M0-43. The other four gates, the gate table above, the decisions of section 2 and the dependency list of section 4 were first written in the twenty minutes after the sentence. Section 2 was revised later the same day: D-01 went from option (a) to (c), and details of D-03 and D-10 to D-14 changed. The session reads the sentence as follows. The reading is the session's, not the owner's words. Its reply to the owner named this much of it: approval of the plan's dependency additions, of its high-risk task specs and of the recommended default of each open decision; the commit of the agent rules as the first commit under `develop`; local commits, one branch for each task, merged into a local `develop` branch; and, as still waiting for the owner's word, pushing, pull requests, merging into `main`, force-pushes, history rewrites and deleting branches or files recursively. The other points below were not in that reply.

- Given: every step that is only an approval. That is the dependency baseline of section 4 (gate M0-17), without the rows that section 4 names as not covered and without questions 3 to 8 of the dependency sheet; the area specs and their gates (M0-18, M2-02 and the approval part of M2-41); the recommended default of each decision in section 2, except the counting rule of D-01, which the session changed later and puts to the owner (gate M0-18), and except the two parts of D-03 that the rows and questions just named leave open: the package `@axe-core/playwright` and the release-age window; the explicit requests that the CI tasks and the tracking of the agent rules need (M0-16, M0-19, M0-41, M2-65); and local commits on task branches.
- Still done for every item: the work behind the approval. Each dependency is vetted (licence, exact pinned version, audit) before it is added. Each high-risk task gets its `spec.md` and an independent review before code. A data-loss recovery plan is written and tested on a disposable copy.
- Not given, because a general go-ahead does not confirm an action that is outward-facing or hard to undo: pushing, opening a pull request, merging into `main`, force-pushing, rewriting history, deleting a branch or tag, recursive deletes, editing `AGENTS.md` or the hooks, running `init-claude` against this checkout or a real home directory, and running Claude Code sessions with the owner's credentials.
- Cannot be given in advance: a step a person must perform. Gates M0-42, M0-43, M1-47 and M2-68, the worktree check of M0-16 and the recovery-plan confirmations stay open until a person does them. Work that does not depend on them continues, and each open gate keeps a Needs decision note in `tasks/v1-plan/todo.md`.
- No recovery plan is confirmed by this approval. The owner confirmed that of the store (M0-18) separately on 2026-12-27; the record of the gate in `todo.md` has the words. For the control plane (M2-02), local work continues, the confirmation is an open Needs decision note, and no merge into `main` is suggested before it. For the installer (M2-41), no installer code starts (M2-55 to M2-58, and M2-59 with them) before a person confirms its plan.

**Confirmed by the owner on 2026-12-26.** The session sent `plan.md` to the owner at 21:56 local time, in the version of commit `7e36225`, and asked, most recently shortly before 23:05 local time: "Do you confirm my reading of your approval as written in `plan.md` section 1, and may I add `@axe-core/playwright` to the web workspace's development dependencies and `actions/setup-node` to the CI workflow when their tasks come up?" The owner answered at about 23:05 local time: "Confirmed". So the reading above is confirmed as it is written, with its limits: nothing under "Not given" or "Cannot be given in advance" is lifted, and no recovery plan is confirmed. The two rows are approved (section 4). Questions 3 to 8 of the dependency sheet, the other sixteen open rows and the counting rule of D-01 were not part of the question, so they still wait for the owner. The word repeats the verb of the first half of the question, and the owner named neither row. That it answers the second half too is the session's reading, and the owner can correct it. The session told the owner so on 2026-12-27 at about 00:34 local time, in the final reply of a turn, and asked to be told if only the first part was meant. The paragraph and the list above are kept word for word: they are the text that the question named, and they did not change between the version that was sent and the answer. The owner did not say whether they had read it.

Until the owner says otherwise the work is local. Each task has its own branch. A verified branch is merged into the local `develop` branch with a merge commit. The agent rules are tracked on `develop` since commit `79d014f`, so every linked worktree created from it contains the guard hook (finding V4-12). Gate M0-16 adds this plan. `main` is not changed and nothing is pushed. Where a card or a convention below says "approved at its gate" or "ask before pushing", read it with this section.

While work is local, the merge into `develop` takes the place of the pull request. Before that merge the list below holds, and for a high-risk task the independent review has run and its blocking findings are closed. What a card puts in the pull request goes into `tasks/<task-id>/todo.md`.

One task is run in four steps: an implementer, one independent reviewer, a fixer when the review has blocking or important findings, and one independent verifier. High-risk specs, high-risk code and every final verification run on the largest model; routine code, document drafts and reviews run on a smaller one (the owner's choice of 2026-12-26).

### What done means for a task

A task is done when all of this is true:

- Every listed test exists, was seen to fail for the intended reason, and now passes. The red and green commands and their key output lines are in `tasks/<task-id>/todo.md`.
- `make ci` passes from the repository root. Before M0-19 adds that target, the Makefile targets that exist pass. M0-01 predates the Makefile and uses the `go` commands listed in its notes.
- The acceptance statements on the card hold. Anything not verified is listed as a gap.
- For a high-risk task: the work matches its approved area spec, and an independent review (`/qcheck` or the `code-reviewer` subagent) has run, and its blocking findings are closed, before the branch is merged into `develop`.
- The diff is one concern and at most 400 lines of production code (D-01). The task notes give the measured lines of production code, tests and Markdown, and list generated and recorded files.
- The orchestrating session ticks the task's line in `tasks/v1-plan/todo.md` and updates "Resuming From Here" after the merge, in batches on a small documentation branch. A task branch does not edit that file, because parallel branches would conflict on neighbouring lines.

Completion checks for high-risk work follow Part 5 of the engineering playbook.

### The plan proceeds on defaults

Section 2 lists 16 decisions. Each has a recommended default, and the plan is written on those defaults. A task that leans on a default lists the decision id and treats it as an assumption. No task waits for an answer unless the repository rules require the owner: dependencies, high-risk specs, protected actions and pushes. If the owner picks another option, the affected area spec is changed first and the listed tasks are re-planned.

### Where the design principles conflicted

| Conflict | Winner | Why |
|---|---|---|
| Start now, against walking skeleton first | Start now | The skeleton needs SQLite and npm packages, which need approval. So M0 opens with sixteen dependency-free tasks, which include the spec drafts. The skeleton is the M0 exit, not its first task. |
| Gates as late as possible, against retire risk early | Retire risk early, for one gate | The Claude Code spike gate (M0-42) sits in M0 because its results can change the M2 design. It costs a person clearly more than an hour (61 sessions). It still blocks nothing before M2-39. Every other gate sits where its first dependent needs it. |
| Contract first, against skeleton first | Both, in two steps | The contract is written on paper first (M0-10 to M0-12). M0 codes only the subset the skeleton needs. The full contract is frozen at M1-05, before the lanes fan out. |
| Security from the first endpoint, against the thinnest skeleton | Security | Data-directory modes, redaction and the request checks are in M0 and add six tasks to the skeleton (finding V1-22). |
| Honest scope, against spec fidelity | Honest scope | Twelve spec features move to M3 and several spec statements are reworded, because the review showed V1 cannot back them (decision D-04 and section 9). |
| One concern per task, against few tasks | One concern | The plan has 167 tasks before M3. The 400-line limit and test-first rule made larger tasks unsafe to review. |

## 2. Decisions for the owner

The 56 review findings that flag an owner decision are grouped into 16 decisions. "Blocks" names the gate where the answer is confirmed and every task that assumes the default. They are the same ids that the tasks list under `decisions`. No task waits for an answer unless section 1 says so.

| Id | Question | Options | Recommended default | Blocks | Findings |
|---|---|---|---|---|---|
| D-01 | How is work delivered and approved? | (a) Gated milestones; area specs approved in batches; one spec may cover several pull requests; generated and recorded files outside the 400-line count and test code inside it; the owner merges; standing permission to push task branches and open pull requests. (b) Spec weekends and one spec per task. (c) As (a), with only production code inside the 400-line count; test code, fixtures and Markdown are reported and not counted. | (c), changed from (a) on 2026-12-26. The permission to push and to open pull requests is not given (section 1). | Answered at M0-18. Shapes every task. Named in M0-01, M0-09, M0-18, M0-19, M0-41, M0-43, M0-46, M1-05, M2-68. | V4-09, V4-10 |
| D-02 | Track the agent rules in git now, and add a Stop hook? | (a) Track now, no Stop hook. (b) Track now and add a bounded Stop hook. (c) Leave untracked and use one checkout only. | (a) | Answered at M0-16. The rules are tracked since commit `79d014f`, which opened the parallel lanes. Named in M0-16. | V4-12 |
| D-03 | Which toolchain and third-party set? | (a) Go 1.27, one Go module (`modernc.org/sqlite`), npm with a lockfile, 14 npm packages (`@types/node` is not one of them; question 8 of the dependency sheet asks the owner), no router or state library, Biome, `gofmt` and `go vet`, Vitest in a Node environment plus Playwright on Chromium, a release-age window of 7 days for npm packages, unlicensed and built from source. (b) Add a Go linter suite. (c) Add chi and Zustand as the spec suggests. (d) Add jsdom component tests. | (a) | Answered at M0-17. Assumed by M0-01, M0-45, M0-08, M0-09, M0-13, M0-17, M0-19, M0-20, M0-22, M0-24, M0-26, M0-36, M0-38, M0-40, M0-41, M0-44, M1-45, M2-65, M3-04. | V2-29, V2-30, V2-31, V4-08, V4-03 |
| D-04 | What does V1 leave out? | (a) Defer the twelve items in section 9 to M3; keep merged count and time to merge, a Raw Transcript tab that is an empty state, and a small policy form in M2. (b) Keep the full spec scope. (c) Also cut the metrics strip and the policy form. | (a) | Answered at M0-18. Assumed by M0-14, M0-18, M0-35, M1-07, M1-25, M1-29, M1-32, M1-40 to M1-43, M2-06, M2-16, M2-17, M2-21, M2-25, M2-35, M3-05, M3-07, M3-08, M3-12, M3-14. | V4-17, V4-15, V4-16, V1-12, V1-20, V2-15, V3-30 |
| D-05 | Build shape, simulator isolation and accessibility bar? | (a) Embed file in `web/` with a tracked placeholder and a built-in "UI not built" page; the simulator runs in-process on its own throwaway database and never touches the default data directory or real ingestion; WCAG 2.2 AA with automated scans and a manual screen-reader checklist. (b) Build-tag stub for the embed. (c) Simulator shares the real database. | (a) | Answered at M0-18. Assumed by M0-09, M0-13, M0-18, M0-23, M0-25, M0-34, M0-35, M0-37, M1-30 to M1-32, M1-50, M1-45, M1-47, M2-22, M2-62, M2-63, M2-69. | V2-27, V3-21, V3-28, V4-04 |
| D-06 | What is a task card, and what is a repository? | (a) One card per registered repo, worktree and branch; collectors create it and sessions attach; a default-branch worktree shows only with a session; `/clear` continues the card; opaque repo id from the canonical git common directory; hook events from unregistered repos are ignored with one hint; `init-claude --repo` registers the repo. (b) One card per session. (c) Register any repo a hook reports. | (a) | Answered at M0-18. Assumed by M0-10, M0-12, M0-18, M0-21, M0-31, M1-01, M1-06, M1-08, M1-48, M1-17, M1-18, M2-06, M2-45. | V2-10, V2-13 |
| D-07 | Lifecycle and attention rules? | (a) `needs_you` means at least one open escalation; an idle card shows at once and an awaiting-input item after about 60 s; done is "pull request merged" or "operator marks done"; failed and canceled sit in Done with a badge; unmanaged worktrees appear read-only; Inbox order is urgency, blocking impact, longest wait, in two sections of one list; overlaps warn only and count uncommitted edits; identity policy is `warn`. (b) The spec's rule that every Stop moves a card to Needs You. (c) Overlaps block. | (a) | Answered at M0-18. Assumed by M0-12, M0-18, M1-01, M1-08, M1-12, M1-48, M1-49, M1-18, M1-21, M1-23, M1-26, M1-36, M2-18, M2-27, M2-46, M2-71, M3-02. | V3-01, V3-26, V3-07, V3-20 |
| D-08 | How does the daemon run git safely in a user's repository? | (A) A shadow git directory per worktree, if spike M1-15 proves it. (D) Names-only plumbing in place, with `diff-files` on a private copy of the index: cheaper, but no uncommitted line counts or patches, and a rare edit is missed. (B) Generated configuration overrides. (C) Trust the repository. | (A), with (D) as the fallback | Answered at M0-18. Assumed by M0-15, M0-18, M1-14 to M1-16, M1-19, M1-28. | V3-04 |
| D-09 | Access and trust model? | (a) Cooperative-agent threat model with a never-claim list; request checks on every route from the first endpoint; an always-on operator session on every bind from M2; decoding rules per sender; an explicit redaction pattern list. (b) Adversarial-agent model. (c) No session on loopback. (d) Strict decoding everywhere and entropy-based redaction, as the spec says. | (a) | Answered at M0-18. Assumed by M0-10, M0-11, M0-14, M0-18, M0-27, M0-29, M0-32, M1-02, M1-04, M1-09 to M1-11, M2-03 to M2-05, M2-07, M2-47, M2-51, M2-52, M2-66, M2-70, M3-05. | V1-05, V1-06, V2-05, V1-21 |
| D-10 | Hook architecture and Claude Code support? | (a) Thin hook that sends the payload to the daemon; minimum Claude Code 2.1.295, tested on 2.1.358, warn outside; latency budget of 30 ms and 50 ms at p95 and 20 ms when the daemon is down, of which M0-26 measures the start-up share (10 ms is its working assumption, not part of this decision); an approval prints `allow` with the note for the exact approved call only. (b) Thick hook that reads git and transcripts itself. (c) An approval prints nothing and the local prompt decides. | (a) | Answered at M2-41. Assumed by M0-26, M0-42, M2-39, M2-41 to M2-45, M2-48, M2-51, M2-60, M2-61. | V1-16, V1-19, V1-03, V4-07 |
| D-11 | What happens when a gate lapses or the daemon is down? | (a) A lapsed gate denies; the server wait window is short and the hook loops; once a gated call has received `pending`, a lost daemon is retried until the hook deadline and then the call is denied in both fail modes; the fail mode applies only when no `pending` arrived; the installer writes a 300 s timeout on gating events, and it is not configurable in V1; the other events have the shorter limits of the hook spec; fail mode defaults to open, with one visible warning where the event allows it (the owner may choose silence); `--fail-mode=closed` is explicit, denies gated calls when the daemon is down, needs Claude Code 2.1.295 or later, and ships only after uninstall and `doctor`. (b) A lapsed gate allows. (c) Closed by default. | (a) | Answered at M2-02 and M2-41. Assumed by M0-42, M2-01, M2-02, M2-08, M2-09, M2-28, M2-31, M2-39, M2-41, M2-44, M2-48, M2-55, M2-58, M2-61. | V1-01, V1-02, V3-25 |
| D-12 | What do pause, kill, reply and relay mean? | (a) "Stop turn" for repo and fleet freezes and budget breaches; "hold, then stop" for a single-task pause; both depend on spike S4, with a fallback; Kill is a lock-out and is labelled so; reply works only on a pending gate; answering AskUserQuestion is an opt-in per repo; the relay of permission prompts only if spike S3 passes; no reply to idle sessions; one stop dialog; no repo or fleet kill; freeze reasons from presets plus optional text. (b) Kill signals a process id. (c) Reply to idle sessions through a Stop hold. | (a) | Answered at M2-02 and M2-41. Assumed by M0-42, M2-01, M2-02, M2-14 to M2-17, M2-23, M2-29, M2-32, M2-33, M2-39, M2-41, M2-46, M2-49, M2-59, M3-10, M3-14. | V1-04, V1-10, V1-09, V1-24 |
| D-13 | How are approvals pinned, and what does approving a merge review do? | (A) The client holds the reviewed SHA and sends it; the server compares it with the pin and with a fresh HEAD, and all three must be equal; tool-call approvals are pinned to the call; the daemon or the operator opens merge reviews, and a runner cannot; Approve is a recorded verdict that also lets the agent's own merge command pass at that SHA; high-risk approvals, merge reviews and overrides need a second keypress. (B) A server re-pin call. (C) Signalbox merges with `gh`. | (A) | Answered at M2-02. Assumed by M0-10, M1-01, M1-02, M1-28, M1-40, M2-01, M2-02, M2-10, M2-11, M2-13, M2-24, M2-26, M2-29 to M2-31, M2-48, M2-50, M2-69. | V3-13, V2-08, V3-14, V3-23 |
| D-14 | What counts as proof, and what do the audit values mean? | (a) Required means GitHub-required plus the repo's list, which no V1 route edits, so it is empty in V1; absence is `missing`; runner-reported checks do not satisfy the gate; `running` blocks; a skipped required check is neutral; missing CI with the requirement off is an amber warning; audit values are true, false or unknown with a source; "bots" means observed merge history. (b) A skipped required check blocks. (c) Runner-reported checks satisfy the gate. | (a) | Answered at M2-02. Assumed by M0-15, M1-01, M1-22, M1-24, M1-25, M1-39, M1-43, M1-46, M1-47, M2-01, M2-02, M2-12, M2-30, M2-38, M3-09. | V3-15, V3-09, V4-04, V4-05 |
| D-15 | Where does cost come from, and how do budgets and loop detection act on it? | (a) V1 ships a labelled transcript estimate behind a `CostSource` interface; an OpenTelemetry receiver is an M3 epic decided after spike S5; the breaker may pause on an estimate and never on `none`; the cap is the task value, else the repo's task cap; raising the cap above cost resumes; loop detection flags without pausing at 3 failures; daily budget and the cost-based loop rule are deferred. (b) No automatic pause on estimates. (c) Loop detection also pauses. | (a) | Answered at M2-02 and M2-41. Assumed by M0-10, M0-15, M0-42, M1-01, M1-29, M1-42, M2-01, M2-02, M2-06, M2-19 to M2-21, M2-38, M2-39, M2-41, M2-53, M2-54, M3-10, M3-11. | V1-08, V3-17, V3-12, V3-18, V4-05 |
| D-16 | Installer scope and who validates against real Claude Code? | (a) `init-claude` prints by default; `--write --repo` only; `--global` deferred; the file goes into `.git/info/exclude`; no native permission rules are written; the spec's live-session criterion is split into hermetic installer tests, an automated replay, and a checklist a person runs; no agent or CI step starts the `claude` CLI. (b) Write by default. (c) Global scope in V1. (d) Live tests in CI. | (a) | Answered at M2-41. Assumed by M0-07, M0-42, M2-40, M2-41, M2-47, M2-55 to M2-58, M2-60, M2-67, M2-68, M3-13. | V1-07, V2-25, V3-11, V1-18, V4-07 |

### Trade-offs that need explaining

**D-01, what counts toward 400 lines.** The plan was drafted on option (a), which counts test code. The session that runs the plan changed the default to (c) on 2026-12-26, on the sizes measured that day with `wc -l`:

| Task | Production code | Tests | Markdown | Estimate on the card |
|---|---|---|---|---|
| M0-01 | 249 (with configuration) | 724 | not counted | none: the card was written after the task was built |
| M0-04 | 276 | 489 | not counted | about 370 with tests |
| M0-05 | 279 | 445 | not counted | about 410 with tests |
| M0-08 | none | none | 888 | 210 for the sheet |
| M0-10 | none | none | 1,611 | 310 for the spec |

The figures for M0-04, M0-05, M0-08 and M0-10 were taken before those tasks were finished. Tests ran at 1.6 to 2.9 times the code. Under (a) most tasks would have to split in the middle, and the likely saving would be fewer tests. The playbook limit is 400 lines of "non-generated code", which does not say whether tests or prose count. The price of (c) is longer reviews. The change is reversible: the owner may restore (a), and then M0-46 splits the tasks that are not built yet. Size classes now estimate production code: S up to about 150 lines, M up to about 300, L up to 400, with test code expected at 1.5 to 3 times that.

**D-04, scope.** The review found that several spec features cannot be honest in V1. A webhook or process-signal driver needs a launcher the spec does not define. Branch-protection and bot audits need permissions that a read-only token may not have. A daily budget and a "dollars since last diff" rule both need a cost source that V1 only estimates. Deferring them keeps every badge and number in V1 backed by something the daemon observed. The cost is that V1 does less than the spec's Milestone 2 promises. Option (b) keeps the promise on paper and breaks operating rule 4 of the spec.

**D-08, git execution.** The review verified on git 2.56.1 that `status`, patch-form `diff`, `log` and `show` can run programs configured by the repository. An agent-controlled worktree is exactly where such configuration can appear. Option A (a shadow git directory) keeps line counts and patches for uncommitted work. Option D gives up those two things and is simpler. It never runs `diff-files` on the user's own index: there the command ran a planted clean filter in 198 of 200 rounds. It reads a private copy of the index whose time is set to 0. The copy has a limit: an edit that keeps the size of a file, within the same second in which git recorded that file, is not seen until git writes the index again or the file changes in a later second. The plan does not guess: spike M1-15 plants every known vector and picks the richest strategy that fires none of them.

**D-09, threat model.** A hook-based gate cannot stop an agent that is trying to escape it. The agent runs as the same user and can edit its own settings. The default says so plainly: Signalbox assumes a cooperative agent, detects some bypasses after the fact, and never claims a security boundary. A real boundary needs managed settings or operating-system separation, which the documentation names as the route.

**D-11, fail mode.** Fail-open keeps a developer working when the daemon is down, and means a gate can be silently absent. Fail-closed cannot be absent, and can lock a session out if the daemon will not start. The default is open, with closed mode as an explicit choice that ships only after uninstall and `doctor` exist, so there is always a way out.

**D-12, stop semantics.** A hook `deny` blocks one tool call. It does not pause the agent, which may try something else. The hooks reference documents that `continue: false` stops Claude and that a block at PostToolBatch stops the agentic loop. Open are a PreToolUse deny together with `continue: false`, and delivery to an idle session. The plan therefore defines two meanings, builds both on the verified deny, and lets spike S4 choose the turn-stop mechanism. Until S4 is recorded, the turn-stop parts of M2-49 are assumptions with a named fallback.

**D-13, what Approve means.** Signalbox does not merge in V1. Approving a merge review records a verdict tied to a SHA, and releases the agent's own merge command for that SHA through a pattern match that is labelled heuristic. Option C (Signalbox merges) is stronger and adds a write to GitHub, which needs its own authorisation model. It is left for later.

**D-15, cost.** The transcript file is an internal format. The review measured that summing per-line usage over-counts output tokens about 3.5 times, and found no cost field. V1 counts once per message id, includes subagent files, multiplies by a dated price table, and labels the result "estimated". The breaker may pause on that estimate because a late pause is worse than an early one, and it never acts when the source is `none`.

## 3. Architecture baseline

Each line is a choice the plan rests on, with the findings that justify it. The area specs written in M0 and M2 hold the detail.

| Area | Choice | Findings |
|---|---|---|
| Process model | One foreground daemon owns the database. The CLI and the hook are clients of the daemon; they never open the database. One instance per data directory, enforced by a lock file. | V2-01, V2-22, V1-16 |
| HTTP | Standard-library `net/http` with method and wildcard patterns, one route table, JSON for every `/api` answer including 404 and 405, server timeouts and a body limit per route. No router dependency. | V2-03, V2-06, V2-23 |
| Command layer | `internal/cli` returns the exit code and `cmd/signalbox/main.go` holds the only `os.Exit`. Commands exit 0 or 1. No command returns status 2 and the Go runtime never chooses the code, because Claude Code reads 2 from a hook as a block. The hook has its own table in its contract. | V1-14, V1-03 |
| Build | The product builds with cgo off. `go.mod` is written by hand with `go 1.27.0` and an `ignore` line for `web/node_modules`. The UI is embedded from `web/dist`, which keeps a tracked placeholder so a fresh clone compiles. | V2-29, V2-27, V2-28, V4-02 |
| Contract | Go types in `internal/domain` are the source of truth. TypeScript types are generated by an in-repo tool, with a drift check in CI. Go and TypeScript tests share golden fixtures written by the Go tests. | V2-09, V2-01 |
| Wire conventions | Prefixed UUIDv7 ids made by the server, RFC 3339 UTC on the wire and Unix milliseconds in storage, integer micro-USD, four token classes, null instead of absent, no null arrays. | V2-14, V2-11 |
| Layers | Request types, stored rows and the read model are separate. A field-ownership table says which sender may set each field, and a repeated write changes only the fields its source owns. Derived values are computed, not stored. | V2-11, V2-12 |
| Event stream | Server-sent events, snapshot first, then whole-entity events. A task event always carries the composed card of the read model. Only persisted, redacted data is published. A named keep-alive event carries the server time. A slow client is closed and reconnects. One stream per tab. | V2-02, V3-29 |
| Write path | One ingest service: validate, redact, store in one transaction, then publish. Collectors, the simulator, runners and the hook endpoint all use it. The ingest package exports one commit-and-publish function that owns the ordering mutex, so events leave in commit order. It is the only way to write to the store or to call the broker, and an import test enforces that. The writers outside the ingest methods go through it: the audit store (M1-10), repository registration (M1-17), the operator-login setting (M1-26), escalations (M2-08), `actions.Execute` (M2-10), holds (M2-14), the policy scheduler (M2-18), repo policy (M2-21) and retention (M2-62). After the changed row it publishes each affected task card (M1-49). | V1-22, V2-02 |
| Store | SQLite through `modernc.org/sqlite` in WAL mode: one writer connection, a reader pool, pragmas set per connection, forward-only embedded migrations with a backup before each, append-only audit log by trigger. | V2-16, V2-17, V2-18, V2-12 |
| Data directory | `~/.signalbox` (overridable), mode 0700, files 0600, with the database, lock file, runtime file, logs, backups and the local socket. | V2-19, V2-22 |
| Identity | A repository is its canonical git common directory with an opaque id. A task card is one registered repo, worktree and branch. Sessions attach to cards. | V2-10, V2-13 |
| Lifecycle | One table-driven reducer, applied in one transaction by one ingest call (M1-48). Hooks and collectors report events; they do not set stages. `needs_you` is derived from open escalations. | V3-01, V3-02 |
| Request security | Host allow-list, fetch-metadata and Origin checks, JSON content type on writes, no CORS, strict response headers, on every route from the first endpoint. An operator session from M2. | V1-06, V1-22, V3-22 |
| Local clients | The CLI and the hook reach the daemon over a Unix socket in the data directory, with no fallback to a TCP port. | V1-23 |
| Trust model | Cooperative agent. Capability classes (operator, ingest). The server sets actor and channel. Badges are derived from evidence and never claim more than was observed. | V1-05, V1-11 |
| External programs | One subprocess wrapper, one git runner and one `gh` runner. Fixed flags, argument arrays, scrubbed environment, deadlines. Git is 2.45.0 or newer and runs only in worktrees the daemon enumerated. Collection runs per repo on a schedule with single flight; a failure sets that repo's health and nothing else. | V2-24, V3-04, V3-05, V3-06, V3-08, V2-07 |
| Escalations | Open, then resolved or expired with an outcome. One tracked waiter. Three nested deadlines for an escalation that a waiting gate opened; one that the daemon opened has no deadline. Short server wait windows with a client loop, and a hold in force is answered before a stored approval. The server computes each gate and its blockers, and one table gives the allowed actions of each escalation. | V1-01, V3-25, V2-20 |
| Policy engine | One scheduler tick on the injected clock. Pure evaluators for the merge gate, overlaps, tool risk, loops and budgets. A gitignore-style path matcher written in the repository. | V3-03, V3-07, V3-11, V3-12, V3-15, V3-19 |
| Actions | Two shapes (resolve an escalation; apply or release a hold). Idempotent by key and request hash. Every action and refusal is audited with a server-set actor. | V2-04, V2-18 |
| Pins | Tool-call approvals are pinned to the call. Merge reviews are pinned to a SHA that the server checks against a fresh read. | V3-13, V2-08, V3-14 |
| Control | Holds are rows with a scope and a reason. A card shows desired and observed control state. Drivers in V1: `enforced_hook` and `advisory_only`. | V1-04, V3-17, V1-12, V1-10 |
| Actions | A stored answer is replayed first. Slow reads, such as a fresh HEAD, run before the transaction, and the transaction starts no subprocess. A hold queues one control command per covered task. | V2-18, V3-13, V1-24 |
| Claude Code | A thin hook that forwards the payload and prints the daemon's answer. A per-event output contract table is the test oracle; its event table sorts events into gating, hold and observe. Fixtures are recorded by a person, never written by hand. The hook has one exit point and a fail mode that is readable without the daemon. | V1-03, V1-16, V1-13, V1-14, V1-02, V4-01 |
| Cost | A `CostSource` interface with a provenance label on every figure. V1 ships a transcript estimate. | V1-08, V1-17 |
| Simulator | In-process, through the real ingest and control services, on its own database, seeded and clock-driven. | V3-21 |
| Frontend | React with a hand-written normalised store, a hand-written router, one exhaustive status table, and text nodes for all agent-supplied text. No state, router, diff or list library. A connection state machine and a keyboard manager are pure state machines with unit tests. Times come from the server clock. Views read state only through the store hook, so the control "Pause live updates" that ADR-0025 requires (built by M1-50) covers all of them. | V3-29, V3-27, V3-30, V3-24, V3-23, V3-32, V3-33, V4-08 |
| Tests | Three tiers, an injected clock, hermetic git and `gh` fixtures, and an acceptance table checked in CI. | V4-06, V4-02, V4-03 |

### Decision-record backlog

Records live in `docs/adr/`. Numbers are reserved by M0-02 and are never reused (finding V4-11). A record that comes with an area spec stays `Proposed` until the gate of that spec is recorded; the branch that records the gate sets it to `Accepted`. ADR-0013 is the exception: it stays `Proposed` at gate M0-17 until the owner's answers to questions 3, 4 and 7 of the dependency sheet are recorded (card M0-17). The task that fills an open part of a record sets the status of that record.

| ADR | Title | Written by |
|---|---|---|
| ADR-0001 | Single binary and embed layout | M0-09 |
| ADR-0002 | SQLite driver, libc pin, minimum Go and cgo-off builds | M0-13 (measurements added by M0-26) |
| ADR-0003 | Standard-library router | M0-02 |
| ADR-0004 | Contract source of truth and TypeScript generation | M0-10 |
| ADR-0005 | Snapshot-first event stream | M0-11 |
| ADR-0006 | Task and repository identity | M0-12 |
| ADR-0007 | Lifecycle reducer and stage semantics | M0-12 |
| ADR-0008 | Migration policy | M0-13 |
| ADR-0009 | Data directory and process model | M0-13 |
| ADR-0010 | Network exposure, threat model and operator session | M0-14 |
| ADR-0011 | Redaction guarantee and decoding policy | M0-14 |
| ADR-0012 | Test architecture | M0-09 |
| ADR-0013 | Package manager, Node policy and frontend stack | M0-08 |
| ADR-0014 | Git execution strategy and subprocess control | M0-15 (result added by M1-15) |
| ADR-0015 | Simulator contract | M0-34 |
| ADR-0016 | Wire conventions | M0-10 |
| ADR-0017 | Control actions, idempotency and holds | M2-01 |
| ADR-0018 | Escalation lifecycle, pins and merge review | M2-01 |
| ADR-0019 | Policy engine | M2-01 |
| ADR-0020 | Hook architecture, transport and fail modes | M2-39 |
| ADR-0021 | Claude Code version support and fixture provenance | M2-39 |
| ADR-0022 | Cost sources and provenance | M2-39 |
| ADR-0023 | Installer safety contract | M2-40 |
| ADR-0024 | Enforcement drivers and capability matrix | M2-01 |
| ADR-0025 | Accessibility baseline | M0-09 |
| ADR-0026 | Release, platform matrix and licence | M2-65 |

## 4. Dependency approval list

This is the whole third-party set for M0 to M2. Nothing is installed before gate M0-17. The exact versions are the ones the review verified on 2026-12-26. `tasks/deps-baseline/spec.md` (M0-08) adds the licence, install command and audit command for each row.

npm resolves only versions that are at least 7 days old (`min-release-age=7`, finding V2-30). The youngest pin, `vite` 8.4.6, was published on 2026-12-24, so M0-36 cannot create the lockfile before 2026-12-31T05:16Z unless the owner answers question 3 of the sheet otherwise at gate M0-17. An install that hangs under this setting means that a pin is too young; the setting stays.

| Name and version | Ecosystem | Purpose | Use | Alternative considered | First task |
|---|---|---|---|---|---|
| `modernc.org/sqlite` v1.64.0, with the indirect modules its `go.mod` requires, including exactly `modernc.org/libc` v1.80.1 | Go module | SQLite driver that builds without cgo | Runtime | A cgo driver: breaks simple cross-builds and the no-cgo rule of the spec | M0-24 |
| `react` 19.3.1, `react-dom` 19.3.1 | npm | The UI | Runtime (bundled into the binary) | A smaller view library: not what the spec names | M0-36 |
| `vite` 8.4.6, `@vitejs/plugin-react` 6.4.0 | npm | Build and development server | Development | A bare bundler script: more code to own | M0-36 |
| `tailwindcss` 4.3.5, `@tailwindcss/vite` 4.3.5 | npm | Styling | Development (build time) | Hand-written CSS only | M0-36 |
| `typescript` 7.1.2, `@types/react` 19.3.4, `@types/react-dom` 19.3.0 | npm | Type checking | Development | None | M0-36 |
| `vitest` 5.1.2 | npm | Unit tests for web logic, in a Node environment | Development | The Node test runner: weaker TypeScript and Vite integration | M0-36 |
| `@biomejs/biome` 2.6.12 | npm | Lint and format for the web code | Development | ESLint with Prettier: many more packages | M0-36 |
| `@playwright/test` 1.66.1 and its matching Chromium build | npm and a browser download | End-to-end tests against the built binary | Development | No real-browser test: the spec requires them | M0-40 |
| `@vitest/coverage-v8` 5.1.2 | npm | Coverage for the web logic gate | Development | No web coverage gate | M0-41 |
| `@axe-core/playwright` 4.14.1 (MPL-2.0) | npm | Accessibility scans | Development | Manual checks only | M1-45 |
| `actions/checkout`, `actions/setup-go`, `actions/setup-node`, each pinned by commit SHA | GitHub Actions | CI | Development (CI only) | Runner-image tools only: unpinned versions | M0-19 (`setup-node`: M0-41) |

The SQLite driver brings 13 further Go modules that only its module graph names. They come in through the tests of `modernc.org/libc`: Go downloads them and compiles none of them into Signalbox. Section 6.2 of the sheet lists them.

Tools the plan uses and does not vendor:

| Tool | Purpose | Use | Alternative considered | First task |
|---|---|---|---|---|
| Go toolchain 1.27 (`go 1.27.0` written by hand in `go.mod`) | Build and test | Development | An older Go: loses the standard-library JSON v2, UUID and `synctest` packages the plan relies on | M0-01 |
| C compiler (gcc) | `-race` test runs only; the product builds with cgo off | Development | No race tests: the spec requires them | M0-01 |
| Node with npm (`engines.node` of `^22.12.0 \|\| ^24.0.0 \|\| >=26.0.0`) | UI build and web tests | Development | pnpm, yarn or bun: not on the CI image or not installed here; npm ships with Node | M0-36 |
| git 2.45.0 or newer (the first version with `--no-lazy-fetch`, which every collector call uses) | Collectors at run time; fixtures in tests | Runtime, installed by the user | A Go git library: a large dependency that behaves differently from the user's git | M1-13 (tests), M1-16 (runtime) |
| `gh` | Pull request and check data | Runtime, optional; the user installs it and logs in | Calling the GitHub API with a token: Signalbox would hold a credential | M1-22 |
| GNU Make | Runs the `Makefile` targets, locally and in CI | Development | None: the spec plans a `Makefile` | M0-45 |
| ffmpeg | Video recording of a browser test run; Playwright's browser install brings it | Development | None: it comes with the browser install | M0-40 |
| `sqlite3` 3.54.1, the command-line program of SQLite (not the Go driver) | Checks a backup before a restore moves any file, and the restored database after it | Development: tasks try the restore commands with it. Open: no task uses it before the owner approves the sheet's row | The way without it (`tasks/store-schema-v1/spec.md`, section 8.3): a damaged backup then shows only at the next start | M0-25 |

The standing approval does not cover 18 rows of the sheet, because the plan did not name them as dependencies when the sentence was written (section 1): the 13 modules and ffmpeg, which the sheet found later; GNU Make, which the outline used from the start and no list named; and `@axe-core/playwright`, `actions/setup-node` and the C compiler (`gcc`), which the plan first named in the twenty minutes after the sentence. The owner decides on them at gate M0-17, and the record of M0-17 puts each of them to the owner. Until then the plan goes on with sixteen of them, which are in use already or come with a covered row. GNU Make ("approved as a tool", question 6) and `gcc` (for `-race` runs only) are tools that were on the machine: no task installs either, and the product spec asks for a `Makefile` and for race tests. ffmpeg comes with the browser download ("the headless shell and ffmpeg only", question 4). The 13 modules come with the driver: Go records them in `go.sum` when the driver is added and compiles none of them into Signalbox. `go mod tidy` puts their lines back when they are removed, and the sheet checks that the module is tidy (its section 6.4), so striking one of them strikes the driver and sends M0-24 back to planning. Going on with the sixteen is the session's choice: section 1 does not count them as given. It rests on the covered row or the rule that each comes with. It is not an approval of a row, and the owner can strike any of them. The other two are added on their own, and they waited for the owner's own words: `@axe-core/playwright` (M1-45) and `actions/setup-node` (M0-41). On 2026-12-26 the owner approved both in answer to the session's question (section 1); the record of M0-17 has the question and the answer. So sixteen rows are open now. The `cross` job of M2-65 uses `actions/setup-node` too, in the same workflow file (`ci.yml`). The sheet's row names the `web` and `e2e` jobs only, and the session counts the `cross` job as covered by the answer. The task that adds one of the two rows reads the record of M0-17 first, uses the pin of the sheet and vets the row as the sheet says.

Added on 2026-12-27. The sheet gained a 52nd row after the record of gate M0-17: the program `sqlite3` (sheet section 10.2; decision YF-4 of `tasks/cross-review-2/todo.md`; on `develop` since `30ee4ae`). The standing approval does not cover it, and no answer of the owner names it. So it is a nineteenth row outside the approval, and seventeen rows are open now. Unlike the other sixteen, the plan does not go on with it. No task installs the program. Until the owner approves the row, a task that tries the restore of the store uses the way without the program (`tasks/store-schema-v1/spec.md`, section 8.3) and says so in its notes. M0-25 is the first task whose card needs the program. The sheet also asks the owner whether the Purpose cells of `actions/setup-go` and `actions/setup-node` change (its section 9, rule 6, and section 18). The two rows stay approved as the record of M0-17 has them.

Deliberately not adopted: a Go router (chi), a Go linter suite (golangci-lint, staticcheck), a glob library, a UUID library, a state library (Zustand, React Query), a client router, a syntax highlighter, a virtual-list package, a file-watching package, jsdom and a component test library. `@types/node` is not adopted either: question 8 of the dependency sheet puts it to the owner at gate M0-17 with the default "not added". So nothing under `web/e2e/` is type-checked, and a type error there shows only when the suite runs. If the owner approves the package, a follow-up task adds it. M0-36 avoids Node APIs in the Vite configuration and under `web/src/`, and stops to ask if a file there needs them.

M3 may need more (a graph layout library for M3-04, an OpenTelemetry package for M3-11). Each is decided when its epic is split.

## 5. Conventions for every task

### Branches, commits and pull requests

- One task is one branch and, once the owner allows pushes, one pull request. The branch name is on the card: `<type>/<short-description>` with a type from `feat fix docs style refactor test chore perf ci build`.
- Create every task branch from the current `develop`, in a command of its own: `git worktree add -b <branch> .claude/worktrees/<task-id> develop`. If a dependency is not merged yet, use its branch as the base and note it. Before editing, check that `AGENTS.md` and `.claude/settings.json` exist in the worktree.
- The guard hook blocks a commit while `main` is checked out. In a linked worktree, commit with `git -C <absolute worktree path> commit`. The main working tree stays on `develop`.
- To pick up sibling work, run `git -C <worktree> merge develop`. Rebasing, amending and squashing committed work rewrite history and need the owner's word.
- Commit messages: `<type>(<scope>): <description>`.
- Record the branch and `git status` before editing. Stage only task-owned files and inspect the staged diff before committing.
- Each task has its own branch, linked worktree, `tasks/<task-id>/` folder, port and data directory. Linked worktrees are allowed since commit `79d014f` put the agent rules on `develop`.
- After a branch is merged into `develop` and `git -C <worktree> status --porcelain` prints nothing, remove its worktree with `git worktree remove <path>`, never with `--force` and never with `rm`. Keep the branch: deleting it needs the owner's word.
- Nothing is pushed and no pull request is opened until the owner says so.
- Never run `signalbox init-claude` against this checkout or a real `~/.claude` directory. Fixture repositories live outside this checkout and have no playbook hooks (finding V4-14).
- SQL files, fixtures and any text that contains destructive command strings are written with the file tools, not with shell heredocs, because the guard reads each heredoc line as a command.

### Test tiers and commands

All commands run from the repository root. Each target exists from the task named.

| Command | What it runs | From |
|---|---|---|
| `make build` | `CGO_ENABLED=0 go build` of `./cmd/signalbox`, with the version set at link time | M0-45 |
| `make fmt-check`, `make vet` | `gofmt -l` on the Go source directories must print nothing; `go vet ./...`, without and with the integration tag | M0-45; the second pass since M0-03 |
| `make test-unit` | `go test -race ./...` (unit tier; each test under 100 ms) | M0-03 |
| `make test-integration` | `go test -race -tags=integration ./...` (temporary files, real git, in-process daemon on an ephemeral port) | M0-03 |
| `make test` | `go vet`, then unit and integration tiers under `-race` | M0-45 |
| `make test-nocgo` | `CGO_ENABLED=0 go test -tags=integration ./...` (both tiers with cgo off) | M0-45; the tag since M0-03 |
| `make gen`, `make gen-check` | Regenerate the TypeScript types and route document; fail on drift | M0-22 |
| `make mod-check` | `go mod verify`, then `go mod tidy -diff`, both with `GOFLAGS=-mod=readonly` | M0-19 |
| `make adr-check` | The four checks of `docs/adr/README.md` | M0-19 |
| `make web-install` | `npm ci --ignore-scripts` in `web/`, only when the lockfile is newer than the last install | M0-36 |
| `make web`, `make lint`, `make typecheck`, `make web-test` | Vite build, Biome, `tsc --noEmit`, Vitest | M0-36 |
| `make e2e` | Build the binary with the UI, then Playwright on Chromium in simulate mode | M0-40 |
| `make e2e-browser` | Install the pinned Chromium for Playwright on a developer machine | M0-40 |
| `make web-audit` | `npm audit --audit-level=high`, then `npm audit signatures`, in `web/` | M0-41 |
| `make cover`, `make web-cover` | The coverage gates of 80 percent, for Go and for web logic | M0-41 |
| `make ci` | Everything CI runs, in the same order | M0-19, extended by M0-41 |
| `make recorder` | Build the development-only hook recorder | M0-06 |
| `make release-check` | Cross-builds and static-link checks | M2-65 |

The `-race` runs need cgo and a C compiler. The product build does not.

### Fixtures and the fake clock

- Time comes from `internal/clock`. No production code reads the time, sleeps or starts a timer through the `time` package, and no test sleeps on the real clock. Concurrency tests use `testing/synctest`, except where a goroutine waits on a mutex, a socket, a subprocess or a file: `synctest.Wait` hangs on those or cannot see them. Such a test is an ordinary `-race` test that joins its goroutines.
- Golden fixtures are written by Go tests and change only with the explicit `-update` flag. The TypeScript tests read the same files.
- Git fixtures are built by `internal/testutil/gitfix` with real git, `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_CONFIG_NOSYSTEM=1`, `GIT_TERMINAL_PROMPT=0`, and a fixed identity and dates.
- `gh` is replaced in tests by `internal/testutil/fakegh` on a temporary PATH, with `GH_TOKEN` and `GITHUB_TOKEN` cleared.
- Claude Code fixtures are recordings made by a person, sanitised by `tools/fixturesan` and stamped with the CLI version. They are never written by hand.
- Token-shaped test secrets are assembled at run time, so no secret-like literal is committed.
- Every test that starts a daemon uses port 0 and a temporary data directory. Tests never use port 4310 or `~/.signalbox`. Installer tests run under a temporary `HOME`, `CLAUDE_CONFIG_DIR` and `XDG_CONFIG_HOME`, and a guard fails the run if a target is outside the temporary root.

### Error envelope

Every `/api` error is JSON with the spec's shape: `{"error": "<CODE>", "message": "<text>"}` plus fields specific to the code. `HEAD_SHA_MISMATCH` adds `expected` and `actual`. The validation code adds a list of fields and problems. The gate-blocked code adds the blockers. The code table, with one status and one named test per code, is in `tasks/wire-contract-v1/routes.md` and in `internal/api`. Handlers never write plain-text errors.

### Redaction

One function in `internal/redact` serves every sink. It is field-aware and runs in the ingest service before a row is stored. Audit rows do not pass through an ingest method, so the audit store redacts their text in `Append` and leaves ids and SHAs unchanged (M1-10). Free text that the operator types (a note, a reply, a reason) is redacted once, in the service call that takes it, before it is stored or sent to an agent. The stream, the API and the logs only ever carry stored or redacted values. The pattern list is explicit and anchored. Logs go through `internal/logx`, which redacts every attribute.

### Command exit codes

Every command returns through `internal/cli.Run`. Success is 0. Every failure, including a usage error, is 1. Status 2 is reserved and no command returns it, because Claude Code reads 2 from a hook as a block (finding V1-14). `signalbox hook` follows the output and exit-code table in `tasks/claude-hook/spec.md`, and its argument errors follow the fail mode. Tests assert exit codes as numbers on the built binary.

### Subprocesses

Only `internal/proc` imports `os/exec`; a source scan enforces it. Git is started only by `internal/collectors/gitrun` and `gh` only by `internal/collectors/ghrun`. Calls use argument arrays, absolute tool paths, a deadline, null stdin, capped output and an allow-listed environment. Git runs only in a worktree the daemon enumerated for a registered repo. One exception: `init-claude` runs git in its own process to find the settings file of the one repository the person named (M2-55). The daemon never fetches, and never runs a program on behalf of an agent.

### Red and green runs

For each behaviour: write a stub that compiles, write the test, run it and see it fail on its assertion, then implement. Record in `tasks/<task-id>/todo.md` the command, the failing test name with its key output line, and the same command passing. A bug fix records the failing reproduction first. A refactor records the same check before and after. Never delete, skip or weaken a test, and never re-run a flaky test until it passes.

### High-risk tasks

A high-risk card names its area spec. The spec must be approved at its gate before code starts. The task notes link the spec and list the verification evidence, and an independent review runs before the branch is merged into `develop`. A task that touches CI, hooks, agent policy or `AGENTS.md` says on its card that an explicit owner request is required, and names the gate where that request is given.

Related high-risk tasks share one area spec, as finding V4-10 suggests. The review proposed thirteen areas; the plan uses nine, by merging redaction with API exposure, the three control areas into one, and release packaging into the foundation spec. Each spec has scope, acceptance criteria and verification steps; the three that can lose user data (store, control plane, installer) also have a recovery plan that a person confirms.

| Area spec | Written by | Approved at | High-risk tasks it covers |
|---|---|---|---|
| `tasks/deps-baseline/spec.md` | M0-08 | M0-17 | M0-19, M0-24, M0-36, M0-40, M0-41, M1-45 |
| `tasks/foundation-ci/spec.md` | M0-09 | M0-18 | M0-19, M0-35 to M0-37, M0-40, M0-41, M1-44, M1-45, M2-65 |
| `tasks/wire-contract-v1/` (`spec.md`, `routes.md`, `stream.md`, `lifecycle.md`) | M0-10, M0-11, M0-12 | M0-18 | M0-20 to M0-22, M0-28, M0-33, M1-01 to M1-03, M1-05, M1-17, M1-27 to M1-29, M1-31, M1-48, M1-49, M2-54, M2-70, M2-71 |
| `tasks/store-schema-v1/spec.md` | M0-13 | M0-18, with its recovery plan | M0-23 to M0-25, M0-31, M0-32, M0-35, M1-06 to M1-10, M1-48, M2-62 |
| `tasks/security-baseline/spec.md` | M0-14 | M0-18 | M0-27 to M0-29, M0-32, M1-04, M1-09, M1-10 (redaction only), M1-11, M2-03 to M2-05, M2-07 |
| `tasks/collectors/spec.md` | M0-15 | M0-18 | M1-14, M1-16 to M1-20, M1-22 to M1-26, M1-28, M1-29 |
| `tasks/control-plane/spec.md` | M2-01 | M2-02, with its recovery plan | M2-03, M2-05 to M2-18, M2-20, M2-21, M2-23, M2-48 to M2-50, M2-71 |
| `tasks/claude-hook/spec.md` | M2-39 | M2-41 | M2-42, M2-44, M2-45, M2-47 to M2-49, M2-51, M2-53, M2-54, M2-58, M2-59, M2-70 |
| `tasks/init-claude/spec.md` | M2-40 | M2-41, with its recovery plan | M2-55 to M2-58 |

To keep the repository rule literal, each high-risk task also has `tasks/<task-id>/spec.md`: a short file that links its area spec and repeats the card's scope, acceptance criteria and verification steps. Its approval is the area spec's approval at the gate (D-01). If the owner wants a separate approval per task, only that step changes; the tasks and their order do not.

M3 epics that are high-risk get their specs when they are split.

## 6. Test strategy and CI jobs

### Layers

| Layer | What it proves | Where |
|---|---|---|
| Unit (Go) | Pure logic: parsers, matcher, reducer, policy evaluators, redaction, validators. Under `-race`, with the manual clock. | Every feature task |
| Contract | Go and TypeScript agree: golden fixtures, generated types, drift check, route-table test, error catalogue test. | M0-21, M0-22, M0-38, M1-03, M1-05 |
| Integration (Go) | Real SQLite files, real git in temporary repositories, the fake `gh`, an in-process daemon on an ephemeral port. | Store, collector and API tasks; M1-46, M2-38 |
| Security suite | Request checks on every route, capability classes, redaction corpus and fuzzing, planted git vectors, path policy. | M0-27, M0-29, M1-15, M1-16, M2-05 |
| Web unit (Vitest, Node environment) | Store, selectors, state machines, formatters, the diff parser, the status table. React component files are outside the coverage denominator. | Web tasks |
| End to end (Playwright, Chromium) | The built binary with the embedded UI in simulate mode: skeleton, accessibility, triage, stop and resume. | M0-40, M1-45, M1-46, M2-36, M2-37 |
| Replay | Recorded Claude Code payloads through the built hook binary to a real daemon, compared with the contract table. | M2-60, M2-61 |
| Resilience | Restart, crash, corruption, migration from each schema version, 200 waiters. | M2-63, M2-64 |
| Manual | Screen reader, forced colours, real repository with `gh`, Claude Code spikes and validation. Each has a checklist and a named person. | M0-42, M1-47, M2-68 |

Coverage gates are 80 percent for Go (excluding `cmd/`, `tools/` and generated code) and 80 percent for web logic. Every acceptance criterion has a named test in `docs/acceptance.md`, and CI fails if a named test does not exist.

Not automated, by rule: nothing in CI and no agent step starts the `claude` CLI, uses `gh` with real credentials, or touches a real settings file.

### The spec's six required test groups

| Spec section 8 group | Tasks |
|---|---|
| 1. Schema, contract and API | M0-21, M0-22, M0-27, M1-04, M2-10, M2-11 |
| 2. Claude Code hook and transcript parser | M2-42, M2-43, M2-53, M2-60 |
| 3. Gate and policy engine | M2-12, M2-19, M2-20, M2-38 |
| 4. Long-poll integration | M2-09, M2-38 |
| 5. Worktree overlap | M1-21, M1-46 |
| 6. Single binary and UI end to end | M0-40, M1-45, M2-36, M2-37 |

### CI jobs

Workflow edits need an explicit owner request (given at M0-18 and M2-02). A person sets branch protection and the required checks (M0-43). Actions are pinned by commit SHA; workflows have read-only permissions and use no secrets.

| Job | Runs | Added by |
|---|---|---|
| `go` | `make fmt-check`, `make vet`, `make test` under `-race` on Ubuntu 24.04 | M0-19 |
| `nocgo` | `CGO_ENABLED=0` build and test | M0-19 |
| `fresh-clone` | `go build`, `go vet` and `go test` with no Node and no UI build | M0-19 |
| `web` | Install with scripts disabled, `npm audit`, Biome, type check, Vitest with coverage, Vite build | M0-41 |
| `gen-check` | Generated types and route document match the Go source | M0-41 |
| `e2e` | Build the binary with the UI; Playwright on Chromium | M0-41 |
| `cross` | cgo-off builds for darwin and linux on amd64 and arm64; static-link and embed checks | M2-65 |
| `macos` (scheduled) | `make test` on macOS | M2-65 |

## 7. Milestones

The task list is in `todo.md`, and the detail is on the task cards.

### M0 · Foundation and walking skeleton (46 tasks)

**Goal.** Lay the ground and prove the thinnest end-to-end slice: simulated tasks go through the one ingest path, are redacted, stored in SQLite, published on the stream, and rendered as cards by a React page served from the single binary, with the security floor in place.

**Exit criteria.**

1. `make ci` passes locally and in GitHub Actions on the default branch. The hosted part needs a push, so it stays open while work is local.
2. The `fresh-clone` job passes with no Node installed.
3. The Playwright smoke test passes against the built binary in simulate mode and reports no content-security-policy violation.
4. The API security suite passes (cross-site POST refused, wrong Host refused on GET and stream, `text/plain` POST gets 415, headers present).
5. `make gen-check` reports no drift.
6. Gates M0-16, M0-17, M0-18 and M0-43 are done. M0-43 needs the hosted runs first. M1 work does not wait for it: it needs only the dependencies on each card.

**Manual steps.** All by the owner: the worktree check of M0-16, the open questions and rows of M0-17, the recovery plan of M0-18, M0-43, and the Claude Code spikes in M0-42. M0-42 is scheduled here and may finish during M1; it blocks only M2-39 onward.

### M1 · Contract freeze, collectors and the read-only control plane (50 tasks)

**Goal.** Freeze contract v1, then deliver the spec's Milestone 1 honestly: git and GitHub collectors that never run repository-configured programs, the full simulator scenario set, and the read-only Board, Drawer, metrics strip and Guardrails view.

**Exit criteria.**

1. Contract v1 is frozen (M1-05 merged, drift check clean, route-table test passing).
2. AC-M1-1: the built binary in simulate mode shows at least 8 cards across 3 repos, live heartbeat age and spend, a card in Needs You for the open permission ask, one personal-login violation and one missing-CI alert, and writes nothing outside its temporary directory.
3. AC-M1-2: a temporary repository with three worktrees shows branch, 40-hex HEAD and diff statistics that match git; the two worktrees that change the same file are flagged; a failing second repository shows a health banner and does not stop the first.
4. AC-M1-3: with `gh` absent, unauthenticated, slow, silent or missing a required check, the check renders as `missing` with a text cue, never as `pass`.
5. The planted-vector suite passes: no repository-configured program runs during collection.
6. The accessibility scan and the keyboard-only run pass.
7. `make ci` is green.
8. Gate M1-47 is done.

**Manual steps.** The owner performs M1-47: a screen-reader pass, a forced-colours review, and a trial on a real repository with `gh` logged in.

### M2 · Interactive control plane, Claude Code hooks and emergency stop (71 tasks)

**Goal.** Let the operator act, and make every action honest: the operator session, runner ingest, escalations with a blocking wait, SHA-pinned idempotent actions with audit rows, the merge gate, holds and emergency stop, the policy engine, the Inbox with keyboard triage, and then the Claude Code hook, installer, cost estimate and `doctor`, built from recorded evidence.

**Exit criteria.**

1. The control-plane acceptance tests pass (merge gate and override, SHA pin with idempotent replay, fleet freeze through restart and resume, budget breaker).
2. The browser tests for triage, drift, gate expiry, stop and resume pass in simulate mode.
3. The replay harness passes for every installed event on every recorded CLI version. An event that could not be recorded is named, with the reason, on the list of M2-42 and in the release review.
4. The failure matrix and the latency budget pass.
5. The installer tests pass and prove no write outside the temporary root.
6. The restart, crash, corruption and waiter load tests pass.
7. `make ci` is green, including cross-builds.
8. Gate M2-68 is done.

**Manual steps.** The owner performs M2-02 and M2-41; a person confirms the control-plane recovery plan at M2-02 and the installer recovery plan at M2-41. A person with an authenticated Claude Code CLI runs the validation checklist at M2-68 in a fixture repository outside this checkout, and the owner does the release review. At M2-68 the owner, or a person the owner names, also runs the WSL2 and SSH port-forward steps of the platforms page (M2-66) and records the result; a row nobody can run stays "not verified".

### M3 · Spec V2 and V1 deferrals (14 epics)

**Goal.** Deliver Project Folders, the Spatial Map, the Lock Board and the Glance view, plus the items V1 deferred. No epic starts before the V1 decision of M2-68 is recorded, unless the owner names the epic. Each epic is split into task cards, with the owner's approval, before it starts.

**Exit criteria.**

1. `/glance` at 375 by 812 pixels has no horizontal overflow, updates live and has working deep links.
2. Two tasks that edit or claim overlapping files show a conflict edge on the Spatial Map and a conflict badge on both cards.
3. Each deferred item that was built has acceptance tests in `docs/acceptance.md`.

**Manual steps.** The owner approves each epic's split and specs. Whether the standing approval of section 1 reaches them is asked at M2-68. Manual checks are defined at the split. An epic that changes what a V1 test pins replaces that test and names both tests in its notes.

## 8. Critical path, parallel lanes and single-writer files

### Critical path

The heaviest dependency chain in each milestone is below. It is computed from the `depends` lines with task sizes as weights (S 1, M 2, L 3). Each arrow is a direct `depends` link. Bold items are owner gates. How long a gate waits is the largest unknown and is not in the weights.

- **M0:** M0-02 → M0-10 → M0-11 → M0-14 → **M0-18** → M0-23 → M0-24 → M0-25 → M0-31 → M0-32 → M0-33 → M0-35 → M0-39 → M0-40 → M0-41 → **M0-43**. The contract chain (M0-20 → M0-21 → M0-28 → M0-29) joins at M0-33. The web chain (M0-22 → M0-36 → M0-38, and M0-36 → M0-37) joins at M0-39. The web chain cannot start before 2026-12-31T05:16Z (section 4), so M0-36 sits late in the checklist; the server tasks M0-19 to M0-35 are the work to do meanwhile.
- **M1:** M1-01 → M1-02 → M1-03 → M1-04 → M1-05 → M1-06 → M1-07 → M1-08 → M1-09 → M1-48 → M1-18 → M1-19 → M1-21 → M1-30 → M1-31 → M1-46 → **M1-47**. The contract freeze (M1-05) is on this path: the store, read API, simulator and UI lanes wait for it. The GitHub chain (M1-18 → M1-23 → M1-29) joins at M1-30 with the same weight as M1-19 → M1-21. The UI chain (M1-32 → M1-36 → M1-38 → M1-39 → M1-40) joins at M1-45. The git chain (M1-13 and M1-14 → M1-15 → M1-16) joins at M1-17.
- **M2:** M2-01 → **M2-02** → M2-04 → M2-03 → M2-05 → M2-06 → M2-07 → M2-08 → M2-11 → M2-15 → M2-19 → M2-48 → M2-49 → M2-51 → M2-58 → M2-66 → **M2-68**. The hook chain (M2-39 → M2-40 → **M2-41** → M2-42 → M2-43 → M2-45) joins at M2-48. The hold task (M2-10 → M2-14) joins at M2-15, and the poll and driver chain (M2-15 → M2-16 → M2-17) joins at M2-49.

Across milestones the heaviest chain has 35 tasks. It runs from M0-02 to M0-18 as above, then M0-20 → M0-21 → M0-22 → M0-36 → M0-38 → M1-01, then the M1 chain to M1-19, then M1-20 → M2-06 and the M2 chain to M2-68. It passes through M0-36, so the date of the npm lockfile (section 4) is on it.

The spike gate M0-42 is off the critical path until M2-39. Running it during M0 or M1 keeps it off.

### Parallel lanes

| When | Lanes |
|---|---|
| M0 before gate M0-18 | The start-now tasks, one linked worktree each, as far as their dependencies allow. |
| M0 after gate M0-18 | Contract (M0-20 to M0-22). Store (M0-23 to M0-26, M0-31). Redaction (M0-27). CI (M0-19). Then the server tasks (M0-28 to M0-35), and web (M0-36 to M0-38) from 2026-12-31 on. |
| M1 before the freeze (M1-05) | Only work that does not touch the contract: logging (M1-11), the git fixture helper (M1-13), the subprocess wrapper (M1-14), the git strategy spike (M1-15), the router shell (M1-33). |
| M1 after the freeze | Lifecycle (M1-12). Store and ingest (M1-06 to M1-10, M1-48, M1-49). Git (M1-15 to M1-21). GitHub (M1-22 to M1-26). Read API (M1-27 to M1-29). Simulator (M1-30, M1-31). Web (M1-32 to M1-43, M1-50). |
| M2 after gate M2-02 | Control backend (M2-03 to M2-23, M2-69). Web (M2-24 to M2-35, M2-71). Hardening (M2-62 to M2-65). |
| M2 after gate M2-41 | Hook (M2-42 to M2-54, M2-59, M2-70). Installer (M2-55 to M2-58). |

Each lane has one branch, one linked worktree, one `tasks/<task-id>/` folder, one port and one data directory. A card's `parallel` line names tasks that touch different files.

Every M0 to M2 task is in the dependency closure of gate M2-68, so V1 cannot close with a task unfinished. One is left out on purpose: M0-46 changes only the planning files, and it runs right after M0-41 so that its new ratings reach the M1 and M2 cards early.

### Single-writer files

Only one open branch at a time may change each of these (finding V4-13). A task that needs one of them says so in its notes and merges the current `develop` into its branch before review; it never rebases.

| File or resource | Writers |
|---|---|
| `go.mod`, `go.sum` | M0-01, M0-24 |
| `web/package.json`, `web/package-lock.json` | M0-36, M0-40, M0-41, M1-45 |
| `internal/cli` command table | M0-01, M0-35, M1-17, M1-44, M2-04, M2-03, M2-23, M2-44, M2-55, M2-56, M2-57, M2-58, M2-62 |
| `internal/api/routes.go` | M0-28, M0-33, M0-37, M1-03, M1-04, then one handler task at a time |
| `internal/domain`, golden fixtures, `web/src/types/api.ts`, `tasks/wire-contract-v1/CHANGELOG.md` | M0-20 to M0-22, M1-01, M1-02, M1-05. After the freeze one branch at a time, each with a changelog entry: M2-54, M2-70, and M2-22, M2-45, M2-51, M2-52 and M2-59 if they need a contract change. After merging `develop` in, write the digest again and run `make gen-check` |
| Migration numbers in `internal/store/migrations/` | M0-31 (0001), M1-06 (0002), M1-07 (0003); the next free number is recorded in `todo.md` |
| `internal/ingest` public methods | M0-32, M1-09, M1-48, M1-49, M2-06, M2-07, M2-14, M2-54 |
| `Makefile` | M0-45, M0-03, M0-06, M0-19, M0-22, M0-36, M0-40, M0-41, M2-65 |
| `.gitignore` | M0-01, M0-45, M0-40 |
| `README.md` | M0-44, M1-16, M2-66 |
| `.github/workflows/` | M0-19, M0-41, M2-65, each on explicit request |
| `AGENTS.md`, `CLAUDE.md`, `.claude/` | M0-16, and M0-43 or M2-68 only if the owner requests the edit |
| ADR numbers | Reserved in M0-02 |
| `docs/acceptance.md` | M0-41, M1-45, M1-46, M2-36, M2-37, M2-38, M2-60 |
| `tasks/v1-plan/todo.md` | The orchestrating session, in batches after merges; a gate adds its record on its own branch |

## 9. Deliberately deferred or cut from V1

### Moved to M3

| Spec item | Where it goes | Why | Findings |
|---|---|---|---|
| `--lan` and `--bind` with a bearer token, which is also the route to access over Tailscale | M3-05. V1 rejects both flags with a message. For a headless remote host V1 documents an SSH port-forward to the same port (M2-66). | Remote access needs a session and scope model that V1 does not have. The V1 Host allow-list admits only the bound loopback names, so a LAN or tailnet name is refused until M3-05 decides how to admit one. | V1-20, V4-17 |
| `webhook` driver | M3-14. The name is reserved and rejected. | No runner registers a callback in V1, so it could not be tested honestly. | V1-12, V4-17 |
| `process_signal` driver and holding queued work | M3-14. | V1 has no launcher, so the daemon owns no process to signal and starts no queued work. `queued` is a runner-reported stage. | V1-12, V4-15, V4-17 |
| JSONL dropbox watcher | M3-07. | It needs its own envelope, offset and safety design. HTTP ingest covers the same runners in V1. | V3-10, V4-17 |
| Transcript chunk storage and the Raw Transcript tab content | M3-08. The tab ships as a designed empty state. | Storing transcript text is a secrets and retention risk that needs its own spec. | V3-31, V4-17 |
| Command palette | M3-12. The shortcut shows a hint. | Not needed for triage; every action has a direct key. | V4-17 |
| Light theme | M3-12. | One theme that passes contrast is better than two that are half tested. | V4-17 |
| Branch protection, merge queue and bot audit | M3-09. V1 shows these values as "not checked". | What a read-only token can see is unverified. | V3-09, V4-17 |
| Daily budget enforcement | M3-10. The value is stored and shown as not enforced. | It needs day boundaries, repo-wide pause and rollover rules, on top of a cost source V1 only estimates. | V3-17, V4-17 |
| The "more than 2 dollars since the last diff" loop rule | M3-10. | It misfires on uncommitted and read-only work. | V3-12, V4-17 |
| `init-claude --global` | M3-13. V1 rejects the flag. | Editing the user-level settings file needs its own recovery plan. | V1-07, V4-17 |
| Explicit and inferred path claims (`claimedPaths`) | M3-02. The field stays empty in V1. | Inferred claims are guesses; explicit claims arrive with the lock board. | V3-07 |

### Cut or changed in V1, with no later task

| Spec statement | What V1 does instead | Findings |
|---|---|---|
| Syntax-highlighted diff | A plain unified diff rendered as text. | V3-30, V4-17 |
| The hook inspects git, worktree and transcript state itself | The hook forwards the payload. The daemon reads git and transcripts. | V1-16, V1-17, V1-25 |
| About 5 ms hook start-up | A measured latency budget at p95. | V1-19, V2-21 |
| Freeze "immediately" halts agents | A hold takes effect at the next tool call or prompt. The banner says so and shows which sessions acknowledged. | V1-04 |
| A local marker file that tells the hook about a freeze | Not built. A hold is enforced through the daemon. In open mode a stopped daemon enforces no hold; the guide says so (M2-66), and closed mode is the alternative. | V1-02 |
| Stale and offline thresholds as settings | The values are read from a setting (default 5 and 15 minutes). No V1 route changes them. | V3-03 |
| A list of required checks that the operator edits | The list is empty in V1 and no route changes it. A repo without GitHub rests on `requireCiForMerge` alone. | V3-15 |
| Kill ends the task | For a hook-only session Kill is a lock-out, labelled "Locked out; process still running". | V1-10 |
| Reply to any card | Reply works on a pending gate. There is no reply to an idle session. | V1-09, V1-10 |
| `Notification` opens a decision or blocked escalation | It is an attention signal only. | V1-09 |
| `Stop` moves the task to `in_review` or `needs_you` | Stop ends a turn. Stages follow the lifecycle table; pull request state comes from the poller. | V3-01 |
| One `POST /api/v1/control/actions` endpoint with a client-supplied actor and timestamp, scope `agent` | Two routes (resolve an escalation; apply or release a hold); the server sets actor and time; scope is `task`. | V2-04, V2-18 |
| `GET /escalations/:id/wait?timeoutSec=300` blocks for five minutes | Short server windows with a client loop, and the answers `resolved`, `pending`, `paused`, `expired`. | V1-01 |
| Escalation status `overridden`; `activeEscalationId` | Override is a resolution action. The card lists its open escalation ids. | V1-01, V3-02 |
| `repoId` is "org/repo"; `costUsd` is a number | An opaque repo id with a display name; integer micro-USD. | V2-13, V2-14 |
| Strict decoding with `DisallowUnknownFields` everywhere | Strict for operator requests; tolerant for runner and Claude Code payloads. | V2-05, V1-15 |
| Redaction of high-entropy secrets | An explicit pattern list only. | V1-21 |
| Hook settings as command strings with `"matcher": "*"` | Exec-form handlers with an absolute path and arguments, no matcher, one entry point. | V2-26, V1-13 |
| An optional GitHub API token | `gh` only. Signalbox never holds a GitHub credential. | V2-19, V3-16 |
| `tokenScopeSummary` on the agent identity | Kept in the contract and always null in V1. | V3-09 |
| chi, Zustand or React Query; Go 1.23 | Standard-library router, a hand-written store, Go 1.27. | V2-03, V4-08, V2-29 |
| An interactive simulator in Milestone 1 | Generation only in M1; it reacts to actions from M2-22. | V3-21 |
| Weekend-sized milestones | Gated milestones. | V4-09 |
| Cost per merged task and reviewer pass rate in Milestone 1 | Shown as "unknown" with a reason in M1; computed from M2-13 and M2-54. | V2-15, V3-18 |
| Policy controls editable in Milestone 1, which is read-only | M1 shows the policy values read-only (M1-43). Editing arrives in M2 with audited routes and a small form (M2-21, M2-35). | V4-16 |
| Inbox sorted by urgency, then wait time, then blocking impact | Urgency, then blocking impact, then longest wait, as two headed sections of one list. | V3-26 |
| One key or one click approves | High-risk approvals, merge reviews and overrides need a second keypress, and action keys are ignored while the operator types. | V3-23 |
| The hook prints `allow` for tool calls that are not gated | It prints nothing for them, so the permission flow of Claude Code is untouched. It prints `allow` only for the exact call the operator approved. | V1-03 |
| `--fail-mode=closed` as a flag on the hook command alone | Closed mode is an explicit install choice that also sets the failure handling in the settings entry. It needs Claude Code 2.1.295 or later and ships only after uninstall and `doctor` exist (M2-58). | V1-02 |
| `init-claude` merges hooks into the settings file when run | It prints by default. `--write --repo` writes with a backup, an atomic replace and an uninstall command (M2-55, M2-56). | V1-07, V2-25 |
| Approving a merge review has no defined effect | Approve records a verdict pinned to a SHA and lets the merge command of the agent pass at that SHA. Signalbox does not merge. | V3-14 |
| A live Claude Code session as an automated acceptance test | Hermetic installer tests, an automated replay, and a checklist a person runs. | V1-18 |
| A scheduled job that watches the Claude Code hook documentation for changes (a review suggestion, not in the spec) | Not built. `doctor` warns outside the tested version range, and a person re-records fixtures on a new CLI version and runs the replay. | V4-01 |

Each row is a proposed spec amendment; the wording is in `tasks/v1-plan/spec-review.md`.

### V3 in the spec: not planned

- Structured Audit and Replay explorer.
- Desktop menu-bar companion.
- External attention webhooks (Slack, Discord, ntfy).

## 10. Risks and how the plan watches them

| Risk | How the plan watches it | Where |
|---|---|---|
| Claude Code behaviour the review could not verify: whether a PreToolUse deny together with `continue: false` ends the turn, whether the terminal dialog coexists with a waiting hook, `ask` in each permission mode, delivery to an idle session, concurrency of parallel tool calls, cost sources. Documented, so the spikes only confirm it: `continue: false` and a PostToolBatch block stop the turn, a worktree session reads the local settings file (`.claude/settings.local.json`) of the main checkout, `/clear` changes the session id, and hooks inherit the environment | Human-run spikes S1 to S5 with outcome-defined done conditions. The hook spec may cite only the verified review, a page of the official documentation or a spike result. Every spike-dependent behaviour has a named fallback. | M0-07, M0-42, M2-39, M2-49, M2-59 |
| Owner gates stall the work | Sixteen start-now tasks. Gates are batched (three open M0). Defaults are written down. `todo.md` lists what waits on the owner. The mark `[~]` lets work continue past a gate whose approval exists and whose person's part is open. M0-42 can run any time after M0-07. M1-13 also needs no gate. | M0-16 to M0-18, `todo.md` |
| The contract changes after the freeze | Hook-needed fields are in v1 from the start. A changelog check guards fixtures and the route table. Changes are additive. | M0-10, M1-05 |
| Git runs a program planted in a repository | One git runner, fixed flags, and a planted-vector suite that stays as a regression test. The strategy is chosen by a spike, not assumed. | M1-15, M1-16 |
| SQLite driver unknowns: start-up cost, binary size, behaviour under `-race`, file modes | The first store task runs under `-race` and asserts file modes. A measurement task records size and start-up. The hook path links no store code. | M0-24, M0-26, M2-44 |
| The hook misses its latency budget | Early measurement, a thin hook, and a benchmark on the built binary. | M0-26, M2-61 |
| The transcript format changes | Version-stamped recorded fixtures, a tolerant parser, and a downgrade to provenance `none` on an unknown shape. An OpenTelemetry source is an M3 epic. | M2-42, M2-53, M3-11 |
| Data loss in a settings file or a migration | Area specs with a recovery plan a person confirms. Backup before every write or migration. Print by default. Hermetic tests with a guard on the target path. | M0-13, M0-25, M2-40, M2-41, M2-56 |
| An enforcement claim the runtime cannot back | Badges are derived on the server from evidence. A never-claim list is checked against UI strings and documents. Heuristic rows are labelled. | M2-17, M2-51, M2-66 |
| Chromium does not start on the developer machine (an Arch-based system). M0-08 started the pinned headless shell once by hand there; that Playwright starts it is unverified until M0-40 | No system package is installed and no switch skips the step. If it does not start, the e2e step of `make ci` is an open gap in each task's notes, and M0-41 is not marked `[~]` before the hosted job has run. | M0-40, M0-41 |
| `gh` behaves differently from the fake: required checks that never reported, GraphQL fields with read-only access | Absence always maps to `missing`. The owner's real-repository trial records what is seen. The audit epic starts with a spike. | M1-24, M1-47, M3-09 |
| Platform differences not verified: WAL on a Windows-mounted path under WSL2, case-insensitive volumes, `localhost` against `[::1]`, peer credentials on macOS | The local socket removes the port question for local clients. The risk gate treats a path that differs from a protected pattern only in case as protected. Linux CI on every change and a scheduled macOS job. The documentation lists what was tested, not what is assumed: its platform table marks WSL2 and a real SSH port-forward "not verified" until a person records a run. | M2-04, M2-47, M2-65, M2-66, M2-68 |
| Lanes collide on shared files | Single-writer list, one linked worktree per task cut from `develop`, no contract-touching lanes before M1-05. | Section 8 |
| A task outgrows 400 lines of production code. M0-04 and M0-05 came out at 1.6 and 1.3 times the production code their cards estimated | Deliver the part before the split point that the Size line names, and report the rest. The orchestrating session gives the rest the next free id in the milestone, puts it in the checklist where its dependencies put it, and records the split in `todo.md`. M0-46 compares every M0 estimate with the measured size and re-rates M1 and M2. The owner may change what counts (D-01). | Every task; M0-46 |
| Code is written while the plan is still being drafted or validated, so a card and the code disagree | The cards are the source of truth. A card of a task that was built ahead of it is corrected to what was built; what is missing goes into a later task or a new one, not into the finished branch. | `todo.md`, section 8 |
| The price table is wrong or stale | The table is dated, costs are labelled "estimated", and an unknown model shows "cost unknown". | M2-54 |
| Repository settings not yet checked: visibility, branch protection, required reviewers | The owner sets and confirms them; no agent calls the settings API. | M0-43 |

