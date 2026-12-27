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

M1-08 (read model), M1-12 (reducer), M1-17 (registration), M1-18 (worktrees and resolver), M1-21 (overlaps), M1-23
(pull requests), M1-26 (identity), M1-34 and M1-36 (columns and cards), M1-48 (`ApplyLifecycle`), M2-06 (runner upsert
and heartbeat), M2-18 (awaiting-input item), M2-20 and M2-54 (cost of a card), M2-45, M2-46 and M2-49 (hook events),
M2-71 (mark done).

### 1.4 Acceptance criteria

1. The grid of section 6.2 has a stage or `ignored` for every event and stage. The test of
   M1-12 `should_match_documented_table_when_go_table_is_rendered` compares it with the Go table cell by cell.
2. `done` is reached only by a merged pull request or by the operator, `canceled` only by a pull request closed
   unmerged or a removed worktree, `failed` only by a runner's report, and `needs_you` by no event.
3. Every event has a row in the turn table of section 7.2. No turn event changes a stage. The sequences of section 7.4
   end in the stated turn.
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
card moves at its next event (CW-4). What such a session spent meanwhile stays counted on the wrong card (SE-9). No
row is deleted, and nothing is written to the user's repository.

### 1.7 Terms

| Term | Meaning |
|---|---|
| finished | The stored stage is `done`, `failed` or `canceled`. |
| pair | A canonical worktree path together with the branch checked out there, or with no branch. |
| entry | One worktree in the output of `git worktree list`. The first entry is the main worktree. |
| listed | The last complete and successful worktree list of the repository holds the pair, in an entry that is neither bare nor prunable and whose branch name passes validation. A detached entry that keeps a card by TI-5 lists the pair of that card. |
| stored stage | What the reducer wrote. The wire shows `needs_you` in its place while an escalation is open. |
| live session | `Session.endedAt` is null. |
| hook session, runner session | `Session.source` is `hook` or `api`. A session with source `simulator` follows the rules of the kind it stands for (`spec.md` section 13.2). |
| overlap | Two cards changed the same path (section 10). It warns and blocks nothing. |
| lock | Not a thing in V1. "Lock conflict" in the product spec (L350) means overlap; `lock_conflict` is only the name of the timeline event. |
| claim | A path an agent reserves explicitly. Not in V1: `TaskCard.claimedPaths` is always empty until M3-02. |

## 2. Repository identity

| Rule | Statement |
|---|---|
| RI-1 | The key of a repository is its git common directory as an absolute path with symlinks resolved. A second registration of the same directory adds no row and returns the existing repository, after it has stored the path of the main worktree, the default branch and the GitHub identity as it reads them now (`tasks/store-schema-v1/spec.md` section 7.4, M1-17). |
| RI-2 | `Repo.id` is opaque and made at registration. It is never derived from a path, a name or a remote. |
| RI-3 | Two clones of one origin are two repositories: they have two common directories. |
| RI-4 | `Repo.github` is parsed from the URL of the remote `origin`. It is null when there is no such remote or its host does not count as GitHub (M0-15). Only the poller uses it; it never identifies a repository. |
| RI-5 | `Repo.displayName` is the name in the request, else the directory name of the main worktree. It need not be unique. |
| RI-6 | Refused: a path in no repository, a bare repository (also when reached through a linked worktree), a repository with SHA-256 object names (`spec.md` section 3.10), a repository whose path holds a newline, a path from which the main worktree cannot be found, and a repository in which no default branch with a valid name is found. The last three come from `tasks/collectors/spec.md` section 4.1 and from its section "Arguments and output". `routes.md` section 3.4 gives the code, and says what happens when git cannot be asked. |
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
| TI-1 | One card per repository and pair. The branch in the key is the exact short name, such as `feat/login`: the ref without `refs/heads/`, never a redacted text. A HEAD on a ref outside `refs/heads/` has no branch name and counts as one that fails validation. The server makes `TaskCard.id`. The same key always gives the same card, also after the card is finished. |
| TI-2 | The collector creates a card for each listed pair, except where TI-3 or TI-11 says otherwise. The new card has stage `working`, turn `none`, source `git`, harness `unmanaged`, a null agent and mode `advisory_only`. It is read-only. |
| TI-3 | A worktree on `Repo.defaultBranch`, and a detached main worktree without a card, get a card only when a session attaches. Like every new card, such a card starts at `working` (end of this section). |
| TI-4 | A detached worktree is keyed by its path alone, unless TI-5 applies. `TaskCard.branch` is null. |
| TI-5 | A worktree that leaves its branch for a detached HEAD keeps the card of that branch, and `TaskCard.branch` keeps the name. This ends when another worktree has the branch checked out; TI-11 then applies. |
| TI-6 | A worktree that changes from one branch to another changes its card. The live hook sessions of the old card move to the card of the new pair, which is found, or created if a session moves or TI-2 allows it. Then the old card gets `worktree_removed`, unless TI-11 applies. A renamed branch counts as such a change. A runner session stays with the card of its client key. |
| TI-7 | A detached worktree of TI-4 that gets a branch keeps its card, and the card takes the branch into its key, also when it is the default branch. TI-6 applies instead when the new pair already has a card. |
| TI-8 | When a pair is listed again after it was gone, its old card gets `worktree_returned`. No second card is made. |
| TI-9 | Only a complete, successful list changes a card. After a failed, timed-out or cut list nothing is created or canceled. A prunable entry counts as gone: somebody deleted its directory without git. A locked worktree whose directory is gone is not marked prunable and stays listed. |
| TI-10 | A runner's upsert finds its card by the table of section 3.2. |
| TI-11 | A card follows its branch to another worktree. When a listed pair has no card, and an unfinished card of the same branch is not listed any more, that card takes the new path into its key and no second card is made. It gets no event, or `worktree_returned` if it had got `worktree_removed`. A detached worktree that moves has no branch to follow: it is a removed and a new one. |
| TI-12 | The pull request of a card is the one attached to it, `TaskCard.pullRequest`. A pull request is attached to at most one card. The poll takes the first of these: the card that has it already, found by its number; the listed card on its head branch; a card on its head branch that is not listed any more, the newest `TaskCard.startedAt` first. |

