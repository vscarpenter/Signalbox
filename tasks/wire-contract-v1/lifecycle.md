# Wire contract v1: identity and lifecycle

- Status: Proposed. The owner approves or changes it at gate M0-18.
- Written by: task M0-12, on 2026-12-26.
- Decision records: [ADR-0006](../../docs/adr/0006-task-and-repository-identity.md) (task and repository
  identity) and [ADR-0007](../../docs/adr/0007-lifecycle-reducer-and-stage-semantics.md) (lifecycle reducer and
  stage semantics). They hold the reasons and the alternatives; this file holds the rules.

## 1. How to read this document

This is the fourth document of the area spec `tasks/wire-contract-v1/`. [`spec.md`](spec.md) defines the types,
the enums and who may set a field. This file says what a repository and a card are, how a working directory
finds its card, and what each event does to a card. Field and enum names are those of `spec.md`. "Product
spec", "review", "plan", "daemon", "runner", "hook" and `L<n>` mean what `spec.md` section 1 says.

### 1.1 Scope

Repository identity, task identity, sessions, the resolver, lifecycle events, the stage grid, the turn table,
the hook events, board columns, retention, attention rules, the definition of an overlap, the identity policy.

### 1.2 Out of scope

| Subject | Where |
|---|---|
| Field tables, enums, derivation of urgency and risk | `spec.md`, M0-10 |
| Routes, error codes, stream events | `routes.md` and `stream.md`, M0-11 |
| Tables, columns, migrations | `tasks/store-schema-v1/spec.md`, M0-13 |
| The git and `gh` commands, base branch, changed paths, the default ignore list | `tasks/collectors/spec.md`, M0-15 |
| Stale and offline timing | M2-18 |
| Holds, Kill, the resolution matrix, admission of a runner's first call | `tasks/control-plane/spec.md`, M2-01 |
| Explicit path claims and the lock check | M3-02 |

### 1.3 Tasks this document covers

M1-12 (reducer), M1-17 (registration), M1-18 (worktrees and resolver), M1-21 (overlaps), M1-23 (pull requests),
M1-26 (identity), M1-34 and M1-36 (columns and cards), M1-48 (`ApplyLifecycle`), M2-06 (runner upsert and
heartbeat), M2-18 (awaiting-input item), M2-45 and M2-46 (hook events), M2-71 (mark done).

### 1.4 Acceptance criteria

1. The grid of section 6.2 has a stage or `ignored` for every event and stage. The test of
   M1-12 `should_match_documented_table_when_go_table_is_rendered` compares it with the Go table cell by cell.
2. `done` is reached only by a merged pull request or by the operator, `canceled` only by a pull request closed
   unmerged or a removed worktree, `failed` only by a runner's report, and `needs_you` by no event.
3. Every event has a row in the turn table of section 7.2. No turn event changes a stage.
4. Every stage has exactly one board column (section 9.1).
5. Every rule RI, TI, SE and CW has a worked example (section 5).
6. Each of the fourteen hook events names its lifecycle event or "None" (section 8).

### 1.5 Verification steps

From the repository root. The first command lists three files; the others print nothing.

```sh
ls tasks/wire-contract-v1/lifecycle.md docs/adr/0006-*.md docs/adr/0007-*.md
for e in SessionStart SessionEnd UserPromptSubmit PreToolUse PermissionRequest PostToolUse PostToolUseFailure PostToolBatch Stop StopFailure Interrupt SubagentStop PreSkillShellCommand Notification; do if ! grep -qw "$e" tasks/wire-contract-v1/lifecycle.md; then echo "missing $e"; fi; done
for s in queued working needs_you in_review done failed canceled; do if ! grep -q "$s" tasks/wire-contract-v1/lifecycle.md; then echo "missing $s"; fi; done
! grep -n -E '\| *\|' tasks/wire-contract-v1/lifecycle.md
```

### 1.6 Recovery plan

This file changes no data. The code built from it writes only Signalbox's own rows. A wrong stage is corrected by
the next true event: a merge moves any unfinished, failed or canceled card to `done`, and a session on the wrong
card moves at its next event (CW-4). No row is deleted, and nothing is written to the user's repository.

### 1.7 Terms

| Term | Meaning |
|---|---|
| finished | The stored stage is `done`, `failed` or `canceled`. |
| pair | A canonical worktree path together with the branch checked out there, or with no branch. |
| listed | The last complete and successful worktree list of the repository holds the pair. |
| stored stage | What the reducer wrote. The wire shows `needs_you` in its place while an escalation is open. |
| live session | `Session.endedAt` is null. |
| hook session, runner session | `Session.source` is `hook` or `api`. A session with source `simulator` follows the rules of the kind it stands for (`spec.md` section 13.2). |
| overlap | Two cards changed the same path (section 10). It warns and blocks nothing. |
| lock | Not a thing in V1. "Lock conflict" in the product spec (L350) means overlap; `lock_conflict` is only the name of the timeline event. |
| claim | A path an agent reserves explicitly. Not in V1: `TaskCard.claimedPaths` is always empty until M3-02. |

## 2. Repository identity

