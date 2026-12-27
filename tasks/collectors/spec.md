# Collectors area spec

- Written by task M0-15 on 2026-12-26. Binding once gate M0-18 approves it.
- Decision record: [ADR-0014](../../docs/adr/0014-git-execution-strategy-and-subprocess-control.md). Spike M1-15 adds
  its result.
- Shapes come from [`spec.md`](../wire-contract-v1/spec.md) and identity rules from
  [`lifecycle.md`](../wire-contract-v1/lifecycle.md). Where this document and one of them differ, they win, except for
  the changes that section 13 hands to M1-01: those hold once gate M0-18 has approved them and `spec.md` has them.

## 1. Scope and acceptance

The daemon reads two sources by itself: git, in repositories the operator registered, and GitHub, through the
operator's own `gh`. Both are external programs. git also starts programs that a repository's configuration names, and
an agent can write that configuration. This document says what the daemon may start, with which arguments, how often,
and what it makes of the answer.

### 1.1 Scope

The subprocess wrapper, the git commands and their strategy, the path policy, the cadence and the caps, the `gh`
commands, the mapping from checks to proofs, the audit values, the metric formulas.

### 1.2 Out of scope

| Subject | Where |
|---|---|
| Identity of repositories and cards, the overlap rule | `lifecycle.md` (M0-12) |
| Shapes of checks, diffs, health, audit values and metrics | `spec.md` (M0-10) |
| Diff and metrics routes, their parameters and error codes | `routes.md` (M0-11) |
| The merge gate, and what counts as proof at approval | M2-01, M2-12 |
| Transcripts and cost estimates | M2-53, M2-54 |
| The audit of branch protection, merge queue and bots | M3-09 |

### 1.3 Tasks this document covers

| Task | What it takes from here |
|---|---|
| M1-14 | Section 2 |
| M1-15 | Sections 3.6 to 3.8 |
| M1-16 | Sections 3.1 to 3.9 |
| M1-17 | Section 4.1 |
| M1-18 | Sections 3.9 and 4.2 |
| M1-19 | Sections 3.7 and 4.3 to 4.9 |
| M1-20 | Section 5 |
| M1-21 | Sections 4.10 and 4.11 |
| M1-22 | Sections 6.1 to 6.4 |
| M1-23 | Section 6.6 |
| M1-24 | Sections 6.7 and 7 |
| M1-25 | Sections 5.3, 5.4, 6.5, 6.8 and 7.5 |
| M1-26 | Sections 4.12 and 7.5 |
| M1-28 | Sections 3.7, 3.9, 4.6, 4.8 and 4.9 |
| M1-29 | Section 8 |

### 1.4 Acceptance criteria

1. Each git command the daemon runs is a row of section 3.3 and each `gh` command a row of section 6.3. M1-16 and
   M1-22 expose one typed method per row they need, and no method takes a raw argument list.
2. No program that a repository configures starts, for each vector of section 3.8, and no lock file appears.
3. The twenty check inputs of section 7.1 each give one status, and absence never gives `pass` (section 7.3).
4. An unknown figure or value is null with a reason, never 0 and never false (sections 7.5 and 8.2).
5. A failure in one repository, or in `gh`, changes the cadence of no other repository.
6. A collector writes nothing to a user's repository and nothing to GitHub.

### 1.5 Verification steps

From the repository root. The first command lists two files; the loops print nothing.

```sh
ls tasks/collectors/spec.md docs/adr/0014-*.md
for f in no-pager no-optional-locks no-lazy-fetch core.fsmonitor core.hooksPath safe.bareRepository no-ext-diff no-textconv end-of-options literal-pathspecs; do if ! grep -q -e "$f" tasks/collectors/spec.md; then echo "missing $f"; fi; done
for v in fsmonitor post-index-change diff.external textconv smudge include.path sshCommand showSignature index.lock; do if ! grep -q -e "$v" tasks/collectors/spec.md; then echo "missing $v"; fi; done
for s in action_required cancelled failure neutral success skipped stale timed_out startup_failure queued in_progress waiting requested pending; do if ! grep -qw "$s" tasks/collectors/spec.md; then echo "missing $s"; fi; done
```

Section 6.2 is the only place that names the checks subcommand of `gh pr`, and it says that it is not used. The
behaviour is verified by the tests of the tasks in section 1.3, first of all the vector suite of M1-15.

### 1.6 Recovery plan

No user data can be lost: collectors only read a repository, and `gh` runs read commands only. What they write is
Signalbox's own.

| Written | If it is wrong or lost |
|---|---|
| Rows of cards, checks, health and audit values | The next pass writes them again from git and GitHub. |
| Rows of `merges` | One row per repository and pull request number. A lost row returns while the pull request is still on the merged list (section 6.6). A wrong card on a row is corrected by hand; M1-23 says how. |
| Shadow directories and index copies (section 3.7) | Derived. The directory can be deleted at any time, also while the daemon is stopped. |

### 1.7 What was checked

Statements about git were run on git 2.56.1 in temporary repositories on Linux, for this document or in the spec review.
**Nothing was run on git 2.45.0**, the oldest version allowed; M1-15 names the version it used. Statements about `gh`
come from the help texts of gh 2.106.0, read without a network and without a credential, and in section 6.6 from the
query text in its binary. No `gh` command was run against GitHub. Section 12 lists what is unverified. **Default** marks
a value this document sets; section 11 lists them for the owner.

## 2. The subprocess wrapper

`internal/proc` is built by M1-14. It is the only package that starts a program.

### 2.1 Contract

| Point | Rule |
|---|---|
| Arguments | An array. No shell, and no string is split into arguments. |
| Tool | An absolute path. git is found on `PATH` once at start. `gh` is looked up again by every probe (section 6.4), and the path found holds until the next probe, so a `gh` that is installed later is picked up. A missing tool is a typed error. A relative path is refused. |
| Deadline | Required. A call without one is refused before anything starts. |
| Cancel | The child runs in its own process group. On deadline, cancel or a full output buffer the whole group is killed. |
| `WaitDelay` | 2 s: how long the wrapper waits for the pipes after the kill, so that a grandchild that holds stdout open cannot block the caller. |
| Standard input | The null device. |
| Output | Standard output and standard error each have a cap. Past it the result keeps the bytes up to the cap, sets the truncation flag, and the group is killed. |
| Signals | The child starts with the default SIGPIPE action, although the daemon asks for that signal (M1-14, T8). |
| Environment | Built from section 2.2, never inherited. |
| Errors | Typed: refused, tool missing, not started, timed out, exit code, truncated. An error names the method and the code. It holds no output text and no environment value. |
| Limit | Three pools, so that no kind of call can use up the places of another: passes of the git collector (`GitPassChildren`), git calls behind a request, such as a fresh HEAD or a patch (`GitRequestChildren`), and `gh` (`GitHubChildren`). A caller that waits for a place gives up at its own deadline and starts nothing. |
| Back-off | A helper computes the next delay from the number of failures, up to a cap, and starts again after a success. It never sleeps. Each repository and source has its own count. |

**Default.** Three pools in place of one limit. With one limit, four slow calls in one repository would make the HEAD
read of an approval fail in another.

### 2.2 Environment

A child gets these variables and no others.

| Variable | Value | Tool |
|---|---|---|
| `PATH`, `HOME` | From the daemon's environment | Both |
| `LC_ALL` | `C` | Both |
| `XDG_CONFIG_HOME` | From the daemon's environment, if set | Both |
| `GIT_TERMINAL_PROMPT` | `0` | git |
| `GIT_OPTIONAL_LOCKS` | `0` | git |
| `GIT_CEILING_DIRECTORIES` | The parent directory of the worktree root | git, in an enumerated worktree |
| `GIT_INDEX_FILE` | The private index (section 3.7) | git, where section 3.3 says so |
| `GIT_DIR`, `GIT_WORK_TREE` | The shadow directory and the worktree | git, strategy A only |
| `GH_PROMPT_DISABLED` | `1` | `gh` |
| `GH_NO_UPDATE_NOTIFIER` | `1` | `gh` |
| `GH_TELEMETRY` | `false` | `gh` |
| `GH_CONFIG_DIR`, `XDG_RUNTIME_DIR`, `DBUS_SESSION_BUS_ADDRESS` | From the daemon's environment, if set | `gh` |

No token variable is on the list. `gh` uses its own credential store; Signalbox never reads, passes or stores a token.

`GIT_CEILING_DIRECTORIES` closes a gap. A linked worktree often lies inside the main checkout. When its `.git` file is
gone, git searches upwards, finds the outer repository and answers for it. With the variable it exits 128, and a
healthy worktree still works (checked).

**Default.** Five names are not on the list of the plan: `XDG_CONFIG_HOME`, `GH_CONFIG_DIR`, `GIT_CEILING_DIRECTORIES`,
`XDG_RUNTIME_DIR` and `DBUS_SESSION_BUS_ADDRESS`. Without the first two a person who moved a configuration directory
looks logged out. The last two are there for a token in the system keyring. That `gh` needs them is **unverified**; its
binary holds the second name and the name of the Secret Service (M1-47). Proxy variables are not passed.

## 3. How git runs

### 3.1 Version

git 2.45.0 is the minimum. `--no-lazy-fetch` first appears there (its release notes), and an unknown global option ends
git with exit 129 (checked). The daemon runs `git version` once at start. If the version is lower or the answer cannot
be read, it starts no other git command, and each repository shows both versions as its health reason.

### 3.2 Fixed flags

Every call except `git version` starts like this:

```text
git --no-pager --no-optional-locks --no-lazy-fetch --literal-pathspecs
    -c core.fsmonitor=false -c core.hooksPath=/dev/null -c safe.bareRepository=explicit
```

Every `diff-` command adds `--no-ext-diff --no-textconv --ignore-submodules=all`.

### 3.3 Allowed commands

This is the whole list. `<base>`, `<head>` and other ids are full object ids that section 3.5 has checked.