**Default.** TI-3 for a detached main worktree. During a stopped rebase git reports `detached` and not the branch
(checked), and no card and no stored value says that it was `main`. With this rule the daemon needs neither, also
after a start in the middle. A card that a session causes there is keyed by the path (TI-4). It takes the branch when
the rebase ends (TI-7), so no canceled card is left behind.

**Default.** TI-5. git reports a worktree as `detached` while a rebase is stopped (checked with git 2.56.1), and a
rebase must not cancel a card. Without TI-5 it would, and a second card would appear for its duration. The stored card
that lists the path says which branch it was. git refuses to check out a branch that is being rebased elsewhere (exit
128), so a branch that another worktree has was really left. `spec.md` section 7.3 gives `TaskCard.branch` this meaning.

**Default.** TI-7. An agent that starts detached and creates its branch later is one piece of work. A card that takes
the default branch this way and has no live session is not listed (section 9.2).

**Default.** TI-11 and TI-12. A worktree that is moved, or made again elsewhere during the review, is the same piece of
work: it keeps its card, its cost and its pull request. D-06 puts the path into the key; the path changes and the card
does not. Of several pull requests of one branch a card shows an open one before an ended one, then the greatest
number. `merges` names the card that had the pull request attached (M1-23).

A card is created without a `stage_changed` event; the first event reports the first change after that. An
unmanaged card reaches `in_review` as every card does, through `pull_request_opened`.

**Default.** In V1 every new card starts at `working`, whoever creates it: the collector, a session or a runner's
upsert. A stage that the upsert names is applied after that, through the grid, as its event (SE-7). So `queued` and
`failed` write one `stage_changed`; `working` and a null stage write none.

### 3.2 Which key an upsert uses

The first row that applies decides. `clientKey` wins over `taskId`, and `taskId` wins over `worktreePath`.

| Row | `clientKey` | `taskId` | `worktreePath` | Result |
|---|---|---|---|---|
| 1 | Any | Null | Null | Refused with the validation error that names `worktreePath` (`spec.md` section 8.1). Nothing is stored. |
| 2 | Known | Null, or the card of that key | Any | The card of the client key. |
| 3 | Known | Any other id | Any | Refused. Nothing is stored. A caller that presents the credential of the client key gets `FORBIDDEN`: that credential belongs to the card of the key, and the task match comes before this table (`routes.md` sections 2.2 and 2.6). A request that passes the task match gets the validation error that names `taskId`. |
| 4 | New | An existing card | Any | That card. The client key now belongs to it. |
| 5 | New | Unknown id | Any | Refused with the not-found code. Nothing is stored. A caller that presents the credential of a task gets `FORBIDDEN` instead, as for every task id that is not its own (`routes.md` section 2.6). |
| 6 | New | Null | In a registered repository (section 4.2) | The card of the pair, created if there is none (source `api`). The end of section 3.1 gives its first stage. A caller that presents the credential of another card gets `FORBIDDEN` instead, also when the pair has no card yet (`routes.md` section 2.2). |
| 7 | New | Null | In no registered repository | Refused with the code that names `signalbox repo add`. Nothing is stored. |

**Default.** In rows 2 and 4 a `worktreePath` that points elsewhere changes no card; it is stored as
`Session.cwd`. A runner that starts work in another worktree or on another branch sends a new client key.

This is the match key of M2-01 (repository with worktree or branch, else the client key) with its order written
out. Whether a caller may attach to a card at all (rows 4 and 6) is decided by M2-01.

## 4. Sessions and the resolver

### 4.1 Sessions

| Rule | Statement |
|---|---|
| SE-1 | A hook session is known by its harness and its harness session id, a subagent session also by its `agent_id`, a runner session by client key and `harnessSessionId`. The daemon creates it at the first event it sees, whatever that event is. |
| SE-2 | A new session id in the same worktree, after `/clear`, a fork or in a second terminal, is a new session on the same card. The same id again, for example after a resume, is the same session. A session that has ended is live again as soon as an event gives it a turn (section 7.2). |
| SE-3 | One card can have several live sessions. `TaskCard.turnState` combines them as `spec.md` section 7.3 says. |
| SE-4 | A session ends at the events of the table below, and at nothing else. |
| SE-5 | `TaskCard.agent` and `TaskCard.harness` come from the latest session attached to the card. In this order: a top-level session before a subagent, a live one before an ended one, the newest `Session.startedAt`, the greater id. When every session has moved away, the card keeps the values of the last one. The agent is null and the harness `unmanaged` only when none ever attached. |
| SE-6 | A subagent session is created only by a tool event with an `agent_id`, or by a SubagentStop whose agent type is set and is not the session's own. |
| SE-7 | The first upsert that names a runner session stores it with turn `idle`; no `session_start` is sent, so a queued card stays queued. If the client key named another session before, M2-06 first sends `session_end` for that one. Then it sends the event of the reported stage. A null stage sends no event and changes nothing. |
| SE-8 | A heartbeat or an escalation open that names a session no upsert of its client key named is refused with the validation error that names `harnessSessionId`. Nothing is stored; the runner sends an upsert first. |
| SE-9 | A card counts what a session spent while it was attached to the card (section 4.3). That stays with the card when the session leaves or ends. |

