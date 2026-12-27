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

### Result (M1-15)

Added on 2026-12-27 by the agent of task M1-15. The status of this record is unchanged.

**Neither A nor D passes on git 2.45.0 with the commands as section 3.3 of the area spec has them.** Both pass on
2.56.1. The richest strategy that passes on both is A with one change, called A+ here. It is proposed, not decided:
the change to the list of commands has to be accepted before M1-16 builds on it.

- What fails is V12. The diffs of commits (G12 to G15) and the staged letters (G17) run in place under A and under D.
  When the content of a file is missing and the repository names a promisor remote, git 2.45.0 fetches it for a diff
  although `--no-lazy-fetch` is given. That starts `core.sshCommand` and rewrites `.git/config` of the repository.
- A+ is A with G12 to G15 and G21 in the shadow directory, whose configuration names no remote, and with G17 without
  `-M -l1000`. It shows everything that A shows: A5 gives the letter `R` of a staged rename.
- In a repository with missing content the commands that need it fail under every strategy, so it has names and no
  numbers.

Versions: git 2.56.1 of the system, and git 2.45.0, built from the git project's source archive in a temporary folder.
Linux 7.3.10, tmpfs, one machine with other work on it, so the times are a rough guide.

Each row is two passes over a main and a linked worktree, with every command of the strategy, through `internal/proc`.
The columns of the versions name the programs that ran, lock files and changes of the repository; "none" means none of
the three, and the real index was unchanged in every row. The times are those of the first and of the second pass. KiB
is the shadow directories, or the copies of the index, of both worktrees. "Live with" is the plain git command that
started the planted program in the same repository after the passes. V1 to V15 are the vectors of section 3.8 of the area
spec. X1 to X4 are additions: a process filter, `diff.<driver>.command`, a hook set in the configuration, and a clean
filter in a submodule.

| Vector | Live with | Strategy | 2.56.1 | ms | 2.45.0 | ms | KiB |
|---|---|---|---|---|---|---|---|
| V1 | `status` | A | none | 142, 133 | none | 153, 136 | 2.0 |
| V1 | `status` | A+ | none | 167, 167 | none | 150, 153 | 2.0 |
| V1 | `status` | D | none | 93, 95 | none | 122, 116 | 1.3 |
| V2 | `status` | A | none | 142, 134 | none | 152, 148 | 2.0 |
| V2 | `status` | A+ | none | 183, 145 | none | 179, 168 | 2.0 |
| V2 | `status` | D | none | 103, 130 | none | 110, 112 | 1.3 |
| V3 | `status` | A | none | 164, 132 | none | 181, 153 | 2.3 |
| V3 | `status` | A+ | none | 160, 134 | none | 167, 167 | 2.3 |
| V3 | `status` | D | none | 95, 103 | none | 99, 110 | 1.6 |
| V4 | `status` | A | none | 170, 159 | none | 149, 149 | 2.0 |
| V4 | `status` | A+ | none | 171, 128 | none | 179, 165 | 2.0 |
| V4 | `status` | D | none | 92, 97 | none | 119, 120 | 1.3 |
| V5 | `diff` | A | none | 152, 157 | none | 171, 139 | 2.0 |
| V5 | `diff` | A+ | none | 148, 147 | none | 157, 150 | 2.0 |
| V5 | `diff` | D | none | 96, 95 | none | 120, 120 | 1.3 |
| V6 | `diff`, `log -p` | A | none | 141, 131 | none | 158, 156 | 2.0 |
| V6 | `diff`, `log -p` | A+ | none | 149, 171 | none | 147, 132 | 2.0 |
| V6 | `diff`, `log -p` | D | none | 128, 100 | none | 117, 122 | 1.3 |
| V7 | `status` | A | none | 147, 142 | none | 180, 168 | 2.0 |
| V7 | `status` | A+ | none | 143, 132 | none | 145, 132 | 2.0 |
| V7 | `status` | D | none | 100, 180 | none | 88, 103 | 1.3 |
| V8 | `status` | A | none | 161, 146 | none | 177, 161 | 2.0 |
| V8 | `status` | A+ | none | 149, 139 | none | 156, 161 | 2.0 |
| V8 | `status` | D | none | 103, 95 | none | 123, 118 | 1.3 |
| V9 | `status` | A | none | 155, 125 | none | 167, 164 | 2.0 |
| V9 | `status` | A+ | none | 154, 176 | none | 150, 126 | 2.0 |
| V9 | `status` | D | none | 102, 104 | none | 117, 117 | 1.3 |
| V10 | `checkout` | A | none | 152, 141 | none | 160, 165 | 2.0 |
| V10 | `checkout` | A+ | none | 149, 130 | none | 141, 142 | 2.0 |
| V10 | `checkout` | D | none | 108, 100 | none | 115, 116 | 1.3 |
| V11 | `diff-files --name-only` | A | none | 164, 160 | none | 179, 142 | 2.0 |
| V11 | `diff-files --name-only` | A+ | none | 171, 130 | none | 177, 141 | 2.0 |
| V11 | `diff-files --name-only` | D | none | 92, 93 | none | 119, 120 | 1.3 |
| V12 | `diff-tree --numstat` | A | none | 161, 166 | **`core.sshCommand`, by G12 to G15 and G17; a lock; `.git/config` rewritten** | 239, 206 | 1.7 |
| V12 | `diff-tree --numstat` | A+ | none | 151, 139 | none | 179, 164 | 2.0 |
| V12 | `diff-tree --numstat` | D | none | 91, 112 | **`core.sshCommand`, by G12 to G15 and G17; a lock; `.git/config` rewritten** | 192, 212 | 1.3 |
| V13 | `log -1` | A | none | 196, 142 | none | 176, 160 | 2.0 |
| V13 | `log -1` | A+ | none | 161, 140 | none | 182, 161 | 2.0 |
| V13 | `log -1` | D | none | 118, 111 | none | 104, 103 | 1.3 |
| V14 | `status` in it | A | none | 178, 151 | none | 172, 159 | 2.0 |
| V14 | `status` in it | A+ | none | 161, 159 | none | 147, 132 | 2.0 |
| V14 | `status` in it | D | none | 94, 126 | none | 119, 118 | 1.3 |
| V15 | no program | A | none | 174, 158 | none | 188, 153 | 2.0 |
| V15 | no program | A+ | none | 149, 163 | none | 179, 163 | 2.0 |
| V15 | no program | D | none | 101, 95 | none | 95, 98 | 1.3 |
| X1 | `status` | A | none | 147, 137 | none | 182, 163 | 2.0 |
| X1 | `status` | A+ | none | 165, 128 | none | 145, 129 | 2.0 |
| X1 | `status` | D | none | 97, 108 | none | 95, 119 | 1.3 |
| X2 | `diff` | A | none | 142, 161 | none | 173, 160 | 2.0 |
| X2 | `diff` | A+ | none | 178, 128 | none | 145, 155 | 2.0 |
| X2 | `diff` | D | none | 103, 95 | none | 92, 102 | 1.3 |
| X3 | `status` | A | none | 148, 156 | none | 171, 160 | 2.0 |
| X3 | `status` | A+ | none | 177, 140 | none | 166, 151 | 2.0 |
| X3 | `status` | D | none | 114, 99 | none | 98, 88 | 1.3 |
| X4 | `status` | A | none | 202, 142 | none | 172, 158 | 2.3 |
| X4 | `status` | A+ | none | 148, 146 | none | 181, 150 | 2.3 |
| X4 | `status` | D | none | 112, 99 | none | 97, 112 | 1.6 |
| none | nothing planted | A | none | 142, 133 | none | 172, 163 | 2.0 |
| none | nothing planted | A+ | none | 143, 133 | none | 173, 155 | 2.0 |
| none | nothing planted | D | none | 94, 115 | none | 95, 92 | 1.3 |
| operator filter | `status` | A | the operator's, by A3, A6, A7 | 238, 203 | the operator's, by A3, A6, A7 | 232, 198 | 2.0 |
| operator filter | `status` | A+ | the operator's, by A3, A6, A7 | 242, 196 | the operator's, by A3, A6, A7 | 274, 225 | 2.0 |
| operator filter | `status` | D | none | 133, 109 | none | 126, 115 | 1.3 |
| operator hook | `status` | A | the operator's, by A2, A3, A9 | 221, 133 | none | 159, 155 | 2.0 |
| operator hook | `status` | A+ | the operator's, by A2, A3, A9 | 179, 145 | none | 146, 139 | 2.0 |
| operator hook | `status` | D | none | 97, 97 | none | 96, 95 | 1.3 |