| Rule | Statement |
|---|---|
| RI-1 | The key of a repository is its git common directory as an absolute path with symlinks resolved. A second registration of the same directory adds no row and returns the existing repository (M1-17). |
| RI-2 | `Repo.id` is opaque and made at registration. It is never derived from a path, a name or a remote. |
| RI-3 | Two clones of one origin are two repositories: they have two common directories. |
| RI-4 | `Repo.github` is parsed from the URL of the remote `origin`. It is null when there is no such remote or its host does not count as GitHub (M0-15). Only the poller uses it; it never identifies a repository. |
| RI-5 | `Repo.displayName` is the name in the request, else the directory name of the main worktree. It need not be unique. |
| RI-6 | Refused: a path in no repository, a bare repository (also when reached through a linked worktree), and a repository with SHA-256 object names (`spec.md` section 3.10). |
| RI-7 | A repository whose directory moved is a new repository. It is registered again; the old entry stays, with its health reason. |

**Default.** The remote name is fixed to `origin` in V1. The plan calls it configurable, but no request has a
member for it.

**Default.** RI-7. V1 has no route that removes or moves a repository (M1-17).

Worktree paths are absolute and canonical; file paths are relative to the repository with forward slashes
(`spec.md` section 3.9).

## 3. Task identity

### 3.1 Which card belongs to a worktree

| Rule | Statement |
|---|---|
| TI-1 | One card per repository and pair. The branch in the key is the exact ref name, never a redacted text. The server makes `TaskCard.id`. The same key always gives the same card, also after the card is finished. |
| TI-2 | The collector creates a card for each pair of a complete list, except: a bare or prunable entry, a branch name that fails validation, and TI-3. The new card has stage `working`, turn `none`, source `git`, harness `unmanaged`, a null agent and mode `advisory_only`. It is read-only. |
| TI-3 | A worktree on `Repo.defaultBranch` gets a card only when a session attaches to it. |
| TI-4 | A detached worktree is keyed by its path alone, unless TI-5 applies. `TaskCard.branch` is null. |
| TI-5 | A worktree that leaves its branch for a detached HEAD keeps the card of that branch, and `TaskCard.branch` keeps the name. If it leaves the default branch and has no card, it still gets none without a session. |
| TI-6 | A worktree that changes from one branch to another changes its card. The live hook sessions of the old card move to the card of the new pair, which is found or created. Then the old card gets `worktree_removed`. A renamed branch counts as such a change. A runner session stays with the card of its client key. A moved worktree is a removed and a new one. |
| TI-7 | A detached worktree of TI-4 that gets a branch keeps its card, and the card takes the branch into its key. TI-6 applies instead when the new pair already has a card or the branch is the default branch. |
| TI-8 | When a pair is listed again after it was gone, its old card gets `worktree_returned`. No second card is made. |
| TI-9 | Only a complete, successful list changes a card. After a failed, timed-out or cut list nothing is created or canceled. A locked worktree whose directory is gone is still listed. |
| TI-10 | A runner's upsert finds its card by the table of section 3.2. |

**Default.** TI-5. git reports a worktree as `detached` while a rebase is stopped (checked with git 2.56.1), and a
rebase must not cancel a card. Without TI-5 it would, and a second card would appear for its duration.

**Default.** TI-7. An agent that starts detached and creates its branch later is one piece of work.

A card is created without a `stage_changed` event; the first event reports the first change after that. An
unmanaged card reaches `in_review` as every card does, through `pull_request_opened`.

### 3.2 Which key an upsert uses

The first row that applies decides. `clientKey` wins over `taskId`, and `taskId` wins over `worktreePath`.

| Row | `clientKey` | `taskId` | `worktreePath` | Result |
|---|---|---|---|---|
| 1 | Known | Null, or the card of that key | Any | The card of the client key. |
| 2 | Known | Any other id | Any | Refused with the validation error that names `taskId`. Nothing is stored. |
| 3 | New | An existing card | Any | That card. The client key now belongs to it. |
| 4 | New | Unknown id | Any | Refused with the not-found code. Nothing is stored. |
| 5 | New | Null | In a registered repository (section 4.2) | The card of the pair, created if there is none (source `api`). |
| 6 | New | Null | In no registered repository | Refused with the code that names `signalbox repo add`. Nothing is stored. |

**Default.** In rows 1 and 3 a `worktreePath` that points elsewhere changes no card; it is stored as
`Session.cwd`. A runner that starts work in another worktree or on another branch sends a new client key.

This is the match key of M2-01 (repository with worktree or branch, else the client key) with its order written
out. Whether a caller may attach to a card at all (rows 3 and 5) is decided by M2-01.

## 4. Sessions and the resolver

### 4.1 Sessions

| Rule | Statement |
|---|---|
| SE-1 | A hook session is known by its harness and its harness session id, a subagent session also by its `agent_id`, a runner session by client key and `harnessSessionId`. The daemon creates it at the first event it sees, whatever that event is. |
| SE-2 | A new session id in the same worktree, after `/clear`, a fork or in a second terminal, is a new session on the same card. The same id again, for example after a resume, is the same session. A session that has ended is live again as soon as an event gives it a turn (section 7.2). |
| SE-3 | One card can have several live sessions. `TaskCard.turnState` combines them as `spec.md` section 7.3 says. |
| SE-4 | A session ends at the events of the table below, and at nothing else. |
| SE-5 | `TaskCard.agent` and `TaskCard.harness` come from the latest session. In this order: a top-level session before a subagent, a live one before an ended one, the newest `Session.startedAt`, the greater id. |
| SE-6 | A subagent session is created only by a tool event with an `agent_id`, or by a SubagentStop whose agent type is set and is not the session's own. |
| SE-7 | An upsert creates a runner session with turn `idle`. A heartbeat that names a session no upsert of its client key named is refused with the validation error that names `harnessSessionId`. Nothing is stored; the runner sends an upsert first. |

