# ADR-0002: SQLite driver, libc pin, minimum Go and cgo-off builds

- Date: 2026-12-26
- Status: Proposed
- Deciders: Repository owner, at gate M0-18 (decision D-03 of the V1 plan)

## Context

The product spec wants one binary for macOS and Linux, with "Pure-Go SQLite (`modernc.org/sqlite`) in WAL mode", and
"no CGO required" ([`signalbox-spec.md`](../../signalbox-spec.md), line 33). Line 31 says "Go 1.23+". It names no
version of the driver. Facts that decide the versions:

- The current driver, v1.64.0, needs Go 1.26.0 or newer, and so do `modernc.org/libc` and `golang.org/x/sys`, which it
  brings along. So Go 1.23 is not enough ([dependency sheet](../../tasks/deps-baseline/spec.md#6-go-modules), section
  6).
- The driver is SQLite translated from C to Go. The generated code calls `modernc.org/libc`, and the driver's
  documentation says to use "the exact same version of modernc.org/libc as seen in the go.mod file of this
  repository". For v1.64.0 that is v1.80.1. A newer one, v1.83.5, exists, and `go get -u` would take it.
- The race detector needs cgo. The shipped binary is built without it. So a test run with `-race` does not test the
  shipped configuration.
- v1.64.0 embeds SQLite 3.54.1. It ran clean under the race detector with 20 writers and 20 readers (plan review,
  2026-12-26).

## Decision

1. The driver is `modernc.org/sqlite` v1.64.0, used through `database/sql`. It is the only direct Go dependency for
   storage.
2. `modernc.org/libc` stays at exactly the version that the driver's own `go.mod` names: v1.80.1. The two change
   together, in one commit, after reading the new driver's `go.mod`. Nobody runs `go get -u` on this repository. A
   test in `internal/store` compares the pair (M0-24).
3. `go.mod` says `go 1.27.0` and has no `toolchain` line. That is the minimum Go of Signalbox.
4. Every shipped binary is built with `CGO_ENABLED=0`. No code of Signalbox imports `C`.
5. The store tests run twice: with `-race` and cgo on, and with cgo off (`make test-nocgo`). Both have to pass.
6. No ORM, no query builder and no second driver. Queries are SQL text in `internal/store`.

How the driver is opened, with its pragmas, is in
[`tasks/store-schema-v1/spec.md`](../../tasks/store-schema-v1/spec.md#3-opening-the-store), section 3.

### Result (open, M0-26)

M0-26 adds the size of the binary, the build time and the start-up time with and without the driver, and says whether
the hook can share the binary.

## Consequences

Easier: one `go build` for each platform, no C compiler and no system SQLite. Everybody has the same SQLite version,
so a fact that was checked once holds on every machine.

Harder:

- The binary grows. A probe program with only the driver has 10,284,837 bytes on linux/amd64 (dependency sheet). What
  it costs Signalbox is open until M0-26.
- Go initialises the driver's packages at every start, also for `signalbox hook`, which never opens the database. M0-26
  measures it against the hook budget.
- A security fix in SQLite arrives only through a new driver version.
- Translated code is slower than C. The driver's documentation gives 1.3 to 2.0 times the CPU time for three large
  queries. No number exists for Signalbox, and no requirement depends on one.
- No code of the daemon may open the database file beside the driver, or SQLite loses its locks (store spec, section
  3.1).

Out of scope: the tables and the handles (store spec), the migration policy ([ADR-0008](0008-migration-policy.md)), and
release builds (ADR-0026).

## Alternatives

- **A cgo driver, such as `mattn/go-sqlite3`.** It runs the original C code. Rejected: it needs a C compiler for each
  target platform, and the product spec rules cgo out.
- **An older driver that builds with Go 1.23.** Rejected: it keeps an old SQLite and an old Go for no user that
  exists. No release of Signalbox is out.
- **The newest `modernc.org/libc`.** Rejected: the driver's documentation says that the version in its own `go.mod` is
  the one it was validated against, and calls the dependency fragile.
- **A file format of our own, or JSON files.** Rejected: transactions, crash recovery and queries would have to be
  written, and the product spec names SQLite.