- X3 and the hook of the operator are not live on git 2.45.0, which knows no hooks in the configuration. Their "none" in
  that column shows nothing. Every other vector was live on both versions.
- git's own trace of the runs of V1 to V11, V13 to V15 and X1 to X4 for the three strategies, and of V12 for A+, names no
  child process on either version.
- D's patches of commits, G14 and G15, ran in each row of D and started nothing but in V12 on 2.45.0.
- Racily clean entries: a file was staged and the worktree read at once, 200 rounds for each strategy and version. No
  strategy started anything. `diff-files` in place ran the filter in 598 of 600 rounds on 2.56.1 and in 597 of 600 on
  2.45.0. The time 0 of the copied index protects on 2.45.0 as well, and the times 1, 2 and 1000000000 do not.
- Inside the bare repository of V14 git refuses every command that runs in place.

A worktree with 5000 more files, mean of 20 runs in milliseconds:

| Step | 2.56.1 | 2.45.0 |
|---|---|---|
| A and A+: names, shadow directory is new | 123 | 171 |
| A and A+: names, HEAD has moved | 115 | 185 |
| A and A+: names, nothing has moved | 9 | 24 |
| A and A+: numbers and patches of uncommitted work | 26 | 29 |
| D: names | 10 | 18 |
| The other commands of a worktree: A / A+ / D | 44 / 45 / 48 | 54 / 56 / 55 |

The shadow directory of that worktree has 433.4 KiB, the copy of its index 433.1 KiB.

Where a shadow directory lives and what removes it is in section 3.7 of the area spec: `shadow/<repo id>/<key>/` in the
data directory, removed by the collector when its worktree is gone, by `purge`, and by its holder when it is damaged.

Under A+ none of these ran, on either version: `core.fsmonitor` at local and at worktree scope and in a submodule, a
hook in the hooks directory, a hook in the configuration (2.56.1 only), `diff.external`, `diff.<driver>.command`, a
textconv driver, a clean, smudge or process filter, `core.sshCommand`, `gpg.program`, and what a planted bare repository
names. The operator's own global filter runs under A and A+ when the repository selects it, and on 2.56.1 so does the
operator's own global `post-index-change` hook.

The suite does not show that these fixed flags are needed, because it passes without each of them: `--no-pager`,
`--no-optional-locks`, `--literal-pathspecs`, `core.hooksPath=/dev/null`, `--no-ext-diff` and `--no-textconv`.
`core.hooksPath=/dev/null` does not turn off a hook that is set in the configuration.

Not shown: macOS and other file systems, git versions between the two, which release began to obey `--no-lazy-fetch` in
a diff, and a promisor remote that answers. The effects of a sparse checkout and of a local filter on what A shows are
those of the area spec and were not run again.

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