| Session | Ends at |
|---|---|
| Hook session | SessionEnd, or `worktree_removed` of its card |
| Subagent session | Its SubagentStop, the end of its parent, or an event which shows that the turn of its parent is over: `turn_stopped` without background work, `interrupt`, `stop_failure`, `prompt_submitted` while that turn is still `running`, or `session_start` from a SessionStart |
| Runner session | An upsert of the same client key that names another `harnessSessionId`, `runner_failed`, its card becoming finished, or `worktree_removed` |

**Default.** SE-8. For a heartbeat it protects the cost: counters are cumulative per session, and a session made from
a mistyped id would count the same spend twice. For an escalation open it keeps one rule: only an upsert makes a
runner session, and the pair of session and tool call can be the key of an open only when the session exists.

**Default.** SE-5, the order that picks the latest session. `spec.md` section 16 leaves it to this document.

**Default.** A runner session ends when its card finishes: no later event would end it.

**Default.** A subagent session ends with the turn of its parent. Otherwise a subagent that was cut off keeps its card
`running` for ever. **Unverified**: whether SubagentStop fires when an interrupt or an API error cuts a subagent off; the
hooks reference says that it runs when a subagent has finished responding. A background subagent can outlive that
turn: its next PreToolUse or PostToolBatch makes the same session live again. A late event (section 7.1) ends no
subagent session, and an end that comes from the parent's turn leaves the subagent's open gates alone: their waiter
decides (M2-08).

**Default.** No session ends by time in V1. A Claude Code process that was killed sends no SessionEnd: in a running
turn its card becomes stale and then offline (M2-18), after a finished turn it stays idle.

### 4.2 From a working directory to a card

The resolver runs on every hook event and for rows 6 and 7 of section 3.2. It compares paths and may look for a
`.git` entry. It never runs git in the reported directory, and it starts no process (M1-18): it answers from the last
lists and says when CW-2 asks for an enumeration. The caller (M2-45, M2-06) then runs the worktree pass of M1-18 for each
registered repository, one pass at a time per repository, and asks again. The collectors spec (M0-15) gives the
deadline of a worktree list, and the hook spec (M2-39) how long the hook waits.

| Rule | Statement |
|---|---|
| CW-1 | Resolve symlinks in the directory, then take the enumerated worktree with the longest path that is the directory or a parent of it. Compare whole path segments: `/src/shop-2` is not inside `/src/shop`. |
| CW-2 | Enumerate the registered repositories once and match again when nothing matched, or when a directory below the matched root, down to the reported one, holds a `.git` entry. If that inner directory is still no enumerated worktree, the answer is "not registered". For 10 s the same path starts no further enumeration. A worktree that a pass lists in the meantime matches at once. |
| CW-3 | "Not registered" for a session without a card: the event is ignored. The answer is empty, nothing is stored or gated. One log warning per path names `signalbox repo add <path>`, and `signalbox doctor` repeats it. V1 has no UI for it. |
| CW-4 | A session whose directory resolves to another card moves to it with its turn state. What it spent before stays with the old card (SE-9), and so do its open escalations. |
| CW-5 | "Not registered" for a session that has a card: it keeps the card. |
| CW-6 | An event with an `agent_id` resolves for the subagent session only. A subagent in another worktree attaches there; the parent does not move. |
| CW-7 | The enumeration of CW-2 failed or timed out for a repository and gave no match. The answer is "unknown", not "not registered". A session that has a card keeps it. For any other session nothing is stored and no hint is logged; a gating event gets the answer of a daemon that cannot decide, by the fail mode of the hook (M2-39). An upsert is refused with a code that allows another try. A repository whose worktree list before this one was not complete either does not count here: its health entry shows the failure (M1-20). What counts is whether that list was complete (TI-9), not the state of the health entry, which is `failing` for other reasons too (`tasks/collectors/spec.md`, M0-15). |
| CW-8 | The reported directory is null or gone. A session that has a card keeps it. For any other session the answer is "unknown", as in CW-7. An upsert with a path that is gone falls under row 7 of section 3.2. |

CW-2 matters for a worktree that was just created inside another one, such as `.claude/worktrees/x`: without it
the session would attach to the outer worktree. It also keeps a submodule and a nested clone apart: each has its
own common directory (checked with git 2.56.1 for a submodule) and needs its own registration.

**Default.** CW-5. A session that enters a directory outside every registered repository stays gated.

**Default.** CW-7, CW-8 and the 10 s of CW-2. A failed list must not turn off the gate of a registered repository without
a sign, and one broken repository must not hold up every directory that nobody registered.

The branch comes from the last list, so after a branch switch an event can reach the old card until the next pass
of the collector. The session then moves with TI-6.

### 4.3 What a card costs

A sender reports counters that are cumulative per session, and a session can work on several cards. Each spend event
adds its increase over the previous one of the same session, or over 0, to the card the session is on when the
daemon records it. This holds for the cost and for each token class. The parts of a session add up to its newest
counters. One session in the main checkout, as an example:

| Report | The session is on | Total of the session | Added to that card |
|---|---|---|---|
| 1 | `main` | 1.00 USD | 1.00 USD |
| 2 | `feat/x`, a branch made in the same checkout | 4.00 USD | 3.00 USD |
| 3 | `main`, after the merge of `feat/x` | 4.50 USD | 0.50 USD |
| 4 | `feat/y` | 6.00 USD | 1.50 USD |

The merged card keeps 3.00 USD, so the cost per merged task (M2-54) counts that work and no other. The budget of
`feat/y` (M2-20) sees 1.50 USD.