| Session | Ends at |
|---|---|
| Hook session | SessionEnd, or `worktree_removed` of its card |
| Subagent session | Its SubagentStop, a `turn_stopped` of its parent without background work, or the end of its parent |
| Runner session | An upsert of the same client key that names another `harnessSessionId`, `runner_failed`, its card becoming finished, or `worktree_removed` |

SE-7 protects the cost: counters are cumulative per session, and a session made from a mistyped id would count the
same spend twice.

**Default.** No session ends by time in V1. A Claude Code process that was killed sends no SessionEnd: in a running
turn its card becomes stale and then offline (M2-18), after a finished turn it stays idle.

### 4.2 From a working directory to a card

The resolver runs on every hook event and for rows 5 and 6 of section 3.2. It compares paths and may look for a
`.git` entry. It never runs git in the reported directory.

| Rule | Statement |
|---|---|
| CW-1 | Resolve symlinks in the directory, then take the enumerated worktree with the longest path that is the directory or a parent of it. Compare whole path segments: `/src/shop-2` is not inside `/src/shop`. |
| CW-2 | Enumerate the registered repositories once and match again when nothing matched, or when a directory below the matched root, down to the reported one, holds a `.git` entry. If that inner directory is still no enumerated worktree, the answer is "not registered". It is remembered for that path until the next pass of the collector, so repeated events do not enumerate again. |
| CW-3 | "Not registered" for a session without a card: the event is ignored. The answer is empty, nothing is stored or gated. One log warning per path names `signalbox repo add <path>`, and `signalbox doctor` repeats it. V1 has no UI for it. |
| CW-4 | A session whose directory resolves to another card moves to it. Its turn state and its cost go with it; its open escalations stay with the card they were opened on. |
| CW-5 | "Not registered" for a session that has a card: it keeps the card. |
| CW-6 | An event with an `agent_id` resolves for the subagent session only. A subagent in another worktree attaches there; the parent does not move. |

CW-2 matters for a worktree that was just created inside another one, such as `.claude/worktrees/x`: without it
the session would attach to the outer worktree. It also keeps a submodule and a nested clone apart: each has its
own common directory (checked with git 2.56.1 for a submodule) and needs its own registration.

**Default.** CW-5. A session that enters a directory outside every registered repository stays gated.

The branch comes from the last list, so after a branch switch an event can reach the old card until the next pass
of the collector. The session then moves with TI-6.

## 5. Worked examples

`/src/shop` is the main worktree of a registered repository with the default branch `main`. `/src/shop-login` is a
linked worktree on `feat/login`.

| Example | Situation | Result | Rules |
|---|---|---|---|
| E-1 | `signalbox repo add /src/shop`, then the same command with the linked worktree `/src/shop-login` | One repository. The second call returns the first one. | RI-1, RI-2 |
| E-2 | The repository is added through a symlink `/work/shop` that points to `/src/shop` | The same repository; `Repo.localPath` is `/src/shop`. | RI-1 |
| E-3 | Two clones of one origin, `/src/shop` and `/src/shop-copy`, are added | Two repositories with two ids and equal `Repo.github`. | RI-2, RI-3, RI-4 |
| E-4 | A repo with no remote, `/src/notes`, is added without a name | `Repo.github` is null, the display name is "notes". The poller skips it. | RI-4, RI-5 |
| E-5 | A linked worktree of a bare repository is added | Refused. | RI-6 |
| E-6 | `/src/shop` is moved to `/code/shop` | The old entry stays and reports a git failure. After `repo add /code/shop` there is a second repository with new cards. | RI-7 |
| E-7 | The first pass after registration | One card: `/src/shop-login` on `feat/login`, stage `working`, "No agent attached". The default-branch worktree `/src/shop` has none. | TI-1, TI-2, TI-3 |
| E-8 | A Claude session starts in the default-branch worktree `/src/shop` | A card for `/src/shop` on `main` appears. | TI-3, SE-1 |
| E-9 | A detached worktree: `git worktree add --detach /src/shop-try` | A card with a null branch and the title "shop-try". | TI-4 |
| E-10 | In E-9, `git switch -c feat/try` | The same card, now with the branch `feat/try`. | TI-7 |
| E-11 | A rebase stops on a conflict in `/src/shop-login` for three passes | The card of `feat/login` stays, in its stage. | TI-5 |
| E-12 | In `/src/shop-login`, `git switch -c feat/cart` while a session runs | A new card for `feat/cart` with the session. The card of `feat/login` is `canceled`, or stays `in_review` if its pull request is open. | TI-6 |
| E-13 | In E-12, `git switch feat/login` | The old card is `working` again, with its old id. | TI-1, TI-8 |
| E-14 | `git worktree list` times out | No card changes. | TI-9 |
| E-15 | A runner sends its first upsert with `/src/shop-login/web` and a new client key, then a retry of it | It attaches to the card of `feat/login`. The retry returns the same card. | TI-10, CW-1 |
| E-16 | The runner's heartbeat names `run-2`, but its upsert named `run-1` | Refused. After an upsert that names `run-2`, `run-1` has ended and the heartbeat is accepted. | SE-4, SE-7 |
| E-17 | A session reports the subdirectory `/src/shop-login/web/src` | The card of `feat/login`. | CW-1 |
| E-18 | A session reports `/work/shop/web`, a path through the symlink of E-2 | The card of `/src/shop`. | CW-1 |
| E-19 | Two sessions run in `/src/shop-login`, one idle and one in a turn | One card with two sessions, turn state `running`. | SE-3 |
| E-20 | The person types `/clear` | SessionEnd for the old id, SessionStart with a new id. One card; `TaskCard.agent` comes from the new session. | SE-2, SE-4, SE-5 |
| E-21 | A session that ended is resumed the next day | The same session on the same card, live again. | SE-2 |
| E-22 | Claude creates `.claude/worktrees/x` in `/src/shop` and a session starts there before the next pass | The daemon enumerates once, finds the worktree and creates its card. | CW-2, TI-2 |
| E-23 | A session starts in `/src/other`, which nobody registered | No session, no card, one log line. | CW-3 |
| E-24 | The session of E-17 changes into a worktree of another registered repository, then into a directory outside every repository | It moves to the other card, and stays there. | CW-4, CW-5 |
| E-25 | A subagent works in `/src/shop-try`, its parent in `/src/shop-login` | Two cards, one session on each. | CW-6, SE-6 |

