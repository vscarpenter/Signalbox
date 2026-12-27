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
  2.45.0 ignores it for a diff, and 2.45.1 obeys it (run on both, see the result).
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
2. git needs version 2.45.1. Below it the daemon runs `git version` and nothing else. 2.45.0 has `--no-lazy-fetch` but
   ignores it for a diff, and then starts a program that the repository names. The owner raised the number from 2.45.0
   on 2026-12-27, after the result below.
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

Added on 2026-12-27 by the agent of task M1-15, and corrected on the same day after two reviews and after the owner had
raised the oldest version in point 2. The status of this record is unchanged.

**Strategy A passes on git 2.45.1, the oldest version of point 2, and on 2.56.1, with the commands as section 3.3 of the
area spec has them.** No program that the repository names ran and no lock file appeared, with and without a sparse
index. By point 6 the choice is A.

**One question stays open.** On 2.45.1 the staged names and letters (G16 and G17) write objects into a repository that
has a sparse index and a staged change. No program runs, but "the daemon changes nothing in the repository" does not
hold there. It is under "Open decisions" in [`tasks/M1-15/todo.md`](../../tasks/M1-15/todo.md).

**On git 2.45.0 neither A nor D passes, which is why that version is no longer accepted.** What fails is V12: when the
content of a file is missing and the repository names a promisor remote, 2.45.0 fetches it for a diff although
`--no-lazy-fetch` is given. That starts a program that the repository names and rewrites its `.git/config`.

Two other ways to close V12 on 2.45.0 were tried. The suite keeps both.

| Way | On git 2.45.0 | What it costs |
|---|---|---|
| A+: A with G12 to G15 and G21 in the shadow directory, and G17 without `-M -l1000` | Closes V12, but not V12 with a sparse index: G16 and G17 have to read the index in place, and they fetch too | Changes of four sections of the area spec, and it sees less than A |
| The guard: `PATH` and `GIT_EXEC_PATH` both `/dev/null`, on every call but A3 to A7 and A10 | Closes both, under A, A+ and D | A change of section 2.2 of the area spec and of `internal/proc` |

- **Why 2.45.0 fetches.** The option clears `fetch_if_missing` (`git.c` line 191, `environment.c` line 212), which
  `object-file.c` reads at line 1619. A diff goes past that: `diff.c` line 6960 and `diffcore-rename.c` lines 125 and
  897 call `promisor_remote_get_direct`, and so does `read-cache.c` line 3753 when the trees of a sparse index are built.
  Neither that function nor `fetch_objects` (`promisor-remote.c` lines 239 and 17) looks at the option.
- **Why 2.45.1 does not.** `git.c` line 192 also sets `GIT_NO_LAZY_FETCH` for the option, and `fetch_objects`
  (`promisor-remote.c` line 27) refuses when that is set. So the protection is one check inside git. 2.44.1 has it as
  well, which was read and not run. The release notes of 2.45.1 do not name this change. They name five security issues:
  CVE-2024-32002, -32004, -32020, -32021 and -32465.
- **Why the guard works.** A lazy fetch is a child `git fetch` that git looks up by its name. With the guard it finds
  none, so no transport starts and nothing is written. This held on all three versions, also without `--no-lazy-fetch`,
  and for each way that was tried to name the program: `core.sshCommand`, also with `protocol.ssh.allow`, an alias as
  remote helper, `core.gitProxy`, a path with `uploadpack`, the `ext` helper, and a file named `git` in the worktree.
  Every command that gets the guard prints the same with it. It takes both variables, and a path that leads nowhere: an
  empty `PATH` finds a file in the worktree. `GIT_ALLOW_PROTOCOL` is no guard, because an alias gets round it.
- **What the guard does not do.** It does not stop a program that git starts by its path, such as a filter; against
  those only the strategy helps. On 2.45.0 G16 and G17 fail with it where they would have fetched.
- **A sparse index.** With a staged change G16 and G17 write the trees of the index into the repository of the user, on
  2.45.0 and on 2.45.1, under every strategy and with the guard. No program runs and no lock file appears. 2.56.1 writes
  none.
