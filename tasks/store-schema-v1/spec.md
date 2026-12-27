# Store and data directory v1

| Field | Value |
|---|---|
| Status | Proposed. The owner approves it at gate M0-18; the record of that gate is the approval, not this file. |
| Recovery plan | **Not confirmed.** A person confirms section 8 at gate M0-18. |
| Written | 2026-12-26, by task M0-13 |
| Changed | 2026-12-27, by tasks M0-24 and M0-53, after the gate: sections 2.2, 2.3, 3.1 to 3.4, 8.1 to 8.3, 8.5, 9.2 and 12. [`tasks/M0-24/todo.md`](../M0-24/todo.md) has the list, and [`tasks/M0-53/todo.md`](../M0-53/todo.md) every change of section 8, word by word. |
| Decisions assumed | D-03 (a), D-05 (a), D-06 (a), D-09 (a), D-11 (a), D-14 (a), D-15 (a): the defaults of the V1 plan |
| Decision records | [ADR-0002](../../docs/adr/0002-sqlite-driver-and-cgo-off-builds.md), [ADR-0008](../../docs/adr/0008-migration-policy.md), [ADR-0009](../../docs/adr/0009-data-directory-and-process-model.md) |

## 1. Scope

This document fixes everything Signalbox keeps on disk: the data directory, the database file and its tables, how the
daemon opens, migrates and backs it up, how other packages read and write it, and how a person gets lost data back.

The [wire contract](../wire-contract-v1/spec.md) says what a client sees. This document says what is stored so that the
daemon can show it again after a restart. Task cards named here are in `tasks/v1-plan/`.

### 1.1 Out of scope

| Subject | Covered by |
|---|---|
| Fields on the wire, id grammar, limits of text | [`tasks/wire-contract-v1/spec.md`](../wire-contract-v1/spec.md) (M0-10) |
| Which card a worktree or a session belongs to, stage transitions | `tasks/wire-contract-v1/lifecycle.md` (M0-12) |
| Which text is redacted before it is stored; the file with the hash of the operator session secret | `tasks/security-baseline/spec.md` (M0-14) |
| What the collectors read, and their caps | `tasks/collectors/spec.md` (M0-15) |
| Rules of holds, commands, escalations and idempotent actions | `tasks/control-plane/spec.md` (M2-01) |
| Flags, exit codes and output of `serve`, `repo` and `status` | [`tasks/foundation-ci/spec.md`](../foundation-ci/spec.md) (M0-09) |
| Code and SQL files; measurements of size and start-up time | The tasks of section 1.2; M0-26 |

### 1.2 Tasks this spec covers

| Task | Takes from here |
|---|---|
| M0-23 | Directory, modes, lock, runtime file, address resolution: sections 2.1 to 2.5 |
| M0-24 | The two handles, pragmas, start-up checks: section 3 |
| M0-25 | Migration rules, backup, version refusal: sections 4.1 and 4.2 |
| M0-31 | Migration 0001 (section 5.3), the scoped store API and the patch per source (section 7) |
| M0-32 | The write path: section 7.3 |
| M0-35 | Start-up order, failure messages, simulate mode: sections 2.6, 3.3 and 3.4 |
| M1-06 | Migration 0002: section 5.4 |
| M1-07 | Migration 0003: section 5.5 |
| M1-08 | Scoped queries, what the read model derives: sections 6 and 7 |
| M1-09 | Which column each ingest method writes: sections 6.1 and 7.4 |
| M1-10 | The audit log and its guards: section 5.4 |
| M1-48 | The column groups of a task and of a session: section 7.4 |
| M2-62 | Retention, backup and purge: sections 4.2 to 4.4 |

Three more tasks take one thing each: M1-11 the name of the log file (section 2.2), M2-63 the messages of section 3.4,
and M1-49 steps 4 and 6 of the write path (section 7.3).

### 1.3 Acceptance criteria

1. A database made by migrations 0001 to 0003 has exactly the tables of section 5.1, and each has the columns, keys,
   indexes and triggers of sections 5.3 to 5.5.
2. Every stored member of the wire contract has a column (section 6.1). M0-31 and M1-06 test that against this document.
3. No table stores a value that the read model computes (section 6.2).
4. No query runs without a repository scope or an explicit `AllRepos()` (section 7.2).
5. Each start-up failure of section 3.4 ends with its message and exit status 1. Failures 8 and 9 come after the backup
   and name the version the database then has. All others change no row and no schema object.
6. A database with rows is backed up before a migration changes it, and the backup restores every row. An interrupted
   backup never has the name of a finished one, and the restore steps refuse it (sections 4.2, 8.3).
7. No update, delete or replace of an audit row succeeds on any connection of the daemon (section 5.4).
8. A person has confirmed the recovery plan before store code reaches `main` (section 8.5).

### 1.4 Verification steps

For this document, each run on SQLite 3.54.1 with the SQL taken out of this file. The results are in
[`tasks/M0-13/todo.md`](../M0-13/todo.md).

1. The three SQL blocks load in order, each in one transaction that also sets `user_version`.
2. Statements that the keys, checks and triggers must refuse fail, and the matching correct ones succeed.
3. Every member of the wire contract's stored types is in section 6.1 or 6.2, and every column named there exists.
4. The restore block of section 8.3 brings back every row of a disposable database that a killed process left with a
   write-ahead log. It moves nothing when the backup is missing, empty, cut short or of another version. If a page of
   the backup is damaged, the next start refuses it as a rule (section 8.3, step 3).
5. The purge block of section 4.4 removes one repository's rows and no other row, and changes no spend figure of another
   repository.
6. The statement of section 5.5 that raises the control counter gives no value twice, also after a restore.
7. The example in section 4.3 of `lifecycle.md` gives each card the cost it states, and the same split for each token
   class. After a purge of the repository a session came from, its next increase is still right.

For the code, the tests named in the cards of the covered tasks. `make test-integration` runs them.

### 1.5 Where the facts come from

A statement about SQLite or the driver has one of three sources, and the text says which when it is not the second.

| Source | Meaning |
|---|---|
| Plan review | Verified by the review of the plan, findings V2-16 to V2-19 and the runs on the driver of 2026-12-26 |
| Run for this document | A scratch program on `modernc.org/sqlite` v1.64.0 with cgo off, linux/amd64, Go 1.27.5, umask 022; or `sqlite3` 3.54.1 |
| SQLite documentation | Cited by page |

What none of them settles is in section 11.

## 2. Data directory

### 2.1 Which directory

| Order | Source | Note |
|---|---|---|
| 1 | `--data-dir <dir>` | An empty value is a usage error ([foundation spec](../foundation-ci/spec.md), section 8). |
| 2 | `SIGNALBOX_HOME` | The directory itself, not its parent. An empty value counts as not set. |
| 3 | `~/.signalbox` | From `os.UserHomeDir()`. |

A relative path is made absolute against the working directory. Resolving creates nothing. Only `serve` creates the
directory; `repo`, `status` and the hook never do.

### 2.2 Files

| Name | What it is | Made by |
|---|---|---|
| `signalbox.db` | The database. `signalbox.db-wal` and `signalbox.db-shm` belong to it while it is open and after a crash. `signalbox.db-journal` belongs to it for the moment in which a new or a restored file changes to WAL mode, and after a crash in that moment. | M0-24 |
| `signalbox.lock` | The instance lock. Empty. Never deleted. | M0-23 |
| `runtime.json` | How to reach the running daemon (section 2.4). | M0-23 |
| `backups/` | Copies made before a migration (section 4.2). A name that does not end in `.db` is no finished copy. | M0-25 |
| `damaged-<utc>/`, `restored.db` | The database files that a restore has moved away, and its copy of a backup, which stays if the restore did not end (section 8.3). No command removes them. | A person |
| `shadow/` | Git directories and index copies that the git collector makes for itself, one directory for each registered repository and in it one for each worktree (section 3.7 of the [collectors spec](../collectors/spec.md)). Derived: the collector builds them again. | M1-16 |
| `wal-check.db` | Exists for a moment at start-up (section 3.3). | M0-24 |
| `signalbox.log`, `signalbox.log.1` | The log and the one older file. One JSON object on each line, from `slog.JSONHandler`. | M1-11 |
| `signalbox.sock` | The local socket. | M2-04 |
| `operator-session.json` | The hashes of the operator sessions. It is named in section 6.4 of the [security baseline](../security-baseline/spec.md), which also says what it holds. | M2-03 |

No file holds a GitHub token: `gh` keeps its own credentials, and Signalbox stores none (V2-19).

### 2.3 Permissions

| Object | Mode | Rule |
|---|---|---|
| The directory, `backups/`, `shadow/` and every directory that the daemon makes below `shadow/` | 0700 | Created with this mode and an explicit chmod, so that the umask cannot loosen it. |
| Every file that the daemon creates | 0600 | The mode is there before the first byte: `O_CREATE\|O_EXCL` with 0600, then write. |

- An existing directory is refused if it is a symbolic link, is not a directory, belongs to another user, or has another
  mode than 0700. The daemon says what to change and changes nothing itself. The same holds for `backups/` and
  `shadow/`.
- `signalbox.db` is created empty with 0600 before the driver opens it. SQLite's own default is 0644 (V2-19). Run for
  this document under umask 022: the driver then gives `-wal` and `-shm` 0600 as well. M0-24 repeats this as a test,
  and its start-up check refuses a database file with another mode than 0600, also with a narrower one: the daemon could
  not work with it, and the same command repairs it.
- Something new that does not have its mode after the chmod is refused: `<path> cannot be private, because the file
  system there does not keep permissions; choose a place on another file system with --data-dir or SIGNALBOX_HOME`.
- Git makes files and directories of its own below `shadow/`. They have the mode that git gives them, and the daemon
  does not change it. The 0700 of `shadow/` keeps other users out.

### 2.4 Lock and runtime file

The daemon takes an exclusive, non-blocking `flock` on `signalbox.lock` and holds it until it exits. The kernel frees
the lock when the process dies, so a crash leaves nothing to clean up. Whether a daemon runs is decided by the lock
alone, never by the pid in `runtime.json`.

`runtime.json` holds one JSON object:

```json
{"pid": 41234, "address": "127.0.0.1:4310", "startedAt": "2026-12-26T16:29:03.250Z", "version": "1.0.0"}
```

| Member | Type | Meaning |
|---|---|---|
| `pid` | integer | For a person who looks at the file. No code decides by it. |
| `address` | string | Host and port of the listener, without a scheme. The port is the bound one, also with `--port 0`. |
| `startedAt` | string | Start time in the timestamp form of the wire contract, Go layout `2006-01-02T15:04:05.000Z` on the UTC time. |
| `version` | string | `buildinfo.Version`, the text `signalbox version` prints. |

- It is written after the listener accepts connections: to a temporary file in the same directory, mode 0600, then
  renamed. It is removed on a clean exit.
- A daemon that has the lock removes any `runtime.json` it finds before it goes on: it is left from a crash.
- A reader ignores members it does not know. A missing, unreadable or malformed file means "no runtime file".

### 2.5 Address resolution

One function in `internal/datadir` returns the address and the source that supplied it. The first source that has a
value wins.

| Order | Source | Used by |
|---|---|---|
| 1 | A value the caller passes (a flag) | No V1 command has an address flag. |
| 2 | `SIGNALBOX_ADDR`, as `host:port` | An empty value counts as not set. A value that is not `host:port` is an error, not a reason to go on. |
| 3 | `address` of `runtime.json` | `repo` and `status` read this source and no other, as below. |
| 4 | `127.0.0.1:4310` | - |

`repo` and `status` do not call this function. They read `runtime.json` alone, so a set `SIGNALBOX_ADDR` has no effect
on them, well formed or not. Through the function a set variable would hide the runtime file, and the commands would
report a running daemon as not running. No command of V1 uses rows 1, 2 and 4.

From M2-04 on the CLI and the hook use the socket in the data directory, and the fourth row goes: a command must not
talk to whatever program happens to listen on a well-known port.

### 2.6 Simulate mode

Section 8.4 of the [foundation spec](../foundation-ci/spec.md) lists the cases a person sees. The rules behind them
(D-05, option a):

| Rule | Value |
|---|---|
| Directory | `--data-dir` if given, else a new one from `os.MkdirTemp` with the prefix `signalbox-simulate-`. |
| Never used | `SIGNALBOX_HOME` and `~/.signalbox`. They are not opened, created or read. |
| Refused, exit 1 | A `--data-dir` that is `~/.signalbox` once symbolic links are followed, and one that already contains `signalbox.db`. Nothing in it changes. |
| Removed | Only the temporary directory that the command made itself: on a clean shutdown, and when the start fails. A directory named with `--data-dir` is never removed. |
| Everything else | As in live mode: the same modes, lock, runtime file, migrations and tables. |

### 2.7 Process rules

- One daemon for each data directory. The second one exits 1 (section 3.4).
- V1 runs in the foreground. There is no `--daemon`, no pid file and no service file.
- A port that is in use is an error that names the port. The daemon never takes another one.
- The hook never starts a daemon.

## 3. Opening the store

### 3.1 Two handles

`internal/store` opens one database file with two `*sql.DB` values.

| Handle | Connections | Transactions | Used for |
|---|---|---|---|
| Writer | Exactly 1 (`SetMaxOpenConns(1)`) | `_txlock=immediate`: `BeginTx` takes the write lock at once | Migrations, and every write through the function of section 7.3 |
| Reader | At most 4, all kept idle (`SetMaxIdleConns(4)`) | Deferred. One transaction gives one consistent view. | Every query |