## 6. Lifecycle events and stages

Hooks, collectors, runners and the operator route send events. Only the reducer (M1-12) decides a stage, and only
`ApplyLifecycle` (M1-48) writes it. Each event carries the server time at which the daemon accepted it.

### 6.1 Events

| Event | Sent when | Sent by | Carries |
|---|---|---|---|
| `session_start` | SessionStart with source startup, resume, clear or fork. Also before the first event of a session that the card does not have, and when a session moves to the card. | Hook endpoint (M2-45, M2-46) | Session, whether it moved here |
| `session_compacted` | SessionStart with source compact | M2-46 | Session |
| `prompt_submitted` | UserPromptSubmit | M2-46 | Session, prompt id |
| `tool_activity` | PreToolUse, PostToolUse, PostToolUseFailure or PostToolBatch | M2-46, M2-48 | Session, prompt id, hook event |
| `turn_stopped` | Stop | M2-46 | Session, prompt id, whether background work is listed |
| `stop_failure` | StopFailure | M2-46 | Session, prompt id |
| `interrupt` | Interrupt | M2-46 | Session, prompt id |
| `session_end` | SessionEnd; for a subagent session, any end of section 4.1 | M2-46 | Session |
| `heartbeat` | A runner's heartbeat was accepted | M2-06 | Session |
| `runner_queued` | An upsert with `ReportedStage` `queued` | M2-06 | Session |
| `runner_working` | An upsert with `ReportedStage` `working` | M2-06 | Session |
| `runner_failed` | An upsert with `ReportedStage` `failed` | M2-06 | Session |
| `pull_request_opened` | The poll finds an open pull request of the card, a draft included, and the stored stage is `queued` or `working`. On a finished card only when the pull request is new to the card or was reopened. | M1-23 | Number |
| `pull_request_merged` | The pull request of the card is merged and was not at the last poll | M1-23 | Number |
| `pull_request_closed` | It is closed without a merge and was not at the last poll | M1-23 | Number |
| `worktree_removed` | The pair of the card was listed and is not any more (TI-6, TI-9). Sent once. | M1-18 | Nothing more |
| `worktree_returned` | The pair of the card was not listed and is again (TI-8). Sent once. | M1-18 | Nothing more |
| `operator_marks_done` | The operator marks the card done | M2-71 | Actor |

### 6.2 The stage grid

A cell is the next stage, or `ignored`: the event does not change the stage. Read the column of the **stored**
stage. `needs_you` is never stored, so its column is `ignored` throughout; a card that shows `needs_you` follows
the column of its stored stage and returns to that stage when its last escalation closes.

| Event | queued | working | needs_you | in_review | done | failed | canceled |
|---|---|---|---|---|---|---|---|
| `session_start` | `working` | ignored | ignored | ignored | ignored | ignored | ignored |
| `session_compacted` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `prompt_submitted` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `tool_activity` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `turn_stopped` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `stop_failure` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `interrupt` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `session_end` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `heartbeat` | ignored | ignored | ignored | ignored | ignored | ignored | ignored |
| `runner_queued` | ignored | `queued` | ignored | ignored | ignored | `queued` | ignored |
| `runner_working` | `working` | ignored | ignored | ignored | ignored | ignored | ignored |
| `runner_failed` | `failed` | `failed` | ignored | `failed` | ignored | ignored | ignored |
| `pull_request_opened` | `in_review` | `in_review` | ignored | ignored | `in_review` | `in_review` | `in_review` |
| `pull_request_merged` | `done` | `done` | ignored | `done` | ignored | `done` | `done` |
| `pull_request_closed` | `canceled` | `canceled` | ignored | `canceled` | ignored | ignored | ignored |
| `worktree_removed` | `canceled` | `canceled` | ignored | ignored | ignored | ignored | ignored |
| `worktree_returned` | ignored | ignored | ignored | ignored | ignored | ignored | `working` |
| `operator_marks_done` | `done` | `done` | ignored | `done` | ignored | ignored | ignored |

### 6.3 Why some cells are as they are

**Default.** The plan leaves these results open. Another answer changes the cell and one row of M1-12's table.