- **The condition of A and A+.** Only the daemon writes to the shadow directory. With a filter written into its
  configuration and an `info/attributes` beside it, A3 and A6 started that filter on 2.45.0 and 2.56.1. With a promisor
  remote in it, G12 of A+ and A6 started the program on 2.45.0.
- **Content that is only in the worktree.** git takes the content from the worktree when the file there is unchanged, so
  a diff can work although the object is missing. In a shadow directory that takes an index that is loaded and
  refreshed: after A2 alone G12 still failed for a file for which it worked in place, and after A3 it worked.

**Missing content.** Most commands fail when content that they need is missing. G12, G14, G18, G19 and G20 can also
exit with 0 and print something wrong. git reads the rules for a directory that is not checked out from the repository,
and with `--no-lazy-fetch` it takes a file or a tree that it cannot read for one that is not there. A partial clone with
a sparse checkout is enough, with nothing hostile in it. `TestMissingContent` has the cases, but for G14, which was run
in a scratch script. The three versions do the same.

| Missing, in a directory that is not checked out | What is wrong | Message of git |
|---|---|---|
| The content of its `.gitignore`, and there are files in it on disk | G18 lists ignored files as untracked ones. Such a file can hold a secret | None |
| The content of its `.gitattributes` | G12 counts the lines of a file that is marked `-diff`, and G14 prints them | None |
| Its tree, with a sparse index, and there are files in it on disk | G18 lists tracked files as untracked, and ignored ones too. Under D, G19 and G20 leave a changed file out | On standard error |

The guard on top changes none of this. With the guard and **without** `--no-lazy-fetch` each of these calls exits with
128 and starts nothing. With neither, the program of the repository starts. Without a promisor remote, in a repository
that is only damaged, G18 gives the wrong list in all four forms.

Proposed for M1-16, not decided: a call that decides what is untracked runs with the guard and without
`--no-lazy-fetch`, so that it fails loudly where an ignore file is missing. An ignored file must not be shown as an
untracked one. This needs the guard, which the owner's answer does not cover.

Versions: git 2.56.1 of the system, and git 2.45.1 and 2.45.0, each built from the git project's source archive in a
temporary folder. Linux 7.3.10, tmpfs. The suite runs on any version. What differs between versions is found out by
plain commands and written down in `versions_integration_test.go` of `internal/testutil/gitvectors`. A version that is
not written down there fails the suite when it fetches in spite of the option or writes objects.

