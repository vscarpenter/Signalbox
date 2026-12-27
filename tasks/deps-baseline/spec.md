# Dependency baseline

| Field | Value |
|---|---|
| Status | Proposed. The owner approves or strikes each row at gate M0-17. |
| Written | 2026-12-26, by task M0-08 |
| Decision | D-03 of the V1 plan, default (a) |
| Decision record | [ADR-0013](../../docs/adr/0013-package-manager-node-policy-and-frontend-stack.md) |
| Tasks covered | M0-19, M0-24, M0-36, M0-40, M0-41, M1-45 |

This sheet lists every third-party thing the V1 plan brings into Signalbox for milestones M0 to M2: one
Go module that brings 24 more, 14 npm packages that resolve to 147, one browser download of two archives,
three GitHub Actions and eight external tools. That is 52 rows. For each it gives the exact version, the
licence, why it is needed, what was considered instead, the first task that needs it, and how it is
installed and audited.

Nothing in this sheet is installed before gate M0-17. Task M0-08 added no manifest, no lockfile and no
package to the repository. The approval itself is recorded by gate M0-17, on its own branch, in the plan's
state file `tasks/v1-plan/todo.md`. This sheet does not record it.

To approve, the owner reads sections 6 to 10 and answers the eight questions in
[section 18](#18-decisions-asked-of-the-owner-at-gate-m0-17). That section first sorts the 52 rows by how
far the plan's own approval list already names them. A struck row sends the task in its "First task" column
back to planning. No agent substitutes another package.

Two things later tasks asked about have their own place here. The browser that the end-to-end tests start,
also inside `make ci`, is in the baseline ([8.1](#81-the-browser-in-make-ci-and-in-ci)). `@types/node` is
not ([13.1](#131-typesnode)); question 8 asks the owner about it.

## 1. Scope

In scope:

- One row for each third-party Go module, npm package, browser download, GitHub Action and external tool
  that the plan uses in M0 to M2.
- For each kind of row, the install profile: what pins it, how it is first installed, how later installs
  work, and how it is verified and audited.
- The Node and npm policy, the browser floor, and the commit SHA of each GitHub Action.
- What is deliberately not adopted, and what each other option of decision D-03 would add.
- How a row is added or changed after approval.

Out of scope, with the place that covers it:

| Subject | Covered by |
|---|---|
| Why npm, why this Node range, why this frontend stack | [ADR-0013](../../docs/adr/0013-package-manager-node-policy-and-frontend-stack.md) |
| Why this SQLite driver, the libc pin, the minimum Go version | ADR-0002, written by M0-13 |
| CI jobs, Makefile targets, which Go patch release CI runs | `tasks/foundation-ci/spec.md`, written by M0-09 |
| Pragmas, schema and migrations of the database | `tasks/store-schema-v1/spec.md` |
| Signalbox's own licence and any distribution of a binary | ADR-0026, written by M2-65 |
| Dependencies of milestone M3 (a graph layout library for M3-04, an OpenTelemetry package for M3-11) | Decided when each epic is split |
| MCP servers and plugins | None is proposed |

## 2. Tasks this spec covers

| Task | Takes from this sheet | Checks against this sheet |
|---|---|---|
| M0-19 Go CI workflows | The rows `actions/checkout` and `actions/setup-go` in [section 9](#9-github-actions), and the module checks of [6.4](#64-install-verify-and-audit), rule 4 | A test fails when a workflow action is not pinned to a 40-hex SHA, or when a pinned SHA differs from its row. The `go` job runs the module checks, if M0-09 puts them in its job table. |
| M0-24 SQLite store | The 25 rows in [section 6](#6-go-modules) and the commands in [6.4](#64-install-verify-and-audit) | `go.mod` equals the block in [6.1](#61-modules-written-to-gomod); a test fails when `modernc.org/libc` is not `v1.80.1` |
| M0-36 Web scaffold | Eleven of the rows in [7.1](#71-the-14-direct-packages), and [section 11](#11-node-and-npm-policy) | Every package in `web/package.json` is a row with the row's exact version; `npm ci --ignore-scripts` succeeds; `npm audit --omit=dev` reports no high or critical advisory |
| M0-40 Playwright harness | The row `@playwright/test`, the commands in [7.4](#74-install-verify-and-audit), [section 8](#8-browser-download), and [13.1](#131-typesnode) for the type check of `web/e2e/` | Only the downloads proposed in section 8 are installed; no system package is installed; `@types/node` is added only if the owner approves its row |
| M0-41 Web and e2e CI jobs | The rows `@vitest/coverage-v8` and `actions/setup-node`, the browser command in [8.1](#81-the-browser-in-make-ci-and-in-ci), the Node line of [section 11](#11-node-and-npm-policy), and the commands and audit rules in [7.4](#74-install-verify-and-audit) | The `web` job installs with scripts disabled; the `e2e` job installs the browser with the one command of 8.1; the full audit passes for the lockfile change |
| M1-45 Accessibility scans | The row `@axe-core/playwright`, and the commands and audit rules in [7.4](#74-install-verify-and-audit) | The package and version equal the row; the full audit passes for the lockfile change |

Gate M0-17 reads the whole sheet. M0-26 (binary measurements) and M2-65 (cross-builds) read
[6.3](#63-vetting-notes) for the set of modules linked on each platform.

## 3. Acceptance criteria

For this sheet:

1. Every dependency named in a `deps-added` line of the plan's outline has a row with the plan's version.
2. Every row has an exact version, a licence, a first task, a purpose, a use, an alternative and an
   install profile.
3. Every GitHub Action row has a 40-hex commit SHA that `git ls-remote` returns for its tag.
4. Section 13 names a router, a state library, a linter suite, a glob library, a UUID library, a syntax
   highlighter, a virtual list package and a file-watching package.
5. The package set holds no UI component framework (RA-034).
6. Each of V2-30, V4-08, RA-034 and D-03 is addressed in a section named in section 19.
7. The repository holds no manifest, lockfile or installed package when M0-08 ends.
8. The sheet says whether `@types/node` and the browser for the end-to-end tests are in the baseline, and
   why.

For the tasks that work under it:

9. M0-19 and M0-41: every `uses:` line in `.github/workflows/` matches a row of section 9, SHA and
   comment. A test fails otherwise. M0-19: the `go` job runs `go mod verify` and `go mod tidy -diff` with
   `GOFLAGS=-mod=readonly`, once `tasks/foundation-ci/spec.md` lists the step (6.4, rule 4).
10. M0-24: the requirements in `go.mod` equal the block in 6.1. `go mod verify`, `go mod tidy -diff` and
    the audit block of 6.4 exit 0. A test fails when `modernc.org/libc` is not `v1.80.1`. No Signalbox
    package imports `github.com/google/uuid`.
11. M0-36: `web/package.json` names only rows of 7.1 at their exact versions, has the `engines.node` of
    section 11 and no range. `web/.npmrc` equals the block in 7.4. `web/tsconfig.json` sets
    `skipLibCheck: true` (13.1). `npm ci --ignore-scripts` succeeds from the committed lockfile. The
    three audit commands of 7.4 exit 0. The lockfile meets rule 4 of 7.4. It was created at or after
    2026-12-31T05:16Z, or the owner chose otherwise.
12. M0-40: the lockfile gains `@playwright/test` 1.66.1, `playwright` and `playwright-core` and nothing
    else. The browser is installed with the command of 8.1. No system package is installed. The task notes
    say whether Playwright started the headless shell on the developer machine. `make typecheck` reads no
    file under `web/e2e/`, unless question 8 of section 18 added `@types/node`.
    `npm audit --audit-level=high` and `npm audit signatures` exit 0.
13. M0-41: the `web` job installs with `npm ci --ignore-scripts`. The `e2e` job runs the command of 8.1
    before `make e2e`. `npm audit --audit-level=high` and `npm audit signatures` exit 0 for the lockfile
    that gains `@vitest/coverage-v8` 5.1.2. Where the audits run in CI is decided by
    `tasks/foundation-ci/spec.md` ([7.4](#74-install-verify-and-audit), rule 7).
14. M1-45: `@axe-core/playwright` is added at 4.14.1 and brings only `axe-core`.
    `npm audit --audit-level=high` and `npm audit signatures` exit 0.

## 4. Verification steps

To check this sheet again on another day:

1. Run the three `git ls-remote` commands of section 9. Each prints the SHA of its row.
2. Read an npm row from the registry. `version` and `license` equal the row:

   ```sh
   npm view react@19.3.1 version license
   ```

3. Read a Go row from the module proxy. The answer names the version, its time and its origin:

   ```sh
   curl -sS https://proxy.golang.org/modernc.org/sqlite/@v/v1.64.0.info
   ```

4. Run the audit block of 6.4 in a module with the requirements of 6.1, which the repository is from M0-24
   on. It prints one empty result for each module and exits 0.

The checks that M0-08 ran on the two documents, with their results before and after, are in
`tasks/M0-08/todo.md`. They compare every row with the registry answers saved on the check date, and the
three examples (`go.mod`, `package.json`, the workflow lines) with the rows.

To check a task against this sheet, use the acceptance criterion with the task's id in section 3.

## 5. How to read this sheet

### 5.1 Row format

A dependency table is a table in this file whose header has the columns `Name`, `Version`, `Licence` and
`First task`. There are seven: in 6.1, 6.2, 7.1, 8, 9, 10.1 and 10.2. Every row of such a table is one
thing the owner approves or strikes. The tests of M0-19 and M0-36 read these columns, so a change to the
format is a change to those tests.

| Column | Content |
|---|---|
| `Name` | The name exactly as its registry spells it, alone in the cell and without backticks. A Go module path, an npm package name, `owner/repository` for a GitHub Action, the command name for a tool. |
| `Version` | One exact version, alone in the cell and without backticks, never a range. Go modules carry the leading `v`. npm versions are written as in `package.json`. For a GitHub Action it is the release tag. For a tool it is the version this sheet was checked with; [10.3](#103-accepted-versions) gives the versions that are accepted. |
| `Commit SHA` | GitHub Action tables only, in backticks: the 40-hex commit the tag pointed to. Workflows use the SHA, not the tag. |
| `Licence` | The first value in backticks: an SPDX expression (`LicenseRef-…` where no SPDX identifier fits). Text after it is a note. |
| `Use` | Starts with `runtime` (it ends up in the shipped binary, or the shipped binary runs it) or `development` (build, test and CI only). |
| `Purpose` | What Signalbox needs it for. |
| `Alternative considered` | What else was weighed, and why it lost. `None` with the reason where there was no choice. |
| `First task` | The id of the first task that needs it. Nothing installs it earlier. |
| `Install` | The id of an install profile in 5.2. |

Licences were read from the licence file or the registry field of the exact version. The sheet reports
them. It is not legal advice.

### 5.2 Install profiles

| Profile | Pinned by | First install | Later installs | Verified by | Audited by |
|---|---|---|---|---|---|
| `go-module` | `go.mod` (exact versions) and `go.sum` (a hash of each module's files and of its `go.mod`, checked against `sum.golang.org`) | `go get modernc.org/sqlite@v1.64.0`, then `go mod tidy`, in M0-24, once `internal/store` imports the driver ([6.4](#64-install-verify-and-audit)). Downloading runs no code from a module: Go has no install scripts. | A build downloads what `go.mod` names. `-mod=readonly` is the default, so a build never changes `go.mod`. | `go mod verify`, and `go mod tidy -diff`, which exits non-zero when `go.mod` or `go.sum` would change | The audit block of [6.4](#64-install-verify-and-audit): one OSV request with every module, and a pass rule. No scanner is adopted; see question 5 in section 18. |
| `npm-lockfile` | Exact versions in `web/package.json`, and `web/package-lock.json` (`lockfileVersion` 3, a sha512 of each tarball) | `npm install --package-lock-only --ignore-scripts` writes the lockfile and installs nothing. The lockfile diff is reviewed. Then `npm ci --ignore-scripts`. | `npm ci --ignore-scripts` while the manifest is unchanged. To add or change a package, the sequence of [7.4](#74-install-verify-and-audit) again. `web/.npmrc` disables scripts as well. | `npm ci` stops when `package.json` and the lockfile disagree, and never writes either file | `npm audit --audit-level=high`, `npm audit --omit=dev --audit-level=high` and `npm audit signatures` ([7.4](#74-install-verify-and-audit)) |
| `browser-download` | The version of `@playwright/test` in the lockfile. `playwright-core` 1.66.1 carries `browsers.json`, which names the browser revision. The archive itself is not hash-checked ([section 8](#8-browser-download)). | `npx playwright install --only-shell chromium`, in M0-40. Never with `--with-deps` on a developer machine. | The same command. It does nothing when the browser directory is already complete. | The smoke test of M0-40 starts the browser | Nothing separate: the revision changes only with the `@playwright/test` row |
| `action-sha` | The 40-hex commit SHA in the workflow file, with the tag in a trailing comment | The runner fetches the action when a job starts. Nothing is stored in the repository. | The same | The `repocheck` test of M0-19 compares every `uses:` line with [section 9](#9-github-actions) | When a pin changes: resolve the new tag with `git ls-remote` and read the changes between the two commits |
| `system-tool` | Not pinned by the repository | A developer or user installs it with the system's package manager. CI takes it from the runner image or from a `setup-*` action. | The same | The task that first needs it records `<tool> --version` in its notes; `engine-strict` checks Node | The system's package manager |

### 5.3 How the facts were checked

The check date in this sheet is 2026-12-26 Pacific time. Every version, licence, date and SHA below was
read from its registry in the first three hours of 2026-12-27 UTC, from a Linux x86-64 machine. That is one
day for every source in the table: no fact here is older. The row `sqlite3` was added later, and
[10.2](#102-tools-the-plan-uses-and-its-list-does-not-name) says when and how it was read. Requests were
unauthenticated and carried only public package names and versions.

| Facts | Source | How it was read |
|---|---|---|
| Go module versions, publish times, origin | `https://proxy.golang.org/<module>/@v/<version>.info` and `.mod` | `curl`, and Go 1.27.5 with `GOTOOLCHAIN=local` and its own module cache |
| Go module graph, what is linked, why a module is present | A scratch module outside the repository that imports only the driver | `go get`, `go mod tidy`, `go list -m all`, `go list -deps`, `go mod why -m`, `go mod verify`, `go version -m` |
| Go licences | The licence files of each module in that scratch module cache | Read |
| npm versions, licences, publish times, engines, scripts, signatures | `https://registry.npmjs.org/<name>/<version>` and `https://registry.npmjs.org/<name>` | `curl` |
| What the 14 packages resolve to | A lockfile-only resolution in a scratch directory | `npm install --package-lock-only --ignore-scripts` with npm 11.21.3, empty user and global configuration, its own cache |
| Contents of `vite`, `vitest`, `rolldown`, `@tailwindcss/vite`, `playwright`, `playwright-core`, `@playwright/test`, `fsevents`, `tailwindcss`, `@vitejs/plugin-react`, `@biomejs/biome`, `@types/node` and `undici-types` | The tarballs the registry names | Downloaded to scratch, sha512 compared with the lockfile or the registry document, unpacked, never executed |
| Browser archives | `https://cdn.playwright.dev/…` | Listed with HTTP range requests; three files read. Not downloaded whole, not executed. |
| GitHub Action SHAs, commit signatures, licences, inputs | `git ls-remote`, `https://api.github.com`, `https://raw.githubusercontent.com` | Read-only, unauthenticated |
| Advisories | npm's advisory service, `https://api.osv.dev/v1/querybatch`, `https://www.sqlite.org/cves.html` | `npm audit --package-lock-only`, `curl` |
| SPDX identifiers and OSI approval | `https://spdx.org/licenses/licenses.json`, list version 3.29.0 | `curl` |
| Tools | The machine itself | `--version`, the system package database, the tool's licence file |

Three pieces of third-party code were run. The scratch module was built with cgo off for four targets and
the Linux x86-64 binary was run once; it printed `sqlite_version: 3.54.1`. Two programs that were already
on the machine, in the caches of other projects, were started in scratch directories: the TypeScript 7.1.2
compiler ([13.1](#131-typesnode)) and Playwright's headless shell, revision 1260
([8.1](#81-the-browser-in-make-ci-and-in-ci)). No npm package was installed and no npm script ran.

Where a fact could not be checked, the text says "unverified" and [section 17](#17-unverified-items) names
the task that settles it.

## 6. Go modules

Signalbox requires one module directly, `modernc.org/sqlite`. `go mod tidy` writes it and nine indirect
modules to `go.mod`. `go.sum` holds two hashes for each of those ten and for fifteen more modules that the
module graph names but no Signalbox build compiles. Signalbox's own code imports only `modernc.org/sqlite`.

### 6.1 Modules written to `go.mod`

| Name | Version | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|
| modernc.org/sqlite | v1.64.0 | `BSD-3-Clause`. It embeds SQLite 3.54.1, which is in the public domain. | runtime: linked into every binary | The `database/sql` driver for SQLite that builds with cgo off | A cgo driver: it breaks simple cross-builds and the no-cgo rule of the product spec (line 33) | M0-24 | `go-module` |
| modernc.org/libc | v1.80.1 | `BSD-3-Clause`. Its notice file adds Go (BSD-3-Clause), musl libc (MIT, with some files under BSD-2-Clause), go-netdb (MIT) and NixOS/nixpkgs (MIT). | runtime: linked into every binary | The C runtime, in Go, that the translated SQLite code calls. It must stay at exactly this version. | None: the driver requires it | M0-24 | `go-module` |
| modernc.org/mathutil | v1.7.1 | `BSD-3-Clause` | runtime: linked into every binary | Imported by `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/memory | v1.12.1 | `BSD-3-Clause` | runtime: linked into every binary | Memory allocator; imported by `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| golang.org/x/sys | v0.49.0 | `BSD-3-Clause`, with a patent grant file | runtime: linked into every binary | System calls (`golang.org/x/sys/unix`); imported by the driver, `modernc.org/libc` and `modernc.org/memory` | None: comes with the driver row | M0-24 | `go-module` |
| github.com/dustin/go-humanize | v1.1.0 | `MIT` | runtime: linked into every binary | Imported by `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| github.com/google/uuid | v1.6.0 | `BSD-3-Clause` | runtime: linked into every binary | Imported by `modernc.org/libc`. Signalbox's own code does not import it. | None: comes with the driver row | M0-24 | `go-module` |
| github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | `BSD-3-Clause` | runtime: linked into every binary | Imported by `modernc.org/mathutil` | None: comes with the driver row | M0-24 | `go-module` |
| github.com/mattn/go-isatty | v0.0.24 | `MIT` | runtime: linked into macOS binaries only | Imported by `modernc.org/libc` on macOS | None: comes with the driver row | M0-24 | `go-module` |
| github.com/ncruces/go-strftime | v1.1.0 | `MIT` | runtime: linked into macOS binaries only | Imported by `modernc.org/libc` on macOS | None: comes with the driver row | M0-24 | `go-module` |

After `go mod tidy`, the requirements in `go.mod` are exactly these. The scratch module produced them
with Go 1.27.5:

```go.mod
require modernc.org/sqlite v1.64.0

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/sys v0.49.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)
```

The plan's wording is "the indirect modules its `go.mod` requires". The driver's own `go.mod` names
eleven modules. Two of them, `github.com/google/pprof` and `modernc.org/fileutil`, are used only by the
driver's tests, so `go mod tidy` does not write them to Signalbox's `go.mod`. They are rows in 6.2.

### 6.2 Modules in `go.sum` only

`go list -m all` reports these fifteen, and `go mod tidy`, `go mod download` and `go mod verify` download
them. `go mod why -m` shows each is reached only through the tests of the driver or of `modernc.org/libc`.
`go list -deps` shows no package of theirs in a Signalbox build for Linux or macOS on amd64 or arm64.

| Name | Version | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|
| github.com/google/pprof | v0.0.0-20261016150608-1facf8f91b50 | `Apache-2.0` | development: downloaded, never compiled | Named by the driver's `go.mod`; used only by the driver's tests | None: comes with the driver row | M0-24 | `go-module` |
| github.com/hashicorp/golang-lru/v2 | v2.0.7 | `MPL-2.0`. One directory carries a BSD-3-Clause notice (`simplelru/LICENSE_list`). | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| golang.org/x/mod | v0.42.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| golang.org/x/sync | v0.24.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| golang.org/x/tools | v0.52.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/cc/v4 | v4.30.6-0.20261101114202-1b9d1a076f6b | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/ccgo/v4 | v4.38.1 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/fileutil | v1.4.0 | `BSD-3-Clause` | development: downloaded, never compiled | Named by the driver's `go.mod`; used only by the driver's tests | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/gc/v2 | v2.6.5 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/gc/v3 | v3.2.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/goabi0 | v0.2.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/opt | v0.2.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/sortutil | v1.2.1 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/strutil | v1.2.1 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |
| modernc.org/token | v1.1.0 | `BSD-3-Clause` | development: downloaded, never compiled | Module graph only, through the tests of `modernc.org/libc` | None: comes with the driver row | M0-24 | `go-module` |

`github.com/hashicorp/golang-lru/v2` is the only MPL-2.0 module on the Go side. It is never compiled.

### 6.3 Vetting notes

| Module | Published (UTC) | Its `go` directive | Reached through |
|---|---|---|---|
| `modernc.org/sqlite` v1.64.0 | 2026-12-01T02:31:14Z | 1.26.0 | Signalbox |
| `modernc.org/libc` v1.80.1 | 2026-11-03T18:46:12Z | 1.26.0 | the driver |
| `modernc.org/mathutil` v1.7.1 | 2024-12-26T12:13:25Z | 1.21 | `modernc.org/libc` |
| `modernc.org/memory` v1.12.1 | 2026-08-19T16:36:49Z | 1.23.0 | `modernc.org/libc` |
| `golang.org/x/sys` v0.49.0 | 2026-10-06T18:35:47Z | 1.26.0 | the driver, `modernc.org/libc`, `modernc.org/memory` |
| `github.com/dustin/go-humanize` v1.1.0 | 2026-09-17T21:53:03Z | 1.21 | `modernc.org/libc` |
| `github.com/google/uuid` v1.6.0 | 2024-01-23T18:54:04Z | none | `modernc.org/libc` |
| `github.com/remyoudompheng/bigfft` | 2023-01-29T09:27:48Z | 1.12 | `modernc.org/mathutil` |
| `github.com/mattn/go-isatty` v0.0.24 | 2026-07-23T16:45:22Z | 1.20 | `modernc.org/libc`, on macOS |
| `github.com/ncruces/go-strftime` v1.1.0 | 2026-09-29T15:32:32Z | 1.24 | `modernc.org/libc`, on macOS |

The fifteen modules of 6.2 were published between 2022-11-13 and 2026-11-02.

| Question | Answer | How it was checked |
|---|---|---|
| Can the standard library do it? | No. `database/sql` is an interface; the standard library has no SQLite driver. | The product spec names this driver (line 33) |
| Transitive count | 9 indirect modules in `go.mod`; 24 modules besides the driver in the module graph; `go.sum` has 50 lines | `go mod tidy`, `go list -m all` |
| What is linked | 8 modules in a Linux binary, 10 in a macOS binary (the two extra are `go-isatty` and `go-strftime`), on amd64 and arm64 alike | `go version -m` on the four scratch binaries |
| Is that what the driver says? | Not for macOS. The driver's `LICENSE-3RD-PARTY.md` lists `go-isatty` and `go-strftime` as "in the module graph, not compiled into anything". The macOS builds link them. | That file, section 3, against the scratch binaries |
| Does any module compile C? | No. With cgo on, as in a `-race` run, no third-party package in the build has a cgo file. | `go list -deps` with `CGO_ENABLED=1` |
| The libc pin | The driver's `go.mod` requires `modernc.org/libc v1.80.1`. Its `doc.go` says: "When you import this package you should use in your go.mod file the exact same version of modernc.org/libc as seen in the go.mod file of this repository." | Both files, at v1.64.0 |
| Minimum Go | 1.26.0, from the driver, `modernc.org/libc` and `golang.org/x/sys`. The plan's `go 1.27.0` is above it. | The `go` directives above |
| Is it current? | v1.64.0 was the newest version on the check date, 25 days after its release. Its origin is `https://gitlab.com/cznic/sqlite`, commit `6a88625bbbb68b6e93f486ee2a6b04e00126e683`. | `https://proxy.golang.org/modernc.org/sqlite/@latest` and `@v/v1.64.0.info` |
| Do newer versions of its indirect modules exist? | Yes. On the check date the proxy also had `modernc.org/libc` v1.83.5, `modernc.org/memory` v1.13.2 and `golang.org/x/sys` v0.51.0. The rows keep the versions that the driver v1.64.0 names (rule 2 of 6.4). | `https://proxy.golang.org/<module>/@latest` |
| What else does the driver bundle? | sqlite-vec v0.1.9 (MIT) is linked only when `modernc.org/sqlite/vec` is imported, and code derived from SQLite's `test_demovfs.c` (public domain) only when `modernc.org/sqlite/vfs` is. Signalbox imports neither. | The driver's `LICENSE-3RD-PARTY.md`, section 1 |
| Known advisories | None for any of the 25 modules. For SQLite itself, the newest fix on its CVE page is in 3.54.0; the bundled version is 3.54.1. | The OSV query of 6.4 (a control query for an old `golang.org/x/net` returned 38); `https://www.sqlite.org/cves.html` |
| Size | A program that only opens a database and prints the SQLite version is 10,284,837 bytes for linux/amd64, 10,017,225 for linux/arm64, 10,250,848 for darwin/amd64 and 9,954,162 for darwin/arm64, with cgo off. The Linux binary is statically linked. | The scratch build. The product's own numbers are M0-26's. |

`github.com/google/uuid` is linked into the binary although "a UUID library" is on the list of things not
adopted ([section 13](#13-deliberately-not-adopted)). The rule there is about what Signalbox's own code
imports. It does not import this module, and a later task must not start to because the module is present.

If a binary is ever distributed, the BSD-3-Clause and MIT notices of the linked modules have to travel
with it. No task in M0 to M2 publishes one; ADR-0026 (M2-65) owns that question.

### 6.4 Install, verify and audit

M0-24 runs these from the repository root, after a file in `internal/store` imports `modernc.org/sqlite`.
Without that import `go mod tidy` removes the driver and every other requirement again; a scratch module
went from ten requirements to none. The commands were run in the scratch module on the check date:

```sh
go get modernc.org/sqlite@v1.64.0
go mod tidy
go mod verify
go mod tidy -diff
go list -m all
```

`go mod verify` printed `all modules verified`. `go mod tidy -diff` printed nothing and exited 0.
`go list -m all` printed the 25 modules of 6.1 and 6.2.

Rules:

1. After `go mod tidy`, the requirements in `go.mod` equal the block in 6.1. If they do not, M0-24 stops
   and asks.
2. Nobody runs `go get -u`. It would raise `modernc.org/libc` above the version the driver was validated
   against.
3. The driver and `modernc.org/libc` change together, in one commit, to the pair that the new driver's
   `go.mod` names.
4. `go mod verify` and `go mod tidy -diff` belong in CI on every build, with `GOFLAGS=-mod=readonly`:
   finding V2-30 asks for "module verification and read-only module mode in CI". The plan gives the step to
   no task. M0-19's card lists `fmt-check`, `vet`, `test`, `build` and `test-nocgo`, and neither it nor its
   outline names the module checks. This sheet asks for them in the `go` job; `tasks/foundation-ci/spec.md`
   (M0-09) lists the jobs and settles it. Until then only M0-24 runs them. Both exit 0 with that `GOFLAGS`,
   in the scratch module and in a module that has no requirement yet, as at M0-19.
5. Under default (a) there is no Go developer tool that is a module. If one is approved later, it is
   recorded with `go get -tool` and its own `-modfile`, so that the product's `go.mod` and `go.sum` do not
   change. Both flags exist in Go 1.27.5 (`go help get`, `go help build`); the combination was not run.

Audit. The Go toolchain has no vulnerability command. The audit is one request to the OSV database with
every module of `go list -m all` except Signalbox itself. From the repository root, in `bash`:

```sh
queries=$(go list -m -f '{{if not .Main}}{"package":{"ecosystem":"Go","name":"{{.Path}}"},"version":"{{.Version}}"}{{end}}' all | paste -sd, -)
clean=$(go list -m -f '{{if not .Main}}{}{{end}}' all | paste -sd, -)
answer=$(curl -sS -X POST -H 'Content-Type: application/json' \
  -d "{\"queries\":[$queries]}" https://api.osv.dev/v1/querybatch)
printf '%s\n' "$answer"
test -n "$queries" && test "$answer" = "{\"results\":[$clean]}"
```

Pass rule: the answer holds as many results as there are modules, 25 for the rows of 6.1 and 6.2, and every
one is `{}`. The last line tests that, so the exit status of the block is the gate. The exit status of
`curl` is not: it is 0 when advisories are found. The results come in the order of `go list -m all`; one with
a `vulns` list names the advisories of the module at that place.

| Run of this block | Result |
|---|---|
| The scratch module with the 25 modules | 25 empty results, exit 0 |
| A scratch module that requires `golang.org/x/net` v0.1.0, as a control | 41 advisories in its 4 modules, 38 of them for `golang.org/x/net`; exit 1 |
| A directory without a `go.mod` | Exit 1 |

`go mod verify` and `go mod tidy -diff` block M0-24, and also CI once the step of rule 4 exists. The
audit block blocks M0-24 and every change of a Go row: an advisory in its answer stops the task until the
owner has decided. It is repeated whenever a Go row changes ([section
15](#15-changing-the-sheet-after-approval)). That is not an audit on every CI build, which the
Engineering Playbook asks for in section 2.5. Closing the gap needs one more tool row; it is question 5
in section 18.

## 7. npm packages

### 7.1 The 14 direct packages

`react` and `react-dom` go under `dependencies`. The other twelve go under `devDependencies`.

| Name | Version | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|
| react | 19.3.1 | `MIT` | runtime: bundled into `web/dist`, which is embedded in the binary | The UI library the product spec names (line 37) | A smaller view library: not what the spec names | M0-36 | `npm-lockfile` |
| react-dom | 19.3.1 | `MIT` | runtime: bundled into `web/dist`, which is embedded in the binary | Renders React into the page | A smaller view library: not what the spec names | M0-36 | `npm-lockfile` |
| vite | 8.4.6 | `MIT` | development | Development server and production build | A bare bundler script: more code to own | M0-36 | `npm-lockfile` |
| @vitejs/plugin-react | 6.4.0 | `MIT` | development | The React transform and fast refresh for Vite | A bare bundler script: more code to own | M0-36 | `npm-lockfile` |
| tailwindcss | 4.3.5 | `MIT` | development: runs at build time; the CSS it writes ships | Styling, as the product spec names (line 37) | Hand-written CSS only | M0-36 | `npm-lockfile` |
| @tailwindcss/vite | 4.3.5 | `MIT` | development | Runs Tailwind inside the Vite build | Hand-written CSS only | M0-36 | `npm-lockfile` |
| typescript | 7.1.2 | `Apache-2.0` | development | Type checking with `tsc --noEmit` | None: the spec names TypeScript. TypeScript 6.0.3 is the fallback ([section 14](#14-decision-d-03-the-default-and-the-other-options)). | M0-36 | `npm-lockfile` |
| @types/react | 19.3.4 | `MIT` | development | Types for React | None: `tsc` needs them | M0-36 | `npm-lockfile` |
| @types/react-dom | 19.3.0 | `MIT` | development | Types for React DOM | None: `tsc` needs them | M0-36 | `npm-lockfile` |
| vitest | 5.1.2 | `MIT` | development | Unit tests for web logic, in a Node environment | The Node test runner: weaker TypeScript and Vite integration | M0-36 | `npm-lockfile` |
| @biomejs/biome | 2.6.12 | `MIT OR Apache-2.0` | development | Lint and format for the web code | ESLint with Prettier: many more packages, and `typescript-eslint` 8.77.0 does not accept TypeScript 7 | M0-36 | `npm-lockfile` |
| @playwright/test | 1.66.1 | `Apache-2.0` | development | End-to-end tests against the built binary | No real-browser test: the product spec requires them (line 516) | M0-40 | `npm-lockfile` |
| @vitest/coverage-v8 | 5.1.2 | `MIT` | development | Coverage for the web logic gate | No web coverage gate | M0-41 | `npm-lockfile` |
| @axe-core/playwright | 4.14.1 | `MPL-2.0` | development | Accessibility scans in the Playwright suite | Manual checks only | M1-45 | `npm-lockfile` |

`@vitest/coverage-v8` is pinned to 5.1.2 because it declares a peer dependency on exactly `vitest` 5.1.2.

These are the dependency fields of `web/package.json` once M1-45 has added the last package. M0-36 writes
the file by hand with the eleven packages whose first task is M0-36. M0-40, M0-41 and M1-45 each add
their one line. The name and the scripts are M0-36's and are not part of this sheet.

```json
{
  "private": true,
  "engines": {
    "node": "^22.12.0 || ^24.0.0 || >=26.0.0"
  },
  "dependencies": {
    "react": "19.3.1",
    "react-dom": "19.3.1"
  },
  "devDependencies": {
    "@axe-core/playwright": "4.14.1",
    "@biomejs/biome": "2.6.12",
    "@playwright/test": "1.66.1",
    "@tailwindcss/vite": "4.3.5",
    "@types/react": "19.3.4",
    "@types/react-dom": "19.3.0",
    "@vitejs/plugin-react": "6.4.0",
    "@vitest/coverage-v8": "5.1.2",
    "tailwindcss": "4.3.5",
    "typescript": "7.1.2",
    "vite": "8.4.6",
    "vitest": "5.1.2"
  }
}
```

### 7.2 What the lockfile adds

A lockfile-only resolution of exactly that manifest, with npm 11.21.3 on the check date, exited 0 without
a peer-dependency warning:

| Measure | Count |
|---|---|
| Packages in the lockfile, root excluded | 147 |
| Optional: platform binaries and fallbacks | 78 |
| Not optional | 69 |
| Would be installed on Linux x86-64 (`npm ci --dry-run`) | 75 |
| In the production tree (`--omit=dev`) | 3: `react`, `react-dom`, `scheduler` 0.28.0 |
| With an install script | 1: `fsevents` 2.3.3, optional and macOS only |
| Deprecated | 0 |
| Downloaded from `https://registry.npmjs.org/`, each with a sha512 | 141 |
| Carried inside another package's tarball, with no hash of their own | 6, inside `@tailwindcss/oxide-wasm32-wasi` 4.3.5 |

| Licence | Packages | Which |
|---|---|---|
| `MIT` | 91 | All that are not named below, the three of the production tree among them |
| `Apache-2.0` | 27 | `typescript` and its 21 platform packages, `@playwright/test`, `playwright`, `playwright-core`, `detect-libc`, `expect-type` |
| `MPL-2.0` | 14 | `@axe-core/playwright`, `axe-core` 4.14.1, `lightningcss` 1.33.0 and its 11 platform packages |
| `MIT OR Apache-2.0` | 11 | `@biomejs/biome` and its 10 platform packages |
| `0BSD` | 1 | `tslib` |
| `BSD-3-Clause` | 1 | `source-map-js` |
| `BlueOak-1.0.0` | 1 | `graceful-fs` |
| `ISC` | 1 | `picocolors` |

The seven identifiers in that table are all OSI-approved in SPDX list 3.29.0. The MPL-2.0 packages are
tools, used unchanged: `lightningcss` transforms CSS during the build, and `axe-core` is injected into the
page under test. Nothing in the plan copies a file of theirs into the repository or into the binary. The
three packages of the production tree are MIT.

The lockfile does not show packages that a tool has bundled into its own files. Vite's licence file lists
83 of them: 72 MIT, 7 ISC, 2 BSD-2-Clause, 1 Apache-2.0 and 1 CC0-1.0, which is not OSI-approved. The
bundled content of the other tools was not counted: unverified.

How much each direct package brings, following `dependencies` and `optionalDependencies` in that
lockfile. The sets overlap, so the column does not add up to 147.

| Package | Lockfile entries it reaches besides itself | Of those, with an `os` or `cpu` limit |
|---|---|---|
| `react` | 0 | 0 |
| `react-dom` | 1 | 0 |
| `vite` | 41 | 29 |
| `@vitejs/plugin-react` | 1 | 0 |
| `tailwindcss` | 0 | 0 |
| `@tailwindcss/vite` | 45 | 22 |
| `typescript` | 21 | 21 |
| `@types/react` | 1 | 0 |
| `@types/react-dom` | 0 | 0 |
| `vitest` | 22 | 0 |
| `@biomejs/biome` | 10 | 10 |
| `@playwright/test` | 2 | 0 |
| `@vitest/coverage-v8` | 19 | 0 |
| `@axe-core/playwright` | 1 | 0 |

Computed from the same lockfile, the eleven packages of M0-36 reach 130 entries, `@playwright/test` adds
3, `@vitest/coverage-v8` adds 12 and `@axe-core/playwright` adds 2. The eleven were not resolved on their
own for this sheet, so the lockfile M0-36 creates may differ from 130 by a few entries.

### 7.3 Vetting notes

All 14 exist at the exact version. Each was its package's `latest` tag on the check date. None is
deprecated. None has a `preinstall`, `install` or `postinstall` script. Every one carries registry
signatures.

| Package | Published (UTC) | Provenance attestation | Could the platform do it instead? |
|---|---|---|---|
| `react` 19.3.1 | 2026-10-14 | yes | No: the product spec names React 19 |
| `react-dom` 19.3.1 | 2026-10-14 | yes | No: it is React's renderer |
| `vite` 8.4.6 | 2026-12-24T05:15:29Z | yes | No: Node has no bundler or development server |
| `@vitejs/plugin-react` 6.4.0 | 2026-12-22T10:20:50Z | yes | No |
| `tailwindcss` 4.3.5 | 2026-11-06 | yes | Plain CSS would work; the product spec names Tailwind |
| `@tailwindcss/vite` 4.3.5 | 2026-11-06 | yes | No |
| `typescript` 7.1.2 | 2026-12-17 | no | No: nothing in Node or the browser checks types |
| `@types/react` 19.3.4 | 2026-12-14 | no | No |
| `@types/react-dom` 19.3.0 | 2026-09-09 | no | No |
| `vitest` 5.1.2 | 2026-11-25 | yes | Node's own test runner would work; rejected for weaker TypeScript and Vite integration |
| `@biomejs/biome` 2.6.12 | 2026-12-22T20:10:54Z | yes | No: there is no built-in linter or formatter |
| `@playwright/test` 1.66.1 | 2026-12-17 | yes | No: a real browser has to be driven |
| `@vitest/coverage-v8` 5.1.2 | 2026-11-25 | yes | No: Vitest reports coverage only through a provider package |
| `@axe-core/playwright` 4.14.1 | 2026-11-24 | yes | No: the alternative is manual checking |

Other findings:

- Peer ranges are met: `vitest` wants `vite` `^6.4.0 || ^7.0.0 || ^8.0.0`, `@vitejs/plugin-react` wants
  `^8.0.0`, `@tailwindcss/vite` wants `^5.2.0 || ^6 || ^7 || ^8`, `react-dom` wants `react` `^19.3.1`, and
  `@types/react-dom` wants `@types/react` `^19.3.0`.
- `typescript` 7.1.2 ships its compiler as 21 per-platform packages and a `tsc` command. The 7 line began
  with 7.0.2 on 2026-07-08. Whether `tsc --noEmit` accepts the scaffold is unverified until M0-36 runs it.
- `vite` and `vitest` name `@types/node` as an optional peer. It is not in the set ([13.1](#131-typesnode)).
- `fsevents` 2.3.3 is the one package the lockfile flags with an install script. Its tarball holds a
  prebuilt `fsevents.node` and its own `package.json` has no install script. Whether Vite's file watching
  works on macOS when scripts are disabled is unverified.
- `@axe-core/playwright` declares a `prepare` script. npm's documentation has `prepare` run for the
  project's own package and for a package installed from git, not for one installed from the registry.
  `web/.npmrc` disables scripts in any case.
- Three optional fallback packages (`@rolldown/binding-wasm32-wasi`, `@tailwindcss/oxide-wasm32-wasi` and
  the `@napi-rs/wasm-runtime` inside it) need Node 22.13.0 in the 22 line. npm marks an optional package
  whose engine check fails as not installed and carries on (read in npm's source), so Node 22.12 only
  loses fallbacks it does not use. Unverified by a run on Node 22.12.
- `npm audit` against the lockfile found 0 vulnerabilities, with and without `--omit=dev`.

### 7.4 Install, verify and audit

`web/.npmrc`, in full. npm 11.21.3 read all five lines from a project file without a warning:

```ini
ignore-scripts=true
save-exact=true
engine-strict=true
min-release-age=7
audit-level=high
```

| Line | Effect | How it was checked |
|---|---|---|
| `ignore-scripts=true` | No lifecycle script of any package runs during an install. `npm run <name>` still runs the named script, but not its `pre` and `post` scripts. | npm's configuration reference |
| `save-exact=true` | `npm install <package>` writes an exact version instead of a `^` range | npm's configuration reference |
| `engine-strict=true` | An install fails with `EBADENGINE` when Node is outside `engines.node`. Without it npm only warns. | Scratch runs of `npm install` and `npm ci --dry-run` with a manifest that asks for a Node that does not exist: exit 1 with the setting, exit 0 and a warning without |
| `min-release-age=7` | When npm chooses versions, it chooses only versions published more than 7 days ago | npm's configuration reference, and the runs in [section 11](#11-node-and-npm-policy) |
| `audit-level=high` | `npm audit` exits non-zero only for a high or critical advisory | npm's configuration reference |

The commands, from `web/`. They create the lockfile and they also change it. M0-36 runs them for its eleven
packages. M0-40, M0-41 and M1-45 each add their one line to `web/package.json` by hand and then run the
same five. The diff of the lockfile is read after the first command, before the second installs anything:

```sh
npm install --package-lock-only --ignore-scripts
npm ci --ignore-scripts
npm audit --audit-level=high
npm audit --omit=dev --audit-level=high
npm audit signatures
```

Every install that does not change the manifest is `npm ci --ignore-scripts` alone. `npm ci` cannot take in
a new package: it stops when `package.json` and the lockfile disagree.

| Command | Run for this sheet? | Result |
|---|---|---|
| `npm install --package-lock-only --ignore-scripts` | Yes, in a scratch directory | Exit 0; a lockfile with 147 packages |
| The same, after one line was added to `package.json` by hand | Yes, in scratch, once each for `@playwright/test`, `@vitest/coverage-v8` and `@axe-core/playwright`, with the `.npmrc` above and a lockfile without that package | `npm ci --dry-run` first stopped with `EUSAGE` and left the lockfile alone. Then the command exited 0 and `npm ci --dry-run` passed. No version of another package changed; each result equals the full lockfile byte for byte. |
| `npm ci --ignore-scripts` | Only as `npm ci --dry-run --ignore-scripts` | Exit 0; it would add 75 packages on Linux x86-64. A real install is unverified. |
| `npm audit --audit-level=high` | As `npm audit --package-lock-only --audit-level=high` | `found 0 vulnerabilities` |
| `npm audit --omit=dev --audit-level=high` | As above, with `--package-lock-only` | `found 0 vulnerabilities` |
| `npm audit signatures` | No. It reads the installed packages, and nothing was installed. | Unverified |

Which audit blocks a task:

| Command | Covers | Blocks |
|---|---|---|
| `npm audit --audit-level=high` | The whole lockfile, development packages included | Every task that changes `web/package-lock.json`: M0-36, M0-40, M0-41 and M1-45. A high or critical advisory stops the task with a Needs decision note. |
| `npm audit signatures` | The registry signature of every installed package | The same four tasks: M0-36, M0-40, M0-41 and M1-45 |
| `npm audit --omit=dev --audit-level=high` | The three packages that ship: `react`, `react-dom`, `scheduler` | M0-36, whose own check names it. It is a subset of the first command, so it can never fail when the first one passes. It says nothing about the packages of M0-40, M0-41 and M1-45, which are all development packages. |

M0-36's check is written as `npm audit --omit=dev`, without a level. npm's default for `audit-level` is
null, and then any advisory fails the command. The line `audit-level=high` in `web/.npmrc` gives the short
form the same threshold as the long one, as long as it runs in `web/`. A low or moderate advisory blocks
nothing; the task lists it in its notes.

Rules:

1. `web/package.json` is written by hand. No remote scaffolder (`npm create …`) is run.
2. Every direct dependency is an exact version.
3. The lockfile is created and changed without installing, its diff is read, and only then are packages
   installed.
4. M0-36 asserts on the lockfile: every `resolved` value starts with `https://registry.npmjs.org/`, and
   every entry that has a `resolved` value has an `integrity` value that starts with `sha512-`.
5. `web/package.json` does not rely on `pre` or `post` scripts. They do not run.
6. The first lockfile waits for the release-age window ([section 11](#11-node-and-npm-policy)).
7. CI installs with `npm ci --ignore-scripts`. `npm audit --audit-level=high` and `npm audit signatures`
   belong in CI on every build: findings V2-30 and V4-08 and the playbook, section 2.5, ask for it. The
   plan does not agree with itself on who adds them: M0-36's card gives the CI audit to M0-41, and
   M0-41's outline does not name it and its card rules it out. This sheet asks for the step in the `web`
   job; `tasks/foundation-ci/spec.md` (M0-09) lists the jobs and settles it. Until then the audit runs
   in the four tasks above.
8. The page loads nothing from another origin: no script, style, font or image from a CDN. The smoke test
   of M0-40 fails on a content-security-policy violation.
9. `npm ci` empties `web/node_modules` before it installs. Nothing else in the repository is removed.

## 8. Browser download

`@playwright/test` 1.66.1 does not contain a browser. `npm ci --ignore-scripts` downloads none. The
command `npx playwright install` does, into a cache directory outside the repository:
`~/.cache/ms-playwright` on Linux (under `XDG_CACHE_HOME` when that is set) and
`~/Library/Caches/ms-playwright` on macOS.

The plan's row says "its matching Chromium build". In Playwright 1.66.1 that is three downloads, and they
are not alike. `browsers.json` in `playwright-core` 1.66.1 names them:

| Name | Version | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|
| chromium-headless-shell | 161.0.8219.4 | `BSD-3-Clause`. The archive's `LICENSE.headless_shell` opens with the Chromium licence and carries the notices of several hundred bundled components, FFmpeg under LGPL 2.1 or later among them. | development | The browser Playwright starts for a headless run. Playwright revision 1260. | The full Chrome for Testing build, below | M0-40 | `browser-download` |
| ffmpeg | 1013 | `LGPL-2.1-or-later`. The archive holds the program and `COPYING.LGPLv2.1`. | development | Video recording of a test run. `playwright install` fetches it with any Chromium. The version is Playwright's revision number. | None: it comes with the browser install | M0-40 | `browser-download` |

Not proposed:

| Download | Version | Terms | Why it is not proposed |
|---|---|---|---|
| `chromium`, which `browsers.json` titles "Chrome for Testing" | 161.0.8219.4, revision 1260 | Its `ABOUT` file reads "Google Chrome", "Copyright 2026 Google LLC. All rights reserved." and "See the Terms of Service at chrome://terms." It bundles the Widevine module, whose licence file says "The Software is not open source software." | It is needed only for headed runs. The headless shell runs every test the plan names. Its archive holds no Widevine module, and its one licence file is the open-source notice file. |

### 8.1 The browser in `make ci` and in CI

The browser binary is in the baseline: it is the two rows above. The plan needs it in three places:

| Where | Who installs it | When |
|---|---|---|
| `make e2e` on a developer machine (M0-40) | The developer, once per machine and per `@playwright/test` version | Before the first run |
| `make ci` on a developer machine, which runs `make e2e` from M0-41 on | The same installation | The same |
| The hosted `e2e` job (M0-41) | A step of the job, after `npm ci --ignore-scripts` and before `make e2e` | Every run. Whether the runner image already carries this build is unverified; the command does nothing if it does. |

The command, run from `web/`. The first form is for CI, the second for a developer machine:

```sh
npx playwright install --only-shell chromium
PLAYWRIGHT_SKIP_BROWSER_GC=1 npx playwright install --only-shell chromium
```

The variable matters because the browser cache is shared by every project of the user. Without it,
Playwright first deletes each cached browser that no Playwright installation still on disk refers to, and
prints "Removing unused browser at …" (read in the source of `playwright-core` 1.66.1; not run).

Why it is a separate row and a separate command: `npm ci --ignore-scripts` does not fetch it, it is 138 MB
of third-party code under its own licences, and nothing but TLS protects the download. So no install
script and no test run fetches it without being asked. Whether a Makefile target wraps the command is
`tasks/foundation-ci/spec.md`'s to say.

On the machine this sheet was written on, the cache already held `chromium_headless_shell-1260` and
`ffmpeg-1013`, each with Playwright's `INSTALLATION_COMPLETE` marker, so the command has nothing to
download there. That headless shell was started once for this sheet, directly and not through Playwright,
with `--dump-dom` and a page that runs a script. It exited 0, printed the page, and reported
`HeadlessChrome/161.0.8219.4`. `ldd` found every library. So the build runs on this Arch-based machine.
That Playwright starts it there is still for M0-40 to show.

### 8.2 Facts behind the rows

Read for Linux x86-64 only:

- The headless shell is `https://cdn.playwright.dev/builds/cft/161.0.8219.4/linux64/chrome-headless-shell-linux64.zip`,
  138,014,538 bytes. The full build is `chrome-linux64.zip` in the same directory, 218,035,902 bytes.
  ffmpeg is `https://cdn.playwright.dev/dbazure/download/playwright/builds/ffmpeg/1013/ffmpeg-linux.zip`,
  2,302,701 bytes.
- `npx playwright install --only-shell chromium` installs the headless shell and ffmpeg and leaves the
  full build out. Read in the source of `playwright-core` 1.66.1; not run. M0-40 runs it.
- A headless launch uses the headless shell; a headed launch uses the full build. A developer who wants
  to watch a test run needs the full build and accepts Google's terms for it. CI does not.
- Playwright checks the HTTP status and the byte count of a download. It does not check a hash. The
  integrity of the browser rests on TLS to `cdn.playwright.dev`.
- `--with-deps` installs operating-system packages, through `sudo` when the user is not root. It is never
  used on a developer machine, as M0-40's card says. Whether the `ubuntu-24.04` runner needs it is
  unverified.
- Playwright's platform table names Ubuntu 18.04 to 26.04 and Debian 11 to 13. On another Linux
  distribution it prints "BEWARE: your OS is not officially supported by Playwright; downloading fallback
  build" and continues (read in the source).
- The macOS archives were not read: unverified.

## 9. GitHub Actions

| Name | Version | Commit SHA | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|---|
| actions/checkout | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` | `MIT` | development: CI only | Checks the repository out on the runner | Runner-image tools only: unpinned versions | M0-19 | `action-sha` |
| actions/setup-go | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | `MIT` | development: CI only | Installs the Go toolchain that `go.mod` names | Runner-image tools only: unpinned versions | M0-19 | `action-sha` |
| actions/setup-node | v7.2.0 | `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce` | `MIT` | development: CI only | Installs Node for the `web` and `e2e` jobs | Runner-image tools only: unpinned versions | M0-41 | `action-sha` |

Each SHA was resolved with a read-only `git ls-remote`. These are the commands; each prints one line, the
SHA above and the tag. The tags are lightweight, so no `^{}` line follows.

```sh
git ls-remote https://github.com/actions/checkout.git refs/tags/v7.0.1 'refs/tags/v7.0.1^{}'
git ls-remote https://github.com/actions/setup-go.git refs/tags/v7.1.0 'refs/tags/v7.1.0^{}'
git ls-remote https://github.com/actions/setup-node.git refs/tags/v7.2.0 'refs/tags/v7.2.0^{}'
```

| Action | Newest release tag on the check date | Commit date (UTC) | Commit signature | Runtime |
|---|---|---|---|---|
| `actions/checkout` | v7.0.1; the tag `v7` pointed to the same commit | 2026-07-17T18:45:11Z | valid, per the GitHub API | `node24` |
| `actions/setup-go` | v7.1.0; the tag `v7` pointed to the same commit | 2026-11-17T02:54:41Z | valid, per the GitHub API | `node24` |
| `actions/setup-node` | v7.2.0; the tag `v7` pointed to the same commit | 2026-12-02T02:44:01Z | valid, per the GitHub API | `node24` |

The licence file at each SHA is the MIT licence, "Copyright (c) 2018 GitHub, Inc. and contributors".

A workflow names an action like this, and in no other way:

```yaml
- uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
- uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
- uses: actions/setup-node@8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce # v7.2.0
```

Rules and notes:

1. No workflow uses an action that has no row here, and none uses a tag or a branch in place of the SHA.
2. `actions/setup-go` at this SHA can read `go-version-file: go.mod`. Its README says that it uses the
   `toolchain` directive when there is one and the `go` directive otherwise. With `go 1.27.0` and no
   `toolchain` line it is asked for 1.27.0. So `tasks/foundation-ci/spec.md`, section 6.2, does not use
   that input: CI asks for `go-version: '1.27'` with `check-latest: true`.
3. Inputs that exist at these SHAs, read from each `action.yml`: `persist-credentials` and `fetch-depth`
   (`actions/checkout`); `go-version`, `go-version-file`, `check-latest`, `cache` and
   `cache-dependency-path` (`actions/setup-go`); `node-version`, `node-version-file`, `check-latest`,
   `cache`, `package-manager-cache` and `cache-dependency-path` (`actions/setup-node`). M0-19 and M0-41
   read the inputs they use again when they write the workflow.
4. The runner image `ubuntu-24.04` (M0-19) is not pinned by this sheet. What it carries is unverified.
5. Finding V2-30 names a "workflow lockfile" as another way to pin actions. It was not examined:
   unverified. Full SHAs are what the plan and M0-19's tests use.
6. The Purpose cells of `actions/setup-go` and `actions/setup-node` stay word for word as they were when
   gate M0-17 recorded the two rows on 2026-12-26: a change to an approved row needs the owner's own words.
   Two of their statements are behind `tasks/foundation-ci/spec.md`, section 6.2. CI asks for the newest Go
   1.27 release and not for the one that `go.mod` names (rule 2), and the `cross` job of M2-65 uses
   `actions/setup-node` beside `web` and `e2e`. Section 18 puts the change of the two cells to the owner.

## 10. Tools that are used and not vendored

The repository downloads none of these. The version column is what this sheet was checked with.

### 10.1 Tools in the plan's list

| Name | Version | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|
| go | 1.27.5 | `BSD-3-Clause` | development | Build, test, `gofmt` and `go vet`. `go.mod` carries `go 1.27.0`, written by hand. | An older Go: it loses the standard-library JSON v2, UUID and `synctest` packages the plan relies on | M0-01 | `system-tool` |
| gcc | 16.2.1 | `GPL-3.0-or-later WITH GCC-exception-3.1` | development | The C compiler that `go test -race` needs. The product builds with cgo off and compiles no C. | No race tests: the product spec requires them (line 510) | M0-01 | `system-tool` |
| node | 26.15.1 | `MIT` | development | Runs npm, Vite, Vitest, Playwright and the launchers of Biome and `tsc` | None: Vite, Vitest and Playwright each declare a Node engine | M0-36 | `system-tool` |
| npm | 11.21.3 | `Artistic-2.0` | development | Installs the web packages from the lockfile and audits them | pnpm, yarn or bun: a second tool to install; npm ships with Node | M0-36 | `system-tool` |
| git | 2.56.1 | `GPL-2.0-only` | runtime: the user installs it. Also development, for test fixtures. | Collectors read repository state by running the user's git | A Go git library: a large dependency that behaves differently from the user's git | M1-13 | `system-tool` |
| gh | 2.106.0 | `MIT` | runtime, optional: the user installs it and logs in | Pull request and check data | Calling the GitHub API with a token: Signalbox would hold a credential | M1-22 | `system-tool` |

The plan gives `git` two first tasks: M1-13 for tests and M1-16 for the running product.

The plan has one row for "Node with npm"; here they are two rows, because their versions and licences
differ. The plan's reason against pnpm, yarn and bun is "not on the CI image or not installed here".
On the machine this sheet was written on, pnpm and yarn are not installed and bun is (`command -v`). The
reason in the `npm` row does not depend on that.

### 10.2 Tools the plan uses and its list does not name

| Name | Version | Licence | Use | Purpose | Alternative considered | First task | Install |
|---|---|---|---|---|---|---|---|
| make | 4.4.1 | `GPL-3.0-or-later` | development | Runs the `Makefile` targets that M0-45 adds and CI calls | None: the product spec plans a `Makefile` (line 470) | M0-45 | `system-tool` |
| sqlite3 | 3.54.1 | `blessing`. SQLite is in the public domain. | development: tasks try the restore commands with it. An operator can use it for a restore; the product never runs it. | Checks a backup before a restore moves any file, and the restored database after it (`tasks/store-schema-v1/spec.md`, section 8.3) | The way without it in the same section: a damaged backup then shows only at the next start, after the files were moved | M0-25 | `system-tool` |

`make` is GNU Make. It is on this sheet so that the owner sees it; question 6 in section 18 asks for it.

`sqlite3` is the command-line program of SQLite, not the Go driver of section 6. The row was added on
2026-12-27, after the record of gate M0-17 ([section 18](#18-decisions-asked-of-the-owner-at-gate-m0-17)).
Its version was read on that day from the program on the development machine, and its licence from the
licence file of its system package. No task installs it.

### 10.3 Accepted versions

| Tool | Accepted versions | Why | Who checks |
|---|---|---|---|
| `go` | 1.27.x | The driver needs 1.26.0 or newer. The plan uses `encoding/json/v2`, `uuid` and `testing/synctest`; all three are in the standard library of 1.27.5 (`go list std`). | M0-01 wrote `go 1.27.0` |
| `gcc` | Any that `go test -race` accepts | Unverified which is the oldest | M0-19, on the runner |
| `node` | `^22.12.0 \|\| ^24.0.0 \|\| >=26.0.0` | [Section 11](#11-node-and-npm-policy) | `engine-strict`, at every install |
| `npm` | 11.10.0 or newer to create or change the lockfile | `min-release-age` first appears in npm 11.10.0, per npm's changelog | M0-36 records `npm --version` |
| `git` | 2.45.1 or newer | The collectors pass `--no-lazy-fetch` on every call (task M1-16). The release notes of git 2.45.0 introduce that option, and git ends with status 129 on a global option it does not know (run on 2.56.1). 2.45.0 itself fetches missing content in a diff in spite of the option, and that can start a program that the repository names (run in M1-15). 2.45.1 obeys it, and its release notes name five security issues that it fixes. ADR-0014 (M0-15) records the reason. Corrected on 2026-12-26, after the review of the plan. Raised from 2.45.0 on 2026-12-27 by the owner (`tasks/v1-plan/todo.md`, the record of gate M0-17). | M1-16 reads `git version` at start-up. M1-13 ran its fixtures on 2.56.1. The integration tier ran on 2.45.0 and on 2.45.1 on 2026-12-27 (`tasks/M0-19/todo.md`). |
| `gh` | Unverified | Optional at run time | M1-22 |
| `make` | Unverified | 4.4.1 is what was checked | M0-45 |
| `sqlite3` | 3.38 or newer | The tables are `STRICT` and use JSON functions (`tasks/store-schema-v1/spec.md`, section 8.3) | M0-25 records `sqlite3 --version` |

The licences of `gcc`, `git` and `make` are copyleft. Signalbox runs these programs as separate processes
and does not link or redistribute them.

## 11. Node and npm policy

The reasons are in [ADR-0013](../../docs/adr/0013-package-manager-node-policy-and-frontend-stack.md).
These are the values.

| Setting | Value |
|---|---|
| Package manager | npm, as bundled with Node |
| Manifest | `web/package.json`, written by hand, `"private": true`, exact versions |
| Lockfile | `web/package-lock.json`, committed, `lockfileVersion` 3 |
| `engines.node` | `^22.12.0 \|\| ^24.0.0 \|\| >=26.0.0` |
| Enforcement | `engine-strict=true` in `web/.npmrc` |
| Install command | `npm ci --ignore-scripts` for every install that does not change the manifest; the sequence of [7.4](#74-install-verify-and-audit) for one that does |
| Scripts | Disabled: `ignore-scripts=true` |
| Release-age window | 7 days: `min-release-age=7` |
| Audit threshold | High: `audit-level=high` |
| Node in CI | The newest Node 26 release (`node-version: '26'`), the line this sheet was checked on |
| npm that may change the lockfile | 11.10.0 or newer |

The range is Vitest 5.1.2's own `engines.node`, the narrowest in the set. It admits Node 22 from 22.12.0,
Node 24, and Node 26 and later. It rejects Node 23 and Node 25, which a plain `>=22.12` would admit.
Every non-optional package in the scratch lockfile accepts every version in the range (checked with npm's
own `semver` module).

| Node line | Long-term support since | Maintenance from | End of life | Newest release on the check date | npm it bundles |
|---|---|---|---|---|---|
| 22 | 2024-10-29 | 2025-10-21 | 2027-04-30 | 22.24.0 | 10.9.9 |
| 24 | 2025-10-28 | 2026-10-20 | 2028-04-30 | 24.24.0 | 11.21.3 |
| 26 | 2026-10-28 | 2027-10-20 | 2029-04-30 | 26.15.1 | 11.21.3 |

Node 22 bundles npm 10. Node 24.0.0 bundled npm 11.3.0. Both are older than 11.10.0. What such an npm does
with the `min-release-age` line is unverified, and `engines` does not name npm, because that would stop a
developer who uses the npm that came with Node 22. So the rule is about who changes the lockfile: only an
npm of 11.10.0 or newer does.

The release-age window, observed with npm 11.21.3:

| Situation | Result |
|---|---|
| No lockfile, `min-release-age=7`, `npm install --package-lock-only` | It did not finish and was stopped after five minutes. `vite` 8.4.6 was two days old. npm's log shows `vite` 8.4.4 placed for the packages that accept a range, and the manifest of the pinned 8.4.6 requested 1,124 times. It printed `ERESOLVE overriding peer dependency` warnings and no error. |
| Lockfile present, `min-release-age=7`, `npm install --package-lock-only` | Exit 0. The lockfile was unchanged, byte for byte. |
| Lockfile present, `min-release-age=7`, `npm ci --dry-run` | Exit 0. It would install `vite` 8.4.6. |

So the window acts when npm chooses versions, not when it installs from a complete lockfile. A real
`npm ci` is unverified until M0-36 runs one.

On the check date 33 of the 147 lockfile entries were younger than seven days: `vite`, `rolldown` and its
16 platform packages, `magic-string`, `@vitejs/plugin-react`, `tinybench`, `@biomejs/biome` and its 10
platform packages, and `@oxc-project/types`. The youngest is `vite` 8.4.6. It is seven days old at
2026-12-31T05:15:29Z.

Why seven days: finding V2-30 asks for a cool-down and names no length, so the length is a judgement of
this sheet and not a measured value. The window helps only if somebody else notices a bad release and has it
withdrawn before it ends. Seven days always hold five weekdays. Three days can fall on a weekend or a
holiday, as they do now: `vite` 8.4.6 came out on 24 December. The price is the wait, here about four days
for M0-36 and for every web task after it. A shorter window is question 3 in section 18.

Rule: M0-36 creates the lockfile at or after 2026-12-31T05:16Z. If it is reached earlier, it is blocked
until then and continues with work that does not need the lockfile. It does not remove the
`min-release-age` line or override it on the command line. Question 3 in section 18 gives the owner's
other choices.

## 12. Browser floor

The floor is Chrome 111, Edge 111, Safari 16.4 (also on iOS) and Firefox 128.

| Source | What it says |
|---|---|
| Tailwind CSS, `https://tailwindcss.com/docs/compatibility` | "the core functionality of the framework specifically depends on these browser versions", followed by the list Chrome 111 (released March 2023), Safari 16.4 (released March 2023), Firefox 128 (released July 2024) |
| Vite 8.4.6, the default `build.target`, read in its tarball | `'baseline-widely-available'`, which is `chrome111`, `edge111`, `firefox114`, `safari16.4`, `ios16.4` |

For each browser the floor is the higher of the two, which only changes Firefox: 128 instead of 114.
M0-36 leaves Vite's `build.target` at its default.

The floor is what the build tools target. It is not what has been seen to work. The automated tests run
on one browser, Playwright's Chromium 161.0.8219.4. No task in the plan tests Safari, Firefox or a floor
version: unverified.

## 13. Deliberately not adopted

None of these is in the approved set. An agent that finds it needs one stops and asks.

| Not adopted | Named candidates | Why not | What Signalbox does instead |
|---|---|---|---|
| A Go router | `github.com/go-chi/chi/v5` | The standard library can express every route of the product spec's section 4.2 (finding V2-03, ADR-0003). The product spec allows either (line 32). | `net/http` patterns |
| A Go linter suite | `golangci-lint`, `staticcheck` | Option (b) of decision D-03. The default keeps to what the Go toolchain carries. | `gofmt` and `go vet` |
| A glob library | A `**` matcher such as `doublestar` | A small matcher that finding V2-30 recommends writing in-house. `go doc path.Match`: "'*' matches any sequence of non-/ characters", so the standard library has no `**`, which `protectedGlobs` needs (product spec line 148). | An in-house `**` matcher with table tests |
| A UUID library | `github.com/google/uuid` as a direct import | The standard library of Go 1.27 has a `uuid` package | That package |
| A Go migration library, a flag library | None named | Outside the minimal list that finding V2-30 recommends | An in-house migration runner; the standard library's `flag` |
| A file watcher (a file-watching package) | `fsnotify` | The product spec's worktree watcher runs git "periodically" (line 350), so nothing waits for a file event | Polling |
| A state library | `zustand`, `@tanstack/react-query` | One more package in the shipped bundle, for a store the plan writes and tests itself. This departs from the two options the product spec names (line 37) and is part of what the owner approves. | A hand-written store and stream subscriber |
| A client router | `react-router` | A runtime package for a handful of routes | Hand-written routing |
| A UI component framework | Any | Requirement RA-034, product spec line 37: "Avoid heavy UI component frameworks that obscure dense information layouts." | Hand-written components. M0-36 checks `package.json` against section 7.1. |
| A syntax highlighter | None named | Not in the minimal list of finding V2-30, which has diff colouring "hand-written or approved one by one" | Hand-written diff colouring (product spec line 424) |
| A virtual list package | None named | The same line of finding V2-30, for list virtualisation | Hand-written list windowing (product spec line 431) |
| An icon package | None named | Finding V4-08 recommends hand-written icons | Hand-written icons |
| A command-palette package | `cmdk` | The plan moves the palette of product spec line 383 to M3-12. `cmdk` 1.1.1 brings four dependencies. | Nothing in M0 to M2; the shortcut shows a hint |
| jsdom and a component test library | `jsdom`, `@testing-library/react` | A simulated DOM cannot check layout, focus visibility, the drawer splitter or list windowing (finding V4-03), and `jsdom` would raise the Node floor ([section 14](#14-decision-d-03-the-default-and-the-other-options)) | Vitest in a Node environment for logic; Playwright for the UI |
| Node type package | `@types/node` | [13.1](#131-typesnode) | [13.1](#131-typesnode) |
| ESLint and Prettier | `eslint`, `typescript-eslint`, `prettier` | Many more packages, and `typescript-eslint` 8.77.0 does not accept TypeScript 7 | Biome |
| A second package manager | pnpm, yarn, bun | One more tool to install and pin; npm ships with Node | npm |
| A remote scaffolder | `npm create vite` | It downloads and runs code nobody here has read | `web/` is written by hand |
| Assets from a CDN | None named | The page would load code from another origin (finding V2-30) | Everything the page loads is embedded in the binary |
| A Go vulnerability scanner | `govulncheck` | Not in the plan's list | The OSV query of 6.4. Question 5 in section 18. |

Each hand-written primitive (store, stream client, router, keyboard manager, dialog, splitter, diff
renderer, list windowing) is its own small pull request with tests first.

### 13.1 `@types/node`

`@types/node` is not in the baseline. The default of decision D-03 is 14 npm packages, and the plan's list
(section 4) leaves this one out.

M0-36 does not need it, on one condition: `web/tsconfig.json` sets `skipLibCheck: true`. Its
`vite.config.ts` uses no Node API, but it imports the types of Vite, whose own type file begins with
`/// <reference types="node" />` and imports `node:http`, `node:http2` and others. The setting leaves errors
inside type files (`.d.ts`) unreported. With it the planned configuration passes; without it `tsc` asks for
`@types/node`. The price is that a real mistake in a package's type file is not reported either. M0-36 stops
and asks only if an error remains with the setting on.

M0-40 does need Node APIs. Its global setup starts the built binary and creates a temporary data directory.
That does not stop its tests from running, since Playwright "does not check the types and will run tests
even if there are non-critical TypeScript compilation errors"
(`https://playwright.dev/docs/test-typescript`). It does limit the type check. The TypeScript 7.1.2
compiler, with `--strict` and `--module esnext`, gave this on small files beside the unpacked packages at
the versions of 7.1:

| File | `@types/node` | `skipLibCheck: true` | `skipLibCheck: false` |
|---|---|---|---|
| `vite.config.ts` as M0-36 plans it, with `vitest/config`, `@vitejs/plugin-react` and `@tailwindcss/vite` | absent | exit 0 | exit 2, 110 errors, all in type files of packages; 46 are `TS2591` and ask for `@types/node`. 16 are `TS2307`, for packages the scratch tree lacked. |
| A test file that imports only `@playwright/test` | absent | exit 0 | exit 2, 100 errors, in Playwright's own type files |
| A setup file that imports `node:child_process`, `node:fs/promises`, `node:os` and `node:path` | absent | exit 2, `TS2591: Cannot find name 'node:child_process'` and four more | exit 2, the same five errors |
| A test file that imports such a setup file, with the setup file in the tsconfig's `exclude` | absent | exit 2, the same five errors, in the setup file | exit 2, 105 errors, those five among them |
| Both files | 26.6.12, with `node` in the tsconfig's `types` | exit 0 | exit 0 |
| Both files | 26.6.12, without that `types` entry | exit 2, 5 errors | exit 2, 105 errors |

So until the owner approves the package:

1. M0-40 keeps all of `web/e2e/` out of the tsconfig that `make typecheck` reads, as its card says. Leaving
   out only the files that use Node APIs is not enough: `tsc` follows imports and checks an imported file
   even when `exclude` names it, and `web/e2e/harness.spec.ts` tests the server helper. Biome checks the
   whole directory. M1-45's tests in `web/e2e/` fall under the same rule.
2. No agent adds the package. No file declares its own substitute types for Node modules.
3. The gap is written in M0-40's notes: a type error under `web/e2e/` is found only when the suite runs.

If the owner approves it (question 8 in section 18), this is the row. It is not one of the 52:

| Package | Version | Terms | What it is |
|---|---|---|---|
| `@types/node` | 26.6.12, published 2026-12-10T11:38:42Z, the newest on the check date | MIT, no install script, not deprecated | development; type declarations only; first task M0-40; profile `npm-lockfile` |

It adds two entries to the 147 of the scratch lockfile, itself and `undici-types` 8.9.0 (MIT), and changes
no other. `npm audit` on the result found 0 vulnerabilities. The major number is that of the Node line in CI
([section 11](#11-node-and-npm-policy)). Approving it changes D-03's count to 15 packages, adds a line to
the example in 7.1, and lets `make typecheck` cover all of `web/e2e/` once `node` is in the `types` of the
tsconfig that covers it. The browser code in `web/src/` should not see that entry, so it belongs in a
tsconfig of its own for `web/e2e/`.

## 14. Decision D-03: the default and the other options

Default (a) is this sheet. The other options add rows. The versions below are the newest on the check
date. None of these packages has been vetted beyond what the table says. Choosing an option sends this
sheet back for full rows before anything is installed.

| Option | Adds | Version on the check date | Changes elsewhere |
|---|---|---|---|
| (b) A Go linter suite | `github.com/golangci/golangci-lint/v2`, or `honnef.co/go/tools` (staticcheck) | v2.16.0; v0.8.2. Licences not read. | A CI step and a Makefile target. Kept out of the product's module graph as rule 5 of 6.4 says. |
| (c) chi and Zustand | `github.com/go-chi/chi/v5`; `zustand` | v5.5.0, licence not read; 5.1.1, MIT, no dependencies | chi is linked into the binary and replaces ADR-0003. `zustand` joins `dependencies` and replaces the hand-written store. |
| (d) jsdom component tests | `jsdom`, `@testing-library/react`, `@testing-library/dom`, `@testing-library/user-event` | 31.3.0 (19 dependencies), 16.3.3, 10.4.2, 14.6.15; all MIT | `jsdom` 31.3.0 needs Node `^22.22.2 \|\| ^24.15.0 \|\| >=26.0.0`, so the floor of `engines.node` would rise |
| A type package for Node, asked for by M0-40 | `@types/node` | 26.6.12, MIT, one dependency | Vetted in [13.1](#131-typesnode). It does not send the sheet back; it needs only the owner's word. |
| TypeScript 6, from finding V4-08 | `typescript` 6.0.3 in place of 7.1.2 | 6.0.3, published 2026-04-16 | Taken only if `tsc --noEmit` on 7.1.2 meets a blocking incompatibility in M0-36. None is known. |

## 15. Changing the sheet after approval

1. Nothing is added to `go.mod`, `web/package.json` or a workflow, and no version in them changes, unless
   this sheet has an approved row with that exact name and version. An agent that needs something else
   stops; AGENTS.md treats a needed dependency as a blocker.
2. A change starts as a pull request that edits this sheet and nothing else. The row has the same columns.
   Its facts are read from the registry on that day: version, licence, publish time, what it adds to the
   lockfile or the module graph, the audit result. For an npm package the version is at least seven days
   old. The owner approves in that pull request. The manifest change follows in the task's own pull
   request.
3. A new GitHub Action pin is resolved with `git ls-remote` as in section 9, and the changes between the
   old and the new commit are read.
4. A fix for a high or critical advisory may be taken before it is seven days old, with the owner's
   approval, by naming the package in `min-release-age-exclude` for that one change. The setting needs npm
   11.17.0 or newer, per npm's changelog. It was not run for this sheet.
5. A row that is no longer used is removed from the manifest and from this sheet in one pull request.
6. Gate M0-17 records each approved row with the date and the owner's words. When ADR-0013 is accepted,
   only its Status line changes.

## 16. Data loss and recovery

Nothing in this sheet touches user data. It adds no code and no schema. The database, its migrations and
their recovery plan are `tasks/store-schema-v1/spec.md`'s.

Installing from this sheet writes to three places outside the repository: the Go module cache, the npm
cache, and Playwright's browser cache. Inside the repository it writes `web/node_modules`, which `npm ci`
empties and refills. All four can be deleted and rebuilt from `go.sum` and `web/package-lock.json`.

The browser cache is shared with the user's other projects. The developer form of the command in
[8.1](#81-the-browser-in-make-ci-and-in-ci) keeps Playwright from deleting builds that no installation on
disk refers to. A build deleted that way can be downloaded again.

To undo an install, revert the commit that changed the manifest and its lockfile. No recovery plan beyond
that is needed.

## 17. Unverified items

| # | Unverified | Settled by |
|---|---|---|
| 1 | A real `npm ci --ignore-scripts` from the lockfile, on Linux and on macOS | M0-36 on Linux. On macOS, the scheduled job of M2-65 if its `make test` installs the web packages; otherwise the first developer on macOS. |
| 2 | `npm audit signatures` on the installed packages | M0-36 |
| 3 | That `tsc --noEmit` of TypeScript 7.1.2 accepts the scaffold. The planned `vite.config.ts` passes with `skipLibCheck: true` in a scratch tree that lacked some transitive packages ([13.1](#131-typesnode)). | M0-36 |
| 4 | That Vite's file watching works on macOS with `fsevents` installed and scripts disabled | The first developer who runs the dev server on macOS. The scheduled macOS job of M2-65 runs `make test`, not the dev server. |
| 5 | What an npm older than 11.10.0 does with the `min-release-age` line, and `npm ci` on Node 22.12 | M0-36, if the owner wants Node 22 exercised; no CI job runs it |
| 6 | That Playwright itself starts the headless shell on the Arch-based developer machine. The shell runs there when started directly ([8.1](#81-the-browser-in-make-ci-and-in-ci)). | M0-40 |
| 7 | Whether the `ubuntu-24.04` runner needs `--with-deps` for the headless shell, and whether its image already carries the browser | M0-41 |
| 8 | The macOS browser archives, and the licences inside them | M0-40, when first run on macOS |
| 9 | Whether Playwright's ffmpeg build enables any GPL part of FFmpeg | Not planned. The program is never linked or redistributed. |
| 10 | The contents of the `ubuntu-24.04` runner image, and which Go patch release CI runs | M0-09 and M0-19 |
| 11 | The oldest `gh`, `gcc` and `make` that work. For `git` the floor is 2.45.1 ([10.3](#103-accepted-versions)): the fixtures ran on it on 2026-12-27, and M1-15 runs the commands of the collectors on it | M1-22, M0-19, M0-45; for `git`, M1-16 with the runner itself |
| 12 | Any browser other than Chromium 161, and the floor versions of section 12 | No task in the plan |
| 13 | Packages that tools other than Vite bundle into their own files | Not planned |
| 14 | The "workflow lockfile" that finding V2-30 mentions | Not planned; full SHAs are used |
| 15 | `go get -tool` together with `-modfile` | The first task that adds a Go tool, if any |
| 16 | The licences of the packages in section 14 marked "not read" | A new version of this sheet, if the owner chooses that option |

## 18. Decisions asked of the owner at gate M0-17

The plan, section 1, holds a standing approval of 2026-12-26 with the session's reading of it. That reading
covers the approval list in plan section 4 and the default of each decision. This sheet goes further in
places, so the 52 rows fall into three groups. The sort is an aid for the gate, which decides; this sheet
records no approval.

| Group | Names | What gate M0-17 needs |
|---|---|---|
| Named in plan section 4, at the version or range it gives, if it gives one: 21 rows | `modernc.org/sqlite`, `modernc.org/libc`; `react`, `react-dom`, `vite`, `@vitejs/plugin-react`, `tailwindcss`, `@tailwindcss/vite`, `typescript`, `@types/react`, `@types/react-dom`, `vitest`, `@biomejs/biome`, `@playwright/test`, `@axe-core/playwright`; the tools `go`, `gcc`, `node`, `npm`, `git`, `gh` | The record quotes the standing approval and names plan section 1 as its reading |
| Covered by the wording of plan section 4, with the exact pin added by this sheet: 15 rows | `@vitest/coverage-v8`: the version. `actions/checkout`, `actions/setup-go`, `actions/setup-node`: the tag and the SHA. `chromium-headless-shell`: which Chromium build (question 4), and its version. The ten other modules in the driver's `go.mod`, with their versions: `modernc.org/mathutil`, `modernc.org/memory`, `modernc.org/fileutil`, `golang.org/x/sys`, `github.com/dustin/go-humanize`, `github.com/google/uuid`, `github.com/google/pprof`, `github.com/remyoudompheng/bigfft`, `github.com/mattn/go-isatty`, `github.com/ncruces/go-strftime` | Each pin written out in full and marked "pinned after the approval was given", so that the owner can object |
| Outside the wording of plan section 4: 16 rows | The 13 modules that only the module graph names: `github.com/hashicorp/golang-lru/v2`, `golang.org/x/mod`, `golang.org/x/sync`, `golang.org/x/tools`, `modernc.org/cc/v4`, `modernc.org/ccgo/v4`, `modernc.org/gc/v2`, `modernc.org/gc/v3`, `modernc.org/goabi0`, `modernc.org/opt`, `modernc.org/sortutil`, `modernc.org/strutil`, `modernc.org/token`. `ffmpeg`, which comes with the browser install. `make` (question 6). `sqlite3`, added after the record of the gate. | The owner's own words |

The questions divide in the same way. Questions 1 and 2 are the default of D-03, and question 8 follows plan
section 4, which leaves `@types/node` out. D-03 does not name the defaults of the other five, so each needs
the owner's own answer: 3 (the seven-day window, which holds M0-36 back until 2026-12-31), 4 (the headless
shell only), 5 (no Go audit on every CI build, against the playbook), 6 (GNU Make) and 7 (Node 26 in CI).
Settings that bring in nothing, such as `engine-strict` or the oldest npm that may change the lockfile, are
not in the groups; the owner can object to any of them in the same record.

Two things came up on 2026-12-27, after the record of gate M0-17 had listed the 51 rows of the day before.
The owner decides on both:

- `sqlite3` is a new row ([10.2](#102-tools-the-plan-uses-and-its-list-does-not-name)). It is open until the
  owner approves or strikes it. Until it is approved, the tasks use the way without the program
  (`tasks/store-schema-v1/spec.md`, section 8.3). If the owner strikes the row, the rule of the introduction
  does not apply to it: M0-25 does not go back to planning, and the tasks keep the way without the program.
- The Purpose cells of `actions/setup-go` and `actions/setup-node` ([section 9](#9-github-actions)) are behind
  `tasks/foundation-ci/spec.md`, section 6.2: CI asks for the newest Go 1.27 release and not for the one that
  `go.mod` names, and the `cross` job of M2-65 uses `actions/setup-node` beside `web` and `e2e`. The two rows
  stay as the record has them, and rule 6 of section 9 says what differs. The owner decides whether the two
  cells change. Versions and commits are those of the record.

Each question has a default, and the plan is written on the defaults. Gate M0-17 records the owner's answers.

| # | Question | Default | What changes otherwise |
|---|---|---|---|
| 1 | Decision D-03: which toolchain and third-party set? | (a): this sheet | [Section 14](#14-decision-d-03-the-default-and-the-other-options) |
| 2 | Is a hand-written store acceptable in place of Zustand or React Query, the two options of product spec line 37? | Yes | Option (c) adds `zustand`, and the store tasks of M1 shrink |
| 3 | The release-age window, and the first lockfile | 7 days. M0-36 creates the lockfile at or after 2026-12-31T05:16Z. | A 3-day window is met from 2026-12-27T05:16Z. Naming the 33 young packages in `min-release-age-exclude` (npm 11.17.0 or newer; not run for this sheet) removes the wait and accepts versions that were two to six days old on the check date. Older pins change rows of 7.1 and need this sheet redone. |
| 4 | Which browser download? | The headless shell and ffmpeg only | Approving the full Chrome for Testing build allows headed runs and puts a Google-licensed browser with the Widevine module in each developer's cache |
| 5 | A vulnerability scanner for the Go modules? | None. The OSV query of 6.4 runs when a Go row changes. | `golang.org/x/vuln/cmd/govulncheck` v1.11.0 (licence not read) as a CI-only tool gives an audit on every build, as playbook section 2.5 asks. It needs a row and the tool handling of 6.4, rule 5. |
| 6 | GNU Make, which the plan uses and its list does not name | Approved as a tool, as in 10.2 | Striking it means M0-45's `Makefile` and every `make` call in CI are replanned |
| 7 | The Node line in CI | 26 | 24 is the other line that finding V4-08 allows. It bundles the same npm in its newest release. |
| 8 | `@types/node` for the setup files of M0-40 | Not added. Nothing under `web/e2e/` is type-checked. | One more development package, two lockfile entries, vetted in [13.1](#131-typesnode); `make typecheck` then covers all of `web/e2e/` |

## 19. Traceability

| Id | What it asks | Where it is addressed |
|---|---|---|
| V2-30 | A baseline approved first, with name, exact version, licence, purpose, transitive count, alternative and a standard-library verdict | The seven dependency tables; [6.3](#63-vetting-notes), [7.2](#72-what-the-lockfile-adds) and [7.3](#73-vetting-notes) for counts and verdicts |
| V2-30 | Go: module verification, read-only module mode, the libc pin, tools kept out of the module graph | [6.4](#64-install-verify-and-audit) |
| V2-30 | npm: a committed lockfile, scripts disabled, a release-age cool-down, `npm audit` and `npm audit signatures`, exact versions, no CDN assets, one state library | [7.4](#74-install-verify-and-audit), [section 11](#11-node-and-npm-policy); no state library at all, [section 13](#13-deliberately-not-adopted) |
| V2-30 | CI actions pinned by full commit SHA | [Section 9](#9-github-actions) |
| V2-30 | An in-house `**` matcher or an approved library; later additions follow the same table | [Section 13](#13-deliberately-not-adopted); [section 15](#15-changing-the-sheet-after-approval) |
| V4-08 | The frontend packages at exact versions with licences, and the coverage provider as the fourteenth | [7.1](#71-the-14-direct-packages), [7.2](#72-what-the-lockfile-adds) |
| V4-08 | npm with a lockfile, `npm ci`, the audit, an `engines.node` that mirrors Vitest, a hand-written scaffold, the first install with scripts disabled | [7.4](#74-install-verify-and-audit), [section 11](#11-node-and-npm-policy) |
| V4-08 | The browser floor | [Section 12](#12-browser-floor) |
| V4-08 | No router, no state library, Biome over ESLint and the TypeScript version recorded as decisions; Tailwind, dark variant and `tsc --noEmit` | [ADR-0013](../../docs/adr/0013-package-manager-node-policy-and-frontend-stack.md); [section 13](#13-deliberately-not-adopted) |
| V4-08 | The owner's options, the hand-written store | [Section 14](#14-decision-d-03-the-default-and-the-other-options), [section 18](#18-decisions-asked-of-the-owner-at-gate-m0-17) |
| V4-08 | `@types/node`, "a likely addition if configuration files or tests that use Node APIs are type-checked" | [13.1](#131-typesnode), question 8 in [section 18](#18-decisions-asked-of-the-owner-at-gate-m0-17) |
| RA-034 | No heavy UI component framework | [Section 13](#13-deliberately-not-adopted); acceptance criteria 5 and 11 in [section 3](#3-acceptance-criteria) |
| D-03 | Which toolchain and third-party set | [Section 14](#14-decision-d-03-the-default-and-the-other-options), [section 18](#18-decisions-asked-of-the-owner-at-gate-m0-17) |

## 20. Sources

- [`signalbox-spec.md`](../../signalbox-spec.md), the product spec: lines 31 to 37 (technology stack),
  148, 350, 383, 424, 431, 470, 510 and 516.
- The V1 implementation plan on the integration branch, `tasks/v1-plan/plan.md`: section 2 (decision D-03),
  section 4 (the dependency list this sheet verifies) and the task outline with its `deps-added` lines.
- The spec review, `tasks/v1-plan/spec-review.md`: findings V2-30 and V4-08.
- `AGENTS.md`: "Adding a dependency, MCP server, or plugin requires explicit approval and vetting; in
  unattended mode, treat a needed dependency as a blocker."
- The Engineering Playbook, section 2.5: pinned versions, an audit on every CI build, standard library
  first.
- The registries and files named in [5.3](#53-how-the-facts-were-checked).