| Cell | Reason | What changes otherwise |
|---|---|---|
| `session_start` on `queued` gives `working` | An agent now works in the worktree. A runner that is still waiting reports `queued` again. | `ignored`: a queued card with a running Claude session stays in Queued. |
| `runner_working` on `in_review` is ignored | The open pull request decides. The turn state shows that the agent works on it. | `working`: the next poll moves the card back, so it flips once a minute. |
| `runner_queued` on `failed` gives `queued` | It is the one way a runner can retry: `queued`, then `working`. A late `working` cannot revive a failed card. | `ignored`: a failed card comes back only through a new pull request. |
| `worktree_removed` on `in_review` is ignored | The work is not over: the pull request is open. A person, or Claude Code when it cleans up worktrees it made, can remove the worktree during the review, and a branch switch sends this event too. The card ends when the pull request does. | `canceled`: a card with an open pull request sits in Done until the merge moves it to `done`. |
| `pull_request_merged` on `canceled` and `failed` gives `done` | The merge is the stronger fact. The result does not depend on whether the poll or the worktree pass came first. | `ignored`: a merged card can stay "Canceled". |
| `session_start` on a finished card is ignored | `/clear` or a new session after the merge must not reopen the card. New work there shows its turn state and returns to the board's open columns with a new pull request. | A stage change: each `/clear` after a merge reopens the card. |
| `operator_marks_done` on `failed` or `canceled` is ignored | M2-71 refuses to mark a finished card. V1 has no action that reopens a card marked by mistake. | A reopen action is a new operator action and a new row. |

### 6.4 What one event writes

`ApplyLifecycle` reads the stored stage and the turn state, reduces, and writes everything below in one
transaction. It publishes after the commit.

| Result | Stage | `TaskCard.completedAt` | Timeline | Sessions |
|---|---|---|---|---|
| A cell with a stage that is finished | Written | The time of the event, also from one finished stage to another | One `stage_changed` | The turn table; every live runner session ends |
| A cell with a stage that is not finished | Written | Null | One `stage_changed` | The turn table |
| `ignored`, and the turn table changes a turn | Unchanged | Unchanged | Nothing | The turn table |
| `ignored`, and no turn changes | Nothing is written and nothing is published | Unchanged | Nothing | Unchanged |

An unknown stage or event is an error and changes nothing. An open awaiting-input item ends as section 9.4 says;
other open escalations keep their own end rules (M2-01). Enforcement is no lifecycle result: M2-17 derives it.

### 6.5 Sequences

| Sequence | Stored stage before | Events in order | Stored stage after |
|---|---|---|---|
| Two plain turns and a normal exit | `working` | `session_start` `prompt_submitted` `tool_activity` `turn_stopped` `prompt_submitted` `turn_stopped` `session_end` | `working` |
| Interrupt, then an API error | `working` | `prompt_submitted` `interrupt` `prompt_submitted` `stop_failure` | `working` |
| Review with one more turn, then the merge | `working` | `pull_request_opened` `prompt_submitted` `turn_stopped` `pull_request_merged` `worktree_removed` | `done` |
| The worktree goes before the merge | `working` | `pull_request_opened` `worktree_removed` `pull_request_merged` | `done` |
| The worktree goes, and the merge is seen later | `working` | `worktree_removed` `pull_request_merged` | `done` |
| A branch switch and back | `working` | `worktree_removed` `worktree_returned` | `working` |
| Closed, then reopened | `working` | `pull_request_opened` `pull_request_closed` `pull_request_opened` | `in_review` |
| A runner from the queue to review, which then finishes quietly | `queued` | `runner_working` `heartbeat` `pull_request_opened` `runner_queued` | `in_review` |
| A failed runner that retries | `working` | `runner_failed` `runner_working` `runner_queued` `runner_working` | `working` |
| A session on a queued card, compacted in mid-turn | `queued` | `session_start` `prompt_submitted` `session_compacted` | `working` |
| Marked done, then used again | `working` | `operator_marks_done` `session_start` `prompt_submitted` | `done` |

## 7. Turn state

A turn belongs to one session. The session row keeps the prompt id of its current or last turn. Turn state never
decides a stage. An idle card is still `working` or `in_review`.

### 7.1 Late events

A late event marks liveness and leaves the turn as it is. The daemon checks this before it reads the turn table.
An event or a session without a prompt id is never late.

| Event | Late when |
|---|---|
| `turn_stopped`, `stop_failure`, `interrupt` | Its prompt id differs from the prompt id of the session: a newer prompt has started. |
| `tool_activity` from PostToolUse or PostToolUseFailure | The turn is not `running` and its prompt id is that of the turn that ended last. These two hooks may run asynchronously (M2-46). |

`tool_activity` from PreToolUse or PostToolBatch is never late. It restarts a turn that goes on after its end was
reported: after a usage limit, or when another Stop hook blocked the stop.

**Unverified.** That StopFailure and Interrupt carry `prompt_id`. The hooks reference lists it as a common field.

### 7.2 The turn table

The columns are the state before the event. `none` as a column means that the session has ended or is new. `none`
as a result means that the session ends: `Session.endedAt` is set, and its row keeps `idle`, because
`Session.turnState` is never `none`.