**Default.** SE-9. `spec.md` section 7.3 states the same rule. The limit of it: a turn that changes the card in the
middle counts for the card it ends on, because a transcript is read after the turn (M2-53).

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
| E-12 | In `/src/shop-login`, `git switch -c feat/cart` while a session runs | A new card for `feat/cart` with the session. The card of `feat/login` keeps what the session spent there. It is `canceled`, or stays `in_review` if its pull request is open. | TI-6, CW-4, SE-9 |
| E-13 | In E-12, `git switch feat/login` | The old card keeps its id. If it was canceled it is `working` again; a card in review stays in review. | TI-1, TI-8 |
| E-14 | `git worktree list` times out | No card changes. | TI-9 |
| E-15 | A runner sends its first upsert with `/src/shop-login/web` and a new client key, then a retry of it | It attaches to the card of `feat/login`. The retry presents the credential that the first answer returned and gets the same card. | TI-10, CW-1 |
| E-16 | The runner's heartbeat names `run-2`, but its upsert named `run-1` | Refused. After an upsert that names `run-2`, `run-1` has ended and the heartbeat is accepted. | SE-4, SE-7, SE-8 |
| E-17 | A session reports the subdirectory `/src/shop-login/web/src` | The card of `feat/login`. | CW-1 |
| E-18 | A session reports `/work/shop/web`, a path through the symlink of E-2 | The card of `/src/shop`. | CW-1 |
| E-19 | Two sessions run in `/src/shop-login`, one idle and one in a turn | One card with two sessions, turn state `running`. | SE-3 |
| E-20 | The person types `/clear` | SessionEnd for the old id, SessionStart with a new id. One card; `TaskCard.agent` comes from the new session. | SE-2, SE-4, SE-5 |
| E-21 | A session that ended is resumed the next day | The same session on the same card, live again. | SE-2 |
| E-22 | Claude creates `.claude/worktrees/x` in `/src/shop` and a session starts there before the next pass | The daemon enumerates once, finds the worktree and creates its card. | CW-2, TI-2 |
| E-23 | A session starts in `/src/other`, which nobody registered | No session, no card, one log line. | CW-3 |
| E-24 | The session of E-17 changes into a worktree of another registered repository, then into a directory outside every repository | It moves to the other card, and stays there. | CW-4, CW-5 |
| E-25 | A subagent works in `/src/shop-try`, its parent in `/src/shop-login` | Two cards, one session on each. | CW-6, SE-6 |
| E-26 | The directory `/src/shop-login` is deleted by hand, without `git worktree remove` | git still lists it, with its branch and marked prunable. The card of `feat/login` is `canceled`. | TI-9 |
| E-27 | A rebase of `main` stops in `/src/shop`, and the daemon starts while it lasts | No card. If a session attaches, there is one with a null branch and the title "shop". It takes the branch `main` when the rebase ends. | TI-3, TI-4, TI-7 |
| E-28 | `git worktree move /src/shop-login /src/shop-auth` while the pull request of `feat/login` is open | The same card with the new path, still `in_review` with its pull request. The merge moves this one card to `done`. | TI-11, TI-12 |
| E-29 | One session in `/src/shop` creates `feat/x`, its pull request merges, and the person runs `git switch main` | The session is on the card of `main`. The card of `feat/x` is `done` and still shows its agent, its harness and what the work on it cost. | TI-6, SE-5, SE-9 |
| E-30 | The person presses Esc while a subagent works in the foreground, and no SubagentStop comes | The turn of the parent is `idle`, the subagent session has ended, and the card shows "idle". | SE-4 |
| E-31 | A runner restarts on a queued card and sends an upsert with a new session id and the stage `queued` | The old session ends and the new one is `idle`. The card stays `queued`, without a timeline event. | SE-7 |
| E-32 | A session starts in a new worktree, and the worktree list times out | Nothing is stored and no hint is logged. The next event after 10 s enumerates again. | CW-7 |
| E-33 | The worktree of a session was removed, and the session still sends SessionEnd | The event reaches the card the session is on. | CW-8 |

## 6. Lifecycle events and stages

Hooks, collectors, runners and the operator route send events. Only the reducer (M1-12) decides a stage, and only
`ApplyLifecycle` (M1-48) writes it. Each event carries the server time at which the daemon accepted it.

### 6.1 Events

| Event | Sent when | Sent by | Carries |
|---|---|---|---|
| `session_start` | SessionStart with source startup, resume, clear or fork. Also before the first event of a hook session that the card does not have, and when a session moves to the card. Never for a runner session (SE-7). | Hook endpoint (M2-45, M2-46) | Session, whether it moved here |
| `session_compacted` | SessionStart with source compact | M2-46 | Session |
| `prompt_submitted` | UserPromptSubmit, unless the daemon blocks the prompt (section 7.2) | M2-46 | Session, prompt id |
| `tool_activity` | PreToolUse, PostToolUse, PostToolUseFailure or PostToolBatch | M2-46, M2-48 | Session, prompt id, hook event |
| `turn_stopped` | Stop | M2-46 | Session, prompt id, whether background work is listed |
| `stop_failure` | StopFailure | M2-46 | Session, prompt id |
| `interrupt` | Interrupt. Also when the answer of the daemon to a hook ends the turn (section 7.2). | M2-46, M2-49 | Session, prompt id |
| `session_end` | SessionEnd; for a subagent session, any end of section 4.1; for a runner session, an upsert that names another one (SE-7) | M2-46, M2-06 | Session |
| `heartbeat` | A runner's heartbeat was accepted | M2-06 | Session |
| `runner_queued` | An upsert with `ReportedStage` `queued` | M2-06 | Session |
| `runner_working` | An upsert with `ReportedStage` `working` | M2-06 | Session |
| `runner_failed` | An upsert with `ReportedStage` `failed` | M2-06 | Session |
| `pull_request_opened` | The poll finds an open pull request of the card (TI-12), a draft included, and the stored stage is `queued` or `working`. On a finished card only when the pull request is new to the card or was reopened. | M1-23 | Number |
| `pull_request_merged` | The pull request of the card is merged and was not at the last poll | M1-23 | Number |
| `pull_request_closed` | It is closed without a merge and was not at the last poll | M1-23 | Number |
| `worktree_removed` | The pair of the card was listed and is not any more (TI-6, TI-9), and TI-11 does not apply. Sent once. | M1-18 | Nothing more |
| `worktree_returned` | The pair of the card was not listed and is again (TI-8, TI-11). Sent once. | M1-18 | Nothing more |
| `operator_marks_done` | The operator marks the card done | M2-71 | Actor |