Each row stands for two passes over a main and a linked worktree with every command of the strategy, through
`internal/proc`. "pass" means that no program of the repository ran and that nothing in the repository changed, no lock
file and not the index. One word stands for all three versions; of three, the first is for 2.56.1, the second for 2.45.1
and the third for 2.45.0. "Live with" is the plain git command that started the planted program in the same repository
after the passes. V1 to V15 are the vectors of section 3.8 of the area spec. X1 to X4 are additions: a process filter,
`diff.<driver>.command`, a hook set in the configuration, and a clean filter in a submodule. The times and the disk use
of each row are in [`tasks/M1-15/todo.md`](../../tasks/M1-15/todo.md#times-and-disk-use).

| Vector | Live with | A | A+ | D | A with the guard |
|---|---|---|---|---|---|
| V1 | `status` | pass | pass | pass | pass |
| V2 | `status` | pass | pass | pass | pass |
| V3 | `status` | pass | pass | pass | pass |
| V4 | `status` | pass | pass | pass | pass |
| V5 | `diff` | pass | pass | pass | pass |
| V6 | `diff`, `log -p` | pass | pass | pass | pass |
| V7 | `status` | pass | pass | pass | pass |
| V8 | `status` | pass | pass | pass | pass |
| V9 | `status` | pass | pass | pass | pass |
| V10 | `checkout` | pass | pass | pass | pass |
| V11 | `diff-files --name-only` | pass | pass | pass | pass |
| V12 | `diff-tree --numstat` | pass / pass / **fails** | pass | pass / pass / **fails** | pass |
| V12, sparse index | `diff-tree --numstat` | pass / writes objects / **fails** | pass / writes objects / **fails** | pass / writes objects / **fails** | pass / writes objects / pass |
| V13 | `log -1` | pass | pass | pass | pass |
| V14 | `status` in it | pass | pass | pass | pass |
| V15 | no program | pass | pass | pass | pass |
| X1 | `status` | pass | pass | pass | pass |
| X2 | `diff` | pass | pass | pass | pass |
| X3 | `status` | pass | pass | pass | pass |
| X4 | `status` | pass | pass | pass | pass |
| none | nothing planted | pass | pass | pass | pass |
| sparse index | no program | pass / writes objects / writes objects | pass / writes objects / writes objects | pass / writes objects / writes objects | pass / writes objects / writes objects |
| operator filter | `status` | runs | runs | not run | runs |
| operator hook | `status` | runs / not run / not run | runs / not run / not run | not run | runs / not run / not run |

- X3 and the hook of the operator are not live on git 2.45.0 and 2.45.1, which know no hooks in the configuration. Their
  rows show nothing for these versions. Every other vector was live on all three.
- git's own trace of the runs of V1 to V11, V13 to V15, X1 to X4 and the sparse index names no child process on any of
  the versions. With the guard, V12 and its variants name only the `git fetch` that git could not find.
- Racily clean entries: a file was staged and the worktree read at once, 200 rounds for each strategy and version. No
  strategy started anything. `diff-files` in place ran the filter in 785 of 800 rounds on 2.56.1, in 797 of 800 on
  2.45.1 and in 786 of 800 on 2.45.0. The time 0 of the copied index protects on all three, and the times 1, 2 and
  1000000000 do not.
- Inside the bare repository of V14 git refuses every command that runs in place.
- A worktree with 5000 more files, on 2.56.1 and on a busy machine: the names of a pass take 375 ms under A when the
  shadow directory is new, 40 ms when nothing has moved, and 41 ms under D. The shadow directory has
  433.6 KiB.

Where a shadow directory lives and what removes it is in section 3.7 of the area spec: `shadow/<repo id>/<key>/` in the
data directory, removed by the collector when its worktree is gone, by `purge`, and by its holder when it is damaged.

Under A none of these ran on 2.45.1 and 2.56.1: `core.fsmonitor` at local and at worktree scope and in a submodule, a
hook in the hooks directory, a hook in the configuration (2.56.1 only), `diff.external`, `diff.<driver>.command`, a
textconv driver, a clean, smudge or process filter, `core.sshCommand` and the other programs of a lazy fetch,
`gpg.program`, and what a planted bare repository names. The operator's own global filter runs under A and A+ when the
repository selects it, and on 2.56.1 so does the operator's own global `post-index-change` hook.

Beside the list under "Decision", A does not see `info/attributes` and the settings `diff.<driver>.*` of the repository
for uncommitted work. The commands in place do, so a file can be binary among the commits and have line counts in the
numbers of the card. A sparse checkout was run: files outside the cone look deleted.

The suite does not show that these fixed flags are needed, because it passes without each of them: `--no-pager`,
`--no-optional-locks`, `--literal-pathspecs`, `core.hooksPath=/dev/null`, `--no-ext-diff` and `--no-textconv`, and
`-l1000` of G15 and A10, which compare one file with one. `core.hooksPath=/dev/null` does not turn off a hook that is
set in the configuration.

Not shown: macOS and other file systems, any git but these three, and a promisor remote that answers, apart from G18 in
a scratch script. The effect of a local LFS filter on what A shows is that of the area spec and was not run again.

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
- People with a git older than 2.45.1 see a health reason and no git data.
- With git 2.45.1 the daemon adds objects to a repository that has a sparse index and a staged change.
- In a partial clone with a sparse checkout a list can be wrong and git reports no error, see "Missing content".
- A changed submodule pointer is not shown.

## Alternatives

- B, overrides generated for each dangerous setting. Rejected: a repository can name any filter in any included file, so
  the list is never complete.
- C, trust the repository. Rejected: an agent could leave its sandbox through the daemon.
- D with `diff-files` on the real index, as the plan had it. Rejected: it runs clean filters, see Context.
- A git library in Go. Rejected for V1: a new dependency, and another reading of the same repository formats.
- Run git in a sandbox of the operating system. Rejected for V1: Linux and macOS need different ones, and the daemon
  would depend on both.