| Event | Condition | none | running | idle | waiting_background |
|---|---|---|---|---|---|
| `session_start` | The session starts, resumes or is new to the daemon | `idle` | `idle` | `idle` | `idle` |
| `session_start` | The session moved here from another card | unchanged | unchanged | unchanged | unchanged |
| `session_compacted` | Always | unchanged | unchanged | unchanged | unchanged |
| `prompt_submitted` | Always; it closes a turn whose end never came | `running` | `running` | `running` | `running` |
| `tool_activity` | Not late | `running` | `running` | `running` | `running` |
| `turn_stopped` | Background work is listed | `waiting_background` | `waiting_background` | `waiting_background` | `waiting_background` |
| `turn_stopped` | No background work is listed | `idle` | `idle` | `idle` | `idle` |
| `stop_failure` | Not late | `idle` | `idle` | `idle` | `idle` |
| `interrupt` | Not late | `idle` | `idle` | `idle` | `idle` |
| `session_end` | Always; it closes a turn whose end never came | `none` | `none` | `none` | `none` |
| `heartbeat` | The card is not finished, and the session is the latest its client key named | `running` | `running` | `running` | `running` |
| `heartbeat` | Otherwise | unchanged | unchanged | unchanged | unchanged |
| `runner_queued` | The card is not finished after the event | `idle` | `idle` | `idle` | `idle` |
| `runner_queued` | The card is finished after the event | unchanged | unchanged | unchanged | unchanged |
| `runner_working` | The card is not finished after the event | `running` | `running` | `running` | `running` |
| `runner_working` | The card is finished after the event | unchanged | unchanged | unchanged | unchanged |
| `runner_failed` | Always | `none` | `none` | `none` | `none` |
| `pull_request_opened` | Every live session of the card | unchanged | unchanged | unchanged | unchanged |
| `pull_request_merged`, `pull_request_closed`, `operator_marks_done` | A runner session, and the card becomes finished | `none` | `none` | `none` | `none` |
| `pull_request_merged`, `pull_request_closed`, `operator_marks_done` | Any other session | unchanged | unchanged | unchanged | unchanged |
| `worktree_removed` | Every session still on the card after TI-6 | `none` | `none` | `none` | `none` |
| `worktree_returned` | Always | unchanged | unchanged | unchanged | unchanged |

**Background work** is listed when `background_tasks` or `session_crons` of the Stop payload is not empty. The
hooks reference says that the two arrays let a hook tell a finished session from one that waits to be woken. When
both are absent, the turn becomes `idle`. **Unverified** until spike S1 records them.

`waiting_background` ends with the next prompt, tool activity or the session end. A development server or a repeating
schedule therefore keeps a session in this state, and it gets no awaiting-input item.

`stop_failure` and `interrupt` also write their reason to `TaskCard.lastAction`, for example "Interrupted" (M2-46).

### 7.3 What ends a runner's turn

`ReportedStage` has no idle value. A runner's turn ends when it reports `queued` or `failed`, when an upsert of the
same client key names another session, or when the card becomes finished. Silence does not end it: a runner that stops
sending heartbeats is flagged stale and then offline (M2-18).

**Default.** A runner with nothing left to do reports `queued`. On a card in review that ends its turn and changes no
stage, so a runner that opened its pull request and exited is not flagged. On a card without a pull request it moves
the card back to Queued, which reads as "waiting for a runner". An `idle` member of `ReportedStage` would
say this more clearly; adding it changes `spec.md` section 6 and is possible without a break until M1-05.

## 8. Hook events

The thirteen events of finding V1-13 and the product spec's Notification. A hook reports an event and never a stage.

| Hook event | Lifecycle event | Applies to | Notes |
|---|---|---|---|
| `SessionStart` | `session_start`; with source `compact`: `session_compacted` | The session | `/clear` sends SessionEnd for the old id and SessionStart for a new one. |
| `SessionEnd` | `session_end` | The session and its subagents | Its open gates expire with `session_ended` (M2-46). |
| `UserPromptSubmit` | `prompt_submitted` | The session | It starts a turn. It does not prove that a person typed: scheduled tasks, `/loop`, a background subagent that reports back and a message from another session send it too. |
| `PreToolUse` | `tool_activity` | The session, or the subagent session of its `agent_id` | Sent whatever the gate decides. |
| `PermissionRequest` | None | None | It may open an escalation (M2-59). |
| `PostToolUse` | `tool_activity` | As PreToolUse | Can be late (section 7.1). |
| `PostToolUseFailure` | `tool_activity` | As PreToolUse | Can be late. Not sent when a running tool is cancelled. |
| `PostToolBatch` | `tool_activity` | As PreToolUse | Sent after a batch of parallel calls. |
| `Stop` | `turn_stopped` | The session | It ends a turn, not a task. Not sent after an interrupt or an API error. |
| `StopFailure` | `stop_failure` | The session | Sent in place of Stop after an API error. |
| `Interrupt` | `interrupt` | The session | Needs Claude Code 2.1.335 or later (review V1-13). On older versions the next prompt or the session end closes the turn. |
| `SubagentStop` | `session_end` | The subagent session only | With an empty agent type, or the session's own agent, it comes from an internal agent of Claude Code: None, and no session is created. |
| `PreSkillShellCommand` | None | None | The prompt that started the skill has already set the turn. |
| `Notification` | None | None | An attention signal. It opens nothing; the item of section 9.4 comes from the scheduler. |

Every event, those with "None" included, marks the session as live for the stale and offline rules (M2-18).

