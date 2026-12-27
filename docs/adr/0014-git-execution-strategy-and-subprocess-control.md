# ADR-0014: Git execution strategy and subprocess control

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18

## Context

The daemon reads the user's repositories with git, every few seconds and outside any sandbox. An agent can write to
those repositories, their git configuration included. Finding V3-04 of the spec review showed that the commands on
line 350 of [`signalbox-spec.md`](../../signalbox-spec.md) then start programs of the agent's choice and take the index
lock. Finding V2-24 showed that a deadline alone does not end a child whose grandchild holds the output open.

Facts, run on git 2.56.1 in temporary repositories unless a source is named:

- `git status` started `core.fsmonitor`, a `post-index-change` hook and clean filters.
- An unknown global option ends git with exit 129. `--no-lazy-fetch` first appears in git 2.45.0 (its release notes).
- `diff-files --name-only` in place, which the plan took for safe, started a clean filter in 198 of 200 rounds right
  after `git add`. git compares the content of a racily clean entry, one that is not older than the index.
- The same command on a copy of the index with a modification time of exactly 0 started nothing in 200 rounds. With the
  times 1, 2 and 1000000000 the filter ran for every file: 0 turns the check off, another old time does not.
- A shadow git directory with its own configuration started nothing of the repository, left its index unchanged and
  worked while `index.lock` was held. With the tree of HEAD alone it showed a staged rename as a deletion; with the
  staged new files loaded it gave the numbers that git gives after the commit.
- With a `.git` file that named another repository, `worktree list` listed the worktrees of that one and exited 0.

## Decision

1. Every external program starts through one package, `internal/proc`: an argument array, an absolute path, a required
   deadline, its own process group that is killed as a whole, capped output, null input and an allow-listed environment.
2. git needs version 2.45.0. Below it the daemon runs `git version` and nothing else.
3. Every git call has the fixed flags of `tasks/collectors/spec.md` and is on its list of commands. `status`, `log`,
   `show`, `diff` and `fetch` are not on it. git runs only in worktrees that the daemon enumerated, and each pass, the
   listing of worktrees included, first checks that the directory still belongs to the registered repository.
4. Strategy A is used on the condition that spike M1-15 proves it: a shadow git directory per worktree, in the data
   directory, with the object store of the repository as alternate and a private index: the tree of HEAD and the staged
   new files.
5. Strategy D is the fallback: names-only plumbing in place, with `diff-files` on a private copy of the index whose
   modification time is 0.
6. The choice is the richest strategy for which no planted program runs and no lock file appears. If neither passes, the
   question goes back to the owner (D-08).

Programs a repository can configure that never run: `core.fsmonitor`, hooks, `diff.external`, textconv drivers, clean,
smudge and process filters (set in `.git/config` or an included file, selected by `.gitattributes` or
`info/attributes`), `core.sshCommand` through a promisor remote, `gpg.program` through `log.showSignature`, and what a
bare repository planted in a worktree names.

Settings of the repository that Signalbox does not see under A: `info/exclude` inside the shadow (the list of untracked
files runs in place and does see it), sparse checkout, a locally configured LFS or other filter, and local
`core.autocrlf` unless its value is copied.

### Result (open, M1-15)

M1-15 adds the table of vectors, markers, lock files, times and disk use, the git version, and the strategy it proves.

## Consequences

- A hostile repository can make the daemon show wrong names or numbers, but not start a program.
- Under A numbers and patches include uncommitted work. The price is more code, a tree that is read again whenever HEAD
  or a staged new file changes, one lock per shadow directory, and files that look changed where a local filter or a
  sparse checkout is in use.
- Under D the lines and patches of uncommitted work are lost; those of commits stay. An edit that keeps the size of a
  file, within a second of git recording it, is not seen until the index is written again. A file marked
  `assume-unchanged` is not seen at all.
- A filter in the operator's own global git configuration, such as a global LFS install, can still run under A. It is
  the operator's program.
- People with a git older than 2.45.0 see a health reason and no git data.
- A changed submodule pointer is not shown.

## Alternatives

- B, overrides generated for each dangerous setting. Rejected: a repository can name any filter in any included file, so
  the list is never complete.
- C, trust the repository. Rejected: an agent could leave its sandbox through the daemon.
- D with `diff-files` on the real index, as the plan had it. Rejected: it runs clean filters, see Context.
- A git library in Go. Rejected for V1: a new dependency, and another reading of the same repository formats.
- Run git in a sandbox of the operating system. Rejected for V1: Linux and macOS need different ones, and the daemon
  would depend on both.