**Default.** A draft pull request moves the card to In Review. The column then means "has an open pull request", not
"ready for review"; `PullRequest.draft` tells the two apart, and a merge review waits until the draft ends (M2-13).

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
| `worktree_removed` on `in_review` is ignored | The work is not over: the pull request is open. A person, or Claude Code when it cleans up worktrees it made, can remove the worktree during the review, and a branch switch sends this event too. The card ends when the pull request does. While its worktree is gone, its merge review cannot be approved or overridden (`routes.md` section 3.4). | `canceled`: a card with an open pull request sits in Done until the merge moves it to `done`. |
| `pull_request_merged` on `canceled` and `failed` gives `done` | The merge is the stronger fact. The result does not depend on whether the poll or the worktree pass came first. | `ignored`: a merged card can stay "Canceled". |
| `session_start` on a finished card is ignored | `/clear` or a new session after the merge must not reopen the card. New work there shows its turn state and returns to the board's open columns with a new pull request. | A stage change: each `/clear` after a merge reopens the card. |
| `pull_request_opened` on `done`, `failed` and `canceled` gives `in_review` | The work is not over: a pull request is open. The event comes only when that pull request is new to the card or was reopened (section 6.1). | `ignored`: the card stays in Done, and can leave the board after 7 days while its pull request is open. |
| `runner_failed` on `in_review` gives `failed` | Only the runner can say that it gave up, and the badge shows it. The next poll does not move the card back, because its pull request is not new to it (section 6.1). A merge still gives `done`. | `ignored`: the card stays in In Review, and no stage, badge or timeline entry shows the failure. |
| `operator_marks_done` on `failed` or `canceled` is ignored | M2-71 refuses to mark a finished card. V1 has no action that reopens a card marked by mistake. | A reopen action is a new operator action and a new row. |

### 6.4 What one event writes

`ApplyLifecycle` reads the stored stage and the turn state, reduces, and writes everything below in one
transaction. It publishes after the commit.

| Result | Stage | `TaskCard.completedAt` | Timeline | Sessions |
|---|---|---|---|---|
| A cell with a stage that is finished | Written | The time of the event, also from one finished stage to another | One `stage_changed` | The turn table; every live runner session ends |
| A cell with a stage that is not finished | Written | Null | One `stage_changed` | The turn table |
| `ignored`, and the turn table changes a turn | Unchanged | Unchanged | Nothing | The turn table |
| `ignored`, and no turn changes | `ApplyLifecycle` writes nothing and publishes nothing | Unchanged | Nothing | Unchanged |

The table is about the stage, the turn and the timeline. An accepted heartbeat or hook event also sets
`Session.lastEventAt` and `TaskCard.lastHeartbeatAt` (`spec.md` section 7.3), also when the result is `ignored`.
That change is published like a heartbeat, as `stream.md` section 3.2 says for hook events.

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
| A runner that restarts while it waits | `queued` | `heartbeat` `session_end` `runner_queued` `heartbeat` | `queued` |
| A session on a queued card, compacted in mid-turn | `queued` | `session_start` `prompt_submitted` `session_compacted` | `working` |
| Marked done, then used again | `working` | `operator_marks_done` `session_start` `prompt_submitted` | `done` |

## 7. Turn state

A turn belongs to one session. Turn state never decides a stage. An idle card is still `working` or `in_review`.

The session row keeps the prompt id of its current or last turn. Two events write it: `prompt_submitted`, and
`tool_activity` from PreToolUse or PostToolBatch. No other event does, so a report that arrives late cannot put an old id
back. An event without a prompt id leaves the stored one.

### 7.1 Late events

A late event marks liveness and leaves the turn as it is. The daemon checks this before it reads the turn table.
An event or a session without a prompt id is never late.

| Event | Late when |
|---|---|
| `turn_stopped`, `stop_failure`, `interrupt` | Its prompt id differs from the prompt id of the session: a newer prompt has started. |
| `tool_activity` from PostToolUse or PostToolUseFailure | Its prompt id differs from the prompt id of the session, or the two are equal and the turn is not `running`. These two hooks may run asynchronously (M2-46). |

`tool_activity` from PreToolUse or PostToolBatch is never late. It restarts a turn that goes on after its end was
reported: after a usage limit, or when another Stop hook blocked the stop. It also corrects a missed prompt: when the
daemon did not see it, the first tool call stores the new prompt id. One gap remains. If the daemon misses both the end
of a turn and the next prompt, and that prompt calls no tool, its Stop counts as late: the turn shows `running` until
the next prompt and is flagged stale (M2-18).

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
| `prompt_submitted` | Always when it is sent; it closes a turn whose end never came | `running` | `running` | `running` | `running` |
| `tool_activity` | Not late | `running` | `running` | `running` | `running` |
| `turn_stopped` | Background work is listed | `waiting_background` | `waiting_background` | `waiting_background` | `waiting_background` |
| `turn_stopped` | No background work is listed | `idle` | `idle` | `idle` | `idle` |
| `stop_failure` | Not late | `idle` | `idle` | `idle` | `idle` |
| `interrupt` | Not late | `idle` | `idle` | `idle` | `idle` |
| `session_end` | Always; it closes a turn whose end never came | `none` | `none` | `none` | `none` |
| `heartbeat` | The card is not finished, the session is the latest its client key named, and its last report is not `queued` | `running` | `running` | `running` | `running` |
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