The environment variables page documents that `/clear` gives the session a new id (`CLAUDE_CODE_SESSION_ID`); spike S1
confirms it. **Unverified**: whether the PreToolUse hooks of a parallel batch run at the same time. The spike
checklist (M0-07) asks, and gate M0-42 answers. The tables give the same result in either case.

## 9. Board and attention

### 9.1 Columns

| Stage | Board column | Badge |
|---|---|---|
| `queued` | Queued | None |
| `working` | Working | None |
| `needs_you` | Needs You | None |
| `in_review` | In Review | None |
| `done` | Done | None |
| `failed` | Done | Failed |
| `canceled` | Done | Canceled |

`paused` and `stopped` are control states (`spec.md` section 7.4), not stages: such a card keeps its column. A
stage a client does not know goes to Working (M1-34).

### 9.2 How long a card is listed

**Default.** No card row is ever deleted in V1 except by `purge`; this table says when the snapshot and the task list
leave a card out. The review asks for a period and names none.

| Card | Listed |
|---|---|
| Not finished, `stopped` included | Always. A stopped card is still locked out; hiding it would hide that. |
| Finished | Until 7 days after the later of `completedAt` and the newest `Session.lastEventAt` of the card, and as long as it has an open escalation |
| On the default branch (TI-3) | While a session is live or an escalation is open |

The reason for 7 days: a Monday review still shows last week's results, and the snapshot, which is sent on every
connect, stays bounded. Metrics do not depend on it; they count merges and spend, not listed cards. The period is a
constant in V1. The Done column shows the 20 newest cards at first (M1-34). A client that is connected keeps a
card until its next snapshot, so no removal event is needed.

### 9.3 Attention rules

| Rule | Statement |
|---|---|
| Needs You | The wire stage is `needs_you` exactly while the card has at least one open escalation, else the stored stage. |
| Idle | The card shows "idle" as soon as its turn state is `idle`. That alone is no request for attention. |
| Awaiting input | After about 60 s idle, one item opens (section 9.4). |
| Blocking impact | The number of cards in conflict with the card: the length of `TaskCard.conflictingTaskIds`. The Inbox order uses it after urgency and before the longest wait (D-07). |

### 9.4 The awaiting-input item

The scheduler (M2-18) opens it when all of these hold. The card has a hook session, or a simulated one in its
place; its turn state has been `idle` for 60 s since a turn ended; it is not finished; the item was not opened
before in this idle period. A session that has started and has had no turn does not count. A runner that needs an
answer sends a `question`.

| Member | Value | Why |
|---|---|---|
| `Escalation.origin` | `policy` | `spec.md` section 9.2 |
| `Escalation.kind` | `decision` | `spec.md` section 9.2 |
| `Escalation.reason` | `awaiting_input` | `spec.md` section 9.2 |
| `Escalation.urgency` | `normal` | `spec.md` section 9.2 |
| `BlastRadius.riskLevel` | `low` | `spec.md` section 9.2 |
| `BlastRadius.basis` | `reason` | `spec.md` section 9.2 |
| `Escalation.gateDeadlineAt` | null | Nothing waits, so nothing can time out. |
| `Escalation.waiterAttached` | null | The origin has no waiter. |
| `Escalation.resolutionChannel` | `none` | An idle Claude session cannot be reached from outside (D-12). |
| `Escalation.resolvable` | false | There is no channel. |
| `Escalation.allowedActions` | Empty | There is no channel. |
| `Escalation.unresolvableReason` | "Answer in the terminal" | What the operator can do. |

| What ends it | Status and outcome |
|---|---|
| The turn state of the card leaves `idle`: the next prompt or tool activity | `expired`, `superseded` |
| The last live session of the card ends | `expired`, `session_ended` |
| The card becomes finished, or the session moves to another card | `expired`, `superseded` |

**Default.** The item does not stop the operator from marking the card done. M2-71 refuses that while an
escalation is open, and this item offers no action, so a card whose session was killed while idle could never be
closed. Marking it done ends the item as `superseded`.

## 10. Overlap

Two cards overlap when all of these hold:

1. They belong to one repository.
2. Neither is finished. The stored stage counts, so a card that shows `needs_you` takes part.
3. Neither is in a worktree on the default branch.
4. Their sets of changed paths share a path, after the paths on `RepoPolicy.overlapIgnoreGlobs` are removed.

| Point | Rule |
|---|---|
| Changed path | It differs from the merge base in a commit, in the index or in the working tree, or it is untracked. |
| Comparison | Exact, on the repository-relative path. Letter case counts. |
| Rename | It counts under the old and the new name. |
| Cut set | A set cut at its cap is compared as it stands, so the result is a lower bound (M1-21). |
| Card without a worktree | A card in review whose worktree is gone keeps its last set. |
| Ignore list | The default is the common lockfiles, matched by file name at any depth. The list is in `tasks/collectors/spec.md` (M0-15). |
| Effect | A warning only: `TaskCard.conflictingTaskIds`, a badge and the timeline event `lock_conflict`. No escalation, no hold, no blocked call. |
| How often | One `lock_conflict` per card each time its intersecting set changes: the shared paths, or the cards it shares them with. An unchanged pass or a restart records none (M1-21). |

## 11. Identity policy

