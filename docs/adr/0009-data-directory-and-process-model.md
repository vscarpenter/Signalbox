# ADR-0009: Data directory and process model

- Date: 2026-12-26
- Status: Accepted
- Deciders: Repository owner, at gate M0-18 (decision D-05 of the V1 plan for simulate mode)

## Context

One binary is the daemon, the command line and the hook ([`signalbox-spec.md`](../../signalbox-spec.md), lines 38 to
40). The product spec does not say how they find each other. Finding V2-22 of the spec review lists the results: with
a port other than 4310 the hook reaches nothing and lets every call through; two daemons can open one database; a
taken port, the directory and the exit codes are undefined. Finding V2-19 adds that the database would be readable by
other users of the machine, because SQLite creates files with mode 0644.

`flock` is freed by the kernel when a process ends, however it ends. A pid file is not: after a crash the pid can
belong to another program.

## Decision

1. All state of a daemon is in one directory: `--data-dir`, else `SIGNALBOX_HOME`, else `~/.signalbox`. The directory
   is 0700 and every file that the daemon creates is 0600. A directory that is open to others, a symbolic link or
   owned by somebody else is refused, not repaired.
2. One daemon for each directory, enforced by `flock` on a lock file for the life of the process. No code decides by a
   pid.
3. The daemon writes a runtime file with its address after it listens, and removes it on a clean exit. The other
   commands find the daemon through the directory: `repo` and `status` read the runtime file and no other source. From
   M2-04 on they and the hook use the local socket in the directory. The shared address function has the order flag,
   `SIGNALBOX_ADDR`, runtime file, `127.0.0.1:4310`. No command of V1 uses its other three sources, and the last one
   goes when the socket arrives.
4. A taken port is an error. The daemon does not pick another one.
5. The daemon runs in the foreground in V1. The hook never starts it.
6. Simulate mode has its own directory and database. It never touches the default directory (D-05, option a).
7. No GitHub token is stored. `gh` keeps its own.

Names, members, modes and the start-up order are in
[`tasks/store-schema-v1/spec.md`](../../tasks/store-schema-v1/spec.md#2-data-directory), sections 2 and 3.3.

## Consequences

Easier: `--data-dir` alone gives a test, a second daemon or a simulator its own world, on any port. A crash leaves
nothing that a person has to clean up. Deleting one directory removes Signalbox's data.

Harder:

- A person who shares the directory with a group gets a refusal and has to run `chmod`.
- Two daemons need two directories and two ports, and the hooks of a repository reach only the one whose directory they
  resolve.
- After a reboot no daemon runs until a person starts it. Until then the hook follows its fail mode (D-11).
- WAL does not work on a network file system (finding V2-16). The WAL test at start-up is there to refuse such a
  directory. No such file system was available to try it. M2-66 settles WAL on a Windows drive in WSL2.

Out of scope: a service file for systemd or launchd, a background mode, and access from other machines (ADR-0010).

## Alternatives

- **The XDG directories** (`~/.local/share`, `~/.config`). Rejected: macOS has other conventions, state would be in
  two or three places, and the plan and the review name `~/.signalbox`.
- **A pid file.** Rejected: see Context.
- **Try the next port when 4310 is taken.** Rejected: links, the development proxy and a person's bookmark would point
  at another program.
- **The hook starts the daemon when it is down.** Rejected: a tool call would start a long-lived process that nobody
  asked for, with the environment of the agent.
- **The simulator writes into the user's database, with a marker on each row** (D-05, another option). Rejected: every
  query would need a filter, and a reset would delete rows beside real ones.
- **Repair loose permissions at start-up.** Rejected: others may have read or changed the files already, and a person
  should know.