**A prompt the daemon blocks** starts no turn (M2-49). The event only marks liveness, and no lifecycle event is sent for
it. A prompt that another hook blocks, or that the person withdraws while the hooks check it, looks accepted to the
daemon. The turn then shows `running` until the next event that ends it, and is flagged stale (M2-18).

**Default.** When the answer of the daemon to a hook ends the turn (M2-49), the daemon sends `interrupt` for the
session of that hook event. A Stop or an Interrupt that follows does no harm. If the turn goes on after all, its
next PreToolUse or PostToolBatch sets it to `running` again. **Unverified** until spike S4: which output ends a
turn, and whether a Stop or an Interrupt follows it.

`stop_failure` and `interrupt` also write their reason to `TaskCard.lastAction`, for example "Interrupted" (M2-46).

### 7.3 What ends a runner's turn

`ReportedStage` has no idle value. A runner's turn ends when it reports `queued` or `failed`, when an upsert of the
same client key names another session, or when the card becomes finished. Silence does not end it: a runner that stops
sending heartbeats is flagged stale and then offline (M2-18).

**Default.** A runner with nothing left to do reports `queued`. On a card in review that ends its turn and changes no
stage, so a runner that opened its pull request and exited is not flagged. On a card without a pull request it moves
the card back to Queued, which reads as "waiting for a runner". An `idle` member of `ReportedStage` would
say this more clearly; adding it changes `spec.md` section 6 and is possible without a break until M1-05.

A heartbeat after a `queued` report leaves the turn as it is. So a runner may send its last counters after the report,
and one that waits in the queue may show that it is alive. The next `working` report starts the turn again. The
daemon keeps the last report of the session for this (section 14).

### 7.4 Sequences of turns

P1 and P2 are prompt ids, P1 the older one. The hook event stands after the prompt id where it matters.

| Turn sequence | Events in order | Turn after |
|---|---|---|
| One plain turn | `prompt_submitted` P1, `tool_activity` P1 PreToolUse, `turn_stopped` P1 | `idle` |
| The daemon misses the prompt P2 | `prompt_submitted` P1, `turn_stopped` P1, `tool_activity` P2 PreToolUse, `turn_stopped` P2 | `idle` |
| A report of P1 arrives during P2 | `prompt_submitted` P1, `turn_stopped` P1, `prompt_submitted` P2, `tool_activity` P1 PostToolUse, `turn_stopped` P2 | `idle` |
| A report of P1 arrives after P1 ended | `prompt_submitted` P1, `turn_stopped` P1, `tool_activity` P1 PostToolUse | `idle` |
| A report of P1 arrives after P2 ended | `prompt_submitted` P1, `turn_stopped` P1, `prompt_submitted` P2, `turn_stopped` P2, `tool_activity` P1 PostToolUse | `idle` |
| The Interrupt of P1 arrives during P2 | `prompt_submitted` P1, `prompt_submitted` P2, `interrupt` P1 | `running` |
| The turn goes on after its Stop | `prompt_submitted` P1, `turn_stopped` P1, `tool_activity` P1 PreToolUse | `running` |
| The daemon ends the turn, and a Stop follows | `prompt_submitted` P1, `tool_activity` P1 PreToolUse, `interrupt` P1, `turn_stopped` P1 | `idle` |
| Background work wakes the session | `prompt_submitted` P1, `turn_stopped` P1 background, `prompt_submitted` P2 | `running` |
| The daemon starts in mid-turn | `tool_activity` P1 PostToolUse, `turn_stopped` P1 | `idle` |
| A runner reports `queued`, then its last counters | `runner_working`, `heartbeat`, `runner_queued`, `heartbeat` | `idle` |
| A runner waits, then starts | `runner_queued`, `heartbeat`, `runner_working`, `heartbeat` | `running` |
| A runner that reports no stage | `heartbeat` | `running` |

## 8. Hook events

The thirteen events of finding V1-13 and the product spec's Notification. A hook reports an event and never a stage.

| Hook event | Lifecycle event | Applies to | Notes |
|---|---|---|---|
| `SessionStart` | `session_start`; with source `compact`: `session_compacted` | The session | `/clear` sends SessionEnd for the old id and SessionStart for a new one. |
| `SessionEnd` | `session_end` | The session and its subagents | Its open gates expire with `session_ended` (M2-46). |
| `UserPromptSubmit` | `prompt_submitted`; None when the daemon blocks the prompt | The session | It starts a turn. It does not prove that a person typed: scheduled tasks, `/loop`, a background subagent that reports back and a message from another session send it too. |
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
leave a card out. The first row that applies decides. The review asks for a period and names none.

| Card | Listed |
|---|---|
| On the default branch (TI-3, TI-7) | While a session is live, an escalation is open or a hold of scope `task` on it is in force. A repo or fleet hold alone does not list it: the freeze banner shows that hold. So the card of `main`, which is `canceled` whenever a session makes a branch there, does not fill the Done column. |
| Not finished, `stopped` included | Always. A stopped card is still locked out; hiding it would hide that. |
| Finished | Until 7 days after the later of `completedAt` and the newest `Session.lastEventAt` of the card, and as long as it has an open escalation |

The reason for 7 days: a Monday review still shows last week's results, and the snapshot, which is sent on every
connect, stays bounded. Metrics do not depend on it; they count merges and spend, not listed cards. The period is a
constant in V1. The Done column shows the 20 newest cards at first (M1-34). Each card says with
`TaskCard.inTaskList` whether the list holds it (`spec.md` section 7.3). A card that leaves the list is sent once
more on the stream, with the value false, and a connected client removes it, as `stream.md` section 3.3 says for
removals. So no removal event is needed.