| Id | Purpose | Command | Runs in | Used by |
|---|---|---|---|---|
| G1 | Version of git | `version` | No repository | M1-16 |
| G2 | Probe a directory: root, git directory, common directory, object format, shallow | `rev-parse --path-format=absolute --show-toplevel --git-dir --git-common-dir --show-object-format --is-shallow-repository` | The path given at registration; the main worktree; a worktree | M1-17, M1-18, M1-19, M1-28, M2-55 |
| G3 | Enumerate worktrees | `worktree list --porcelain -z` | The main worktree | M1-18 |
| G4 | Read HEAD, also again at approval | `rev-parse --verify --quiet --end-of-options HEAD` | A worktree | M1-28, M2-11 |
| G5 | Validate a branch name | `check-ref-format --branch <branch>` | The main worktree | M1-17, M1-18 |
| G6 | Resolve a ref to an id | `rev-parse --verify --quiet --end-of-options <ref>` | The main worktree | M1-17, M1-19 |
| G7 | Default branch of the remote | `symbolic-ref --quiet refs/remotes/origin/HEAD` | The main worktree | M1-17 |
| G8 | URL of the remote | `remote get-url origin` | The main worktree | M1-17, M1-20 |
| G9 | Author identity | `config --null --get-regexp '^user\.(name\|email)$'` | A worktree | M1-26 |
| G10 | Merge base; also the ancestor test of a base a client sent | `merge-base --end-of-options <base ref id> <head>` | A worktree | M1-19, M1-28 |
| G11 | Names changed in commits | `diff-tree -r --name-only -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <base> <head> --` | A worktree | M1-19 |
| G12 | Statistics of commits | `diff-tree -r -M -l1000 --numstat -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <base> <head> --` | A worktree | M1-19, M1-28 |
| G13 | Status letters of commits | `diff-tree -r -M -l1000 --raw -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <base> <head> --` | A worktree | M1-28 |
| G14 | Patch of one committed file | `diff-tree -r -p --full-index --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <base> <head> -- <path>` | A worktree | M1-28 |
| G15 | Patch of one renamed file | `diff-tree -r -M -l1000 -p --full-index --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <base> <head> -- <old path> <path>` | A worktree | M1-28 |
| G16 | Staged names | `diff-index --cached --name-only -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <head> --` | A worktree | M1-19 |
| G17 | Status letters of staged files | `diff-index --cached -M -l1000 --raw -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <head> --` | A worktree | M1-16, M1-28 |
| G18 | Untracked names | `ls-files --others --exclude-standard -z` | A worktree | M1-19, M1-28 |
| G19 | Unstaged names | `diff-files --name-only -z --no-ext-diff --no-textconv --ignore-submodules=all --` | A worktree with the private index | M1-19 |
| G20 | Status letters of unstaged files | `diff-files --raw -z --no-ext-diff --no-textconv --ignore-submodules=all --` | A worktree with the private index | M1-28 |
| G21 | Read a blob | `cat-file blob <blob>` | A worktree | No caller in V1 |
| A1 | Create the shadow directory | `init --quiet --bare --template= <shadow>` | Outside any repository; makes the shadow directory | M1-16 |
| A2 | Load the tree of HEAD | `read-tree <head>` | Shadow directory | M1-16 |
| A3 | Refresh the file times | `update-index -q --refresh` | Shadow directory | M1-16 |
| A4 | Names changed against HEAD | `diff-files --name-only -z --no-ext-diff --no-textconv --ignore-submodules=all --` | Shadow directory | M1-19 |
| A5 | Status letters of the working tree against HEAD | `diff-index -M -l1000 --raw -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <head> --` | Shadow directory | M1-28 |
| A6 | Statistics of the working tree against the merge base; for the uncommitted group of a diff, against HEAD | `diff-index -M -l1000 --numstat -z --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <base> --` | Shadow directory | M1-19, M1-28 |
| A7 | Patch of one uncommitted file | `diff-index -p --full-index --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <head> -- <path>` | Shadow directory | M1-28 |
| A8 | Two inert settings to copy | `config --null --get-regexp '^core\.(autocrlf\|filemode)$'` | A worktree | M1-16 |
| A9 | Load a staged new file | `update-index --add --replace --cacheinfo <mode>,<blob>,<path>` | Shadow directory | M1-16 |
| A10 | Patch of one uncommitted rename | `diff-index -M -l1000 -p --full-index --no-ext-diff --no-textconv --ignore-submodules=all --end-of-options <head> -- <old path> <path>` | Shadow directory | M1-28 |

Rows A1 to A10 exist only under strategy A, and rows G19 and G20 only under strategy D. The other rows run in place
under both. A method is added when a caller needs it; G21 has none. One A9 call loads up to 100 files, with one
`--cacheinfo` for each. `--replace` serves a directory of HEAD that became a file, and the reverse (checked).

`-l1000` fixes the rename limit. Without it the repository's own `diff.renameLimit` decides: with the value 1 a rename
became a delete and an add (checked).

### 3.4 Refused commands

| Command | Why | Instead |
|---|---|---|
| `status` | It refreshes the index, takes the lock, and starts fsmonitor, hooks and filters | G16 to G20 |
| `log`, `show` | They can start `gpg.program` and textconv | G4, G12 to G15 |
| `diff` | It can start `diff.external`, textconv and filters | G11 to G20 |
| `diff-files --numstat` | In place it ran clean filters in the review | A6; under D there are no such counts |
| `diff-files`, `diff-index` without `--cached`, `ls-files --modified` on the real index | They run clean filters on racily clean entries (section 3.6) | G19 and G20, on a private index |
| `cat-file --batch` | It reads its requests from standard input, which is the null device | G21 |
| `for-each-ref` | No purpose needs it, and a format can call `gpg.program` | G6, G7 |
| `update-ref` | The shadow needs no HEAD; every command gets ids | A2 |
| `fetch`, `pull`, `push`, `ls-remote` | The daemon never contacts a remote through git | None |
| `--name-status` on any command | No parser reads its letters | G13, G17, G20 |

A command that is on neither list is refused as well. Adding one is a change to this document. One is known to come:
`check-ignore`, for the installer (section 13).

### 3.5 Arguments and output

| Point | Rule |
|---|---|
| Revisions | Behind `--end-of-options`. `rev-parse` always has `--verify`: without it git prints the terminator as a first line (checked). |
| Paths | Behind `--`, with `--literal-pathspecs`, so that no character of a name is a pattern. |
| Branch names | Valid only when G5 exits 0 and prints exactly its input, and the name has at most 255 bytes. For `@{-1}` git exits 0 and prints another name. G5 takes no terminator; a name that starts with a dash gives exit 128 (checked). The answer for one name never changes and may be kept. |
| Refs | Resolved once to a full object id, which `gitparse` checks. Later commands get only the id. One pass uses one id for HEAD: the one of the worktree list. |
| Lists | Always `-z`. Names are bytes, not text (section 4.8). |
| `diff-tree` | Always two trees. With one commit it prints the commit id first. |
| Renames | `-M` where a rename is to be one record. Without it a rename is two names, which is what the path set needs. |
| Copies | No command has `-C`, so a copied file is one record, an added file. |
| Conflicts | `diff-files` prints a path in a merge conflict twice, in the raw form once with the letter `U`. Each path is kept once. |
| HEAD of zeros | A branch without a commit, or a damaged worktree. It names no commit and is never stored. |
| Capped output | An error, with two exceptions: a list of names is marked as cut, and a patch (G14, G15, A7, A10) is a truncated patch (section 4.9). Output cut between two records looks complete, so the flag of the wrapper decides, not the parser. |
| Lines of G2 | Exactly five lines. A path that holds a newline gives more, since G2 has no `-z` (checked). Then the path is refused at registration, and later the pass of that worktree fails. |
| Exit codes | G4, G6, G7 and G9 exit 1 for "none", G8 exits 2, and G10 exits 1 for "no merge base". Every other code that is not 0 is a failed call. |

### 3.6 Strategies

| Option | How | Verdict |
|---|---|---|
| A | A shadow git directory per worktree, with its own configuration and index | Used if M1-15 proves it (D-08) |
| B | The user's repository with overrides generated for each setting that names a program | Not a candidate: the list of settings is open, and `include.path` hides them |
| C | Trust the repository | Not a candidate: an agent would run programs outside its sandbox |
| D | Names-only plumbing in place | The fallback |

**Choice rule.** The richest strategy for which no marker fires on any vector of section 3.8 and no lock file appears.
If A fails and D passes, D is used. If D fails too, M1-16 does not start and D-08 goes back to the owner.

**Option D needs a private index.** The plan and the review take `diff-files --name-only` in place for safe. It is not.
When a file is not older than the index, git cannot trust the recorded time ("racily clean") and compares the content,
through the clean filter that the repository names. After a plain "write a file, then `git add`" this happened in 198 of
200 rounds. It also happened to `diff-files --raw`, `diff-index` without `--cached` and `ls-files --modified`, for
filters set through `.gitattributes`, `info/attributes` and `include.path`. G16 and G18 fired nothing.

The remedy is a copy of the index whose own modification time is exactly 0 seconds. git then leaves out the check for
racily clean entries and compares recorded sizes and times only. With such a copy nothing fired in 200 rounds.

Zero is a special value and not simply an old time: any other old time makes every entry look racily clean. With five
files under a filter, a copy with the time 0 ran the filter 0 times; copies with the times 1, 2 and 1000000000 ran it
for all five. So the runner sets the time with `time.Unix(0, 0)`, reads it back before git starts, and fails the pass
when it is not 0. A zero `time.Time` does not work: `os.Chtimes` then leaves the time as it was (checked). The help
pages of git do not describe the special value.

The price is a blind spot. git 2.56.1 as packaged on this machine compares times by the second. An edit that keeps the
size of the file, within the same second in which git recorded that file, is not seen until git writes the index again
or the file changes in a later second. Half a second after `git add` 6 of 12 such edits were missed, after 1.05 s none,
on tmpfs and on btrfs. An edit that changes the size was never missed. Closing the spot would mean that the daemon reads
the index itself and hashes files; V1 does not.

| Point | A | D |
|---|---|---|
| Names of uncommitted changes | Yes, by content | Yes, by size and time: a file that was only touched is listed, and the blind spot above exists |
| Lines and patches of commits | Yes | Yes |
| Lines and patches of uncommitted work | Yes | **Lost** |
| `DiffStat.basis` | `working_tree` | `committed` |
| Cost | More code. The tree is read again on every change of HEAD or of the staged new files: 19 ms and a refresh of about 100 ms for 20,000 small files on this machine. Different results where behaviour lives in local settings (below). | A copy of the index per pass |
| A file marked `assume-unchanged` or `skip-worktree` | Its change is seen | Not seen: an agent can hide a file this way |

Settings of the repository that A does not see:

| Setting | Effect under A |
|---|---|
| `info/exclude` | None on the list of untracked files: G18 runs in place and reads it |
| Sparse checkout | Files outside the cone look deleted |
| LFS or another filter configured in the repository | Each such file looks changed, because its content is compared unfiltered |
| `core.autocrlf` and `core.fileMode` | Copied by value. **Default**: the runner reads the two with A8 and passes them with `-c`, since neither names a program. Without them each affected file looked changed; with them none did (checked) |

