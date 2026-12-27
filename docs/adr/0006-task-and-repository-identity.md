# ADR-0006: Task and repository identity

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

Three producers describe the same work: the worktree watcher, Claude Code hooks and runners over HTTP. The product
spec gives them no shared key. [`signalbox-spec.md`](../../signalbox-spec.md), line 230, has `id: string` without a
rule, and line 310 lets every SessionStart create a card. Finding V2-10 of the spec review shows the result: a
worktree that also hosts a session yields one card or two. It also shows that a Claude session is no stable key.
`/clear` and a fork change its id, one session can be resumed in two terminals, and its working directory moves.

The repository has the same gap. The spec's example for `repoId` is "org/repo". Finding V2-13 notes that two clones of
one origin share that name, a repository without a remote has none, and the slash breaks a URL path segment.

Facts checked with git 2.56.1 in temporary repositories:

- `git rev-parse --path-format=absolute --git-common-dir` prints one directory for the main worktree, a linked
  worktree, a subdirectory and a symlinked path, and two directories for two clones.
- git refuses by default to check out one branch in two worktrees (exit 128).
- `git worktree list --porcelain` reports a worktree as `detached` while a rebase is stopped on a conflict.

## Decision

1. A repository is one git common directory, as an absolute path with symlinks resolved. The operator registers it.
   Its id is opaque and made by the server. The GitHub name is an attribute that only the poller uses.
2. A task card is one registered repository, worktree and branch. The server makes its id. The branch is the exact
   ref name. A detached worktree is keyed by its path.
3. Collectors create cards. Sessions and runners attach to them. A worktree on the default branch gets a card only
   when a session attaches.
4. The daemon resolves the working directory on every event against the worktrees it enumerated, and never runs git in
   a reported directory. A session follows its directory from card to card; `/clear` continues the card. What a session
   spent stays with the card it was spent on.
5. A worktree that changes its branch changes its card. A worktree that only detaches keeps it. A card follows its
   branch to another worktree, and a pull request belongs to one card.
6. For a runner the client key decides, then the task id, then the worktree path.
7. An event from a repository that is not registered is ignored, with one log line that names the command to add it.

The rules, the tables and an example for each are in
[`lifecycle.md`](../../tasks/wire-contract-v1/lifecycle.md), sections 2 to 5.

## Consequences

- One piece of work has one card, whichever producer sees it first.
- Successive branches in one worktree stay apart, so merged counts and cost per merged task are not mixed.
- A branch rename looks like a change of branch: the old card ends and a new one starts.
- The path in the key of a card can change, when its worktree moves. The id of the card does not.
- A session that works on two branches in one turn is counted for the card it ends that turn on.
- The daemon must enumerate worktrees before an event can find its card. An event from a worktree that is not listed
  yet costs one extra enumeration.
- A moved repository has to be registered again, and its history stays with the old entry.
- Out of scope: a launcher that names the task itself, and automatic registration.

## Alternatives

- **One card per agent session.** Rejected: `/clear` would split one piece of work, and a worktree without a session
  would need a second list.
- **One card per worktree, without the branch.** Rejected: a reused worktree would merge successive pieces of work
  into one card.
- **The branch or the pull request is the task.** Rejected: a detached worktree has neither, and uncommitted work
  belongs to a directory.
- **A repository id from the remote URL.** Rejected: it collides for two clones and does not exist without a remote.
- **Register any repository a hook reports.** Rejected: with globally installed hooks, every directory in which the
  person starts Claude would appear on the board, without anybody asking for it.
- **End the card when its worktree detaches.** Rejected: each rebase would cancel the card for its duration.