### 9.3 Attention rules

| Rule | Statement |
|---|---|
| Needs You | The wire stage is `needs_you` exactly while the card has at least one open escalation, else the stored stage. |
| Idle | The card shows "idle" as soon as its turn state is `idle`. That alone is no request for attention. |
| Awaiting input | After about 60 s idle, one item opens (section 9.4). |
| Blocking impact | The number of cards in conflict with the card: the length of `TaskCard.conflictingTaskIds`. The Inbox order uses it after urgency and before the longest wait (D-07). |

### 9.4 The awaiting-input item

The scheduler (M2-18) opens it when all of these hold. The card has a hook session, or a simulated one in its place;
its turn state has been `idle` for 60 s since a turn ended; it is not finished; no hold is in force over it, because
a held session cannot take a prompt (M2-49); the item was not opened before in this idle period. A session that has
started, or was resumed, and has had no turn since does not count. A runner that needs an answer sends a `question`.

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

One event can do several of the following. The first row that applies gives the outcome.

| What ends it | Status and outcome |
|---|---|
| The card becomes finished, or its last live session moves to another card | `expired`, `superseded` |
| The last live session of the card ends | `expired`, `session_ended` |
| The turn state of the card becomes `running` or `waiting_background`: the next prompt or tool activity | `expired`, `superseded` |

**Default.** No item while a hold is in force. "Answer in the terminal" would be wrong there: the prompt is blocked.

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
| How often | One `lock_conflict` per card each time the set of cards it overlaps with changes, also when that set becomes empty. A change of the shared paths alone, between the same cards, records none. An unchanged pass or a restart records none (M1-21). |

**Default.** The set that counts is the set of cards. When two cards that overlap come to share one more path, no
event is recorded: the card and the badge show the overlap as before. The timeline says when an overlap began, when
another card joined or left it, and when it ended. The review asks for one event per change of the intersecting set
(V3-07). The plan compares the cards (M1-21), and the store keeps the cards of the last event.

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
| A detached HEAD does not end a card; a detached card takes its first branch; a detached main worktree has no card without a session | 3.1 | This document | The collector has to read git's rebase state, or a rebase cancels cards. |
| `TaskCard.branch` keeps the name while the worktree is detached | 3.1 | This document; it narrows `spec.md` section 7.3 to a card that is keyed by its path | A null branch on the wire needs a second stored branch for the key, and a card in a rebase loses its name. |
| A card follows its branch to another worktree; a pull request belongs to one card | 3.1 | This document. D-06 keys a card by path and branch and names no case in which the path changes. | Two cards for one branch, both in review and both done at one merge, with the cost split between them. |
| Every new card starts at `working`; a stage that a runner reports is applied after that | 3.1 | This document. The plan gives `working` to an unmanaged worktree and names no first stage for a card that a session or a runner creates. | A runner's card takes the reported stage at once, and an upsert with `queued` writes no `stage_changed`. A null stage still needs a first stage. |
| `worktreePath` is not compared when a client key or a task id matched | 3.2 | This document | A refusal for a runner that changed directory. |
| The order that picks the latest session, and that a card keeps the agent and harness of its last one | 4.1 | This document; `spec.md` section 16 leaves the order to it | Another order shows another agent when several sessions work on one card. If nothing is kept, a merged card reads "No agent attached". |
| A runner session ends when its card finishes; a subagent session ends with the turn of its parent | 4.1 | This document | Sessions that stay live for ever, and cards that show a running turn. |
| A heartbeat or an escalation open that names a session no upsert named is refused | 4.1 | This document; `spec.md` section 16 leaves it to it | The heartbeat creates the session: a runner saves one call, and a mistyped id counts the same spend twice. The open is stored without a session when it names no tool call: the question still reaches the person, and the escalation does not say which session asked. |
| No session ends by time | 4.1 | This document | A limit such as 24 h would end killed sessions, and also a long background wait. |
| A session outside every registered repository keeps its card | 4.2 | This document | The session leaves the card, and its tool calls are no longer gated. |
| When the worktree list fails, the answer is "unknown" and not "not registered"; an unknown path is looked up at most every 10 s | 4.2 | This document | A failed list turns the gate off for a new session, without a sign. The time is a number. |
| What a session spent stays with the card it was spent on | 4.3 | This document | The whole cost moves with the session: a merged card shows no cost, and the next card can be paused for money spent on another one. |
| A draft pull request moves a card to In Review | 6.1 | This document. The plan says "an open pull request", and the merge review leaves drafts out (M2-13). | The card stays in Working until the draft is ready, and `pull_request_opened` is sent then. In Review means "ready for review". |
| A pull request that is opened or reopened moves a `done`, `failed` or `canceled` card back to In Review | 6.3 | This document. The plan says that an opened pull request gives `in_review` and does not mention a finished card. | Three cells. A finished card stays in Done while its pull request is open. |
| A runner that reports `failed` moves a card in review to `failed` | 6.3 | This document. The plan says that the report gives `failed` and does not mention an open pull request. | One cell. The card stays in In Review, and no badge shows the failure. |
| The other seven results of section 6.3, above all: a removed worktree does not cancel a card in review | 6.3 | This document. D-07 names a removed worktree as a cause of `canceled` and does not mention an open pull request. | One cell each. |
| When the daemon's own answer ends a turn, it sends `interrupt` itself | 7.2 | This document | Without a Stop or an Interrupt from Claude Code, a stopped session shows a running turn, then stale and offline. |
| A runner that is finished reports `queued` | 7.3 | This document | An `idle` member in `ReportedStage`, before M1-05. |
| Finished cards are listed for 7 days; a card on the default branch only while it has a live session, an open escalation or a hold of scope `task` | 9.2 | This document; the review asks for a period | The period is a number. Without the second rule the Done column fills with canceled cards of `main`. If a repo or fleet hold listed such a card too, every freeze would bring the cards of `main` back onto the board. |
| The awaiting-input item does not block "mark done", and does not open while a hold is in force | 9.4 | This document | A card with a killed idle session cannot be closed by the operator. A paused card asks for an answer that its session cannot take. |
| A change of the shared paths alone records no `lock_conflict`; a change of the set of cards records one | 10 | This document, with the card of M1-21. The review asks for one event per change of the intersecting set (V3-07). | An event on each card whenever the shared paths change, and the store has to keep the paths of the last event beside the cards. |