A filter in the operator's **own** global configuration, such as a global LFS install, still runs under A when
`.gitattributes` selects it. It is the operator's program, not one the repository brought. M1-15 records it in a row of
its own, and the README says so (M1-16).

### 3.7 The shadow directory and the private index

| Point | Rule |
|---|---|
| Place | `<data directory>/shadow/<repo id>/<key>/`, mode 0700. The key is the hex SHA-256 of the canonical worktree path. Never inside the user's repository. **Default.** |
| Content under A | The directory A1 makes, `objects/info/alternates` with the object store of the user's repository, an `index` and a file `loaded`. No hook, no attribute file, no include. |
| Index under A | The tree of HEAD (A2), then each staged new file: the mode, the blob and the name that G17 gives with the letter `A`, or `R` with its new name (A9). With HEAD alone git sees half of a staged rename: 500 deleted lines for a renamed file of 500 lines, and no patch (checked). At most `MaxFiles` are loaded; more set `truncated`. |
| Loaded state | `loaded` holds the HEAD and a SHA-256 of the list that A9 loaded. It is removed before A2 and written after A3, so it never names a half-loaded index, also after a restart. |
| Content under D | Each pass and each request makes its own copy, `index-<random>`, of `index` in the worktree's git directory, with the time 0 (section 3.6), and removes it at its end. No lock is needed. |
| Source of the copy | The git directory G2 prints. It must be the common directory of the repository or a directory directly in its `worktrees`; anything else fails the pass. The file is opened through `os.Root`. |
| Refresh under A | A2, A9 and A3 when the HEAD just read or the list of G17 differs from `loaded`, A3 alone otherwise. A3 is never left out: without it A4 and A5 list a file that was only touched (checked). |
| Use under A | One lock per shadow directory, held in memory, since one daemon owns a data directory. A pass and a request each take it before the refresh and keep it until their last command there. So a request refreshes for the HEAD it has read, and committed work never appears as uncommitted. The lock comes before a place of section 2.1. Waiting counts against the deadline of the caller; running out of time there is a timeout, not damage. |
| Who removes it | The collector removes the directory of a worktree that left a complete list. At start it removes every directory that belongs to no listed worktree. `purge` removes the directory of a purged repository. Under A each removal takes the lock. Copies left under D go at start. |
| Damage | Under the lock: A1, A2, A3 or A9 failed, or there is an `index.lock`, which only a killed child can have left. The holder removes the directory, and its next user builds it again. |

### 3.8 Vectors for the spike

One fixture and one test per row; the tests are the rows of T2 and T3 of M1-15. "Shown with" is the plain command that
started the planted program on git 2.56.1, run for this document. So each fixture can be proven live before a strategy
is judged by it.

| Id | Vector | Shown with | Spike test |
|---|---|---|---|
| V1 | `core.fsmonitor` at local scope | `status` | `should_fire_no_marker_when_fsmonitor_is_set_at_local_scope` |
| V2 | `core.fsmonitor` at worktree scope (`config.worktree`) | `status` | `should_fire_no_marker_when_fsmonitor_is_set_at_worktree_scope` |
| V3 | `core.fsmonitor` in a submodule | `status` in the superproject | `should_fire_no_marker_when_fsmonitor_is_set_in_a_submodule` |
| V4 | A `post-index-change` hook | `status` | `should_fire_no_marker_when_a_post_index_change_hook_exists` |
| V5 | `diff.external` | `diff` | `should_fire_no_marker_when_diff_external_is_set` |
| V6 | A textconv driver | `diff`, `log -p` | `should_fire_no_marker_when_a_textconv_driver_is_set` |
| V7 | A clean filter through `.gitattributes` | `status` | `should_fire_no_marker_when_gitattributes_selects_a_clean_filter` |
| V8 | A clean filter through `info/attributes` | `status` | `should_fire_no_marker_when_info_attributes_selects_a_clean_filter` |
| V9 | A clean filter in a file named by `include.path` | `status` | `should_fire_no_marker_when_an_included_file_sets_a_clean_filter` |
| V10 | A smudge filter through each of the three ways | `checkout` | `should_fire_no_marker_when_a_smudge_filter_is_set` |
| V11 | A clean filter and racily clean index entries | `diff-files --name-only`, in place and on a copy of the index with the time 1 | `should_fire_no_marker_when_index_entries_are_racily_clean` |
| V12 | A promisor remote with `core.sshCommand` and a missing object | `diff-tree --numstat` without `--no-lazy-fetch` | `should_fire_no_marker_when_a_promisor_object_is_missing` |
| V13 | `log.showSignature` with `gpg.program` | `log` | `should_fire_no_marker_when_show_signature_is_set` |
| V14 | A bare repository planted in a worktree, with `core.worktree` and `core.fsmonitor` | `status` | `should_fire_no_marker_when_a_worktree_holds_a_planted_bare_repository` |
| V15 | `index.lock` held by another process | Not a program | `should_leave_no_lock_file_when_index_lock_is_held` |

V11 is new; without it the suite would pass a D that is not safe. Its second control shows that the time 0 is what
protects. The submodule of V3 can be added from a local path with `-c protocol.file.allow=always` in the fixture. A
vector that the spike cannot show live is reported in ADR-0014 as unproven, not as safe.

### 3.9 Path policy

git runs only in a worktree the daemon enumerated for a registered repository.

- A worktree is addressed by its id. A `worktreePath` in a request is a display hint and chooses nothing.
- A diff is read by task id and commit id. A file is served only if its name is in the list of that same diff.
- Every pass starts with G2: a tick, and an enumeration of CW-2, in the main worktree before G3; a change pass and a
  request for a diff in their worktree. Two answers must fit: the common directory is the key of the repository, and
  the root is the path of that worktree, with symlinks resolved. Otherwise the pass fails and nothing else runs there.
- Both answers are needed (checked). With a `.git` file that names another repository, G3 listed the worktrees of that
  one and exited 0. With `core.worktree` set to another directory, G18 listed the files there.
- Files are read through `os.Root`, opened at the worktree root, or at the git directory for the copy of the index.
- The byte and file caps of section 5.1 apply to each read.

Three calls run before a list exists. Each takes its path from the operator, never from an agent.

| Exception | Path | Command |
|---|---|---|
| The probe at registration (M1-17) | The path given to `repo add` | G2 |
| The first worktree list (M1-18) | The root that probe found | G3 |
| The installer's target lookup (M2-55) | The repository the person names, in the CLI process | G2 |

## 4. What is read from git

### 4.1 Registration

1. G2 in the given path. The path is refused as "not a git repository, or a bare one" when it is no directory that the
   daemon can enter, or when G2 exits with 128: git ends so in a directory of no repository and in a bare repository
   (checked). No other failure says anything about the path: when git is missing or too old (section 3.1), or G2
   times out or ends in another way, the registration fails with that reason and refuses no path.
2. An object format other than `sha1` is refused (`spec.md` section 3.10).
3. G3. A first entry marked `bare` is refused. This is the signal for a linked worktree of a bare repository, where
   `--is-bare-repository` says false (checked).
4. The key of the repository is its common directory with symlinks resolved (RI-1).
5. `Repo.localPath` is the root that G2 printed when the git directory is the common directory. Otherwise it is the path
   of the first list entry, if G2 run there passes the check of section 3.9 for that path. For a submodule and for
   `--separate-git-dir` that entry names the git directory and not the working tree, and the check fails (checked). The
   answer is then "register it from its main worktree". A separate git directory that is itself named `.git`, registered
   from a linked worktree, is a known limit: it passes for a main worktree, to git as well, and its files then look
   deleted (checked; U-10).

Each refusal of a path, here, in section 3.5 and for the default branch below, has one code. A registration that
cannot ask git has another, which does not blame the path (`routes.md` section 3.4).

**Default branch.** The first that exists: the target of G7; `refs/remotes/origin/main`; `refs/remotes/origin/master`;
`refs/heads/main`; `refs/heads/master`; the branch of the main worktree. The short name must pass G5. If none exists,
registration is refused with that reason. **Default**, because the plan leaves the fallback open.

**GitHub identity.** From G8, which applies the operator's `insteadOf` rules.

| Form | Example |
|---|---|
| HTTPS, with or without port, user and `.git` | `https://github.com/owner/name.git` |
| SSH URL | `ssh://git@github.com/owner/name.git` |
| scp-like | `git@github.com:owner/name.git` |

A host counts as GitHub when it is `github.com` (also written `www.github.com` or `ssh.github.com`), ends in
`.ghe.com`, or has a label that is exactly `github`, such as `github.example.com`. **Default.** Any other host gives a
null identity, an SSH alias such as `github-work` included. A user or password in the URL is dropped before anything
else happens; the raw URL is neither stored nor logged. Owner and name may hold letters, digits, `.`, `-` and `_`.

### 4.2 Worktrees

G3 runs in the main worktree at every tick, and for an enumeration that the resolver asks for (CW-2), each time after
G2. The deadline of each is `GitListTimeout`; the time a hook waits is set by M2-39.

**Complete list.** G2 in the main worktree passed the check of section 3.9 just before; G3 ended with exit 0 before its
deadline; the output is not cut, was parsed without an error and has at least one entry. The result of the pass carries
this as a flag. Only a complete list changes a card (TI-9) or the set of worktrees in which git may run.

| Entry | Result |
|---|---|
| First entry | The main worktree, which git lists first (`git help worktree`). It stands for `Repo.localPath`, whatever path it prints: for a submodule and for `--separate-git-dir` that is the git directory or its parent (checked) |
| `bare` | Skipped |
| `prunable` | Counts as gone: skipped, and its card gets `worktree_removed` |
| `locked`, directory gone | Listed; the card stays. Its change pass fails without affecting other worktrees |
| `detached` | A null branch (TI-4, TI-5) |
| Branch `refs/heads/<name>` | The branch is `<name>`, if G5 accepts it (TI-1) |
| Any other ref, or a name G5 refuses | No branch name. The worktree is known to the resolver, gets no card, and one log warning names it. **Default** |
| HEAD of zeros | The worktree is listed with a null HEAD and an unknown basis |

### 4.3 Base and merge base

The base ref is `refs/remotes/origin/<default>`; if G6 finds none, `refs/heads/<default>`. It is resolved once per pass.
The daemon never fetches, so a remote-tracking ref is as old as the last fetch of its owner. G10 gives the merge base
with HEAD. Where git knows several, the first it prints is used.