| Value | Source | Unknown |
|---|---|---|
| Operator logins | One global setting with GitHub logins, seeded once from the active `gh` account (M1-26) | Empty |
| `AgentIdentity.githubActor` | The login of the pull request author, read through `gh` | Null without `gh` or without a pull request |
| `AgentIdentity.isPersonalAccount` | True when the author or the merging login is an operator login, false when it is another login | Null, never false |
| `RepoPolicy.identityPolicy` | `warn`, the only value in V1 | Never unknown |

The warning is shown once per repository, in Guardrails, and not on every card: a solo operator's agents all run
under the operator's own login (V3-20).

## 12. Defaults for the owner

This document assumes the defaults of two owner decisions, D-06 (a) and D-07 (a), answered at gate M0-18. ADR-0006
and ADR-0007 name their alternatives; another answer rewrites sections 3 to 9. The table lists what this document
adds. Each default stands unless the owner changes it at M0-18. "This document" marks a value that neither the
product spec, the review nor the plan gives.

| Default | Where | Source | What changes otherwise |
|---|---|---|---|
| The GitHub remote is `origin`; a moved repository is a new one | 2 | This document | A remote name is a new nullable member of `RepoRegisterRequest`. A move needs a new route. |
| A detached HEAD does not end a card; a detached card takes its first branch | 3.1 | This document | The collector has to read git's rebase state, or a rebase cancels cards. |
| `worktreePath` is not compared when a client key or a task id matched | 3.2 | This document | A refusal for a runner that changed directory. |
| No session ends by time | 4.1 | This document | A limit such as 24 h would end killed sessions, and also a long background wait. |
| A session outside every registered repository keeps its card | 4.2 | This document | The session leaves the card, and its tool calls are no longer gated. |
| The seven results of section 6.3, above all: a removed worktree does not cancel a card in review | 6.3 | This document. D-07 names a removed worktree as a cause of `canceled` and does not mention an open pull request. | One cell each. |
| A runner that is finished reports `queued` | 7.3 | This document | An `idle` member in `ReportedStage`, before M1-05. |
| Finished cards are listed for 7 days | 9.2 | This document; the review asks for a period | A number. |
| The awaiting-input item does not block "mark done" | 9.4 | This document | A card with a killed idle session cannot be closed by the operator. |

## 13. Unverified statements

| Unverified statement | Where | Settled by |
|---|---|---|
| StopFailure and Interrupt carry `prompt_id` | 7.1 | Spike S1 (M0-42). Without it those two events are never late, and a delayed one could end a newer turn until its next tool call. |
| The Stop payload lists background work in `background_tasks` and `session_crons` | 7.2 | Spike S1 (M0-42). Without it `waiting_background` is never set and such a session gets an awaiting-input item. |
| The PreToolUse hooks of a parallel batch run at the same time | 8 | Spike checklist M0-07, gate M0-42. No table changes. |

Checked on this machine with git 2.56.1 and SQLite 3.54.1, in temporary repositories: the common directory from a
linked worktree, a subdirectory and a symlink (RI-1); two clones (RI-3); `git remote get-url origin` without a remote
exits 2 (RI-4); a bare repository with a linked worktree (RI-6); the list during a stopped rebase, after a switch, a
rename, a move, a removal and a new `worktree add` (TI-5 to TI-8); a submodule's own common directory (CW-2).

## 14. Hand-over

Values that the rules need and the wire does not carry. M0-13 chooses the final names.

| Value | Row | Needed for |
|---|---|---|
| `pair_listed` | `tasks` | `worktree_removed` and `worktree_returned` are sent once, also after a restart. |
| `pull_request_state` | `tasks` | open, merged or closed at the last poll, so that the poller sends a change once. |
| `turn_prompt_id` | `sessions` | Late events (section 7.1). |
| `turn_changed_at` | `sessions` | The 60 s of section 9.4. `Session.lastEventAt` does not serve: a Notification updates it. |

| To | What it takes from here |
|---|---|
| M0-11 | The snapshot and the task list leave cards out as section 9.2 says. |
| M0-13 | The four values above. The unique key over repository, path and branch must treat a null branch as a value: a plain SQLite unique index accepted two rows with a null branch. |
| M0-15 | The default lockfile list. A list result that says whether it is complete. |
| M1-12 | The event names and both tables. Its state needs the prompt ids, the session's source and "moved here". Ending runner sessions on a finished stage is one more effect. |
| M1-18 | TI-5 to TI-8 and the `.git` rule of CW-2, which its card does not list. TI-5 narrows "a detached worktree is keyed by its path". |
| M1-23 | A merged or closed pull request is found by number for a card in review whose worktree is gone. Which merged pull request that was never seen open belongs to a card is its own rule. |
| M2-01 | The order of section 3.2. The exception of section 9.4 for M2-71. |
| M2-06 | SE-7 and section 7.3, which belongs in the runner guide. |
| M2-46 | A subagent session also ends with its parent (section 4.1). |

## 15. Findings and decisions addressed

| Id | Addressed in |
|---|---|
| V2-10 | Section 3 (task identity) and section 4 (sessions and the resolver) |
| V2-13 | Section 2 (repository identity) and section 4.2, CW-3 (unregistered repositories) |
| V3-01 | Section 6 (events and stages), section 7 (turn state) and section 9 (columns, retention, attention) |
| V3-07 | Section 1.7 (terms) and section 10 (overlap) |
| V3-20 | Section 11 (identity policy) |
| D-06 | Sections 2, 3 and 4; ADR-0006 |
| D-07 | Sections 6, 7, 9, 10 and 11; ADR-0007 |