## 13. Unverified statements

| Unverified statement | Where | Settled by |
|---|---|---|
| StopFailure and Interrupt carry `prompt_id` | 7.1 | Spike S1 (M0-42). Without it those two events are never late, and a delayed one could end a newer turn until its next tool call. |
| SubagentStop fires when an interrupt or an API error cuts a subagent off | 4.1 | Spike S1 (M0-42). The tables end the subagent session either way. |
| Which hook output ends a turn, and whether a Stop or an Interrupt follows it | 7.2 | Spike S4 (M0-42). The daemon's own `interrupt` holds either way. |
| The Stop payload lists background work in `background_tasks` and `session_crons` | 7.2 | Spike S1 (M0-42). Without it `waiting_background` is never set and such a session gets an awaiting-input item. |
| The PreToolUse hooks of a parallel batch run at the same time | 8 | Spike checklist M0-07, gate M0-42. No table changes. |

Checked on this machine with git 2.56.1 and SQLite 3.54.1, in temporary repositories: the common directory from a
linked worktree, a subdirectory and a symlink (RI-1); two clones (RI-3); `git remote get-url origin` without a remote
exits 2 (RI-4); a bare repository with a linked worktree (RI-6); the list during a stopped rebase, after a switch, a
rename, a move, a removal and a new `worktree add` (TI-5 to TI-8, TI-11); a branch in a stopped rebase, which no other
worktree can check out (TI-5); the main worktree in a stopped rebase, which is only `detached` (TI-3); a directory
deleted by hand, which is listed with its branch and `prunable`, or without that mark when locked (TI-9); a submodule's
own common directory (CW-2); the sums of section 4.3.

## 14. Hand-over

Values that the rules need and the wire does not carry. M0-13 chooses the final names.

| Value | Row | Needed for |
|---|---|---|
| `pair_listed` | `tasks` | `worktree_removed` and `worktree_returned` are sent once, also after a restart. |
| `pull_request_state` | `tasks` | open, merged or closed at the last poll, so that the poller sends a change once. |
| `turn_prompt_id` | `sessions` | Late events (section 7.1). |
| `reported_stage` | `sessions` | The last stage a runner reported, for the heartbeat row of section 7.2. |
| `turn_changed_at` | `sessions` | The 60 s of section 9.4. `Session.lastEventAt` does not serve: a Notification updates it. |

| To | What it takes from here |
|---|---|
| M0-11 | The snapshot and the task list leave cards out as section 9.2 says. The route that marks a task done has the exception of section 9.4. |
| M0-13 | The five values above. What a runner declared as its agent id and role, kept for each session, so that the card shows the values of the session that SE-5 picks. A spend event names the card of the session at that time, and the cost of a card is the sum of the increases of its events (section 4.3), not the newest counters of the sessions attached now. A purge of one repository removes the earlier events of a session that moved to another; the increase of the next event must stay right, for example as a stored value of its own. The key of a card can change (TI-7, TI-11). The unique key over repository, path and branch must treat a null branch as a value: a plain SQLite unique index accepted two rows with a null branch. |
| M0-15 | The default lockfile list. A list result that says whether it is complete. |
| M1-08 | The cost of section 4.3. A card without an attached session keeps its agent and harness (SE-5). |
| M1-12 | The event names and both tables. Its state needs the prompt ids, the last reported stage, the session's source and "moved here". Sections 6.5 and 7.4 are test cases. Ending runner sessions on a finished stage is one more effect. |
| M1-18 | TI-3, TI-5 to TI-8 and TI-11, and the `.git` rule of CW-2, which its card does not list. TI-5 narrows "a detached worktree is keyed by its path" and "record a detached HEAD with a null branch". The resolver tells its caller when an enumeration is needed and starts no process itself. |
| M1-23 | TI-12. A card that keeps its branch by TI-5 is still polled by that branch; only a card with a null branch is skipped. A merged or closed pull request is found by number for a card in review whose worktree is gone. Which merged pull request that was never seen open belongs to a card is its own rule. |
| M2-01 | The order of section 3.2. The exception of section 9.4 for M2-71. The code that refuses an upsert during a failed enumeration (CW-7): it allows another try, and `routes.md` has no code for it yet. The budget breaker (M2-20) reads the cost of section 4.3. |
| M2-06 | SE-7, SE-8 and section 7.3, which belongs in the runner guide. An upsert during a failed enumeration (CW-7). |
| M2-07 | SE-8 for an escalation open of a runner: the session it names is looked up under the client key of the credential, and an unknown one is refused. |
| M2-18 | The conditions and the order of section 9.4. |
| M2-39 | The answer to a gating event when the resolver says "unknown" (CW-7, CW-8), and the time for an enumeration. |
| M2-45 | It runs the enumeration of CW-2 and asks the resolver again. |
| M2-46 | The ends of a subagent session (section 4.1). A blocked prompt sends no lifecycle event. |
| M2-49 | It sends `interrupt` after an answer that ends a turn (section 7.2). |
| M2-54 | Cost per merged task is the cost of section 4.3 of the card that `merges` names. |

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