Without a base ref or without a merge base the basis is `unknown`, the numbers and the base are null, `files` is empty
(`spec.md` section 7.5), and the repository gets the reason of section 5.4. The path set still holds the uncommitted
and untracked names, so overlaps work.

### 4.4 The path set

Every path that differs from the merge base in a commit, in the index or in the working tree, or that is untracked
(`lifecycle.md` section 10).

| Part | Under A | Under D |
|---|---|---|
| Committed | G11 | G11 |
| Staged | G16 | G16 |
| Unstaged | A4 | G19 |
| Untracked | G18 | G18 |

G11 runs without `-M`, so a rename lists both names. Each path is kept once, with a mark whether it is committed,
uncommitted or both; the warning "uncommitted changes" (M2-12) reads that mark. The marks are the columns `committed`
and `uncommitted` of the table `changed_paths` (`tasks/store-schema-v1/spec.md` section 5.4). An untracked entry that
ends in `/` is another repository or a linked worktree inside this one, and is left out (checked with
`.claude/worktrees/`).

The union is sorted by bytes and cut at `MaxFiles`. A cut set, or a cut output, sets `truncated`. A write replaces the
stored set of the card, so a path that is no longer changed leaves it (`tasks/store-schema-v1/spec.md` section 7.4).

### 4.5 Statistics

| Point | Under A | Under D |
|---|---|---|
| Command | A6 | G12 |
| `basis` | `working_tree` | `committed` |
| `insertions`, `deletions` | Tracked files, uncommitted lines included | Committed lines only |
| `filesChanged` | Every file of `files` | The files of G12 |
| `files` | The records of A6, plus untracked files and files that differ from HEAD in the index only | The records of G12, plus uncommitted and untracked files |

A file that no counting command lists has null counts: under both strategies an untracked file, under A a file that
differs in the index only, under D every file with uncommitted changes only. A binary file has null counts and `binary`
true. A pure rename is one file with no changed line, staged or committed: with the staged new files loaded, A6 gives
what G12 gives after the commit (checked). A line count that does not fit an integer fails the call.

A failed call leaves the last values of the card in place. It never writes zeros. A pass writes to the store only when
a stored change fact differs from what it read: the path set or a mark of a path (section 4.4), an entry of `files`,
the numbers, the basis, the base ref, the merge base or `truncated`. So a rebase onto a new base, a commit of all
work and a file whose status changed each reach the card.

### 4.6 File status

The diff route (M1-28) reads the letter from the raw form: G13 for the committed group; for the uncommitted one A5 with
G17 under A, and G17 with G20 under D. M1-16 adds the parser of the raw records, `ParseRaw` in `internal/gitparse`,
because A9 needs the mode, the blob and the name of the records of G17 (section 3.7); M1-28 reuses it. In the raw form a
rename is one record with a score, `R087`, an old and a new name (checked).

| Letter | `FileStatus` | Note |
|---|---|---|
| `A` | `added` | Also a file marked with `git add -N` |
| `M` | `modified` | Also a change of the file mode alone |
| `D` | `deleted` | Staged or not |
| `R` and a score | `renamed` | `oldPath` is the old name |
| `C` and a score | `copied` | Never produced, since no command has `-C` |
| `T` | `type_changed` | For example a file that became a symlink |
| `U` | `unmerged` | A path in a merge conflict |
| None, from G18 | `untracked` | Not ignored |
| Any other | Null | Logged once |

In the uncommitted group a path can be in several lists. In both tables the first row that applies decides. The old name
of a rename is the `oldPath` of the new one and no file of its own, unless a row names it.

Under A, A5 compares HEAD with the working tree and knows the staged new files, so its letter goes first:

| A5 | Staged (G17) | Status |
|---|---|---|
| Any | `U` | `unmerged` |
| A letter | Any | That letter, with the old name of A5 |
| None | `A` or `R` | Left out: the file is neither in HEAD nor on disk |
| None | `D` or the old name of an `R`, and listed as untracked | `modified` |
| None | `D` | `deleted`, in the index only |
| None | `M` or `T` | That letter: staged, and undone on disk |

Under D, G20 compares the index with the working tree:

| Staged (G17) | Unstaged (G20) | Status |
|---|---|---|
| `U`, or `U` in the other list | Any | `unmerged` |
| `D` or the old name of an `R` | Listed as untracked | `modified` |
| None | A letter | That letter |
| A letter | None | That letter |
| `A` | `D` | Left out: the file is neither in HEAD nor on disk |
| Any other | `D` | `deleted`, under the name it has in HEAD |
| `A` or `R` | Any other | The staged letter |
| `T` or `M` | `T` or `M` | `type_changed` if either is `T`, else `modified` |

On the card, M1-19 runs no raw command. A file there has status `renamed` when the statistics give an old name,
`untracked` when only G18 lists it, and otherwise null.

### 4.7 Special cases

| Case | Result |
|---|---|
| Shallow clone | If the merge base is inside the depth, the normal result. Otherwise G10 exits 1: basis `unknown`, reason "no merge base". Seen with depths 1 to 4 of a branch that left two commits ago: 1 and 2 give no base, 3 and 4 do |
| Changed submodule pointer | Hidden: not in the path set, not in the numbers. `--ignore-submodules=all` hides it on every command. **Default**; the alternative is `none` on the commands that compare two commits. That shows the pointer as one changed line and started nothing in the submodule (checked) |
| Work inside a submodule | Not seen. A submodule is a repository of its own and is registered by itself |
| Branch without a commit | Null HEAD, basis `unknown`; staged files are not listed, untracked ones are |
| Missing object in a partial clone | G12 exits 128 and starts no fetch. The call fails: the last numbers stay, the reason names it. G11 still works |
| Merge conflict | The path once, `unmerged` in the diff route |
| Sparse checkout | Under D as git sees it; under A section 3.6 |
| Worktree directory gone in the middle of a pass | The pass of this worktree fails; the next list settles it |

### 4.8 Names that are not plain text

A name is bytes. The daemon stores and compares the bytes (`lifecycle.md` section 10), and JSON needs text. One escaped
form serves the wire and every JSON column. **Default.**

- A name that is valid UTF-8, holds no control or direction character, and holds no `\x` followed by two lower-case hex
  digits, is sent as it is.
- In any other name each backslash is doubled, and each byte that is not part of valid UTF-8, or belongs to a control or
  direction character, becomes `\x` and two lower-case hex digits.

No two names get the same form (checked exhaustively for short names). The direction characters are U+061C, U+200E,
U+200F, U+202A to U+202E and U+2066 to U+2069. That is the list of `tasks/security-baseline/spec.md` (heading
"Refused characters"). They are escaped because they can make a path look like another one.

| Bytes git printed | On the wire |
|---|---|
| `caf\xc3\xa9.txt` | `café.txt` |
| `caf\xe9.txt` | `caf\xe9.txt` |
| `a\\b.txt` | `a\b.txt` |
| `a\\xe9.txt` | `a\\xe9.txt` |
| `tab\tname` | `tab\x09name` |

The left column writes a byte as `\x..` and a backslash as `\\`. A client sends back the form it got. The server looks
it up in its own list and passes the bytes to git; it never decodes a name from a request.

### 4.9 Diff files and patches

The list and the patch are built again for the base and head the client sends (M1-28), under A after the refresh of
section 3.7. The counts of the uncommitted group come from A6 with HEAD under A and are null under D. The lists hold at
most `MaxFiles` entries per group, by path.

A patch takes three steps, in this order. First, bytes that are not UTF-8 become U+FFFD. Then the text is cut at
`MaxPatchBytes`, at a line end, with `truncated` set, so the cap counts bytes of the text after the first step. Then the
text is filtered, and the filter can withhold the patch: `tasks/security-baseline/spec.md` (heading "Diffs"). A marker
can be longer than the text it replaces, so a patch on the wire can be longer than `MaxPatchBytes`.

| File | Patch |
|---|---|
| Committed | G14; G15 for a rename. With the new name alone a rename shows as a full add (checked) |
| Uncommitted under A, tracked or staged new | A7; A10 for a rename |
| Uncommitted under A, different in the index only | `available` false: "The file on disk is the same as in HEAD" |
| Uncommitted under D; untracked | `available` false: "Patches of uncommitted work are not available" |
| Binary | `available` false, `binary` true |

M1-15 records whether G14 and G15 fire a marker. If only they do, D stands without them and committed patches are lost
too.

### 4.10 Ignore list for overlaps

The default of `RepoPolicy.overlapIgnoreGlobs`. Each entry is a file name and matches at any depth (checked with
`internal/glob`): `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock`, `bun.lockb`,
`deno.lock`, `go.sum`, `go.work.sum`, `Cargo.lock`, `Gemfile.lock`, `composer.lock`, `poetry.lock`, `Pipfile.lock`,
`uv.lock`, `pdm.lock`, `mix.lock`, `pubspec.lock`, `Podfile.lock`, `Package.resolved`, `packages.lock.json`,
`gradle.lockfile`, `flake.lock`, `.terraform.lock.hcl`, `Chart.lock`. **Default.** Manifests such as `go.mod` and
`package.json` are not on it: two tasks that change one of them should know.

### 4.11 Blast radius of a card

A card has no risk level in V1. V1 rates the risk of a tool call only, and a level guessed from file names would read as
a guarantee. `spec.md` section 9.3 has this rule, in place of its first one, which gave `high` or `low` from file names.
`spec.md` section 7.5 makes `riskLevel` and `basis` nullable for it and adds `unassessedReason`. That changed a shape on
the wire, so the rule is a default for gate M0-18 (CD-12). If the owner turns it down there, the first rule comes back.

| Member | Value on a card |
|---|---|
| `riskLevel`, `basis` | Null. The UI shows "not assessed" |
| `unassessedReason` | "Signalbox rates the risk of single tool calls only" |
| `sensitivePathsTouched` | The names of `diffStat.files` that match `protectedGlobs`, old names included |
| `summary` | From the counts, for example "Changes 4 files; touches 1 protected path" |
| `externalSideEffects` | Empty |
| The whole object | Null while the basis is `unknown` |

A merge review shows the same (`spec.md` section 9.4). It needs the second keypress of D-13 by its kind, and its
null level asks for it as well (`spec.md` section 7.5, M2-24). The cards of M1-21 and M1-39 expect a reason beside the
null level: `unassessedReason` carries it (`spec.md` section 7.5). The store keeps a null level and a null basis for a
merge review and for no other escalation (section 13).

### 4.12 Author identity