- In WAL mode readers do not block the writer and the writer does not block readers
  ([sqlite.org/wal.html](https://www.sqlite.org/wal.html)). The one-connection writer puts writes in a queue inside the
  daemon, so no write of the daemon meets a busy database.
- No subprocess and no network call runs inside a transaction (V2-16).
- A snapshot or a composed card that needs several queries runs them in one reader transaction.
- While a handle is open, no code of the daemon opens `signalbox.db`, `-wal` or `-shm` itself, not even to read them.
  On Unix the kernel drops all POSIX locks a process has on a file when the process closes any descriptor of it, so an
  innocent `os.Open` and `Close` takes away SQLite's own locks (documentation of the driver,
  `go doc modernc.org/sqlite.OFDLocking`). Modes are read with `os.Lstat`, copies are made with `VACUUM INTO`.
- The driver ran clean under the race detector with 20 writers and 20 readers (plan review, v1.64.0, 2026-12-26). M0-24
  repeats that as a test.

**The path.** The data source name is built with `net/url`, never by joining strings:
`url.URL{Scheme: "file", Path: abs, RawQuery: q.Encode()}`. The path comes from a flag, the environment or `HOME`; the
parameters are constants. Joined as text, a directory name with `?` or `#` opened a database at another place without an
error (plan review). Run for this document: a directory named `a ?#%41'b` works in the form above. Every name has
`mode=rw`, or `mode=ro` for the check of section 3.3. Without a mode the driver makes a missing file, with 0644 under
umask 022 (run for M0-24).

**Strict pragmas.** `sqlite.StrictPragmas(true)` is called before the first connection. It holds for the whole process
and makes the driver refuse a pragma value with a second statement in it. No parameter of the data source name does
this, and an unknown parameter is ignored without an error (plan review).

### 3.2 Pragmas

Each is a `_pragma` parameter, because every one except `journal_mode` belongs to a connection and not to the file.

| Pragma | Writer | Reader | Why |
|---|---|---|---|
| `journal_mode` | `WAL` | - | Stored in the file. The reader finds it set. |
| `synchronous` | `FULL` | - | See below. |
| `foreign_keys` | 1 | 1 | Off by default, for each connection (V2-16). |
| `recursive_triggers` | 1 | 1 | Off by default. Without it `INSERT OR REPLACE` removed an audit row and no delete trigger ran (V2-18). |
| `busy_timeout` | 5000 | 5000 | Milliseconds. For another program on the file, such as `sqlite3`. |
| `secure_delete` | 1 | - | See below. |
| `temp_store` | `MEMORY` | `MEMORY` | See below. |
| `query_only` | - | 1 | A write on the reader handle fails: "attempt to write a readonly database". |

At start-up the daemon reads `journal_mode`, `foreign_keys` and `recursive_triggers` back on both handles and refuses to
start if one is not as in the table. The parameters are in the name, so every connection the pool opens later gets them.

**`synchronous`.** With `FULL` a commit waits for one sync of the log. With `NORMAL` it does not, and a power loss can
lose the last commits, though it cannot damage the file
([sqlite.org/pragma.html](https://www.sqlite.org/pragma.html)). A lost commit here can be a freeze, an approval or an
audit row, so the choice is `FULL`. The price is one sync for each commit, heartbeats included. It was not measured.
If it turns out to matter on Linux, `sqlite.Fdatasync(true)` makes a sync cheaper without a change in durability
(documentation of the driver); V1 does not set it. On macOS a sync does not empty the cache of the drive unless
`fullfsync` is on; it stays off, so a power loss there can still lose the last commits. A crash of the daemon alone
loses none.

**`secure_delete`.** A deleted row otherwise stays readable in the file. Run for this document: of 50 deleted rows
with a marker text, 50 copies were still in the file after a checkpoint with 0, and none with 1. A purge is what a
person runs after a secret got into the database, so deleted text has to go.

**`temp_store`.** By default a large sort writes the text of rows to a file in the temporary directory of the system. It
has no name and nobody else can open it, but it can be on another disk, and `secure_delete` does not reach it. Run for
M0-24: a sort of 24 MB did that on a connection of the reader, and did not with `MEMORY`. The price is the memory of the
sort.

### 3.3 Start-up order

Steps 1 to 6 change nothing in an existing database, except that step 5 lets SQLite undo a write that a crash cut off.

| Step | What `serve` does | Refusal (section 3.4) |
|---|---|---|
| 1 | Resolve the directory. Create it if it is missing, else check it. | 1 |
| 2 | Take the lock. Then remove what a crash left: `runtime.json`, `wal-check.db` and its side files (`-journal`, `-wal`, `-shm`). | 2 |
| 3 | Test WAL on a file of its own. Create `wal-check.db`, 0600; open it as the writer does; `journal_mode` must answer `wal`; create a scratch table and insert one row; run `PRAGMA wal_checkpoint`, which must answer busy 0 and as many pages copied as logged. Close it and remove it. | 3 |
| 4 | Check type, owner and mode of `signalbox.db`, `-wal`, `-shm`, `-journal`, `backups/` and `shadow/`, each if it exists. | 1 |
| 5 | Check the names and numbers of the migration files in the binary. Refuse a `-wal` with content beside a `signalbox.db` that is missing or has 0 bytes or 1 byte, and a `-journal` with content beside one that is missing or has 1 byte. If `signalbox.db` has content and `-journal` has too, let SQLite undo the write that was cut off. Then open `signalbox.db` read-only (`mode=ro`) and compare `user_version` with the highest number. | 6, 5, 4 |
| 6 | On the same connection run `PRAGMA quick_check`, then close it. | 5 |
| 7 | Create `signalbox.db` if it is missing, open the writer and the reader, read the pragmas back. | 10 |
| 8 | If a migration is pending: remove what an interrupted backup left, back up, migrate (section 4), and run `quick_check` again. | 7, 8, 9 |
| 9 | Raise the control counter (section 5.5). Services, listener, `runtime.json`, the listening line ([foundation spec](../foundation-ci/spec.md), section 8.2). | - |

- Step 3 uses its own file, so that the database of the user is not opened at all on a file system that cannot hold it,
  gets no scratch table, and still counts as empty before its first migration.
- Steps 5 and 6 are read-only because opening for writing is not neutral after a crash: the last connection that
  closes copies the write-ahead log into the main file. Run for this document on a copy with a left `-wal`: read-only,
  the log's rows were visible and both files stayed byte-identical; read-write, the main file changed.
- `quick_check` reads the whole file. A database of 39 MB took 0.18 s from memory; a disk adds its read time.
- A database file of 0 bytes has version 0 and no table, and is migrated like a new one. SQLite takes a file of 1 byte
  for empty too. Beside a `-wal` with content both are refused, and so is a missing one: SQLite deletes such a log, even
  on a read-only connection, and the last commits can be in it (run for M0-24). It keeps the log of a file of 2 bytes or
  more (run for M0-53, up to 101 bytes).
- A `-journal` with content is refused beside a missing file and one of 1 byte: if the database was only moved, the
  journal can be what makes it whole again, and SQLite would delete it. Beside a file of 0 bytes it is no reason to
  refuse, because a kill of the daemon's own first start leaves that (run for M0-53).
- The writer of step 7 changes a new file, and a backup that was put in its place, to WAL mode. SQLite keeps a rollback
  journal for that moment, and a kill can leave it. Then every read-only connection fails with code 776. So in step 5 a
  connection with `mode=rw` and only `busy_timeout` reads `user_version` once: SQLite puts back what the journal holds
  and deletes it. Run for M0-24: of the kills at every file system call of a start after a restore, 5 locked out every
  later start without this, and none did with it.
- SQLite cannot tell whose log or journal it finds. One that belongs to another file damages the database without a word.
  Only the steps of section 8.3 prevent that. Section 8.2 says how much of it the check finds.

### 3.4 Start-up failures

Each prints one message on standard error after `signalbox serve: ` and ends with exit status 1. The plan names the
first five; the other five are what else can go wrong up to step 8.

| Failures | What has changed |
|---|---|
| 1 to 6 | For the database, its side files and `backups/`, nothing is modified: no row, no schema object, no byte. One exception: if `signalbox.db` and `signalbox.db-journal` had content, SQLite has tried to undo an unfinished write before the check. That can change `signalbox.db`, move `signalbox.db-wal` into it and remove the journal, and failure 5 says so. The daemon may have created the directory and the lock file, and it removes its own `wal-check.db`. The read-only connection of steps 5 and 6 may leave a `-shm` file and an empty `-wal`, which hold no data; SQLite removes them when the next writer closes. |
| 7, 10 | No row and no schema object. Opening the writer may have copied the log that a crash left into the main file. |
| 8 | The file that failed is rolled back. Files that the same start applied before it stay. |
| 9 | Every pending migration is applied. |

| # | Failure | Found by | Message |
|---|---|---|---|
| 1 | Loose permissions | Mode, type and owner of the directory and of the database files | `<path> has mode 0750, but it must be 0700; run: chmod 700 <path>`. For a file: `0600`. Also: `<path> is a symbolic link`, `<path> is not a directory`, `<path> belongs to another user`, each followed by `; signalbox does not use it` |
| 2 | Another daemon holds the lock | `flock` | `another signalbox daemon is using <dir>` |
| 3 | The file system does not support WAL | Step 3: `journal_mode` is not `wal`, the checkpoint answers something else, or the shared memory cannot be mapped (code 5386) | `the file system of <dir> does not support SQLite WAL mode (<reason>); move the directory to a local disk, or choose a new one there, with --data-dir or SIGNALBOX_HOME`. Every other error of step 3, such as a full disk, says nothing about WAL: `cannot write to <dir>: <reason>`. That message names no other directory, because an empty store there would have no holds. |
| 4 | A newer schema | `user_version` is above the highest migration in the binary | `<dir>/signalbox.db has schema version 5, but this signalbox knows versions up to 3; start the newer signalbox` |
| 5 | A damaged file | Step 6: `quick_check` fails. Step 5: SQLite cannot read the version, because the header is damaged, or a `-wal` with content is beside a file that is missing or has 0 bytes or 1 byte, or a `-journal` with content beside one that is missing or has 1 byte. | `<dir>/signalbox.db is damaged (<reason>); this start has not changed it. Newest backup: <path>`. The reason is the first line of `quick_check` or the error of SQLite, such as `file is not a database`. For a `-wal` or a `-journal` without its database it says what to do with that file. Without a backup: `There is no backup in <dir>/backups`. If SQLite cannot check the file for a reason that says nothing about its content, such as a lock of another program: `<dir>/signalbox.db cannot be checked (<reason>); this start has not changed it`. A person who reads "damaged" there would put an old backup over a good database. If SQLite has tried to undo a write, both messages have in place of `this start has not changed it`: `SQLite first tried to undo an unfinished write in it, which can have changed signalbox.db and signalbox.db-wal and removed signalbox.db-journal`. The next start finds no journal and cannot know of that, so the message speaks of one start only. |
| 6 | A migration file with a wrong name, or a gap or a duplicate in the numbers | Step 5 | `this signalbox binary is faulty: migration file <name>: <reason>; the database was not opened` |
| 7 | The backup fails: disk full, name exists, or the copy does not pass its check | Step 8 | `cannot back up <dir>/signalbox.db to <path>: <error>; nothing was migrated` |
| 8 | A migration fails | Step 8 | `migration 0003_control.sql failed: <error>; <dir>/signalbox.db has schema version 2. Backup of this start: <path>` |
| 9 | A failed `quick_check` after a migration | Step 8 | `<dir>/signalbox.db was migrated to version 3 and fails quick_check (<first line>). Backup of this start: <path>` |
| 10 | The database does not open with the pragmas of section 3.2 | Step 7: a value that is read back is another one | `<dir>/signalbox.db cannot be opened safely: pragma foreign_keys is 0, but it must be 1; no row was changed` |

The words may be polished by the tasks that write them. The paths, both versions, the modes and the path of the backup
must stay: M2-63 compares them.

**The newest backup** is the last name in the sort order of `backups/` that has the form of section 4.2. Only a copy
that was checked gets such a name, so M0-24 reads the directory for its message and opens no backup. Messages 8 and 9
name the backup that this start wrote. If the database had no table, none was needed, and they end with
`There was no backup to make: the database was empty`.

**After failure 8** the old binary still works if the version did not move, and no restore is needed. A further start
with the same binary writes one more backup and fails again.

**Why the daemon refuses a damaged file.** Finding V2-17 left open what a damaged file does; the plan's alternative is
to move the file aside and start with an empty database and a banner. This document refuses:

- The file is the only place of the holds. An empty database has none, so a frozen fleet would run again because a page
  was damaged.
- A person can often read most of a damaged file with `sqlite3`. That needs the original, in its place, with its `-wal`.
- An empty board looks like a quiet fleet. An error does not.

If the owner chooses the alternative at M0-18, these change: M0-24 (moves the file), M0-35 (goes on after the failure),
M2-63 (its test and messages), and the wire contract, which has no member for the banner (M1-01).

## 4. Migrations, backup, retention, purge

### 4.1 Migrations

| Rule | Value |
|---|---|
| Files | `internal/store/migrations/NNNN_<name>.sql`, four digits, from 0001 without a gap. Embedded as a directory. |
| `README.md` in that directory | Tracked, so that the embed directive has a file before M0-31 adds 0001. States these rules. The runner ignores every name that does not end in `.sql`; a `.sql` name of another form is failure 6 of section 3.4. |
| Version | `PRAGMA user_version` is the number of the last applied file. 0 is a new database. |
| Transaction | Each file and its `user_version` commit together, on the writer. `user_version` rolls back with the transaction (V2-17). A file has no `BEGIN`, `COMMIT` or `PRAGMA` of its own. |
| Direction | Forward only. No down files. Going back means restoring a backup (section 8.3). |
| Newer database | Refused (section 3.4). |
| Allowed statements | `CREATE TABLE`, `CREATE INDEX`, `CREATE TRIGGER`, `ALTER TABLE ... ADD COLUMN`. 0001 to 0003 only create. |
| Everything else | A rebuild, a rename, a removal, a changed constraint or a rewrite of rows needs its own spec with a recovery plan that the owner approved. |
| After a merge | A file is never edited again, not even its comments. A mistake is corrected by the next number. |
| Numbers | One task owns a number at a time. 0004 is the first free one after M1-07. |

`ALTER TABLE` in SQLite 3.54.1 can rename a table, rename, add or drop a column, set or drop `NOT NULL`, and add or
drop a `CHECK`. Run for this document: a new `CHECK` is refused if a row breaks it, and a `CHECK` is dropped by its
name. One without a name cannot be dropped without a rebuild of the table. From this follow two rules for the schema:

- No `CHECK` lists the values of an enum. The wire contract lets every enum grow, and the Go types own the values. A
  second list in the schema would ask for a migration with each new value.
- A `CHECK` that is about one value of an enum has a name, which starts with the name of its table. If the contract
  changes that value, a later spec can replace the check without a rebuild.

### 4.2 Backup

| Rule | Value |
|---|---|
| When | Before the first pending migration, if the database has at least one table. Once for each start, not for each file. |
| Name | `backups/<utc>-v<N>.db`. `<utc>` is `20060102T150405.000Z` from the injected clock, `<N>` the version before migrating. Example: `20261226T204100.250Z-v2.db`. Names sort by time. Only a finished backup has a name of this form. |
| Name while it is written | The same with `.partial` after it |
| How | The four steps below. The first migration starts after the last of them. |
| Failure | Remove the `.partial` file and its `-journal`, change nothing in the database, exit 1 (failure 7 of section 3.4). An existing name is a failure: a backup is never overwritten. |
| Interruption | A kill or a power loss can leave `<name>.partial` and `<name>.partial-journal`. The daemon never opens them. The next start that migrates removes both before its own backup, and no other file. |
| After | `quick_check` on the migrated database. |
| Removal | A finished backup: never by the daemon. A person may delete old files by hand. |

1. Stop if the name exists. Create `<name>.partial` with `O_CREATE|O_EXCL` and 0600, and run `VACUUM INTO ?` with its
   path as a bound parameter.
2. Open the copy read-only and check it: `quick_check` answers `ok`, `user_version` is `<N>`, and `sqlite_schema` has
   as many rows as in the database.
3. Sync the file and close it. Give it its name with `os.Link`, which fails if the name exists, and remove the
   `.partial` name.
4. Sync `backups/`, and the data directory too if `backups/` is new.

- `VACUUM INTO` writes one consistent file, with the rows of the write-ahead log and with `user_version`. Copying
  `signalbox.db` alone is not a backup: a database in WAL mode is up to three files (V2-17).
- SQLite creates a missing target as 0644, and accepts an existing empty file (plan review). Run for this document: the
  target kept 0600, and a second copy to the same name failed with "output file already exists".
- `quick_check` alone is not enough in step 2: an empty file passes it. Run for this document through the driver: a
  copy killed at once was an empty file with version 0; copies killed after 20 and 100 ms had a `-journal` beside
  them, and every read on the read-only connection failed. Opened for writing, such a file goes back to an empty
  database that passes `quick_check` (review of this document). That is why an unfinished copy never has a valid name.
- The copy is in the journal mode `delete`. It becomes a WAL database when the daemon opens it.
- `signalbox backup <path>` (M2-62) uses the same code with a path that a person chose. Its `.partial` file lies
  beside that path, where the daemon does not look for leftovers: the next backup to the same path fails and names the
  file. The command prints the schema version of the copy, which a restore asks for (section 8.3).

### 4.3 Retention

| Rows | Kept | Removed by |
|---|---|---|
| `timeline_events` | 90 days: a row goes when `created_at < now - 7776000000`. A row that is exactly 90 days old stays. | The retention job (M2-62) |
| `control_commands` | Until `expires_at < now` | The retention job (M2-62) |
| `idempotency_keys` | 24 hours: until `expires_at < now` | The scheduler tick (M2-18, M2-10) |
| `audit_log` | For ever. No code removes a row. | - |
| `changed_paths` | Until a pass of the git collector no longer lists the path for the card | The change-facts write, which replaces the path set of one card (section 7.4; M1-19) |
| `checks` of source `github` and `signalbox` | Until a good answer about the pull request of the card no longer holds the row | The checks write of the GitHub collector, which replaces the set of one card (section 7.4; M1-24) |
| All other rows | For ever, except by a purge | - |

- **Cadence.** The retention job runs at the first scheduler tick after a start and then every 24 hours of the injected
  clock. It removes at most 1000 rows in one transaction and repeats until none is left, so that a heartbeat never waits
  for a long delete. The periods are constants.
- Removing the last `lock_conflict` event of a conflict that lasts longer than 90 days makes the next collector pass
  record it once more. That is accepted.
- `spend_events` grows fastest. Run for this document: 368 bytes for a row with its indexes. A session that reports a
  change every 30 seconds for eight hours adds about 0.35 MB, ten such sessions 3.5 MB a day. V1 removes none of it.

### 4.4 Purge

`signalbox purge --repo <id>` (M2-62) removes what the daemon collected about one repository. It runs in one
transaction, in this order, because a row goes before the row it refers to:

```sql
-- :repo is the id of the repository, :now the time of the purge
-- :not_checked is {"value": null, "source": "not_checked", "checkedAtMs": null, "reason": "Purged. Not checked since."}
DELETE FROM timeline_events    WHERE repo_id = :repo;
DELETE FROM hold_acks          WHERE repo_id = :repo;
DELETE FROM control_commands   WHERE repo_id = :repo;
DELETE FROM holds              WHERE repo_id = :repo;
DELETE FROM ingest_credentials WHERE repo_id = :repo;
DELETE FROM idempotency_keys   WHERE repo_id = :repo;
DELETE FROM spend_events       WHERE repo_id = :repo;
DELETE FROM checks             WHERE repo_id = :repo;
DELETE FROM changed_paths      WHERE repo_id = :repo;
DELETE FROM escalations        WHERE repo_id = :repo;
DELETE FROM merges             WHERE repo_id = :repo;
DELETE FROM sessions           WHERE repo_id = :repo;
DELETE FROM repo_health        WHERE repo_id = :repo;
DELETE FROM tasks              WHERE repo_id = :repo;
UPDATE repos SET
  audit_branch_protection = :not_checked, audit_merge_queue     = :not_checked, audit_ci_configured = :not_checked,
  audit_ungated_bots      = :not_checked, audit_personal_merges = :not_checked, ungated_bot_logins  = '[]',
  merges_covered_from     = NULL,         merges_covered_to     = NULL,         updated_at          = :now
WHERE id = :repo;
```

| Question | Answer |
|---|---|
| Active hold of the repository or of one of its tasks | The purge is refused. Release it first. |
| Active fleet hold | Not a reason to refuse. It stays, and it covers the new cards. |
| Open escalation of the repository | The purge is refused. |
| The `repos` row | Stays, with its policy, thresholds and what `repo add` found. What was collected later goes back to the start: the five audit values, the bot logins and the covered period of the merges. |
| `audit_log` | Every row stays. The purge adds one: actor `cli`, channel `local_socket`, action `repo_purged`. |
| Rows of other repositories | Untouched, also when one of their sessions was in this repository before (section 5.2). Their spend figures stay too, and the next increase of such a session is still right (section 5.5). |
| A session that is on a card of this repository | The purge forgets the session. At its next event it is a new one, and its first spend row counts in full (section 5.5). |
| After the commit | `PRAGMA wal_checkpoint(TRUNCATE)`, so that neither the log nor an old page of the file holds the deleted text. The pragma waits for readers as long as the busy timeout, 5 seconds. |
| It answers busy 1 | Another program reads the database. The purge is done and stays done, exit status 0. The command adds: `the deleted text may still be in the database files, because another program has them open; close it, then stop and start signalbox`. |
| The shadow directory | After the commit the daemon removes `shadow/<repo id>` with all that is below it, and follows no symbolic link while it does so. Section 3.7 of the [collectors spec](../collectors/spec.md) says which lock a removal takes. The directory holds copies of the index, and with them the file names of the repository. |
| The removal fails | The purge is done and stays done, exit status 0. The command adds: `the shadow directory of the repository could not be removed; stop signalbox and delete shadow/<repo id> in the data directory`. |

Run for this document: with an open `sqlite3` the pragma came back after 5 seconds with busy 1, and the text was still
in the main file. When that program had ended and the daemon had closed its handles, no copy was left.

**What a purge leaves.** The command says this before it asks for the confirmation:

| Place | What stays | Way out |
|---|---|---|
| `backups/`, and every copy a person made | All the rows | Delete the files by hand |
| The `damaged-` directories and a `restored.db` that a restore left (section 8.3) | All the rows | Delete them by hand |
| `audit_log` | What was asked, note, reason, old and new value of each action on the repository, after redaction | None. The log is append-only. |
| `signalbox.log`, `signalbox.log.1` | Lines about the repository, after redaction | Stop the daemon and delete the files |

A registered repository also gets new cards at the next collector pass, and the collector then makes its shadow
directories again.

## 5. Tables

### 5.1 Tables and their scope

| Table | Migration | Repository scope | Holds |
|---|---|---|---|
| `repos` | 0001 | `id` | Registered repositories with policy, audit values and thresholds |
| `tasks` | 0001 | `repo_id` | One card for each repository, worktree and branch |
| `sessions` | 0002 | `repo_id` | Agent sessions and the card each is attached to |
| `checks` | 0002 | `repo_id` | Check proofs |
| `escalations` | 0002 | `repo_id` | Requests for the operator, with their resolution |
| `timeline_events` | 0002 | `repo_id`, null for a fleet event | What happened |
| `changed_paths` | 0002 | `repo_id` | The changed-path set of each task, with a mark whether a path is committed, uncommitted or both |
| `audit_log` | 0002 | `repo_id`, null for a fleet action and for a refusal whose target does not exist | What was decided and by whom |
| `holds` | 0003 | `repo_id`, null for a fleet hold | Pauses and kills, in force and released |
| `hold_acks` | 0003 | `repo_id` | Which task confirmed which hold |
| `control_state` | 0003 | Global: one counter orders the holds of every scope, so it cannot belong to one repository. | The control counter |
| `control_commands` | 0003 | `repo_id` | What a runner has to be told, one row for each covered task |
| `idempotency_keys` | 0003 | `repo_id`, null for a fleet request and for a target that does not exist | Answers that a retry gets again |
| `spend_events` | 0003 | `repo_id` | Reported counters over time, and what each report adds to its card |
| `merges` | 0003 | `repo_id` | Merged pull requests |
| `settings` | 0003 | Global: a setting applies to the daemon. A value for one repository is a column of `repos`. | Operator logins, default thresholds |
| `repo_health` | 0003 | `repo_id` | State of the git and of the GitHub collector |
| `ingest_credentials` | 0003 | `repo_id` | Client keys of runners, the card of each, and the hash of its credential |

### 5.2 Rules for all tables

| Rule | Value |
|---|---|
| Strict tables | Every table is `STRICT`: a text in an integer column is an error. |
| Ids | The text form of the wire contract, section 3.2. The store never makes or parses one. |
| Times | `INTEGER`, Unix milliseconds, set by the server. Columns end in `_at`; the two of a period in `_from` and `_to`. |
| Money | `INTEGER`, micro-USD. Columns end in `_micro_usd`. |
| Booleans | `INTEGER` with a check for 0 and 1. |
| Enums | `TEXT` with the wire value. No `CHECK` lists the values (section 4.1). A check names a value only where the rule is about that value, such as `stage <> 'needs_you'`, and then has a name. |
| Lists and small objects | JSON text with a check on its type (section 5.6). A value that a query filters or joins on is a column or a table. |
| Defaults | A default that a policy may change later is written by the insert, from a Go constant. SQL has only the defaults that cannot change: `'[]'`, 0, 1, `'unmanaged'`, `'unknown'`, `'default'` and `''`. |
| Upserts | `INSERT ... ON CONFLICT (...) DO UPDATE`. `REPLACE` is banned in every form: it deletes the old row. M0-31 scans the source for it. |
| Text | Redacted before it reaches the store, by the rules of M0-14. |

**Foreign keys stay inside one repository.** A row of a task refers to it by the pair `(task_id, repo_id)`, so its scope
can never differ from the scope of its task. No foreign key is declared where a row can refer to a row of another
repository, or outlive it:

| Column | Why it has none |
|---|---|
| `spend_events.session_id`, `escalations.session_id`, `sessions.parent_session_id` | A session moves with its working directory, also to a card of another repository. A purge of the repository it moved to must neither fail on these rows nor remove them. |
| The task, session, escalation, hold and command ids of `audit_log` | The audit row stays when the row it names is purged. A refusal can name one that never existed (section 5.4). |

No foreign key has an `ON DELETE` action. Rows leave only by the two jobs of section 4, which name every table, and by
the two collector writes that replace the set of one card (sections 4.3 and 7.4). No foreign key refers to a row of
`checks` or of `changed_paths`, so such a delete cannot fail on another row.

### 5.3 Migration 0001

```sql
-- 0001_init.sql (M0-31)
CREATE TABLE repos (
  id                         TEXT    NOT NULL PRIMARY KEY,
  source                     TEXT    NOT NULL,           -- Source: git, hook, api, simulator
  git_common_dir             TEXT    NOT NULL UNIQUE,    -- canonical path, the identity. Not on the wire.
  display_name               TEXT    NOT NULL,
  local_path                 TEXT    NOT NULL,
  default_branch             TEXT    NOT NULL,
  github_host                TEXT,                       -- the three are null together
  github_owner               TEXT,
  github_name                TEXT,
  registered_at              INTEGER NOT NULL,
  updated_at                 INTEGER NOT NULL,
  -- policy: value, source, time of the last change
  task_budget_micro_usd      INTEGER CHECK (task_budget_micro_usd >= 0),
  task_budget_source         TEXT    NOT NULL DEFAULT 'default',
  task_budget_changed_at     INTEGER,
  daily_budget_micro_usd     INTEGER CHECK (daily_budget_micro_usd >= 0),
  daily_budget_source        TEXT    NOT NULL DEFAULT 'default',
  daily_budget_changed_at    INTEGER,
  protected_globs            TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(protected_globs) = 'array'),
  protected_globs_source     TEXT    NOT NULL DEFAULT 'default',
  protected_globs_changed_at INTEGER,
  require_ci                 INTEGER NOT NULL CHECK (require_ci IN (0, 1)),
  require_ci_source          TEXT    NOT NULL DEFAULT 'default',
  require_ci_changed_at      INTEGER,
  required_checks            TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(required_checks) = 'array'),
  required_checks_source     TEXT    NOT NULL DEFAULT 'default',
  required_checks_changed_at INTEGER,
  loop_threshold             INTEGER NOT NULL CHECK (loop_threshold > 0),
  loop_threshold_source      TEXT    NOT NULL DEFAULT 'default',
  loop_threshold_changed_at  INTEGER,
  overlap_ignore_globs       TEXT    NOT NULL CHECK (json_type(overlap_ignore_globs) = 'array'),
  overlap_ignore_globs_source     TEXT NOT NULL DEFAULT 'default',
  overlap_ignore_globs_changed_at INTEGER,
  -- guardrail audit: one JSON object {value, source, checkedAtMs, reason} for each value
  audit_branch_protection    TEXT    NOT NULL CHECK (json_type(audit_branch_protection) = 'object'),
  audit_merge_queue          TEXT    NOT NULL CHECK (json_type(audit_merge_queue) = 'object'),
  audit_ci_configured        TEXT    NOT NULL CHECK (json_type(audit_ci_configured) = 'object'),
  audit_ungated_bots         TEXT    NOT NULL CHECK (json_type(audit_ungated_bots) = 'object'),
  audit_personal_merges      TEXT    NOT NULL CHECK (json_type(audit_personal_merges) = 'object'),
  ungated_bot_logins         TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(ungated_bot_logins) = 'array'),
  -- thresholds of this repository; null means the global setting. Not on the wire.
  stale_after_ms             INTEGER CHECK (stale_after_ms > 0),
  offline_after_ms           INTEGER CHECK (offline_after_ms > 0),
  -- the period in which `merges` is complete; both null before the first complete listing. Not on the wire.
  merges_covered_from        INTEGER,
  merges_covered_to          INTEGER,
  CHECK ((github_host IS NULL) = (github_owner IS NULL) AND (github_host IS NULL) = (github_name IS NULL)),
  CHECK ((merges_covered_from IS NULL) = (merges_covered_to IS NULL))
) STRICT;

CREATE TABLE tasks (
  id                       TEXT    NOT NULL PRIMARY KEY,
  repo_id                  TEXT    NOT NULL REFERENCES repos (id),
  source                   TEXT    NOT NULL,
  branch                   TEXT    CHECK (branch <> ''),   -- null for a card that is keyed by its path
  worktree_path            TEXT    NOT NULL,
  pair_listed              INTEGER NOT NULL DEFAULT 1 CHECK (pair_listed IN (0, 1)),  -- not on the wire
  head_sha                 TEXT,
  harness                  TEXT    NOT NULL DEFAULT 'unmanaged',
  agent_id                 TEXT,                            -- declared by a runner
  agent_role               TEXT,
  git_author_name          TEXT,
  git_author_email         TEXT,
  github_actor             TEXT,
  is_personal_account      INTEGER CHECK (is_personal_account IN (0, 1)),
  title                    TEXT    NOT NULL,
  stage                    TEXT    NOT NULL CONSTRAINT tasks_stage CHECK (stage <> 'needs_you'),
  control_observed         TEXT,                            -- observed, ack_at and ack_via are null together
  control_requested_at     INTEGER,
  control_ack_at           INTEGER,
  control_ack_via          TEXT,
  control_sequence         INTEGER NOT NULL DEFAULT 0 CHECK (control_sequence >= 0),
  health_flags             TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(health_flags) = 'array'),
  changed_outside_gate     INTEGER NOT NULL DEFAULT 0 CHECK (changed_outside_gate IN (0, 1)),
  outside_gate_paths       TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(outside_gate_paths) = 'array'),
  current_step             TEXT,
  last_action              TEXT,
  last_action_at           INTEGER,
  last_heartbeat_at        INTEGER,
  started_at               INTEGER NOT NULL,
  completed_at             INTEGER,
  updated_at               INTEGER NOT NULL,
  diff_basis               TEXT    NOT NULL DEFAULT 'unknown',
  diff_base_ref            TEXT,
  diff_base_sha            TEXT,
  diff_files_changed       INTEGER CHECK (diff_files_changed >= 0),
  diff_insertions          INTEGER CHECK (diff_insertions >= 0),
  diff_deletions           INTEGER CHECK (diff_deletions >= 0),
  diff_files               TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(diff_files) = 'array'),
  diff_truncated           INTEGER NOT NULL DEFAULT 0 CHECK (diff_truncated IN (0, 1)),
  pr_number                INTEGER,                         -- the five are null together
  pr_url                   TEXT,
  pr_head_sha              TEXT,
  pr_draft                 INTEGER CHECK (pr_draft IN (0, 1)),
  pr_state                 TEXT,                            -- open, merged or closed at the last poll; not on the wire
  pr_required_checks       TEXT    CHECK (json_type(pr_required_checks) = 'array'),  -- null until read; not on the wire
  budget_cap_micro_usd     INTEGER CHECK (budget_cap_micro_usd >= 0),
  skeleton_cost_micro_usd  INTEGER CHECK (skeleton_cost_micro_usd >= 0),  -- M0 only, see section 5.3
  UNIQUE (id, repo_id),
  CHECK ((control_observed IS NULL) = (control_ack_at IS NULL)
     AND (control_observed IS NULL) = (control_ack_via IS NULL)),
  CHECK ((pr_number IS NULL) = (pr_url IS NULL) AND (pr_number IS NULL) = (pr_head_sha IS NULL)
     AND (pr_number IS NULL) = (pr_draft IS NULL) AND (pr_number IS NULL) = (pr_state IS NULL)),
  CHECK (pr_number IS NOT NULL OR pr_required_checks IS NULL)
) STRICT;

CREATE UNIQUE INDEX tasks_card_key ON tasks (repo_id, worktree_path, ifnull(branch, ''));
```

- **Card key.** One card for each repository, worktree and branch (D-06). A card that is keyed by its path has no
  branch, and `UNIQUE` treats two nulls as different, so the index uses `ifnull(branch, '')`. An upsert names the same
  expression in its `ON CONFLICT`. The key covers cards in every stage: a branch that is used again in the same worktree
  gets its old card back (TI-1 and TI-8, section 3.1 of `lifecycle.md`).
- **A key that changes.** A detached worktree that gets a branch keeps its card (TI-7), and a card follows its branch to
  another worktree (TI-11). The collector then updates `branch` or `worktree_path` of the row that it found by its id.
  An upsert with the new pair finds no row under that key and inserts a second card. Run for this document: the update
  leaves one card and the upsert two, and the index refuses an update to a pair that another card has.
- **`pair_listed`** is 1 while the last complete worktree list holds the pair of the card ("listed", section 1.7 of
  `lifecycle.md`). `worktree_removed` is sent when it goes to 0 and `worktree_returned` when it goes back to 1.
- **`pr_state`** is `open`, `merged` or `closed`, as the last poll found the pull request of the card. The poller
  compares the next poll with it and with `pr_number`, so that a merge, a close, a reopening and a pull request that is
  new to the card are each sent once, also after a restart. `pull_request_opened` for a card that is not finished does
  not depend on it: that event is sent while the stored stage is `queued` or `working` (section 6.1 of
  `lifecycle.md`). `lifecycle.md` calls the column `pull_request_state`.
- Each of these two columns is written in the transaction that applies its event. So a restart neither loses the event
  nor sends it twice.
- **`pr_required_checks`** holds the names that GitHub reported as required for the pull request of the card (section
  6.7 of the [collectors spec](../collectors/spec.md)). Null means that the set was not read yet, `[]` that it was read
  and is empty. The names are stored as the collector cleaned them: without control and direction characters, as
  section 9 of the [collectors spec](../collectors/spec.md) says of every check name. They are not cut to the 100
  characters of a proof name, and they are sorted by bytes. M1-24 writes the list in the transaction of its checks
  write (section 7.4). The write that changes `pr_number` sets the column to null in the same statement, so a card
  never holds the set of a former pull request. The time of the last read is not stored: the collector keeps it in
  memory.
- **Values an insert has to give.** Each `audit_*` column starts as unknown: value null, source `not_checked`, no
  time, and a reason. `require_ci`, `loop_threshold` and `overlap_ignore_globs` come from Go constants with the
  defaults of the contract. A simulated repository has made-up absolute paths in `git_common_dir` and `local_path`;
  nothing opens them.
- **Full column sets.** 0002 and 0003 only add tables, so the columns that M2 fills are here from the start.
- **`skeleton_cost_micro_usd`.** The M0 skeleton shows spend on a card (M0-31, M0-39), but sessions and spend events
  arrive with 0002 and 0003. Until M1-09 a heartbeat writes its cost here. From M1-09 on it appends a spend event
  instead, the read model adds those up, and nothing reads or writes this column again. The only databases of that
  time are simulator ones.
- **`outside_gate_paths`** is the set that the cross-check of M2-52 flagged in its last pass: changed paths without an
  approved permission. The next pass is compared with it, so an event is recorded when the set changes, and a restart
  records nothing twice. `changed_outside_gate` stays 1 for the life of the card, also when the set is empty again.
- **`merges_covered_from`, `merges_covered_to`.** The period in which every merge of the repository is in `merges`.
  The first complete listing sets both; a later listing that reaches back to `merges_covered_to` moves only the end;
  one that hit its cap before that sets a new start. A listing that covers everything (section 6.6 of the
  [collectors spec](../collectors/spec.md)) sets the start to 0, the beginning of time, also over a later start, and
  never to the time of the oldest merge. M1-26 names the period in its reason, and M1-29 shows "unknown" while both
  are null.
- **Thresholds.** `stale_after_ms` and `offline_after_ms` override the settings of section 5.7 for one repository. No
  V1 route sets them (M2-18).

### 5.4 Migration 0002

```sql
-- 0002_core.sql (M1-06)
CREATE TABLE sessions (
  id                  TEXT    NOT NULL PRIMARY KEY,
  task_id             TEXT    NOT NULL,                    -- the card it is attached to now
  repo_id             TEXT    NOT NULL,
  source              TEXT    NOT NULL,                    -- hook, api, simulator
  harness             TEXT    NOT NULL,
  harness_session_id  TEXT    NOT NULL,
  client_key          TEXT,                                -- set only for a session of a runner; not on the wire
  parent_session_id   TEXT,                                -- no foreign key, see section 5.2
  agent_id            TEXT,                                -- the harness's subagent id
  agent_type          TEXT,
  declared_agent_id   TEXT,                                -- declared by the runner of the session
  declared_agent_role TEXT,                                -- declared by the runner of the session
  transcript_path     TEXT,                                -- not on the wire
  cwd                 TEXT,
  permission_mode     TEXT,
  model               TEXT,
  hook_version        TEXT,
  cli_version         TEXT,
  turn_state          TEXT    NOT NULL CONSTRAINT sessions_turn_state CHECK (turn_state <> 'none'),
  turn_prompt_id      TEXT,                                -- of the current or last turn; not on the wire
  turn_changed_at     INTEGER,                             -- null while no turn since start or resume; not on the wire
  reported_stage      TEXT,                                -- the last one a runner reported; not on the wire
  started_at          INTEGER NOT NULL,
  last_event_at       INTEGER NOT NULL,
  ended_at            INTEGER,
  -- the newest counters that a spend event has counted, null before the first; written by a trigger (section 5.5)
  counted_cost_micro_usd      INTEGER,
  counted_tokens_input        INTEGER,
  counted_tokens_output       INTEGER,
  counted_tokens_cache_read   INTEGER,
  counted_tokens_cache_write  INTEGER,
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id),
  CONSTRAINT sessions_client_key CHECK ((source <> 'api' OR client_key IS NOT NULL)
     AND (source <> 'hook' OR client_key IS NULL))
) STRICT;

CREATE UNIQUE INDEX sessions_harness_key ON sessions (harness, harness_session_id, ifnull(agent_id, ''))
  WHERE client_key IS NULL;
CREATE UNIQUE INDEX sessions_runner_key ON sessions (client_key, harness_session_id) WHERE client_key IS NOT NULL;
CREATE INDEX sessions_by_task ON sessions (task_id, started_at);
CREATE INDEX sessions_by_repo ON sessions (repo_id);

CREATE TABLE checks (
  id          TEXT    NOT NULL PRIMARY KEY,
  task_id     TEXT    NOT NULL,
  repo_id     TEXT    NOT NULL,
  source      TEXT    NOT NULL,                            -- CheckSource
  name        TEXT    NOT NULL,
  category    TEXT    NOT NULL,
  status      TEXT    NOT NULL,
  required    INTEGER NOT NULL CHECK (required IN (0, 1)),
  commit_sha  TEXT,                                        -- null only for source signalbox
  url         TEXT,
  summary     TEXT    NOT NULL DEFAULT '',
  updated_at  INTEGER NOT NULL,
  UNIQUE (task_id, source, name),
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id)
) STRICT;

CREATE INDEX checks_by_repo ON checks (repo_id);

CREATE TABLE escalations (
  id                       TEXT    NOT NULL PRIMARY KEY,
  scope                    TEXT    NOT NULL,               -- task or repo
  repo_id                  TEXT    NOT NULL REFERENCES repos (id),
  task_id                  TEXT,
  origin                   TEXT    NOT NULL,
  kind                     TEXT    NOT NULL,
  reason                   TEXT    NOT NULL,
  urgency                  TEXT    NOT NULL,
  title                    TEXT    NOT NULL,
  prompt_for_human         TEXT    NOT NULL,
  options                  TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(options) = 'array'),
  suggested_reply          TEXT,
  links                    TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(links) = 'array'),
  request_tool_name        TEXT,                           -- null when the ask is not a tool call
  request_input            TEXT,
  request_input_truncated  INTEGER CHECK (request_input_truncated IN (0, 1)),
  request_cwd              TEXT,
  risk_level               TEXT,                           -- null: no level was assessed
  risk_basis               TEXT,                           -- null exactly when risk_level is
  risk_summary             TEXT    NOT NULL,
  sensitive_paths          TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(sensitive_paths) = 'array'),
  external_side_effects    TEXT    NOT NULL DEFAULT '[]' CHECK (json_type(external_side_effects) = 'array'),
  session_id               TEXT,                           -- the session that asks; no foreign key, see section 5.2
  tool_call_id             TEXT,
  input_hash               TEXT,                           -- set only for the pin of a hook permission
  permission_mode          TEXT,                           -- of the session when it asked. Not on the wire yet.
  client_key               TEXT,                           -- key of a runner's open. Not on the wire.
  tool_outcome             TEXT,                           -- how the released call ended. Not on the wire yet.
  tool_outcome_at          INTEGER,
  expected_head_sha        TEXT,
  gate_deadline_at         INTEGER,
  status                   TEXT    NOT NULL,
  expiry_outcome           TEXT,
  created_at               INTEGER NOT NULL,
  resolved_at              INTEGER,
  expired_at               INTEGER,
  resolution_action        TEXT,
  resolution_option_id     TEXT,
  resolution_note          TEXT,
  resolution_actor         TEXT,
  resolution_reviewed_sha  TEXT,
  resolution_delivered_at  INTEGER,
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id),
  CONSTRAINT escalations_scope CHECK ((scope = 'task') = (task_id IS NOT NULL)),
  CHECK (tool_call_id IS NULL OR session_id IS NOT NULL),
  CHECK (input_hash IS NULL OR tool_call_id IS NOT NULL),
  CHECK (tool_outcome IS NULL OR tool_call_id IS NOT NULL),
  CHECK ((tool_outcome IS NULL) = (tool_outcome_at IS NULL)),
  CHECK ((risk_level IS NULL) = (risk_basis IS NULL)),
  CONSTRAINT escalations_risk_level CHECK (risk_level IS NOT NULL OR kind = 'merge_review'),
  CHECK ((request_tool_name IS NULL) = (request_input IS NULL)
     AND (request_tool_name IS NULL) = (request_input_truncated IS NULL)),
  CONSTRAINT escalations_resolved CHECK ((status = 'resolved') = (resolved_at IS NOT NULL)
     AND (status = 'resolved') = (resolution_action IS NOT NULL)
     AND (status = 'resolved') = (resolution_actor IS NOT NULL)),
  CONSTRAINT escalations_expired CHECK ((status = 'expired') = (expired_at IS NOT NULL)
     AND (status = 'expired') = (expiry_outcome IS NOT NULL))
) STRICT;

CREATE UNIQUE INDEX escalations_tool_call ON escalations (session_id, tool_call_id) WHERE tool_call_id IS NOT NULL;
CREATE UNIQUE INDEX escalations_client_key ON escalations (repo_id, ifnull(task_id, ''), client_key)
  WHERE client_key IS NOT NULL;
CREATE INDEX escalations_by_repo ON escalations (repo_id, created_at, id);
CREATE INDEX escalations_open_by_task ON escalations (task_id, created_at, id) WHERE status = 'open';
CREATE INDEX escalations_deadline ON escalations (gate_deadline_at)
  WHERE status = 'open' AND gate_deadline_at IS NOT NULL;

CREATE TABLE timeline_events (
  id                 TEXT    NOT NULL PRIMARY KEY,
  scope              TEXT    NOT NULL,                     -- task, repo or fleet
  repo_id            TEXT    REFERENCES repos (id),        -- null for scope fleet
  task_id            TEXT,
  type               TEXT    NOT NULL,
  summary            TEXT    NOT NULL,
  escalation_id      TEXT    REFERENCES escalations (id),
  conflict_task_ids  TEXT    CHECK (json_type(conflict_task_ids) = 'array'),  -- lock_conflict only, not on the wire
  created_at         INTEGER NOT NULL,
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id),
  CONSTRAINT timeline_events_fleet CHECK ((scope = 'fleet') = (repo_id IS NULL)),
  CONSTRAINT timeline_events_task CHECK ((scope = 'task') = (task_id IS NOT NULL)),
  CONSTRAINT timeline_events_conflict CHECK ((type = 'lock_conflict') = (conflict_task_ids IS NOT NULL))
) STRICT;

CREATE INDEX timeline_events_by_time ON timeline_events (created_at, id);
CREATE INDEX timeline_events_by_repo ON timeline_events (repo_id, created_at, id);
CREATE INDEX timeline_events_by_task ON timeline_events (task_id, created_at, id);
CREATE INDEX timeline_events_by_escalation ON timeline_events (escalation_id) WHERE escalation_id IS NOT NULL;

CREATE TABLE changed_paths (
  task_id      TEXT    NOT NULL,
  path         TEXT    NOT NULL,                           -- the exact bytes git printed
  repo_id      TEXT    NOT NULL,
  committed    INTEGER NOT NULL CHECK (committed IN (0, 1)),    -- differs from the merge base in a commit
  uncommitted  INTEGER NOT NULL CHECK (uncommitted IN (0, 1)),  -- staged, unstaged or untracked
  PRIMARY KEY (task_id, path),
  CHECK (committed = 1 OR uncommitted = 1),
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX changed_paths_by_repo ON changed_paths (repo_id, path);

CREATE TABLE audit_log (
  id               TEXT    NOT NULL PRIMARY KEY,           -- prefix aud
  occurred_at      INTEGER NOT NULL,                       -- set by the server
  scope            TEXT,                                   -- task, repo or fleet; null: see the table below
  repo_id          TEXT    REFERENCES repos (id),          -- null for scope fleet and for an unknown target
  actor            TEXT    NOT NULL,                       -- set by the server
  channel          TEXT    NOT NULL,                       -- set by the server
  action           TEXT    NOT NULL,
  outcome          TEXT    NOT NULL,                       -- done, refused or system
  result_code      TEXT,                                   -- the error code of a refusal
  -- the next five have no foreign key: a purge removes the rows they name, and a refusal can name an unknown one
  task_id          TEXT,
  session_id       TEXT,
  escalation_id    TEXT,
  hold_id          TEXT,
  command_id       TEXT,
  option_id        TEXT,
  idempotency_key  TEXT,
  request          TEXT,                                   -- what was asked, after redaction
  note             TEXT,
  reason           TEXT,
  field_name       TEXT,                                   -- a policy or budget change: one row for each field
  old_value        TEXT,
  new_value        TEXT,
  pinned_sha       TEXT,
  reviewed_sha     TEXT,
  actual_sha       TEXT,
  check_set        TEXT    CHECK (json_type(check_set) = 'array'),  -- the checks as they stood then
  CONSTRAINT audit_log_fleet CHECK (scope IS NOT 'fleet' OR repo_id IS NULL),
  CONSTRAINT audit_log_repo CHECK (repo_id IS NOT NULL OR scope IS 'fleet' OR outcome = 'refused'),
  CONSTRAINT audit_log_scope CHECK (scope IS NOT NULL OR (repo_id IS NULL AND outcome = 'refused')),
  CONSTRAINT audit_log_task CHECK (scope IS NOT 'task' OR task_id IS NOT NULL)
) STRICT, WITHOUT ROWID;

CREATE INDEX audit_log_by_repo ON audit_log (repo_id, occurred_at, id);
CREATE INDEX audit_log_by_time ON audit_log (occurred_at, id);

CREATE TRIGGER audit_log_no_update BEFORE UPDATE ON audit_log
BEGIN
  SELECT RAISE(ABORT, 'audit_log is append-only: update refused');
END;

CREATE TRIGGER audit_log_no_delete BEFORE DELETE ON audit_log
BEGIN
  SELECT RAISE(ABORT, 'audit_log is append-only: delete refused');
END;

CREATE TRIGGER audit_log_no_replace BEFORE INSERT ON audit_log
WHEN EXISTS (SELECT 1 FROM audit_log WHERE id = NEW.id)
BEGIN
  SELECT RAISE(ABORT, 'audit_log is append-only: replace refused');
END;
```

- **Session key** (SE-1, section 4.1 of `lifecycle.md`). A hook session is known by its harness and its harness id,
  wherever it works, because it moves between cards. A runner chooses its session id itself, and two runners may choose
  the same one, also on one card. So a runner session is known by its client key and its id. A client key has exactly
  one card (section 3.2 of `lifecycle.md`), so such a session never moves. A simulated session has a client key if it
  stands for the session of a runner.
- **Declared identity** (SE-5, section 4.1 of `lifecycle.md`). `declared_agent_id` and `declared_agent_role` hold what
  the runner of the session declared as `agentId` and `agentRole`. A hook session has none. `agent_id` is another
  value: the subagent id of the harness. A null in an upsert leaves the stored value, and a new session of a client
  key starts with the values of the session that the key named before. So a runner keeps its id over a restart and
  never takes over the id of another runner. The card shows the harness, the agent id and the agent role of one
  session, the one that SE-5 picks, and the read model takes all three from that row. `harness`, `agent_id` and
  `agent_role` of `tasks` hold the last agent report. The skeleton of M0 shows them, because it has no sessions. A
  card whose sessions have all moved away shows them too: only a hook session moves, so they are the values of the
  last one (SE-5). The step that attaches a session to a card, at the insert of the session or by a move, also writes
  the harness of that session to `harness` of the card, in the same transaction (section 7.4). So a card that a session
  ever attached to never has `unmanaged` there, and the read model needs no other sign: a card without an attached
  session has a null `agent` while its `harness` is `unmanaged`, and an `agent` object otherwise.
- **Turn.** `turn_prompt_id` is the prompt of the current or last turn; an end that names another one is late (section
  7.1 of `lifecycle.md`). `turn_changed_at` is the time of the last change of `turn_state` or of the last end of a
  turn, whichever is later, and null while the session has had no turn since it started or was resumed.
  `ApplyLifecycle` writes it with the turn table (section 7.2 of `lifecycle.md`). A `session_start` sets it to null,
  unless the session only moved here from another card: then it stays. An event that ends a turn (`turn_stopped`,
  `stop_failure` or `interrupt`, when it is not late) sets it to its own time, also when `turn_state` is `idle`
  already: so does a Stop that is the first event the daemon sees of a session. Any other event sets it only when it
  changes `turn_state`. The awaiting-input item counts its 60 seconds from it, because `last_event_at` moves with
  events that change no turn. `reported_stage` says whether a heartbeat starts a turn (section 7.2 of
  `lifecycle.md`).
- **Escalation keys.** One row exists for each `(session_id, tool_call_id)`, and one for each `client_key` of a card
  (or of the repository when there is no card). A retry finds the row in any status, so a retry that arrives late gets
  the resolution and does not ask the person again (M2-07). The wire member `toolCallPin` is set only if `input_hash`
  is: a runner's open can store the pair as its key without being pinned. A tool call id is stored only with its
  session. The contract refuses an open that names a tool call and no session (section 8.1 of the wire contract), so
  the check on `tool_call_id` refuses no valid request.
- **Risk level.** `risk_level` and `risk_basis` are null together, and only for a merge review: it has no risk level in
  V1 (sections 7.5 and 9.4 of the wire contract). The check `escalations_risk_level` refuses a null level for every
  other kind. `BlastRadius.unassessedReason` has no column: it is one fixed sentence beside a null level (section 6.2).
- **`permission_mode`** of an escalation is the mode of the session when it asked. The contract has the mode on
  `Session` only, where it changes with every event. M1-01 is to add the member (section 12).
- **Tool outcome.** `tool_outcome` says how the call ended that the gate released: `succeeded`, `failed` or
  `not_reported` (working names, M1-01 fixes them). M2-46 finds the row by session and tool call id. When a turn ends,
  it writes `not_reported` for each released call of the session that has none, also after a restart. Null means that
  nothing is known yet.
- **Conflict set.** `conflict_task_ids` is what a `lock_conflict` event recorded, as history. M1-21 compares the next
  pass with the newest one of the task, so a restart records nothing twice. It holds the cards and not the shared
  paths: a pass in which only the paths changed records no event (section 10 of `lifecycle.md`). It is not the list on
  the card, which is computed.
- **`changed_paths.path`** holds the bytes that git printed. Run for this document: the driver stores and returns a
  path that is not valid UTF-8 without a change. On the wire and in the JSON columns such a path has an escaped form
  (section 5.6).
- **`committed`, `uncommitted`** are the marks of section 4.4 of the [collectors spec](../collectors/spec.md).
  `committed` is 1 for a path of the part "Committed" there, `uncommitted` is 1 for a path of the parts "Staged",
  "Unstaged" or "Untracked". A row has at least one of them. M2-12 reads `uncommitted` for the warning "uncommitted
  changes". Neither mark is on the wire.

**The audit log.** The server sets `actor`, `channel` and `occurred_at`; a caller cannot (M1-10). Three triggers
refuse an update, a delete and an insert with an id that exists. The third one holds even on a connection without
`recursive_triggers`: run for this document, `INSERT OR REPLACE` failed with the pragma on and with it off. The pragma
stays required, because it is what makes the delete trigger see a replace.

**A refusal whose target does not exist** is an answer like any other, as long as the request names something that
has the form of an id: for a request that it runs, M2-10 stores the audit row and, where the request has a key, the
key with the answer. A foreign key cannot hold the id that was asked for, so the row says what is known:

| The request names | `scope` | Ids |
|---|---|---|
| An unknown repository | `repo` | `repo_id` null; the id is in `request` |
| An unknown task | `task` | `task_id` as asked; `repo_id` null |
| An unknown escalation, hold or command | null | Its own column as asked; `repo_id` null |
| Something that does not have the form of an id | null | All null; the text is in `request` |

Every other row has a scope, and a repository unless the scope is `fleet`; the checks refuse the rest. In the first
three cases `idempotency_keys.repo_id` is null as well. An acknowledgement of a command or of a hold is not such a
request: it is an ingest request without a key (section 8.1 of the wire contract), and M2-10 does not run it. So its
refusal has no key row, and no other request names a command. Whether an acknowledgement or its refusal leaves an
audit row is for the control-plane spec (M2-01) to define; the schema allows the row above. No code removes a row of
the log (section 4.3), so a row for each refused request would let a runner fill it. A purge does not find these
rows. They hold no collected data, and the key goes after 24 hours.

The fourth case is the exception: no key row is stored. The request checks refuse a malformed id before the action
runs (section 2.2 of `tasks/wire-contract-v1/routes.md`), and such a refusal is never stored under its key (section 2.4
of `routes.md`). How it is audited is for the control-plane spec (M2-01) to define; the schema allows the row above.

Append-only is not tamper-evident. The triggers stop a mistake in the program. Any process that runs as the same user
can open the file, drop the triggers and change a row, and nothing in the database would show it.

### 5.5 Migration 0003

```sql
-- 0003_control.sql (M1-07)
CREATE TABLE holds (
  id                 TEXT    NOT NULL PRIMARY KEY,
  scope              TEXT    NOT NULL,                     -- task, repo or fleet
  repo_id            TEXT    REFERENCES repos (id),        -- null for scope fleet
  task_id            TEXT,
  reason             TEXT    NOT NULL,
  stop_meaning       TEXT    NOT NULL,
  actor              TEXT    NOT NULL,
  note               TEXT,
  created_at         INTEGER NOT NULL,
  sequence           INTEGER NOT NULL CHECK (sequence > 0),  -- control counter when it was applied
  released_at        INTEGER,                              -- null while the hold is in force
  released_by        TEXT,
  released_sequence  INTEGER,
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id),
  CONSTRAINT holds_fleet CHECK ((scope = 'fleet') = (repo_id IS NULL)),
  CONSTRAINT holds_task CHECK ((scope = 'task') = (task_id IS NOT NULL)),
  CHECK ((released_at IS NULL) = (released_by IS NULL) AND (released_at IS NULL) = (released_sequence IS NULL)),
  CHECK (released_sequence > sequence)
) STRICT;

CREATE INDEX holds_in_force ON holds (scope, repo_id, task_id) WHERE released_at IS NULL;
CREATE INDEX holds_by_repo ON holds (repo_id, created_at);

CREATE TABLE hold_acks (
  hold_id  TEXT    NOT NULL REFERENCES holds (id),
  task_id  TEXT    NOT NULL,
  repo_id  TEXT    NOT NULL,
  ack_at   INTEGER NOT NULL,
  ack_via  TEXT    NOT NULL,
  PRIMARY KEY (hold_id, task_id),
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX hold_acks_by_repo ON hold_acks (repo_id, task_id);

CREATE TABLE control_state (                               -- one row, written at the start of a daemon with M2-14
  id                 INTEGER NOT NULL PRIMARY KEY CHECK (id = 1),
  counter            INTEGER NOT NULL CHECK (counter >= 0),
  freeze_sequence    INTEGER NOT NULL CHECK (freeze_sequence BETWEEN 0 AND counter),
  freeze_updated_at  INTEGER                               -- null until a repo or fleet hold changed
) STRICT;

CREATE TRIGGER control_state_never_falls BEFORE UPDATE ON control_state
WHEN NEW.counter < OLD.counter OR NEW.freeze_sequence < OLD.freeze_sequence
BEGIN
  SELECT RAISE(ABORT, 'control_state: the control counter never falls');
END;

CREATE TRIGGER control_state_no_delete BEFORE DELETE ON control_state
BEGIN
  SELECT RAISE(ABORT, 'control_state: the control counter is never removed');
END;

CREATE TABLE control_commands (
  id            TEXT    NOT NULL PRIMARY KEY,
  task_id       TEXT    NOT NULL,
  repo_id       TEXT    NOT NULL,
  sequence      INTEGER NOT NULL CHECK (sequence > 0),
  intent        TEXT    NOT NULL,
  stop_meaning  TEXT,
  hold_id       TEXT    REFERENCES holds (id),
  created_at    INTEGER NOT NULL,
  expires_at    INTEGER NOT NULL,
  ack_at        INTEGER,
  ack_via       TEXT,
  UNIQUE (task_id, sequence),
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id),
  CHECK ((ack_at IS NULL) = (ack_via IS NULL))
) STRICT;

CREATE INDEX control_commands_by_repo ON control_commands (repo_id);
CREATE INDEX control_commands_by_expiry ON control_commands (expires_at);
CREATE INDEX control_commands_by_hold ON control_commands (hold_id) WHERE hold_id IS NOT NULL;

CREATE TRIGGER control_commands_sequence_rises BEFORE INSERT ON control_commands
WHEN NEW.sequence <= (SELECT max(sequence) FROM control_commands WHERE task_id = NEW.task_id)
BEGIN
  SELECT RAISE(ABORT, 'control_commands: the sequence of a task must rise');
END;

CREATE TABLE idempotency_keys (
  key           TEXT    NOT NULL PRIMARY KEY,
  repo_id       TEXT    REFERENCES repos (id),             -- null for a fleet request or an unknown target
  request_hash  TEXT    NOT NULL,
  status_code   INTEGER NOT NULL,
  body          TEXT    NOT NULL,                          -- the answer as it was sent, after redaction
  created_at    INTEGER NOT NULL,
  expires_at    INTEGER NOT NULL
) STRICT;

CREATE INDEX idempotency_keys_by_expiry ON idempotency_keys (expires_at);
CREATE INDEX idempotency_keys_by_repo ON idempotency_keys (repo_id) WHERE repo_id IS NOT NULL;

CREATE TABLE spend_events (
  seq                 INTEGER NOT NULL PRIMARY KEY,        -- order of insertion; no wire id
  session_id          TEXT    NOT NULL,                    -- no foreign key, see section 5.2
  task_id             TEXT    NOT NULL,                    -- the card of the session when the event arrived
  repo_id             TEXT    NOT NULL,
  recorded_at         INTEGER NOT NULL,
  source              TEXT    NOT NULL CONSTRAINT spend_events_source CHECK (source <> 'none'),
  -- the counters, cumulative for the session; the four token classes are null together
  cost_micro_usd      INTEGER CHECK (cost_micro_usd >= 0),
  tokens_input        INTEGER CHECK (tokens_input >= 0),
  tokens_output       INTEGER CHECK (tokens_output >= 0),
  tokens_cache_read   INTEGER CHECK (tokens_cache_read >= 0),
  tokens_cache_write  INTEGER CHECK (tokens_cache_write >= 0),
  -- what this row adds to its card, for each counter; null where the counter is null
  cost_increment_micro_usd      INTEGER CHECK (cost_increment_micro_usd >= 0),
  tokens_input_increment        INTEGER CHECK (tokens_input_increment >= 0),
  tokens_output_increment       INTEGER CHECK (tokens_output_increment >= 0),
  tokens_cache_read_increment   INTEGER CHECK (tokens_cache_read_increment >= 0),
  tokens_cache_write_increment  INTEGER CHECK (tokens_cache_write_increment >= 0),
  reason              TEXT,                                -- why cost_micro_usd is null
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id),
  CHECK ((tokens_input IS NULL) = (tokens_output IS NULL) AND (tokens_input IS NULL) = (tokens_cache_read IS NULL)
     AND (tokens_input IS NULL) = (tokens_cache_write IS NULL)),
  CHECK (cost_micro_usd IS NOT NULL OR tokens_input IS NOT NULL),
  CHECK ((cost_micro_usd IS NULL) = (cost_increment_micro_usd IS NULL)
     AND (tokens_input IS NULL) = (tokens_input_increment IS NULL)
     AND (tokens_output IS NULL) = (tokens_output_increment IS NULL)
     AND (tokens_cache_read IS NULL) = (tokens_cache_read_increment IS NULL)
     AND (tokens_cache_write IS NULL) = (tokens_cache_write_increment IS NULL))
) STRICT;

CREATE INDEX spend_events_by_task ON spend_events (task_id, session_id, seq);
CREATE INDEX spend_events_by_repo ON spend_events (repo_id, recorded_at);

CREATE TRIGGER spend_events_on_card BEFORE INSERT ON spend_events
WHEN NOT EXISTS (SELECT 1 FROM sessions
                 WHERE id = NEW.session_id AND task_id = NEW.task_id AND repo_id = NEW.repo_id)
BEGIN
  SELECT RAISE(ABORT, 'spend_events: the session is not on this card');
END;

CREATE TRIGGER spend_events_never_fall BEFORE INSERT ON spend_events
WHEN EXISTS (SELECT 1 FROM sessions WHERE id = NEW.session_id AND (
       NEW.cost_micro_usd     < counted_cost_micro_usd
    OR NEW.tokens_input       < counted_tokens_input
    OR NEW.tokens_output      < counted_tokens_output
    OR NEW.tokens_cache_read  < counted_tokens_cache_read
    OR NEW.tokens_cache_write < counted_tokens_cache_write))
BEGIN
  SELECT RAISE(ABORT, 'spend_events: a cumulative value fell inside one session');
END;

CREATE TRIGGER spend_events_increment BEFORE INSERT ON spend_events
WHEN EXISTS (SELECT 1 FROM sessions WHERE id = NEW.session_id AND (
       NEW.cost_increment_micro_usd     <> NEW.cost_micro_usd     - ifnull(counted_cost_micro_usd, 0)
    OR NEW.tokens_input_increment       <> NEW.tokens_input       - ifnull(counted_tokens_input, 0)
    OR NEW.tokens_output_increment      <> NEW.tokens_output      - ifnull(counted_tokens_output, 0)
    OR NEW.tokens_cache_read_increment  <> NEW.tokens_cache_read  - ifnull(counted_tokens_cache_read, 0)
    OR NEW.tokens_cache_write_increment <> NEW.tokens_cache_write - ifnull(counted_tokens_cache_write, 0)))
BEGIN
  SELECT RAISE(ABORT, 'spend_events: an increment is not the difference from the last counted value');
END;

CREATE TRIGGER spend_events_count AFTER INSERT ON spend_events
BEGIN
  UPDATE sessions SET
    counted_cost_micro_usd     = ifnull(NEW.cost_micro_usd, counted_cost_micro_usd),
    counted_tokens_input       = ifnull(NEW.tokens_input, counted_tokens_input),
    counted_tokens_output      = ifnull(NEW.tokens_output, counted_tokens_output),
    counted_tokens_cache_read  = ifnull(NEW.tokens_cache_read, counted_tokens_cache_read),
    counted_tokens_cache_write = ifnull(NEW.tokens_cache_write, counted_tokens_cache_write)
  WHERE id = NEW.session_id;
END;

CREATE TABLE merges (
  repo_id          TEXT    NOT NULL REFERENCES repos (id),
  pr_number        INTEGER NOT NULL,
  task_id          TEXT,                                   -- null: no known worktree had the branch
  pr_created_at    INTEGER NOT NULL,
  merged_at        INTEGER NOT NULL,
  merged_by_login  TEXT,                                   -- null when GitHub names nobody
  recorded_at      INTEGER NOT NULL,
  PRIMARY KEY (repo_id, pr_number),
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id)
) STRICT;

CREATE INDEX merges_by_time ON merges (merged_at);
CREATE INDEX merges_by_task ON merges (task_id) WHERE task_id IS NOT NULL;

CREATE TABLE settings (
  key         TEXT    NOT NULL PRIMARY KEY,
  value       TEXT    NOT NULL CHECK (json_valid(value)),
  source      TEXT    NOT NULL,                            -- detected or operator
  updated_at  INTEGER NOT NULL
) STRICT;

CREATE TABLE repo_health (
  repo_id          TEXT    NOT NULL REFERENCES repos (id),
  source           TEXT    NOT NULL,                       -- git or github
  state            TEXT    NOT NULL,                       -- CollectorState
  reason           TEXT,
  last_success_at  INTEGER,
  last_attempt_at  INTEGER,
  updated_at       INTEGER NOT NULL,
  PRIMARY KEY (repo_id, source),
  CONSTRAINT repo_health_reason CHECK (state <> 'ok' OR reason IS NULL)
) STRICT, WITHOUT ROWID;

CREATE TABLE ingest_credentials (
  client_key          TEXT    NOT NULL PRIMARY KEY,        -- belongs to exactly one card
  task_id             TEXT    NOT NULL,
  repo_id             TEXT    NOT NULL,
  credential_hash     TEXT    NOT NULL UNIQUE,             -- never the credential
  current_session_id  TEXT    REFERENCES sessions (id),    -- the session the latest upsert of this key named
  created_at          INTEGER NOT NULL,
  FOREIGN KEY (task_id, repo_id) REFERENCES tasks (id, repo_id)
) STRICT, WITHOUT ROWID;

CREATE INDEX ingest_credentials_by_repo ON ingest_credentials (repo_id, task_id);
```

- **What a card costs** is the sum of the increments of the spend rows with its `task_id`, and so is each of its four
  token classes: the first query below this list (section 4.3 of `lifecycle.md`, section 7.3 of the wire contract). It
  is not the newest counters of the sessions that are on the card now. What a session spent before it moved stays with
  the card it was spent on, and the budget of the next card does not see it.
- **Counters and increments.** A sender reports cumulative counters. The key under which one may not fall is the
  **session**, not the task: a second session on the same card counts from zero. The newest values are in the
  `counted_*` columns of the row in `sessions`. A trigger takes them over from each new spend row, so no Go code writes
  them. Three more triggers refuse a row that breaks one of these rules, for the cost or for a token class:
  - `task_id` and `repo_id` name the card that the session is on when the event arrives.
  - No counter is below its counted value. Equal values pass. A null cost is not compared.
  - Each increment is the difference from the counted value, or from 0 if there is none. The writer computes it.
- **The first row of a session** counts in full, on the card and on the day it arrives. What a session cost before
  Signalbox saw it falls there.
- **After a purge.** The counted values stand on the row of the session and not only in its spend rows, because that
  row moves with the session. A purge of the repository it came from removes the earlier spend rows and leaves these
  values, so the next increase is right, also when no spend row of the session is left. A purge of the repository the
  session **is** on forgets the session with its counters. At its next event it is a new session, whose first row counts
  in full, also what it had spent in another repository.
- **Spend rows are complete.** When a report leaves out the cost or the tokens, the writer copies the counted value of
  the session into the new row, with the increment 0. A cost becomes null only with a `reason`: the model has no price,
  or the session never reported a cost. The next row with a cost counts from the last known one.
- **An unknown cost.** `costMicroUsd` of a card is null when the newest row of one of its sessions on this card has no
  cost, with the `reason` of that row. The token classes have the same rule of their own: all four are null when the
  newest row of one of its sessions on this card has null token columns. In both cases the sum of the first query
  below leaves a part out, so the card does not carry it (section 7.3 of the wire contract).
- **Spend of a day and a repository** is a sum of the same increments: the second query below. An increment belongs to
  the repository of its row, also after the session has moved, so a purge changes no figure of another repository.
- **Control counter.** One counter for the daemon, which rises with every hold applied or released (section 7.4 of the
  wire contract). It has its own row because no other row keeps it: commands expire, and a purge removes holds. The
  two triggers refuse a fall and a removal. Without a row the counter and the freeze sequence are 0. While
  `freeze_updated_at` is null, `FreezeState.updatedAt` is the start time of the daemon.
- **Limit of these two triggers.** They cover `UPDATE` and `DELETE`: run for this document on `sqlite3` 3.54.1, an
  `INSERT OR REPLACE` lowers the counter without an error on a connection without `recursive_triggers`, and is refused
  with that pragma on. So this guard depends on the pragma, which the daemon reads back at start-up (section 3.2);
  `audit_log` has a third trigger for exactly this case (section 5.4).
- **The counter at a start.** Restoring a backup brings back an old counter, or none if the backup has version 2.
  Values that were given out would then be given out again, and a runner whose cursor is ahead would miss the commands
  of new holds. So every start raises the counter to the clock, in Unix milliseconds, before the listener opens
  (third query below). A hold change adds one, so the counter stays behind the clock unless there are more than a
  thousand changes a second. The next start is therefore above every value given out before. A clock that was set back
  changes nothing: the counter never falls. `FreezeState.sequence` takes a value only at a hold change.
  `Control.sequence` and `Control.requestedAt` take a value together, at two moments. The first is a hold change that
  affects their task, also when the desired state stays the same. A hold of scope `repo` or `fleet` affects every
  task of its scope, a finished one included. The write sets `control_sequence` to the value of the counter and
  `control_requested_at` to the time of the change, and it sets `control_observed`, `control_ack_at` and
  `control_ack_via` to null, because nothing has confirmed the holds as they are now. The second is the creation of a
  card while a repo or fleet hold covers it: the insert sets `control_sequence` to the value of the counter and
  `control_requested_at` to the time of creation, in one transaction with the command that M2-14 queues for the new
  card. Section 7.4 of the wire contract has these rules, and it says that a start raises the counter. A restart alone
  changes none of these columns, so it does not make an operator's view stale.
- **Released holds** keep their row. "In force" means `released_at IS NULL`.
- **Acknowledgement of a standing hold.** A hold can still cover a task when its command has expired. `hold_acks`
  records the acknowledgement by hold and task. The same transaction sets the `control_*` columns of the task, which
  the card shows. A later acknowledgement of the same hold by the same task keeps that row, whose key is hold and task,
  and sets `control_observed`, `control_ack_at` and `control_ack_via` again when a hold change has set them to null
  since. An acknowledgement of a command that names a hold writes both as well, so a later question "who confirmed this
  freeze" has one answer. Which acknowledgement of a command sets the `control_*` columns when a later hold change has
  followed that command is for the control-plane spec (M2-01) to say (section 16 of the wire contract). An
  acknowledgement of a `resume` without a hold, which follows the last release, writes the `control_*` columns alone:
  there is no hold to record it for.
- **Commands** carry the value of the counter as their sequence. A fleet hold gives every covered task a row with the
  same sequence, so the sequence is unique for a task and not for the table.
- **Merges** have a null task when no known worktree had the branch.
- **Health.** The git and the GitHub collector each write their own row, so a good git pass cannot clear a GitHub
  reason. A missing row reads as `unavailable` with the reason "No collector pass has finished yet" and without times.
- **Credentials.** One for each client key, issued on the first upsert of the key, also when the card existed. A client
  key belongs to exactly one card, and a card can have several (rows 2 to 4 in section 3.2 of `lifecycle.md`). Only the
  hash is stored. `current_session_id` is the session that a heartbeat without a session id means.

```sql
-- what one card cost, and its tokens by class
SELECT sum(cost_increment_micro_usd), sum(tokens_input_increment), sum(tokens_output_increment),
       sum(tokens_cache_read_increment), sum(tokens_cache_write_increment)
FROM spend_events WHERE repo_id = :repo AND task_id = :task;
```

```sql
-- spend of each repository from :from up to, not including, :to
SELECT repo_id, sum(cost_increment_micro_usd) FROM spend_events
WHERE recorded_at >= :from AND recorded_at < :to AND cost_increment_micro_usd IS NOT NULL
GROUP BY repo_id;
```

```sql
-- at every start, after the migrations; :now is the clock in Unix milliseconds
INSERT INTO control_state (id, counter, freeze_sequence) VALUES (1, :now, 0)
ON CONFLICT (id) DO UPDATE SET counter = max(counter, excluded.counter);
```

### 5.6 JSON columns

Members have the names of the wire type. A time inside JSON is an integer whose name ends in `Ms`.

| Column | Content |
|---|---|
| `repos.audit_*` | One audit value: `value` (true, false or null), `source`, `checkedAtMs` (or null), `reason` (or null) |
| `repos.protected_globs`, `required_checks`, `overlap_ignore_globs`, `ungated_bot_logins` | List of strings, in the order saved |
| `tasks.health_flags` | List of `HealthState` values, without `healthy`, in enum order |
| `tasks.diff_files` | List of `DiffFile` |
| `tasks.outside_gate_paths` | List of paths, sorted |
| `tasks.pr_required_checks` | List of check names, without control and direction characters and not cut, sorted by bytes. Null until the set was read |
| `escalations.options`, `links` | Lists of `EscalationOption` and `EscalationLink` |
| `escalations.sensitive_paths`, `external_side_effects` | Lists of strings. A repository path in `sensitive_paths` has the escaped form of the paragraph below |
| `timeline_events.conflict_task_ids` | List of task ids, sorted |
| `audit_log.check_set` | List of `{name, source, status, commitSha}`, sorted by name and source |
| `settings.value` | See section 5.7 |

**Paths in JSON.** Git can print a path that is not valid UTF-8, and JSON cannot hold it: `encoding/json/v2` refused
such a string (run with Go 1.27.5). `changed_paths.path` keeps the bytes. A path that the daemon writes into
`diff_files`, `outside_gate_paths` or `escalations.sensitive_paths` has the escaped form of section 4.8 of the
[collectors spec](../collectors/spec.md), which is also the form on the wire. So one file name cannot fail the whole
patch of a card or the row of an escalation.

```json
{
  "audit_ci_configured": {
    "value": null, "source": "not_checked", "checkedAtMs": null, "reason": "No check runs have been read yet"
  },
  "check_set": [
    {
      "name": "unit-tests", "source": "github", "status": "pass",
      "commitSha": "46673dd0000000000000000000000000000000aa"
    }
  ]
}
```

### 5.7 Settings

| Key | Value | Without a row | Written by | Read by |
|---|---|---|---|---|
| `operator_github_logins` | List of logins | Unknown: `isPersonalAccount` is null | M1-26, once, source `detected` | M1-26 |
| `stale_after_ms` | Integer | 300000 (5 minutes) | No V1 task | M2-18 |
| `offline_after_ms` | Integer | 900000 (15 minutes) | No V1 task | M2-18 |
| `enforcement_window_ms` | Integer | The default of the hook spec (M2-39) | No V1 task | M2-51 |

No V1 route or command changes a setting. A person who wants another value stops the daemon and writes the row with
`sqlite3`, source `operator`. An unknown key is ignored.

### 5.8 Tables that come later

`transcript_chunks` (M3-08) and the read offsets of the inbox files (M3-07) arrive with their epics, as additive
migrations. V1 does not create them, and M1-07 tests that they are absent.

## 6. Contract members

### 6.1 Contract members and their columns

"By name" means the member in snake case: `lastActionAt` is `last_action_at`, `budgetCapMicroUsd` is
`budget_cap_micro_usd`. "Nested" members are the types of other rows of this table.

| Type | Table | By name | Under another name | Not a column of its own |
|---|---|---|---|---|
| `Repo` | `repos` | `id`, `displayName`, `localPath`, `defaultBranch`, `registeredAt` | - | `github` (nested), `policy` (nested), `audit` (nested) |
| `RepoGitHub` | `repos` | - | `host`: `github_host`, `owner`: `github_owner`, `name`: `github_name` | - |
| `RepoPolicy` | `repos` | - | - | `taskBudget` (nested), `dailyBudget` (nested), `protectedGlobs` (nested), `requireCiForMerge` (nested), `requiredChecks` (nested), `loopThreshold` (nested), `overlapIgnoreGlobs` (nested) |
| `PolicyMoney` | `repos` | - | `valueMicroUsd`: `task_budget_micro_usd`, `source`: `task_budget_source`, `changedAt`: `task_budget_changed_at`; the same with `daily_budget_` | - |
| `PolicyFlag` | `repos` | - | `value`: `require_ci`, `source`: `require_ci_source`, `changedAt`: `require_ci_changed_at` | - |
| `PolicyCount` | `repos` | - | `value`: `loop_threshold`, `source`: `loop_threshold_source`, `changedAt`: `loop_threshold_changed_at` | - |
| `PolicyList` | `repos` | - | `value`: `protected_globs`, `source`: `protected_globs_source`, `changedAt`: `protected_globs_changed_at`; the same with `required_checks` and `overlap_ignore_globs` | - |
| `RepoAudit` | `repos` | - | `hasBranchProtection`: `audit_branch_protection`, `hasMergeQueue`: `audit_merge_queue`, `ciConfigured`: `audit_ci_configured`, `ungatedBotsDetected`: `audit_ungated_bots`, `ungatedBots`: `ungated_bot_logins`, `personalLoginMergesDetected`: `audit_personal_merges` | - |
| `AuditValue` | `repos` | - | - | `value` (JSON), `source` (JSON), `checkedAt` (JSON), `reason` (JSON) |
| `RepoHealth` | `repo_health` | `repoId`, `updatedAt` | - | `git` (nested), `github` (nested) |
| `CollectorHealth` | `repo_health` | `state`, `reason`, `lastSuccessAt`, `lastAttemptAt` | - | - |
| `TaskCard` | `tasks` | `id`, `repoId`, `source`, `branch`, `worktreePath`, `headSha`, `harness`, `title`, `stage`, `healthFlags`, `currentStep`, `lastAction`, `lastActionAt`, `lastHeartbeatAt`, `startedAt`, `completedAt`, `budgetCapMicroUsd` | - | `agent` (nested), `sessions` (nested), `control` (nested), `enforcement` (nested), `checks` (nested), `diffStat` (nested), `pullRequest` (nested), `cost` (nested) |
| `AgentIdentity` | `tasks` | `agentId`, `agentRole`, `gitAuthorName`, `gitAuthorEmail`, `githubActor`, `isPersonalAccount` | - | - |
| `Session` | `sessions` | `id`, `taskId`, `repoId`, `harness`, `harnessSessionId`, `source`, `parentSessionId`, `agentId`, `agentType`, `cwd`, `permissionMode`, `model`, `turnState`, `startedAt`, `lastEventAt`, `endedAt` | - | `evidence` (nested) |
| `EnforcementEvidence` | `sessions` | `hookVersion`, `cliVersion` | - | - |
| `Enforcement` | `tasks` | `changedOutsideGate` | - | - |
| `PullRequest` | `tasks` | - | `number`: `pr_number`, `url`: `pr_url`, `headSha`: `pr_head_sha`, `draft`: `pr_draft` | - |
| `Cost` | `spend_events` | `source`, `reason` | `costMicroUsd`: `cost_increment_micro_usd`, `updatedAt`: `recorded_at` | `tokens` (nested) |
| `TokenCounts` | `spend_events` | - | `input`: `tokens_input_increment`, `output`: `tokens_output_increment`, `cacheRead`: `tokens_cache_read_increment`, `cacheWrite`: `tokens_cache_write_increment` | - |
| `Control` | `tasks` | - | `observed`: `control_observed`, `requestedAt`: `control_requested_at`, `ackAt`: `control_ack_at`, `ackVia`: `control_ack_via`, `sequence`: `control_sequence` | - |
| `Hold` | `holds` | `id`, `scope`, `repoId`, `taskId`, `reason`, `stopMeaning`, `actor`, `note`, `createdAt` | - | - |
| `FreezeState` | `control_state` | - | `sequence`: `freeze_sequence`, `updatedAt`: `freeze_updated_at` | - |
| `ControlCommand` | `control_commands` | `id`, `taskId`, `sequence`, `intent`, `stopMeaning`, `holdId`, `createdAt`, `expiresAt`, `ackAt`, `ackVia` | - | - |
| `CheckProof` | `checks` | `id`, `taskId`, `name`, `category`, `status`, `source`, `required`, `commitSha`, `url`, `summary`, `updatedAt` | - | - |
| `DiffStat` | `tasks` | - | `basis`: `diff_basis`, `baseRef`: `diff_base_ref`, `baseSha`: `diff_base_sha`, `filesChanged`: `diff_files_changed`, `insertions`: `diff_insertions`, `deletions`: `diff_deletions`, `files`: `diff_files`, `truncated`: `diff_truncated` | - |
| `DiffFile` | `tasks` | - | - | `path` (JSON), `oldPath` (JSON), `status` (JSON), `insertions` (JSON), `deletions` (JSON), `binary` (JSON) |
| `Escalation` | `escalations` | `id`, `scope`, `taskId`, `repoId`, `origin`, `kind`, `reason`, `urgency`, `title`, `promptForHuman`, `options`, `suggestedReply`, `links`, `expectedHeadSha`, `gateDeadlineAt`, `status`, `expiryOutcome`, `createdAt`, `resolvedAt`, `expiredAt` | - | `request` (nested), `blastRadius` (nested), `toolCallPin` (nested), `resolution` (nested) |
| `EscalationOption` | `escalations` | - | - | `id` (JSON), `label` (JSON), `action` (JSON), `payload` (JSON), `style` (JSON), `effect` (JSON), `budgetCapMicroUsd` (JSON) |
| `EscalationLink` | `escalations` | - | - | `label` (JSON), `url` (JSON) |
| `EscalationRequest` | `escalations` | - | `toolName`: `request_tool_name`, `input`: `request_input`, `inputTruncated`: `request_input_truncated`, `cwd`: `request_cwd` | - |
| `BlastRadius` | `escalations` | `riskLevel`, `externalSideEffects` | `basis`: `risk_basis`, `summary`: `risk_summary`, `sensitivePathsTouched`: `sensitive_paths` | - |
| `ToolCallPin` | `escalations` | `sessionId`, `toolCallId`, `inputHash` | - | - |
| `EscalationResolution` | `escalations` | - | `action`: `resolution_action`, `optionId`: `resolution_option_id`, `note`: `resolution_note`, `actor`: `resolution_actor`, `reviewedHeadSha`: `resolution_reviewed_sha`, `deliveredAt`: `resolution_delivered_at` | - |
| `TimelineEvent` | `timeline_events` | `id`, `scope`, `repoId`, `taskId`, `type`, `summary`, `escalationId`, `createdAt` | - | - |

`RepoHealth.updatedAt` is the later one of the two rows, or the only one. With no row, which is so before the first
pass and after a purge, it is `repos.registered_at`. `Cost` is computed over the spend rows of the card (section 5.5):
the cost and the token classes are sums of increments, `updatedAt` is the time of the newest row, and `source` is the
weakest one among them. A blast radius is stored for an escalation only: it is what the person saw when deciding.
`TaskCard.harness`, `AgentIdentity.agentId` and `AgentIdentity.agentRole` are an exception to the table. While a card
has an attached session they are read from the session that SE-5 picks: `harness`, `declared_agent_id` and
`declared_agent_role` of `sessions` (section 5.4). The columns of `tasks` are read only for a card without one.
Such a card has a null `agent` while `harness` of `tasks` is `unmanaged`, which says that no session ever attached
to it, and an `agent` object otherwise (section 5.4).

### 6.2 Not stored

These members of the read model have no column. The first two classes are those of section 4.4 of the wire contract.
The third is added here. That section counts as stored whatever its tables do not name, so it counts these four as
well; but the contract fixes their value in V1, and a column could only repeat a constant. The tests of M0-31 and M1-06
that look for a column for each stored member take this section as their list of exceptions.

| Class | Members | Why |
|---|---|---|
| Derived, by the read model (M1-08) and the policy packages | `TaskCard.turnState`, `TaskCard.healthState`, `TaskCard.capabilities`, `TaskCard.blastRadius`, `BlastRadius.unassessedReason`, `TaskCard.openEscalationIds`, `TaskCard.effectiveCapMicroUsd`, `TaskCard.conflictingTaskIds`, `TaskCard.inTaskList`, `Control.desired`, `Control.holds`, `Control.advisoryText`, `Control.heldLabel`, `FreezeState.fleetFrozen`, `FreezeState.holds`, `Enforcement.mode`, `Enforcement.badge`, `Enforcement.lastCheckedAt`, `CheckProof.matchesHead`, `RepoHealth.localOnly`, `Escalation.gate`, `Escalation.resolvable`, `Escalation.allowedActions`, `Escalation.unresolvableReason`, `Escalation.resolutionChannel` | A stored copy could differ from the rows it comes from. The stage `needs_you` is in this class too: the check on `tasks.stage` refuses it. |
| Runtime state | `Escalation.waiterAttached`, `EnforcementEvidence.lastHookEventAt`, `EnforcementEvidence.lastGateEventAt`, `EnforcementEvidence.gateRoundTripSeen`, `EnforcementEvidence.failMode` | True only for the running daemon. |
| Constant in V1 | `RepoPolicy.dailyBudgetEnforced` (false), `RepoPolicy.identityPolicy` (`warn`), `AgentIdentity.tokenScopeSummary` (null), `TaskCard.claimedPaths` (empty) | A column arrives with the feature that sets it. |

**`failMode` gets no column.** Every hook exchange carries it again, and until the first exchange after a start the
badge says `gate_offline` whatever the fail mode was. A stored value could only be an old one. The table of the
contract stands as it is.

Types that are not stored at all: `ServerMeta`, the metric types, `Capability`, `TaskDiff`, `FilePatch`, `MergeGate`,
`GateBlocker`, and every request and response type of the contract's section 8. They are built for one answer.

In memory only, and not on the wire either:

| Value | After a restart |
|---|---|
| Transcript offsets and the ids of the messages already counted (M2-53) | The transcript is read again from its start. The first totals can be below the stored ones; such a row is not written (M2-54). |
| Counters of the loop detector (M2-19) | They start at 0. A loop that goes on is found again after as many failures as the threshold says. |
| The waiter registry (M2-08) and stream clients | A hook or a runner attaches again; a browser gets a new snapshot. |

### 6.3 Stored and not on the wire

| Column | Needed by |
|---|---|
| `repos.git_common_dir`, `repos.source` | Identity of a repository (M1-17) |
| `repos.stale_after_ms`, `offline_after_ms`, `merges_covered_from`, `merges_covered_to` | M2-18; M1-26 and M1-29 |
| `tasks.pair_listed` (`pair_listed` in section 14 of `lifecycle.md`) | M1-18: one `worktree_removed` and one `worktree_returned`, also after a restart |
| `tasks.pr_state` (`pull_request_state` there) | M1-23: a merge, a close and a reopening are each sent once. `pull_request_opened` for a card that is not finished follows the stored stage instead (section 6.1 of `lifecycle.md`) |
| `tasks.pr_required_checks` | M1-24: which checks GitHub requires for the pull request of the card, also when such a check did not report (section 5.3) |
| `tasks.skeleton_cost_micro_usd` | M0-31 and M0-39, until M1-09 (section 5.3) |
| `sessions.client_key` | M2-06: the key of a runner session |
| `sessions.declared_agent_id`, `declared_agent_role` | M1-08: what the card shows as `agentId` and `agentRole` (section 6.1). `Session` has no member for them |
| `sessions.turn_prompt_id` (`turn_prompt_id` there), `turn_changed_at` (`turn_changed_at` there) | M1-12 and M1-48: late events; M2-18: the 60 seconds of the awaiting-input item |
| `sessions.reported_stage` (`reported_stage` there) | M1-12, M2-06: what a heartbeat does to the turn |
| `sessions.counted_*` | The increments of `spend_events` (section 5.5) |
| `sessions.transcript_path` | M2-53 |
| `escalations.permission_mode`, `client_key`; `session_id` and `tool_call_id` without an `input_hash` | M2-48; M2-07 |
| `escalations.tool_outcome`, `tool_outcome_at` | M2-46 |
| `tasks.outside_gate_paths` | M2-52 |
| `timeline_events.conflict_task_ids` | M1-21 |
| `holds.sequence`, `released_at`, `released_by`, `released_sequence` | M2-14 |
| `control_state.counter` | M2-14: the next sequence (section 5.5) |
| `updated_at` of `repos` and `tasks` | A person who looks into the file |
| `changed_paths`, `hold_acks`, `idempotency_keys`, `spend_events`, `merges`, `settings`, `ingest_credentials`, `audit_log` | As sections 5.4 and 5.5 say |

## 7. Store API

### 7.1 Packages

| Package | Holds | May be imported by |
|---|---|---|
| `internal/datadir` | Directory, lock, runtime file, address resolver | `internal/cli`, `internal/client`, `serve` |
| `internal/store` | `Open`, `Close`, the migration runner, scoped queries, `Audit()` | Any package that reads |
| `internal/store/storewrite` | Upserts and other writes. Every function takes a write transaction. | `internal/ingest` only |
| `internal/store/readmodel` | Composes cards and other read-model types (M1-08) | Any package that reads |
| `internal/store/migrations` | The SQL files, `README.md`, the embed directive | `internal/store` |

`internal/store` converts between `domain` types and columns. No other package sees a column name or an integer time.
A key or constraint that fails becomes a typed error of the package, never a driver error.

### 7.2 Scope of a query

- Every query method hangs off a scope: `store.Tasks(repoID)`, `store.Sessions(repoID)` and so on. An empty id is an
  error.
- A read over all repositories starts at `store.AllRepos()`, for example `store.AllRepos().Tasks()`. There is no third
  way.
- `Settings()` and the control counter have no scope, because their tables are global. `Audit()` pages by repository,
  and by `AllRepos()` with the fleet rows and the refusals that have no repository.
- A lookup by id returns "not found" for a row of another repository.
- The timeline and the paged audit read (M1-10) are ordered by time and then by id. Paging is keyset paging on that
  pair, with an opaque cursor. The task, repository and escalation lists have no paging; their order is in section 3.3
  of `routes.md`.

### 7.3 Writes

`internal/ingest` exports one function (working name `Commit`, M0-32). It is the only way to write and the only way to
publish on the stream:

1. Take the ordering mutex.
2. Open an immediate transaction on the writer.
3. Run the function of the caller with a write handle. It names the entities it changed and the tasks that the write
   affects. It builds no card and publishes nothing.
4. Read on the reader which of the affected cards the task list holds. The write is not committed and no other write
   can run, so the reader still sees the store as it was before the write (section 3.1).
5. Commit. On an error or a panic roll back, publish nothing and return the error.
6. Read the changed entities and each affected card after the commit. Leave out the cards that section 3.2 of
   `stream.md` leaves out, publish in the order of that section, then release the mutex. So the stream has the order
   of the commits.

Until M1-49 builds steps 4 and 6, the function of the caller returns the events to publish, built from the stored
rows, and step 6 publishes them as they are (M0-32).

The end of a listing period (section 3.2 of `stream.md`) has no write. It takes the same function with a caller
that changes nothing and names the card. Step 4 then finds the card outside the list already, because the list rule
reads the clock. So the caller says that the list held the card until now, and step 6 publishes it once.

These write through it: the ingest methods (M0-32, M1-09, M1-48), the audit store (M1-10), registration (M1-17),
operator logins (M1-26), `internal/escalation` (M2-08), `actions.Execute` (M2-10), `internal/holds` (M2-14, M2-16),
the scheduler (M2-18), policy and budget (M2-21), spend from transcripts (M2-54), and retention and purge (M2-62). An
import test of M0-32 fails when a package outside `internal/ingest` imports `storewrite`. Migrations are the one
exception: they run before the service exists.

An action and its audit row are in one transaction. If the audit row cannot be written, the action has not happened.
Section 5.4 says what the row of a refusal holds when its target does not exist.

### 7.4 Patches

An upsert takes a patch: a set of columns with values. An insert writes every column, from the patch or its default. A
conflict updates only the columns the patch names, plus `updated_at`. What a source could not read is not in its
patch, so it stays as it was. A JSON column has one writer, which writes the whole list. There are two exceptions:
`health_flags`, and `pr_required_checks`, which the write that changes `pr_number` sets to null.

| Patch | Columns of `tasks` | Written by |
|---|---|---|
| Insert only | `id`, `repo_id`, `source`, `started_at` | M0-32 |
| Git facts | `branch`, `worktree_path`, `pair_listed`, `head_sha`, `git_author_name`, `git_author_email` | M1-18, M1-26 |
| Change facts | All `diff_*` columns, and the rows of `changed_paths` with their two marks | M1-19 |
| Pull request facts | `pr_number`, `pr_url`, `pr_head_sha`, `pr_draft`, `pr_state`, `github_actor`, `is_personal_account` | M1-23, M1-26 |
| Required checks | `pr_required_checks` | M1-24, in the transaction of its checks write. The pull request facts write sets it to null in the statement that changes `pr_number`. |
| Agent report | `harness`, `title`, `agent_id`, `agent_role`, `current_step`, `last_action`, and until M1-09 `skeleton_cost_micro_usd`. The server sets `last_action_at` and `last_heartbeat_at` with it. | M0-32, M2-06, M2-45, M2-46. The step that attaches a session writes `harness` alone (the row Attachment of `sessions`). |
| Lifecycle | `stage`, `completed_at` | `ApplyLifecycle` (M1-48) and nothing else |
| Health | `health_flags`, as flags to add and flags to remove | M1-48, for M2-18 to M2-20 |
| Gate cross-check | `changed_outside_gate`, `outside_gate_paths` | M2-52 |
| Control | All `control_*` columns | M2-14, M2-16, M2-49. At every hold change M2-14 writes `control_sequence` and `control_requested_at` and sets the three acknowledgement columns to null, on each task in the scope of the hold, a finished one included (section 5.5). When a card is created under a repo or fleet hold, M2-14 writes them with the insert, `control_sequence` and `control_requested_at` included (section 5.5). |
| Operator | `budget_cap_micro_usd` | M2-21 |

The simulator stands in for the agent and for the collectors, so its patches have the columns of both.

**A card that changes its key** (TI-7, TI-11). An upsert finds a card by repository, path and branch, so it cannot
change one of the three. The collector finds the card by its id and updates `branch`, `worktree_path` and `pair_listed`
of that row. An upsert with the new pair would insert a second card (section 5.3).

**Health.** Three policies share one list: stale and offline (M2-18), loop (M2-19) and budget (M2-20). A policy that
wrote the whole list from an earlier read would erase a flag of another. So this patch holds the flags to add and the
flags to remove. The store reads the list inside the write transaction, applies both, and writes the result in enum
order. A policy names only its own flags.

| Patch | Columns of `repos` | Written by |
|---|---|---|
| Insert only | `id`, `source`, `git_common_dir`, `display_name`, `registered_at` | M0-32, for M1-17 |
| What `repo add` reads | `local_path`, `default_branch`, `github_host`, `github_owner`, `github_name` | M1-17 |
| Policy | `task_budget_*`, `daily_budget_*`, `protected_globs*`, `require_ci*`, `required_checks*`, `loop_threshold*`, `overlap_ignore_globs*`; only the members that change, each with its source and time | M2-21 |
| Audit values | `audit_*`, `ungated_bot_logins` | M1-26; M3-09 |
| Merge listing | `merges_covered_from`, `merges_covered_to` | M1-23 |
| Thresholds | `stale_after_ms`, `offline_after_ms` | No V1 task |

**A repeated `repo add`** finds the row by `git_common_dir` and writes the second patch of this table again, so it is
the way to take over a new default branch or a new origin. It changes no name, policy, threshold or audit value. If
the GitHub identity changes with it, the covered period of the merges goes back to null in the same transaction,
because the listing starts again. No collector pass writes `display_name` or policy.

| Patch | Columns of `sessions` | Written by |
|---|---|---|
| Insert only | `id`, `source`, `harness`, `harness_session_id`, `client_key`, `agent_id`, `parent_session_id`, `started_at` | M1-09 |
| Attachment | `task_id`, `repo_id` | M2-45, on every hook event; M1-18, when a worktree changes its branch (TI-6). A session of a runner never moves. The step that attaches a session to a card, at its insert (M1-09) or by a move, also writes `harness` of the session to `harness` of that card in `tasks`, in the same transaction (section 5.4). |
| Session report | `cwd`, `agent_type`, `transcript_path`, `permission_mode`, `model`, `hook_version`, `cli_version`. The server sets `last_event_at` with it. | M2-06, M2-45, M2-46 |
| Runner report | `reported_stage`, `declared_agent_id`, `declared_agent_role` | M2-06, each when an upsert names it. The insert of a new session of a client key copies the two declared values from the session that the key named before. M1-09 sets them at the insert when its caller gives them, as the simulator does (M1-30). |
| Lifecycle | `turn_state`, `turn_prompt_id`, `turn_changed_at`, `ended_at` | `ApplyLifecycle` (M1-48) and nothing else |
| Counted spend | `counted_*` | The trigger `spend_events_count` (section 5.5), and no Go code |

A row of any other table has one writer, which replaces every column but the key and the time of creation. Three kinds
of rows have steps of their own, and each step writes only its columns: an escalation (opening, moving the pin of an
open merge review, resolving, expiring, delivery, tool outcome), a hold (release) and a command (acknowledgement).
Moving the pin writes `expected_head_sha`: for a new pull request head (M2-13), and for a new local HEAD in a
repository without GitHub (section 3.4 of `routes.md`).

**Sets that a collector replaces.** Two writes carry the whole set of rows of one card, and each deletes the rows of
that card that the set no longer holds. Besides the jobs of section 4, no other write deletes a row (section 4.3).

- **Change facts.** The patch of M1-19 holds the path set of the card, each path with its two marks (section 5.4). In
  the transaction that writes the `diff_*` columns, the method of M1-48 deletes the rows of `changed_paths` whose path
  the set lacks, inserts the new paths and updates the marks that differ.
- **Checks.** The checks write (`UpsertChecks` on the card of M1-09) takes rows of one card and finds each by
  `(task_id, source, name)`. A new row is inserted. A stored row keeps its `id` and is updated only when a value
  differs, so `updated_at` is the time of the last change. After a good answer the GitHub collector (M1-24) also says
  that its rows are the whole set of the card for the sources `github` and `signalbox` (section 7.3 of the
  [collectors spec](../collectors/spec.md)). The same transaction then deletes the other rows of these two sources.
  This write never deletes a row of source `runner`. A report of a runner (M2-07) and the rewrite in local-only mode
  name rows and delete none. A call that inserts, changes and deletes nothing names no card, so nothing is published
  (section 7.3).
- A deleted proof records no timeline event. The card of M1-09 records one when a status changes, and a proof that is
  gone has none.
- Each delete is a `DELETE` statement that names the card and its repository. `REPLACE` stays banned (section 5.2).

## 8. Recovery plan

**Not confirmed.** A person reads this section at gate M0-18 and confirms it, or says what is missing. The owner's
standing approval to go on with the plan does not count as that confirmation.

### 8.1 Affected records

| What goes wrong | Records at risk | Records that are safe |
|---|---|---|
| A backup fails or is interrupted | None. The migration has not started, and the unfinished copy never gets the name of a backup (section 4.2). | All |
| A migration fails with an error | None. The transaction of that file rolls back. `user_version` is that of the last file that was applied. | All |
| The process or the machine stops during a migration | None: SQLite rolls the open transaction back at the next open. | All |
| A migration succeeds and is wrong | The new tables and columns it made. The policy of section 4.1 allows no change of old rows, so a file that keeps to it cannot damage them. | The state before it is in the backup. |
| The database file is damaged (disk, another program) | Every table | What the newest backup holds |
| Somebody deletes or moves `signalbox.db` | Every table. If `signalbox.db-wal` or `signalbox.db-journal` stayed and has content, the daemon refuses to start (failure 5 of section 3.4). If not, it takes the missing file for a first start and makes an empty database without a message. | What the newest backup holds. A file that was only moved has everything, together with the `-wal` and the `-journal` that belong to it (step 2 of section 8.3). |
| `signalbox.db` has 0 bytes or 1 byte, for example after a copy that failed | Every table. If `signalbox.db-wal` has content, the daemon refuses to start; with 1 byte also if `signalbox.db-journal` has. If not, it takes the file for a new database and starts without a message. | What the newest backup holds |
| `signalbox.db-wal` is damaged, cut or deleted after a crash | The commits from the damaged place on. That can be every commit since SQLite last moved the log into the database. The daemon can start without a message. | What the newest backup holds. The commits before that place too, unless SQLite had begun to move this log into the database: then the database can be damaged or lack earlier rows, and the start does not always notice. |
| A `-wal` or a `-journal` of another file is beside `signalbox.db`, for example because somebody copied a backup over it by hand | Every table. SQLite writes what the other file holds into the database or empties it, and the daemon can start without a message (section 8.2). | What the backups hold. The steps of section 8.3 prevent this. |
| A power loss on macOS, or on a disk that ignores a sync | The last commits | Everything before them |
| A bug in the retention job | `timeline_events`, `control_commands` | The backups that hold them |
| A collector write that replaces a set deletes too much | The rows of `changed_paths` of one card, and its proofs of source `github` and `signalbox` | Proofs of source `runner`, and every other table. The next good pass writes the deleted rows again. |
| `signalbox purge --repo` on the wrong repository | Everything collected about it: cards, sessions, proofs, escalations, spend, merges, audit values | Its registration and policy, its audit rows, and every other repository |
| **A restore** | Everything written after the backup | What the backup holds |

A backup is written only when an update brings a new migration. Between two updates there is none unless a person runs
`signalbox backup` (M2-62).

**What comes back without a backup.** Step 8 of section 8.3 comes first. Then the daemon starts with an empty database,
and only a part returns. The same holds, after a restore, for what was written since the backup. The list has every
table of section 5.1.

| Tables | Comes back | Is lost, and what a person does |
|---|---|---|
| `repos` | Nothing. Without a registration nothing is collected at all. | Run `signalbox repo add` again for each repository. It gets a new id and the default policy. Set policy, budgets and thresholds again. |
| `tasks` | After the registration: cards with branch, commits, diff and pull request | Budget caps, health flags, what agents reported (title, step, names), start times, the mark for a change outside the gate. Cards get new ids. |
| `sessions` | A Claude session at its next hook event | Ended sessions. A runner has to upsert again. |
| `checks` | Those of GitHub | Those that runners reported, until they report again |
| `changed_paths`, `repo_health` | All, with the next pass | - |
| `merges` | As far back as the listing of M1-23 reaches | Older ones |
| `holds`, `hold_acks`, `control_commands` | Nothing | Apply each freeze, pause and lock-out again, before the agents go on. |
| `control_state` | The counter, above every earlier value (section 5.5) | Which hold change was the last |
| `escalations` | Nothing. A gate that still waits opens a new one at its next exchange. | Past requests with their resolutions |
| `audit_log`, `timeline_events` | Nothing | All rows |
| `idempotency_keys` | Nothing | A retry of an action from before the loss counts as a new action. |
| `spend_events` | The totals of sessions that report again. Each counts in full on the card the session is on then, and on that day. | What each card cost before, the history by day, and sessions that ended |
| `settings` | `operator_github_logins`, found again through `gh` (M1-26) | Values that a person wrote by hand |
| `ingest_credentials` | Nothing | The credential of a running runner is no longer known, so its calls are refused. It has to upsert again, which gives it a new one. |

### 8.2 Detection

| Check | Finds | Does not find |
|---|---|---|
| `PRAGMA quick_check` at every start and after a migration | Damaged pages, broken rows, a value that breaks a `NOT NULL` | A wrong value that is well formed. At the start also one that breaks a `CHECK`: SQLite ignores every `CHECK` on a connection that only reads (run for M0-53). It does not compare indexes with their tables ([sqlite.org/pragma.html](https://www.sqlite.org/pragma.html)). |
| `user_version` at every start | A database of a newer binary. A file with a damaged header, whose version cannot be read. | - |
| The look for a `-wal` with content beside a `signalbox.db` that is missing or has 0 bytes or 1 byte, and for a `-journal` with content beside one that is missing or has 1 byte, at every start | A database that was deleted, moved or emptied after a crash | Such a `signalbox.db` without such a file. It counts as a first start. |
| The error of the migration runner, with the name of the file | A failed migration | - |
| The check of a new backup (section 4.2) | A copy that is empty, cut short or of another version | Damage to the file later. A restore looks only at its header and its size, and the start after it runs `quick_check`. |
| An error of a query while the daemon runs | Damage since the start, in a page that is read | Damage in a page that is not read |
| No check of `signalbox.db-wal` | - | A damaged, cut or deleted log. SQLite reads it up to the first damaged place and ignores the rest without a word. Run for M0-53: of 300 rows in the log, 0 to 260 were left. If SQLite had begun to move the log into the database, the database can be damaged too, and `quick_check` finds a part of that. |
| `quick_check`, after SQLite has used a `-wal` or a `-journal` of another file | A part of the damage. Run for M0-53: all 72 databases that the journal of a first start after a restore had damaged | In the same run all 40 logs, 36 of 40 journals that another program had left in a large write, and all 50 databases that the journal of a first start in a new directory had emptied. The daemon then starts with other rows than before, or with none, and no message. |

Each of the first five ends the start with one message and exit status 1; section 3.4 has the words.
No automatic repair follows.

### 8.3 Restore

Two files are needed: the backup, and a `signalbox` binary that knows its version. After a failed update that is the
**old** binary, or a corrected new one; the same new binary would run the same migration again.

1. **Stop the daemon**: Ctrl-C in its terminal, or a TERM signal. Wait until `serve` has ended. From M1-44 on,
   `signalbox status` with the same `--data-dir` then answers "daemon not running".
2. **If `signalbox.db` is missing, or the board is suddenly empty, look for the old file first.** If it was only moved,
   put it back beside its `-wal` and `-journal`: nothing is lost then, and no restore is needed. If a start has made a
   new `signalbox.db` since, first move that one away, together with its `-wal`, `-shm` and `-journal`.
   **Else choose the backup.** The message of the daemon names the newest one. Without a message it is the last name in
   `backups/` that ends in `.db`; a name with another end is no backup. `N` in `-v<N>.db` is the version it has, and
   `signalbox backup` prints it for a file with another name. Without a backup go to step 8.
3. **Run this block.** Set the two paths and `N` first. If your shell is not `sh` or `bash`, type `sh` before. The block
   copies the backup beside the database, checks the copy, moves the present files away and puts the copy in their
   place. If the backup is missing, empty, cut or of another version than `N`, it stops before anything is moved. It
   does not see a damaged page, which the start finds as a rule, or a changed value inside a row, which nothing reports.

```sh
D="$HOME/.signalbox"
B="$D/backups/20261226T204100.250Z-v2.db"
N=2
(
  set -eu
  umask 077
  K="$D/damaged-$(date -u +%Y%m%dT%H%M%SZ)"
  F="$D/restored.db"
  bytes() { od -An -v -tu1 -j"$1" -N"$2" "$F"; }
  number() { s=0; for x in $(bytes "$1" "$2"); do s=$((s * 256 + x)); done; echo "$s"; }
  cp "$B" "$F"
  if [ "$N" -ge 1 ] && [ "$(number 60 4)" = "$N" ] &&
    [ "$(echo $(bytes 0 16))" = "83 81 76 105 116 101 32 102 111 114 109 97 116 32 51 0" ] &&
    [ $(($(number 16 2) * $(number 28 4))) -eq $(($(wc -c < "$F"))) ]; then
    mkdir "$K"
  else
    echo "not a whole backup of version $N, nothing was moved: $B" >&2; exit 1
  fi
  for f in signalbox.db signalbox.db-wal signalbox.db-shm signalbox.db-journal; do
    if [ -e "$D/$f" ]; then mv "$D/$f" "$K/"; fi
  done
  mv "$F" "$D/signalbox.db"
  F="$D/signalbox.db"
  number 60 4
  echo "size ok"
)
```

4. **Read the output.** It must be two lines: the number `N` of the backup, then `size ok`. Until then do not start the
   daemon: beside a missing `signalbox.db` it would make an empty one. After `not a whole backup` check `N`, then take
   the next older backup. After any other end, such as a wrong path, an interruption or a full disk, remove the cause
   and run the block again with the same backup.
5. **Start the daemon** with the binary from above. If a migration is pending it writes a new backup first. If it
   refuses the restored file as damaged, run the block with the next older backup.
6. **Look at what the backup did not know.** If a freeze or a pause was in force, apply it again: holds of after the
   backup are gone, and holds that were released since are back. Escalations that were resolved since are open again.
   An action may be repeated, because its idempotency key is gone. A runner that got its credential after the backup
   has to upsert again. Section 8.1 has the whole list.
7. **Keep the `damaged-` directory** until nothing is missing. No command removes it. After a second round there are
   two: the older one has the files from before the restore, the newer one the backup that the daemon refused. After an
   interruption the `-wal` or `-journal` of the older `signalbox.db` can be in the newer directory: put it back beside
   that file before you read it. A `restored.db` that stayed behind is a copy and can be deleted.
8. **If no good backup is left**, set `D` to the data directory and run the block below in `sh` or `bash`. If it does not
   print `moved`, check `D` and run it again. Then start the daemon. If it still refuses its database, `D` was another
   directory: put the files of the new `damaged-` directory back there, set `D` and run the block again. After the start
   the database is empty: let no agent go on before you have registered each repository again and applied each freeze,
   pause and lock-out again. Section 8.1 has what else is lost. Step 7 holds here too.

```sh
D="$HOME/.signalbox"
(
  set -eu
  K="$D/damaged-$(date -u +%Y%m%dT%H%M%SZ)"
  mkdir -m 700 "$K"
  for f in signalbox.db signalbox.db-wal signalbox.db-shm signalbox.db-journal; do
    if [ -e "$D/$f" ]; then mv "$D/$f" "$K/"; fi
  done
  echo moved
)
```

- The control counter needs no step. The backup holds an old value, or none with version 2, and the start raises it
  above every value given out before (section 5.5). A runner that went on polling therefore gets the commands of new
  holds, and an old browser page cannot match a new state. This needs a machine whose clock is not behind the time of
  the loss.
- All four files move together, each if it exists. If the old `-wal` or `-journal` stayed beside the restored file,
  SQLite would write what it holds into that file, without a message (section 8.2).
- The first block reads the header of the copy with `od`: the text at its start, the version at byte 60, and the page
  size at byte 16 times the number of pages at byte 28, which is the size of a whole backup.
- Both blocks ran on Linux in `bash`, also as `sh`, and in the `ash` of BusyBox, but not in `dash` or on macOS. The
  manual pages of macOS have the same options of `od` and `wc`.
- M0-25 tests the same steps in Go on a disposable database:
  `should_restore_identical_rows_when_backup_file_is_opened`. It also runs the commands above once by hand and records
  the output. M1-06, M1-07 and M2-63 repeat that on the real schema.

### 8.4 Irreversible steps

| Step | What is lost | Way back |
|---|---|---|
| `signalbox purge --repo` | The rows of section 4.4 | Only a backup from before it, which takes the whole database back to that time |
| Retention | `timeline_events` older than 90 days, expired commands and keys | Only an older backup |
| A collector write that replaces a set (section 7.4) | The paths, and the proofs of source `github` and `signalbox`, that the last good pass no longer reports | The next pass reads again from git and GitHub what still holds there. What they no longer report has no way back. |
| Redaction before a write | The original text | None, by design |
| A restore | What was written after the backup (section 8.1). The control counter does not go back (section 5.5). | The `damaged-` directory, as far as a program for SQLite can read it |
| Deleting a file in `backups/` by hand | That copy | None |
| A migration, once new rows are written | The old schema version | A restore, which loses the new rows |

After a purge, a registered repository gets new cards at the next collector pass (section 4.4).

A purge alone is not the way to destroy a leaked secret. The files in `backups/`, the `damaged-` directories and a
`restored.db` that a restore left, the audit rows of the repository and the log files `signalbox.log` and
`signalbox.log.1` can still hold it (section 4.4), and no command removes an audit row. So the secret has to be revoked
where it was issued.

### 8.5 Confirmation

| Question for the person at M0-18 | Answer |
|---|---|
| Are the records of section 8.1 the ones whose loss would hurt, and is any missing? | Open |
| Is it right that the daemon refuses a damaged database and changes nothing in it, except that SQLite first undoes an unfinished write if a `signalbox.db-journal` is there (section 3.4)? | Open |
| Could you follow section 8.3 alone, at a bad moment? | Open |
| Are the irreversible steps of section 8.4 acceptable, above all that nothing backs up a database between two updates? | Open |

Until these have an answer, store work may go on locally, the confirmation is an open "Needs decision" note, and nobody
suggests a merge of store code into `main`.

## 9. Defaults and owner decisions

### 9.1 Decisions this document assumes

| Decision | Assumed | Shows in | Under another option |
|---|---|---|---|
| D-03 | (a) Go 1.27, `modernc.org/sqlite` v1.64.0, `modernc.org/libc` v1.80.1 | Section 3; ADR-0002 | Another driver changes the data source name, the pragma parameters and the strict mode. The tables stay. |
| D-05 | (a) The simulator uses its own throwaway database | Section 2.6 | With the database of the user, simulated rows need a filter in every query and a clean-up, and a reset deletes user data. |
| D-06 | (a) One card for each repository, worktree and branch | `tasks_card_key`; `sessions.task_id` | One card for each session: `sessions` merges into `tasks`, and the index goes. |

### 9.2 Defaults set by this document

Each row is a choice that the plan, its review and the product spec leave open. The owner approves it with this
document, or changes it at M0-18.

| Default | Where | Source | What changes otherwise |
|---|---|---|---|
| The daemon refuses a damaged database; it does not move it aside and start empty | 3.4 | The cards of M0-13, M0-24 and M2-63. V2-17 leaves corruption handling open. | M0-24, M0-35, M2-63, and a banner member in the wire contract |
| `synchronous=FULL` on the writer | 3.2 | This document. V2-16 asks to record the choice. | `NORMAL` saves a sync for each commit; a power loss can then undo the last freeze or approval. |
| `secure_delete=1` on the writer | 3.2 | This document | Without it a purge leaves the text in free pages of the file until SQLite reuses them. |
| Busy timeout 5000 ms; four reader connections | 3.1, 3.2 | This document | Numbers |
| WAL is tested on `wal-check.db`, before the database is opened | 3.3 | This document. The cards put a scratch table into the check and leave its place open. | A table in the database of the user, and a statement that removes it at every start |
| A `-wal` with content beside a missing or empty database is refused as failure 5 | 3.3, 3.4, 8.1 | M0-24 | SQLite deletes the log and the commits in it. |
| A `-journal` with content beside a database that is missing or has 1 byte is refused as failure 5, and beside one of 0 bytes it is not | 3.3, 3.4, 8.1 | M0-53, from its verification | SQLite deletes the journal. A database that was only moved can need it. |
| SQLite undoes a write that was cut off before the read-only check | 3.3 | M0-24, from its review | A kill during the first start after a restore locks out every later start. |
| `temp_store=MEMORY` on both handles | 3.2 | M0-24, from its review | Text of rows reaches the temporary directory of the system. |
| Version and `quick_check` are read on a read-only connection | 3.3 | This document | After a crash a refused start would still copy the log into the main file. |
| The names `signalbox.db`, `signalbox.lock`, `runtime.json`, `signalbox.log`, `signalbox.sock`, `wal-check.db`, `SIGNALBOX_ADDR` and the members of `runtime.json` | 2.2, 2.4, 2.5 | This document. The plan asks it for names. | Names. No command of V1 reads `SIGNALBOX_ADDR` (section 2.5). If the owner strikes it, M0-23 builds the reader of `runtime.json` and no address resolver. |
| Backup names carry milliseconds and are never removed by the daemon | 4.2 | This document | A limit on their number deletes user data by itself. |
| A copy gets the name of a backup only after a check and a sync; the daemon removes unfinished copies | 4.2 | This document, from its review | An interrupted copy looks like the newest backup. |
| A missing database without a log or a journal is a first start, also when `backups/` has files | 8.1 | This document. The plan names five start-up failures, and this is none of them. | M0-24 refuses instead, and a person who wants to start over has to move `backups/` away. |
| The retention job runs once a day, 1000 rows in a transaction | 4.3 | This document. The periods are from V2-17. | Numbers |
| Sessions, escalations, spend events and merges are kept for ever | 4.3 | This document. The plan names no period. | A period needs a rule for metrics and for the sum on the card. |
| A collector write replaces the set of one card and deletes what the set no longer holds: rows of `changed_paths`, and proofs of source `github` and `signalbox`. A deleted proof records no event | 4.3, 7.4 | Section 7.3 of the [collectors spec](../collectors/spec.md), where a synthetic row goes away with its situation. The form is from this document. | Rows that stay with a mark that they have ended: every reader has to leave them out, one query that forgets the mark lets a "CI" row block again, and both tables grow for ever. |
| A purge resets the audit values, and names the audit rows and the log as places that keep text | 4.4 | This document. The plan names the backups only. | The guardrails page shows results from merges that are gone, or a person trusts a purge too far. |
| A busy checkpoint after a purge, and a shadow directory that the purge cannot remove, are warnings with exit status 0 | 4.4 | This document | A purge that is done reports a failure, or waits without end for another program. |
| A fleet hold does not block a purge | 4.4 | This document. The card of M2-62 names holds of the repository. | A purge is impossible during a freeze. |
| Foreign keys stay inside one repository; three references to a session have none | 5.2 | This document | With them, a purge fails or removes rows of another repository when a session has moved. |
| No `CHECK` lists enum values; a check on one value has a name; a changed constraint needs its own spec | 4.1, 5.2 | This document, from the contract's rule that enums grow | Every new enum value needs a migration, and the values stand in two places. |
| A refusal whose target does not exist is stored without a repository, and without a scope if the request names none | 5.4 | This document. The plan asks for the row and gives no form. | Without the foreign key, the column could hold any id that a caller sent. |
| The names of the five values that `lifecycle.md` hands over: `pair_listed` and `pr_state` on `tasks`; `turn_prompt_id`, `turn_changed_at` and `reported_stage` on `sessions` | 5.3, 5.4 | Section 14 of `lifecycle.md` asks for the values and leaves the names to this document. | Names. Without the values a restart sends an event twice or loses it. |
| `turn_changed_at` is null while the session has had no turn since it started or was resumed | 5.4 | This document, from section 9.4 of `lifecycle.md` | M2-18 needs another sign that a session has only started or come back. |
| A column for the spend of the M0 skeleton | 5.3 | This document. M0-31 and M0-39 show spend before spend events exist. | Without it M0 cards show no spend, and M0-31, M0-32 and M0-39 change. |
| The key of a cumulative counter is the session; a late `NULL` cost is not compared | 5.5 | V2-12 asks for spend records; the contract refuses a fall inside a session | With the task as key, a second session on a card is refused. |
| Each spend row holds its increments, for the cost and for each token class; the first row of a session counts in full on the card and the day it arrives | 5.5 | Section 4.3 of `lifecycle.md` gives the rule. The form is from this document. | Computed from the rows, the figure of another repository changes with a purge. |
| The last counted values stand on the row of the session, and a trigger writes them | 5.4, 5.5 | This document. Section 14 of `lifecycle.md` asks that the next increase stays right after a purge. | Taken from the last spend row, an increase counts in full after a purge of the repository the session came from. |
| A purge of the repository that a session is on forgets the session; its next report counts in full | 4.4, 5.5 | This document | Something of the session has to outlive the purge, or a purge is refused while a session is live. |
| Four members that are constant in V1 have no column | 6.2 | This document. Section 4.4 of the wire contract counts them as stored. | Four columns that hold the same value in every row |
| Every start raises the control counter to the clock | 5.5 | This document. The contract wants a counter that never falls, and a restore would lower it. | A person has to raise it by hand after a restore, or a runner misses commands. |
| Columns for the tool outcome and for the flagged set of the gate cross-check | 5.3, 5.4 | The cards of M2-46 and M2-52, which add no migration | Both start empty after a restart: an event is recorded twice, and a call stays without an outcome. |
| The names that GitHub reported as required are one JSON column of `tasks`, null until they were read. The time of the read is not stored | 5.3 | Section 6.7 of the [collectors spec](../collectors/spec.md) keeps the names for each pull request and leaves the place to this document. | A table of its own is a 19th table, with a statement in the purge and a row in sections 5.1 and 8.1. A stored time of the read keeps the order of the queries over a restart and costs a write for each read. |
| `RepoHealth.updatedAt` is the time of registration while no pass has finished | 6.1 | This document | Rows made at registration, which databases from before migration 0003 would lack |
| A repeated `repo add` writes path, default branch and GitHub identity again, and nothing else | 7.4 | This document. The card of M1-17 says that it adds no row. | If it changes nothing, V1 has no way to follow a renamed default branch or a new origin. |
| One escalation row for each tool call and client key, in any status | 5.4 | The card of M2-07 | With open rows only, a late retry asks the person again. |
| `hold_acks` and `control_state` as tables of their own | 5.5 | This document. The plan asks for a place and names none. | Two more kinds of keys in `settings`, without a guard |
| `failMode` is not stored | 6.2 | The contract and the card of M2-51 | A column in `sessions`, and a move in section 4.4 of the contract |
| Thresholds are settings that no command changes | 5.7 | The card of M2-18 | A route and a form |
| What a runner declares as its agent id and role is stored for each session, and the card shows the harness, id and role of the session that SE-5 picks | 5.4, 6.1 | SE-5 of `lifecycle.md`, and D-06 as the card of M1-08 has it: the latest attached session supplies the agent. The two columns are from this document. | With the last report on the card alone, SE-5 has to say that id and role are those of the last upsert. A card can then show the id of a runner that has ended beside the harness of a live one. |

### 9.3 Needs decision

1. **Confirm the recovery plan** (section 8.5). Only a person can.
2. **A damaged database**: refuse, as written, or move aside and start empty (section 3.4). The default is to refuse.

## 10. Findings and decisions

| Id | Addressed in section |
|---|---|
| V2-12 | 5 (all tables with columns), 5.8, 6.2 (nothing derived is stored), 7.2 (scope in the API) |
| V2-16 | 3.1 to 3.3 (writer, readers, pragmas for each connection, the write and checkpoint test) |
| V2-17 | 3.4, 4.1 to 4.3 (versions, backup, damage, retention), 2.6 (simulator database), 8 |
| V2-18 | 5.4 (server-set actor and time, append-only by trigger, not tamper-evident) |
| V2-19 | 2.2 and 2.3 (modes, no GitHub token), 3.1 (constant parameters), 4.4 (purge) |
| V2-22 | 2 (directory, lock, runtime file, address, port, foreground) |
| D-03 | 9.1, ADR-0002 |
| D-05 | 2.6, 9.1 |

The plan assigns no product requirement to this task. Lines 293 to 296 of the product spec (storage requirements) are
met by sections 3.2 and 5; the list of tables there grows by the ones V2-12 found missing.

## 11. Unverified statements

| Statement | Where | Settled by |
|---|---|---|
| The modes of `-wal` and `-shm` on macOS. On Linux they were 0600. | 2.3 | M0-24; the macOS job of M2-65 |
| Two opens of the lock file in one process conflict under `flock` | 2.4 | M0-23, M2-65 |
| What `journal_mode` answers on a file system without WAL support. No such file system was available. WAL on a Windows drive in WSL2 is part of this. | 3.3 | M2-66, in the platform table |
| A power loss during a backup. Only a killed process was tried. The order of the syncs in section 4.2 is reasoned, not tested. | 4.2 | Nobody yet. M2-63 kills processes. |
| Cost of `synchronous=FULL` for each heartbeat on a real disk | 3.2 | M0-26 may add it to its measurements; no test depends on it |
| Size of the binary and start-up time with the driver linked | ADR-0002 | M0-26 |
| `quick_check` of a database of 1 GB on a disk | 3.3 | Nobody yet. From the run above, about 5 seconds plus reading. |

## 12. Follow-ups for other tasks

| For | What |
|---|---|
| M1-01 | Add `Escalation.permissionMode`; the column exists. In section 4 of the contract the row "Stored rows" names M0-23 where M0-31 is meant. Section 4.4 there classes as stored whatever its tables do not name. Four of these members are constant in V1 and have no column (section 6.2): `RepoPolicy.dailyBudgetEnforced`, `RepoPolicy.identityPolicy`, `AgentIdentity.tokenScopeSummary` and `TaskCard.claimedPaths`. Types that are built for one answer are neither stored nor derived. Add a member for the tool outcome of an escalation, with an enum: `tool_outcome` and `tool_outcome_at` exist (M2-46 fills them). |
| M0-15, M1-19 | A path that is not valid UTF-8: the escaped form of section 4.8 of the [collectors spec](../collectors/spec.md) serves the wire and the paths inside `diff_files`, `outside_gate_paths` and `escalations.sensitive_paths` (section 5.6). |
| M0-24 | Read the modes with `os.Lstat`, never through an opened file (section 3.1). The card runs the scratch-table check last. Section 3.3 runs it first and on its own file, runs `quick_check` on a read-only connection, and adds `secure_delete` and `query_only`. Step 4 checks `backups/` and `shadow/` as well. Failure 5 has two more causes, a version that cannot be read and a log or a journal without its database, and failure 10 is a pragma that is read back with another value (section 3.4). |
| M0-25 | The card lets `Migrate` refuse a newer database after `Open`. Section 3.3 compares the version before a writer opens. Its test holds in both cases. The backup is written under a `.partial` name, checked, synced and linked (section 4.2). Tests to add: after a copy that was killed, and with an empty file, no backup is offered; the next start removes the leftover; the restore steps refuse an empty file, a cut one and one of another version and move nothing. Messages 6 to 9 of section 3.4. |
| M0-35, M2-63 | Section 3.4 has ten failures, not five. |
| M0-31 | `tasks` has `pair_listed` and `pr_state` for M1-18 and M1-23, and `pr_required_checks` for M1-24 (section 5.3). |
| M0-31, M0-32, M1-09 | The heartbeat writes `skeleton_cost_micro_usd` until M1-09 appends spend events and stops. |
| M1-06 | `sessions` has the client key, two columns for what a runner declared as its agent id and role, two columns for the turn, the reported stage, and five columns for the counted spend (section 5.4). The key of a runner session is its client key and its id, not the card. |
| M1-06, M2-13 | `risk_level` and `risk_basis` of `escalations` are nullable, for a merge review only (section 5.4). The read model writes `unassessedReason` beside a null level; no column holds it (section 6.2). |
| M1-07 | `spend_events` has five increments. Three triggers check a row, and a fourth writes the counted values to `sessions` (section 5.5). A spend row needs a session that is on its card, so the tests have to insert one first. The key of `ingest_credentials` is the client key alone; the card says task and client key. The table list has `hold_acks` and `control_state` in addition to the card. `control_commands` has intent, stop meaning and hold in place of "type, payload and delivery columns", because the contract has no payload. Its sequence comes from the control counter, not from the insert. |
| M1-08, M1-48 | The turn state is a column of `sessions`. The turn state of a card is derived. |
| M1-12, M1-48 | `turn_changed_at` follows the turn and not only the column `turn_state`: a `session_start` sets it to null unless the session only moved here, and an event that ends a turn sets it also when `turn_state` is `idle` already (section 5.4). The turn state that `Reduce` returns shows neither case, so its result or `ApplyLifecycle` has to. |
| M1-08 | The cost and the tokens of a card are the sums of the increments of its own spend rows, also when no session is on the card any more: the first query of section 5.5. |
| M1-08 | The harness, the agent id and the agent role of a card come from the session that SE-5 picks, and from the columns of `tasks` only when no session is attached (sections 5.4 and 6.1). Such a card has a null agent only while `tasks.harness` is `unmanaged`. Where the card of M1-08 says "a task with no session", it means a card that no session ever attached to. |
| M1-08 | `should_compute_conflict_list_without_storing_it` scans the schema for a column with conflict ids. It has to leave out `timeline_events.conflict_task_ids`, which is recorded history (section 5.4), and no other column. |
| M1-09, M1-30 | `UpsertSession` takes the declared agent id and role of a session, and the simulator gives them for its sessions. Without them a simulated card with a session shows no agent id (sections 5.4 and 7.4). |
| M1-10, M2-10, M2-15 | The row of a refusal whose target does not exist: section 5.4. `Append` takes a missing scope or repository only with the outcome `refused`. |
| M1-17 | What a repeated `repo add` writes: section 7.4. If the new origin is another GitHub repository, the merges of the former one stay, and a pull request number can occur in both; the task spec has to say what happens then. It says the same for the pull request facts and the `github` proofs that the cards still have from the former repository: a read by number must not take a pull request of the new one for theirs. It also says what the audit row of a repeat holds, so that the former identity can be found again. |
| M1-18 | A card whose key changes is updated by its id, never by an upsert (section 7.4). `pair_listed` is written with the event it stands for. |
| M1-09, M1-18, M2-45 | The step that attaches a session to a card, at its insert or by a move, writes the harness of the session to `tasks.harness` of that card in the same transaction (sections 5.4 and 7.4). |
| M1-23 | `pr_state` is written with the event it stands for (section 5.3). |
| M1-29, M0-15 | Spend of a day and a repository is a sum of increments (section 5.5). It belongs to the card and the repository the session was on, not to those it is on now. |
| M2-14, M2-16 | The start raises the control counter (section 5.5). The cursor of a poll is a value of that counter. |
| M2-14 | The step that queues the command of a card created under a repo or fleet hold also sets `control_sequence` to the value of the counter and `control_requested_at` to the time of creation, in the transaction of the insert (section 5.5). |
| M2-14, M2-15 | Every hold applied or released sets `control_sequence` and `control_requested_at` on each task in its scope, a finished one included, also when the desired state stays the same. It sets `control_observed`, `control_ack_at` and `control_ack_via` of these tasks to null in the same transaction (section 5.5). |
| M2-01, M2-06, M2-07 | A client key belongs to one card: it is the primary key of `ingest_credentials`. The session that a heartbeat or an escalation open names is looked up by client key and session id, which is what refuses an unknown one (SE-8). |
| M2-01, M2-16 | An acknowledgement of a command or of a hold is an ingest request without a key, and M2-10 does not run it. The control-plane spec says whether it, or its refusal, leaves an audit row. No code removes a row of the log, so a row for each refused request would let a runner fill it (section 5.4). |
| M2-06 | An upsert writes `agentId` and `agentRole` to the session it names. A new session of a client key starts with the values of the session before it (section 5.4). |
| M2-18 | The 60 seconds of the awaiting-input item count from `sessions.turn_changed_at`. It is null while a session has had no turn since it started or was resumed, and such a session does not count (section 5.4). |
| M2-18, M2-19, M2-20 | Flags are added and removed, never written as a whole list (section 7.4). |
| M2-20 | The budget breaker reads what the card cost: the sum of the increments of the spend rows with its `task_id` (first query of section 5.5). The card of M2-20 says "the latest cumulative row", which is the total of one session on all its cards. |
| M2-54 | Do not write a row whose totals are below the counted values of the session (`sessions.counted_*`) after a restart. The cost per merged task is the sum of the increments of the card that `merges` names. |
| M2-46, M2-52 | `escalations.tool_outcome` and `tasks.outside_gate_paths` are there for them (sections 5.3, 5.4). |
| M2-62 | Checkpoint after a purge, and the message when it is busy; purge `idempotency_keys` too, whose stored answers can hold cards. The text before the confirmation names the audit rows, the log files, the `damaged-` directories and a left `restored.db` as well (section 4.4). The purge test has to look at the audit values of the repository and at the spend figures of the other one. `signalbox backup` prints the schema version. |
| M1-09, M1-24 | `UpsertChecks` takes a mark that its rows are the whole set of the card for the sources `github` and `signalbox`, and then deletes the other rows of these two sources in its transaction. It leaves a row alone whose values did not change and records no event for a deleted proof (section 7.4). The card of M1-09 names no removal. |
| M1-19, M1-48 | The change-facts write replaces the path set of the card: in the transaction that writes the `diff_*` columns it deletes the rows of `changed_paths` that the pass no longer lists (section 7.4). |
| M1-06, M1-19, M2-12 | `changed_paths` has the marks `committed` and `uncommitted` (section 5.4). M1-19 writes them with the path set, and M2-12 reads `uncommitted` for the warning "uncommitted changes". |
| M1-09, M1-24, M1-48 | `UpsertChecks` also takes the required names of the pull request and writes `pr_required_checks` in its transaction, so M1-24 needs no ingest method of its own for them. The pull request facts method of M1-48 sets the column to null in the statement that changes `pr_number`, although the column is not of its group: the `CHECK` of the table refuses a card that loses its pull request and keeps the names (sections 5.3 and 7.4). |
| M1-16, M2-62 | The data directory has `shadow/` (sections 2.2 and 2.3). After its commit the purge removes `shadow/<repo id>` through a call of the collector, which takes the lock of each directory it removes; a failure is a warning with exit status 0 (section 4.4). The card of M2-62 does not name the directory. |