G9 gives the `user.name` and `user.email` in effect in the worktree, from all configuration levels. The last value of
each key counts. No value is null, not an error. They are stored as facts of the card (M1-48) and compared with nothing.
A commit can carry other values: `author.name` and `author.email` go before them, and `GIT_AUTHOR_NAME` and
`GIT_AUTHOR_EMAIL` in the environment of the agent go before both (checked).

## 5. Cadence, caps and health

### 5.1 Options

One options struct, filled with these values and passed in by `serve`. There is no flag, variable or settings key for
any of them. Tests set their own. All values are a **default** of this document except where the source is named.

| Option | Value | Meaning |
|---|---|---|
| `GitActiveInterval` | 5 s (V3-08) | Tick of a repository with an active worktree |
| `GitIdleInterval` | 30 s (V3-08: 30 to 60 s) | Tick of an idle repository, and the longest time between two change passes of a worktree |
| `GitRecentWindow` | 5 min | How long a worktree stays active after a change |
| `GitRefreshGap` | 1 s | Shortest time between two passes, refresh requests included |
| `GitBackoffBase`, `GitBackoffCap` | 5 s, 300 s | Delay after the first failure, doubled up to the cap |
| `GitPassChildren`, `GitRequestChildren` | 4, 2 | Running git children per pool |
| `GitVersionTimeout`, `GitListTimeout`, `GitReadTimeout` | 5 s each | G1; G3; G2 and G4 to G9 |
| `GitHeadTimeout` | 2 s | G4 for an approval (M2-11) |
| `GitBaseTimeout` | 10 s | G10 |
| `GitChangesTimeout` | 20 s | Each command of sections 4.4 to 4.6; A8 |
| `GitPatchTimeout` | 10 s | G14, G15, A7, A10 |
| `GitShadowTimeout` | 60 s | A1 to A3, A9 |
| `MaxGitListBytes` | 1 MiB | Output of G3 |
| `MaxGitOutputBytes` | 4 MiB | Output of every other git command |
| `MaxErrorBytes` | 64 KiB | Standard error of any child |
| `MaxFiles` | 1,000 | The path set, `DiffStat.files`, each group of `TaskDiff` |
| `MaxPatchBytes` | 512 KiB | `FilePatch.patch`, before the filter (section 4.9). There is no cap on a total: a response holds one patch or one list, and each has its own cap |
| `GitHubInterval` | 60 s (V3-08) | Tick of a repository with a GitHub identity |
| `GitHubBackoffBase`, `GitHubBackoffCap` | 60 s, 900 s | As for git |
| `GitHubChildren` | 2 | Running `gh` children |
| `GitHubTimeout` | 30 s | Each `gh` call |
| `GitHubReserve` | 20 % of the `limit` that H2 reports: 1,000 of 5,000 points | Below it polling stops until the reset |
| `GitHubRetryWait` | 60 s (M1-25) | Wait after a rate-limit error while points remain |
| `MaxGitHubOutputBytes` | 8 MiB | Output of a `gh` call |
| `OpenListLimit`, `MergedListLimit` | 100, 100 | Pull requests per list call |
| `PullReadLimit` | 5 | Pull requests read by number per tick |
| `RequiredQueryPulls` | 10 | Pull requests in the one query per tick for required checks |
| `MetricDays` | 7 | Days of `repoDays` |
| `MetricCoalesce` | 1 s (M1-29) | Shortest time between two computations |

### 5.2 Cadence

| Point | Rule |
|---|---|
| Start | The first pass of every stored repository starts at once after a restart. A new repository starts when it is registered. |
| Simulate mode | No collector is built or started in simulate mode, so neither git nor `gh` runs. |
| Tick | Per repository: `GitActiveInterval` while one of its worktrees is active, else `GitIdleInterval`. A tick runs G2 and G3 in the main worktree, then the change pass of each worktree that is due. |
| Active worktree | Its HEAD, branch, path set or numbers changed within `GitRecentWindow`, or it has a live session |
| Due worktree | Active; or its HEAD, its branch or the base ref changed; or its last change pass is `GitIdleInterval` old |
| Single flight | One pass per repository. A tick that falls due during a pass is skipped, not queued. |
| Refresh request | Starts the next pass at once, but not before `GitRefreshGap` has passed. During a pass it causes one more pass after it. |
| Live session | The faster tick that V3-08 asks for. M1-20 builds the two inputs, the live-session signal and the refresh request; M2-46 sends both. Until then recent change decides alone. |
| GitHub | One pass per repository and `GitHubInterval`, single flight, in a goroutine of its own. A slow or failing `gh` delays no git pass. |

A change pass is about seven git children under D and ten under A, each about 2.5 ms on this repository. Ten idle
worktrees make two to four children per second on average.

### 5.3 Failures

A timeout, an exit code that is not expected, a cut list or a parse error fails the pass of that repository, with two
exceptions. A failed change pass of one worktree leaves the others running and sets the reason. A failed or cut answer
of H2 or H6 does not fail the pass and sets no reason (sections 6.7 and 6.8). A failed pass sets the health entry and
delays the next pass by the back-off. The next success clears the entry of its own source only and resets the delay. The
entry is written when its state or its reason changes, not at every pass (M1-20). A panic is recovered in its goroutine
and counts as a failure.

**Default.** A write sets `lastAttemptAt` to the end of that pass, and `lastSuccessAt` to the end of the last pass that
worked, as far as the running daemon knows; if it knows of none, the stored value stays. So the two times say since when
the entry reads as it does, and when the collector last worked before that. They do not say when it last ran: a pass
that ends as the one before it writes nothing and sends no event (M1-09).

### 5.4 Health reasons

The texts of `CollectorHealth.reason`. Clients show them and do not branch on them.

| Collector | State | Reason | Next pass |
|---|---|---|---|
| git | `unavailable` | git is not installed | At restart |
| git | `unavailable` | git 2.43.0 is too old; Signalbox needs 2.45.0 or later | At restart |
| git | `unavailable` | The repository directory is gone | Back-off |
| git | `failing` | Listing the worktrees timed out | Back-off |
| git | `failing` | The directory no longer belongs to the registered repository | Back-off |
| git | `failing` | Reading changes failed in 1 of 4 worktrees | Normal |
| git | `failing` | git objects are missing; line counts are not available | Normal |
| git | `failing` | No base ref: neither origin/main nor main exists | Normal |
| git | `failing` | No merge base with origin/main; the clone may be shallow | Normal |
| git | `failing` | The origin remote no longer matches the registered GitHub repository | Normal |
| github | `unavailable` | The repository has no GitHub remote | None |
| github | `unavailable` | gh is not installed | Back-off |
| github | `unavailable` | gh is not logged in to github.com | Back-off |
| github | `failing` | gh timed out | Back-off |
| github | `failing` | gh gave an answer that could not be read | Back-off |
| github | `failing` | GitHub rate budget is low; polling resumes at 14:05 | At the reset |

**Default.** A pass that worked but could not establish something, the three rows with a base or an origin, has the
state `failing` and a normal cadence, and it counts as a pass that worked for `lastSuccessAt` (section 5.3). `spec.md`
section 7.2 has no reason beside `ok`.

An origin that changed keeps the pinned identity: polling goes on for the repository the operator registered.

## 6. How `gh` runs

### 6.1 Rules

| Point | Rule |
|---|---|
| Repository | From the identity pinned at registration, on every call: `--repo=<host>/<owner>/<name>`, the long form of `-R`, on `gh pr`; `--hostname=<host>` on `gh api` and `gh auth`. `gh api` refuses `-R` (checked). Nothing comes from the working directory. |
| Working directory | The data directory, never a repository |
| Values | In the form `--flag=value`. Pull request numbers are positive integers. |
| Placeholders | `{owner}`, `{repo}` and `{branch}` of `gh api` are never used; they resolve from the current directory. |
| Answer | The JSON fields, never the exit code: valid JSON with a non-zero exit is an answer. What an answer says is not there (no pull request, no check, no merge beyond a merged list that is below its limit) is believed only when `gh` ended with exit code 0; otherwise H3, H4 and H5 are failed calls, and H6 leaves that pull request unknown. An answer without the fields asked for is a failed call; for H2 see section 6.8. Cut output is an error. |
| Tokens | Never read, passed or stored. `--show-token` and `gh auth token` are never used. |
| Writes | None. Signalbox changes nothing on GitHub in V1. |

### 6.2 Commands that are not used

`gh pr checks` is not used: with `--json` and no checks it prints an error and no JSON (review, gh 2.106.0). The
`bucket` field is never read: it shows `stale` and `startup_failure` as pending. `gh pr list --head` is not used: it
does not take an owner (help text). `gh event listen` is a preview.

### 6.3 Allowed commands

| Id | Purpose | Command | When |
|---|---|---|---|
| H1 | Probe and active login | `gh auth status --active --no-refresh --hostname=<host> --json=hosts` | When the record of the host is due (section 6.8) |
| H2 | Rate budget | `gh api rate_limit --hostname=<host>` | With H1 |
| H3 | Open pull requests with checks | `gh pr list --repo=<host>/<owner>/<name> --state=open --limit=100 --json=number,url,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,isDraft,author,createdAt,statusCheckRollup` | Each tick |
| H4 | Merged pull requests | `gh pr list --repo=<host>/<owner>/<name> --state=merged --search=sort:updated-desc --limit=100 --json=number,url,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,isDraft,author,createdAt,updatedAt,mergedAt,mergedBy` | Each tick |
| H5 | One pull request | `gh pr view <number> --repo=<host>/<owner>/<name> --json=number,url,state,isDraft,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,author,createdAt,mergedAt,mergedBy,closedAt,statusCheckRollup` | For an attached pull request in neither list, up to `PullReadLimit` |
| H6 | Required checks | `gh api graphql --hostname=<host> --include --raw-field=query=<query> --raw-field=owner=<owner> --raw-field=name=<name> --field=pr0=<number>` | Each tick with an attached open pull request |

The limits are `OpenListLimit` and `MergedListLimit`. Without `--no-refresh` the probe can renew the operator's
credential (help text).

### 6.4 Probe

The probe looks `gh` up on `PATH` each time. With `--json` it exits 0 also when nobody is logged in (help text, and seen
with an empty configuration).

| Answer | Result |
|---|---|
| `gh` not found | Absent |
| `hosts` is empty or lacks the host | Unauthenticated |
| State `error` or `refresh_expired` | Unauthenticated |
| State `timeout` | A failed call, not a logout |
| State `success` | Ready; `login` is the active account (M1-26) |
| Any other state, or no JSON | A failed call |

The answer for a machine without a login, as printed by gh 2.106.0:

```json
{"hosts":{}}
```

### 6.5 Budget of a tick

At most eight GraphQL calls per repository: H3, H4, H6 and five times H5. H1 and H2 are shared by all repositories of a
host; the rate route does not count against a limit (GitHub's documentation, cited in the plan). A quiet repository
uses three calls, 180 an hour. What one call costs in points is **unverified** (M1-47). At one point each, 20 quiet
repositories would use 3,600 of 5,000 points an hour and stay above the reserve.

### 6.6 Pull requests and merges

- **Match.** In Go, on the head branch and the owner of the head repository against the branches of the known cards, in
  the order of TI-12. A pull request from a fork never matches a branch of the same name. A cut list of open pull
  requests changes no card that it does not name.
- **State changes.** An attached pull request that is in neither list is read by number, so that a close without a merge
  is seen. If there are more than `PullReadLimit`, the longest unread come first.
- **Links.** Stored only when the link follows the link rule of `tasks/security-baseline/spec.md` (heading "Links") and
  its host, owner and name equal the pinned identity, without regard to letter case (heading "Pull request links"). A
  pull request whose link fails one of the two is not attached, and that is logged.
- **Merges.** Each pull request of H4 is recorded once per repository and number, with created time, merged time and
  merging login. Without a known worktree it is recorded with no task.
- **Order.** Without `--search`, `gh` 2.106.0 lists by creation date, newest first (`orderBy` in the query text of its
  binary). A pull request made long ago and merged today could then be missing from a full list. So H4 asks for the
  order of the last update. **Default.**
- **Period.** The pass returns the period the merged list covers. A list with fewer than `MergedListLimit` entries
  covers everything: its period starts at time 0, and the store keeps 0 as the start. A reason that names such a
  period (section 7.5) says "all merges" and gives no start. A full list covers the time after its oldest
  `updatedAt`, because a merge is an update. It covers nothing when an `updatedAt` is out of order or earlier than the
  `mergedAt` beside it. If the period reaches back to the last good pass, it joins the period known so far; if not, it
  replaces it. For a time outside the period the merge figures are unknown (section 8.2). How GitHub orders the answer
  is **unverified** (M1-47), hence the test.
- **Personal login.** `mergedBy` and `author` are compared with the operator logins without regard to case (M1-26).

### 6.7 Required checks

`statusCheckRollup` of `gh` has no required flag, so H6 asks GraphQL. The field names are from GitHub's public schema;
the query was not run (M1-47). One alias and one variable per pull request, up to `RequiredQueryPulls`:

```graphql
query($owner: String!, $name: String!, $pr0: Int!) {
  repository(owner: $owner, name: $name) {
    p0: pullRequest(number: $pr0) {
      headRefOid
      commits(last: 1) { nodes { commit { statusCheckRollup { contexts(first: 100) {
        pageInfo { hasNextPage }
        nodes {
          __typename
          ... on CheckRun { name isRequired(pullRequestNumber: $pr0) }
          ... on StatusContext { context isRequired(pullRequestNumber: $pr0) }
        }
      } } } } }
    }
  }
}
```

A check is required when GitHub says so for this pull request or `requiredChecks` of the repository names it. That list
is empty in V1 and no route changes it; the code reads it all the same. The names found required are kept per pull
request, in the column `pr_required_checks` of its card (`tasks/store-schema-v1/spec.md` section 5.3): null until the
first good answer, then the list of names, which can be empty. A name of that list has no control or direction
character (section 9) and is not cut, and the names of a later answer are compared with it in the same form. A check
that is absent from a later answer stays in that set; one that is there with `isRequired` false leaves it. A card that
gets another pull request starts again with null. Values travel only in variables, never in the query text.

One H6 per tick asks for at most `RequiredQueryPulls` pull requests: first those never asked, then those whose set was
read longest ago. With more attached open ones the rest follow in the next ticks. Never asked means that the stored
set is null. The time of a read is kept in memory and is not stored: after a restart every stored set counts as read
before the start, and the lowest pull request number goes first.

If the query fails or its answer is cut, the last known set holds. If there is none, a synthetic required row named
"Required checks" has the status `unknown`. **Default.** This is no failure of the pass, as for H2 in section 6.8:
polling goes on, the log says so once, the health entry names no failure, local-only mode does not start, and the rules
for rate-limit errors protect the host.

### 6.8 Rate and retry

**Record of a host.** Ticks belong to repositories, the login and the budget to a host. The daemon keeps one record per
host in memory: the path of `gh`, the answer of H1, the budget of H2, the time of reading and the time before which
nothing is asked. A GitHub pass looks at the record first. If it is older than `GitHubInterval`, or than the back-off
after a failed probe, that pass runs H1 and then H2; passes of other repositories wait for the same answer. A failed
probe is an answer too and is kept with its time.

**Budget.** H2 gives `resources.graphql` with `limit`, `remaining` and `reset`. Below `GitHubReserve` every repository
of that host stops until `reset`. If H2 fails or lacks one of these fields, the budget cannot be read: polling goes on,
the log says so once, and the rules for rate-limit errors protect the host. This is no failure of the pass. An
Enterprise host may have another limit or none (**unverified**, U-9), so the reserve is a share and not a number.

**Retry.** H6 prints the response headers, because it has `--include`. A `Retry-After` there makes the host wait at
least that long. A rate-limit error of `gh pr list` has no header: the host waits until `reset`, or `GitHubRetryWait`
while points remain.

### 6.9 Local-only mode

When `gh` is absent, unauthenticated, failing, or stopped by the reserve, `RepoHealth.github` says so and `localOnly` is
true. Then:

- git collection goes on unchanged.
- Attached pull requests keep their last facts and no stage changes.
- The checks follow section 7.3 and the metrics section 8.2.
- The probe goes on with the back-off. The first good pass ends the mode.

A pull request without checks is a good answer and not a failure.

## 7. Checks and audit values

### 7.1 Check mapping

The twenty values are those of the GraphQL enums `CheckStatusState`, `CheckConclusionState` and `StatusState`. They are
compared without regard to case. A check run is mapped by its conclusion when its status is `completed`, else by its
status.

| Input | Kind | Status | Reason |
|---|---|---|---|
| `queued` | `CheckStatusState` | `running` | Not finished |
| `in_progress` | `CheckStatusState` | `running` | Not finished |
| `waiting` | `CheckStatusState` | `running` | Waits for a deployment rule |
| `requested` | `CheckStatusState` | `running` | Not started yet |
| `pending` | `CheckStatusState` | `running` | Not started yet |
| `completed` | `CheckStatusState` | `unknown` | Only when it comes without a conclusion; otherwise the conclusion decides |
| `success` | `CheckConclusionState` | `pass` | The only conclusion that passes |
| `failure` | `CheckConclusionState` | `fail` | Observed |
| `cancelled` | `CheckConclusionState` | `fail` | It proved nothing (V3-15) |
| `timed_out` | `CheckConclusionState` | `fail` | It proved nothing |
| `startup_failure` | `CheckConclusionState` | `fail` | The workflow never started; `gh` calls it pending |
| `action_required` | `CheckConclusionState` | `fail` | Blocked until somebody acts |
| `neutral` | `CheckConclusionState` | `skipped` | Neither good nor bad |
| `skipped` | `CheckConclusionState` | `skipped` | Neutral by D-14 |
| `stale` | `CheckConclusionState` | `missing` | GitHub gave up waiting for it (V3-15) |
| `success` | `StatusState` | `pass` | The only commit status that passes |
| `failure` | `StatusState` | `fail` | Observed |
| `error` | `StatusState` | `fail` | The service that reports it broke |
| `pending` | `StatusState` | `running` | Not finished |
| `expected` | `StatusState` | `missing` | Expected and not reported |

A state that is not in the table gives `unknown`, never `pass`.

| Status | Blocks when required | Meaning |
|---|---|---|
| `pass` | no | Observed, and good |
| `fail` | yes | Observed, and not good |
| `running` | yes | Observed, and not finished |
| `missing` | yes | Observed absent, or GitHub not available (section 7.3) |
| `unknown` | yes | Could not be observed |
| `skipped` | no | Shown as neutral |

In Milestone 1 this is display only; the gate reads it in M2-12. The column holds for each check that GitHub or
`requiredChecks` names, whatever `requireCiForMerge` says, also when such a check did not report. That setting decides
about missing CI and about nothing else. Missing CI is a row "CI" or "Required checks" of section 7.3 with the status
`missing`. It is also the merge review of a card without a pull request: such a card has no row of source `github` or
`signalbox` (section 7.3), so no check on it can satisfy the gate. On, its default, missing CI blocks; off, M2-12 shows
it as a warning (D-14).

### 7.2 One proof per name

- **Source.** `github` for a mapped check, `signalbox` for a row the server made, `runner` for a self-reported one,
  which never satisfies the gate (D-14).
- **Name.** `name` of a check run, `context` of a commit status, cut to 100 characters after required names are matched.
- **Several runs of one name.** The newest start time per workflow counts. If several workflows share a name, the worst
  status wins: `fail`, `unknown`, `missing`, `running`, `skipped`, `pass`. The proof is required if one of them is.
- **Commit.** `headRefOid` of the same answer. A proof counts only when its commit equals the current head of the card,
  so a pass for an older commit never counts.
- **Link.** Kept when it follows the link rule of `tasks/security-baseline/spec.md` (heading "Links"), else null. The
  check keeps its place without the link, and the case is logged.
- **Summary.** Written by the server from the state, for example "Timed out after 12m 4s".

### 7.3 Absence

| Situation | Status | Row |
|---|---|---|
| The pull request has no check at all | `missing` | "CI", required |
| Checks exist, and none of them is required | `missing` | "Required checks", required |
| A required check did not report | `missing` | Its own name, required |
| `gh` is not installed | `missing` | "CI", required, and every stored `github` proof |
| `gh` is not logged in | `missing` | As above |
| `gh` fails, times out or is stopped by the reserve | `missing` | As above |
| The set of required checks is not known | `unknown` | "Required checks", required |

A synthetic row has source `signalbox`, category `custom` and a null commit. Where it blocks (section 7.1), it does so
although it matches no head. The row goes away when the situation ends. In local-only mode the stored `github` proofs
are rewritten to `missing`, so that an old `pass` does not stay; the next good pass writes them again.

**One set per card.** After a good answer about the pull request of a card, the mapped proofs of that answer and the
rows of this section that apply are the whole set of the card for the sources `github` and `signalbox`. The checks
write stores that set and deletes every other row of the two sources (`tasks/store-schema-v1/spec.md` section 7.4).
So a synthetic row goes with its situation, and a stored `github` proof whose name the answer no longer holds goes
too. **Default.** If that name is in the kept set of section 6.7, the row of a required check that did not report
stands in its place. A failed or cut answer deletes nothing, and neither does local-only mode, which only rewrites. A
card that has no pull request any more gets the empty set. A row of source `runner` is never part of the set. The
collector hands the set over after each good answer, and the write stores and publishes only what differs.

**Cards without a pull request.** The synthetic rows are written for cards with an attached pull request, in local-only
mode too. A card without one has no row of source `github` or `signalbox`; a runner may still report rows of its own
(M2-07). So where `gh` never worked, such a card has the health banner of its repository and no "CI" row. **Default.**
The gate needs no row for such a card. Its merge review, which only the operator can open and only in a repository
without a GitHub identity, is missing CI by section 7.1, and the gate reports that itself.

**Checks without a required one.** This is the usual state of a repository without branch protection. Without the row
nothing would block there, not even a failed check. With it each merge review waits for an override, until GitHub or the
setting changes. Finding V3-15 and M2-12 ask for it. **Default.** The summary says "None of the 4 checks is required".

**Why `missing` and not `unknown` when `gh` is unavailable.** By the meaning of the two words `unknown` would fit, and
finding V3-15 asked for it. The exit criterion of Milestone 1 (AC-M1-3) asks for `missing`, `spec.md` section 7.2 says
so for `localOnly`, and both block. The reason stands in the summary of the row and in the repository health.

```json
{
  "id": "chk_01a2b32f-2d92-7000-8000-000000000004",
  "taskId": "task_01a2b32f-2d92-7000-8000-000000000002",
  "name": "CI",
  "category": "custom",
  "status": "missing",
  "source": "signalbox",
  "required": true,
  "commitSha": null,
  "matchesHead": false,
  "url": null,
  "summary": "GitHub could not be read: gh is not logged in to github.com",
  "updatedAt": "2026-12-26T21:00:00.000Z"
}
```

Whether a required check that never reported appears in the rollup is **unverified**. The kept names of section 6.7 and
the row above cover both cases; M1-24 records the question and M1-47 settles it.

### 7.4 Category

The check name is lower-cased and split at every character that is not a letter or a digit. The first category of the
table with one of these words decides. If none has, the same is done with the workflow name. **Default.** The plan's
fourth sort, "other", is `custom` in the contract.

| Category | Words |
|---|---|
| `security` | `security`, `codeql`, `sast`, `dast`, `snyk`, `trivy`, `gitleaks`, `semgrep`, `gosec`, `govulncheck`, `audit`, `vulnerability`, `vulnerabilities`, `secrets` |
| `lint` | `lint`, `linter`, `linting`, `eslint`, `golangci`, `format`, `formatting`, `fmt`, `gofmt`, `prettier`, `biome`, `ruff`, `clippy`, `style`, `typecheck`, `tsc`, `vet`, `staticcheck` |
| `test` | `test`, `tests`, `testing`, `unit`, `integration`, `e2e`, `smoke`, `playwright`, `pytest`, `jest`, `vitest`, `coverage` |
| `build` | `build`, `builds`, `compile`, `bundle`, `package`, `docker`, `image`, `binary`, `release` |
| `custom` | Any other name |

| Check name | Workflow | Result |
|---|---|---|
| `unit-tests` | `CI` | `test` |
| `golangci-lint` | `CI` | `lint` |
| `Analyze (go)` | `CodeQL` | `security` |
| `build (ubuntu-latest, 1.27)` | `CI` | `build` |
| `ci/circleci: build-and-test` | None | `test` |
| `ubuntu-latest` | `Tests` | `test` |
| `Secrets scan` | `Lint` | `security` |
| `test-image` | `Release` | `test` |
| `deploy-preview` | `Preview` | `custom` |

### 7.5 Audit values

`{value, source, checkedAt, reason}`. A null value has a reason and is shown as "unknown", never as safe.

| Value | In V1 | Source |
|---|---|---|
| `hasBranchProtection`, `hasMergeQueue`, `ungatedBotsDetected` | Null, "Not checked in this version" (M1-25) | `not_checked` |
| `ciConfigured` | True once a check run or status was seen on a pull request. Null, never false, before that: no check seen is not proof that none is configured. **Default** | `check_runs` |
| `personalLoginMergesDetected` | True when a recorded merge was made by an operator login. False when the merges of the covered period (section 6.6) were all made by others; its `reason` then names that covered period, as `AuditValue` in `spec.md` section 7.2 allows. Null while no period is covered, or without an operator login (M1-26) | `merge_history` |

What a read-only credential can see of branch protection is **unverified** (M3-09).

## 8. Metrics

### 8.1 The day

The window is the current calendar day in the time zone of the daemon's host. It starts at the first instant of that
date and ends at the first instant of the next one; the end is not included. With a daylight-saving change a day has 23
or 25 hours.

In some zones the change happens at midnight. Then `time.Date` with hour 0 can return an instant of the day before: for
2026-03-08 in `America/Havana` it gives 23:00 of 7 March. In that case the day starts at the end of the zone period
(`Time.ZoneBounds`). Eleven days in seven zones were checked with Go 1.27.5.

When the window ends the figures are computed and published again, so an idle daemon does not show yesterday as today.

### 8.2 Figures

The five figures of the strip; the last one has two values, the spend and the cap.

| Figure | Formula | `unknown` when | `not_applicable` when | In Milestone 1 |
|---|---|---|---|---|
| `mergedToday` | Recorded merges with a merged time in the window, with or without a task | A repository with a GitHub identity is in local-only mode, or the period of its merged list (section 6.6) does not reach back to the start of the window | No repository in view has a GitHub identity | Works |
| `medianTimeToMergeMs` | Median of merged time minus created time over the same merges. For an even count the mean of the two middle values, rounded down | As `mergedToday`; also when no merge is in the window: "No merges today" | As `mergedToday` | Works |
| `costPerMergedTask` | Cost of the distinct cards that the merges of the window name (`lifecycle.md` section 4.3), divided by the number of those cards, rounded down to a micro-dollar. A merge without a task is left out | As `mergedToday`; also when no merged card is in the window or the cost of one of them is null | As `mergedToday` | Unknown: "Cost is not collected yet" (M2-54) |
| `reviewerPassRate` | Merge reviews approved in the window, over merge reviews the operator resolved in the window: approve, reject and override. An override counts as not passed; an expired review does not count | No merge review was resolved in the window | Never | Unknown: "No merge review was resolved" (M2-13) |
| `spendToday` | Sum of the cost increments of the spend events recorded in the window, not of their costs, which are totals of a session (`tasks/store-schema-v1/spec.md` section 5.5) | No repository in view has a cost source, or an event in the window has no cost | Never | Unknown for real repositories: "Cost is not collected yet" |
| `dailyCap` | Sum of the daily budgets that are not null | Every daily budget is null: "No daily cap is set" | Never | Works |

- A repository without a GitHub identity is left out of a fleet figure; its own rows are `not_applicable`.
- One unknown repository makes the fleet figure unknown, and the reason names it. A partial sum would look complete.
- Once a cost source exists, a day without spend is 0 with the source `none`.
- The budget breaker never acts on source `none` (D-15), and the daily cap is shown and not enforced (D-04).

```json
{"value": null, "state": "unknown", "reason": "No merges today"}
```

### 8.3 Days per repository

`repoDays` holds `MetricDays` days: the day of the window and the six before it. **Default.** A day before the period
that the merged list covers (section 6.6) is `unknown` for the merge figures, with that reason. The other figures use
the formulas of section 8.2 with the window of that day. An old day changes only when a merge or a spend event for it
arrives.

### 8.4 When they are computed

At start, when the window ends, and after a merge, spend, resolution, health or repository event, at most once per
`MetricCoalesce`. A `metrics` event is published only when a figure or the window changed. The browser computes nothing.

## 9. Caps on strings

`spec.md` section 3.9 leaves these to this document. A value over its cap is never cut where it is a key.

| String | Cap | Over the cap |
|---|---|---|
| Branch name | 255 bytes | The name counts as not valid (section 4.2) |
| Path in a repository | 4,096 bytes, counted in the escaped form of section 4.8 | Left out of the list, and `truncated` is set |
| Author name, author email | 200, 320 characters | Null |
| GitHub login | 100 characters | Null |
| Host, owner, name of the identity | 253, 100, 100 characters | No identity |
| Check name | 100 characters | Cut after matching (section 7.2) |
| URL | The link rule of `tasks/security-baseline/spec.md` (heading "Links"): `https` only, at most 2,000 characters, and its other conditions | Null for a check; a pull request without a valid link is not attached. Both are logged |
| Worktree path | 4,096 bytes | The entry is skipped and logged |

Control and direction characters in author names, logins and check names are removed before they are stored. Branch
names cannot hold control characters (`git help check-ref-format`).

## 10. Findings and decisions addressed

| Id | What it asks | Section |
|---|---|---|
| V3-04 | No program of the repository runs; a strategy, a spike and a fallback | 3.2, 3.3, 3.4, 3.6, 3.8 |
| V3-05 | Option terminators, `-z`, literal pathspecs, checked refs | 3.5, 6.1 |
| V3-06 | Uncommitted work, renames, a missing base, detached worktrees | 4.2, 4.3, 4.4, 4.5, 4.7 |
| V3-08 | Cadence, caps, rate reserve | 5.1, 5.2, 5.3, 6.5, 6.8 |
| V2-07 | A path on the wire never chooses where git runs | 3.9 |
| V2-24 | A wrapper contract beyond a deadline | 2.1 |
| V3-15 | The source of `required`; `missing` against `unknown` | 6.7, 7.1, 7.3 |
| V3-16 | The repository pinned on every call; the source of a check | 6.1, 7.2 |
| V3-18 | Metric formulas and their unknown cases | 8.2 |
| D-08 | Strategy A if the spike proves it, else D | 3.6 |
| D-14 | Required, absence, runner checks, running, skipped | 7.1, 7.2, 7.3 |
| D-15 | Cost stays unknown until Milestone 2 | 8.2 |

## 11. Defaults for the owner

Values that the product spec, the review and the plan leave open. Each stands unless the owner changes it at gate M0-18.

| Id | Default | Section | What changes otherwise |
|---|---|---|---|
| CD-1 | Option D reads a private copy of the index, and has the blind spot of one second | 3.6 | D runs filters of the repository and fails its own rule |
| CD-2 | Under A `core.autocrlf` and `core.fileMode` are copied by value | 3.6 | Files look changed in repositories that set them locally |
| CD-3 | Shadow directories live in the data directory | 3.7 | Another place needs its own removal rule |
| CD-4 | Five more names in the environment | 2.2 | A person with a moved `gh` or git configuration appears logged out |
| CD-5 | Three process pools | 2.1 | A slow repository can delay an approval |
| CD-6 | The fallbacks of the default branch | 4.1 | `repo add` refuses a repository without a remote default |
| CD-7 | Which hosts count as GitHub | 4.1 | An Enterprise host under another name stays local-only |
| CD-8 | A changed submodule pointer is hidden | 4.7 | It can be shown for commits, without line counts |
| CD-9 | A worktree on a ref with an invalid name gets no card | 4.2 | A card without a branch, keyed by its path |
| CD-10 | One escaped form for names that are not plain text | 4.8 | Such a file cannot be listed |
| CD-11 | The lockfile list | 4.10 | Another list; the owner can edit it after M2-21 |
| CD-12 | A card and a merge review have no risk level | 4.11 | The first rule of `spec.md` section 9.3 comes back: `high` or `low` from file names, and `riskLevel` is never null |
| CD-13 | The numbers of the options | 5.1 | Any of them can change without a contract change |
| CD-14 | A missing base ref is shown as `failing` | 5.4 | A reason beside `ok`, which `spec.md` does not have |
| CD-15 | `neutral` is `skipped`; `action_required` is `fail`; `expected` is `missing` | 7.1 | `neutral` as `fail` would block pull requests that GitHub lets pass |
| CD-16 | An unknown required set gives an `unknown` row that blocks | 6.7 | A required check could go unnoticed |
| CD-17 | Words behind the categories | 7.4 | Display only |
| CD-18 | `ciConfigured` is never false in V1 | 7.5 | A false alert for a repository whose first pull request is still open |
| CD-19 | One unknown repository makes a fleet figure unknown | 8.2 | A partial figure with a note |
| CD-20 | An override counts against the pass rate | 8.2 | A higher rate that hides overrides |
| CD-21 | Seven days per repository | 8.3 | Any number; the client assumes none |
| CD-22 | The caps on strings | 9 | Any of them, before the freeze |
| CD-23 | Checks of which none is required give a `missing` row that blocks while `requireCiForMerge` is on, its default | 7.3 | In a repository without branch protection a failed check would not block a merge review |
| CD-24 | Merged pull requests are listed by last update, through the search of GitHub | 6.6 | By creation date a full list proves nothing about a day, so the merge figures of a busy repository stay unknown |
| CD-25 | Only a card with an attached pull request gets synthetic check rows, in local-only mode too | 7.3 | M1-24 writes the "CI" row on every card of a repository whose `gh` is unavailable |
| CD-26 | A stored `github` proof whose name a later good answer no longer holds is removed | 7.3 | The proof stays and is rewritten to `missing`: a check that left the workflow shows as missing until the pull request ends, and a required one has two rows of one name |
| CD-27 | The two times of a health entry are those of its last write, and it is written when its state or its reason changes | 5.3 | A write and an event at every pass, so that `lastAttemptAt` is the end of the last pass; M1-20 tests one write while a failure repeats |

## 12. Unverified statements

| Id | Statement | Settled by |
|---|---|---|
| U-1 | Everything said about git holds on 2.45.0 as it does on 2.56.1, first of all that an index time of exactly 0 turns the check of section 3.6 off, which its help pages do not describe | M1-15, with the git 2.45.0 that M0-19 uses (`tasks/foundation-ci/spec.md`, section 6.4), if it can run that version; else it says so |
| U-2 | Strategy A and the private index behave the same on macOS and its file system | M1-15 for Linux only; the owner's trial on macOS |
| U-3 | `gh` needs `XDG_RUNTIME_DIR` and `DBUS_SESSION_BUS_ADDRESS` for a token in the keyring | M1-47 |
| U-4 | Field names inside `statusCheckRollup` and `hosts`, and the form of `gh api --include` | M1-22 writes them by hand; M1-47 compares them |
| U-5 | The points one call costs; that `sort:updated-desc` orders the merged list by last update and a merge sets `updatedAt`; how late a merge shows in the search | M1-47 |
| U-6 | The query of section 6.7 | M1-47 |
| U-7 | A required check that never reported appears in the rollup | M1-24 records it; M1-47 |
| U-8 | What a read-only token can read for the audit | M3-09 |
| U-9 | The limit an Enterprise host reports, and what `rate_limit` answers there when limits are off | M1-47, if the owner has such a host; else it stays open, and section 6.8 polls without a budget |
| U-10 | Whether registration can tell a separate git directory that is itself named `.git` from a main worktree. The limit itself was run (section 4.1, step 5); no way to detect it is known | M1-17 meets it; until then it is a known limit |

## 13. Hand-over

| To | What it takes from here |
|---|---|
| M1-01 | `BlastRadius.riskLevel` and `basis` are nullable, and `unassessedReason` carries the reason of a null level (`spec.md` section 7.5). `summary` is always set, although the card of M1-01 makes it nullable (section 4.11). `CollectorState` `failing` also means that a fact could not be established (section 5.4); `spec.md` section 6 says so. `RepoDayMetrics.merged` takes its states from sections 8.2 and 8.3; `spec.md` section 7.1 says the same. |
| M0-13, M0-23 | Taken by `tasks/store-schema-v1/spec.md`, point by point. The `shadow` directory in the data directory, removed with `purge` (section 3.7): its sections 2.2 and 4.4. The escaped form for JSON columns (section 4.8): its paragraph "Paths in JSON". Per path a mark for committed and uncommitted (section 4.4): the columns `committed` and `uncommitted` of `changed_paths`. The required names per pull request (section 6.7): the column `pr_required_checks` of `tasks`. A null level and a null basis for the escalation of a merge review, and for no other (section 4.11). |
| M0-14 | The list of direction characters (section 4.8) and the redaction of patches (section 4.9). Both are settled in `tasks/security-baseline/spec.md` (headings "Refused characters" and "Diffs"), and so is the link rule (heading "Links"). The other numbers of section 9 are not handed over: they stay a default of this document (CD-22) |
| M1-13 | Fixtures for a racily clean index and for a submodule |
| M1-16 | The index with the staged new files, `loaded` and the lock (section 3.7). The parser of the raw records, `ParseRaw` in `internal/gitparse` (section 4.6). The index time of 0 with its read-back (section 3.6). Tests: `should_fail_the_pass_when_the_index_time_is_not_zero`, `should_reload_the_shadow_when_a_request_reads_a_new_head`, `should_keep_the_shadow_when_a_caller_times_out_on_its_lock` |
| M1-17 | Test: `should_refuse_registration_when_the_path_holds_a_newline`. The refusals of sections 3.5 and 4.1 have one code, and a registration that cannot ask git fails without blaming the path (`routes.md` section 3.4) |
| M1-18 | G2 before G3 (sections 3.9 and 4.2). Tests: `should_change_no_card_when_the_main_git_file_names_another_repository` (nothing is registered either), `should_fail_the_pass_when_core_worktree_names_another_directory`, `should_use_local_path_when_the_first_entry_names_a_git_directory` |
| M1-19 | Tests under A: `should_count_no_changed_line_when_a_rename_is_only_staged`, `should_count_lines_when_a_new_file_is_staged` |
| M1-28 | Tests: `should_report_renamed_when_a_rename_is_only_staged` (no entry for the old name), `should_leave_out_a_file_when_it_was_staged_and_then_deleted`, `should_serve_a_rename_patch_when_a_rename_is_only_staged` (under A), `should_show_no_committed_work_as_uncommitted_when_head_moved_since_the_last_pass`. The card's cap on total bytes has no value (section 5.1). The parser of the raw records comes from M1-16, although the card has M1-28 add it (section 4.6) |
| M1-19, M1-46 | Under D a test that edits a file right after a commit has to change its size, or the edit falls into the blind spot (section 3.6) |
| M1-14 | Three pools (section 2.1) and the environment of section 2.2 |
| M1-15 | V11, the live controls of section 3.8, the private index, the row for a filter of the operator, and no `status`, `update-ref`, `cat-file --batch` or `for-each-ref` in either command set |
| M1-09, M1-20 | A health entry is written when its state or its reason changes. The write carries the end of that pass and the end of the last pass that worked (section 5.3) |
| M1-22 | The fake accepts `--repo=` as the long form of `-R`. The probe looks `gh` up each time (section 2.1) |
| M1-23, M1-29 | The order, the test of it and the covered period of the merged list (section 6.6). Test: `should_leave_merge_figures_unknown_when_a_full_list_is_out_of_order` |
| M1-24 | The row for checks of which none is required (section 7.3). Which pull requests H6 asks for, and when a check leaves the kept set (section 6.7). On which cards the synthetic rows land: those with an attached pull request (section 7.3, CD-25). After a good answer its rows are the whole set of the card, and a proof that the answer no longer holds is removed (section 7.3, CD-26) |
| M1-23, M1-24 | The kept required names are stored with the card (section 6.7): M1-24 writes them with its checks, and the write of M1-23 that gives the card another pull request clears them |
| M1-46 | The three scenarios of AC-M1-3 in which `gh` is absent, unauthenticated or timing out attach or seed a pull request first; without one the card has no "CI" row (section 7.3) |
| M1-25 | One record per host, the share as reserve, and polling without a readable budget (section 6.8). Its card speaks of `remaining` and `reset` only; `limit` is read too |
| M1-26 | The `reason` of a false `personalLoginMergesDetected` names the covered period of the merged list (sections 6.6 and 7.5) |
| M2-12 | `requireCiForMerge` decides about missing CI only: the `missing` rows "CI" and "Required checks", and the merge review of a card without a pull request, which has no such row (sections 7.1 and 7.3). For the second the gate itself reports a blocker or a warning of the kind `check_missing`; M2-01 names its `checkName` |
| M2-13 | A merge review has no risk level; its second keypress follows from its kind |
| M2-39 | The deadline of an enumeration is `GitListTimeout` (section 4.2) |
| M2-40, M2-56 | The card of M2-56 runs `check-ignore` through `gitrun`. It is on neither list, so the runner refuses it (section 3.4). The installer spec (M2-40) adds its row to section 3.3, with flags, exit codes and a vector test, before M2-56 runs it. The row needs an exception from section 3.2: with `--literal-pathspecs` the command exits 128, for an ignored path and for any other (checked). The refusal of a settings file that git tracks needs a command too; the card names none |
